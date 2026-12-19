package sub

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
)

func TestApplyIspHealthSort_OrdersBestForOperatorFirst(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_sort.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	db := database.GetDB()
	now := time.Now().Unix()
	bucketHour := (now / 3600) * 3600

	ib1 := &model.Inbound{Id: 1, Tag: "ib-1", Remark: "REALITY-443", Protocol: model.VLESS, Port: 443, Enable: true}
	ib2 := &model.Inbound{Id: 2, Tag: "ib-2", Remark: "Hysteria2-443", Protocol: model.Hysteria, Port: 443, Enable: true}
	ib3 := &model.Inbound{Id: 3, Tag: "ib-3", Remark: "Trojan-2083", Protocol: model.Trojan, Port: 2083, Enable: true}

	// On MCI (AS197207): Hysteria2-443 is healthy (95%), REALITY-443 is blocked (20%), Trojan-2083 has no data.
	mci := insight.DefaultResolver().Lookup("5.115.10.20")
	buckets := []model.IspHealthBucket{
		{
			BucketHour:       bucketHour,
			NodeId:           0,
			InboundId:        ib1.Id,
			InboundRemark:    ib1.Remark,
			Protocol:         "vless",
			Port:             443,
			Asn:              mci.ASN,
			IspName:          mci.Name,
			IspLabelFa:       mci.LabelFa,
			Country:          "IR",
			LineType:         "mobile",
			Samples:          20,
			HealthySamples:   3,
			UnrepliedSamples: 14,
			EarlyDropSamples: 3,
			SwitchAwayCount:  6,
			UpdatedAt:        now,
		},
		{
			BucketHour:       bucketHour,
			NodeId:           0,
			InboundId:        ib2.Id,
			InboundRemark:    ib2.Remark,
			Protocol:         "hysteria",
			Port:             443,
			Asn:              mci.ASN,
			IspName:          mci.Name,
			IspLabelFa:       mci.LabelFa,
			Country:          "IR",
			LineType:         "mobile",
			Samples:          20,
			HealthySamples:   19,
			UnrepliedSamples: 0,
			EarlyDropSamples: 1,
			UpdatedAt:        now,
		},
	}
	for _, b := range buckets {
		if err := db.Create(&b).Error; err != nil {
			t.Fatalf("seed bucket: %v", err)
		}
	}

	svc := &SubService{ispHealthSort: true}
	svc.SetClientIP("5.115.10.20")
	inbounds := []*model.Inbound{ib1, ib2, ib3}
	svc.applyIspHealthSort("", inbounds)

	if len(inbounds) != 3 {
		t.Fatalf("expected all 3 inbounds preserved, got %d", len(inbounds))
	}
	// Hysteria2-443 (healthy) must be first, REALITY-443 (scored) second, Trojan-2083 (unscored) last.
	if inbounds[0].Id != 2 || inbounds[1].Id != 1 || inbounds[2].Id != 3 {
		t.Fatalf("unexpected ISP-sorted order: [%d, %d, %d], want [2, 1, 3]",
			inbounds[0].Id, inbounds[1].Id, inbounds[2].Id)
	}
	if svc.ispBestRemark != "Hysteria2-443" {
		t.Fatalf("ispBestRemark = %q, want Hysteria2-443", svc.ispBestRemark)
	}
	if svc.detectedISP.ASN != 197207 {
		t.Fatalf("detectedISP.ASN = %d, want 197207", svc.detectedISP.ASN)
	}

	// When ispHealthSort is OFF, original order must be preserved while still detecting best remark.
	svcOff := &SubService{ispHealthSort: false}
	svcOff.SetClientIP("5.115.10.20")
	orig := []*model.Inbound{ib1, ib2, ib3}
	svcOff.applyIspHealthSort("", orig)
	if orig[0].Id != 1 || orig[1].Id != 2 || orig[2].Id != 3 {
		t.Fatalf("expected original order when ispHealthSort=false, got [%d, %d, %d]",
			orig[0].Id, orig[1].Id, orig[2].Id)
	}
	if svcOff.ispBestRemark != "Hysteria2-443" {
		t.Fatalf("expected ispBestRemark still populated when sort=false, got %q", svcOff.ispBestRemark)
	}
}

func TestClashSmartAutoGroupsAndProbeURL(t *testing.T) {
	proxies := []map[string]any{
		{"name": "SE-REALITY-443", "type": "vless"},
		{"name": "US-HYSTERIA2-443", "type": "hysteria2"},
	}

	// Default (smartAutoGroups=false) keeps the single PROXY select group.
	legacy := newClashConfigWithSmartGroups(proxies, true, false, "")
	legacyGroups, _ := legacy["proxy-groups"].([]map[string]any)
	if len(legacyGroups) != 1 || legacyGroups[0]["name"] != "PROXY" {
		t.Fatalf("expected 1 legacy PROXY group, got %+v", legacyGroups)
	}

	// Smart mode emits PROXY + Auto-Fallback + Auto-Best wired to custom probeURL.
	probe := "https://sub.example.com/sub/abc123/probe"
	smart := newClashConfigWithSmartGroups(proxies, true, true, probe)
	groups, _ := smart["proxy-groups"].([]map[string]any)
	if len(groups) != 3 {
		t.Fatalf("expected 3 smart groups, got %d (%+v)", len(groups), groups)
	}
	if groups[1]["type"] != "fallback" || groups[1]["url"] != probe {
		t.Fatalf("unexpected fallback group: %+v", groups[1])
	}
	if groups[2]["type"] != "url-test" || groups[2]["url"] != probe {
		t.Fatalf("unexpected url-test group: %+v", groups[2])
	}
}
