package service

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var eventPersistOnce sync.Once

// ensureEventStorePersistence wires SQLite persistence into the process-wide
// EventStore and GeoResolver and hydrates recent rows so drill-down tables and
// province labels survive container restarts and upgrades.
func ensureEventStorePersistence() {
	store := insight.DefaultEventStore()
	geo := insight.DefaultGeoResolver()
	eventPersistOnce.Do(func() {
		store.SetPersistHook(func(ev insight.ConnectionEvent) {
			db := database.GetDB()
			if db == nil {
				return
			}
			_ = db.Create(&model.IspHealthEvent{
				Timestamp:   ev.Timestamp,
				NodeId:      ev.NodeId,
				NodeName:    ev.NodeName,
				InboundId:   ev.InboundId,
				Port:        ev.Port,
				Protocol:    ev.Protocol,
				Asn:         ev.ASN,
				IspName:     ev.ISPName,
				ClientEmail: ev.ClientEmail,
				ClientIp:    ev.ClientIP,
				ClientApp:   ev.ClientApp,
				Province:    ev.Province,
				Signal:      ev.Signal,
				Detail:      ev.Detail,
				Bytes:       ev.Bytes,
			}).Error
		})
		geo.SetPersistHook(func(info insight.GeoInfo) {
			db := database.GetDB()
			if db == nil || info.Prefix24 == "" {
				return
			}
			_ = db.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "prefix24"}},
				DoUpdates: clause.AssignmentColumns([]string{"country", "province", "province_fa", "city", "updated_at"}),
			}).Create(&model.IspGeoCache{
				Prefix24:   info.Prefix24,
				Country:    info.Country,
				Province:   info.Province,
				ProvinceFa: info.ProvinceFa,
				City:       info.City,
				UpdatedAt:  info.UpdatedAt,
			}).Error
		})
	})
	store.HydrateOnce(func() []insight.ConnectionEvent {
		db := database.GetDB()
		if db == nil {
			return nil
		}
		cutoff := time.Now().Add(-24 * time.Hour).Unix()
		var rows []model.IspHealthEvent
		if err := db.Where("timestamp >= ?", cutoff).Order("timestamp ASC").Limit(2000).Find(&rows).Error; err != nil {
			return nil
		}
		out := make([]insight.ConnectionEvent, 0, len(rows))
		for _, r := range rows {
			out = append(out, insight.ConnectionEvent{
				Timestamp:   r.Timestamp,
				NodeId:      r.NodeId,
				NodeName:    r.NodeName,
				InboundId:   r.InboundId,
				Port:        r.Port,
				Protocol:    r.Protocol,
				ASN:         r.Asn,
				ISPName:     r.IspName,
				ClientEmail: r.ClientEmail,
				ClientIP:    r.ClientIp,
				ClientApp:   r.ClientApp,
				Province:    r.Province,
				Signal:      r.Signal,
				Detail:      r.Detail,
				Bytes:       r.Bytes,
			})
		}
		return out
	})
	geo.HydrateOnce(func() []insight.GeoInfo {
		db := database.GetDB()
		if db == nil {
			return nil
		}
		cutoff := time.Now().Add(-30 * 24 * time.Hour).Unix()
		var rows []model.IspGeoCache
		if err := db.Where("updated_at >= ?", cutoff).Find(&rows).Error; err != nil {
			return nil
		}
		out := make([]insight.GeoInfo, 0, len(rows))
		for _, r := range rows {
			out = append(out, insight.GeoInfo{
				Prefix24:   r.Prefix24,
				Country:    r.Country,
				Province:   r.Province,
				ProvinceFa: r.ProvinceFa,
				City:       r.City,
				UpdatedAt:  r.UpdatedAt,
			})
		}
		return out
	})
}

// loadVerifiedSubscriberISPs returns the set of ASNs and ISP names that have at
// least one authenticated subscriber session (Xray / AmneziaWG / Node Relay) in
// isp_health_buckets, allowing Matrix, Blueprints, and Alerts to filter out
// unsolicited internet port-scanner noise without losing Conntrack block signals
// on real subscriber ISPs.
func loadVerifiedSubscriberISPs(db *gorm.DB) (map[int]bool, map[string]bool) {
	asns := make(map[int]bool)
	names := make(map[string]bool)
	if db == nil {
		return asns, names
	}
	var rows []struct {
		Asn     int
		IspName string
	}
	_ = db.Model(&model.IspHealthBucket{}).
		Select("DISTINCT asn, isp_name").
		Where("(source_mask & ?) != 0", insight.SourceXray).
		Scan(&rows).Error
	for _, r := range rows {
		if r.Asn > 0 {
			asns[r.Asn] = true
		}
		if r.IspName != "" {
			names[r.IspName] = true
		}
	}
	return asns, names
}

