package service

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
)

func TestIspHealthService_MatrixAggregationAndRanking(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_health.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	db := database.GetDB()
	now := time.Now().Unix()
	bucketHour := (now / 3600) * 3600

	// Seed 2 inbounds (one TCP REALITY 443, one UDP Hysteria2 443)
	ibTCP := model.Inbound{
		Tag:            "inbound-443",
		Remark:         "REALITY-Vision-443",
		Protocol:       model.VLESS,
		Port:           443,
		Enable:         true,
		StreamSettings: `{"network":"tcp","security":"reality","realitySettings":{"serverNames":["aws.amazon.com"]}}`,
	}
	ibUDP := model.Inbound{
		Tag:      "inbound-hy2",
		Remark:   "Hysteria2-UDP-443",
		Protocol: model.Hysteria,
		Port:     443,
		Enable:   true,
	}
	if err := db.Create(&ibTCP).Error; err != nil {
		t.Fatalf("create ibTCP: %v", err)
	}
	if err := db.Create(&ibUDP).Error; err != nil {
		t.Fatalf("create ibUDP: %v", err)
	}

	mci := insight.DefaultResolver().Lookup("5.115.10.20")
	deltas := map[bucketDeltaKey]*bucketDelta{
		{nodeId: 0, inboundId: ibTCP.Id, protocol: "vless", port: 443, asn: mci.ASN, ispName: mci.Name}: {
			nodeId:        0,
			nodeName:      "Local",
			inboundId:     ibTCP.Id,
			inboundTag:    ibTCP.Tag,
			inboundRemark: ibTCP.Remark,
			protocol:      "vless",
			transport:     "tcp",
			security:      "reality",
			port:          443,
			sni:           "aws.amazon.com",
			isp:           mci,
			samples:       20,
			healthy:       19,
			unreplied:     0,
			earlyDrop:     1,
			uniqueSet:     map[string]struct{}{"u1": {}, "u2": {}},
			bytes:         1024000,
			sourceMask:    insight.SourceConntrack | insight.SourceXray,
		},
		{nodeId: 0, inboundId: ibUDP.Id, protocol: "hysteria", port: 443, asn: mci.ASN, ispName: mci.Name}: {
			nodeId:        0,
			nodeName:      "Local",
			inboundId:     ibUDP.Id,
			inboundTag:    ibUDP.Tag,
			inboundRemark: ibUDP.Remark,
			protocol:      "hysteria",
			transport:     "udp",
			security:      "tls",
			port:          443,
			isp:           mci,
			samples:       15,
			healthy:       2,
			unreplied:     12,
			earlyDrop:     1,
			switchAway:    5,
			uniqueSet:     map[string]struct{}{"u1": {}},
			bytes:         4096,
			sourceMask:    insight.SourceConntrack,
		},
	}

	if err := upsertIspHealthDeltas(db, bucketHour, now, deltas); err != nil {
		t.Fatalf("upsertIspHealthDeltas: %v", err)
	}

	svc := &IspHealthService{}
	mat, err := svc.GetMatrix(24, "all", "IR")
	if err != nil {
		t.Fatalf("GetMatrix: %v", err)
	}
	if mat.Summary.TotalIsps != 1 || mat.Summary.HealthyPaths != 1 || mat.Summary.BlockedPaths != 1 {
		t.Fatalf("unexpected summary: %+v", mat.Summary)
	}
	if len(mat.Rows) != 1 {
		t.Fatalf("expected 1 ISP row, got %d", len(mat.Rows))
	}
	row := mat.Rows[0]
	if row.Asn != 197207 {
		t.Fatalf("expected MCI ASN 197207, got %d", row.Asn)
	}
	// Best column must be the healthy TCP REALITY inbound, not the blocked UDP inbound.
	wantBest := "0:vless:443"
	if row.BestColumnKey != wantBest {
		t.Fatalf("BestColumnKey = %q, want %q", row.BestColumnKey, wantBest)
	}

	// Transport filter "udp" must keep only the UDP column.
	udpMat, err := svc.GetMatrix(24, "udp", "all")
	if err != nil {
		t.Fatalf("GetMatrix udp: %v", err)
	}
	if len(udpMat.Columns) != 1 || udpMat.Columns[0].Protocol != "hysteria" {
		t.Fatalf("expected 1 UDP column, got %+v", udpMat.Columns)
	}
}

