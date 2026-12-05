package routeros

import (
	"bufio"
	"context"
	"net"
	"testing"
	"time"
)

func TestGetSystemClock(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		if _, err := readSentence(r); err != nil {
			return
		}
		_ = writeSentence(conn, []string{"!done"})
		words, err := readSentence(r)
		if err != nil || len(words) == 0 || words[0] != "/system/clock/print" {
			return
		}
		_ = writeSentence(conn, []string{
			"!re",
			"=date=2026-12-05",
			"=time=14:25:10",
			"=time-zone-name=Asia/Tehran",
			"=gmt-offset=+03:30",
		})
		_ = writeSentence(conn, []string{"!done"})
	}()

	addr := ln.Addr().String()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	snap := (Client{
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
	}).GetSystemClock(ctx, NATConnConfig{
		Host:     "172.16.10.1",
		Port:     8728,
		Username: "mikrozia-nat",
		Password: "secret",
	})
	if snap.State != "ok" {
		t.Fatalf("State = %q, want ok", snap.State)
	}
	if snap.TimeZoneName != "Asia/Tehran" {
		t.Fatalf("TimeZoneName = %q, want Asia/Tehran", snap.TimeZoneName)
	}
	if snap.Date != "2026-12-05" || snap.Time != "14:25:10" || snap.GmtOffset != "+03:30" {
		t.Fatalf("unexpected clock snapshot: %+v", snap)
	}
}
