package sub

import (
	"sort"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
)

const (
	ispSortWindowHours         = 24
	ispRecommendMinScore       = 65
	ispRecommendMinSamples     = 3
	ispQuarantineMaxScore      = 20
	ispQuarantineMinConfidence = 50
)

// SetClientIP attaches the requesting subscriber's IP address to this
// per-request SubService so ISP-Aware sorting and Subscription Page badges
// can tailor config ordering to the subscriber's real operator.
func (s *SubService) SetClientIP(ip string) {
	s.clientIP = strings.TrimSpace(ip)
}

// SetProbeURL attaches the optional Mikrozia Probe 204 URL to this per-request
// SubService so Clash url-test/fallback and Xray JSON observatory can report
// live client-side reachability back to ISP Health.
func (s *SubService) SetProbeURL(u string) {
	s.probeURL = strings.TrimSpace(u)
}

// applyIspHealthSort resolves the subscriber's ISP from s.clientIP, computes
// 24h composite health scores from isp_health_buckets for that operator, sets
// s.detectedISP and s.ispBestRemark for the Subscription Page, and — when
// subHostSortMode == "isp-health" — stably reorders inbounds so the healthiest
// configs for this operator appear first. When subIspAutoQuarantine is enabled,
// confirmed-blocked inbounds (score < 20, confidence >= 50%) are temporarily
// omitted for that ISP while always preserving at least 1 fallback inbound.
func (s *SubService) applyIspHealthSort(inbounds []*model.Inbound) []*model.Inbound {
	s.detectedISP = insight.ISPInfo{}
	s.ispBestRemark = ""
	if s.clientIP == "" || len(inbounds) == 0 {
		return inbounds
	}

	isp := insight.DefaultResolver().Lookup(s.clientIP)
	if isp.LineType == "private" || (isp.ASN == 0 && isp.Name == "") {
		return inbounds
	}
	s.detectedISP = isp

	db := database.GetDB()
	if db == nil {
		return inbounds
	}
	cutoff := ((time.Now().Unix() / 3600) - ispSortWindowHours) * 3600
	var buckets []model.IspHealthBucket
	query := db.Where("bucket_hour >= ?", cutoff)
	if isp.ASN > 0 {
		query = query.Where("asn = ? OR isp_name = ?", isp.ASN, isp.Name)
	} else {
		query = query.Where("isp_name = ?", isp.Name)
	}
	if err := query.Find(&buckets).Error; err != nil || len(buckets) == 0 {
		return inbounds
	}

	type aggKey struct {
		nodeID int
		proto  string
		port   int
	}
	type aggCounters struct {
		samples    int
		healthy    int
		unreplied  int
		earlyDrop  int
		switchAway int
		rttSum     float64
		rttCount   int
	}
	byLocalID := make(map[int]*aggCounters)
	byNodeProtoPort := make(map[aggKey]*aggCounters)

	addTo := func(c *aggCounters, b model.IspHealthBucket) {
		c.samples += b.Samples
		c.healthy += b.HealthySamples
		c.unreplied += b.UnrepliedSamples
		c.earlyDrop += b.EarlyDropSamples
		c.switchAway += b.SwitchAwayCount
		if b.AvgRttMs > 0 && b.Samples > 0 {
			c.rttSum += b.AvgRttMs * float64(b.Samples)
			c.rttCount += b.Samples
		}
	}

	for _, b := range buckets {
		if b.NodeId == 0 {
			c := byLocalID[b.InboundId]
			if c == nil {
				c = &aggCounters{}
				byLocalID[b.InboundId] = c
			}
			addTo(c, b)
		} else {
			k := aggKey{
				nodeID: b.NodeId,
				proto:  strings.ToLower(strings.TrimSpace(b.Protocol)),
				port:   b.Port,
			}
			c := byNodeProtoPort[k]
			if c == nil {
				c = &aggCounters{}
				byNodeProtoPort[k] = c
			}
			addTo(c, b)
		}
	}

	scoreForInbound := func(ib *model.Inbound) (insight.ScoreResult, int, bool) {
		var c *aggCounters
		if ib.NodeID == nil || *ib.NodeID == 0 {
			c = byLocalID[ib.Id]
		} else {
			k := aggKey{
				nodeID: *ib.NodeID,
				proto:  strings.ToLower(string(ib.Protocol)),
				port:   ib.Port,
			}
			c = byNodeProtoPort[k]
		}
		if c == nil || c.samples < ispRecommendMinSamples {
			return insight.ScoreResult{Status: insight.StatusInsufficient}, 0, false
		}
		avgRtt := 0.0
		if c.rttCount > 0 {
			avgRtt = c.rttSum / float64(c.rttCount)
		}
		sc := insight.ComputeScore(insight.MetricsInput{
			Samples:          c.samples,
			HealthySamples:   c.healthy,
			UnrepliedSamples: c.unreplied,
			EarlyDropSamples: c.earlyDrop,
			SwitchAwayCount:  c.switchAway,
			AvgRttMs:         avgRtt,
		})
		return sc, c.samples, sc.Status != insight.StatusInsufficient
	}

	nodeLatencyByID := map[int]float64{}
	var nodeRows []model.Node
	if err := db.Select("id, latency_ms").Find(&nodeRows).Error; err == nil {
		for _, n := range nodeRows {
			if n.LatencyMs > 0 {
				nodeLatencyByID[n.Id] = float64(n.LatencyMs)
			}
		}
	}
	inboundLatency := func(ib *model.Inbound) float64 {
		if ib.NodeID == nil || *ib.NodeID == 0 {
			return 0
		}
		return nodeLatencyByID[*ib.NodeID]
	}

	scores := make(map[int]insight.ScoreResult, len(inbounds))
	sampleCounts := make(map[int]int, len(inbounds))
	hasScore := make(map[int]bool, len(inbounds))
	s.ispDegraded = false
	bestRank := -1.0
	bestRemark := ""
	for _, ib := range inbounds {
		if sc, cnt, ok := scoreForInbound(ib); ok {
			scores[ib.Id] = sc
			sampleCounts[ib.Id] = cnt
			hasScore[ib.Id] = true
			if sc.Status == insight.StatusBlocked || sc.Status == insight.StatusDegraded {
				s.ispDegraded = true
			}
			rank := insight.EffectiveRankWithLatency(sc.Score, cnt, inboundLatency(ib))
			if sc.Score >= ispRecommendMinScore && rank > bestRank {
				bestRank = rank
				remark := strings.TrimSpace(ib.Remark)
				if remark == "" {
					remark = ib.Tag
				}
				bestRemark = remark
			}
		}
	}
	s.ispBestRemark = bestRemark

	if !s.ispHealthSort || len(hasScore) == 0 {
		return inbounds
	}

	sort.SliceStable(inbounds, func(i, j int) bool {
		idI, idJ := inbounds[i].Id, inbounds[j].Id
		okI, okJ := hasScore[idI], hasScore[idJ]
		if okI != okJ {
			return okI
		}
		if !okI {
			return false
		}
		rI := insight.EffectiveRankWithLatency(scores[idI].Score, sampleCounts[idI], inboundLatency(inbounds[i]))
		rJ := insight.EffectiveRankWithLatency(scores[idJ].Score, sampleCounts[idJ], inboundLatency(inbounds[j]))
		if rI != rJ {
			return rI > rJ
		}
		return scores[idI].Score > scores[idJ].Score
	})

	// Diversity-Aware Fallback: keep #1 untouched and ensure #2 differs in
	// L4 transport (TCP <-> UDP) and/or node so a single UDP block or node
	// outage immediately fails over to an independent backup path.
	insight.ApplyDiversityFallback(
		inbounds,
		func(ib *model.Inbound) int {
			if sc, ok := scores[ib.Id]; ok {
				return sc.Score
			}
			return 0
		},
		func(ib *model.Inbound) int {
			if ib.NodeID != nil {
				return *ib.NodeID
			}
			return 0
		},
		func(ib *model.Inbound) string {
			return insight.ProtocolNetProto(string(ib.Protocol))
		},
	)

	if len(inbounds) > 0 {
		topIB := inbounds[0]
		topNodeID := 0
		if topIB.NodeID != nil {
			topNodeID = *topIB.NodeID
		}
		insight.DefaultEventStore().ObserveSubTopOffer(
			s.clientIP,
			topNodeID,
			topIB.Id,
			topIB.Port,
			strings.ToLower(string(topIB.Protocol)),
			isp,
			time.Now(),
		)
	}

	// Optional Auto-Quarantine: temporarily hide confirmed-blocked inbounds for
	// this ISP while always keeping at least one fallback inbound.
	var quarantineSetting model.Setting
	if err := db.Where("key = ?", "subIspAutoQuarantine").First(&quarantineSetting).Error; err == nil &&
		strings.EqualFold(strings.TrimSpace(quarantineSetting.Value), "true") && len(inbounds) > 1 {
		kept := make([]*model.Inbound, 0, len(inbounds))
		for _, ib := range inbounds {
			if sc, ok := scores[ib.Id]; ok && sc.Status == insight.StatusBlocked && sc.Confidence >= ispQuarantineMinConfidence {
				continue
			}
			kept = append(kept, ib)
		}
		if len(kept) > 0 {
			return kept
		}
	}
	return inbounds
}