func TestIspHealthService_UserLookupTrendDeltaAndSubSort(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_health_v2163.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	db := database.GetDB()
	now := time.Now().Unix()
	curHour := (now / 3600) * 3600
	oldHour := curHour - 12*3600 // 12h ago (outside 6h window, inside 24h window)

	mci := insight.DefaultResolver().Lookup("5.115.10.20")
	// 12h ago: 100% healthy (score ~100)
	if err := db.Create(&model.IspHealthBucket{
		BucketHour: curHour - 12*3600, NodeId: 0, NodeName: "Local", InboundId: 1,
		Protocol: "hysteria", Port: 8443, Asn: mci.ASN, IspName: mci.Name, IspLabelFa: mci.LabelFa,
		Country: "IR", LineType: "mobile", Samples: 20, HealthySamples: 20,
		SourceMask: insight.SourceXray | insight.SourceConntrack, UpdatedAt: oldHour,
	}).Error; err != nil {
		t.Fatalf("seed old bucket: %v", err)
	}
	// Current hour (inside 6h window): degraded (score drops noticeably)
	if err := db.Create(&model.IspHealthBucket{
		BucketHour: curHour, NodeId: 0, NodeName: "Local", InboundId: 1,
		Protocol: "hysteria", Port: 8443, Asn: mci.ASN, IspName: mci.Name, IspLabelFa: mci.LabelFa,
		Country: "IR", LineType: "mobile", Samples: 20, HealthySamples: 6, UnrepliedSamples: 14,
		SourceMask: insight.SourceXray | insight.SourceConntrack, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed recent bucket: %v", err)
	}

	svc := &IspHealthService{}
	mat, err := svc.GetMatrix(24, "all", "IR")
	if err != nil {
		t.Fatalf("GetMatrix: %v", err)
	}
	if len(mat.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(mat.Rows))
	}
	cell := mat.Rows[0].Cells["0:hysteria:8443"]
	if !cell.HasDelta || cell.ScoreDelta >= 0 {
		t.Fatalf("expected negative 6h-vs-24h ScoreDelta, got hasDelta=%v delta=%d", cell.HasDelta, cell.ScoreDelta)
	}

	// Seed subscriber events and verify Per-User Health Lookup
	if err := db.Create(&model.IspHealthEvent{
		Timestamp: now - 60, NodeId: 0, NodeName: "Local", InboundId: 1, Port: 8443,
		Protocol: "hysteria", Asn: 49100, IspName: "IR-THR-PTE Pishgaman Toseeh Ertebatat Company (P",
		ClientEmail: "Mehdi", ClientIp: "5.115.10.20", ClientApp: "Happ", Province: "Tehran",
		Signal: "healthy", Detail: "Xray active session", Bytes: 524288,
	}).Error; err != nil {
		t.Fatalf("seed user event: %v", err)
	}
	lookup, err := svc.LookupUserHealth("mehdi", 24)
	if err != nil {
		t.Fatalf("LookupUserHealth: %v", err)
	}
	if len(lookup.Users) != 1 || lookup.Users[0].Email != "Mehdi" {
		t.Fatalf("unexpected lookup users: %+v", lookup.Users)
	}
	u := lookup.Users[0]
	if u.HealthyCount != 1 || u.TotalBytes != 524288 || len(u.Isps) != 1 || u.Isps[0].IspName != "Pishgaman" {
		t.Fatalf("unexpected user summary: %+v", u)
	}

	// Verify 1-click ISP-Aware Sub Sort & Smart Sub toggles + Notify Sub Update
	enableSort := true
	bestBadge := true
	autoBal := true
	probeOn := true
	if err := svc.SaveInsightSettings(true, true, &enableSort, &bestBadge, &autoBal, &probeOn); err != nil {
		t.Fatalf("SaveInsightSettings(true): %v", err)
	}
	if _, err := svc.NotifySubUpdate(); err != nil {
		t.Fatalf("NotifySubUpdate(): %v", err)
	}
	st := svc.GetInsightSettings()
	if !st.IspHealthSortEnabled || !st.TgAlertsEnabled || !st.AutoQuarantine ||
		!st.SubBestBadge || !st.SubJsonAutoBalancer || !st.SubProbeEnable || st.SubNotifyUntil == 0 {
		t.Fatalf("expected all insight & smart-sub toggles enabled, got %+v", st)
	}
	disableSort := false
	if err := svc.SaveInsightSettings(true, false, &disableSort, nil, nil, nil); err != nil {
		t.Fatalf("SaveInsightSettings(false): %v", err)
	}
	st2 := svc.GetInsightSettings()
	if st2.IspHealthSortEnabled || st2.AutoQuarantine {
		t.Fatalf("expected sort & quarantine disabled, got %+v", st2)
	}

	// Seed multi-user, multi-app events to verify global AppStats (MostUsed vs MostStable).
	for i := 0; i < 6; i++ {
		_ = db.Create(&model.IspHealthEvent{
			Timestamp: now - int64(10+i), NodeId: 0, NodeName: "Local", InboundId: 1, Port: 8443,
			Protocol: "hysteria", Asn: 49100, IspName: "Pishgaman",
			ClientEmail: "user-a", ClientIp: "5.115.10.21", ClientApp: "V2Box",
			Signal: "healthy",
		}).Error
		_ = db.Create(&model.IspHealthEvent{
			Timestamp: now - int64(20+i), NodeId: 1, NodeName: "EU-Node", InboundId: 2, Port: 443,
			Protocol: "vless", Asn: 49100, IspName: "Pishgaman",
			ClientEmail: "user-b", ClientIp: "5.115.10.22", ClientApp: "V2Box",
			Signal: "early_drop",
		}).Error
		_ = db.Create(&model.IspHealthEvent{
			Timestamp: now - int64(30+i), NodeId: 1, NodeName: "EU-Node", InboundId: 2, Port: 443,
			Protocol: "vless", Asn: 49100, IspName: "Pishgaman",
			ClientEmail: "user-c", ClientIp: "5.115.10.23", ClientApp: "Happ",
			Signal: "healthy",
		}).Error
		// Unattributed CGNAT rotating IPs must NOT inflate V2Box uniqueUsers.
		_ = db.Create(&model.IspHealthEvent{
			Timestamp: now - int64(40+i), NodeId: 0, NodeName: "Local", InboundId: 1, Port: 8443,
			Protocol: "hysteria", Asn: 49100, IspName: "Pishgaman",
			ClientEmail: "", ClientIp: "5.115.10." + string(rune('1'+i)), ClientApp: "V2Box",
			Signal: "healthy",
		}).Error
	}
	matWithApps, err := svc.GetMatrix(24, "all", "IR")
	if err != nil {
		t.Fatalf("GetMatrix with apps: %v", err)
	}
	if len(matWithApps.AppStats) < 2 {
		t.Fatalf("expected >=2 AppStats entries, got %+v", matWithApps.AppStats)
	}
	// V2Box has 2 unique accounts (user-a, user-b — NOT inflated by 6 unattributed IPs);
	// Happ has 100% healthy (MostStable).
	var foundMostUsed, foundMostStable string
	for _, st := range matWithApps.AppStats {
		if st.App == "V2Box" && st.UniqueUsers != 2 {
			t.Fatalf("expected V2Box uniqueUsers=2 (no CGNAT IP inflation), got %d", st.UniqueUsers)
		}
		if st.MostUsed {
			foundMostUsed = st.App
		}
		if st.MostStable {
			foundMostStable = st.App
		}
	}
	if foundMostUsed != "V2Box" && foundMostUsed != "Happ" {
		t.Fatalf("expected MostUsed to be V2Box or Happ, got %q (%+v)", foundMostUsed, matWithApps.AppStats)
	}
	if foundMostStable != "Happ" {
		t.Fatalf("expected MostStable to be Happ (100%% healthy), got %q (%+v)", foundMostStable, matWithApps.AppStats)
	}
}

