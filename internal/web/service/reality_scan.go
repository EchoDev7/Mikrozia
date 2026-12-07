package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/logger"
	"github.com/echodev7/mikrozia/v3/internal/util/common"
	"github.com/echodev7/mikrozia/v3/internal/util/netsafe"
)

const (
	realityScanTimeout             = 10 * time.Second
	realityDiscoverTimeout         = 4 * time.Second
	realityAutoDiscoverTimeout     = 2500 * time.Millisecond
	realityScanConcurrency         = 32
	realityAutoDiscoverConcurrency = 16
	realityDiscoverMaxIPs          = 256
	realityScanMaxTotal            = 512
	realityAutoDiscoverTargetGoal  = 10
)

var defaultRealityScanCandidates = []string{
	"www.cloudflare.com:443",
	"www.microsoft.com:443",
	"www.amazon.com:443",
	"aws.amazon.com:443",
	"www.samsung.com:443",
	"www.nvidia.com:443",
	"www.amd.com:443",
	"www.intel.com:443",
	"www.sony.com:443",
	"dl.google.com:443",
}

// DefaultRealityScanCandidatesCSV is the shipped default for the
// realityScanCandidates setting (comma-separated host:port list).
var DefaultRealityScanCandidatesCSV = strings.Join(defaultRealityScanCandidates, ",")

type RealityScanResult struct {
	Target   string `json:"target" example:"www.cloudflare.com:443"`
	Host     string `json:"host" example:"www.cloudflare.com"`
	IP       string `json:"ip" example:"104.16.124.96"`
	Port     int    `json:"port" example:"443"`
	Feasible bool   `json:"feasible" example:"true"`
	// PrivateTarget marks a target that resolves to a loopback/private/link-local
	// address: blocked before the probe unless the caller opted in, then flagged.
	PrivateTarget bool   `json:"privateTarget" example:"false"`
	TLS13         bool   `json:"tls13" example:"true"`
	TLSVersion    string `json:"tlsVersion" example:"1.3"`
	H2            bool   `json:"h2" example:"true"`
	ALPN          string `json:"alpn" example:"h2"`
	X25519        bool   `json:"x25519" example:"true"`
	CurveID       string `json:"curveID" example:"X25519"`
	CertValid     bool   `json:"certValid" example:"true"`
	// CertChainValid ignores the name: a trusted chain presented for other names
	// still has serverNames the panel can offer instead of the failing SNI.
	CertChainValid bool `json:"certChainValid" example:"true"`
	// CertChainBytes is the sum of DER lengths of the presented peer chain.
	// xray-core ML-DSA-65 REALITY needs >= 3500 bytes (constant lives in xray-core).
	CertChainBytes int      `json:"certChainBytes" example:"3427"`
	CertSubject    string   `json:"certSubject" example:"cloudflare.com"`
	CertIssuer     string   `json:"certIssuer" example:"Google Trust Services"`
	NotAfter       string   `json:"notAfter" example:"2026-08-01T00:00:00Z"`
	ServerNames    []string `json:"serverNames"`
	LatencyMs      int      `json:"latencyMs" example:"180"`
	Reason         string   `json:"reason" example:""`
	SameSubnet     bool     `json:"sameSubnet,omitempty"`
	Famous         bool     `json:"famous,omitempty"`
}

type realityProbeTask struct {
	dialHost string
	port     int
	sni      string
	timeout  time.Duration
	bulk     bool
}

func tlsVersionName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "1.3"
	case tls.VersionTLS12:
		return "1.2"
	case tls.VersionTLS11:
		return "1.1"
	case tls.VersionTLS10:
		return "1.0"
	default:
		return "unknown"
	}
}

func realityCurveName(id tls.CurveID) string {
	switch id {
	case tls.X25519:
		return "X25519"
	case tls.X25519MLKEM768:
		return "X25519MLKEM768"
	case tls.CurveP256:
		return "P-256"
	case tls.CurveP384:
		return "P-384"
	case tls.CurveP521:
		return "P-521"
	case 0:
		return ""
	default:
		return fmt.Sprintf("0x%04x", uint16(id))
	}
}

func isObscureRealitySAN(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" || strings.HasPrefix(h, "*.") {
		return true
	}
	if strings.HasSuffix(h, ".cn") || strings.Contains(h, "-china.") || strings.Contains(h, "china-") {
		return true
	}
	labels := strings.Split(h, ".")
	if len(labels) < 2 {
		return true
	}
	// Reject internal load-balancer / regional / numeric-prefix subdomains such as
	// "1.aws-lbr.amazonaws.com", "aws-us-west-2.amazon.com", "origin.example.com".
	obscureTokens := []string{
		"-lbr", "lbr-", "elb", "alb", "us-east-", "us-west-", "eu-west-", "eu-central-",
		"ap-south", "ap-northeast", "ap-southeast", "sa-east-", "ca-central-", "me-south-",
		"af-south-", "cn-north-", "cn-northwest-", "internal", "intranet", "staging",
		"canary", "sandbox", "origin", "localhost",
	}
	for i := 0; i < len(labels)-2; i++ {
		lbl := labels[i]
		if lbl == "" {
			return true
		}
		allDigits := true
		for j := 0; j < len(lbl); j++ {
			if !isASCIIDigit(lbl[j]) {
				allDigits = false
				break
			}
		}
		if allDigits {
			return true
		}
		for _, tok := range obscureTokens {
			if strings.Contains(lbl, tok) {
				return true
			}
		}
	}
	return false
}