func isVerifiedSubscriberISP(asn int, ispName string, asns map[int]bool, names map[string]bool) bool {
	if asn > 0 && asns[asn] {
		return true
	}
	return ispName != "" && names[ispName]
}

// IspHourlyPoint represents one hourly bucket in a cell's 24h/7d trend chart.
type IspHourlyPoint struct {
	BucketHour        int64   `json:"bucketHour"`
	Score             int     `json:"score"`
	Samples           int     `json:"samples"`
	PassRate          float64 `json:"passRate"`
	UnrepliedRate     float64 `json:"unrepliedRate"`
	EarlyDropRate     float64 `json:"earlyDropRate"`
	BytesTotal        int64   `json:"bytesTotal"`
	AvgBytesPerSample int64   `json:"avgBytesPerSample"`
}

// IspCellDetailResponse powers the enhanced Cell Detail Modal with a 24h/7d
// hourly trend series and exact per-user/IP/app drill-down events.
type IspCellDetailResponse struct {
	Hours          int                       `json:"hours"`
	Hourly         []IspHourlyPoint          `json:"hourly"`
	Events         []insight.ConnectionEvent `json:"events"`
	ThrottledCount int                       `json:"throttledCount"`
	SubRetryCount  int                       `json:"subRetryCount"`
}

// GetCellDetail returns hourly trend buckets plus recent user/IP/app drill-down
// events for a specific (nodeId, inboundId, asn/ispName) matrix cell.
func (s *IspHealthService) GetCellDetail(nodeId, inboundId, asn int, ispName string, hours int) (*IspCellDetailResponse, error) {
	ensureEventStorePersistence()
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	cutoff := ((time.Now().Unix() / 3600) - int64(hours)) * 3600
	db := database.GetDB()

	query := db.Where("bucket_hour >= ? AND node_id = ?", cutoff, nodeId)
	if inboundId > 0 {
		query = query.Where("inbound_id = ?", inboundId)
	}
	if asn > 0 {
		query = query.Where("asn = ?", asn)
	} else if strings.TrimSpace(ispName) != "" {
		query = query.Where("isp_name = ?", strings.TrimSpace(ispName))
	}

	var buckets []model.IspHealthBucket
	if err := query.Order("bucket_hour ASC").Find(&buckets).Error; err != nil {
		return nil, err
	}

	type hAgg struct {
		samples    int
		healthy    int
		unreplied  int
		earlyDrop  int
		switchAway int
		bytes      int64
	}
	byHour := make(map[int64]*hAgg)
	for _, b := range buckets {
		a := byHour[b.BucketHour]
		if a == nil {
			a = &hAgg{}
			byHour[b.BucketHour] = a
		}
		a.samples += b.Samples
		a.healthy += b.HealthySamples
		a.unreplied += b.UnrepliedSamples
		a.earlyDrop += b.EarlyDropSamples
		a.switchAway += b.SwitchAwayCount
		a.bytes += b.BytesTotal
	}

	hourKeys := make([]int64, 0, len(byHour))
	for hk := range byHour {
		hourKeys = append(hourKeys, hk)
	}
	sort.Slice(hourKeys, func(i, j int) bool { return hourKeys[i] < hourKeys[j] })

	hourly := make([]IspHourlyPoint, 0, len(hourKeys))
	for _, hk := range hourKeys {
		a := byHour[hk]
		sc := insight.ComputeScore(insight.MetricsInput{
			Samples:          a.samples,
			HealthySamples:   a.healthy,
			UnrepliedSamples: a.unreplied,
			EarlyDropSamples: a.earlyDrop,
			SwitchAwayCount:  a.switchAway,
		})
		avgBytes := int64(0)
		if a.samples > 0 {
			avgBytes = a.bytes / int64(a.samples)
		}
		hourly = append(hourly, IspHourlyPoint{
			BucketHour:        hk,
			Score:             sc.Score,
			Samples:           a.samples,
			PassRate:          sc.PassRate,
			UnrepliedRate:     sc.UnrepliedRate,
			EarlyDropRate:     sc.EarlyDropRate,
			BytesTotal:        a.bytes,
			AvgBytesPerSample: avgBytes,
		})
	}

	store := insight.DefaultEventStore()
	cellEvents := store.Query(nodeId, inboundId, asn, ispName, hours, 60)
	// Also surface recent sub_retry frustration events for this ISP.
	ispEvents := store.Query(-1, 0, asn, ispName, hours, 40)
	throttledCount := 0
	for _, ev := range cellEvents {
		if ev.Signal == "throttled" {
			throttledCount++
		}
	}
	subRetryCount := 0
	for _, ev := range ispEvents {
		if ev.Signal == "sub_retry" {
			subRetryCount++
			if len(cellEvents) < 60 {
				cellEvents = append(cellEvents, ev)
			}
		}
	}
	sort.Slice(cellEvents, func(i, j int) bool { return cellEvents[i].Timestamp > cellEvents[j].Timestamp })

	return &IspCellDetailResponse{
		Hours:          hours,
		Hourly:         hourly,
		Events:         cellEvents,
		ThrottledCount: throttledCount,
		SubRetryCount:  subRetryCount,
	}, nil
}

