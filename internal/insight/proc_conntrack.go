package insight

import (
	"bufio"
	"encoding/hex"
	"net"
	"os"
	"strconv"
	"strings"
)

// SocketSample represents one active TCP/UDP connection observed on a Linux
// host via /proc/net/nf_conntrack or /proc/net/tcp{,6} (used on non-MikroTik
// Docker/VPS nodes such as AWS EC2 where RouterOS API is unavailable).
type SocketSample struct {
	SrcIP     string
	SrcPort   int
	Protocol  string // "tcp" or "udp"
	DstPort   int
	Healthy   bool
	Unreplied bool
	EarlyDrop bool
	Bytes     uint64
}

// ReadLinuxSockets inspects Linux /proc/net/nf_conntrack (when accessible) and
// falls back to /proc/net/tcp + /proc/net/tcp6 for tracked inbound ports
// (keys formatted as "tcp:443", "udp:443"). On non-Linux hosts or when /proc
// is unreadable, it returns (nil, false).
func ReadLinuxSockets(trackedPorts map[string]bool) ([]SocketSample, bool) {
	if len(trackedPorts) == 0 {
		return nil, false
	}
	if samples, ok := readProcNFConntrack("/proc/net/nf_conntrack", trackedPorts); ok {
		return samples, true
	}
	var all []SocketSample
	anyOK := false
	if s4, ok := readProcNetTCP("/proc/net/tcp", false, trackedPorts); ok {
		all = append(all, s4...)
		anyOK = true
	}
	if s6, ok := readProcNetTCP("/proc/net/tcp6", true, trackedPorts); ok {
		all = append(all, s6...)
		anyOK = true
	}
	return all, anyOK
}

// readProcNFConntrack parses Linux /proc/net/nf_conntrack lines (read-only).
func readProcNFConntrack(path string, trackedPorts map[string]bool) ([]SocketSample, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	var out []SocketSample
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for sc.Scan() {
		if sample, ok := parseNFConntrackLine(sc.Text(), trackedPorts); ok {
			out = append(out, sample)
		}
	}
	return out, true
}

func parseNFConntrackLine(line string, trackedPorts map[string]bool) (SocketSample, bool) {
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return SocketSample{}, false
	}
	proto := strings.ToLower(fields[2])
	if proto != "tcp" && proto != "udp" {
		return SocketSample{}, false
	}

	var srcIP string
	var srcPort int
	var dstPort int
	var tcpState string
	var totalBytes uint64
	unreplied := false
	assured := false

	for _, tok := range fields[4:] {
		switch {
		case tok == "[UNREPLIED]":
			unreplied = true
		case tok == "[ASSURED]":
			assured = true
		case srcIP == "" && strings.HasPrefix(tok, "src="):
			srcIP = strings.TrimPrefix(tok, "src=")
		case srcPort == 0 && strings.HasPrefix(tok, "sport="):
			p, _ := strconv.Atoi(strings.TrimPrefix(tok, "sport="))
			srcPort = p
		case dstPort == 0 && strings.HasPrefix(tok, "dport="):
			p, _ := strconv.Atoi(strings.TrimPrefix(tok, "dport="))
			dstPort = p
		case strings.HasPrefix(tok, "bytes="):
			b, _ := strconv.ParseUint(strings.TrimPrefix(tok, "bytes="), 10, 64)
			totalBytes += b
		case proto == "tcp" && tcpState == "" && !strings.Contains(tok, "=") && !strings.HasPrefix(tok, "["):
			// TCP state token appears right after timeout (e.g. ESTABLISHED, SYN_RECV, TIME_WAIT).
			upper := strings.ToUpper(tok)
			if upper == "ESTABLISHED" || upper == "SYN_RECV" || upper == "SYN_SENT" || upper == "TIME_WAIT" || upper == "CLOSE_WAIT" || upper == "FIN_WAIT" {
				tcpState = upper
			}
		}
	}
	if srcIP == "" || dstPort <= 0 {
		return SocketSample{}, false
	}
	if !trackedPorts[proto+":"+strconv.Itoa(dstPort)] {
		return SocketSample{}, false
	}

	s := SocketSample{
		SrcIP:    srcIP,
		SrcPort:  srcPort,
		Protocol: proto,
		DstPort:  dstPort,
		Bytes:    totalBytes,
	}
	if unreplied {
		s.Unreplied = true
	} else if proto == "tcp" {
		switch tcpState {
		case "ESTABLISHED":
			s.Healthy = true
		case "SYN_RECV", "SYN_SENT":
			s.EarlyDrop = true
		default:
			if assured || totalBytes >= 512 {
				s.Healthy = true
			} else {
				s.EarlyDrop = true
			}
		}
	} else {
		if assured || totalBytes >= 400 {
			s.Healthy = true
		} else {
			s.EarlyDrop = true
		}
	}
	return s, true
}