func filterUsableSANs(dnsNames []string, preferredHost string) []string {
	pref := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(preferredHost), "."))
	seen := make(map[string]struct{}, len(dnsNames))
	allUsable := make([]string, 0, len(dnsNames))
	clean := make([]string, 0, len(dnsNames))
	prefMatched := ""

	for _, raw := range dnsNames {
		n := strings.TrimSpace(raw)
		if n == "" || strings.HasPrefix(n, "*.") {
			continue
		}
		lower := strings.ToLower(strings.TrimSuffix(n, "."))
		if _, dup := seen[lower]; dup {
			continue
		}
		seen[lower] = struct{}{}
		allUsable = append(allUsable, n)
		if pref != "" && lower == pref {
			prefMatched = n
			continue
		}
		if !isObscureRealitySAN(lower) {
			clean = append(clean, n)
		}
	}

	if prefMatched != "" {
		// Put the probed/preferred host first, and only keep a clean www.<pref>
		// sibling if present (avoid polluting serverNames with unrelated SANs).
		out := []string{prefMatched}
		wwwPref := "www." + pref
		if strings.HasPrefix(pref, "www.") {
			wwwPref = strings.TrimPrefix(pref, "www.")
		}
		for _, c := range clean {
			if strings.ToLower(strings.TrimSuffix(c, ".")) == wwwPref {
				out = append(out, c)
				break
			}
		}
		return out
	}

	if len(clean) > 0 {
		if len(clean) > 3 {
			return clean[:3]
		}
		return clean
	}
	return allUsable
}

func firstUsableName(leaf *x509.Certificate) string {
	cn := strings.TrimSpace(leaf.Subject.CommonName)
	if cn != "" && !strings.HasPrefix(cn, "*.") {
		return cn
	}
	for _, n := range leaf.DNSNames {
		n = strings.TrimSpace(n)
		if n != "" && !strings.HasPrefix(n, "*.") {
			return n
		}
	}
	return ""
}

func leafVerifies(leaf *x509.Certificate, opts x509.VerifyOptions) bool {
	_, err := leaf.Verify(opts)
	return err == nil
}

func splitRealityTarget(target string) (string, int, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", 0, common.NewError("target is required")
	}
	host, portStr := target, "443"
	if h, p, err := net.SplitHostPort(target); err == nil {
		host, portStr = h, p
	}
	host, err := netsafe.NormalizeHost(host)
	if err != nil {
		return "", 0, common.NewError("invalid target host: ", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return "", 0, common.NewError("invalid target port")
	}
	return host, port, nil
}

func incIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func enumerateCIDR(cidr string, max int) ([]string, error) {
	_, ipnet, err := net.ParseCIDR(strings.TrimSpace(cidr))
	if err != nil {
		return nil, err
	}
	ips := make([]string, 0, max)
	for ip := ipnet.IP.Mask(ipnet.Mask); ipnet.Contains(ip); incIP(ip) {
		ips = append(ips, ip.String())
		if len(ips) >= max {
			break
		}
	}
	return ips, nil
}

