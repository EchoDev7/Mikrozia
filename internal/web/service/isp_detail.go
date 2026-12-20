package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/logger"
	"github.com/echodev7/mikrozia/v3/internal/web/runtime"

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
		// Also seed email->app cache once from persisted client_hwids user_agent
		// records so app names survive container restarts and enrich remote sessions.
		seedEventStoreAppsFromHWIDs(db, store)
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

// seedEventStoreAppsFromHWIDs populates EventStore's email->app map from
// persisted non-blocked client_hwids records so Client App attribution survives
// both container restarts and full ISP Health history resets.
func seedEventStoreAppsFromHWIDs(db *gorm.DB, store *insight.EventStore) {
	if db == nil || store == nil {
		return
	}
	var hwidApps []struct {
		Email     string
		UserAgent string
	}
	_ = db.Table("client_hwids").
		Select("clients.email AS email, client_hwids.user_agent AS user_agent").
		Joins("JOIN clients ON clients.sub_id = client_hwids.sub_id").
		Where("client_hwids.blocked = ? AND client_hwids.user_agent != ''", false).
		Order("client_hwids.last_seen ASC").
		Limit(2000).
		Scan(&hwidApps).Error
	for _, ha := range hwidApps {
		if em := strings.TrimSpace(ha.Email); em != "" && ha.UserAgent != "" {
			store.RecordClientApp(em, "", ha.UserAgent)
		}
	}
}

// loadSingleHWIDAppByEmail returns email(lower) -> app for accounts that have
// exactly one active non-blocked HWID client app, providing a safe fallback
// when in-memory EventStore caches are cold.
func loadSingleHWIDAppByEmail(db *gorm.DB) map[string]string {
	out := make(map[string]string)
	if db == nil {
		return out
	}
	var rows []struct {
		Email     string
		UserAgent string
	}
	_ = db.Table("client_hwids").
		Select("clients.email AS email, client_hwids.user_agent AS user_agent").
		Joins("JOIN clients ON clients.sub_id = client_hwids.sub_id").
		Where("client_hwids.blocked = ? AND client_hwids.user_agent != ''", false).
		Scan(&rows).Error
	appsByEmail := make(map[string]map[string]struct{}, len(rows))
	for _, r := range rows {
		em := strings.ToLower(strings.TrimSpace(r.Email))
		app := insight.ParseClientApp(r.UserAgent)
		if em == "" || app == "" {
			continue
		}
		if appsByEmail[em] == nil {
			appsByEmail[em] = make(map[string]struct{}, 2)
		}
		appsByEmail[em][app] = struct{}{}
	}
	for em, set := range appsByEmail {
		if len(set) == 1 {
			for app := range set {
				out[em] = app
			}
		}
	}
	return out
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
	Cell           *IspHealthCell            `json:"cell,omitempty"`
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
		if a.samples <= 0 {
			continue
		}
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
	// Build IP -> Email map (from this cell's events plus recent DB events) and
	// single-app HWID fallback so Conntrack-only rows and post-reset sessions
	// display Client App cleanly in the Cell Detail modal.
	ipToEmail := make(map[string]string, len(cellEvents))
	for _, ev := range cellEvents {
		if ip := strings.TrimSpace(ev.ClientIP); ip != "" && strings.TrimSpace(ev.ClientEmail) != "" {
			if _, exists := ipToEmail[ip]; !exists {
				ipToEmail[ip] = strings.TrimSpace(ev.ClientEmail)
			}
		}
	}
	if db != nil {
		var ipRows []struct {
			ClientIp    string
			ClientEmail string
		}
		_ = db.Model(&model.IspHealthEvent{}).
			Select("client_ip, client_email").
			Where("timestamp >= ? AND client_ip != '' AND client_email != ''", cutoff).
			Order("timestamp DESC").
			Limit(1000).
			Scan(&ipRows).Error
		for _, ir := range ipRows {
			ip := strings.TrimSpace(ir.ClientIp)
			if ip != "" {
				if _, exists := ipToEmail[ip]; !exists {
					ipToEmail[ip] = strings.TrimSpace(ir.ClientEmail)
				}
			}
		}
	}
	singleHwidAppByEmail := loadSingleHWIDAppByEmail(db)

	geoResolver := insight.DefaultGeoResolver()
	for i := range cellEvents {
		if cellEvents[i].Province == "" && cellEvents[i].ClientIP != "" {
			if prov := geoResolver.Lookup(cellEvents[i].ClientIP).Province; prov != "" {
				cellEvents[i].Province = prov
			}
		}
		if cellEvents[i].Province != "" {
			cellEvents[i].Province = insight.NormalizeProvince(cellEvents[i].Province)
		}
		if strings.TrimSpace(cellEvents[i].ClientEmail) == "" && cellEvents[i].ClientIP != "" {
			if em := ipToEmail[strings.TrimSpace(cellEvents[i].ClientIP)]; em != "" {
				cellEvents[i].ClientEmail = em
			}
		}
		if cellEvents[i].ClientApp == "" {
			if app := store.LookupClientAppForUser(cellEvents[i].ClientEmail, cellEvents[i].ClientIP); app != "" {
				cellEvents[i].ClientApp = app
			} else if em := strings.ToLower(strings.TrimSpace(cellEvents[i].ClientEmail)); em != "" {
				if app := singleHwidAppByEmail[em]; app != "" {
					cellEvents[i].ClientApp = app
				}
			}
		}
	}

	var liveCell *IspHealthCell
	var totSamples, totHealthy, totUnreplied, totEarlyDrop, totSwitchAway, maxUsers, srcMask int
	var totBytes int64
	for _, b := range buckets {
		totSamples += b.Samples
		totHealthy += b.HealthySamples
		totUnreplied += b.UnrepliedSamples
		totEarlyDrop += b.EarlyDropSamples
		totSwitchAway += b.SwitchAwayCount
		if b.UniqueUsers > maxUsers {
			maxUsers = b.UniqueUsers
		}
		totBytes += b.BytesTotal
		srcMask |= b.SourceMask
	}
	if totSamples > 0 {
		sc := insight.ComputeScore(insight.MetricsInput{
			Samples:          totSamples,
			HealthySamples:   totHealthy,
			UnrepliedSamples: totUnreplied,
			EarlyDropSamples: totEarlyDrop,
			SwitchAwayCount:  totSwitchAway,
		})
		liveCell = &IspHealthCell{
			Score:            sc.Score,
			Confidence:       sc.Confidence,
			Status:           sc.Status,
			PassRate:         sc.PassRate,
			UnrepliedRate:    sc.UnrepliedRate,
			EarlyDropRate:    sc.EarlyDropRate,
			Samples:          totSamples,
			HealthySamples:   totHealthy,
			UnrepliedSamples: totUnreplied,
			EarlyDropSamples: totEarlyDrop,
			SwitchAwayCount:  totSwitchAway,
			UniqueUsers:      maxUsers,
			BytesTotal:       totBytes,
			SourceMask:       srcMask,
		}
	}

	return &IspCellDetailResponse{
		Hours:          hours,
		Cell:           liveCell,
		Hourly:         hourly,
		Events:         cellEvents,
		ThrottledCount: throttledCount,
		SubRetryCount:  subRetryCount,
	}, nil
}