func TestDedupeLookupDevices(t *testing.T) {
	in := []UserLookupDevice{
		{App: "Happ", DeviceOs: "", DeviceModel: "", LastSeen: 100},
		{App: "Happ", DeviceOs: "iOS", DeviceModel: "", LastSeen: 150},
		{App: "Happ", DeviceOs: "iOS", DeviceModel: "iPhone 13 Pro Max", LastSeen: 200},
		{App: "Happ", DeviceOs: "macOS", DeviceModel: "MacBook Pro", LastSeen: 180},
		{App: "Hiddify", DeviceOs: "", DeviceModel: "", LastSeen: 90},
		{App: "Hiddify", DeviceOs: "iOS", DeviceModel: "iPhone", LastSeen: 210},
	}
	got := dedupeLookupDevices(in)
	if len(got) != 3 {
		t.Fatalf("expected 3 deduplicated devices (Happ iPhone, Happ MacBook, Hiddify iPhone), got %d: %+v", len(got), got)
	}
	if got[0].App != "Hiddify" || got[0].DeviceModel != "iPhone" {
		t.Fatalf("expected newest device first (Hiddify iPhone), got %+v", got[0])
	}
}

func TestBlueprintsExcludeDatacenterAndAlertsSampleFloor(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_health_bp_alerts.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	db := database.GetDB()
	nowHour := (time.Now().Unix() / 3600) * 3600

	// Seed a real ISP (Rightel AS57218) with:
	// - A proven high-volume healthy path (REALITY 443: 1945 samples, 400 MB, 99%)
	// - A smaller healthy path (TLS 2087: 183 samples, 20 MB, 99%)
	// - A tiny 6-sample degraded path (WS 2053: 6 samples, 66% -> must NOT fire noisy path_degraded alert)
	// - A proven degraded path (AWG 2408: 25 samples, 60% -> MUST fire path_degraded alert AND recommend REALITY 443!)
	// Plus a datacenter ISP (YottaSrc AS213535) that MUST be excluded from Blueprints by default.
	buckets := []model.IspHealthBucket{
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: 1, InboundRemark: "REALITY-Vision-443",
			Protocol: "vless", Transport: "tcp", Security: "reality", Port: 443,
			Asn: 57218, IspName: "Rightel", IspLabelFa: "رایتل", Country: "IR", LineType: "mobile",
			Samples: 1945, HealthySamples: 1925, EarlyDropSamples: 20, BytesTotal: 400 * 1024 * 1024,
		},
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: 2, InboundRemark: "VLESS-Vision-TLS-2087",
			Protocol: "vless", Transport: "tcp", Security: "tls", Port: 2087,
			Asn: 57218, IspName: "Rightel", IspLabelFa: "رایتل", Country: "IR", LineType: "mobile",
			Samples: 183, HealthySamples: 181, EarlyDropSamples: 2, BytesTotal: 20 * 1024 * 1024,
		},
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: 3, InboundRemark: "VLESS-WS-TLS-2053",
			Protocol: "vless", Transport: "ws", Security: "tls", Port: 2053,
			Asn: 57218, IspName: "Rightel", IspLabelFa: "رایتل", Country: "IR", LineType: "mobile",
			Samples: 6, HealthySamples: 2, EarlyDropSamples: 4, BytesTotal: 4096,
		},
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: 4, InboundRemark: "AmneziaWG-UDP-2408",
			Protocol: "amneziawg", Transport: "udp", Security: "none", Port: 2408,
			Asn: 57218, IspName: "Rightel", IspLabelFa: "رایتل", Country: "IR", LineType: "mobile",
			Samples: 25, HealthySamples: 10, UnrepliedSamples: 15, BytesTotal: 1024 * 1024,
		},
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: 1, InboundRemark: "REALITY-Vision-443",
			Protocol: "vless", Transport: "tcp", Security: "reality", Port: 443,
			Asn: 213535, IspName: "YottaSrc", IspLabelFa: "YottaSrc", Country: "US", LineType: "datacenter",
			Samples: 168, HealthySamples: 168, BytesTotal: 50 * 1024 * 1024,
		},
	}
	for i := range buckets {
		if err := db.Create(&buckets[i]).Error; err != nil {
			t.Fatalf("seed bucket %d: %v", i, err)
		}
	}

	svc := &IspHealthService{}
	bps, err := svc.GetBlueprints(24, 0)
	if err != nil {
		t.Fatalf("GetBlueprints: %v", err)
	}
	for _, bp := range bps.Blueprints {
		if bp.Asn == 213535 {
			t.Fatalf("expected datacenter ASN 213535 (YottaSrc) to be excluded from Blueprints, got %+v", bp)
		}
	}

	alertsResp, err := svc.GetAlertsAndProbing(6)
	if err != nil {
		t.Fatalf("GetAlertsAndProbing: %v", err)
	}
	foundAWGAlert := false
	for _, a := range alertsResp.Alerts {
		if a.InboundRemark == "VLESS-WS-TLS-2053" {
			t.Fatalf("expected 6-sample VLESS-WS-TLS-2053 NOT to trigger noisy path_degraded alert, got %+v", a)
		}
		if a.InboundRemark == "AmneziaWG-UDP-2408" {
			foundAWGAlert = true
			if !strings.Contains(a.AlternativeEn, "REALITY-Vision-443") {
				t.Fatalf("expected alert alternative to pick proven REALITY-Vision-443, got %q", a.AlternativeEn)
			}
		}
	}
	if !foundAWGAlert {
		t.Fatalf("expected proven 25-sample AmneziaWG-UDP-2408 alert to fire, got %+v", alertsResp.Alerts)
	}
}

