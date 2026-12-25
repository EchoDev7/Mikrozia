package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/logger"
)

const (
	sniProxyDefaultHTTPPort   = 80
	sniProxyDefaultHTTPSPort  = 443
	sniProxySharedDemuxPort   = 4443
	sniProxyReadHeaderTimeout = 5 * time.Second
	sniProxyDialTimeout       = 8 * time.Second
	sniProxyMaxPeekBytes      = 16384
)

// SniProxyConflict describes an active local TCP inbound occupying port 443 (or the configured HTTPS port).
type SniProxyConflict struct {
	InboundID int    `json:"inboundId"`
	Tag       string `json:"tag"`
	Protocol  string `json:"protocol"`
	Port      int    `json:"port"`
}

// SniProxyStatus is returned inside GET /panel/api/smart-dns/status and /sni-proxy/status.
type SniProxyStatus struct {
	Enabled             bool              `json:"enabled"`
	Running             bool              `json:"running"`
	RequestedMode       string            `json:"requestedMode"` // "auto", "direct", "shared_443"
	EffectiveMode       string            `json:"effectiveMode"` // "direct", "shared_443", "stopped"
	HttpListen          string            `json:"httpListen,omitempty"`
	HttpsListen         string            `json:"httpsListen,omitempty"`
	FallbackAddr        string            `json:"fallbackAddr,omitempty"`
	ConflictInbound     *SniProxyConflict `json:"conflictInbound,omitempty"`
	AllowedDomainsCount int               `json:"allowedDomainsCount"`
	AllowedClientsCount int               `json:"allowedClientsCount"`
	ActiveConns         int64             `json:"activeConns"`
	TotalProxied        int64             `json:"totalProxied"`
	TotalFallback       int64             `json:"totalFallback"`
	TotalRejectedClient int64             `json:"totalRejectedClient"`
	TotalRejectedDomain int64             `json:"totalRejectedDomain"`
	TotalErrors         int64             `json:"totalErrors"`
	LastError           string            `json:"lastError,omitempty"`
}

// SniProxyTestResult is returned by POST /panel/api/smart-dns/sni-proxy/test.
type SniProxyTestResult struct {
	Domain         string `json:"domain"`
	RewriteMatched bool   `json:"rewriteMatched"`
	RewriteAnswer  string `json:"rewriteAnswer,omitempty"`
	ResolvedIP     string `json:"resolvedIp,omitempty"`
	DnsLatencyMs   int64  `json:"dnsLatencyMs"`
	UpstreamOK     bool   `json:"upstreamOk"`
	TcpLatencyMs   int64  `json:"tcpLatencyMs"`
	Error          string `json:"error,omitempty"`
}

// SniProxyService is Mikrozia's built-in, zero-TLS-termination Gaming & Anti-Sanction SNI Proxy.
// It supports both:
//   - "direct" mode: binds directly to :80 and :443 when no local TCP/443 inbound exists.
//   - "shared_443" mode: binds to :80 and :4443 (demux) when a local TCP/443 inbound (e.g. VLESS-REALITY)
//     exists, forwarding rewritten+allowed SNIs to their real upstream and relaying all other TLS
//     streams transparently to the local 127.0.0.1:443 inbound.
type SniProxyService struct {
	mu sync.RWMutex

	running       bool
	requestedMode string
	effectiveMode string
	httpListen    string
	httpsListen   string
	fallbackAddr  string
	lastError     string

	httpLn  net.Listener
	httpsLn net.Listener
	stopCh  chan struct{}

	// Synchronized policy snapshots
	allowedClients []netip.Prefix
	exactDomains   map[string]struct{}
	suffixDomains  []string // wildcard "*.example.com" stored as ".example.com"
	upstreamDNS    []string
	selfIPs        map[netip.Addr]struct{}

	// Live atomic telemetry
	activeConns         atomic.Int64
	totalProxied        atomic.Int64
	totalFallback       atomic.Int64
	totalRejectedClient atomic.Int64
	totalRejectedDomain atomic.Int64
	totalErrors         atomic.Int64
}

func NewSniProxyService() *SniProxyService {
	return &SniProxyService{
		exactDomains: make(map[string]struct{}),
		selfIPs:      make(map[netip.Addr]struct{}),
		upstreamDNS:  []string{"1.1.1.1:53", "1.0.0.1:53", "8.8.8.8:53"},
	}
}