func (s *ServerService) probeRealityAddr(dialHost string, port int, sni string, timeout time.Duration, xver int, allowPrivate bool) *RealityScanResult {
	addr := net.JoinHostPort(dialHost, strconv.Itoa(port))
	res := &RealityScanResult{Port: port}
	if net.ParseIP(dialHost) != nil {
		res.IP = dialHost
	}
	// Target stays the dialed address (it is what the inbound dials); Host is
	// the SNI the handshake sent, which may differ for a fronting proxy.
	res.Host = dialHost
	res.Target = addr
	if sni != "" {
		res.Host = sni
	}

	ctx, cancel := context.WithTimeout(netsafe.ContextWithAllowPrivate(context.Background(), allowPrivate), timeout)
	defer cancel()

	start := time.Now()
	conn, err := netsafe.SSRFGuardedDialContext(ctx, "tcp", addr)
	if err != nil {
		res.PrivateTarget = errors.Is(err, netsafe.ErrPrivateAddressBlocked)
		res.Reason = "connection failed: " + err.Error()
		return res
	}
	defer conn.Close()
	if remote, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
		res.PrivateTarget = netsafe.IsBlockedIP(remote.IP)
		// The opt-in bypasses the SSRF guard, so leave an audit trail of it.
		if res.PrivateTarget && allowPrivate {
			logger.Infof("reality scan reached private target %s (%s) with the operator opt-in", addr, remote.IP)
		}
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))

	// A REALITY inbound with xver>=1 fronts a target that speaks the PROXY
	// protocol (e.g. an Nginx listener with `proxy_protocol`), so the probe
	// must lead with a PROXY header or the target resets the connection and
	// the scan reports a spurious handshake failure (#6082).
	if xver >= 1 {
		if err := writeProxyProtocolHeader(conn, xver); err != nil {
			res.Reason = "proxy protocol write failed: " + err.Error()
			return res
		}
	}

	cfg := &tls.Config{
		ServerName:         sni,
		InsecureSkipVerify: true,
		NextProtos:         []string{"h2", "http/1.1"},
		CurvePreferences:   []tls.CurveID{tls.X25519, tls.X25519MLKEM768},
		MinVersion:         tls.VersionTLS12,
	}
	tlsConn := tls.Client(conn, cfg)
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		res.Reason = "TLS handshake failed: " + err.Error()
		return res
	}
	res.LatencyMs = int(time.Since(start).Milliseconds())

	st := tlsConn.ConnectionState()
	res.TLS13 = st.Version == tls.VersionTLS13
	res.TLSVersion = tlsVersionName(st.Version)
	res.ALPN = st.NegotiatedProtocol
	res.H2 = st.NegotiatedProtocol == "h2"
	res.CurveID = realityCurveName(st.CurveID)
	res.X25519 = st.CurveID == tls.X25519 || st.CurveID == tls.X25519MLKEM768

	verifyHost := sni
	if len(st.PeerCertificates) > 0 {
		leaf := st.PeerCertificates[0]
		for _, cert := range st.PeerCertificates {
			res.CertChainBytes += len(cert.Raw)
		}
		res.CertSubject = leaf.Subject.CommonName
		if res.CertSubject == "" && len(leaf.DNSNames) > 0 {
			res.CertSubject = leaf.DNSNames[0]
		}
		if len(leaf.Issuer.Organization) > 0 {
			res.CertIssuer = leaf.Issuer.Organization[0]
		} else {
			res.CertIssuer = leaf.Issuer.CommonName
		}
		res.NotAfter = leaf.NotAfter.UTC().Format(time.RFC3339)

		if sni == "" {
			if discovered := firstUsableName(leaf); discovered != "" {
				res.Host = discovered
				res.Target = net.JoinHostPort(discovered, strconv.Itoa(port))
				verifyHost = discovered
			}
		}
		res.ServerNames = filterUsableSANs(leaf.DNSNames, verifyHost)

		if verifyHost != "" {
			opts := x509.VerifyOptions{Intermediates: x509.NewCertPool()}
			for _, c := range st.PeerCertificates[1:] {
				opts.Intermediates.AddCert(c)
			}
			// The chain is checked without the name first: a publicly trusted
			// certificate for other names still carries usable serverNames.
			res.CertChainValid = leafVerifies(leaf, opts)
			opts.DNSName = verifyHost
			if leafVerifies(leaf, opts) {
				res.CertValid = true
			} else {
				_, verr := leaf.Verify(opts)
				res.Reason = "certificate not trusted: " + verr.Error()
			}
		} else {
			res.Reason = "no usable domain in certificate"
		}
	} else {
		res.Reason = "no certificate presented"
	}

	res.Feasible = res.TLS13 && res.H2 && res.X25519 && res.CertValid
	if !res.Feasible && res.Reason == "" {
		switch {
		case !res.TLS13:
			res.Reason = "server does not negotiate TLS 1.3"
		case !res.H2:
			res.Reason = "server does not negotiate HTTP/2 (h2)"
		case !res.X25519:
			res.Reason = "server did not use X25519 key exchange"
		}
	}
	return res
}

// ScanRealityTarget probes one operator-supplied target. An empty sni falls back
// to the target host; allowPrivate lifts the SSRF guard for this probe only.
func (s *ServerService) ScanRealityTarget(target string, sni string, xver int, allowPrivate bool) (*RealityScanResult, error) {
	host, port, err := splitRealityTarget(target)
	if err != nil {
		return nil, err
	}
	sni = strings.TrimSpace(sni)
	if sni == "" {
		sni = host
	} else if sni, err = netsafe.NormalizeHost(sni); err != nil {
		return nil, common.NewError("invalid SNI: ", err)
	}
	return s.probeRealityAddr(host, port, sni, realityScanTimeout, xver, allowPrivate), nil
}