// InsightSettings holds operator-configurable automation toggles and live ASN
// database status for Mikrozia Insight.
type InsightSettings struct {
	TgAlertsEnabled      bool `json:"tgAlertsEnabled"`
	AutoQuarantine       bool `json:"autoQuarantine"`
	IspHealthSortEnabled bool `json:"ispHealthSortEnabled"`
	ExternalAsnLoaded    bool `json:"externalAsnLoaded"`
	AsnRangeCount        int  `json:"asnRangeCount"`
}

// GetInsightSettings returns the current Mikrozia Insight toggle settings.
func (s *IspHealthService) GetInsightSettings() InsightSettings {
	ss := &SettingService{}
	tgAlerts, _ := ss.getBool("insightTgAlertsEnabled")
	quarantine, _ := ss.getBool("subIspAutoQuarantine")
	sortMode, _ := ss.getString("subHostSortMode")
	r := insight.DefaultResolver()
	return InsightSettings{
		TgAlertsEnabled:      tgAlerts,
		AutoQuarantine:       quarantine,
		IspHealthSortEnabled: strings.EqualFold(strings.TrimSpace(sortMode), "isp-health"),
		ExternalAsnLoaded:    r.ExternalLoaded(),
		AsnRangeCount:        r.RangeCount(),
	}
}

// SaveInsightSettings updates insightTgAlertsEnabled and subIspAutoQuarantine.
func (s *IspHealthService) SaveInsightSettings(tgAlerts, autoQuarantine bool) error {
	ss := &SettingService{}
	if err := ss.saveSetting("insightTgAlertsEnabled", boolStr(tgAlerts)); err != nil {
		return err
	}
	return ss.saveSetting("subIspAutoQuarantine", boolStr(autoQuarantine))
}

func boolStr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// SubPreviewItem describes one inbound's simulated position and status in a
// subscriber's subscription output for a specific ISP.
type SubPreviewItem struct {
	Rank        int    `json:"rank"`
	NodeId      int    `json:"nodeId"`
	NodeName    string `json:"nodeName"`
	InboundId   int    `json:"inboundId"`
	Remark      string `json:"remark"`
	Protocol    string `json:"protocol"`
	Port        int    `json:"port"`
	NetProto    string `json:"netProto"`
	Score       int    `json:"score"`
	Confidence  int    `json:"confidence"`
	Status      string `json:"status"`
	Recommended bool   `json:"recommended"`
	Quarantined bool   `json:"quarantined"`
}

// IspSubPreviewResponse is returned by GET /panel/api/insight/sub-preview.
type IspSubPreviewResponse struct {
	Asn                  int              `json:"asn"`
	IspName              string           `json:"ispName"`
	IspLabelFa           string           `json:"ispLabelFa"`
	IspHealthSortEnabled bool             `json:"ispHealthSortEnabled"`
	AutoQuarantine       bool             `json:"autoQuarantine"`
	Items                []SubPreviewItem `json:"items"`
}

