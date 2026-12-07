package service

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
)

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
}

// IspAlertsResponse is returned by GET /panel/api/insight/alerts.
type IspAlertsResponse struct {
	Hours   int            `json:"hours"`
	Alerts  []IspAlert     `json:"alerts"`
	Probing []ProbingEntry `json:"probing"`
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
	}
	type ispGroup struct {
		asn     int
		name    string
		labelFa string
		paths   map[string]*ispPathAgg
	}
	ispGroups := map[string]*ispGroup{}

	for _, b := range allBuckets {
		if b.Samples <= 0 {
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
			if b.UnrepliedSamples > 0 || b.EarlyDropSamples > 0 {
				pa.ispSet[fmt.Sprintf("%d:%s", b.Asn, b.IspName)] = struct{}{}
			}

			ispKey := fmt.Sprintf("%d:%s", b.Asn, b.IspName)
			ig := ispGroups[ispKey]
			if ig == nil {
				labelFa := b.IspLabelFa
				if labelFa == "" {
					labelFa = b.IspName
				}
				ig = &ispGroup{
					asn:     b.Asn,
					name:    b.IspName,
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
		} else {
			pa.baseSamples += b.Samples
			pa.baseFails += b.UnrepliedSamples + b.EarlyDropSamples
		}
	}

	var probing []ProbingEntry
	var alerts []IspAlert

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
			actionFa = "ریسک بالای پروب/فیلترینگ — پیشنهاد می‌شود SNI/Target یا پورت را پیشگیرانه تغییر دهید."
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
				DetailFa:      fmt.Sprintf("%.1f%% بی‌پاسخ (%d) و %.1f%% قطع زودهنگام (%d) روی %d اپراتور.", entry.UnrepliedRate, pa.recentUnrep, entry.EarlyDropRate, pa.recentEarly, len(pa.ispSet)),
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
				if bestHealthy == nil || sc.Score > bestHealthy.sc.Score {
					copyEv := ev
					bestHealthy = &copyEv
				}
			} else if sc.Score < 50 {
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
				DetailFa:   "همهٔ مسیرهای رصدشده روی چند نود مستقل همزمان افت کرده‌اند. این نشانهٔ اختلال سراسری اپراتور/اینترنت است نه فیلتر شدن IP سرور — نیازی به تغییر IP سرور نیست.",
			})
			continue
		}

		for _, ev := range evals {
			if ev.sc.Status != insight.StatusBlocked && ev.sc.Status != insight.StatusDegraded {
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
				DetailFa:      fmt.Sprintf("نرخ موفقیت %.1f%%، بی‌پاسخ Conntrack %.1f%%، قطع زودهنگام %.1f%% (%d نمونه).", ev.sc.PassRate, ev.sc.UnrepliedRate, ev.sc.EarlyDropRate, ev.p.samples),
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

	return &IspAlertsResponse{
		Hours:   hours,
		Alerts:  alerts,
		Probing: probing,
	}, nil
}