// DetectLocalTCPPortConflict inspects enabled local inbounds to see if any occupies port/tcp.
func DetectLocalTCPPortConflict(port int) *SniProxyConflict {
	if port <= 0 {
		return nil
	}
	db := database.GetDB()
	if db == nil {
		return nil
	}
	var inbounds []*model.Inbound
	if err := db.Where("enable = ? AND port = ?", true, port).Find(&inbounds).Error; err != nil {
		return nil
	}
	for _, ib := range inbounds {
		if ib == nil || (ib.NodeID != nil && *ib.NodeID > 0) {
			continue
		}
		for _, proto := range ProtocolsForInbound(ib) {
			if proto == "tcp" {
				return &SniProxyConflict{
					InboundID: ib.Id,
					Tag:       ib.Tag,
					Protocol:  string(ib.Protocol),
					Port:      ib.Port,
				}
			}
		}
	}
	return nil
}

// UpdatePolicy refreshes allowed client CIDRs, active rewrite domains, and external DNS resolvers.
func (p *SniProxyService) UpdatePolicy(allowedClients []string, rewriteDomains []string, upstreamDNS []string, extraSelfIPs []string) {
	prefixes := parseClientPrefixes(allowedClients)

	exact := make(map[string]struct{}, len(rewriteDomains))
	var suffixes []string
	seenSuffix := make(map[string]struct{})
	for _, raw := range rewriteDomains {
		d := normalizeProxyHost(raw)
		if d == "" {
			continue
		}
		if strings.HasPrefix(d, "*.") {
			suf := d[1:] // ".example.com"
			if len(suf) > 2 {
				if _, ok := seenSuffix[suf]; !ok {
					seenSuffix[suf] = struct{}{}
					suffixes = append(suffixes, suf)
				}
				// Also match bare apex domain (e.g. "*.playstation.net" -> "playstation.net")
				exact[suf[1:]] = struct{}{}
			}
			continue
		}
		exact[d] = struct{}{}
	}

	dnsAddrs := normalizeUpstreamDNSAddrs(upstreamDNS)
	selfSet := collectLocalInterfaceIPs()
	for _, rawIP := range extraSelfIPs {
		if addr, err := netip.ParseAddr(strings.TrimSpace(rawIP)); err == nil {
			selfSet[addr.Unmap()] = struct{}{}
		}
	}

	p.mu.Lock()
	p.allowedClients = prefixes
	p.exactDomains = exact
	p.suffixDomains = suffixes
	p.upstreamDNS = dnsAddrs
	p.selfIPs = selfSet
	p.mu.Unlock()
}

// Start launches the HTTP and HTTPS SNI Proxy listeners using either direct or shared_443 mode.
func (p *SniProxyService) Start(st SmartDnsSettings, conflict *SniProxyConflict) error {
	p.Stop()

	reqMode := strings.ToLower(strings.TrimSpace(st.SniProxyMode))
	if reqMode != "direct" && reqMode != "shared_443" {
		reqMode = "auto"
	}

	httpPort := st.SniProxyHttpPort
	if httpPort < 0 || httpPort > 65535 {
		httpPort = sniProxyDefaultHTTPPort
	}
	httpsPort := st.SniProxyHttpsPort
	if httpsPort <= 0 || httpsPort > 65535 {
		httpsPort = sniProxyDefaultHTTPSPort
	}

	effectiveMode := "direct"
	actualHttpsPort := httpsPort
	fallbackAddr := strings.TrimSpace(st.SniProxyFallbackAddr)

	if reqMode == "shared_443" || (reqMode == "auto" && conflict != nil) {
		effectiveMode = "shared_443"
		if fallbackAddr == "" {
			fallbackPort := httpsPort
			if conflict != nil && conflict.Port > 0 {
				fallbackPort = conflict.Port
			}
			fallbackAddr = fmt.Sprintf("127.0.0.1:%d", fallbackPort)
		}
		// When sharing port 443 with a local Xray inbound on the same container, bind the
		// SNI Demux listener to 4443 (unless the operator explicitly chose a non-conflicting port).
		if conflict != nil && actualHttpsPort == conflict.Port {
			actualHttpsPort = sniProxySharedDemuxPort
		}
	}

	var lc net.ListenConfig
	httpsAddr := fmt.Sprintf("0.0.0.0:%d", actualHttpsPort)
	httpsLn, err := lc.Listen(context.Background(), "tcp", httpsAddr)
	if err != nil {
		p.mu.Lock()
		p.running = false
		p.requestedMode = reqMode
		p.effectiveMode = "stopped"
		p.lastError = fmt.Sprintf("failed to bind SNI Proxy HTTPS on %s: %v", httpsAddr, err)
		p.mu.Unlock()
		return err
	}

	var httpLn net.Listener
	httpAddr := ""
	if httpPort > 0 {
		httpAddr = fmt.Sprintf("0.0.0.0:%d", httpPort)
		ln, hErr := lc.Listen(context.Background(), "tcp", httpAddr)
		if hErr != nil {
			// HTTP/80 is optional; keep HTTPS/443 running if port 80 is busy.
			logger.Warningf("[SNIProxy] HTTP listener on %s unavailable (continuing with HTTPS only): %v", httpAddr, hErr)
			httpAddr = ""
		} else {
			httpLn = ln
		}
	}

	stopCh := make(chan struct{})
	p.mu.Lock()
	p.running = true
	p.requestedMode = reqMode
	p.effectiveMode = effectiveMode
	p.httpListen = httpAddr
	p.httpsListen = httpsLn.Addr().String()
	p.fallbackAddr = fallbackAddr
	p.httpLn = httpLn
	p.httpsLn = httpsLn
	p.stopCh = stopCh
	p.lastError = ""
	p.mu.Unlock()

	logger.Infof("[SNIProxy] started mode=%s https=%s http=%s fallback=%s", effectiveMode, httpsLn.Addr().String(), httpAddr, fallbackAddr)

	go p.acceptLoop(httpsLn, true, stopCh)
	if httpLn != nil {
		go p.acceptLoop(httpLn, false, stopCh)
	}
	return nil
}