// InsightSettings holds operator-configurable automation toggles and live ASN
// database status for Mikrozia Insight.
type InsightSettings struct {
	TgAlertsEnabled      bool  `json:"tgAlertsEnabled"`
	AutoQuarantine       bool  `json:"autoQuarantine"`
	IspHealthSortEnabled bool  `json:"ispHealthSortEnabled"`
	SubBestBadge         bool  `json:"subBestBadge"`
	SubJsonAutoBalancer  bool  `json:"subJsonAutoBalancer"`
	SubProbeEnable       bool  `json:"subProbeEnable"`
	SubHideOfflineNodes  bool  `json:"subHideOfflineNodes"`
	SubNotifyUntil       int64 `json:"subNotifyUntil"`
	ExternalAsnLoaded    bool  `json:"externalAsnLoaded"`
	AsnRangeCount        int   `json:"asnRangeCount"`
}

// GetInsightSettings returns the current Mikrozia Insight toggle settings.
func (s *IspHealthService) GetInsightSettings() InsightSettings {
	ss := &SettingService{}
	tgAlerts, _ := ss.getBool("insightTgAlertsEnabled")
	quarantine, _ := ss.getBool("subIspAutoQuarantine")
	sortMode, _ := ss.getString("subHostSortMode")
	bestBadge, _ := ss.getBool("subIspBestBadge")
	jsonAutoBal, _ := ss.getBool("subJsonAutoBalancer")
	probeEnable, _ := ss.getBool("subProbeEnable")
	hideOfflineNodes, _ := ss.getBool("subHideOfflineNodes")
	notifyRaw, _ := ss.getString("subNotifyUpdateUntil")
	var notifyUntil int64
	if strings.TrimSpace(notifyRaw) != "" {
		_, _ = fmt.Sscanf(strings.TrimSpace(notifyRaw), "%d", &notifyUntil)
		if notifyUntil <= time.Now().Unix() {
			notifyUntil = 0
		}
	}
	r := insight.DefaultResolver()
	return InsightSettings{
		TgAlertsEnabled:      tgAlerts,
		AutoQuarantine:       quarantine,
		IspHealthSortEnabled: strings.EqualFold(strings.TrimSpace(sortMode), "isp-health"),
		SubBestBadge:         bestBadge,
		SubJsonAutoBalancer:  jsonAutoBal,
		SubProbeEnable:       probeEnable,
		SubHideOfflineNodes:  hideOfflineNodes,
		SubNotifyUntil:       notifyUntil,
		ExternalAsnLoaded:    r.ExternalLoaded(),
		AsnRangeCount:        r.RangeCount(),
	}
}

