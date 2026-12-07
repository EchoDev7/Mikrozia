package insight

import "testing"

func TestParseNFConntrackLine(t *testing.T) {
	tracked := map[string]bool{"udp:443": true, "tcp:443": true}

	unrepliedLine := "ipv4 2 udp 17 28 src=5.120.10.22 dst=13.49.5.18 sport=51234 dport=443 packets=4 bytes=384 [UNREPLIED] src=13.49.5.18 dst=5.120.10.22 sport=443 dport=51234 packets=0 bytes=0 mark=0 use=2"
	s, ok := parseNFConntrackLine(unrepliedLine, tracked)
	if !ok {
		t.Fatalf("expected udp unreplied line to parse")
	}
	if s.SrcIP != "5.120.10.22" || s.DstPort != 443 || !s.Unreplied || s.Healthy {
		t.Fatalf("unexpected unreplied sample: %+v", s)
	}

	estLine := "ipv4 2 tcp 6 431999 ESTABLISHED src=2.144.8.9 dst=13.49.5.18 sport=60123 dport=443 packets=18 bytes=14200 src=13.49.5.18 dst=2.144.8.9 sport=443 dport=60123 packets=22 bytes=45000 [ASSURED] mark=0 use=2"
	s2, ok := parseNFConntrackLine(estLine, tracked)
	if !ok {
		t.Fatalf("expected tcp established line to parse")
	}
	if !s2.Healthy || s2.SrcIP != "2.144.8.9" || s2.Bytes != 59200 {
		t.Fatalf("unexpected established sample: %+v", s2)
	}
}

func TestParseProcTCPLine(t *testing.T) {
	tracked := map[string]bool{"tcp:443": true}
	// 01BB = 443; remote 160A7805 (LE) = 5.120.10.22; state 01 = ESTABLISHED
	estLine := "   0: 1205310D:01BB 160A7805:C350 01 00000000:00000000 00:00000000 00000000 0 0 12345"
	s, ok := parseProcTCPLine(estLine, false, tracked)
	if !ok || !s.Healthy || s.SrcIP != "5.120.10.22" || s.DstPort != 443 {
		t.Fatalf("unexpected tcp est parse: ok=%v s=%+v", ok, s)
	}

	// state 03 = SYN_RECV (early drop / half-open)
	synLine := "   1: 1205310D:01BB 160A7805:C351 03 00000000:00000000 00:00000000 00000000 0 0 12346"
	s2, ok := parseProcTCPLine(synLine, false, tracked)
	if !ok || !s2.EarlyDrop || s2.Healthy {
		t.Fatalf("unexpected tcp syn_recv parse: ok=%v s=%+v", ok, s2)
	}
}