// Stop gracefully closes all SNI Proxy listeners.
func (p *SniProxyService) Stop() {
	p.mu.Lock()
	httpLn := p.httpLn
	httpsLn := p.httpsLn
	stopCh := p.stopCh
	p.httpLn = nil
	p.httpsLn = nil
	p.stopCh = nil
	p.running = false
	p.effectiveMode = "stopped"
	p.httpListen = ""
	p.httpsListen = ""
	p.mu.Unlock()

	if stopCh != nil {
		select {
		case <-stopCh:
		default:
			close(stopCh)
		}
	}
	if httpLn != nil {
		_ = httpLn.Close()
	}
	if httpsLn != nil {
		_ = httpsLn.Close()
	}
}

// Status returns a snapshot of the SNI Proxy state, conflict detection, and telemetry counters.
func (p *SniProxyService) Status(st SmartDnsSettings, conflict *SniProxyConflict) SniProxyStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()

	reqMode := strings.ToLower(strings.TrimSpace(st.SniProxyMode))
	if reqMode != "direct" && reqMode != "shared_443" {
		reqMode = "auto"
	}
	effMode := p.effectiveMode
	if !p.running {
		effMode = "stopped"
	}
	return SniProxyStatus{
		Enabled:             st.SniProxyEnabled,
		Running:             p.running,
		RequestedMode:       reqMode,
		EffectiveMode:       effMode,
		HttpListen:          p.httpListen,
		HttpsListen:         p.httpsListen,
		FallbackAddr:        p.fallbackAddr,
		ConflictInbound:     conflict,
		AllowedDomainsCount: len(p.exactDomains) + len(p.suffixDomains),
		AllowedClientsCount: len(p.allowedClients),
		ActiveConns:         p.activeConns.Load(),
		TotalProxied:        p.totalProxied.Load(),
		TotalFallback:       p.totalFallback.Load(),
		TotalRejectedClient: p.totalRejectedClient.Load(),
		TotalRejectedDomain: p.totalRejectedDomain.Load(),
		TotalErrors:         p.totalErrors.Load(),
		LastError:           p.lastError,
	}
}

// TestDomain verifies whether a domain matches an active rewrite, resolves via external DNS,
// and is reachable on TCP/443 from this server.
func (p *SniProxyService) TestDomain(ctx context.Context, rawDomain string, rewriteAnswer string) SniProxyTestResult {
	host := normalizeProxyHost(rawDomain)
	res := SniProxyTestResult{
		Domain:        host,
		RewriteAnswer: strings.TrimSpace(rewriteAnswer),
	}
	if host == "" {
		res.Error = "invalid domain"
		return res
	}
	res.RewriteMatched = p.isDomainAllowed(host) || res.RewriteAnswer != ""

	dnsStart := time.Now()
	ip, err := p.resolveExternalIPv4(ctx, host)
	res.DnsLatencyMs = time.Since(dnsStart).Milliseconds()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.ResolvedIP = ip.String()

	tcpStart := time.Now()
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), "443"))
	res.TcpLatencyMs = time.Since(tcpStart).Milliseconds()
	if err != nil {
		res.Error = fmt.Sprintf("TCP/443 dial failed: %v", err)
		return res
	}
	_ = conn.Close()
	res.UpstreamOK = true
	return res
}