func parseRealityScanCandidateCSV(csv string) []string {
	var tokens []string
	for raw := range strings.SplitSeq(csv, ",") {
		if t := strings.TrimSpace(raw); t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

// realityScanCandidateTokens returns the operator-configured candidate list,
// falling back to the shipped defaults when the setting is empty or unreadable.
func (s *ServerService) realityScanCandidateTokens() []string {
	csv, err := s.settingService.GetRealityScanCandidates()
	if err != nil {
		logger.Warning("reality scan: reading candidates setting failed:", err)
	} else if tokens := parseRealityScanCandidateCSV(csv); len(tokens) > 0 {
		return tokens
	}
	return append([]string(nil), defaultRealityScanCandidates...)
}

func (s *ServerService) ScanRealityTargets(targetsCSV string) ([]*RealityScanResult, error) {
	tokens := parseRealityScanCandidateCSV(targetsCSV)
	if len(tokens) == 0 {
		tokens = s.realityScanCandidateTokens()
	}

	var tasks []realityProbeTask
	var invalid []*RealityScanResult
	for _, token := range tokens {
		if len(tasks) >= realityScanMaxTotal {
			break
		}
		if strings.Contains(token, "/") {
			ips, err := enumerateCIDR(token, realityDiscoverMaxIPs)
			if err != nil {
				invalid = append(invalid, &RealityScanResult{Target: token, Reason: "invalid CIDR: " + err.Error()})
				continue
			}
			for _, ip := range ips {
				if len(tasks) >= realityScanMaxTotal {
					break
				}
				tasks = append(tasks, realityProbeTask{dialHost: ip, port: 443, timeout: realityDiscoverTimeout, bulk: true})
			}
			continue
		}
		host, port, err := splitRealityTarget(token)
		if err != nil {
			invalid = append(invalid, &RealityScanResult{Target: token, Reason: err.Error()})
			continue
		}
		if net.ParseIP(host) != nil {
			tasks = append(tasks, realityProbeTask{dialHost: host, port: port, timeout: realityDiscoverTimeout})
		} else {
			tasks = append(tasks, realityProbeTask{dialHost: host, port: port, sni: host, timeout: realityScanTimeout})
		}
	}

	probed := make([]*RealityScanResult, len(tasks))
	sem := make(chan struct{}, realityScanConcurrency)
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, tk realityProbeTask) {
			defer wg.Done()
			defer func() { <-sem }()
			// The bulk/CIDR scanner never reaches private ranges: the opt-in
			// there would turn it into an internal network scanner.
			r := s.probeRealityAddr(tk.dialHost, tk.port, tk.sni, tk.timeout, 0, false)
			if tk.bulk && r.TLSVersion == "" {
				return
			}
			probed[idx] = r
		}(i, task)
	}
	wg.Wait()

	results := dedupRealityResults(append(probed, invalid...))
	sortRealityResults(results)
	return results, nil
}

// RealityAutoDiscoverResult summarizes an automatic same-subnet (/24) or
// fallback REALITY target discovery run from this server.
type RealityAutoDiscoverResult struct {
	PublicIP   string               `json:"publicIP" example:"185.10.20.30"`
	SubnetCIDR string               `json:"subnetCIDR" example:"185.10.20.0/24"`
	Source     string               `json:"source" example:"subnet"`
	Mode       string               `json:"mode" example:"strict"`
	Candidates []string             `json:"candidates"`
	Results    []*RealityScanResult `json:"results"`
}

func normalizeRealityDiscoverMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "raw", "unfiltered":
		return "raw"
	case "clean":
		return "clean"
	default:
		return "strict"
	}
}

// publicIPv4Subnet24 returns the /24 CIDR containing ip when ip is a globally
// routable public IPv4 address, or "" otherwise.
func publicIPv4Subnet24(raw string) string {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return ""
	}
	v4 := ip.To4()
	if v4 == nil || netsafe.IsBlockedIP(v4) {
		return ""
	}
	return fmt.Sprintf("%d.%d.%d.0/24", v4[0], v4[1], v4[2])
}

// canonicalRealityCandidate converts a feasible scan result into a clean
// domain:port candidate suitable for realityScanCandidates.
func canonicalRealityCandidate(r *RealityScanResult) string {
	if r == nil || !r.Feasible {
		return ""
	}
	port := r.Port
	if port <= 0 || port > 65535 {
		port = 443
	}
	host := strings.TrimSpace(r.Host)
	if host != "" && net.ParseIP(host) == nil {
		return fmt.Sprintf("%s:%d", strings.ToLower(host), port)
	}
	for _, san := range r.ServerNames {
		s := strings.TrimSpace(san)
		if s != "" && !strings.Contains(s, "*") && net.ParseIP(s) == nil {
			return fmt.Sprintf("%s:%d", strings.ToLower(s), port)
		}
	}
	return ""
}

var blockedInfraSubdomains = map[string]struct{}{
	"mail": {}, "webmail": {}, "smtp": {}, "imap": {}, "pop": {}, "pop3": {},
	"cpanel": {}, "whm": {}, "plesk": {}, "panel": {}, "admin": {},
	"autodiscover": {}, "autoconfig": {}, "ns": {}, "ns1": {}, "ns2": {}, "ns3": {}, "ns4": {},
	"dns": {}, "mx": {}, "mx1": {}, "mx2": {}, "vpn": {}, "proxy": {}, "relay": {},
	"node": {}, "edge": {}, "gw": {}, "gateway": {}, "router": {}, "localhost": {},
}

var blockedInfraSubdomainPrefixes = []string{
	"srv", "vps", "node", "host", "server", "box", "vm", "pod", "gw", "vpn", "proxy", "api",
}

