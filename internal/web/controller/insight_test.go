package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/web/service"

	"github.com/gin-gonic/gin"
)

func TestInsightController_EndToEndAll4Phases(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "insight_e2e.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	db := database.GetDB()
	now := time.Now().Unix()
	bucketHour := (now / 3600) * 3600

	// Seed 2 local inbounds and buckets across 2 ISPs.
	ibGood := model.Inbound{
		Tag:            "ib-443",
		Remark:         "REALITY-Vision-443",
		Protocol:       model.VLESS,
		Port:           443,
		Enable:         true,
		StreamSettings: `{"network":"tcp","security":"reality","realitySettings":{"target":"aws.amazon.com:443","serverNames":["aws.amazon.com"],"settings":{"fingerprint":"chrome"}}}`,
	}
	ibBad := model.Inbound{
		Tag:      "ib-8444",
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
	rows := []model.IspHealthBucket{
		{
			BucketHour: bucketHour, NodeId: 0, NodeName: "Local", InboundId: ibGood.Id, InboundTag: ibGood.Tag,
			InboundRemark: ibGood.Remark, Protocol: "vless", Transport: "tcp", Security: "reality", Port: 443,
			Sni: "aws.amazon.com", Asn: mci.ASN, IspName: mci.Name, IspLabelFa: mci.LabelFa, Country: "IR",
			LineType: "mobile", Samples: 20, HealthySamples: 19, UnrepliedSamples: 0, EarlyDropSamples: 1,
			SourceMask: insight.SourceConntrack | insight.SourceXray, UpdatedAt: now,
		},
		{
			BucketHour: bucketHour, NodeId: 0, NodeName: "Local", InboundId: ibBad.Id, InboundTag: ibBad.Tag,
			InboundRemark: ibBad.Remark, Protocol: "hysteria", Transport: "udp", Security: "tls", Port: 8444,
			Asn: mci.ASN, IspName: mci.Name, IspLabelFa: mci.LabelFa, Country: "IR",
			LineType: "mobile", Samples: 20, HealthySamples: 1, UnrepliedSamples: 15, EarlyDropSamples: 4,
			SwitchAwayCount: 6, SourceMask: insight.SourceConntrack, UpdatedAt: now,
		},
	}
	for _, r := range rows {
		if err := db.Create(&r).Error; err != nil {
			t.Fatalf("seed bucket: %v", err)
		}
	}

	router := gin.New()
	NewInsightController(router.Group("/panel/api/insight"))

	// 1. GET /matrix
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/api/insight/matrix?hours=24&transport=all&country=IR", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /matrix status=%d body=%s", rec.Code, rec.Body.String())
	}
	var matEnv struct {
		Success bool                            `json:"success"`
		Obj     service.IspHealthMatrixResponse `json:"obj"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &matEnv); err != nil || !matEnv.Success || matEnv.Obj.Summary.TotalIsps != 1 {
		t.Fatalf("GET /matrix unexpected response: %+v err=%v", matEnv, err)
	}

	// 2. GET /blueprints
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/api/insight/blueprints?hours=168", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /blueprints status=%d body=%s", rec.Code, rec.Body.String())
	}
	var bpEnv struct {
		Success bool                         `json:"success"`
		Obj     service.IspBlueprintResponse `json:"obj"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bpEnv); err != nil || !bpEnv.Success || len(bpEnv.Obj.Blueprints) < 2 {
		t.Fatalf("GET /blueprints unexpected response: %+v err=%v", bpEnv, err)
	}

	// 3. GET /alerts
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/api/insight/alerts?hours=6", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /alerts status=%d body=%s", rec.Code, rec.Body.String())
	}
	var alEnv struct {
		Success bool                      `json:"success"`
		Obj     service.IspAlertsResponse `json:"obj"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &alEnv); err != nil || !alEnv.Success || len(alEnv.Obj.Alerts) == 0 || len(alEnv.Obj.Probing) == 0 {
		t.Fatalf("GET /alerts unexpected response: %+v err=%v", alEnv, err)
	}

	// 4. GET /node-export
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/api/insight/node-export?hours=24", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /node-export status=%d body=%s", rec.Code, rec.Body.String())
	}
	var expEnv struct {
		Success bool                    `json:"success"`
		Obj     []model.IspHealthBucket `json:"obj"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &expEnv); err != nil || !expEnv.Success || len(expEnv.Obj) != 2 {
		t.Fatalf("GET /node-export unexpected response: %+v err=%v", expEnv, err)
	}

	// 5. POST /apply-blueprint (on a free port 20443 so it does not collide with 443)
	applyBody, _ := json.Marshal(service.ApplyBlueprintRequest{
		Spec: service.BlueprintSpec{
			Remark:      "MCI-Blueprint-REALITY-20443",
			Protocol:    "vless",
			Port:        20443,
			NetProto:    "tcp",
			Transport:   "tcp",
			Security:    "reality",
			Sni:         "aws.amazon.com",
			Target:      "aws.amazon.com:443",
			Fingerprint: "chrome",
			Flow:        "xtls-rprx-vision",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/panel/api/insight/apply-blueprint", bytes.NewReader(applyBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /apply-blueprint status=%d body=%s", rec.Code, rec.Body.String())
	}
	var applyEnv struct {
		Success bool                         `json:"success"`
		Obj     service.ApplyBlueprintResult `json:"obj"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &applyEnv); err != nil || !applyEnv.Success || applyEnv.Obj.Port != 20443 || applyEnv.Obj.InboundId <= 0 {
		t.Fatalf("POST /apply-blueprint unexpected response: %+v err=%v", applyEnv, err)
	}

	// 6. POST /isp-profiles (JSON) + GET /isp-profiles
	profBody := []byte(`{"profiles":[{"id":"p1","asn":197207,"name":"MCI Test","enabled":true,"fragmentEnabled":true,"fragmentPackets":"tlshello","fragmentLength":"10-20","fragmentInterval":"10-20"}]}`)
	req = httptest.NewRequest(http.MethodPost, "/panel/api/insight/isp-profiles", bytes.NewReader(profBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("POST /isp-profiles failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 7. POST /performance-audit/fix accepts BOTH JSON and form-urlencoded
	for _, tc := range []struct {
		name        string
		contentType string
		body        string
	}{
		{"json", "application/json", `{"inboundId":0,"code":"smart_sub_sort_disabled"}`},
		{"form", "application/x-www-form-urlencoded", `inboundId=0&code=smart_sub_sort_disabled`},
	} {
		req = httptest.NewRequest(http.MethodPost, "/panel/api/insight/performance-audit/fix", bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", tc.contentType)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) {
			t.Fatalf("POST /performance-audit/fix (%s) failed: status=%d body=%s", tc.name, rec.Code, rec.Body.String())
		}
	}
}
