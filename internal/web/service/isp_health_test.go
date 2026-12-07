package service

import (
	"path/filepath"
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