var blockedInfraSubdomainContains = []string{
	"panel", "xui", "marzban", "xray", "vless", "vmess", "trojan", "reality",
	"v2ray", "vpn", "proxy", "tunnel", "chatgpt", "cpanel", "webmail",
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// isNodeSubdomainLabel detects machine-generated node/VPS/panel host labels such
// as "n1", "r4", "s12", "srv73", "vps4", "rusep5", "usout2", or "mainpanel".
func isNodeSubdomainLabel(label string) bool {
	if _, blocked := blockedInfraSubdomains[label]; blocked {
		return true
	}
	for _, kw := range blockedInfraSubdomainContains {
		if strings.Contains(label, kw) {
			return true
		}
	}
	for _, prefix := range blockedInfraSubdomainPrefixes {
		if strings.HasPrefix(label, prefix) && len(label) > len(prefix) {
			next := label[len(prefix)]
			if isASCIIDigit(next) || next == '-' {
				return true
			}
		}
	}
	// Trailing digit on a subdomain label (e.g., rusep5, kolda2, zate1, usout2, n1, r4)
	// is overwhelmingly a server/node farm rather than a genuine public website.
	if len(label) >= 2 && isASCIIDigit(label[len(label)-1]) {
		return true
	}
	return false
}

var trustedFamousRootDomains = map[string]struct{}{
	"apple.com": {}, "icloud.com": {}, "cdn-apple.com": {},
	"google.com": {}, "gstatic.com": {}, "googleapis.com": {},
	"microsoft.com": {}, "live.com": {}, "office.com": {}, "azure.com": {}, "msn.com": {},
	"amazon.com": {}, "amazonaws.com": {}, "cloudfront.net": {},
	"cloudflare.com": {}, "github.com": {}, "githubusercontent.com": {},
	"mozilla.org": {}, "firefox.com": {},
	"nvidia.com": {}, "amd.com": {}, "intel.com": {}, "samsung.com": {}, "sony.com": {},
	"adobe.com": {}, "oracle.com": {}, "cisco.com": {}, "ibm.com": {},
	"akamai.com": {}, "akamaized.net": {}, "fastly.net": {},
	"yahoo.com": {}, "ymail.com": {}, "steampowered.com": {},
	"ubuntu.com": {}, "debian.org": {}, "kernel.org": {},
	"hetzner.com": {}, "ovh.com": {}, "digitalocean.com": {},
}

func isTrustedFamousDomain(host string) bool {
	return isTrustedFamousRoot(registrableDomainKey(host))
}

func isTrustedFamousRoot(root string) bool {
	_, ok := trustedFamousRootDomains[strings.ToLower(strings.TrimSpace(root))]
	return ok
}

// isCleanWebsiteHostname returns true when host looks like a genuine public
// website hostname rather than an IP literal, wildcard, or node/panel subdomain.
func isCleanWebsiteHostname(raw string) bool {
	h := strings.ToLower(strings.TrimSpace(raw))
	if h == "" || strings.Contains(h, "*") || net.ParseIP(h) != nil || !strings.Contains(h, ".") {
		return false
	}
	labels := strings.Split(h, ".")
	if len(labels) < 2 {
		return false
	}
	// Always keep subdomains of well-known global websites (e.g., images.apple.com,
	// dl.google.com, s3.amazonaws.com, aws.amazon.com).
	if isTrustedFamousDomain(h) {
		return true
	}
	// Check root domain label (second from right) for obvious infra/panel patterns.
	rootLabel := labels[len(labels)-2]
	for _, kw := range []string{"panel", "xui", "marzban", "v2ray", "vpn", "proxy", "srv-console"} {
		if strings.Contains(rootLabel, kw) {
			return false
		}
	}
	if len(labels) > 2 {
		sub := labels[0]
		if sub != "www" && isNodeSubdomainLabel(sub) {
			return false
		}
	}
	return true
}

// registrableDomainKey returns the last two DNS labels (e.g., "example.de") so
// subnet discovery keeps at most one target per root domain.
func registrableDomainKey(host string) string {
	labels := strings.Split(strings.ToLower(strings.TrimSpace(host)), ".")
	if len(labels) < 2 {
		return strings.ToLower(strings.TrimSpace(host))
	}
	return labels[len(labels)-2] + "." + labels[len(labels)-1]
}

// verifyRealWebsiteHTTP sends a lightweight HTTPS HEAD / request to domain at
// targetIP:port to confirm it actually serves a real public website (200 HTML
// or a clean non-panel redirect) rather than a 404/403/502 proxy or panel node.
func verifyRealWebsiteHTTP(ctx context.Context, domain, targetIP string, port int) bool {
	reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	dialer := &net.Dialer{Timeout: 2 * time.Second}
	addr := net.JoinHostPort(targetIP, strconv.Itoa(port))
	transport := &http.Transport{
		DialContext: func(dctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(dctx, network, addr)
		},
		TLSClientConfig: &tls.Config{
			ServerName: domain,
			MinVersion: tls.VersionTLS13,
		},
		ForceAttemptHTTP2:     true,
		ResponseHeaderTimeout: 2 * time.Second,
		DisableKeepAlives:     true,
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   2 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodHead, fmt.Sprintf("https://%s/", domain), nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MikroziaHealthCheck/1.0)")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
		if ct == "" || strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml") {
			return true
		}
		return false
	}
	if resp.StatusCode == http.StatusMovedPermanently ||
		resp.StatusCode == http.StatusFound ||
		resp.StatusCode == http.StatusTemporaryRedirect ||
		resp.StatusCode == http.StatusPermanentRedirect {
		loc := strings.ToLower(strings.TrimSpace(resp.Header.Get("Location")))
		for _, badPath := range []string{"/login", "/panel", "/admin", "/dashboard", "/auth", "/sub/"} {
			if strings.Contains(loc, badPath) {
				return false
			}
		}
		return loc != ""
	}
	return false
}

