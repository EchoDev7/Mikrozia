package routeros

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	sessionIdleTTL   = 4 * time.Minute
	maxPooledEntries = 8
)

type sessionKey struct {
	host     string
	port     int
	username string
	password string
}

type pooledSession struct {
	mu       sync.Mutex
	conn     net.Conn
	r        *bufio.Reader
	lastUsed time.Time
}

type sessionPool struct {
	mu       sync.Mutex
	sessions map[sessionKey]*pooledSession
	dial     func(context.Context, string, string) (net.Conn, error)
	now      func() time.Time
	idleTTL  time.Duration
}

func newSessionPool() *sessionPool {
	return &sessionPool{
		sessions: make(map[sessionKey]*pooledSession),
		idleTTL:  sessionIdleTTL,
	}
}

var defaultSessionPool = newSessionPool()

func (p *sessionPool) nowFn() time.Time {
	if p.now != nil {
		return p.now()
	}
	return time.Now()
}

func (p *sessionPool) dialFn() func(context.Context, string, string) (net.Conn, error) {
	if p.dial != nil {
		return p.dial
	}
	return (&net.Dialer{KeepAlive: 30 * time.Second}).DialContext
}

func (p *sessionPool) ttl() time.Duration {
	if p.idleTTL > 0 {
		return p.idleTTL
	}
	return sessionIdleTTL
}

func (p *sessionPool) getOrCreate(key sessionKey) *pooledSession {
	p.mu.Lock()
	defer p.mu.Unlock()

	if entry, ok := p.sessions[key]; ok {
		return entry
	}

	// Evict stale entries when the pool grows (e.g. after credential or host changes).
	now := p.nowFn()
	if len(p.sessions) >= maxPooledEntries {
		for k, e := range p.sessions {
			if e.mu.TryLock() {
				if e.conn == nil || now.Sub(e.lastUsed) > p.ttl() {
					if e.conn != nil {
						_ = e.conn.Close()
						e.conn = nil
						e.r = nil
					}
					delete(p.sessions, k)
				}
				e.mu.Unlock()
			}
		}
	}

	entry := &pooledSession{}
	p.sessions[key] = entry
	return entry
}

// withSession runs fn on a persistent, authenticated RouterOS API connection
// for key. Calls for the same key are serialized on a single TCP socket so
// RouterOS sees one login instead of repeated login/logout churn on every poll.
// If a cached connection fails (e.g. RouterOS reboot or idle drop), withSession
// transparently redials once and retries fn.
//
// fn must return keep=true ONLY when the full RouterOS reply has been cleanly
// drained so the stream remains synchronized for the next command.
func (p *sessionPool) withSession(
	parent context.Context,
	key sessionKey,
	timeout time.Duration,
	fn func(conn net.Conn, r *bufio.Reader) (keep bool),
) string {
	if parent.Err() != nil {
		return "unreachable"
	}

	entry := p.getOrCreate(key)
	entry.mu.Lock()
	defer entry.mu.Unlock()

	for attempt := 0; attempt < 2; attempt++ {
		if parent.Err() != nil {
			return "unreachable"
		}
		ctx, cancel := context.WithTimeout(parent, timeout)
		deadline, _ := ctx.Deadline()

		reused := false
		if entry.conn != nil {
			if p.nowFn().Sub(entry.lastUsed) > p.ttl() {
				_ = entry.conn.Close()
				entry.conn = nil
				entry.r = nil
			} else {
				reused = true
			}
		}

		if entry.conn == nil {
			conn, err := p.dialFn()(ctx, "tcp", net.JoinHostPort(key.host, strconv.Itoa(key.port)))
			if err != nil {
				cancel()
				return "unreachable"
			}
			if conn.SetDeadline(deadline) != nil {
				_ = conn.Close()
				cancel()
				return "unreachable"
			}
			stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
			r := bufio.NewReader(conn)
			if writeSentence(conn, []string{"/login", "=name=" + key.username, "=password=" + key.password}) != nil {
				stop()
				_ = conn.Close()
				cancel()
				return "unreachable"
			}
			state, _, _ := readReply(r, true)
			stop()
			if state != "ok" {
				_ = conn.Close()
				cancel()
				return state
			}
			entry.conn = conn
			entry.r = r
		} else {
			if entry.conn.SetDeadline(deadline) != nil {
				_ = entry.conn.Close()
				entry.conn = nil
				entry.r = nil
				cancel()
				continue
			}
		}

		conn := entry.conn
		r := entry.r
		stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
		keep := fn(conn, r)
		stop()
		cancel()

		if keep {
			_ = conn.SetDeadline(time.Time{})
			entry.lastUsed = p.nowFn()
			return "ok"
		}

		_ = conn.Close()
		entry.conn = nil
		entry.r = nil
		if !reused {
			// Fresh connection failed during fn; do not retry a second time.
			return "ok"
		}
		// Reused connection went stale (e.g. RouterOS reboot); loop once to redial.
	}

	return "unreachable"
}

// withPooledSession uses defaultSessionPool in production (when c.Dial == nil)
// and falls back to an isolated ephemeral connection when a custom c.Dial is
// injected (e.g. unit tests).
func (c Client) withPooledSession(
	parent context.Context,
	host string,
	port int,
	username, password string,
	timeout time.Duration,
	fn func(conn net.Conn, r *bufio.Reader) (keep bool),
) string {
	if c.Dial == nil {
		return defaultSessionPool.withSession(parent, sessionKey{
			host:     host,
			port:     port,
			username: username,
			password: password,
		}, timeout, fn)
	}

	if parent.Err() != nil {
		return "unreachable"
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	conn, err := c.Dial(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return "unreachable"
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if conn.SetDeadline(deadline) != nil {
		return "unreachable"
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	r := bufio.NewReader(conn)
	if writeSentence(conn, []string{"/login", "=name=" + username, "=password=" + password}) != nil {
		return "unreachable"
	}
	state, _, _ := readReply(r, true)
	if state != "ok" {
		return state
	}
	fn(conn, r)
	return "ok"
}

// withNATSession validates NATConnConfig and executes fn over a pooled (or
// injected-dialer) authenticated RouterOS API session.
func (c Client) withNATSession(
	parent context.Context,
	cfg NATConnConfig,
	fn func(conn net.Conn, r *bufio.Reader) (keep bool),
) string {
	host, ok := ValidatePrivateHost(cfg.Host)
	if !ok {
		return "invalid_configuration"
	}
	port := cfg.Port
	if port == 0 {
		port = DefaultAPIPort
	}
	if port < 1 || port > 65535 || strings.TrimSpace(cfg.Username) == "" || cfg.Password == "" {
		return "invalid_configuration"
	}
	return c.withPooledSession(parent, host, port, cfg.Username, cfg.Password, 8*time.Second, fn)
}
