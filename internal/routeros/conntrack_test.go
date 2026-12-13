package routeros

import (
	"bufio"
	"context"
	"net"
	"testing"
)

func TestReadConntrackSummary(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		for {
			words, err := readSentence(r)
			if err != nil || len(words) == 0 {
				return
			}
			switch words[0] {
			case "/login":
				_ = writeSentence(conn, []string{"!done"})
			case "/ip/firewall/connection/print":
				// 1. Healthy TCP established to container port 443
				_ = writeSentence(conn, []string{
					"!re",
					"=src-address=5.115.10.20:51234",
					"=dst-address=136.148.77.85:443",
					"=reply-src-address=172.16.10.2:443",
					"=protocol=tcp",
					"=tcp-state=established",
					"=seen-reply=true",
					"=assured=true",
					"=orig-bytes=4096",
					"=repl-bytes=32768",
				})
				// 2. Unreplied UDP blackhole on port 8444
				_ = writeSentence(conn, []string{
					"!re",
					"=src-address=5.122.44.88:41000",
					"=dst-address=136.148.77.85:8444",
					"=reply-src-address=172.16.10.2:8444",
					"=protocol=udp",
					"=seen-reply=false",
					"=assured=false",
					"=orig-bytes=512",
					"=repl-bytes=0",
				})
				// 3. Unrelated router connection (should be filtered out)
				_ = writeSentence(conn, []string{
					"!re",
					"=src-address=1.1.1.1:53",
					"=dst-address=136.148.77.85:51233",
					"=reply-src-address=136.148.77.85:51233",
					"=protocol=udp",
					"=seen-reply=true",
					"=assured=true",
				})
				_ = writeSentence(conn, []string{"!done"})
			}
		}
	}()

	addr := ln.Addr().(*net.TCPAddr)
	client := Client{
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr.String())
		},
	}
	cfg := NATConnConfig{
		Host:     "172.16.10.1",
		Port:     addr.Port,
		Username: "mikrozia-nat",
		Password: "secret",
	}
	tracked := map[string]bool{"tcp:443": true, "udp:8444": true}
	entries, state := client.ReadConntrackSummary(context.Background(), cfg, "172.16.10.2", tracked)
	if state != "ok" {
		t.Fatalf("state = %q, want ok", state)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 filtered conntrack entries, got %d: %+v", len(entries), entries)
	}

	h0, u0, e0 := entries[0].Classify()
	if !h0 || u0 || e0 || entries[0].SrcIP != "5.115.10.20" || entries[0].SrcPort != 51234 || entries[0].DstPort != 443 {
		t.Fatalf("entry 0 mismatch: %+v -> healthy=%v unreplied=%v earlyDrop=%v", entries[0], h0, u0, e0)
	}

	h1, u1, e1 := entries[1].Classify()
	if h1 || !u1 || e1 || entries[1].SrcIP != "5.122.44.88" || entries[1].SrcPort != 41000 || entries[1].DstPort != 8444 {
		t.Fatalf("entry 1 mismatch: %+v -> healthy=%v unreplied=%v earlyDrop=%v", entries[1], h1, u1, e1)
	}
}

func TestParseConntrackRow_RouterOS724SplitPort(t *testing.T) {
	tracked := map[string]bool{"tcp:2087": true}
	row := map[string]string{
		"protocol":          "tcp",
		"src-address":       "5.209.111.40",
		"dst-address":       "136.148.77.85",
		"dst-port":          "2087",
		"reply-src-address": "172.16.10.2",
		"tcp-state":         "syn received",
		"seen-reply":        "true",
		"assured":           "false",
		"orig-bytes":        "120",
		"repl-bytes":        "60",
	}
	entry, ok := parseConntrackRow(row, "172.16.10.2", tracked)
	if !ok {
		t.Fatalf("expected RouterOS 7.24+ split dst-port row to match")
	}
	if entry.SrcIP != "5.209.111.40" || entry.DstPort != 2087 {
		t.Fatalf("unexpected entry: %+v", entry)
	}
	h, u, d := entry.Classify()
	if h || u || !d {
		t.Fatalf("syn received classify = (%v,%v,%v), want (false,false,true)", h, u, d)
	}
}