func (p *SniProxyService) acceptLoop(ln net.Listener, isTLS bool, stopCh <-chan struct{}) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-stopCh:
				return
			default:
			}
			if errors.Is(err, net.ErrClosed) {
				return
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		go p.handleConn(conn, isTLS)
	}
}

func (p *SniProxyService) handleConn(clientConn net.Conn, isTLS bool) {
	p.activeConns.Add(1)
	defer func() {
		p.activeConns.Add(-1)
		_ = clientConn.Close()
	}()

	_ = clientConn.SetReadDeadline(time.Now().Add(sniProxyReadHeaderTimeout))

	var host string
	var peeked []byte
	var err error
	if isTLS {
		host, peeked, err = peekTLSClientHelloSNI(clientConn)
	} else {
		host, peeked, err = peekHTTPHost(clientConn)
	}
	_ = clientConn.SetReadDeadline(time.Time{})

	p.mu.RLock()
	mode := p.effectiveMode
	fallbackAddr := p.fallbackAddr
	p.mu.RUnlock()

	if err != nil || host == "" {
		// In shared_443 mode, non-SNI or unrecognized TLS handshakes still fall back to local Xray.
		if isTLS && mode == "shared_443" && fallbackAddr != "" && len(peeked) > 0 {
			p.relayToAddr(clientConn, peeked, fallbackAddr, true)
			return
		}
		p.totalErrors.Add(1)
		return
	}

	host = normalizeProxyHost(host)
	clientAllowed := p.isClientAllowed(clientConn.RemoteAddr())
	domainAllowed := p.isDomainAllowed(host)

	if !domainAllowed {
		if isTLS && mode == "shared_443" && fallbackAddr != "" {
			p.relayToAddr(clientConn, peeked, fallbackAddr, true)
			return
		}
		p.totalRejectedDomain.Add(1)
		return
	}

	if !clientAllowed {
		if isTLS && mode == "shared_443" && fallbackAddr != "" {
			p.relayToAddr(clientConn, peeked, fallbackAddr, true)
			return
		}
		p.totalRejectedClient.Add(1)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), sniProxyDialTimeout)
	targetIP, rErr := p.resolveExternalIPv4(ctx, host)
	cancel()
	if rErr != nil {
		p.totalErrors.Add(1)
		return
	}

	targetPort := "443"
	if !isTLS {
		targetPort = "80"
	}
	p.relayToAddr(clientConn, peeked, net.JoinHostPort(targetIP.String(), targetPort), false)
}

