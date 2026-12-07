package service

import (
	"context"
	"crypto/tls"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestTLSVersionName(t *testing.T) {
	cases := map[uint16]string{
		tls.VersionTLS13: "1.3",
		tls.VersionTLS12: "1.2",
		tls.VersionTLS11: "1.1",
		tls.VersionTLS10: "1.0",
		0:                "unknown",
	}
	for in, want := range cases {
		if got := tlsVersionName(in); got != want {
			t.Errorf("tlsVersionName(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestRealityCurveName(t *testing.T) {
	cases := map[tls.CurveID]string{
		tls.X25519:         "X25519",
		tls.X25519MLKEM768: "X25519MLKEM768",
		tls.CurveP256:      "P-256",
		0:                  "",
	}
	for in, want := range cases {
		if got := realityCurveName(in); got != want {
			t.Errorf("realityCurveName(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestFilterUsableSANs(t *testing.T) {
	got := filterUsableSANs([]string{"example.com", "*.example.com", "", " a.com "}, "")
	want := []string{"example.com", "a.com"}
	if len(got) != len(want) {
		t.Fatalf("filterUsableSANs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("filterUsableSANs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSplitRealityTarget(t *testing.T) {
	okCases := []struct {
		in       string
		wantHost string
		wantPort int
	}{
		{"example.com", "example.com", 443},
		{"example.com:8443", "example.com", 8443},
		{"1.1.1.1:443", "1.1.1.1", 443},
	}
	for _, c := range okCases {
		host, port, err := splitRealityTarget(c.in)
		if err != nil {
			t.Errorf("splitRealityTarget(%q) unexpected error: %v", c.in, err)
			continue
		}
		if host != c.wantHost || port != c.wantPort {
			t.Errorf("splitRealityTarget(%q) = (%q, %d), want (%q, %d)", c.in, host, port, c.wantHost, c.wantPort)
		}
	}

	badCases := []string{"", "  ", "example.com:0", "example.com:70000", "bad host!"}
	for _, in := range badCases {
		if _, _, err := splitRealityTarget(in); err == nil {
			t.Errorf("splitRealityTarget(%q) expected error, got nil", in)
		}
	}
}

func TestScanRealityTargetInputValidation(t *testing.T) {
	if _, err := (&ServerService{}).ScanRealityTarget("", "", 0, false); err == nil {
		t.Error("ScanRealityTarget(empty) expected error, got nil")
	}
}

func TestScanRealityTargetBlocksPrivate(t *testing.T) {
	res, err := (&ServerService{}).ScanRealityTarget("127.0.0.1:443", "", 0, false)
	if err != nil {
		t.Fatalf("ScanRealityTarget(loopback) unexpected error: %v", err)
	}
	if res.Feasible {
		t.Error("ScanRealityTarget(loopback) should not be feasible")
	}
	if res.Reason == "" {
		t.Error("ScanRealityTarget(loopback) should set a reason")
	}
}

func TestScanRealityTargetsHandlesPrivateAndBadInput(t *testing.T) {
	results, err := (&ServerService{}).ScanRealityTargets("127.0.0.1:443,10.0.0.1:443,bad host!")
	if err != nil {
		t.Fatalf("ScanRealityTargets unexpected error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("ScanRealityTargets returned %d results, want 3", len(results))
	}
	for _, r := range results {
		if r.Feasible {
			t.Errorf("result %q unexpectedly feasible", r.Target)
		}
	}
}

func TestWriteProxyProtocolV1(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()

	local := &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 51234}
	remote := &net.TCPAddr{IP: net.ParseIP("203.0.113.5"), Port: 443}

	got := make(chan string, 1)
	go func() {
		buf := make([]byte, 128)
		n, _ := server.Read(buf)
		got <- string(buf[:n])
	}()

	if err := writeProxyProtocolV1(client, local, remote); err != nil {
		t.Fatalf("writeProxyProtocolV1: %v", err)
	}
	line := <-got
	want := "PROXY TCP4 192.0.2.10 203.0.113.5 51234 443\r\n"
	if line != want {
		t.Fatalf("v1 header = %q, want %q", line, want)
	}
}

func TestWriteProxyProtocolV2Signature(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()

	local := &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 51234}
	remote := &net.TCPAddr{IP: net.ParseIP("203.0.113.5"), Port: 443}

	got := make(chan []byte, 1)
	go func() {
		buf := make([]byte, 128)
		n, _ := server.Read(buf)
		got <- append([]byte(nil), buf[:n]...)
	}()

	if err := writeProxyProtocolV2(client, local, remote); err != nil {
		t.Fatalf("writeProxyProtocolV2: %v", err)
	}
	hdr := <-got
	sig := []byte{0x0D, 0x0A, 0x0D, 0x0A, 0x00, 0x0D, 0x0A, 0x51, 0x55, 0x49, 0x54, 0x0A}
	if len(hdr) < 16 || string(hdr[:12]) != string(sig) {
		t.Fatalf("v2 header missing the protocol signature: %v", hdr)
	}
	if hdr[12] != 0x21 {
		t.Fatalf("v2 version/command byte = 0x%02x, want 0x21", hdr[12])
	}
	if hdr[13] != 0x11 {
		t.Fatalf("v2 family/protocol byte = 0x%02x, want 0x11 (TCP over IPv4)", hdr[13])
	}
}

func TestParseRealityScanCandidateCSV(t *testing.T) {
	got := parseRealityScanCandidateCSV(" a.com:443 , ,b.com:8443 ")
	want := []string{"a.com:443", "b.com:8443"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if tokens := parseRealityScanCandidateCSV("  , "); len(tokens) != 0 {
		t.Fatalf("empty CSV should yield no tokens, got %v", tokens)
	}
}

func TestPublicIPv4Subnet24(t *testing.T) {
	if got := publicIPv4Subnet24("185.10.20.30"); got != "185.10.20.0/24" {
		t.Fatalf("publicIPv4Subnet24(public) = %q, want 185.10.20.0/24", got)
	}
	for _, bad := range []string{"", "N/A", "127.0.0.1", "10.0.0.5", "192.168.1.10", "172.17.0.2", "2001:db8::1"} {
		if got := publicIPv4Subnet24(bad); got != "" {
			t.Errorf("publicIPv4Subnet24(%q) = %q, want empty", bad, got)
		}
	}
}

func TestCanonicalRealityCandidate(t *testing.T) {
	if got := canonicalRealityCandidate(&RealityScanResult{
		Feasible: true,
		Host:     "Example.DE",
		Port:     443,
	}); got != "example.de:443" {
		t.Fatalf("domain host = %q, want example.de:443", got)
	}
	if got := canonicalRealityCandidate(&RealityScanResult{
		Feasible:    true,
		Host:        "185.10.20.4",
		Port:        443,
		ServerNames: []string{"*.wild.de", "clean.de"},
	}); got != "clean.de:443" {
		t.Fatalf("ip host with SAN = %q, want clean.de:443", got)
	}
	if got := canonicalRealityCandidate(&RealityScanResult{
		Feasible: false,
		Host:     "bad.de",
		Port:     443,
	}); got != "" {
		t.Fatalf("infeasible result = %q, want empty", got)
	}
}

func TestIsCleanWebsiteHostname(t *testing.T) {
	for _, good := range []string{
		"example.de",
		"www.company.com",
		"shop.brand.org",
		"dl.google.com",
		"images.apple.com",
		"s3.amazonaws.com",
		"cdn2.cloudflare.com",
	} {
		if !isCleanWebsiteHostname(good) {
			t.Errorf("isCleanWebsiteHostname(%q) = false, want true", good)
		}
	}
	for _, bad := range []string{
		"",
		"*.example.com",
		"185.10.20.5",
		"srv73.srv-console.com",
		"n1.esimcheck.stream",
		"r4.shoping.stream",
		"rusep5.api5-max.ru",
		"kolda2.api5-max.ru",
		"usout2.orenguru.ru",
		"mainpanel.saforia.ir",
		"chatgpt.speed4nextshop.ir",
		"vps12.host.net",
		"cpanel.example.com",
		"webmail.example.com",
		"mail.example.com",
		"api5-max.ru.example.com",
	} {
		if isCleanWebsiteHostname(bad) {
			t.Errorf("isCleanWebsiteHostname(%q) = true, want false", bad)
		}
	}
}

func TestDiscoverBestRealityTargetsSubnetAndFallback(t *testing.T) {
	alwaysWeb := func(_ context.Context, _, _ string, _ int) bool { return true }

	t.Run("subnet discovery verifies forward DNS, ranks by latency, deduplicates root domain, and stops early", func(t *testing.T) {
		var probes atomic.Int32
		res := discoverBestRealityTargetsWithProbe(
			context.Background(),
			"185.10.20.30",
			"185.10.20.0/24",
			"strict",
			true,
			func(host string, port int, _ string, _ time.Duration) *RealityScanResult {
				n := int(probes.Add(1))
				if host == "185.10.20.30" {
					t.Errorf("should skip server's own public IP")
				}
				return &RealityScanResult{
					Target:      host + ":443",
					Host:        host,
					IP:          host,
					Port:        port,
					Feasible:    true,
					ServerNames: []string{"site-" + strings.ReplaceAll(host, ".", "-") + ".de"},
					LatencyMs:   50 - (n % 20),
				}
			},
			func(_ context.Context, _ string) ([]net.IP, error) {
				return []net.IP{net.ParseIP("185.10.20.99")}, nil
			},
			alwaysWeb,
		)
		if res.Source != "subnet" {
			t.Fatalf("source = %q, want subnet", res.Source)
		}
		if len(res.Candidates) != realityAutoDiscoverTargetGoal {
			t.Fatalf("len(candidates) = %d, want %d", len(res.Candidates), realityAutoDiscoverTargetGoal)
		}
		if int(probes.Load()) >= 100 {
			t.Fatalf("expected early-stop well below 100 probes, got %d", probes.Load())
		}
		for i := 1; i < len(res.Results); i++ {
			if res.Results[i-1].LatencyMs > res.Results[i].LatencyMs {
				t.Fatalf("results not sorted by latency: %d > %d", res.Results[i-1].LatencyMs, res.Results[i].LatencyMs)
			}
		}
	})

	t.Run("rejects forwarded REALITY certs, node subdomains, and non-website HTTP 404/panel endpoints", func(t *testing.T) {
		res := discoverBestRealityTargetsWithProbe(
			context.Background(),
			"107.161.168.10",
			"107.161.168.0/24",
			"strict",
			false,
			func(host string, port int, sni string, _ time.Duration) *RealityScanResult {
				if sni == "" {
					return &RealityScanResult{
						Target:      host + ":443",
						Host:        host,
						IP:          host,
						Port:        port,
						Feasible:    true,
						ServerNames: []string{"aparat.com", "srv73.srv-console.com", "blanknode.org"},
						LatencyMs:   15,
					}
				}
				return &RealityScanResult{
					Target:    host + ":443",
					Host:      host,
					Port:      port,
					Feasible:  true,
					LatencyMs: 25,
				}
			},
			func(_ context.Context, domain string) ([]net.IP, error) {
				if domain == "aparat.com" {
					return []net.IP{net.ParseIP("5.200.200.200")}, nil
				}
				return []net.IP{net.ParseIP("107.161.168.99")}, nil
			},
			func(_ context.Context, domain, _ string, _ int) bool {
				// Simulate blanknode.org returning 404/non-website on HEAD /
				return domain != "blanknode.org"
			},
		)
		if res.Source != "fallback" {
			t.Fatalf("source = %q, want fallback when all /24 certs fail DNS/cleanliness/HTTP check", res.Source)
		}
		for _, c := range res.Candidates {
			if strings.Contains(c, "aparat.com") || strings.Contains(c, "srv73") || strings.Contains(c, "blanknode.org") {
				t.Fatalf("unexpected unverified/infra/non-web candidate leaked: %q", c)
			}
		}
	})

	t.Run("supports raw, clean, and strict+includeFamous modes with direct verification and /24 priority", func(t *testing.T) {
		probeFn := func(host string, port int, _ string, _ time.Duration) *RealityScanResult {
			switch host {
			case "107.161.168.1":
				return &RealityScanResult{Target: host + ":443", Host: host, IP: host, Port: port, Feasible: true, ServerNames: []string{"srv73.srv-console.com"}, LatencyMs: 10}
			case "107.161.168.2":
				// Neighbor forwarder reports 500ms proxy latency for images.apple.com.
				return &RealityScanResult{Target: host + ":443", Host: host, IP: host, Port: port, Feasible: true, ServerNames: []string{"images.apple.com"}, LatencyMs: 500}
			case "107.161.168.247":
				return &RealityScanResult{Target: host + ":443", Host: host, IP: host, Port: port, Feasible: true, ServerNames: []string{"cleanweb.org"}, LatencyMs: 25}
			case "images.apple.com":
				// Direct probe returns the actual server->apple.com latency (18ms) rather than 500ms.
				return &RealityScanResult{Target: "images.apple.com:443", Host: "images.apple.com", IP: "17.1.2.3", Port: port, Feasible: true, LatencyMs: 18}
			}
			return &RealityScanResult{Target: host + ":443", Host: host, IP: host, Port: port, Feasible: false}
		}
		lookupFn := func(_ context.Context, domain string) ([]net.IP, error) {
			if domain == "cleanweb.org" {
				return []net.IP{net.ParseIP("107.161.168.247")}, nil
			}
			return []net.IP{net.ParseIP("17.1.2.3")}, nil
		}

		rawRes := discoverBestRealityTargetsWithProbe(context.Background(), "107.161.168.10", "107.161.168.0/24", "raw", true, probeFn, lookupFn, alwaysWeb)
		if rawRes.Source != "subnet" || len(rawRes.Candidates) != 3 {
			t.Fatalf("raw mode should keep all 3 unfiltered TLS 1.3 hits, got source=%q candidates=%v", rawRes.Source, rawRes.Candidates)
		}

		cleanRes := discoverBestRealityTargetsWithProbe(context.Background(), "107.161.168.10", "107.161.168.0/24", "clean", true, probeFn, lookupFn, alwaysWeb)
		if cleanRes.Source != "subnet" || len(cleanRes.Candidates) != 2 || cleanRes.Candidates[0] != "cleanweb.org:443" {
			t.Fatalf("clean mode should rank /24 neighbor cleanweb.org:443 first and keep direct-verified images.apple.com, got %v", cleanRes.Candidates)
		}

		strictFamous := discoverBestRealityTargetsWithProbe(context.Background(), "107.161.168.10", "107.161.168.0/24", "strict", true, probeFn, lookupFn, alwaysWeb)
		if strictFamous.Source != "subnet" || len(strictFamous.Results) != 2 {
			t.Fatalf("strict+includeFamous should keep cleanweb.org (/24) and images.apple.com (direct 18ms), got %+v", strictFamous.Results)
		}
		if !strictFamous.Results[0].SameSubnet || strictFamous.Results[0].Target != "cleanweb.org:443" {
			t.Fatalf("strict should rank sameSubnet target first even if famous direct latency is lower, got %+v", strictFamous.Results[0])
		}
		if strictFamous.Results[1].Target != "images.apple.com:443" || !strictFamous.Results[1].Famous || strictFamous.Results[1].SameSubnet || strictFamous.Results[1].LatencyMs != 18 {
			t.Fatalf("famous target should report direct-probed latency 18ms, got %+v", strictFamous.Results[1])
		}
	})

	t.Run("falls back to default list benchmark when subnet has no feasible targets", func(t *testing.T) {
		res := discoverBestRealityTargetsWithProbe(
			context.Background(),
			"185.10.20.30",
			"185.10.20.0/24",
			"strict",
			true,
			func(host string, port int, sni string, _ time.Duration) *RealityScanResult {
				if sni == "" {
					return &RealityScanResult{Target: host + ":443", Host: host, Port: port, Feasible: false}
				}
				latency := 40
				if host == "dl.google.com" {
					latency = 5
				}
				return &RealityScanResult{
					Target:    host + ":443",
					Host:      host,
					Port:      port,
					Feasible:  true,
					LatencyMs: latency,
				}
			},
			func(_ context.Context, _ string) ([]net.IP, error) {
				return nil, nil
			},
			alwaysWeb,
		)
		if res.Source != "fallback" {
			t.Fatalf("source = %q, want fallback", res.Source)
		}
		if len(res.Candidates) == 0 || res.Candidates[0] != "dl.google.com:443" {
			t.Fatalf("expected fastest fallback candidate dl.google.com:443 first, got %v", res.Candidates)
		}
	})
}

func TestFilterUsableSANsPrioritizesPreferredAndDropsObscure(t *testing.T) {
	awsCertSANs := []string{
		"*.aws.amazon.com",
		"1.aws-lbr.amazonaws.com",
		"aws-us-west-2.amazon.com",
		"amazonaws-china.com",
		"www.amazonaws-china.com",
		"aws.amazon.com",
		"www.aws.amazon.com",
		"aws-us-east-1.amazon.com",
	}

	got := filterUsableSANs(awsCertSANs, "aws.amazon.com")
	if len(got) != 2 || got[0] != "aws.amazon.com" || got[1] != "www.aws.amazon.com" {
		t.Fatalf("preferred host should come first with only clean www sibling, got %v", got)
	}

	gotNoPref := filterUsableSANs(awsCertSANs, "")
	for _, s := range gotNoPref {
		if s == "1.aws-lbr.amazonaws.com" || s == "amazonaws-china.com" || s == "aws-us-west-2.amazon.com" {
			t.Fatalf("obscure SAN %q should have been filtered out, got %v", s, gotNoPref)
		}
	}
	if len(gotNoPref) == 0 || gotNoPref[0] != "aws.amazon.com" {
		t.Fatalf("expected clean SAN aws.amazon.com first without preference, got %v", gotNoPref)
	}

	// Fallback when a certificate only contains obscure/numeric SANs: never return empty.
	onlyObscure := filterUsableSANs([]string{"1.origin.example.com"}, "")
	if len(onlyObscure) != 1 || onlyObscure[0] != "1.origin.example.com" {
		t.Fatalf("expected fallback to usable SANs when all are obscure, got %v", onlyObscure)
	}
}

func TestDefaultXrayConfigDirectOutboundUsesIPv4v6(t *testing.T) {
	if !strings.Contains(xrayTemplateConfig, `"domainStrategy": "UseIPv4v6"`) {
		t.Fatalf("expected default direct outbound in config.json to set sockopt domainStrategy UseIPv4v6")
	}
}
