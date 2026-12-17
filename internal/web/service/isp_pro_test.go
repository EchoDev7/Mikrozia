package service

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
)

func TestIspHealthPro_DetailPreviewWhitelistAndTelegram(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_pro.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	db := database.GetDB()
	nowHour := (time.Now().Unix() / 3600) * 3600

	// Seed two enabled local inbounds: 1 TCP REALITY (healthy) + 1 UDP Hysteria2 (blocked).
	ibTCP := model.Inbound{
		Remark:   "US-REALITY-443",
		Tag:      "inbound-443",
		Protocol: model.VLESS,
		Port:     443,
		Enable:   true,
	}
	ibUDP := model.Inbound{
		Remark:   "US-Hysteria2-8443",
		Tag:      "inbound-8443",
		Protocol: model.Hysteria,
		Port:     8443,
		Enable:   true,
	}
	if err := db.Create(&ibTCP).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ibUDP).Error; err != nil {
		t.Fatal(err)
	}

	// Seed 2 hours of buckets for MCI (AS197207): TCP healthy (95), UDP blocked (0/unreplied).
	buckets := []model.IspHealthBucket{
		{
			BucketHour: nowHour - 3600, NodeId: 0, NodeName: "Local", InboundId: ibTCP.Id,
			InboundRemark: ibTCP.Remark, Protocol: "vless", Port: 443, Asn: 197207,
			IspName: "MCI (Hamrah-e Aval)", IspLabelFa: "همراه اول", Country: "IR", LineType: "mobile",
			Samples: 20, HealthySamples: 19, BytesTotal: 2_000_000,
		},
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: ibTCP.Id,
			InboundRemark: ibTCP.Remark, Protocol: "vless", Port: 443, Asn: 197207,
			IspName: "MCI (Hamrah-e Aval)", IspLabelFa: "همراه اول", Country: "IR", LineType: "mobile",
			Samples: 25, HealthySamples: 24, BytesTotal: 3_000_000,
		},
		{
			BucketHour: nowHour, NodeId: 0, NodeName: "Local", InboundId: ibUDP.Id,
			InboundRemark: ibUDP.Remark, Protocol: "hysteria", Port: 8443, Asn: 197207,
			IspName: "MCI (Hamrah-e Aval)", IspLabelFa: "همراه اول", Country: "IR", LineType: "mobile",
			Samples: 30, HealthySamples: 0, UnrepliedSamples: 28, EarlyDropSamples: 2, BytesTotal: 1200,
		},
	}
	for _, b := range buckets {
		if err := db.Create(&b).Error; err != nil {
			t.Fatal(err)
		}
	}

	// Record drill-down events for ibUDP.
	insight.DefaultEventStore().Record(insight.ConnectionEvent{
		Timestamp:   time.Now().Unix(),
		NodeId:      0,
		NodeName:    "Local",
		InboundId:   ibUDP.Id,
		Port:        8443,
		Protocol:    "hysteria",
		ASN:         197207,
		ISPName:     "MCI (Hamrah-e Aval)",
		ClientEmail: "ali@mci",
		ClientIP:    "5.112.44.10",
		Signal:      "unreplied",
		Detail:      "UDP unreplied",
	})

	svc := &IspHealthService{}

	// 1. Cell detail must return 2 hourly points for ibTCP and events for ibUDP.
	detailTCP, err := svc.GetCellDetail(0, ibTCP.Id, 197207, "", 24)
	if err != nil {
		t.Fatalf("GetCellDetail TCP error: %v", err)
	}
	if len(detailTCP.Hourly) != 2 {
		t.Fatalf("expected 2 hourly points for TCP, got %d", len(detailTCP.Hourly))
	}
	detailUDP, err := svc.GetCellDetail(0, ibUDP.Id, 197207, "", 24)
	if err != nil {
		t.Fatalf("GetCellDetail UDP error: %v", err)
	}
	if len(detailUDP.Events) == 0 || detailUDP.Events[0].ClientIP != "5.112.44.10" {
		t.Fatalf("expected drill-down event for UDP, got %+v", detailUDP.Events)
	}

	// 2. UDP Whitelisting Detector must fire udp_whitelist_block alert.
	alertsResp, err := svc.GetAlertsAndProbing(6)
	if err != nil {
		t.Fatalf("GetAlertsAndProbing error: %v", err)
	}
	foundUDPWhitelist := false
	for _, a := range alertsResp.Alerts {
		if a.Kind == "udp_whitelist_block" && a.Asn == 197207 {
			foundUDPWhitelist = true
		}
	}
	if !foundUDPWhitelist {
		t.Fatalf("expected udp_whitelist_block alert for MCI, got %+v", alertsResp.Alerts)
	}

	// 3. Insight settings + Auto-Quarantine + SubPreview.
	if err := svc.SaveInsightSettings(true, true, nil, nil, nil, nil); err != nil {
		t.Fatalf("SaveInsightSettings error: %v", err)
	}
	st := svc.GetInsightSettings()
	if !st.TgAlertsEnabled || !st.AutoQuarantine {
		t.Fatalf("expected saved toggles true, got %+v", st)
	}
	prev, err := svc.GetSubPreview(197207, "", 24)
	if err != nil {
		t.Fatalf("GetSubPreview error: %v", err)
	}
	if len(prev.Items) != 2 {
		t.Fatalf("expected 2 preview items, got %d", len(prev.Items))
	}
	if prev.Items[0].InboundId != ibTCP.Id || !prev.Items[0].Recommended || prev.Items[0].Quarantined {
		t.Fatalf("expected TCP inbound ranked #1 & recommended, got %+v", prev.Items[0])
	}
	if prev.Items[1].InboundId != ibUDP.Id || !prev.Items[1].Quarantined {
		t.Fatalf("expected blocked UDP inbound quarantined, got %+v", prev.Items[1])
	}

	// 4. Telegram Smart Alerts dispatch + inline action button + 30m cooldown deduplication.
	sentCount := 0
	gotBtnText := ""
	SetInsightAlertNotifier(func(msg, btnText, _ string) {
		if msg != "" {
			sentCount++
			gotBtnText = btnText
		}
	})
	defer SetInsightAlertNotifier(nil)

	insightAlertCooldownMu.Lock()
	insightAlertLastSent = make(map[string]time.Time)
	insightAlertCooldownMu.Unlock()

	if n := svc.DispatchTelegramAlerts(); n == 0 || sentCount != 1 || gotBtnText == "" {
		t.Fatalf("expected first Telegram dispatch with action button, n=%d sentCount=%d btn=%q", n, sentCount, gotBtnText)
	}
	if n := svc.DispatchTelegramAlerts(); n != 0 || sentCount != 1 {
		t.Fatalf("expected second immediate dispatch to be suppressed by 30m cooldown, n=%d sentCount=%d", n, sentCount)
	}
}