func TestCellDetailClientAppAfterResetAndConntrackIPAttribution(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_cell_detail_app.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	db := database.GetDB()

	// Seed a client record + persisted HWID with V2Box User-Agent.
	if err := db.Create(&model.ClientRecord{
		Email: "Ali",
		SubID: "sub-ali-01",
		UUID:  "11111111-2222-3333-4444-555555555555",
	}).Error; err != nil {
		t.Fatalf("create client: %v", err)
	}
	if err := db.Create(&model.ClientHwid{
		SubID:     "sub-ali-01",
		HwidHash:  "hash-ali-v2box",
		UserAgent: "V2Box/5.16 (iOS)",
		LastSeen:  time.Now().UnixMilli(),
	}).Error; err != nil {
		t.Fatalf("create hwid: %v", err)
	}

	svc := &IspHealthService{}
	// Simulate full Reset History — must re-seed EventStore app cache from client_hwids!
	if err := svc.ResetTelemetryWithOptions(0, true); err != nil {
		t.Fatalf("ResetTelemetryWithOptions: %v", err)
	}

	now := time.Now().Unix()
	nowHour := (now / 3600) * 3600
	if err := db.Create(&model.IspHealthBucket{
		BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: 1, InboundRemark: "REALITY-Vision-443",
		Protocol: "vless", Transport: "tcp", Security: "reality", Port: 443,
		Asn: 197207, IspName: "MCI (Hamrah-e Aval)", Country: "IR", LineType: "mobile",
		Samples: 10, HealthySamples: 10, BytesTotal: 10 * 1024 * 1024,
	}).Error; err != nil {
		t.Fatalf("create bucket: %v", err)
	}

	// Record 1 attributed Xray event (email=Ali, ClientApp="") and 1 Conntrack-only
	// event (email="", ClientApp="", same IP) via EventStore to simulate post-reset traffic.
	store := insight.DefaultEventStore()
	store.Record(insight.ConnectionEvent{
		Timestamp: now - 40, NodeId: 0, NodeName: "Local", InboundId: 1, Port: 443,
		Protocol: "vless", ASN: 197207, ISPName: "MCI (Hamrah-e Aval)",
		ClientEmail: "Ali", ClientIP: "5.115.20.30", ClientApp: "", Signal: "healthy",
	})
	store.Record(insight.ConnectionEvent{
		Timestamp: now - 2, NodeId: 0, NodeName: "Local", InboundId: 1, Port: 443,
		Protocol: "vless", ASN: 197207, ISPName: "MCI (Hamrah-e Aval)",
		ClientEmail: "", ClientIP: "5.115.20.30", ClientApp: "", Signal: "healthy",
	})

	detail, err := svc.GetCellDetail(0, 1, 197207, "MCI (Hamrah-e Aval)", 24)
	if err != nil {
		t.Fatalf("GetCellDetail: %v", err)
	}
	if len(detail.Events) < 2 {
		t.Fatalf("expected >=2 events in Cell Detail, got %d", len(detail.Events))
	}
	for _, ev := range detail.Events {
		if ev.ClientEmail != "Ali" {
			t.Fatalf("expected Conntrack/Xray event email to resolve to Ali, got %q (%+v)", ev.ClientEmail, ev)
		}
		if ev.ClientApp != "V2Box" {
			t.Fatalf("expected ClientApp to resolve to V2Box after reset, got %q (%+v)", ev.ClientApp, ev)
		}
	}
}