// GetSubPreview simulates the exact subscription ordering (and optional
// auto-quarantine) that subscribers on the given ISP receive right now.
func (s *IspHealthService) GetSubPreview(asn int, ispName string, hours int) (*IspSubPreviewResponse, error) {
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	settings := s.GetInsightSettings()
	db := database.GetDB()

	nodeNameByID := map[int]string{0: "Local"}
	var nodes []model.Node
	_ = db.Find(&nodes).Error
	for _, n := range nodes {
		nodeNameByID[n.Id] = n.Name
	}

	var inbounds []model.Inbound
	if err := db.Where("enable = ?", true).Order("id ASC").Find(&inbounds).Error; err != nil {
		return nil, err
	}

	cutoff := ((time.Now().Unix() / 3600) - int64(hours)) * 3600
	var buckets []model.IspHealthBucket
	bq := db.Where("bucket_hour >= ?", cutoff)
	if asn > 0 {
		bq = bq.Where("asn = ?", asn)
	} else if strings.TrimSpace(ispName) != "" {
		bq = bq.Where("isp_name = ?", strings.TrimSpace(ispName))
	}
	_ = bq.Find(&buckets).Error

	resolvedName := strings.TrimSpace(ispName)
	resolvedLabelFa := resolvedName
	for _, b := range buckets {
		if b.IspName != "" {
			resolvedName = b.IspName
		}
		if b.IspLabelFa != "" {
			resolvedLabelFa = b.IspLabelFa
		}
		if resolvedName != "" && resolvedLabelFa != "" {
			break
		}
	}

	type agg struct {
		samples, healthy, unreplied, earlyDrop, switchAway int
	}
	byKey := make(map[string]*agg)
	for _, b := range buckets {
		colKey := buildPreviewKey(b.NodeId, strings.ToLower(b.Protocol), b.Port)
		a := byKey[colKey]
		if a == nil {
			a = &agg{}
			byKey[colKey] = a
		}
		a.samples += b.Samples
		a.healthy += b.HealthySamples
		a.unreplied += b.UnrepliedSamples
		a.earlyDrop += b.EarlyDropSamples
		a.switchAway += b.SwitchAwayCount
	}

	items := make([]SubPreviewItem, 0, len(inbounds))
	for _, ib := range inbounds {
		nodeID := 0
		if ib.NodeID != nil {
			nodeID = *ib.NodeID
		}
		m := extractInboundMeta(ib)
		colKey := buildPreviewKey(nodeID, m.protocol, m.port)
		sc := insight.ScoreResult{Status: insight.StatusInsufficient}
		if a, ok := byKey[colKey]; ok && a.samples >= 3 {
			sc = insight.ComputeScore(insight.MetricsInput{
				Samples:          a.samples,
				HealthySamples:   a.healthy,
				UnrepliedSamples: a.unreplied,
				EarlyDropSamples: a.earlyDrop,
				SwitchAwayCount:  a.switchAway,
			})
		}
		items = append(items, SubPreviewItem{
			NodeId:     nodeID,
			NodeName:   nodeNameByID[nodeID],
			InboundId:  m.id,
			Remark:     m.remark,
			Protocol:   m.protocol,
			Port:       m.port,
			NetProto:   m.netProto,
			Score:      sc.Score,
			Confidence: sc.Confidence,
			Status:     string(sc.Status),
		})
	}

	// Sort identical to internal/sub/isp_sort.go
	sort.SliceStable(items, func(i, j int) bool {
		okI := items[i].Status != string(insight.StatusInsufficient)
		okJ := items[j].Status != string(insight.StatusInsufficient)
		if okI != okJ {
			return okI
		}
		if !okI {
			return false
		}
		return items[i].Score > items[j].Score
	})

	nonQuarantined := 0
	for i := range items {
		if items[i].Status == string(insight.StatusBlocked) && items[i].Confidence >= 50 {
			items[i].Quarantined = settings.AutoQuarantine
		}
		if !items[i].Quarantined {
			nonQuarantined++
		}
	}
	// Never quarantine all configs.
	if nonQuarantined == 0 && len(items) > 0 {
		items[0].Quarantined = false
	}

	rank := 1
	bestAssigned := false
	for i := range items {
		if items[i].Quarantined {
			items[i].Rank = 0
			continue
		}
		items[i].Rank = rank
		if !bestAssigned && items[i].Status != string(insight.StatusInsufficient) && items[i].Score >= 65 {
			items[i].Recommended = true
			bestAssigned = true
		}
		rank++
	}

	return &IspSubPreviewResponse{
		Asn:                  asn,
		IspName:              resolvedName,
		IspLabelFa:           resolvedLabelFa,
		IspHealthSortEnabled: settings.IspHealthSortEnabled,
		AutoQuarantine:       settings.AutoQuarantine,
		Items:                items,
	}, nil
}