func (p *SniProxyService) relayToAddr(clientConn net.Conn, peeked []byte, targetAddr string, isFallback bool) {
	dialer := net.Dialer{Timeout: sniProxyDialTimeout, KeepAlive: 30 * time.Second}
	upstreamConn, err := dialer.Dial("tcp", targetAddr)
	if err != nil {
		p.totalErrors.Add(1)
		return
	}
	defer upstreamConn.Close()

	if isFallback {
		p.totalFallback.Add(1)
	} else {
		p.totalProxied.Add(1)
	}

	if len(peeked) > 0 {
		if _, err := upstreamConn.Write(peeked); err != nil {
			p.totalErrors.Add(1)
			return
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(upstreamConn, clientConn)
		if tc, ok := upstreamConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(clientConn, upstreamConn)
		if tc, ok := clientConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
}

func (p *SniProxyService) isClientAllowed(remoteAddr net.Addr) bool {
	if remoteAddr == nil {
		return false
	}
	host, _, err := net.SplitHostPort(remoteAddr.String())
	if err != nil {
		host = remoteAddr.String()
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return false
	}
	addr = addr.Unmap()

	p.mu.RLock()
	prefixes := p.allowedClients
	p.mu.RUnlock()

	for _, pfx := range prefixes {
		if pfx.Contains(addr) {
			return true
		}
	}
	return false
}

func (p *SniProxyService) isDomainAllowed(host string) bool {
	host = normalizeProxyHost(host)
	if host == "" {
		return false
	}
	p.mu.RLock()
	defer p.mu.RUnlock()

	if _, ok := p.exactDomains[host]; ok {
		return true
	}
	for _, suf := range p.suffixDomains {
		if strings.HasSuffix(host, suf) {
			return true
		}
	}
	return false
}

// resolveExternalIPv4 resolves host directly via external DNS upstreams (bypassing Smart DNS
// rewrites to guarantee zero self-dial loops) and rejects any non-public or self IP (SSRF guard).
func (p *SniProxyService) resolveExternalIPv4(ctx context.Context, host string) (netip.Addr, error) {
	p.mu.RLock()
	servers := append([]string(nil), p.upstreamDNS...)
	selfIPs := make(map[netip.Addr]struct{}, len(p.selfIPs))
	for k := range p.selfIPs {
		selfIPs[k] = struct{}{}
	}
	p.mu.RUnlock()

	if len(servers) == 0 {
		servers = []string{"1.1.1.1:53", "8.8.8.8:53"}
	}

	var lastErr error
	for _, srv := range servers {
		resolver := &net.Resolver{
			PreferGo: true,
			Dial: func(dCtx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 3 * time.Second}
				return d.DialContext(dCtx, "udp", srv)
			},
		}
		addrs, err := resolver.LookupNetIP(ctx, "ip4", host)
		if err != nil {
			lastErr = err
			continue
		}
		for _, a := range addrs {
			ip := a.Unmap()
			if !isPublicProxyTargetIP(ip, selfIPs) {
				continue
			}
			return ip, nil
		}
		lastErr = fmt.Errorf("resolved IP for %s is private/loopback/self (SSRF guard)", host)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no public IPv4 address resolved for %s", host)
	}
	return netip.Addr{}, lastErr
}

func isPublicProxyTargetIP(ip netip.Addr, selfIPs map[netip.Addr]struct{}) bool {
	if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	// Reject CGNAT 100.64.0.0/10
	cgnat := netip.MustParsePrefix("100.64.0.0/10")
	if cgnat.Contains(ip) {
		return false
	}
	if _, isSelf := selfIPs[ip]; isSelf {
		return false
	}
	return true
}

// peekTLSClientHelloSNI reads the initial TLS ClientHello record without consuming it for replay
// and extracts the Server Name Indication (SNI) hostname.
func peekTLSClientHelloSNI(r io.Reader) (string, []byte, error) {
	var buf bytes.Buffer
	header := make([]byte, 5)
	if _, err := io.ReadFull(r, header); err != nil {
		return "", buf.Bytes(), err
	}
	buf.Write(header)

	// ContentType 0x16 = Handshake
	if header[0] != 0x16 {
		return "", buf.Bytes(), errors.New("not a TLS handshake record")
	}
	recLen := int(binary.BigEndian.Uint16(header[3:5]))
	if recLen <= 0 || recLen > sniProxyMaxPeekBytes {
		return "", buf.Bytes(), errors.New("invalid TLS record length")
	}
	payload := make([]byte, recLen)
	if _, err := io.ReadFull(r, payload); err != nil {
		buf.Write(payload)
		return "", buf.Bytes(), err
	}
	buf.Write(payload)

	sni, err := extractSNIFromHandshake(payload)
	return sni, buf.Bytes(), err
}

func extractSNIFromHandshake(data []byte) (string, error) {
	// HandshakeType 0x01 = ClientHello; 1 byte type + 3 bytes length
	if len(data) < 4 || data[0] != 0x01 {
		return "", errors.New("not a TLS ClientHello")
	}
	hsLen := int(data[1])<<16 | int(data[2])<<8 | int(data[3])
	if hsLen <= 0 || 4+hsLen > len(data) {
		// Allow slightly truncated record if full extensions aren't in single record
		hsLen = len(data) - 4
	}
	pos := 4
	end := 4 + hsLen

	// ClientVersion (2) + Random (32)
	if pos+34 > end {
		return "", errors.New("short ClientHello header")
	}
	pos += 34

	// SessionID
	if pos+1 > end {
		return "", errors.New("missing session id")
	}
	sessLen := int(data[pos])
	pos += 1 + sessLen
	if pos+2 > end {
		return "", errors.New("missing cipher suites")
	}

	// CipherSuites
	csLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
	pos += 2 + csLen
	if pos+1 > end {
		return "", errors.New("missing compression methods")
	}

	// CompressionMethods
	compLen := int(data[pos])
	pos += 1 + compLen
	if pos+2 > end {
		return "", errors.New("no TLS extensions")
	}

	// Extensions
	extTotalLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
	pos += 2
	extEnd := pos + extTotalLen
	if extEnd > end {
		extEnd = end
	}

	for pos+4 <= extEnd {
		extType := binary.BigEndian.Uint16(data[pos : pos+2])
		extLen := int(binary.BigEndian.Uint16(data[pos+2 : pos+4]))
		pos += 4
		if pos+extLen > extEnd {
			break
		}
		// 0x0000 = server_name (SNI)
		if extType == 0x0000 && extLen >= 5 {
			listLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
			sPos := pos + 2
			sEnd := sPos + listLen
			if sEnd > pos+extLen {
				sEnd = pos + extLen
			}
			for sPos+3 <= sEnd {
				nameType := data[sPos]
				nameLen := int(binary.BigEndian.Uint16(data[sPos+1 : sPos+3]))
				sPos += 3
				if sPos+nameLen > sEnd {
					break
				}
				if nameType == 0x00 && nameLen > 0 {
					return string(data[sPos : sPos+nameLen]), nil
				}
				sPos += nameLen
			}
		}
		pos += extLen
	}
	return "", errors.New("SNI extension not found")
}

// peekHTTPHost reads the HTTP request headers without losing bytes and extracts the Host header.
func peekHTTPHost(r io.Reader) (string, []byte, error) {
	var raw bytes.Buffer
	br := bufio.NewReaderSize(io.LimitReader(r, sniProxyMaxPeekBytes), 4096)
	var host string
	for i := 0; i < 64; i++ {
		line, err := br.ReadString('\n')
		if len(line) > 0 {
			raw.WriteString(line)
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				break
			}
			if i > 0 {
				if idx := strings.IndexByte(trimmed, ':'); idx > 0 {
					key := strings.TrimSpace(trimmed[:idx])
					if strings.EqualFold(key, "host") {
						host = strings.TrimSpace(trimmed[idx+1:])
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", raw.Bytes(), err
		}
	}
	// Drain any already-buffered bytes from bufio.Reader so nothing is lost on replay.
	if buffered := br.Buffered(); buffered > 0 {
		extra := make([]byte, buffered)
		n, _ := br.Read(extra)
		raw.Write(extra[:n])
	}
	if host == "" {
		return "", raw.Bytes(), errors.New("HTTP Host header not found")
	}
	return host, raw.Bytes(), nil
}

func normalizeProxyHost(raw string) string {
	h := strings.TrimSpace(strings.ToLower(raw))
	if h == "" {
		return ""
	}
	if strings.Contains(h, ":") {
		if splitHost, _, err := net.SplitHostPort(h); err == nil {
			h = splitHost
		} else {
			// Strip trailing :port if unbracketed
			if idx := strings.LastIndexByte(h, ':'); idx > 0 {
				if _, pErr := strconv.Atoi(h[idx+1:]); pErr == nil {
					h = h[:idx]
				}
			}
		}
	}
	h = strings.TrimSuffix(h, ".")
	return h
}

func parseClientPrefixes(rawList []string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(rawList))
	for _, entry := range rawList {
		s := strings.TrimSpace(entry)
		if s == "" {
			continue
		}
		if strings.Contains(s, "/") {
			if pfx, err := netip.ParsePrefix(s); err == nil {
				out = append(out, pfx)
			}
			continue
		}
		if addr, err := netip.ParseAddr(s); err == nil {
			addr = addr.Unmap()
			bits := 128
			if addr.Is4() {
				bits = 32
			}
			out = append(out, netip.PrefixFrom(addr, bits))
		}
	}
	return out
}

func normalizeUpstreamDNSAddrs(upstreams []string) []string {
	var out []string
	seen := make(map[string]struct{})
	for _, u := range upstreams {
		s := strings.TrimSpace(u)
		if s == "" || strings.Contains(s, "://") {
			continue
		}
		host, port, err := net.SplitHostPort(s)
		if err != nil {
			host = s
			port = "53"
		}
		if addr, err := netip.ParseAddr(host); err == nil && addr.Is4() && !addr.IsLoopback() {
			hp := net.JoinHostPort(addr.String(), port)
			if _, ok := seen[hp]; !ok {
				seen[hp] = struct{}{}
				out = append(out, hp)
			}
		}
	}
	if len(out) == 0 {
		return []string{"1.1.1.1:53", "1.0.0.1:53", "8.8.8.8:53"}
	}
	return out
}

func collectLocalInterfaceIPs() map[netip.Addr]struct{} {
	out := make(map[netip.Addr]struct{})
	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil {
				continue
			}
			if addr, ok := netip.AddrFromSlice(ip); ok {
				out[addr.Unmap()] = struct{}{}
			}
		}
	}
	return out
}
