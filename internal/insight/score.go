package insight

import (
	"math"
	"strings"
	"sync"
	"time"
)

// Telemetry source bitmask flags stored on IspHealthBucket.SourceMask.
const (
	SourceXray      = 1 << 0
	SourceConntrack = 1 << 1
	SourceNodeSync  = 1 << 2
	SourceSubProbe  = 1 << 3
)

// HealthStatus classifies a (ISP, Node, Inbound) path for UI heatmaps and sorting.
type HealthStatus string

const (
	StatusHealthy      HealthStatus = "healthy"
	StatusDegraded     HealthStatus = "degraded"
	StatusBlocked      HealthStatus = "blocked"
	StatusInsufficient HealthStatus = "insufficient"
)

// MetricsInput holds aggregated counters for a single (ISP, Node, Inbound) cell.
type MetricsInput struct {
	Samples          int
	HealthySamples   int
	UnrepliedSamples int
	EarlyDropSamples int
	SwitchAwayCount  int
	AvgRttMs         float64
}

// ScoreResult is the computed composite health evaluation for a cell.
type ScoreResult struct {
	Score         int          `json:"score"`                // 0..100
	ExactScore    float64      `json:"exactScore,omitempty"` // 0..100 unrounded precision for tie-breaking
	Confidence    int          `json:"confidence"`           // 0..100
	PassRate      float64      `json:"passRate"`             // 0..100
	UnrepliedRate float64      `json:"unrepliedRate"`        // 0..100
	EarlyDropRate float64      `json:"earlyDropRate"`        // 0..100
	Status        HealthStatus `json:"status"`
}

