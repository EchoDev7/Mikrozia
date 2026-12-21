package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/routeros"
)

var (
	insightAlertNotifierMu sync.RWMutex
	insightAlertNotifier   func(msg, buttonText, buttonURL string)
	insightAlertCooldownMu sync.Mutex
	insightAlertLastSent   = make(map[string]time.Time)

	gatewayPingMu   sync.RWMutex
	lastGatewayPing *routeros.GatewayPingResult
)

// SetInsightAlertNotifier registers the Telegram admin notification callback
// used by Mikrozia Insight smart alerts (wired by web.Server at startup).
func SetInsightAlertNotifier(fn func(msg, buttonText, buttonURL string)) {
	insightAlertNotifierMu.Lock()
	insightAlertNotifier = fn
	insightAlertNotifierMu.Unlock()
}

// ProbeRouterOSGateway runs a lightweight read-only `/tool/ping` from the
// MikroTik host to 1.1.1.1 (when RouterOS API is configured) and caches the
// result for the Alerts tab.
func (s *IspHealthService) ProbeRouterOSGateway(ctx context.Context) {
	rosCfg := resolveRouterOSAPIConfig()
	if rosCfg.State != "connecting" {
		return
	}
	pctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	res := s.routerosClient.PingGateway(pctx, routeros.NATConnConfig{
		Host:     rosCfg.Host,
		Port:     rosCfg.Port,
		Username: rosCfg.Username,
		Password: rosCfg.Password,
	}, "1.1.1.1")
	res.CheckedAt = time.Now().Unix()
	gatewayPingMu.Lock()
	lastGatewayPing = &res
	gatewayPingMu.Unlock()
}

// NodeLinkHealth summarizes the Master <-> Remote Node link status shown in
// the Alerts tab so admins can distinguish DC/link failures from ISP DPI blocks.
type NodeLinkHealth struct {
	NodeId        int    `json:"nodeId"`
	NodeName      string `json:"nodeName"`
	Address       string `json:"address"`
	Status        string `json:"status"` // "online", "offline", "unknown"
	LatencyMs     int    `json:"latencyMs"`
	LastHeartbeat int64  `json:"lastHeartbeat"`
	XrayState     string `json:"xrayState,omitempty"`
}

// ProbingEntry scores active probing / pre-block risk (0..100) for one
// (Node, Inbound) over the recent window compared against its 24h baseline.
type ProbingEntry struct {
	Key              string  `json:"key"`
	NodeId           int     `json:"nodeId"`
	NodeName         string  `json:"nodeName"`
	InboundId        int     `json:"inboundId"`
	Remark           string  `json:"remark"`
	Protocol         string  `json:"protocol"`
	Port             int     `json:"port"`
	NetProto         string  `json:"netProto"`
	Score            int     `json:"score"`     // 0..100
	RiskLevel        string  `json:"riskLevel"` // "high", "medium", "low"
	RecentSamples    int     `json:"recentSamples"`
	UnrepliedBurst   int     `json:"unrepliedBurst"`
	EarlyDropBurst   int     `json:"earlyDropBurst"`
	UnrepliedRate    float64 `json:"unrepliedRate"`
	EarlyDropRate    float64 `json:"earlyDropRate"`
	BaselineFailRate float64 `json:"baselineFailRate"`
	AffectedIsps     int     `json:"affectedIsps"`
	ActionEn         string  `json:"actionEn"`
	ActionFa         string  `json:"actionFa"`
}

// IspAlert represents one actionable intelligence alert:
//   - "isp_outage": ISP degraded/blocked across >= 2 distinct nodes (network outage, do NOT rotate server IP)
//   - "path_blocked": single (ISP, Node, Inbound) blocked while alternative exists
//   - "path_degraded": single (ISP, Node, Inbound) degraded
//   - "probing": (Node, Inbound) probing score >= 40
type IspAlert struct {
	Id            string `json:"id"`
	Kind          string `json:"kind"`     // "isp_outage", "path_blocked", "path_degraded", "probing"
	Severity      string `json:"severity"` // "critical", "warning", "info"
	Asn           int    `json:"asn"`
	IspName       string `json:"ispName"`
	IspLabelFa    string `json:"ispLabelFa"`
	NodeName      string `json:"nodeName"`
	InboundRemark string `json:"inboundRemark"`
	Score         int    `json:"score"`
	TitleEn       string `json:"titleEn"`
	TitleFa       string `json:"titleFa"`
	DetailEn      string `json:"detailEn"`
	DetailFa      string `json:"detailFa"`
	AlternativeEn string `json:"alternativeEn,omitempty"`
	AlternativeFa string `json:"alternativeFa,omitempty"`
	DetectedAt    int64  `json:"detectedAt,omitempty"`
}

