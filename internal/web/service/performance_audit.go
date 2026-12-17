package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

// PerformanceAuditItem describes one actionable speed, anti-DPI, or resilience
// finding produced by the read-only Performance Audit engine.
type PerformanceAuditItem struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"` // "critical" | "warning" | "info" | "pass"
	Category    string `json:"category"` // "protocol" | "transport" | "security" | "diversity" | "subscription"
	InboundId   int    `json:"inboundId,omitempty"`
	NodeName    string `json:"nodeName,omitempty"`
	Remark      string `json:"remark,omitempty"`
	Protocol    string `json:"protocol,omitempty"`
	Port        int    `json:"port,omitempty"`
	Code        string `json:"code"`
	Current     string `json:"current,omitempty"`
	Recommended string `json:"recommended,omitempty"`
}

// PerformanceAuditSummary aggregates inbound transport mix and issue counts.
type PerformanceAuditSummary struct {
	TotalInbounds   int `json:"totalInbounds"`
	EnabledInbounds int `json:"enabledInbounds"`
	TcpCount        int `json:"tcpCount"`
	UdpCount        int `json:"udpCount"`
	PassCount       int `json:"passCount"`
	WarningCount    int `json:"warningCount"`
	CriticalCount   int `json:"criticalCount"`
	InfoCount       int `json:"infoCount"`
}

// PerformanceAuditResponse is the full read-only diagnostic report returned by
// GET /panel/api/insight/performance-audit.
type PerformanceAuditResponse struct {
	Score       int                     `json:"score"`
	Grade       string                  `json:"grade"`
	Summary     PerformanceAuditSummary `json:"summary"`
	Items       []PerformanceAuditItem  `json:"items"`
	GeneratedAt int64                   `json:"generatedAt"`
}

// GetPerformanceAudit inspects all persisted inbounds, nodes, and subscription
// settings in read-only mode (no external network calls, no RouterOS mutations)
// and returns a scored diagnostic report with actionable optimization items.
func (s *IspHealthService) GetPerformanceAudit() (*PerformanceAuditResponse, error) {
	db := database.GetDB()
	var inbounds []model.Inbound
	if err := db.Find(&inbounds).Error; err != nil {
		return nil, err
	}
	var nodes []model.Node
	_ = db.Find(&nodes).Error
	nodeNames := make(map[int]string, len(nodes))
	for _, n := range nodes {
		nodeNames[n.Id] = n.Name
	}

	var settingSvc SettingService
	sortMode, _ := settingSvc.GetSubHostSortMode()

	return EvaluatePerformanceAudit(inbounds, nodeNames, sortMode == "isp-health"), nil
}