// ComputeScore evaluates a composite 0..100 health score combining:
//   - Established / healthy connection ratio (40%)
//   - Absence of RouterOS Conntrack unreplied/SYN/UDP drops (25%)
//   - Absence of early drops / DPI RSTs (20%)
//   - Absence of rapid User Switch-Away events (15%)
//
// Cells with fewer than 3 samples are marked "insufficient" so noise never
// triggers false-positive red alerts.
func ComputeScore(in MetricsInput) ScoreResult {
	if in.Samples <= 0 {
		return ScoreResult{Status: StatusInsufficient}
	}
	n := float64(in.Samples)
	passRatio := clamp01(float64(in.HealthySamples) / n)
	unrepliedRatio := clamp01(float64(in.UnrepliedSamples) / n)
	earlyDropRatio := clamp01(float64(in.EarlyDropSamples) / n)
	switchRatio := clamp01(float64(in.SwitchAwayCount) / math.Max(n, 3))

	// Amplify switch-away impact gently because a manual user abandonment is a
	// high-signal frustration indicator even when raw conntrack sample counts are large.
	effectiveSwitchRatio := clamp01(switchRatio * 4.0)
	composite := 40.0*passRatio +
		25.0*(1.0-unrepliedRatio) +
		20.0*(1.0-earlyDropRatio) +
		15.0*(1.0-effectiveSwitchRatio)

	// Optional mild latency penalty when RTT is known and very high (>400ms).
	if in.AvgRttMs > 400 {
		penalty := math.Min(15.0, (in.AvgRttMs-400.0)/40.0)
		composite -= penalty
	}

	exactScore := math.Max(0, math.Min(100, composite))
	score := int(math.Round(exactScore))
	// Reserve 100/100 strictly for zero-failure paths so a path with real drops
	// or switch-aways never rounds up to 100 and outranks a 100%-clean path.
	hasFailures := in.HealthySamples < in.Samples || in.UnrepliedSamples > 0 || in.EarlyDropSamples > 0 || in.SwitchAwayCount > 0
	if hasFailures && score >= 100 {
		score = 99
	}
	confidence := int(math.Min(100, float64(in.Samples)*10))

	var status HealthStatus
	switch {
	case in.Samples < 3:
		status = StatusInsufficient
	case score < 45:
		status = StatusBlocked
	case score < 75:
		status = StatusDegraded
	default:
		status = StatusHealthy
	}

	return ScoreResult{
		Score:         score,
		ExactScore:    math.Round(exactScore*100) / 100,
		Confidence:    confidence,
		PassRate:      math.Round(passRatio*1000) / 10,
		UnrepliedRate: math.Round(unrepliedRatio*1000) / 10,
		EarlyDropRate: math.Round(earlyDropRatio*1000) / 10,
		Status:        status,
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// EffectiveRankScore applies Bayesian shrinkage toward a neutral prior (70)
// so a high-score path with only 3-4 samples does not outrank a proven path
// with hundreds or thousands of samples.
func EffectiveRankScore(score, samples int) float64 {
	const (
		priorScore  = 70.0
		priorWeight = 15.0
	)
	if samples <= 0 {
		return 0
	}
	return (float64(score)*float64(samples) + priorScore*priorWeight) / (float64(samples) + priorWeight)
}

// EffectiveRankWithLatency combines EffectiveRankScore with a gentle, bounded
// node-latency penalty (at most -3.0 points) so among equal-scoring paths,
// closer/lower-latency nodes rank ahead without ever overriding a genuine
// health-score advantage.
func EffectiveRankWithLatency(score, samples int, latencyMs float64) float64 {
	rank := EffectiveRankScore(score, samples)
	if rank <= 0 || latencyMs <= 0 {
		return rank
	}
	penalty := math.Min(3.0, latencyMs/200.0)
	return rank - penalty
}

// EffectiveRankFair ranks paths fairly across multiplexed UDP/QUIC (Hysteria2)
// and multi-socket TCP/WG protocols:
//   - Uses continuous ExactScore (0..100) so clean 99.9% paths beat 98.8% paths
//     instead of clumping together at integer 99.
//   - Caps Bayesian sample count at 250 so 178x conntrack sample inflation on
//     AmneziaWG/TCP cannot override proven multiplexed Hysteria2 paths.
//   - Adds a gentle proven-throughput bonus (up to +0.60 pts via log10(1+MB))
//     so multi-GB clean paths win tie-breaks over tiny-traffic paths.
//   - Damps unproven zero-byte (-2.5 pts) and probe-only / URL-test paths
//     (< 1 MB total AND < 2 KB/sample, -2.0 pts) so automated app ping bursts
//     with 100/100 score cannot beat multi-GB 99/100 production paths.
//   - Applies client-side RTT penalty (up to -3.0 pts) only when real client
//     RTT is known (never Master->Node control-plane RTT).
func EffectiveRankFair(exactScore float64, samples int, bytesTotal int64, clientRttMs float64) float64 {
	const (
		priorScore      = 70.0
		priorWeight     = 15.0
		sampleWeightCap = 250.0
	)
	if samples <= 0 || exactScore <= 0 {
		return 0
	}
	effN := math.Min(float64(samples), sampleWeightCap)
	rank := (exactScore*effN + priorScore*priorWeight) / (effN + priorWeight)
	if bytesTotal <= 0 {
		rank -= 2.5
	} else {
		mb := float64(bytesTotal) / (1024.0 * 1024.0)
		rank += math.Min(0.60, math.Log10(1.0+mb)*0.15)
		bytesPerSample := float64(bytesTotal) / float64(samples)
		if bytesTotal < 1024*1024 && bytesPerSample < 2048 {
			rank -= 2.0
		}
	}
	if clientRttMs > 0 {
		rank -= math.Min(3.0, clientRttMs/200.0)
	}
	if rank < 0 {
		return 0
	}
	return rank
}

// ProtocolNetProto classifies an inbound protocol into its L4 transport ("udp" or "tcp").
func ProtocolNetProto(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "hysteria", "hysteria2", "masque", "amneziawg", "wireguard", "tuic":
		return "udp"
	default:
		return "tcp"
	}
}

// ApplyDiversityFallback ensures slot #2 (items[1]) provides a genuine backup
// when items[0] and items[1] share the same (node, L4 transport). It keeps
// items[0] (#1 best) untouched and promotes the first healthy candidate
// (score >= 70) that differs in BOTH node and transport — or transport alone
// (TCP <-> UDP) — or node alone — shifting intermediate items right by 1.
func ApplyDiversityFallback[T any](
	items []T,
	scoreOf func(T) int,
	nodeOf func(T) int,
	netProtoOf func(T) string,
) {
	if len(items) < 3 {
		return
	}
	topNode := nodeOf(items[0])
	topNet := netProtoOf(items[0])
	if nodeOf(items[1]) != topNode || netProtoOf(items[1]) != topNet {
		return
	}

	pickIdx := -1
	bestTier := 0 // 3 = diff node & net, 2 = diff net (TCP<->UDP), 1 = diff node
	for i := 2; i < len(items); i++ {
		if scoreOf(items[i]) < 70 {
			continue
		}
		diffNode := nodeOf(items[i]) != topNode
		diffNet := netProtoOf(items[i]) != topNet
		tier := 0
		switch {
		case diffNode && diffNet:
			tier = 3
		case diffNet:
			tier = 2
		case diffNode:
			tier = 1
		}
		if tier > bestTier {
			bestTier = tier
			pickIdx = i
			if tier == 3 {
				break
			}
		}
	}
	if pickIdx <= 1 {
		return
	}
	chosen := items[pickIdx]
	copy(items[2:pickIdx+1], items[1:pickIdx])
	items[1] = chosen
}

// SwitchAwayEvent is emitted when the same client rapidly abandons one inbound
// for another within switchAwayWindow (the "User Switch-Away" golden signal).
type SwitchAwayEvent struct {
	AbandonedInboundID int
	AbandonedPort      int
	NewInboundID       int
	ISP                ISPInfo
}

type probeTouch struct {
	inboundID int
	seenAt    time.Time
}

type clientLastInbound struct {
	inboundID    int
	port         int
	isp          ISPInfo
	seenAt       time.Time
	recentProbes []probeTouch
}

// SwitchAwayTracker detects when a client switches from inbound A to inbound B
// within Window (default 35s), signaling dissatisfaction/stalling on inbound A,
// while filtering out automated VPN client bulk ping/URL-tests (>= 3 distinct
// inbounds touched within 10 seconds).
type SwitchAwayTracker struct {
	mu     sync.Mutex
	window time.Duration
	last   map[string]clientLastInbound
}

func NewSwitchAwayTracker(window time.Duration) *SwitchAwayTracker {
	if window <= 0 {
		window = 35 * time.Second
	}
	return &SwitchAwayTracker{
		window: window,
		last:   make(map[string]clientLastInbound),
	}
}

// Reset clears all tracked client switch-away state (used during full history reset).
func (t *SwitchAwayTracker) Reset() {
	t.mu.Lock()
	t.last = make(map[string]clientLastInbound)
	t.mu.Unlock()
}

// Observe records that clientKey (e.g. email or client IP) is currently active
// on (inboundID, port) from isp. If the same client was seen on a different
// inbound within the window (and is not running an automated multi-inbound app
// ping/URL-test burst), it returns a SwitchAwayEvent for the abandoned inbound.
func (t *SwitchAwayTracker) Observe(clientKey string, inboundID, port int, isp ISPInfo, now time.Time) *SwitchAwayEvent {
	return t.ObserveWithActive(clientKey, inboundID, port, isp, now, nil)
}

// ObserveWithActive is like Observe but also accepts activeInboundIDs — the set
// of all inbounds on which clientKey currently has healthy traffic in this same
// polling tick. When a client holds concurrent connections across multiple
// inbounds (e.g. V2Box/Happ auto-select or split tunnels) or is still active on
// its previous inbound, no false Switch-Away penalty is emitted.
func (t *SwitchAwayTracker) ObserveWithActive(
	clientKey string,
	inboundID, port int,
	isp ISPInfo,
	now time.Time,
	activeInboundIDs map[int]bool,
) *SwitchAwayEvent {
	if clientKey == "" || inboundID <= 0 {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	prev, hadPrev := t.last[clientKey]

	// Maintain a rolling 10-second window of distinct inbounds touched by this
	// client to detect automated app bulk-ping / URL-test bursts (>= 3 inbounds).
	probeCutoff := now.Add(-10 * time.Second)
	probes := make([]probeTouch, 0, len(prev.recentProbes)+1)
	distinct := make(map[int]struct{}, 4)
	for _, p := range prev.recentProbes {
		if !p.seenAt.Before(probeCutoff) {
			probes = append(probes, p)
			distinct[p.inboundID] = struct{}{}
		}
	}
	probes = append(probes, probeTouch{inboundID: inboundID, seenAt: now})
	distinct[inboundID] = struct{}{}
	isAppBulkProbe := len(distinct) >= 3

	isConcurrentMulti := len(activeInboundIDs) >= 2
	stillOnPrev := hadPrev && activeInboundIDs != nil && activeInboundIDs[prev.inboundID]

	var ev *SwitchAwayEvent
	if hadPrev && !isAppBulkProbe && !isConcurrentMulti && !stillOnPrev {
		dt := now.Sub(prev.seenAt)
		if prev.inboundID != inboundID && dt > 0 && dt <= t.window {
			ev = &SwitchAwayEvent{
				AbandonedInboundID: prev.inboundID,
				AbandonedPort:      prev.port,
				NewInboundID:       inboundID,
				ISP:                prev.isp,
			}
		}
	}
	if !isConcurrentMulti {
		t.last[clientKey] = clientLastInbound{
			inboundID:    inboundID,
			port:         port,
			isp:          isp,
			seenAt:       now,
			recentProbes: probes,
		}
	} else if hadPrev {
		prev.recentProbes = probes
		prev.seenAt = now
		t.last[clientKey] = prev
	}

	// Keep memory bounded.
	if len(t.last) > 4096 {
		cutoff := now.Add(-5 * time.Minute)
		for k, v := range t.last {
			if v.seenAt.Before(cutoff) {
				delete(t.last, k)
			}
		}
	}
	return ev
}