// SaveInsightSettings updates Mikrozia Insight automation toggles and optional
// smart-subscription flags.
func (s *IspHealthService) SaveInsightSettings(
	tgAlerts, autoQuarantine bool,
	ispHealthSort, subBestBadge, subJsonAutoBalancer, subProbeEnable *bool,
) error {
	ss := &SettingService{}
	if err := ss.saveSetting("insightTgAlertsEnabled", boolStr(tgAlerts)); err != nil {
		return err
	}
	if err := ss.saveSetting("subIspAutoQuarantine", boolStr(autoQuarantine)); err != nil {
		return err
	}
	if ispHealthSort != nil {
		if *ispHealthSort {
			if err := ss.saveSetting("subHostSortMode", "isp-health"); err != nil {
				return err
			}
		} else {
			curMode, _ := ss.getString("subHostSortMode")
			if strings.EqualFold(strings.TrimSpace(curMode), "isp-health") {
				if err := ss.saveSetting("subHostSortMode", "default"); err != nil {
					return err
				}
			}
		}
	}
	if subBestBadge != nil {
		if err := ss.saveSetting("subIspBestBadge", boolStr(*subBestBadge)); err != nil {
			return err
		}
	}
	if subJsonAutoBalancer != nil {
		if err := ss.saveSetting("subJsonAutoBalancer", boolStr(*subJsonAutoBalancer)); err != nil {
			return err
		}
	}
	if subProbeEnable != nil {
		if err := ss.saveSetting("subProbeEnable", boolStr(*subProbeEnable)); err != nil {
			return err
		}
	}
	return nil
}

// SaveSubHideOfflineNodes toggles whether offline remote-node inbounds are
// automatically hidden from subscriptions while the node is unreachable.
func (s *IspHealthService) SaveSubHideOfflineNodes(enabled bool) error {
	ss := &SettingService{}
	return ss.saveSetting("subHideOfflineNodes", boolStr(enabled))
}