// EvaluatePerformanceAudit is a pure, deterministic audit evaluator over a
// snapshot of inbounds, node names, and smart-ordering state.
func EvaluatePerformanceAudit(inbounds []model.Inbound, nodeNames map[int]string, smartSubSortEnabled bool) *PerformanceAuditResponse {
	resp := &PerformanceAuditResponse{
		Summary: PerformanceAuditSummary{
			TotalInbounds: len(inbounds),
		},
		Items:       make([]PerformanceAuditItem, 0, len(inbounds)+4),
		GeneratedAt: time.Now().Unix(),
	}

	for _, ib := range inbounds {
		if !ib.Enable {
			continue
		}
		resp.Summary.EnabledInbounds++

		nodeName := "Local"
		if ib.NodeID != nil && *ib.NodeID > 0 {
			if name, ok := nodeNames[*ib.NodeID]; ok && name != "" {
				nodeName = name
			} else {
				nodeName = fmt.Sprintf("node-%d", *ib.NodeID)
			}
		}

		proto := strings.ToLower(string(ib.Protocol))
		stream := parseJSONMap(ib.StreamSettings)
		settings := parseJSONMap(ib.Settings)
		sniffing := parseJSONMap(ib.Sniffing)

		network := strings.ToLower(getString(stream, "network"))
		security := strings.ToLower(getString(stream, "security"))

		// Track TCP vs UDP transport diversity for active proxy inbounds.
		if isProxyAuditProtocol(proto) {
			if isUDPInbound(proto, network) {
				resp.Summary.UdpCount++
			} else {
				resp.Summary.TcpCount++
			}
		}

		inboundIssues := 0
		addItem := func(severity, category, code, current, recommended string) {
			inboundIssues++
			resp.Items = append(resp.Items, PerformanceAuditItem{
				ID:          fmt.Sprintf("ib-%d-%s", ib.Id, code),
				Severity:    severity,
				Category:    category,
				InboundId:   ib.Id,
				NodeName:    nodeName,
				Remark:      ib.Remark,
				Protocol:    proto,
				Port:        ib.Port,
				Code:        code,
				Current:     current,
				Recommended: recommended,
			})
		}

		// 1. Plain unencrypted proxy transport on VLESS/VMess/Trojan
		if (proto == "vless" || proto == "vmess" || proto == "trojan") &&
			(security == "" || security == "none") &&
			!isLoopbackListen(ib.Listen) {
			addItem("critical", "security", "unencrypted_transport", "none", "REALITY / TLS")
		}

		// 2. VLESS + TCP/RAW + (REALITY or TLS) without xtls-rprx-vision
		if proto == "vless" && (network == "" || network == "tcp" || network == "raw") &&
			(security == "reality" || security == "tls") {
			if ib.DisableFlow || vlessClientsMissingVision(settings) {
				cur := "none"
				if ib.DisableFlow {
					cur = "disableFlow=true"
				}
				addItem("warning", "protocol", "vless_missing_vision", cur, "xtls-rprx-vision")
			}
		}

		// 3. REALITY / TLS missing uTLS fingerprint
		if security == "reality" || security == "tls" {
			fp := extractUTLSFingerprint(stream, security)
			if fp == "" || strings.EqualFold(fp, "none") {
				addItem("warning", "security", "tls_missing_utls", "none", "chrome / randomized")
			}
		}

		// 4. XHTTP without XMUX tuning
		if network == "xhttp" || network == "splithttp" {
			if !hasXhttpXmux(stream) {
				addItem("info", "transport", "xhttp_missing_xmux", "default", "xmux (maxConcurrency: 16-32)")
			}
		}

		// 5. Hysteria2 without Salamander obfuscation
		if proto == "hysteria" {
			if !hasSalamanderMask(stream) {
				addItem("warning", "security", "hysteria_missing_salamander", "none", "salamander")
			}
		}

		// 6. WireGuard / AmneziaWG with high MTU (> 1280)
		if proto == "amneziawg" || proto == "wireguard" {
			mtu := getInt(settings, "mtu")
			if mtu == 0 && settings != nil {
				if srv, ok := settings["server"].(map[string]any); ok {
					mtu = getInt(srv, "mtu")
				}
			}
			if mtu > 1280 {
				addItem("warning", "transport", "awg_wg_high_mtu", fmt.Sprintf("MTU %d", mtu), "MTU 1280")
			}
		}

		// 7. Sniffing disabled on proxy inbound
		if isProxyAuditProtocol(proto) && proto != "amneziawg" && proto != "wireguard" && proto != "mtproto" {
			if enabled, ok := sniffing["enabled"].(bool); ok && !enabled {
				addItem("info", "protocol", "sniffing_disabled", "false", "http, tls, quic")
			}
		}

		if inboundIssues == 0 && isProxyAuditProtocol(proto) {
			resp.Summary.PassCount++
		}
	}

	// Global Check 1: Transport diversity (TCP + UDP) for Diversity-Aware Fallback
	if resp.Summary.EnabledInbounds > 0 {
		if resp.Summary.TcpCount == 0 || resp.Summary.UdpCount == 0 {
			cur := fmt.Sprintf("TCP: %d, UDP: %d", resp.Summary.TcpCount, resp.Summary.UdpCount)
			rec := "TCP + UDP"
			resp.Items = append(resp.Items, PerformanceAuditItem{
				ID:          "global-diversity-single-transport",
				Severity:    "warning",
				Category:    "diversity",
				Code:        "diversity_single_transport",
				Current:     cur,
				Recommended: rec,
			})
		} else {
			resp.Items = append(resp.Items, PerformanceAuditItem{
				ID:       "global-diversity-ready",
				Severity: "pass",
				Category: "diversity",
				Code:     "diversity_ready",
				Current:  fmt.Sprintf("TCP: %d, UDP: %d", resp.Summary.TcpCount, resp.Summary.UdpCount),
			})
		}
	}

	// Global Check 2: Smart ISP Health Subscription Ordering
	if !smartSubSortEnabled {
		resp.Items = append(resp.Items, PerformanceAuditItem{
			ID:          "global-smart-sub-disabled",
			Severity:    "warning",
			Category:    "subscription",
			Code:        "smart_sub_sort_disabled",
			Current:     "OFF",
			Recommended: "ON",
		})
	} else {
		resp.Items = append(resp.Items, PerformanceAuditItem{
			ID:       "global-smart-sub-active",
			Severity: "pass",
			Category: "subscription",
			Code:     "smart_sub_active",
			Current:  "ON",
		})
	}

	score := 100
	for _, item := range resp.Items {
		switch item.Severity {
		case "critical":
			resp.Summary.CriticalCount++
			score -= 15
		case "warning":
			resp.Summary.WarningCount++
			score -= 6
		case "info":
			resp.Summary.InfoCount++
			score -= 2
		}
	}
	if score < 0 {
		score = 0
	}
	resp.Score = score
	switch {
	case score >= 90:
		resp.Grade = "A"
	case score >= 75:
		resp.Grade = "B"
	case score >= 55:
		resp.Grade = "C"
	default:
		resp.Grade = "D"
	}
	return resp
}