// readProcNetTCP parses Linux /proc/net/tcp or /proc/net/tcp6 lines.
// State codes: 01=ESTABLISHED, 03=SYN_RECV, 06=TIME_WAIT.
func readProcNetTCP(path string, ipv6 bool, trackedPorts map[string]bool) ([]SocketSample, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	var out []SocketSample
	sc := bufio.NewScanner(f)
	first := true
	for sc.Scan() {
		if first {
			first = false
			continue
		}
		if sample, ok := parseProcTCPLine(sc.Text(), ipv6, trackedPorts); ok {
			out = append(out, sample)
		}
	}
	return out, true
}

func parseProcTCPLine(line string, ipv6 bool, trackedPorts map[string]bool) (SocketSample, bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return SocketSample{}, false
	}
	localPort, ok := parseProcHexPort(fields[1])
	if !ok || !trackedPorts["tcp:"+strconv.Itoa(localPort)] {
		return SocketSample{}, false
	}
	remoteIP, ok := parseProcHexIP(fields[2], ipv6)
	if !ok || remoteIP == "" {
		return SocketSample{}, false
	}

	stateHex := strings.ToUpper(fields[3])
	switch stateHex {
	case "01": // TCP_ESTABLISHED
		return SocketSample{
			SrcIP:    remoteIP,
			Protocol: "tcp",
			DstPort:  localPort,
			Healthy:  true,
		}, true
	case "03": // TCP_SYN_RECV (half-open handshake — DPI/SYN drop indicator)
		return SocketSample{
			SrcIP:     remoteIP,
			Protocol:  "tcp",
			DstPort:   localPort,
			EarlyDrop: true,
		}, true
	default:
		return SocketSample{}, false
	}
}

func parseProcHexPort(hostPort string) (int, bool) {
	_, portHex, ok := strings.Cut(hostPort, ":")
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil || v == 0 {
		return 0, false
	}
	return int(v), true
}

func parseProcHexIP(hostPort string, ipv6 bool) (string, bool) {
	ipHex, _, ok := strings.Cut(hostPort, ":")
	if !ok {
		return "", false
	}
	raw, err := hex.DecodeString(ipHex)
	if err != nil {
		return "", false
	}
	if !ipv6 && len(raw) == 4 {
		// /proc/net/tcp stores IPv4 in little-endian host byte order on x86/arm64.
		ip := net.IPv4(raw[3], raw[2], raw[1], raw[0])
		if ip.IsUnspecified() || ip.IsLoopback() {
			return "", false
		}
		return ip.String(), true
	}
	if ipv6 && len(raw) == 16 {
		// Each 32-bit word is little-endian.
		out := make(net.IP, 16)
		for w := 0; w < 4; w++ {
			base := w * 4
			out[base+0] = raw[base+3]
			out[base+1] = raw[base+2]
			out[base+2] = raw[base+1]
			out[base+3] = raw[base+0]
		}
		if out.IsUnspecified() || out.IsLoopback() {
			return "", false
		}
		if v4 := out.To4(); v4 != nil {
			return v4.String(), true
		}
		return out.String(), true
	}
	return "", false
}