// selectNeighborDomain selects a candidate domain from a neighbor IP's TLS
// certificate according to the requested discovery mode:
//   - "raw":    no hostname filter, no DNS check (returns first valid domain)
//   - "clean":  clean website hostnames only (no DNS / HTTP check)
//   - "strict": clean website hostnames + forward DNS match against subnetNet
//     (optionally keeping well-known global websites when includeFamous=true)
func selectNeighborDomain(
	ctx context.Context,
	r *RealityScanResult,
	targetIP string,
	subnetNet *net.IPNet,
	mode string,
	includeFamous bool,
	lookupIPs func(ctx context.Context, host string) ([]net.IP, error),
) (domain string, sameSubnet bool, famous bool) {
	if r == nil || !r.Feasible {
		return "", false, false
	}

	if mode == "raw" {
		if h := strings.ToLower(strings.TrimSpace(r.Host)); h != "" && !strings.Contains(h, "*") && net.ParseIP(h) == nil {
			return h, false, isTrustedFamousDomain(h)
		}
		for _, san := range r.ServerNames {
			h := strings.ToLower(strings.TrimSpace(san))
			if h != "" && !strings.Contains(h, "*") && net.ParseIP(h) == nil {
				return h, false, isTrustedFamousDomain(h)
			}
		}
		return "", false, false
	}

	seen := make(map[string]struct{})
	var rootAndWWW []string
	var otherClean []string
	addDomain := func(raw string) {
		h := strings.ToLower(strings.TrimSpace(raw))
		if !isCleanWebsiteHostname(h) {
			return
		}
		if _, ok := seen[h]; ok {
			return
		}
		seen[h] = struct{}{}
		labels := strings.Split(h, ".")
		if len(labels) == 2 || (len(labels) == 3 && labels[0] == "www") {
			rootAndWWW = append(rootAndWWW, h)
		} else {
			otherClean = append(otherClean, h)
		}
	}

	if r.Host != "" {
		addDomain(r.Host)
	}
	for _, san := range r.ServerNames {
		addDomain(san)
	}
	ordered := append(rootAndWWW, otherClean...)
	if len(ordered) == 0 {
		return "", false, false
	}

	if mode == "clean" {
		picked := ordered[0]
		isFamous := isTrustedFamousDomain(picked)
		dnsCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		ips, err := lookupIPs(dnsCtx, picked)
		cancel()
		onSubnet := false
		if err == nil {
			for _, ip := range ips {
				v4 := ip.To4()
				if v4 != nil && (v4.String() == targetIP || (subnetNet != nil && subnetNet.Contains(v4))) {
					onSubnet = true
					break
				}
			}
		}
		return picked, onSubnet, isFamous
	}

	// Strict mode: check at most the first 3 clean SANs per neighbor to stay fast on RouterOS.
	if len(ordered) > 3 {
		ordered = ordered[:3]
	}

	var famousFallback string
	for _, d := range ordered {
		isFamous := isTrustedFamousDomain(d)
		dnsCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		ips, err := lookupIPs(dnsCtx, d)
		cancel()
		if err == nil {
			for _, ip := range ips {
				v4 := ip.To4()
				if v4 == nil {
					continue
				}
				if v4.String() == targetIP || (subnetNet != nil && subnetNet.Contains(v4)) {
					return d, true, isFamous
				}
			}
		}
		if includeFamous && isFamous && famousFallback == "" {
			famousFallback = d
		}
	}
	if famousFallback != "" {
		return famousFallback, false, true
	}
	return "", false, false
}

