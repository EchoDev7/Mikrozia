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

func TestIspHealthService_GetBlueprintsAndParameterCorrelation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "isp_blueprint.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	db := database.GetDB()
	now := time.Now().Unix()
	bucketHour := (now / 3600) * 3600

	ibGood := model.Inbound{
		Tag:            "ib-reality-443",
		Remark:         "REALITY-Vision-443",
		Protocol:       model.VLESS,
		Port:           443,
		Enable:         true,
		StreamSettings: `{"network":"tcp","security":"reality","realitySettings":{"target":"aws.amazon.com:443","serverNames":["aws.amazon.com"],"settings":{"fingerprint":"chrome"}}}`,
	}
	ibBad := model.Inbound{
		Tag:      "ib-hy2-8444",
		Remark:   "Hysteria2-UDP-8444",
		Protocol: model.Hysteria,
		Port:     8444,
		Enable:   true,
	}
	if err := db.Create(&ibGood).Error; err != nil {
		t.Fatalf("create ibGood: %v", err)
	}
	if err := db.Create(&ibBad).Error; err != nil {
		t.Fatalf("create ibBad: %v", err)
	}

	mci := insight.DefaultResolver().Lookup("5.115.10.20")
	deltas := map[bucketDeltaKey]*bucketDelta{
		{nodeId: 0, inboundId: ibGood.Id, protocol: "vless", port: 443, asn: mci.ASN, ispName: mci.Name}: {
			nodeId:        0,
			nodeName:      "Local",
			inboundId:     ibGood.Id,
			inboundTag:    ibGood.Tag,
			inboundRemark: ibGood.Remark,
			protocol:      "vless",
			transport:     "tcp",
			security:      "reality",
			port:          443,
			sni:           "aws.amazon.com",
			isp:           mci,
			samples:       25,
			healthy:       24,
			unreplied:     0,
			earlyDrop:     1,
			uniqueSet:     map[string]struct{}{"u1": {}, "u2": {}},
			sourceMask:    insight.SourceConntrack | insight.SourceXray,
		},
		{nodeId: 0, inboundId: ibBad.Id, protocol: "hysteria", port: 8444, asn: mci.ASN, ispName: mci.Name}: {
			nodeId:        0,
			nodeName:      "Local",
			inboundId:     ibBad.Id,
			inboundTag:    ibBad.Tag,
			inboundRemark: ibBad.Remark,
			protocol:      "hysteria",
			transport:     "udp",
			security:      "tls",
			port:          8444,
			isp:           mci,
			samples:       20,
			healthy:       2,
			unreplied:     16,
			earlyDrop:     2,
			switchAway:    7,
			uniqueSet:     map[string]struct{}{"u1": {}},
			sourceMask:    insight.SourceConntrack,
		},
	}
	if err := upsertIspHealthDeltas(db, bucketHour, now, deltas); err != nil {
		t.Fatalf("upsert deltas: %v", err)
	}

	svc := &IspHealthService{}
	bp, err := svc.GetBlueprints(168, 0)
	if err != nil {
		t.Fatalf("GetBlueprints: %v", err)
	}
	if len(bp.Blueprints) < 2 {
		t.Fatalf("expected global + MCI blueprints, got %d", len(bp.Blueprints))
	}
	// Verify winning global & MCI blueprint picks VLESS + TCP + REALITY + 443 + aws.amazon.com + xtls-rprx-vision
	mciBP := bp.Blueprints[1]
	if mciBP.Asn != 197207 || mciBP.Spec.Protocol != "vless" || mciBP.Spec.Port != 443 || mciBP.Spec.Security != "reality" || mciBP.Spec.Sni != "aws.amazon.com" || mciBP.Spec.Flow != "xtls-rprx-vision" {
		t.Fatalf("unexpected MCI blueprint spec: %+v", mciBP.Spec)
	}
	// Must also emit a weak-config warning about UDP 8444!
	if len(mciBP.WarningsEn) == 0 || !strings.Contains(mciBP.WarningsEn[0], "8444") {
		t.Fatalf("expected warning about blocked UDP 8444, got %+v", mciBP.WarningsEn)
	}
	// Verify top port dimension is 443/TCP.
	if len(bp.Dimensions.Ports) == 0 || bp.Dimensions.Ports[0].Value != "443/TCP" {
		t.Fatalf("expected top port 443/TCP, got %+v", bp.Dimensions.Ports)
	}
}