// IspAlertsResponse is returned by GET /panel/api/insight/alerts.
type IspAlertsResponse struct {
	Hours       int                         `json:"hours"`
	Alerts      []IspAlert                  `json:"alerts"`
	Probing     []ProbingEntry              `json:"probing"`
	NodeLinks   []NodeLinkHealth            `json:"nodeLinks"`
	GatewayPing *routeros.GatewayPingResult `json:"gatewayPing,omitempty"`
}

// GetAlertsAndProbing evaluates active probing risk per (Node, Inbound) and
// classifies ISP-wide outages vs. single-path blocks with working alternatives.
func (s *IspHealthService) GetAlertsAndProbing(hours int) (*IspAlertsResponse, error) {
	if hours <= 0 || hours > 24 {
		hours = 6
	}
	db := database.GetDB()
	nowHour := (time.Now().Unix() / 3600) * 3600
	recentCutoff := nowHour - int64(hours)*3600
	baselineCutoff := nowHour - 24*3600

	var allBuckets []model.IspHealthBucket
	if err := db.Where("bucket_hour >= ?", baselineCutoff).Find(&allBuckets).Error; err != nil {
		return nil, err
	}

	nodeNameByID := map[int]string{0: "Local"}
	var nodes []model.Node
	_ = db.Find(&nodes).Error
	for _, n := range nodes {
		nodeNameByID[n.Id] = n.Name
	}

	type probeAgg struct {
		nodeId        int
		nodeName      string
		inboundId     int
		remark        string
		protocol      string
		port          int
		netProto      string
		recentSamples int
		recentUnrep   int
		recentEarly   int
		baseSamples   int
		baseFails     int
		ispSet        map[string]struct{}
	}
	probeMap := map[string]*probeAgg{}

	type ispPathAgg struct {
		nodeId     int
		nodeName   string
		inboundId  int
		remark     string
		protocol   string
		port       int
		samples    int
		healthy    int
		unreplied  int
		earlyDrop  int
		switchAway int
		bytesTotal int64
	}
	type ispGroup struct {
		asn     int
		name    string
		labelFa string
		paths   map[string]*ispPathAgg
	}
	ispGroups := map[string]*ispGroup{}

	verifiedASNs, verifiedNames := loadVerifiedSubscriberISPs(db)
	hasVerified := len(verifiedASNs) > 0 || len(verifiedNames) > 0

	for _, b := range allBuckets {
		if b.Samples <= 0 {
			continue
		}
		if hasVerified && !isVerifiedSubscriberISP(b.Asn, b.IspName, verifiedASNs, verifiedNames) {
			continue
		}
		// Skip datacenter/VPS/private buckets so cloud/VPN hits never generate ISP alerts.
		lt := b.LineType
		if canon, ok := insight.CanonicalISP(b.Asn); ok {
			lt = canon.LineType
		} else if lt == "" || lt == "fixed" {
			lt = insight.GuessLineType(b.IspName)
		}
		if lt == "datacenter" || lt == "private" {
			continue
		}
		nodeName := b.NodeName
		if nodeName == "" {
			nodeName = nodeNameByID[b.NodeId]
		}
		if nodeName == "" {
			nodeName = "Local"
		}
		remark := b.InboundRemark
		if remark == "" {
			remark = b.InboundTag
		}
		netP := protocolNetKind(b.Protocol)
		pKey := fmt.Sprintf("%d:%s:%d", b.NodeId, strings.ToLower(b.Protocol), b.Port)

		pa := probeMap[pKey]
		if pa == nil {
			pa = &probeAgg{
				nodeId:    b.NodeId,
				nodeName:  nodeName,
				inboundId: b.InboundId,
				remark:    remark,
				protocol:  strings.ToLower(b.Protocol),
				port:      b.Port,
				netProto:  netP,
				ispSet:    make(map[string]struct{}),
			}
			probeMap[pKey] = pa
		}

		isRecent := b.BucketHour >= recentCutoff
		if isRecent {
			pa.recentSamples += b.Samples
			pa.recentUnrep += b.UnrepliedSamples
			pa.recentEarly += b.EarlyDropSamples
			ispName := insight.CleanISPName(b.IspName)
			labelFa := b.IspLabelFa
			if canon, ok := insight.CanonicalISP(b.Asn); ok {
				ispName = canon.Name
				labelFa = canon.LabelFa
			} else if labelFa == b.IspName || labelFa == "" {
				labelFa = ispName
			}
			ispKey := fmt.Sprintf("%d:%s", b.Asn, ispName)
			if b.UnrepliedSamples > 0 || b.EarlyDropSamples > 0 {
				pa.ispSet[ispKey] = struct{}{}
			}

			ig := ispGroups[ispKey]
			if ig == nil {
				ig = &ispGroup{
					asn:     b.Asn,
					name:    ispName,
					labelFa: labelFa,
					paths:   map[string]*ispPathAgg{},
				}
				ispGroups[ispKey] = ig
			}
			ip := ig.paths[pKey]
			if ip == nil {
				ip = &ispPathAgg{
					nodeId:    b.NodeId,
					nodeName:  nodeName,
					inboundId: b.InboundId,
					remark:    remark,
					protocol:  strings.ToLower(b.Protocol),
					port:      b.Port,
				}
				ig.paths[pKey] = ip
			}
			ip.samples += b.Samples
			ip.healthy += b.HealthySamples
			ip.unreplied += b.UnrepliedSamples
			ip.earlyDrop += b.EarlyDropSamples
			ip.switchAway += b.SwitchAwayCount
			ip.bytesTotal += b.BytesTotal
		} else {
			pa.baseSamples += b.Samples
			pa.baseFails += b.UnrepliedSamples + b.EarlyDropSamples
		}
	}

	probing := make([]ProbingEntry, 0)
	alerts := make([]IspAlert, 0)

	// 1. Evaluate Probing Radar scores per (Node, Inbound).
	for key, pa := range probeMap {
		if pa.recentSamples < 5 {
			continue
		}
		unrepRate := float64(pa.recentUnrep) * 100.0 / float64(pa.recentSamples)
		earlyRate := float64(pa.recentEarly) * 100.0 / float64(pa.recentSamples)
		recentFailRate := unrepRate + earlyRate

		baseFailRate := 0.0
		if pa.baseSamples >= 5 {
			baseFailRate = float64(pa.baseFails) * 100.0 / float64(pa.baseSamples)
		}

		score := 0
		// Unreplied SYN/UDP burst component (0..50)
		if pa.recentUnrep >= 5 {
			score += int(math.Min(50, unrepRate*0.65))
		}
		// Early Drop / DPI RST spike component (0..30)
		if pa.recentEarly >= 4 {
			score += int(math.Min(30, earlyRate*0.6))
		}
		// Baseline spike bonus (+20 if failure rate jumped >= 2.5x normal baseline)
		if pa.baseSamples >= 5 && recentFailRate >= 25 && recentFailRate >= baseFailRate*2.5 {
			score += 20
		}
		// Multi-ISP simultaneous probing bonus (+15)
		if len(pa.ispSet) >= 2 && (unrepRate >= 25 || earlyRate >= 20) {
			score += 15
		}
		if score > 100 {
			score = 100
		}

		risk := "low"
		actionEn := "Normal traffic pattern; no action needed."
		actionFa := "الگوی ترافیک عادی است؛ نیازی به تغییر نیست."
		if score >= 60 {
			risk = "high"
			actionEn = "High probing/filtering risk — rotate SNI/Target or move to a fresh port."
			actionFa = "ریسک بالای پروب/فیلترینگ — پیشنهاد می\u200cشود SNI/Target یا پورت را پیشگیرانه تغییر دهید."
		} else if score >= 40 {
			risk = "medium"
			actionEn = "Elevated probe/drop activity — monitor closely and keep a spare port ready."
			actionFa = "افزایش مشکوک خطا/پروب — زیر نظر بگیرید و یک پورت یا SNI جایگزین آماده داشته باشید."
		}

		entry := ProbingEntry{
			Key:              key,
			NodeId:           pa.nodeId,
			NodeName:         pa.nodeName,
			InboundId:        pa.inboundId,
			Remark:           pa.remark,
			Protocol:         pa.protocol,
			Port:             pa.port,
			NetProto:         pa.netProto,
			Score:            score,
			RiskLevel:        risk,
			RecentSamples:    pa.recentSamples,
			UnrepliedBurst:   pa.recentUnrep,
			EarlyDropBurst:   pa.recentEarly,
			UnrepliedRate:    math.Round(unrepRate*10) / 10,
			EarlyDropRate:    math.Round(earlyRate*10) / 10,
			BaselineFailRate: math.Round(baseFailRate*10) / 10,
			AffectedIsps:     len(pa.ispSet),
			ActionEn:         actionEn,
			ActionFa:         actionFa,
		}
		probing = append(probing, entry)

		if score >= 40 {
			sev := "warning"
			if score >= 60 {
				sev = "critical"
			}
			alerts = append(alerts, IspAlert{
				Id:            "probe:" + key,
				Kind:          "probing",
				Severity:      sev,
				NodeName:      pa.nodeName,
				InboundRemark: pa.remark,
				Score:         score,
				TitleEn:       fmt.Sprintf("Probing risk on %s (%s) — score %d/100", pa.remark, pa.nodeName, score),
				TitleFa:       fmt.Sprintf("هشدار پروب روی %s (%s) — امتیاز %d از ۱۰۰", pa.remark, pa.nodeName, score),
				DetailEn:      fmt.Sprintf("%.1f%% unreplied (%d) and %.1f%% early drops (%d) across %d ISP(s).", entry.UnrepliedRate, pa.recentUnrep, entry.EarlyDropRate, pa.recentEarly, len(pa.ispSet)),
				DetailFa:      fmt.Sprintf("%.1f%% بی\u200cپاسخ (%d) و %.1f%% قطع زودهنگام (%d) روی %d اپراتور.", entry.UnrepliedRate, pa.recentUnrep, entry.EarlyDropRate, pa.recentEarly, len(pa.ispSet)),
				AlternativeEn: actionEn,
				AlternativeFa: actionFa,
			})
		}
	}

	sort.Slice(probing, func(i, j int) bool {
		if probing[i].Score != probing[j].Score {
			return probing[i].Score > probing[j].Score
		}
		return probing[i].RecentSamples > probing[j].RecentSamples
	})

	// 2. Classify ISP-Wide Outages vs. Single-Path Blocks/Degradations.
	for ispKey, ig := range ispGroups {
		type evaluated struct {
			p  *ispPathAgg
			sc insight.ScoreResult
		}
		var evals []evaluated
		var bestHealthy *evaluated
		var bestHealthyRank float64
		nodesDegraded := map[int]bool{}
		nodesHealthy := map[int]bool{}

		for _, p := range ig.paths {
			sc := insight.ComputeScore(insight.MetricsInput{
				Samples:          p.samples,
				HealthySamples:   p.healthy,
				UnrepliedSamples: p.unreplied,
				EarlyDropSamples: p.earlyDrop,
				SwitchAwayCount:  p.switchAway,
			})
			if sc.Status == insight.StatusInsufficient {
				continue
			}
			ev := evaluated{p: p, sc: sc}
			evals = append(evals, ev)
			if sc.Status == insight.StatusHealthy {
				nodesHealthy[p.nodeId] = true
				r := insight.EffectiveRankFair(sc.ExactScore, p.samples, p.bytesTotal, 0)
				if bestHealthy == nil || r > bestHealthyRank || (r == bestHealthyRank && p.samples > bestHealthy.p.samples) {
					copyEv := ev
					bestHealthy = &copyEv
					bestHealthyRank = r
				}
			} else if sc.Score < 50 && p.samples >= 10 {
				nodesDegraded[p.nodeId] = true
			}
		}

		// ISP-Wide Outage: >= 2 distinct nodes degraded simultaneously and NO healthy node exists!
		if len(nodesDegraded) >= 2 && len(nodesHealthy) == 0 {
			alerts = append(alerts, IspAlert{
				Id:         "outage:" + ispKey,
				Kind:       "isp_outage",
				Severity:   "critical",
				Asn:        ig.asn,
				IspName:    ig.name,
				IspLabelFa: ig.labelFa,
				Score:      0,
				TitleEn:    fmt.Sprintf("ISP-wide outage detected for %s across %d nodes", ig.name, len(nodesDegraded)),
				TitleFa:    fmt.Sprintf("اختلال سراسری اپراتور %s روی %d نود همزمان", ig.labelFa, len(nodesDegraded)),
				DetailEn:   "All monitored paths on multiple independent nodes degraded simultaneously. This indicates an operator/network outage rather than a blocked server IP — do NOT rotate server IPs.",
				DetailFa:   "همهٔ مسیرهای رصدشده روی چند نود مستقل همزمان افت کرده\u200cاند. این نشانهٔ اختلال سراسری اپراتور/اینترنت است نه فیلتر شدن IP سرور — نیازی به تغییر IP سرور نیست.",
			})
			continue
		}

		// Protocol Whitelisting Detector: ALL observed UDP/QUIC paths degraded or
		// blocked on this ISP while at least one TCP path remains healthy.
		udpTotal, udpBad, udpBlocked, tcpHealthy := 0, 0, 0, 0
		var bestTCP *evaluated
		var bestTCPRank float64
		for _, ev := range evals {
			np := protocolNetKind(ev.p.protocol)
			if np == "udp" {
				if ev.p.samples < 10 {
					continue
				}
				udpTotal++
				if ev.sc.Status == insight.StatusBlocked || ev.sc.Status == insight.StatusDegraded || ev.sc.UnrepliedRate >= 35 {
					udpBad++
				}
				if ev.sc.Status == insight.StatusBlocked && ev.sc.UnrepliedRate >= 50 {
					udpBlocked++
				}
			} else if ev.sc.Status == insight.StatusHealthy {
				tcpHealthy++
				r := insight.EffectiveRankFair(ev.sc.ExactScore, ev.p.samples, ev.p.bytesTotal, 0)
				if bestTCP == nil || r > bestTCPRank || (r == bestTCPRank && ev.p.samples > bestTCP.p.samples) {
					c := ev
					bestTCP = &c
					bestTCPRank = r
				}
			}
		}
		if ((udpTotal >= 2 && udpBad == udpTotal) || (udpTotal == 1 && udpBlocked == 1)) && tcpHealthy > 0 && bestTCP != nil {
			alerts = append(alerts, IspAlert{
				Id:            "udp_whitelist:" + ispKey,
				Kind:          "udp_whitelist_block",
				Severity:      "critical",
				Asn:           ig.asn,
				IspName:       ig.name,
				IspLabelFa:    ig.labelFa,
				Score:         0,
				TitleEn:       fmt.Sprintf("UDP/QUIC protocol whitelisting block detected on %s", ig.name),
				TitleFa:       fmt.Sprintf("مسدودسازی سراسری پروتکل\u200cهای UDP/QUIC روی %s شناسایی شد", ig.labelFa),
				DetailEn:      fmt.Sprintf("All %d UDP/QUIC inbound(s) (Hysteria2/TUIC/AWG/MASQUE) failed on %s while TCP paths remain healthy — classic ISP UDP whitelisting/throttling.", udpTotal, ig.name),
				DetailFa:      fmt.Sprintf("همهٔ %d اینباند UDP/QUIC (مثل Hysteria2 / TUIC / AWG / MASQUE) روی %s افت شدید دارند در حالی که مسیرهای TCP سالم\u200cاند — الگوی کلاسیک فیلترینگ UDP اپراتور.", udpTotal, ig.labelFa),
				AlternativeEn: fmt.Sprintf("Switch %s subscribers to TCP/REALITY: %s on %s (score %d/100)", ig.name, bestTCP.p.remark, bestTCP.p.nodeName, bestTCP.sc.Score),
				AlternativeFa: fmt.Sprintf("پیشنهاد: هدایت کاربران %s به TCP/REALITY (\u2066%s\u2069 روی نود \u2066%s\u2069، امتیاز %d از ۱۰۰)", ig.labelFa, bestTCP.p.remark, bestTCP.p.nodeName, bestTCP.sc.Score),
			})
		}

		for _, ev := range evals {
			// Speed Throttling Detector via EventStore throttled flow signals.
			throttledEvs := 0
			for _, cev := range insight.DefaultEventStore().Query(ev.p.nodeId, ev.p.inboundId, ig.asn, ig.name, hours, 40) {
				if cev.Signal == "throttled" {
					throttledEvs++
				}
			}
			if throttledEvs >= 5 && ev.sc.Score < 85 && ev.sc.Status != insight.StatusBlocked {
				alerts = append(alerts, IspAlert{
					Id:            fmt.Sprintf("throttling:%s:%d:%d", ispKey, ev.p.nodeId, ev.p.inboundId),
					Kind:          "throttling",
					Severity:      "warning",
					Asn:           ig.asn,
					IspName:       ig.name,
					IspLabelFa:    ig.labelFa,
					NodeName:      ev.p.nodeName,
					InboundRemark: ev.p.remark,
					Score:         ev.sc.Score,
					TitleEn:       fmt.Sprintf("Bandwidth throttling suspected for %s on %s (%s)", ig.name, ev.p.remark, ev.p.nodeName),
					TitleFa:       fmt.Sprintf("احتمال محدودیت سرعت (Throttling) برای %s روی \u2066%s\u2069 (\u2066%s\u2069)", ig.labelFa, ev.p.remark, ev.p.nodeName),
					DetailEn:      fmt.Sprintf("Detected %d established sessions with abnormally low byte throughput despite high packet counts — typical DPI speed shaping.", throttledEvs),
					DetailFa:      fmt.Sprintf("%d سشن متصل با حجم انتقال بسیار پایین نسبت به تعداد پکت\u200cها مشاهده شد — نشانهٔ خفه\u200cکردن سرعت توسط DPI.", throttledEvs),
				})
			}

			if ev.sc.Status != insight.StatusBlocked && ev.sc.Status != insight.StatusDegraded {
				continue
			}
			// Require enough samples to avoid noisy false-positive alerts on tiny 3-6 sample blips.
			if ev.sc.Status == insight.StatusDegraded && ev.p.samples < 15 {
				continue
			}
			if ev.sc.Status == insight.StatusBlocked && ev.p.samples < 10 {
				continue
			}
			kind := "path_degraded"
			sev := "warning"
			titleEn := fmt.Sprintf("%s degraded on %s (%s) — %d/100", ig.name, ev.p.remark, ev.p.nodeName, ev.sc.Score)
			titleFa := fmt.Sprintf("افت کیفیت %s روی %s (%s) — امتیاز %d از ۱۰۰", ig.labelFa, ev.p.remark, ev.p.nodeName, ev.sc.Score)
			if ev.sc.Status == insight.StatusBlocked {
				kind = "path_blocked"
				sev = "critical"
				titleEn = fmt.Sprintf("%s blocked on %s (%s) — %d/100", ig.name, ev.p.remark, ev.p.nodeName, ev.sc.Score)
				titleFa = fmt.Sprintf("مسدودیت %s روی %s (%s) — امتیاز %d از ۱۰۰", ig.labelFa, ev.p.remark, ev.p.nodeName, ev.sc.Score)
			}
			altEn, altFa := "", ""
			if bestHealthy != nil {
				altEn = fmt.Sprintf("Working alternative: %s on %s (score %d/100)", bestHealthy.p.remark, bestHealthy.p.nodeName, bestHealthy.sc.Score)
				altFa = fmt.Sprintf("مسیر جایگزین سالم: %s روی نود %s (امتیاز %d از ۱۰۰)", bestHealthy.p.remark, bestHealthy.p.nodeName, bestHealthy.sc.Score)
			}
			alerts = append(alerts, IspAlert{
				Id:            fmt.Sprintf("%s:%s:%d:%d", kind, ispKey, ev.p.nodeId, ev.p.inboundId),
				Kind:          kind,
				Severity:      sev,
				Asn:           ig.asn,
				IspName:       ig.name,
				IspLabelFa:    ig.labelFa,
				NodeName:      ev.p.nodeName,
				InboundRemark: ev.p.remark,
				Score:         ev.sc.Score,
				TitleEn:       titleEn,
				TitleFa:       titleFa,
				DetailEn:      fmt.Sprintf("Pass rate %.1f%%, Conntrack unreplied %.1f%%, Early drops %.1f%% (%d samples).", ev.sc.PassRate, ev.sc.UnrepliedRate, ev.sc.EarlyDropRate, ev.p.samples),
				DetailFa:      fmt.Sprintf("نرخ موفقیت %.1f%%، بی\u200cپاسخ Conntrack %.1f%%، قطع زودهنگام %.1f%% (%d نمونه).", ev.sc.PassRate, ev.sc.UnrepliedRate, ev.sc.EarlyDropRate, ev.p.samples),
				AlternativeEn: altEn,
				AlternativeFa: altFa,
			})
		}
	}

	sevWeight := func(s string) int {
		switch s {
		case "critical":
			return 0
		case "warning":
			return 1
		default:
			return 2
		}
	}
	sort.Slice(alerts, func(i, j int) bool {
		if sevWeight(alerts[i].Severity) != sevWeight(alerts[j].Severity) {
			return sevWeight(alerts[i].Severity) < sevWeight(alerts[j].Severity)
		}
		return alerts[i].Id < alerts[j].Id
	})

	nodeLinks := make([]NodeLinkHealth, 0, len(nodes))
	for _, n := range nodes {
		if !n.Enable {
			continue
		}
		st := strings.ToLower(strings.TrimSpace(n.Status))
		if st == "" {
			st = "unknown"
		}
		nodeLinks = append(nodeLinks, NodeLinkHealth{
			NodeId:        n.Id,
			NodeName:      n.Name,
			Address:       n.Address,
			Status:        st,
			LatencyMs:     n.LatencyMs,
			LastHeartbeat: n.LastHeartbeat,
			XrayState:     n.XrayState,
		})
	}

	gatewayPingMu.RLock()
	var gwCopy *routeros.GatewayPingResult
	if lastGatewayPing != nil {
		c := *lastGatewayPing
		gwCopy = &c
	}
	gatewayPingMu.RUnlock()

	nowUnix := time.Now().Unix()
	for i := range alerts {
		if alerts[i].DetectedAt == 0 {
			alerts[i].DetectedAt = nowUnix
		}
	}

	return &IspAlertsResponse{
		Hours:       hours,
		Alerts:      alerts,
		Probing:     probing,
		NodeLinks:   nodeLinks,
		GatewayPing: gwCopy,
	}, nil
}