// DiscoverBestRealityTargets scans the server's own public /24 subnet with
// RouterOS-friendly concurrency and early-stop to find low-latency neighbor
// REALITY targets using the requested filter mode ("strict", "clean", "raw")
// and famous-site preservation flag. When no matching neighbors are found, it
// falls back to benchmarking the built-in default candidates from this server.
func (s *ServerService) DiscoverBestRealityTargets(ctx context.Context, mode string, includeFamous bool) (*RealityAutoDiscoverResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.resolvePublicIPs()
	publicIP, _ := s.publicIPs()
	publicIP = strings.TrimSpace(publicIP)
	subnetCIDR := publicIPv4Subnet24(publicIP)

	probe := func(host string, port int, sni string, timeout time.Duration) *RealityScanResult {
		return s.probeRealityAddr(host, port, sni, timeout, 0, false)
	}
	lookupIPs := func(lctx context.Context, host string) ([]net.IP, error) {
		addrs, err := net.DefaultResolver.LookupIPAddr(lctx, host)
		if err != nil {
			return nil, err
		}
		ips := make([]net.IP, 0, len(addrs))
		for _, a := range addrs {
			ips = append(ips, a.IP)
		}
		return ips, nil
	}
	return discoverBestRealityTargetsWithProbe(ctx, publicIP, subnetCIDR, mode, includeFamous, probe, lookupIPs, verifyRealWebsiteHTTP), nil
}

func discoverBestRealityTargetsWithProbe(
	ctx context.Context,
	publicIP string,
	subnetCIDR string,
	mode string,
	includeFamous bool,
	probe func(host string, port int, sni string, timeout time.Duration) *RealityScanResult,
	lookupIPs func(ctx context.Context, host string) ([]net.IP, error),
	verifyWeb func(ctx context.Context, domain, targetIP string, port int) bool,
) *RealityAutoDiscoverResult {
	normalizedMode := normalizeRealityDiscoverMode(mode)
	out := &RealityAutoDiscoverResult{
		PublicIP:   publicIP,
		SubnetCIDR: subnetCIDR,
		Source:     "fallback",
		Mode:       normalizedMode,
		Candidates: []string{},
		Results:    []*RealityScanResult{},
	}

	if subnetCIDR != "" {
		_, subnetNet, parseErr := net.ParseCIDR(subnetCIDR)
		if ips, err := enumerateCIDR(subnetCIDR, realityDiscoverMaxIPs); parseErr == nil && err == nil && len(ips) > 0 {
			scanCtx, cancel := context.WithCancel(ctx)
			defer cancel()

			var foundCount atomic.Int32
			var mu sync.Mutex
			seenRoots := make(map[string]struct{})
			var subnetResults []*RealityScanResult

			sem := make(chan struct{}, realityAutoDiscoverConcurrency)
			var wg sync.WaitGroup

		scanLoop:
			for _, ip := range ips {
				if ip == publicIP {
					continue
				}
				select {
				case <-scanCtx.Done():
					break scanLoop
				case sem <- struct{}{}:
				}
				if scanCtx.Err() != nil {
					<-sem
					break scanLoop
				}
				wg.Add(1)
				go func(targetIP string) {
					defer wg.Done()
					defer func() { <-sem }()
					if scanCtx.Err() != nil {
						return
					}
					r := probe(targetIP, 443, "", realityAutoDiscoverTimeout)
					if r == nil || !r.Feasible {
						return
					}
					domain, sameSubnet, famous := selectNeighborDomain(scanCtx, r, targetIP, subnetNet, normalizedMode, includeFamous, lookupIPs)
					if domain == "" {
						return
					}
					port := r.Port
					if port <= 0 || port > 65535 {
						port = 443
					}
					if normalizedMode == "strict" && sameSubnet && !famous && verifyWeb != nil && !verifyWeb(scanCtx, domain, targetIP, port) {
						return
					}
					// When a clean/famous domain is discovered via an off-subnet forwarder,
					// verify it directly from this server so feasibility and latency reflect
					// dialing the actual target rather than a neighbor's relay.
					if normalizedMode != "raw" && !sameSubnet {
						direct := probe(domain, port, domain, realityDiscoverTimeout)
						if direct == nil || !direct.Feasible {
							return
						}
						r = direct
					}
					r.Host = domain
					r.Target = fmt.Sprintf("%s:%d", domain, port)
					r.SameSubnet = sameSubnet
					r.Famous = famous

					mu.Lock()
					if normalizedMode != "raw" {
						rootKey := registrableDomainKey(domain)
						if _, dup := seenRoots[rootKey]; dup {
							mu.Unlock()
							return
						}
						seenRoots[rootKey] = struct{}{}
					}
					subnetResults = append(subnetResults, r)
					mu.Unlock()
					// In strict mode, do not let off-subnet famous bonuses stop the /24
					// scan before genuine same-subnet neighbors at higher IPs are reached.
					if normalizedMode != "strict" || sameSubnet {
						if int(foundCount.Add(1)) >= realityAutoDiscoverTargetGoal {
							cancel()
						}
					}
				}(ip)
			}
			wg.Wait()

			if len(subnetResults) > 0 {
				deduped := dedupRealityResults(subnetResults)
				sortDiscoverRealityResults(deduped)
				if len(deduped) > realityAutoDiscoverTargetGoal {
					deduped = deduped[:realityAutoDiscoverTargetGoal]
				}
				out.Source = "subnet"
				out.Results = deduped
				for _, r := range deduped {
					if r.Target != "" {
						out.Candidates = append(out.Candidates, r.Target)
					}
				}
				return out
			}
		}
	}

	// Fallback: benchmark default candidates from this server and rank by latency.
	fallbackResults := make([]*RealityScanResult, len(defaultRealityScanCandidates))
	sem := make(chan struct{}, realityAutoDiscoverConcurrency)
	var wg sync.WaitGroup
	for i, token := range defaultRealityScanCandidates {
		host, port, err := splitRealityTarget(token)
		if err != nil {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, h string, p int) {
			defer wg.Done()
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			fallbackResults[idx] = probe(h, p, h, realityDiscoverTimeout)
		}(i, host, port)
	}
	wg.Wait()

	var feasible []*RealityScanResult
	for _, r := range dedupRealityResults(fallbackResults) {
		if r.Feasible {
			feasible = append(feasible, r)
		}
	}
	sortRealityResults(feasible)
	out.Source = "fallback"
	out.Results = feasible
	for _, r := range feasible {
		if cand := canonicalRealityCandidate(r); cand != "" {
			r.Famous = isTrustedFamousDomain(cand)
			out.Candidates = append(out.Candidates, cand)
		}
	}
	return out
}