// NotifySubUpdate activates a 24-hour fast-refresh window (1h update interval
// + client announce banner) so subscriber apps pick up newly changed inbounds
// or ports as quickly as possible.
func (s *IspHealthService) NotifySubUpdate() (int64, error) {
	until := time.Now().Add(24 * time.Hour).Unix()
	ss := &SettingService{}
	if err := ss.saveSetting("subNotifyUpdateUntil", fmt.Sprintf("%d", until)); err != nil {
		return 0, err
	}
	return until, nil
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
	Samples     int    `json:"samples"`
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
	if canon, ok := insight.CanonicalISP(asn); ok {
		resolvedName = canon.Name
		resolvedLabelFa = canon.LabelFa
	} else {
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
	}

	type agg struct {
		samples, healthy, unreplied, earlyDrop, switchAway int
		bytesTotal                                         int64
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
		a.bytesTotal += b.BytesTotal
	}

	items := make([]SubPreviewItem, 0, len(inbounds))
	exactByInbound := make(map[int]float64, len(inbounds))
	bytesByInbound := make(map[int]int64, len(inbounds))
	for _, ib := range inbounds {
		nodeID := 0
		if ib.NodeID != nil {
			nodeID = *ib.NodeID
		}
		m := extractInboundMeta(ib)
		colKey := buildPreviewKey(nodeID, m.protocol, m.port)
		sc := insight.ScoreResult{Status: insight.StatusInsufficient}
		sampleCount := 0
		var bytesTot int64
		if a, ok := byKey[colKey]; ok && a.samples >= 3 {
			sampleCount = a.samples
			bytesTot = a.bytesTotal
			sc = insight.ComputeScore(insight.MetricsInput{
				Samples:          a.samples,
				HealthySamples:   a.healthy,
				UnrepliedSamples: a.unreplied,
				EarlyDropSamples: a.earlyDrop,
				SwitchAwayCount:  a.switchAway,
			})
		}
		exactByInbound[m.id] = sc.ExactScore
		bytesByInbound[m.id] = bytesTot
		items = append(items, SubPreviewItem{
			NodeId:     nodeID,
			NodeName:   nodeNameByID[nodeID],
			InboundId:  m.id,
			Remark:     m.remark,
			Protocol:   m.protocol,
			Port:       m.port,
			NetProto:   m.netProto,
			Score:      sc.Score,
			Samples:    sampleCount,
			Confidence: sc.Confidence,
			Status:     string(sc.Status),
		})
	}

	// Sort identical to internal/sub/isp_sort.go (protocol-fair rank + diversity #2).
	sort.SliceStable(items, func(i, j int) bool {
		okI := items[i].Status != string(insight.StatusInsufficient)
		okJ := items[j].Status != string(insight.StatusInsufficient)
		if okI != okJ {
			return okI
		}
		if !okI {
			return false
		}
		rI := insight.EffectiveRankFair(exactByInbound[items[i].InboundId], items[i].Samples, bytesByInbound[items[i].InboundId], 0)
		rJ := insight.EffectiveRankFair(exactByInbound[items[j].InboundId], items[j].Samples, bytesByInbound[items[j].InboundId], 0)
		if rI != rJ {
			return rI > rJ
		}
		return items[i].Score > items[j].Score
	})
	insight.ApplyDiversityFallback(
		items,
		func(it SubPreviewItem) int { return it.Score },
		func(it SubPreviewItem) int { return it.NodeId },
		func(it SubPreviewItem) string { return it.NetProto },
	)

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
// inbound (inboundId > 0) or for all inbounds (inboundId <= 0), propagating a
// full reset to connected remote nodes when inboundId <= 0.
func (s *IspHealthService) ResetTelemetry(inboundId int) error {
	return s.ResetTelemetryWithOptions(inboundId, false)
}

// ResetTelemetryWithOptions clears local ISP health buckets, events, and all
// in-memory caches (EventStore, SwitchAwayTracker, Conntrack/AWG deltas, and
// collection state). When inboundId <= 0 and !localOnly, it also propagates a
// localOnly reset to every enabled online remote node so old remote data does
// not get synced back into Master on the next polling tick.
func (s *IspHealthService) ResetTelemetryWithOptions(inboundId int, localOnly bool) error {
	db := database.GetDB()
	if db == nil {
		return nil
	}
	if inboundId > 0 {
		if err := db.Where("inbound_id = ?", inboundId).Delete(&model.IspHealthBucket{}).Error; err != nil {
			return err
		}
		_ = db.Where("inbound_id = ?", inboundId).Delete(&model.IspHealthEvent{}).Error
		insight.DefaultEventStore().Clear(inboundId)
		return nil
	}

	if err := db.Where("1 = 1").Delete(&model.IspHealthBucket{}).Error; err != nil {
		return err
	}
	_ = db.Where("1 = 1").Delete(&model.IspHealthEvent{}).Error
	insight.DefaultEventStore().Clear(0)
	seedEventStoreAppsFromHWIDs(db, insight.DefaultEventStore())
	ispHealthSwitchTracker.Reset()

	now := time.Now().Unix()
	ispHealthFlowMu.Lock()
	conntrackFlowHistory = make(map[string]conntrackFlowSnap)
	awgPeerHistory = make(map[string]awgPeerSnap)
	syncedRemoteNodesAt = make(map[int]int64)
	ispHealthFlowMu.Unlock()

	ispHealthStateMu.Lock()
	ispHealthLastCollected = 0
	ispHealthLastConntrack = false
	ispHealthLastXray = false
	ispHealthPrivateIpOnlySeen = 0
	ispHealthResetAt = now
	ispHealthStateMu.Unlock()

	if !localOnly {
		nodes, err := s.nodeService.GetAll()
		if err == nil && len(nodes) > 0 {
			for _, n := range nodes {
				if !n.Enable || n.Status == "offline" {
					continue
				}
				nctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
				var resetErr error
				if n.OutboundTag == "" {
					resetErr = runtime.NewRemote(n, nil).ResetIspHealthTelemetry(nctx)
				} else {
					s.nodeService.withOutboundBridge(n.Id, n.OutboundTag, func(proxyURL string) {
						resetErr = runtime.NewRemote(n, staticEgressResolver(proxyURL)).ResetIspHealthTelemetry(nctx)
					})
				}
				cancel()
				if resetErr != nil {
					logger.Debug("[IspHealth] remote reset skipped for", n.Name, ":", resetErr)
				}
			}
		}
	}
	return nil
}

// UserLookupISP summarizes one ISP/operator and provinces observed for a user.
type UserLookupISP struct {
	Asn         int      `json:"asn"`
	IspName     string   `json:"ispName"`
	IspLabelFa  string   `json:"ispLabelFa"`
	Country     string   `json:"country"`
	Provinces   []string `json:"provinces,omitempty"`
	ProvincesFa []string `json:"provincesFa,omitempty"`
}

// UserLookupInbound summarizes one inbound used by a searched subscriber.
type UserLookupInbound struct {
	NodeId    int    `json:"nodeId"`
	NodeName  string `json:"nodeName"`
	InboundId int    `json:"inboundId"`
	Remark    string `json:"remark,omitempty"`
	Port      int    `json:"port"`
	Protocol  string `json:"protocol"`
	Samples   int    `json:"samples"`
	Healthy   int    `json:"healthy"`
	Issues    int    `json:"issues"`
	Bytes     int64  `json:"bytes"`
	LastSeen  int64  `json:"lastSeen"`
}

// UserLookupDevice summarizes one HWID-registered device observed for an account.
type UserLookupDevice struct {
	App         string `json:"app,omitempty"`
	DeviceModel string `json:"deviceModel,omitempty"`
	DeviceOs    string `json:"deviceOs,omitempty"`
	OsVersion   string `json:"osVersion,omitempty"`
	LastSeen    int64  `json:"lastSeen"`
	Blocked     bool   `json:"blocked,omitempty"`
}

// UserHealthSummary aggregates ISP, province, inbound, traffic, and drop
// telemetry for a single subscriber email.
type UserHealthSummary struct {
	Email           string                    `json:"email"`
	TotalEvents     int                       `json:"totalEvents"`
	HealthyCount    int                       `json:"healthyCount"`
	IssueCount      int                       `json:"issueCount"`
	SwitchAwayCount int                       `json:"switchAwayCount"`
	SubRetryCount   int                       `json:"subRetryCount"`
	TotalBytes      int64                     `json:"totalBytes"`
	LastSeen        int64                     `json:"lastSeen"`
	ClientApps      []string                  `json:"clientApps,omitempty"`
	ClientIPs       []string                  `json:"clientIps,omitempty"`
	Devices         []UserLookupDevice        `json:"devices,omitempty"`
	Isps            []UserLookupISP           `json:"isps"`
	Inbounds        []UserLookupInbound       `json:"inbounds"`
	RecentEvents    []insight.ConnectionEvent `json:"recentEvents"`
}

// UserLookupResponse is returned by GET /panel/api/insight/user-lookup.
type UserLookupResponse struct {
	Query string              `json:"query"`
	Hours int                 `json:"hours"`
	Users []UserHealthSummary `json:"users"`
}

// LookupUserHealth searches persisted 24h subscriber events (and persisted
// client IP tables as fallback) by username/email substring so admins can
// inspect which ISP, province, inbound, and drop signals a specific user sees.
func (s *IspHealthService) LookupUserHealth(query string, hours int) (*UserLookupResponse, error) {
	ensureEventStorePersistence()
	q := strings.TrimSpace(query)
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	res := &UserLookupResponse{
		Query: q,
		Hours: hours,
		Users: []UserHealthSummary{},
	}
	if q == "" {
		return res, nil
	}

	db := database.GetDB()
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	like := "%" + strings.ToLower(q) + "%"

	// 1. Aggregate exact totals & per-inbound breakdown in SQL across the full
	// requested window (no 500-row cap) so heavy users show true 24h/7d counts.
	var aggRows []struct {
		ClientEmail string
		NodeId      int
		NodeName    string
		InboundId   int
		Protocol    string
		Port        int
		Signal      string
		Cnt         int
		TotalBytes  int64
		LastSeen    int64
	}
	if err := db.Model(&model.IspHealthEvent{}).
		Select("client_email, node_id, node_name, inbound_id, protocol, port, signal, COUNT(*) AS cnt, COALESCE(SUM(bytes), 0) AS total_bytes, MAX(timestamp) AS last_seen").
		Where("timestamp >= ? AND LOWER(client_email) LIKE ?", cutoff, like).
		Group("client_email, node_id, node_name, inbound_id, protocol, port, signal").
		Scan(&aggRows).Error; err != nil {
		return nil, err
	}

	// 2. Fetch distinct ISP / province / IP / app metadata across the window.
	var metaRows []struct {
		ClientEmail string
		Asn         int
		IspName     string
		Province    string
		ClientIp    string
		ClientApp   string
	}
	_ = db.Model(&model.IspHealthEvent{}).
		Select("DISTINCT client_email, asn, isp_name, province, client_ip, client_app").
		Where("timestamp >= ? AND LOWER(client_email) LIKE ?", cutoff, like).
		Limit(2000).
		Scan(&metaRows).Error

	// 3. Fetch only the newest events for the per-user recentEvents table.
	var recentRows []model.IspHealthEvent
	_ = db.Where("timestamp >= ? AND LOWER(client_email) LIKE ?", cutoff, like).
		Order("timestamp DESC").
		Limit(200).
		Find(&recentRows).Error

	// Load inbound remarks and node names for friendly User Lookup labels and
	// remote-node traffic enrichment.
	nodeNameByID := map[int]string{0: "Local"}
	var allNodes []model.Node
	_ = db.Find(&allNodes).Error
	for _, n := range allNodes {
		nodeNameByID[n.Id] = n.Name
	}
	inboundByID := make(map[int]model.Inbound)
	var allInbounds []model.Inbound
	_ = db.Find(&allInbounds).Error
	for _, ib := range allInbounds {
		inboundByID[ib.Id] = ib
	}

	resolver := insight.DefaultResolver()
	geoResolver := insight.DefaultGeoResolver()

	type ispAcc struct {
		asn       int
		name      string
		labelFa   string
		country   string
		provinces map[string]struct{}
	}
	type userAcc struct {
		email      string
		total      int
		healthy    int
		issues     int
		switchAway int
		subRetry   int
		totalBytes int64
		lastSeen   int64
		apps       map[string]struct{}
		ips        map[string]struct{}
		devices    []UserLookupDevice
		isps       map[string]*ispAcc
		inbounds   map[string]*UserLookupInbound
		recentEvs  []insight.ConnectionEvent
	}
	byEmail := make(map[string]*userAcc)
	getAcc := func(email string) *userAcc {
		a, ok := byEmail[email]
		if !ok {
			a = &userAcc{
				email:     email,
				apps:      make(map[string]struct{}),
				ips:       make(map[string]struct{}),
				isps:      make(map[string]*ispAcc),
				inbounds:  make(map[string]*UserLookupInbound),
				recentEvs: make([]insight.ConnectionEvent, 0),
			}
			byEmail[email] = a
		}
		return a
	}

	for _, r := range aggRows {
		email := strings.TrimSpace(r.ClientEmail)
		if email == "" {
			continue
		}
		a := getAcc(email)
		a.total += r.Cnt
		a.totalBytes += r.TotalBytes
		if r.LastSeen > a.lastSeen {
			a.lastSeen = r.LastSeen
		}
		switch r.Signal {
		case "healthy":
			a.healthy += r.Cnt
		case "switch_away":
			a.switchAway += r.Cnt
			a.issues += r.Cnt
		case "sub_retry":
			a.subRetry += r.Cnt
			a.issues += r.Cnt
		default:
			a.issues += r.Cnt
		}

		if r.InboundId > 0 || r.Port > 0 {
			ibk := fmt.Sprintf("%d:%d:%s:%d", r.NodeId, r.InboundId, r.Protocol, r.Port)
			ib, ok := a.inbounds[ibk]
			if !ok {
				nodeName := r.NodeName
				if nodeName == "" {
					nodeName = nodeNameByID[r.NodeId]
				}
				if nodeName == "" {
					nodeName = "Local"
				}
				remark := ""
				if mib, exists := inboundByID[r.InboundId]; exists {
					remark = strings.TrimSpace(mib.Remark)
					if remark == "" {
						remark = mib.Tag
					}
				}
				ib = &UserLookupInbound{
					NodeId:    r.NodeId,
					NodeName:  nodeName,
					InboundId: r.InboundId,
					Remark:    remark,
					Port:      r.Port,
					Protocol:  r.Protocol,
				}
				a.inbounds[ibk] = ib
			}
			ib.Samples += r.Cnt
			if r.Signal == "healthy" {
				ib.Healthy += r.Cnt
			} else {
				ib.Issues += r.Cnt
			}
			ib.Bytes += r.TotalBytes
			if r.LastSeen > ib.LastSeen {
				ib.LastSeen = r.LastSeen
			}
		}
	}

	for _, r := range metaRows {
		email := strings.TrimSpace(r.ClientEmail)
		if email == "" {
			continue
		}
		a := getAcc(email)
		if r.ClientApp != "" {
			a.apps[r.ClientApp] = struct{}{}
		}
		if r.ClientIp != "" {
			a.ips[r.ClientIp] = struct{}{}
		}

		prov := strings.TrimSpace(r.Province)
		if prov == "" && r.ClientIp != "" {
			prov = geoResolver.Lookup(r.ClientIp).Province
		}
		prov = insight.NormalizeProvince(prov)

		ispName := insight.CleanISPName(r.IspName)
		ispLabelFa := r.IspName
		country := ""
		if canon, ok := insight.CanonicalISP(r.Asn); ok {
			ispName = canon.Name
			ispLabelFa = canon.LabelFa
			country = canon.Country
		} else if r.ClientIp != "" {
			info := resolver.Lookup(r.ClientIp)
			if ispName == "" {
				ispName = insight.CleanISPName(info.Name)
			}
			ispLabelFa = info.LabelFa
			country = info.Country
		}
		if ispLabelFa == "" || ispLabelFa == r.IspName {
			ispLabelFa = ispName
		}
		ik := fmt.Sprintf("%d:%s", r.Asn, ispName)
		ia, ok := a.isps[ik]
		if !ok {
			ia = &ispAcc{
				asn:       r.Asn,
				name:      ispName,
				labelFa:   ispLabelFa,
				country:   country,
				provinces: make(map[string]struct{}),
			}
			a.isps[ik] = ia
		}
		if prov != "" {
			ia.provinces[prov] = struct{}{}
		}
	}

	for _, r := range recentRows {
		email := strings.TrimSpace(r.ClientEmail)
		if email == "" {
			continue
		}
		a := getAcc(email)
		if len(a.recentEvs) >= 20 {
			continue
		}
		prov := strings.TrimSpace(r.Province)
		if prov == "" && r.ClientIp != "" {
			prov = geoResolver.Lookup(r.ClientIp).Province
		}
		prov = insight.NormalizeProvince(prov)
		ispName := insight.CleanISPName(r.IspName)
		if canon, ok := insight.CanonicalISP(r.Asn); ok {
			ispName = canon.Name
		}
		a.recentEvs = append(a.recentEvs, insight.ConnectionEvent{
			Timestamp:   r.Timestamp,
			NodeId:      r.NodeId,
			NodeName:    r.NodeName,
			InboundId:   r.InboundId,
			Port:        r.Port,
			Protocol:    r.Protocol,
			ASN:         r.Asn,
			ISPName:     ispName,
			ClientEmail: email,
			ClientIP:    r.ClientIp,
			ClientApp:   r.ClientApp,
			Province:    prov,
			Signal:      r.Signal,
			Detail:      r.Detail,
			Bytes:       r.Bytes,
		})
	}

	// Enrich and discover subscribers from both inbound_client_ips (Local) and
	// node_client_ips (Remote Nodes) plus real client_traffics totals so remote
	// node users (e.g. se-stockholm-1) and actual per-inbound traffic always appear.
	addUserIP := func(a *userAcc, rawIP string) {
		info := resolver.Lookup(rawIP)
		if info.LineType == "private" {
			return
		}
		a.ips[rawIP] = struct{}{}
		prov := insight.NormalizeProvince(geoResolver.Lookup(rawIP).Province)
		name := insight.CleanISPName(info.Name)
		labelFa := info.LabelFa
		country := info.Country
		if canon, ok := insight.CanonicalISP(info.ASN); ok {
			name = canon.Name
			labelFa = canon.LabelFa
			country = canon.Country
		} else if labelFa == "" || labelFa == info.Name {
			labelFa = name
		}
		ik := fmt.Sprintf("%d:%s", info.ASN, name)
		ia, ok := a.isps[ik]
		if !ok {
			ia = &ispAcc{
				asn:       info.ASN,
				name:      name,
				labelFa:   labelFa,
				country:   country,
				provinces: make(map[string]struct{}),
			}
			a.isps[ik] = ia
		}
		if prov != "" {
			ia.provinces[prov] = struct{}{}
		}
	}

	var ipRows []model.InboundClientIps
	_ = db.Where("LOWER(client_email) LIKE ?", like).Limit(10).Find(&ipRows).Error
	for _, r := range ipRows {
		email := strings.TrimSpace(r.ClientEmail)
		if email == "" {
			continue
		}
		a := getAcc(email)
		for _, rawIP := range parseStoredIPList(r.Ips) {
			addUserIP(a, rawIP)
		}
	}

	var nodeIPRows []model.NodeClientIp
	_ = db.Where("LOWER(email) LIKE ?", like).Limit(20).Find(&nodeIPRows).Error
	for _, r := range nodeIPRows {
		email := strings.TrimSpace(r.Email)
		if email == "" {
			continue
		}
		a := getAcc(email)
		for _, rawIP := range parseStoredIPList(r.Ips) {
			addUserIP(a, rawIP)
		}
	}

	// Merge real per-inbound traffic & lastOnline from client_traffics for matched users.
	var ctRows []struct {
		Email      string
		InboundId  int
		Up         int64
		Down       int64
		LastOnline int64
	}
	_ = db.Table("client_traffics").
		Select("email, inbound_id, up, down, last_online").
		Where("LOWER(email) LIKE ? AND (up > 0 OR down > 0 OR last_online > 0)", like).
		Limit(100).
		Scan(&ctRows).Error
	for _, ct := range ctRows {
		email := strings.TrimSpace(ct.Email)
		if email == "" {
			continue
		}
		a := getAcc(email)
		used := ct.Up + ct.Down
		loSec := ct.LastOnline / 1000
		if loSec > a.lastSeen {
			a.lastSeen = loSec
		}
		mib, ok := inboundByID[ct.InboundId]
		if !ok {
			continue
		}
		nid := 0
		if mib.NodeID != nil {
			nid = *mib.NodeID
		}
		proto := strings.ToLower(string(mib.Protocol))
		remark := strings.TrimSpace(mib.Remark)
		if remark == "" {
			remark = mib.Tag
		}
		ibk := fmt.Sprintf("%d:%d:%s:%d", nid, mib.Id, proto, mib.Port)
		ib, exists := a.inbounds[ibk]
		if !exists {
			// Only update metadata on inbounds that actually have observed telemetry
			// events in the requested window — never inject phantom 0-sample rows.
			continue
		}
		if ib.Remark == "" {
			ib.Remark = remark
		}
		if loSec > ib.LastSeen {
			ib.LastSeen = loSec
		}
		_ = used
	}
	// Enrich clientApps & HWID devices from EventStore and persisted client_hwids
	// so multi-device accounts clearly show each device's model, OS, and app.
	evStore := insight.DefaultEventStore()
	var hwidRows []struct {
		Email       string
		UserAgent   string
		DeviceModel string
		DeviceOs    string
		OsVersion   string
		LastSeen    int64
		Blocked     bool
	}
	cutoffMs := cutoff * 1000
	_ = db.Table("client_hwids").
		Select("clients.email AS email, client_hwids.user_agent AS user_agent, client_hwids.device_model AS device_model, client_hwids.device_os AS device_os, client_hwids.os_version AS os_version, client_hwids.last_seen AS last_seen, client_hwids.blocked AS blocked").
		Joins("JOIN clients ON clients.sub_id = client_hwids.sub_id").
		Where("LOWER(clients.email) LIKE ? AND client_hwids.last_seen >= ?", like, cutoffMs).
		Order("client_hwids.last_seen DESC").
		Limit(200).
		Scan(&hwidRows).Error
	for _, hr := range hwidRows {
		if em := strings.TrimSpace(hr.Email); em != "" {
			a := getAcc(em)
			parsed := insight.ParseDeviceFromHeaders(hr.UserAgent, hr.DeviceOs, hr.OsVersion, hr.DeviceModel)
			if parsed.App != "" {
				a.apps[parsed.App] = struct{}{}
				evStore.RecordClientApp(em, "", hr.UserAgent)
			}
			lastSeenSec := hr.LastSeen
			if lastSeenSec > 1_000_000_000_000 {
				lastSeenSec /= 1000
			}
			a.devices = append(a.devices, UserLookupDevice{
				App:         parsed.App,
				DeviceModel: parsed.DeviceModel,
				DeviceOs:    parsed.DeviceOs,
				OsVersion:   parsed.OsVersion,
				LastSeen:    lastSeenSec,
				Blocked:     hr.Blocked,
			})
		}
	}
	for email, a := range byEmail {
		// Merge non-HWID devices observed on subscription fetches within the
		// requested window (e.g. Android v2rayNG / Hiddify / Samsung clients that
		// do not send X-HWID headers).
		seenDev := make(map[string]bool, len(a.devices))
		for _, d := range a.devices {
			seenDev[strings.ToLower(d.App+"|"+d.DeviceOs+"|"+d.DeviceModel)] = true
		}
		for _, nd := range evStore.LookupClientDevices(email) {
			if nd.LastSeen > 0 && nd.LastSeen < cutoff {
				continue
			}
			key := strings.ToLower(nd.App + "|" + nd.DeviceOs + "|" + nd.DeviceModel)
			if seenDev[key] {
				continue
			}
			seenDev[key] = true
			if nd.App != "" {
				a.apps[nd.App] = struct{}{}
			}
			a.devices = append(a.devices, UserLookupDevice{
				App:         nd.App,
				DeviceModel: nd.DeviceModel,
				DeviceOs:    nd.DeviceOs,
				OsVersion:   nd.OsVersion,
				LastSeen:    nd.LastSeen,
			})
		}
		a.devices = dedupeLookupDevices(a.devices)
		if len(a.apps) == 0 {
			if app := evStore.LookupClientAppForUser(email, ""); app != "" {
				a.apps[app] = struct{}{}
			}
		}
		for i := range a.recentEvs {
			if a.recentEvs[i].ClientApp == "" {
				if app := evStore.LookupClientAppForUser(email, a.recentEvs[i].ClientIP); app != "" {
					a.recentEvs[i].ClientApp = app
				}
			}
		}
	}

	// Ensure totalBytes reflects at least the sum of observed per-inbound traffic.
	for _, a := range byEmail {
		var ibSum int64
		for _, ib := range a.inbounds {
			ibSum += ib.Bytes
		}
		if ibSum > a.totalBytes {
			a.totalBytes = ibSum
		}
	}

	users := make([]UserHealthSummary, 0, len(byEmail))
	for _, a := range byEmail {
		apps := make([]string, 0, len(a.apps))
		for app := range a.apps {
			apps = append(apps, app)
		}
		sort.Strings(apps)
		ips := make([]string, 0, len(a.ips))
		for ip := range a.ips {
			ips = append(ips, ip)
		}
		sort.Strings(ips)

		isps := make([]UserLookupISP, 0, len(a.isps))
		for _, ia := range a.isps {
			provs := make([]string, 0, len(ia.provinces))
			for p := range ia.provinces {
				provs = append(provs, p)
			}
			sort.Strings(provs)
			provsFa := make([]string, 0, len(provs))
			for _, p := range provs {
				if fa := insight.IranProvinceFa(p); fa != "" {
					provsFa = append(provsFa, fa)
				} else {
					provsFa = append(provsFa, p)
				}
			}
			isps = append(isps, UserLookupISP{
				Asn:         ia.asn,
				IspName:     ia.name,
				IspLabelFa:  ia.labelFa,
				Country:     ia.country,
				Provinces:   provs,
				ProvincesFa: provsFa,
			})
		}
		sort.Slice(isps, func(i, j int) bool { return isps[i].IspName < isps[j].IspName })

		inbounds := make([]UserLookupInbound, 0, len(a.inbounds))
		for _, ib := range a.inbounds {
			inbounds = append(inbounds, *ib)
		}
		sort.Slice(inbounds, func(i, j int) bool { return inbounds[i].Samples > inbounds[j].Samples })

		users = append(users, UserHealthSummary{
			Email:           a.email,
			TotalEvents:     a.total,
			HealthyCount:    a.healthy,
			IssueCount:      a.issues,
			SwitchAwayCount: a.switchAway,
			SubRetryCount:   a.subRetry,
			TotalBytes:      a.totalBytes,
			LastSeen:        a.lastSeen,
			ClientApps:      apps,
			ClientIPs:       ips,
			Devices:         a.devices,
			Isps:            isps,
			Inbounds:        inbounds,
			RecentEvents:    a.recentEvs,
		})
	}
	sort.Slice(users, func(i, j int) bool {
		if users[i].LastSeen != users[j].LastSeen {
			return users[i].LastSeen > users[j].LastSeen
		}
		return users[i].Email < users[j].Email
	})
	if len(users) > 10 {
		users = users[:10]
	}
	res.Users = users
	return res, nil
}

// dedupeLookupDevices collapses incomplete/ghost device records (e.g. bare
// "Happ" with empty OS/model, or "Happ · iOS" with empty model) into more
// specific device records of the same app, preserving the latest LastSeen.
func dedupeLookupDevices(devices []UserLookupDevice) []UserLookupDevice {
	if len(devices) <= 1 {
		return devices
	}
	hasDetailedForApp := make(map[string]bool)
	hasModelForAppOS := make(map[string]bool)
	for _, d := range devices {
		app := strings.ToLower(strings.TrimSpace(d.App))
		osName := strings.ToLower(strings.TrimSpace(d.DeviceOs))
		modelName := strings.ToLower(strings.TrimSpace(d.DeviceModel))
		if app == "" {
			continue
		}
		if osName != "" || modelName != "" {
			hasDetailedForApp[app] = true
		}
		if osName != "" && modelName != "" {
			hasModelForAppOS[app+"|"+osName] = true
		}
	}

	merged := make(map[string]UserLookupDevice, len(devices))
	order := make([]string, 0, len(devices))
	for _, d := range devices {
		app := strings.ToLower(strings.TrimSpace(d.App))
		osName := strings.ToLower(strings.TrimSpace(d.DeviceOs))
		modelName := strings.ToLower(strings.TrimSpace(d.DeviceModel))
		// Skip bare incomplete entries when a richer entry exists for the same app/OS.
		if app != "" && osName == "" && modelName == "" && hasDetailedForApp[app] {
			continue
		}
		if app != "" && osName != "" && modelName == "" && hasModelForAppOS[app+"|"+osName] {
			continue
		}
		key := app + "|" + osName + "|" + modelName
		if prev, ok := merged[key]; ok {
			if d.LastSeen > prev.LastSeen {
				prev.LastSeen = d.LastSeen
			}
			if prev.OsVersion == "" && d.OsVersion != "" {
				prev.OsVersion = d.OsVersion
			}
			prev.Blocked = prev.Blocked || d.Blocked
			merged[key] = prev
			continue
		}
		merged[key] = d
		order = append(order, key)
	}
	out := make([]UserLookupDevice, 0, len(order))
	for _, k := range order {
		out = append(out, merged[k])
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].LastSeen > out[j].LastSeen
	})
	return out
}
