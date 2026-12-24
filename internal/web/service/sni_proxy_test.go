package service

import (
	"bytes"
	"crypto/tls"
	"io"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func buildTestClientHello(t *testing.T, serverName string) []byte {
	t.Helper()
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	captured := make(chan []byte, 1)
	go func() {
		defer close(captured)
		_ = server.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 4096)
		n, _ := server.Read(buf)
		captured <- append([]byte(nil), buf[:n]...)
		_ = server.Close()
	}()

	go func() {
		tc := tls.Client(client, &tls.Config{
			ServerName:         serverName,
			InsecureSkipVerify: true,
		})
		_ = tc.Handshake()
		_ = tc.Close()
	}()

	raw := <-captured
	if len(raw) == 0 {
		t.Fatalf("failed to capture TLS ClientHello for %s", serverName)
	}
	return raw
}

func TestSniProxy_PeekTLSClientHelloSNI(t *testing.T) {
	raw := buildTestClientHello(t, "store.playstation.com")
	sni, peeked, err := peekTLSClientHelloSNI(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("peekTLSClientHelloSNI failed: %v", err)
	}
	if sni != "store.playstation.com" {
		t.Fatalf("expected SNI store.playstation.com, got %q", sni)
	}
	if !bytes.Equal(peeked, raw) {
		t.Fatalf("peeked bytes length %d != raw length %d (replay would corrupt handshake)", len(peeked), len(raw))
	}
}

func TestSniProxy_PeekHTTPHost(t *testing.T) {
	req := "GET /v1/models HTTP/1.1\r\nHost: api.openai.com:80\r\nUser-Agent: test\r\n\r\nhello"
	host, peeked, err := peekHTTPHost(strings.NewReader(req))
	if err != nil {
		t.Fatalf("peekHTTPHost failed: %v", err)
	}
	if normalizeProxyHost(host) != "api.openai.com" {
		t.Fatalf("expected normalized host api.openai.com, got %q", host)
	}
	if string(peeked) != req {
		t.Fatalf("expected exact replayed request %q, got %q", req, string(peeked))
	}
}

func TestSniProxy_AllowlistAndSSRFGuard(t *testing.T) {
	p := NewSniProxyService()
	p.UpdatePolicy(
		[]string{"127.0.0.1", "192.168.1.0/24", "5.120.10.20"},
		[]string{"*.playstation.net", "api.openai.com"},
		[]string{"1.1.1.1", "https://dns.google/dns-query"},
		[]string{"136.148.77.85"},
	)

	if !p.isDomainAllowed("auth.api.playstation.net") {
		t.Fatal("expected wildcard subdomain auth.api.playstation.net to be allowed")
	}
	if !p.isDomainAllowed("playstation.net") {
		t.Fatal("expected apex playstation.net to be allowed")
	}
	if !p.isDomainAllowed("API.OPENAI.COM:443") {
		t.Fatal("expected exact domain api.openai.com to be allowed")
	}
	if p.isDomainAllowed("www.apple.com") {
		t.Fatal("expected non-rewritten domain www.apple.com to be rejected")
	}

	if !p.isClientAllowed(&net.TCPAddr{IP: net.ParseIP("192.168.1.55"), Port: 54321}) {
		t.Fatal("expected 192.168.1.55 in CIDR to be allowed")
	}
	if !p.isClientAllowed(&net.TCPAddr{IP: net.ParseIP("5.120.10.20"), Port: 54321}) {
		t.Fatal("expected exact client IP 5.120.10.20 to be allowed")
	}
	if p.isClientAllowed(&net.TCPAddr{IP: net.ParseIP("8.8.4.4"), Port: 54321}) {
		t.Fatal("expected unauthorized IP 8.8.4.4 to be rejected")
	}

	selfIPs := map[netip.Addr]struct{}{netip.MustParseAddr("136.148.77.85"): {}}
	for _, bad := range []string{"127.0.0.1", "10.0.0.1", "172.16.10.2", "192.168.88.1", "100.64.0.5", "136.148.77.85"} {
		if isPublicProxyTargetIP(netip.MustParseAddr(bad), selfIPs) {
			t.Fatalf("expected SSRF guard to reject %s", bad)
		}
	}
	if !isPublicProxyTargetIP(netip.MustParseAddr("1.1.1.1"), selfIPs) {
		t.Fatal("expected public IP 1.1.1.1 to pass SSRF guard")
	}
}

func TestSniProxy_Shared443FallbackRelaysNonRewriteSNI(t *testing.T) {
	// Start a mock local Xray REALITY fallback server that echoes back what it receives.
	fallbackLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen fallback: %v", err)
	}
	defer fallbackLn.Close()

	receivedCh := make(chan []byte, 1)
	go func() {
		conn, aErr := fallbackLn.Accept()
		if aErr != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 4096)
		n, _ := conn.Read(buf)
		receivedCh <- append([]byte(nil), buf[:n]...)
		_, _ = conn.Write([]byte("FALLBACK_OK"))
	}()

	p := NewSniProxyService()
	p.UpdatePolicy([]string{"127.0.0.1"}, []string{"*.playstation.net"}, []string{"1.1.1.1"}, nil)

	// Pick an ephemeral free port for the SNI Proxy HTTPS demux listener.
	tmpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	demuxPort := tmpLn.Addr().(*net.TCPAddr).Port
	_ = tmpLn.Close()

	st := DefaultSmartDnsSettings()
	st.SniProxyEnabled = true
	st.SniProxyMode = "shared_443"
	st.SniProxyHttpPort = 0 // disable HTTP for this unit test
	st.SniProxyHttpsPort = demuxPort
	st.SniProxyFallbackAddr = fallbackLn.Addr().String()

	if err := p.Start(st, nil); err != nil {
		t.Fatalf("SNI Proxy Start failed: %v", err)
	}
	defer p.Stop()

	// Send a real TLS ClientHello for www.apple.com (NOT in rewrite allowlist -> must fallback!).
	rawHello := buildTestClientHello(t, "www.apple.com")
	c, err := net.DialTimeout("tcp", p.httpsListen, 2*time.Second)
	if err != nil {
		t.Fatalf("dial SNI proxy failed: %v", err)
	}
	defer c.Close()

	if _, err := c.Write(rawHello); err != nil {
		t.Fatalf("write ClientHello failed: %v", err)
	}
	resp, err := io.ReadAll(io.LimitReader(c, 32))
	if err != nil {
		t.Fatalf("read fallback response failed: %v", err)
	}
	if string(resp) != "FALLBACK_OK" {
		t.Fatalf("expected FALLBACK_OK from local fallback, got %q", string(resp))
	}

	gotHello := <-receivedCh
	if !bytes.Equal(gotHello, rawHello) {
		t.Fatalf("fallback did not receive exact original ClientHello bytes (got %d vs %d)", len(gotHello), len(rawHello))
	}

	status := p.Status(st, nil)
	if status.EffectiveMode != "shared_443" || status.TotalFallback != 1 {
		t.Fatalf("expected shared_443 with TotalFallback=1, got mode=%s fallback=%d", status.EffectiveMode, status.TotalFallback)
	}
}
