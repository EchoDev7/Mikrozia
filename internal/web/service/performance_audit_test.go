package service

import (
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

func TestEvaluatePerformanceAuditDetectsIssuesAndHealthyMix(t *testing.T) {
	nodeID := 2
	inbounds := []model.Inbound{
		{
			Id:          1,
			Enable:      true,
			DisableFlow: true,
			Remark:      "VLESS-REALITY-NoVision",
			Protocol:    model.VLESS,
			Port:        443,
			Settings:    `{"clients":[{"id":"u1","email":"a","flow":"","enable":true}]}`,
			StreamSettings: `{
				"network":"tcp",
				"security":"reality",
				"realitySettings":{"settings":{"fingerprint":""}}
			}`,
			Sniffing: `{"enabled":false}`,
		},
		{
			Id:       2,
			Enable:   true,
			NodeID:   &nodeID,
			Remark:   "Hysteria2-Plain",
			Protocol: model.Hysteria,
			Port:     443,
			Settings: `{"version":2}`,
			StreamSettings: `{
				"network":"hysteria",
				"security":"tls",
				"tlsSettings":{"settings":{"fingerprint":"chrome"}}
			}`,
			Sniffing: `{"enabled":true}`,
		},
		{
			Id:       3,
			Enable:   true,
			Remark:   "AWG-HighMTU",
			Protocol: model.AmneziaWG,
			Port:     2408,
			Settings: `{"mtu":1420}`,
		},
		{
			Id:       4,
			Enable:   true,
			Remark:   "XHTTP-NoXMUX",
			Protocol: model.VLESS,
			Port:     8443,
			Settings: `{"clients":[{"id":"u2","email":"b","enable":true}]}`,
			StreamSettings: `{
				"network":"xhttp",
				"security":"reality",
				"realitySettings":{"settings":{"fingerprint":"chrome"}},
				"xhttpSettings":{"path":"/api","mode":"auto"}
			}`,
			Sniffing: `{"enabled":true}`,
		},
		{
			Id:       5,
			Enable:   true,
			Remark:   "VLESS-Plain",
			Protocol: model.VLESS,
			Port:     8080,
			StreamSettings: `{
				"network":"tcp",
				"security":"none"
			}`,
			Sniffing: `{"enabled":true}`,
		},
	}

	report := EvaluatePerformanceAudit(inbounds, map[int]string{2: "se-stockholm-1"}, false)
	if report.Summary.EnabledInbounds != 5 {
		t.Fatalf("enabled=%d want 5", report.Summary.EnabledInbounds)
	}
	if report.Summary.TcpCount != 3 || report.Summary.UdpCount != 2 {
		t.Fatalf("tcp=%d udp=%d want 3/2", report.Summary.TcpCount, report.Summary.UdpCount)
	}

	codes := map[string]bool{}
	for _, it := range report.Items {
		codes[it.Code] = true
	}
	for _, want := range []string{
		"vless_missing_vision",
		"tls_missing_utls",
		"sniffing_disabled",
		"hysteria_missing_salamander",
		"awg_wg_high_mtu",
		"xhttp_missing_xmux",
		"unencrypted_transport",
		"smart_sub_sort_disabled",
		"diversity_ready",
	} {
		if !codes[want] {
			t.Fatalf("missing expected audit code %q (got %v)", want, codes)
		}
	}
	if report.Summary.CriticalCount != 1 {
		t.Fatalf("critical=%d want 1", report.Summary.CriticalCount)
	}
}

func TestEvaluatePerformanceAuditPerfectScore(t *testing.T) {
	inbounds := []model.Inbound{
		{
			Id:       1,
			Enable:   true,
			Remark:   "REALITY-Vision",
			Protocol: model.VLESS,
			Port:     443,
			Settings: `{"clients":[{"id":"u1","email":"a","flow":"xtls-rprx-vision","enable":true}]}`,
			StreamSettings: `{
				"network":"tcp",
				"security":"reality",
				"realitySettings":{"settings":{"fingerprint":"chrome"}}
			}`,
			Sniffing: `{"enabled":true}`,
		},
		{
			Id:       2,
			Enable:   true,
			Remark:   "Hysteria2-Salamander",
			Protocol: model.Hysteria,
			Port:     443,
			Settings: `{"version":2}`,
			StreamSettings: `{
				"network":"hysteria",
				"security":"tls",
				"tlsSettings":{},
				"finalmask":{"udp":[{"type":"salamander","settings":{"password":"secret"}}]}
			}`,
			Sniffing: `{"enabled":true}`,
		},
	}

	report := EvaluatePerformanceAudit(inbounds, nil, true)
	if report.Score != 100 || report.Grade != "A" {
		t.Fatalf("score=%d grade=%s want 100/A (items=%+v)", report.Score, report.Grade, report.Items)
	}
	if report.Summary.PassCount != 2 {
		t.Fatalf("passCount=%d want 2", report.Summary.PassCount)
	}
}

func TestApplyPerformanceAuditFixToInbound(t *testing.T) {
	awg := &model.Inbound{
		Protocol: model.AmneziaWG,
		Settings: `{"server":{"mtu":1360,"subnetIp":"10.8.1.0"}}`,
	}
	if err := applyPerformanceAuditFixToInbound(awg, "awg_wg_high_mtu"); err != nil {
		t.Fatalf("awg_wg_high_mtu fix failed: %v", err)
	}
	parsed := parseJSONMap(awg.Settings)
	if got := getInt(parsed["server"].(map[string]any), "mtu"); got != 1280 {
		t.Fatalf("amneziawg mtu=%d want 1280", got)
	}

	xhttp := &model.Inbound{
		Protocol:       model.VLESS,
		StreamSettings: `{"network":"xhttp","security":"reality","realitySettings":{"settings":{"fingerprint":""}},"xhttpSettings":{"path":"/api"}}`,
		Sniffing:       `{"enabled":false}`,
	}
	if err := applyPerformanceAuditFixToInbound(xhttp, "tls_missing_utls"); err != nil {
		t.Fatalf("tls_missing_utls fix failed: %v", err)
	}
	if err := applyPerformanceAuditFixToInbound(xhttp, "xhttp_missing_xmux"); err != nil {
		t.Fatalf("xhttp_missing_xmux fix failed: %v", err)
	}
	if err := applyPerformanceAuditFixToInbound(xhttp, "sniffing_disabled"); err != nil {
		t.Fatalf("sniffing_disabled fix failed: %v", err)
	}
	if extractUTLSFingerprint(parseJSONMap(xhttp.StreamSettings), "reality") != "chrome" {
		t.Fatalf("expected fingerprint=chrome")
	}
	if !hasXhttpXmux(parseJSONMap(xhttp.StreamSettings)) {
		t.Fatalf("expected xmux to be configured")
	}
	if enabled, _ := parseJSONMap(xhttp.Sniffing)["enabled"].(bool); !enabled {
		t.Fatalf("expected sniffing enabled")
	}
}