func dedupRealityResults(results []*RealityScanResult) []*RealityScanResult {
	best := make(map[string]*RealityScanResult)
	order := make([]string, 0, len(results))
	for _, r := range results {
		if r == nil {
			continue
		}
		if ex, ok := best[r.Target]; !ok {
			best[r.Target] = r
			order = append(order, r.Target)
		} else if betterRealityResult(r, ex) {
			best[r.Target] = r
		}
	}
	out := make([]*RealityScanResult, 0, len(order))
	for _, k := range order {
		out = append(out, best[k])
	}
	return out
}

func betterRealityResult(a, b *RealityScanResult) bool {
	if a.Feasible != b.Feasible {
		return a.Feasible
	}
	return a.LatencyMs > 0 && (b.LatencyMs == 0 || a.LatencyMs < b.LatencyMs)
}

func sortRealityResults(results []*RealityScanResult) {
	slices.SortStableFunc(results, func(a, b *RealityScanResult) int {
		if a.Feasible != b.Feasible {
			if a.Feasible {
				return -1
			}
			return 1
		}
		return a.LatencyMs - b.LatencyMs
	})
}

func sortDiscoverRealityResults(results []*RealityScanResult) {
	slices.SortStableFunc(results, func(a, b *RealityScanResult) int {
		if a.Feasible != b.Feasible {
			if a.Feasible {
				return -1
			}
			return 1
		}
		if a.SameSubnet != b.SameSubnet {
			if a.SameSubnet {
				return -1
			}
			return 1
		}
		return a.LatencyMs - b.LatencyMs
	})
}

// writeProxyProtocolHeader emits a PROXY protocol header describing the local
// connection so a target that requires it (Nginx `proxy_protocol`, matching a
// REALITY inbound's xver) accepts the probe instead of resetting it. xver 1
// sends the human-readable v1 header; xver 2 sends the binary v2 header. The
// addresses come from the already-dialed connection, so they are always a
// consistent, real (src, dst) pair.
func writeProxyProtocolHeader(conn net.Conn, xver int) error {
	local, lok := conn.LocalAddr().(*net.TCPAddr)
	remote, rok := conn.RemoteAddr().(*net.TCPAddr)
	if !lok || !rok {
		return fmt.Errorf("connection has no TCP addresses")
	}
	if xver >= 2 {
		return writeProxyProtocolV2(conn, local, remote)
	}
	return writeProxyProtocolV1(conn, local, remote)
}

func writeProxyProtocolV1(conn net.Conn, local, remote *net.TCPAddr) error {
	fam := "TCP4"
	if local.IP.To4() == nil || remote.IP.To4() == nil {
		fam = "TCP6"
	}
	header := fmt.Sprintf("PROXY %s %s %s %d %d\r\n", fam, local.IP.String(), remote.IP.String(), local.Port, remote.Port)
	_, err := conn.Write([]byte(header))
	return err
}

func writeProxyProtocolV2(conn net.Conn, local, remote *net.TCPAddr) error {
	buf := []byte{0x0D, 0x0A, 0x0D, 0x0A, 0x00, 0x0D, 0x0A, 0x51, 0x55, 0x49, 0x54, 0x0A}
	buf = append(buf, 0x21)

	src4, dst4 := local.IP.To4(), remote.IP.To4()
	if src4 != nil && dst4 != nil {
		buf = append(buf, 0x11)
		buf = append(buf, 0x00, 12)
		buf = append(buf, src4...)
		buf = append(buf, dst4...)
		buf = append(buf, byte(local.Port>>8), byte(local.Port))
		buf = append(buf, byte(remote.Port>>8), byte(remote.Port))
	} else {
		buf = append(buf, 0x21)
		buf = append(buf, 0x00, 36)
		buf = append(buf, local.IP.To16()...)
		buf = append(buf, remote.IP.To16()...)
		buf = append(buf, byte(local.Port>>8), byte(local.Port))
		buf = append(buf, byte(remote.Port>>8), byte(remote.Port))
	}
	_, err := conn.Write(buf)
	return err
}
