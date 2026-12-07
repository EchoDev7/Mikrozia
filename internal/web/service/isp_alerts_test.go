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

func TestIspHealthService_AlertsOutageVsBlockAndProbingRadar(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_alerts.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	db := database.GetDB()
	now := time.Now().Unix()
	bucketHour := (now / 3600) * 3600

	mci := insight.DefaultResolver().Lookup("5.115.10.20")
	irancell := insight.DefaultResolver().Lookup("5.122.44.88")

	// 1. MCI is blocked on Node 0 (port 8444) AND Node 1 (port 443) simultaneously -> ISP-Wide Outage!
	// 2. IranCell is blocked on Node 0 (port 8444) while healthy on Node 0 (port 443) -> path_blocked WITH working alternative!
	// 3. Node 0 port 8444 has high unreplied + early drops across 2 ISPs -> high Probing Risk!
	seed := []model.IspHealthBucket{
		{
			BucketHour: bucketHour, NodeId: 0, NodeName: "Local", InboundId: 1, InboundRemark: "Hysteria2-8444",
			Protocol: "hysteria", Port: 8444, Asn: mci.ASN, IspName: mci.Name, IspLabelFa: mci.LabelFa, Country: "IR",
			Samples: 20, HealthySamples: 2, UnrepliedSamples: 14, EarlyDropSamples: 4, UpdatedAt: now,
		},
		{
			BucketHour: bucketHour, NodeId: 1, NodeName: "se-stockholm-1", InboundId: 7, InboundRemark: "SE-REALITY-443",
			Protocol: "vless", Port: 443, Asn: mci.ASN, IspName: mci.Name, IspLabelFa: mci.LabelFa, Country: "IR",
			Samples: 15, HealthySamples: 1, UnrepliedSamples: 12, EarlyDropSamples: 2, UpdatedAt: now,
		},
		{
			BucketHour: bucketHour, NodeId: 0, NodeName: "Local", InboundId: 1, InboundRemark: "Hysteria2-8444",
			Protocol: "hysteria", Port: 8444, Asn: irancell.ASN, IspName: irancell.Name, IspLabelFa: irancell.LabelFa, Country: "IR",
			Samples: 20, HealthySamples: 1, UnrepliedSamples: 15, EarlyDropSamples: 4, UpdatedAt: now,
		},
		{
			BucketHour: bucketHour, NodeId: 0, NodeName: "Local", InboundId: 2, InboundRemark: "REALITY-443",
			Protocol: "vless", Port: 443, Asn: irancell.ASN, IspName: irancell.Name, IspLabelFa: irancell.LabelFa, Country: "IR",
			Samples: 20, HealthySamples: 19, UnrepliedSamples: 0, EarlyDropSamples: 1, UpdatedAt: now,
		},
	}
	for _, row := range seed {
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("seed bucket: %v", err)
		}
	}

	svc := &IspHealthService{}
	res, err := svc.GetAlertsAndProbing(6)
	if err != nil {
		t.Fatalf("GetAlertsAndProbing: %v", err)
	}

	var foundOutage, foundBlockedWithAlt, foundProbe bool
	for _, a := range res.Alerts {
		if a.Kind == "isp_outage" && a.Asn == mci.ASN {
			foundOutage = true
		}
		if a.Kind == "path_blocked" && a.Asn == irancell.ASN && strings.Contains(a.AlternativeEn, "REALITY-443") {
			foundBlockedWithAlt = true
		}
		if a.Kind == "probing" && a.InboundRemark == "Hysteria2-8444" && a.Score >= 60 {
			foundProbe = true
		}
	}
	if !foundOutage {
		t.Fatalf("expected isp_outage alert for MCI across 2 nodes; alerts=%+v", res.Alerts)
	}
	if !foundBlockedWithAlt {
		t.Fatalf("expected path_blocked alert for IranCell with REALITY-443 alternative; alerts=%+v", res.Alerts)
	}
	if !foundProbe {
		t.Fatalf("expected high probing alert for Hysteria2-8444; alerts=%+v probing=%+v", res.Alerts, res.Probing)
	}
}
