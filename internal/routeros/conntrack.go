package routeros

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
)

const maxConntrackRecords = 25000

// ConntrackEntry summarizes one active RouterOS firewall connection targeting
// a Mikrozia inbound port. It is read-only and used by Mikrozia Insight to
// detect UDP blackholing (!SeenReply), TCP SYN drops, and DPI early resets.
type ConntrackEntry struct {
	SrcIP       string
	SrcPort     int
	Protocol    string // "tcp" or "udp"
	DstPort     int
	TCPState    string
	SeenReply   bool
	Assured     bool
	OrigBytes   uint64
	ReplBytes   uint64
	OrigPackets uint64
	ReplPackets uint64
}

// Classify returns (healthy, unreplied, earlyDrop) booleans for one ConntrackEntry.
func (e ConntrackEntry) Classify() (healthy, unreplied, earlyDrop bool) {
	if !e.SeenReply {
		return false, true, false
	}
	if e.Protocol == "tcp" {
		st := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(e.TCPState)), " ", "-")
		if st == "established" || (e.Assured && e.ReplBytes >= 256) {
			return true, false, false
		}
		if st == "syn-received" || st == "syn-sent" || (e.OrigBytes > 0 && e.ReplBytes < 200) {
			return false, false, true
		}
		if e.ReplBytes >= 256 {
			return true, false, false
		}
		return false, false, true
	}
	// UDP (Hysteria2, MASQUE, AmneziaWG, TUIC)
	if e.Assured || e.ReplBytes >= 200 {
		return true, false, false
	}
	return false, false, true
}

// IsThrottled returns true when an established/assured flow has sustained
// bidirectional packet exchange (>= 40 packets each direction) yet transferred
// abnormally few bytes (< 280 bytes/packet average and < 20 KB total), avoiding
// false positives on idle keepalive/heartbeat VPN sessions.
func (e ConntrackEntry) IsThrottled() bool {
	if !e.SeenReply || !e.Assured {
		return false
	}
	if e.OrigPackets < 40 || e.ReplPackets < 40 {
		return false
	}
	totalPkts := e.OrigPackets + e.ReplPackets
	totalBytes := e.OrigBytes + e.ReplBytes
	return totalBytes > 0 && totalBytes < 20*1024 && (totalBytes/totalPkts) < 280
}

// ReadConntrackSummary reads active connections from RouterOS
// /ip/firewall/connection/print (read-only, bounded to maxConntrackRecords)
// over the persistent API session and filters them to connections hitting
// targetIP (the container IP after dst-nat) or trackedPorts ("tcp:443", "udp:443").
func (c Client) ReadConntrackSummary(
	parent context.Context,
	cfg NATConnConfig,
	targetIP string,
	trackedPorts map[string]bool,
) ([]ConntrackEntry, string) {
	cleanTarget := strings.TrimSpace(targetIP)
	var out []ConntrackEntry
	resState := "unreachable"

	state := c.withNATSession(parent, cfg, func(conn net.Conn, r *bufio.Reader) bool {
		if writeSentence(conn, []string{
			"/ip/firewall/connection/print",
			"=.proplist=src-address,src-port,dst-address,dst-port,reply-src-address,reply-src-port,protocol,tcp-state,seen-reply,assured,orig-bytes,repl-bytes,orig-packets,repl-packets",
		}) != nil {
			resState = "unreachable"
			return false
		}

		entries := make([]ConntrackEntry, 0, 64)
		for n := 0; n < maxConntrackRecords; n++ {
			words, err := readSentence(r)
			if err != nil {
				resState = "unreachable"
				return false
			}
			if len(words) == 0 {
				continue
			}
			switch words[0] {
			case "!done":
				out = entries
				resState = "ok"
				return true
			case "!trap":
				resState = "command_failed"
				// Drain until !done so the pooled session stays clean.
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
				entry, ok := parseConntrackRow(row, cleanTarget, trackedPorts)
				if ok {
					entries = append(entries, entry)
				}
			}
		}

		// Hit record cap: drain remaining sentences cleanly or drop connection.
		out = entries
		resState = "ok"
		return false
	})
	if state != "ok" {
		return nil, state
	}
	return out, resState
}

func parseConntrackRow(row map[string]string, targetIP string, trackedPorts map[string]bool) (ConntrackEntry, bool) {
	proto := strings.ToLower(strings.TrimSpace(row["protocol"]))
	if proto != "tcp" && proto != "udp" {
		return ConntrackEntry{}, false
	}

	srcIP, srcPort := splitHostPortLoose(row["src-address"])
	if srcPort <= 0 && row["src-port"] != "" {
		srcPort, _ = strconv.Atoi(strings.TrimSpace(row["src-port"]))
	}
	if srcIP == "" {
		return ConntrackEntry{}, false
	}

	// When dst-nat forwards WAN:port -> containerIP:port, RouterOS sets
	// reply-src-address to containerIP[:port] and dst-address to WAN[:port].
	// RouterOS 7.24+ API may split ports into separate dst-port / reply-src-port fields.
	replyIP, replyPort := splitHostPortLoose(row["reply-src-address"])
	if replyPort <= 0 && row["reply-src-port"] != "" {
		replyPort, _ = strconv.Atoi(strings.TrimSpace(row["reply-src-port"]))
	}
	dstIP, dstPort := splitHostPortLoose(row["dst-address"])
	if dstPort <= 0 && row["dst-port"] != "" {
		dstPort, _ = strconv.Atoi(strings.TrimSpace(row["dst-port"]))
	}

	port := dstPort
	if targetIP != "" && replyIP == targetIP && replyPort > 0 {
		port = replyPort
	}
	if port <= 0 {
		return ConntrackEntry{}, false
	}

	// Filter to our container IP (if known) AND tracked inbound ports (if provided).
	if targetIP != "" && replyIP != "" && replyIP != targetIP && dstIP != targetIP {
		return ConntrackEntry{}, false
	}
	if len(trackedPorts) > 0 {
		key := proto + ":" + strconv.Itoa(port)
		if !trackedPorts[key] {
			return ConntrackEntry{}, false
		}
	}

	origBytes, _ := strconv.ParseUint(strings.TrimSpace(row["orig-bytes"]), 10, 64)
	replBytes, _ := strconv.ParseUint(strings.TrimSpace(row["repl-bytes"]), 10, 64)
	origPkts, _ := strconv.ParseUint(strings.TrimSpace(row["orig-packets"]), 10, 64)
	replPkts, _ := strconv.ParseUint(strings.TrimSpace(row["repl-packets"]), 10, 64)

	return ConntrackEntry{
		SrcIP:       srcIP,
		SrcPort:     srcPort,
		Protocol:    proto,
		DstPort:     port,
		TCPState:    strings.TrimSpace(row["tcp-state"]),
		SeenReply:   routerOSBool(row["seen-reply"]),
		Assured:     routerOSBool(row["assured"]),
		OrigBytes:   origBytes,
		ReplBytes:   replBytes,
		OrigPackets: origPkts,
		ReplPackets: replPkts,
	}, true
}

func splitHostPortLoose(raw string) (string, int) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0
	}
	host, portStr, err := net.SplitHostPort(raw)
	if err == nil {
		p, _ := strconv.Atoi(portStr)
		return host, p
	}
	return raw, 0
}
