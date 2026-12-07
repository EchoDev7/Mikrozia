package routeros

import (
	"bufio"
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

func startPersistentMockRouterOS(t *testing.T, dropAfterRequests int) (string, int, *atomic.Int32, *atomic.Int32) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var logins atomic.Int32
	var queries atomic.Int32

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				reqsOnConn := 0
				for {
					words, err := readSentence(r)
					if err != nil || len(words) == 0 {
						return
					}
					switch words[0] {
					case "/login":
						logins.Add(1)
						_ = writeSentence(c, []string{"!done"})
					case "/system/resource/print":
						reqsOnConn++
						if dropAfterRequests > 0 && reqsOnConn > dropAfterRequests {
							// Simulate RouterOS reboot / sudden connection close.
							return
						}
						queries.Add(1)
						_ = writeSentence(c, []string{"!re", "=cpu-load=5", "=uptime=1h"})
						_ = writeSentence(c, []string{"!done"})
					default:
						_ = writeSentence(c, []string{"!done"})
					}
				}
			}(conn)
		}
	}()

	addr := ln.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port, &logins, &queries
}

func TestSessionPool_ReusesSingleLoginAcrossCalls(t *testing.T) {
	host, port, logins, queries := startPersistentMockRouterOS(t, 0)
	pool := newSessionPool()
	key := sessionKey{host: host, port: port, username: "mikrozia-nat", password: "secret"}

	for i := 0; i < 5; i++ {
		gotCPU := ""
		state := pool.withSession(context.Background(), key, 3*time.Second, func(conn net.Conn, r *bufio.Reader) bool {
			if writeSentence(conn, []string{"/system/resource/print"}) != nil {
				return false
			}
			st, _, attrs := readReply(r, false)
			if st != "ok" {
				return false
			}
			gotCPU = attrs["cpu-load"]
			return true
		})
		if state != "ok" || gotCPU != "5" {
			t.Fatalf("call %d: state=%q cpu=%q, want ok/5", i, state, gotCPU)
		}
	}

	if got := logins.Load(); got != 1 {
		t.Fatalf("expected 1 RouterOS login across 5 calls, got %d", got)
	}
	if got := queries.Load(); got != 5 {
		t.Fatalf("expected 5 queries, got %d", got)
	}
}

func TestSessionPool_ReconnectsTransparentlyAfterDrop(t *testing.T) {
	// Drop the socket on the 2nd query to simulate a RouterOS reboot.
	host, port, logins, queries := startPersistentMockRouterOS(t, 1)
	pool := newSessionPool()
	key := sessionKey{host: host, port: port, username: "mikrozia-nat", password: "secret"}

	for i := 0; i < 2; i++ {
		gotCPU := ""
		state := pool.withSession(context.Background(), key, 3*time.Second, func(conn net.Conn, r *bufio.Reader) bool {
			if writeSentence(conn, []string{"/system/resource/print"}) != nil {
				return false
			}
			st, _, attrs := readReply(r, false)
			if st != "ok" {
				return false
			}
			gotCPU = attrs["cpu-load"]
			return true
		})
		if state != "ok" || gotCPU != "5" {
			t.Fatalf("call %d: state=%q cpu=%q, want ok/5 after transparent reconnect", i, state, gotCPU)
		}
	}

	if got := logins.Load(); got != 2 {
		t.Fatalf("expected 2 logins (initial + 1 reconnect), got %d", got)
	}
	if got := queries.Load(); got != 2 {
		t.Fatalf("expected 2 successful queries, got %d", got)
	}
}