func buildPreviewKey(nodeID int, proto string, port int) string {
	return fmt.Sprintf("%d:%s:%d", nodeID, strings.ToLower(proto), port)
}

// RotateInboundRequest updates a local inbound's port and/or REALITY SNI/target
// in 1 click from the Probing Radar & Alerts tab.
type RotateInboundRequest struct {
	InboundId    int    `json:"inboundId"`
	NewPort      int    `json:"newPort"`
	NewSni       string `json:"newSni"`
	ClearHistory bool   `json:"clearHistory"`
}

// RotateInboundResult confirms the updated port/SNI after rotation.
type RotateInboundResult struct {
	InboundId int    `json:"inboundId"`
	Remark    string `json:"remark"`
	Port      int    `json:"port"`
	Sni       string `json:"sni,omitempty"`
}

// RotateInbound changes a local inbound's port and/or REALITY SNI/target,
// triggers Xray reload via SetToNeedRestart(), and optionally clears stale
// ISP health telemetry for that inbound.
func (s *IspHealthService) RotateInbound(req RotateInboundRequest) (*RotateInboundResult, error) {
	if req.InboundId <= 0 {
		return nil, fmt.Errorf("inboundId is required")
	}
	inboundSvc := InboundService{}
	ib, err := inboundSvc.GetInbound(req.InboundId)
	if err != nil {
		return nil, err
	}
	if ib.NodeID != nil && *ib.NodeID > 0 {
		return nil, fmt.Errorf("direct rotation is only supported on local inbounds")
	}
	changed := false
	if req.NewPort > 0 && req.NewPort <= 65535 && req.NewPort != ib.Port {
		ib.Port = req.NewPort
		changed = true
	}
	newSni := strings.TrimSpace(req.NewSni)
	if newSni != "" && strings.TrimSpace(ib.StreamSettings) != "" {
		var stream map[string]any
		if err := json.Unmarshal([]byte(ib.StreamSettings), &stream); err == nil {
			if rs, ok := stream["realitySettings"].(map[string]any); ok {
				rs["serverNames"] = []string{newSni}
				rs["target"] = newSni + ":443"
				if raw, mErr := json.Marshal(stream); mErr == nil {
					ib.StreamSettings = string(raw)
					changed = true
				}
			} else if ts, ok := stream["tlsSettings"].(map[string]any); ok {
				ts["serverName"] = newSni
				if raw, mErr := json.Marshal(stream); mErr == nil {
					ib.StreamSettings = string(raw)
					changed = true
				}
			}
		}
	}
	if !changed {
		return nil, fmt.Errorf("specify a new port or SNI to rotate")
	}

	updated, needRestart, err := inboundSvc.UpdateInbound(ib)
	if err != nil {
		return nil, err
	}
	if needRestart {
		(&XrayService{}).SetToNeedRestart()
	}
	if req.ClearHistory {
		_ = s.ResetTelemetry(updated.Id)
	}
	return &RotateInboundResult{
		InboundId: updated.Id,
		Remark:    updated.Remark,
		Port:      updated.Port,
		Sni:       newSni,
	}, nil
}

// ResetTelemetry deletes stored ISP health buckets and 24h events for a single
// inbound (inboundId > 0) or for all inbounds (inboundId <= 0).
func (s *IspHealthService) ResetTelemetry(inboundId int) error {
	db := database.GetDB()
	if db == nil {
		return nil
	}
	if inboundId > 0 {
		if err := db.Where("inbound_id = ?", inboundId).Delete(&model.IspHealthBucket{}).Error; err != nil {
			return err
		}
		_ = db.Where("inbound_id = ?", inboundId).Delete(&model.IspHealthEvent{}).Error
	} else {
		if err := db.Where("1 = 1").Delete(&model.IspHealthBucket{}).Error; err != nil {
			return err
		}
		_ = db.Where("1 = 1").Delete(&model.IspHealthEvent{}).Error
	}
	insight.DefaultEventStore().Clear(inboundId)
	return nil
}