func parseJSONMap(raw string) map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil
	}
	return m
}

func getString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func getInt(m map[string]any, key string) int {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return 0
}

func isProxyAuditProtocol(proto string) bool {
	switch proto {
	case "vless", "vmess", "trojan", "shadowsocks", "hysteria", "amneziawg", "wireguard", "tuic", "masque":
		return true
	}
	return false
}

func isUDPInbound(proto, network string) bool {
	switch proto {
	case "hysteria", "amneziawg", "wireguard", "tuic", "masque":
		return true
	}
	return network == "kcp" || network == "mkcp" || network == "quic"
}

func isLoopbackListen(listen string) bool {
	l := strings.TrimSpace(listen)
	return l == "127.0.0.1" || l == "::1" || strings.HasPrefix(l, "/dev/") || strings.HasPrefix(l, "@")
}

func vlessClientsMissingVision(settings map[string]any) bool {
	if settings == nil {
		return false
	}
	clients, ok := settings["clients"].([]any)
	if !ok || len(clients) == 0 {
		return false
	}
	for _, raw := range clients {
		c, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := c["enable"].(bool); ok && !en {
			continue
		}
		flow := strings.ToLower(getString(c, "flow"))
		if !strings.Contains(flow, "xtls-rprx-vision") {
			return true
		}
	}
	return false
}

func extractUTLSFingerprint(stream map[string]any, security string) string {
	if stream == nil {
		return ""
	}
	key := "tlsSettings"
	if security == "reality" {
		key = "realitySettings"
	}
	secMap, ok := stream[key].(map[string]any)
	if !ok {
		return ""
	}
	if fp := getString(secMap, "fingerprint"); fp != "" {
		return fp
	}
	if inner, ok := secMap["settings"].(map[string]any); ok {
		return getString(inner, "fingerprint")
	}
	return ""
}

func hasXhttpXmux(stream map[string]any) bool {
	if stream == nil {
		return false
	}
	xhttp, ok := stream["xhttpSettings"].(map[string]any)
	if !ok {
		return false
	}
	if xmux, ok := xhttp["xmux"].(map[string]any); ok && len(xmux) > 0 {
		return true
	}
	if extra, ok := xhttp["extra"].(map[string]any); ok {
		if xmux, ok := extra["xmux"].(map[string]any); ok && len(xmux) > 0 {
			return true
		}
	}
	return false
}

func hasSalamanderMask(stream map[string]any) bool {
	if stream == nil {
		return false
	}
	fm, ok := stream["finalmask"].(map[string]any)
	if !ok {
		fm, ok = stream["finalMask"].(map[string]any)
		if !ok {
			return false
		}
	}
	udpList, ok := fm["udp"].([]any)
	if !ok {
		return false
	}
	for _, item := range udpList {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if strings.EqualFold(getString(m, "type"), "salamander") {
			return true
		}
	}
	return false
}