// DispatchTelegramAlerts checks critical Mikrozia Insight alerts and sends a
// concise, cooldown-protected (30m per alert ID) Telegram message to admins
// when insightTgAlertsEnabled is enabled.
func (s *IspHealthService) DispatchTelegramAlerts() int {
	enabled, err := (&SettingService{}).getBool("insightTgAlertsEnabled")
	if err != nil || !enabled {
		return 0
	}
	insightAlertNotifierMu.RLock()
	notify := insightAlertNotifier
	insightAlertNotifierMu.RUnlock()
	if notify == nil {
		return 0
	}

	resp, err := s.GetAlertsAndProbing(6)
	if err != nil || resp == nil || len(resp.Alerts) == 0 {
		return 0
	}

	now := time.Now()
	const cooldown = 30 * time.Minute
	var toSend []IspAlert

	insightAlertCooldownMu.Lock()
	for _, a := range resp.Alerts {
		if a.Severity != "critical" && a.Kind != "udp_whitelist_block" {
			continue
		}
		if last, ok := insightAlertLastSent[a.Id]; ok && now.Sub(last) < cooldown {
			continue
		}
		insightAlertLastSent[a.Id] = now
		toSend = append(toSend, a)
		if len(toSend) >= 3 {
			break
		}
	}
	insightAlertCooldownMu.Unlock()

	if len(toSend) == 0 {
		return 0
	}
	var sb strings.Builder
	sb.WriteString("🚨 Mikrozia Insight Alert\n\n")
	for _, a := range toSend {
		sb.WriteString("• ")
		sb.WriteString(a.TitleEn)
		sb.WriteString("\n  ")
		sb.WriteString(a.DetailEn)
		if a.AlternativeEn != "" {
			sb.WriteString("\n  👉 ")
			sb.WriteString(a.AlternativeEn)
		}
		sb.WriteString("\n\n")
	}
	notify(strings.TrimSpace(sb.String()), "🔍 Open Mikrozia Insight", buildInsightPanelURL())
	return len(toSend)
}

func buildInsightPanelURL() string {
	ss := &SettingService{}
	domain, _ := ss.getString("webDomain")
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return ""
	}
	port, _ := ss.GetPort()
	basePath, _ := ss.GetBasePath()
	certFile, _ := ss.GetCertFile()
	scheme := "http"
	if strings.TrimSpace(certFile) != "" {
		scheme = "https"
	}
	basePath = "/" + strings.Trim(strings.TrimSpace(basePath), "/")
	if basePath == "/" {
		basePath = ""
	}
	portPart := ""
	isDefaultPort := (scheme == "https" && port == 443) || (scheme == "http" && port == 80)
	if port > 0 && !isDefaultPort {
		portPart = ":" + strconv.Itoa(port)
	}
	return fmt.Sprintf("%s://%s%s%s/panel/isp-health", scheme, domain, portPart, basePath)
}
