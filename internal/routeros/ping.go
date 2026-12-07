package routeros

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
)

// GatewayPingResult summarizes a read-only RouterOS /tool/ping check from the
// MikroTik host to an upstream internet target (e.g. 1.1.1.1) so Mikrozia
// Insight can separate router/upstream link loss from ISP DPI filtering.
type GatewayPingResult struct {
	Target        string `json:"target"`
	Sent          int    `json:"sent"`
	Received      int    `json:"received"`
	PacketLossPct int    `json:"packetLossPct"`
	AvgRttMs      int    `json:"avgRttMs"`
	State         string `json:"state"` // "ok", "degraded", "unreachable"
	CheckedAt     int64  `json:"checkedAt"`
}

// PingGateway executes a read-only `/tool/ping` (2 packets, 300ms interval)
// over the persistent RouterOS API session and returns parsed RTT + loss stats.
func (c Client) PingGateway(parent context.Context, cfg NATConnConfig, target string) GatewayPingResult {
	target = strings.TrimSpace(target)
	if target == "" {
		target = "1.1.1.1"
	}
	res := GatewayPingResult{Target: target, State: "unreachable"}

	state := c.withNATSession(parent, cfg, func(conn net.Conn, r *bufio.Reader) bool {
		if writeSentence(conn, []string{
			"/tool/ping",
			"=address=" + target,
			"=count=2",
			"=interval=300ms",
		}) != nil {
			return false
		}
		var sent, recv, rttSum, rttCount int
		for i := 0; i < 16; i++ {
			words, err := readSentence(r)
			if err != nil {
				return false
			}
			if len(words) == 0 {
				continue
			}
			switch words[0] {
			case "!done":
				res.Sent = sent
				res.Received = recv
				if sent > 0 {
					res.PacketLossPct = ((sent - recv) * 100) / sent
				}
				if rttCount > 0 {
					res.AvgRttMs = rttSum / rttCount
				}
				if recv == 0 {
					res.State = "unreachable"
				} else if res.PacketLossPct > 0 {
					res.State = "degraded"
				} else {
					res.State = "ok"
				}
				return true
			case "!trap":
				res.State = "unreachable"
				continue
			case "!re":
				row := make(map[string]string, len(words)-1)
				for _, w := range words[1:] {
					if !strings.HasPrefix(w, "=") {
						continue
					}
					if k, v, ok := strings.Cut(w[1:], "="); ok {
						row[k] = v
					}
				}
				sent++
				if ms, ok := parseRouterOSPingTimeMs(row["time"]); ok {
					recv++
					rttSum += ms
					rttCount++
				} else if row["received"] != "" {
					if r, err := strconv.Atoi(strings.TrimSpace(row["received"])); err == nil && r > recv {
						recv = r
					}
				}
			}
		}
		return false
	})
	if state != "ok" {
		res.State = "unreachable"
	}
	return res
}

// parseRouterOSPingTimeMs parses RouterOS ping time strings such as "14ms",
// "14ms230us", "850us", or "1s20ms" into integer milliseconds.
func parseRouterOSPingTimeMs(raw string) (int, bool) {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" || strings.Contains(s, "timeout") {
		return 0, false
	}
	totalMs := 0
	found := false
	if idx := strings.Index(s, "ms"); idx > 0 {
		if v, err := strconv.Atoi(strings.TrimSpace(s[:idx])); err == nil && v >= 0 {
			totalMs += v
			found = true
		}
		return totalMs, found
	}
	if idx := strings.Index(s, "us"); idx > 0 {
		if v, err := strconv.Atoi(strings.TrimSpace(s[:idx])); err == nil && v >= 0 {
			if v > 0 {
				return 1, true
			}
			return 0, true
		}
	}
	if v, err := strconv.Atoi(s); err == nil && v >= 0 {
		return v, true
	}
	return 0, false
}
