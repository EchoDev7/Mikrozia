package sub

import (
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/util/json_util"
	"github.com/echodev7/mikrozia/v3/internal/web/service"
)

// resolveClientIspProfile looks up the subscriber's IP -> ASN and returns any
// enabled per-ISP (or global ASN=0) subscription profile configured by the admin.
func resolveClientIspProfile(clientIP string) *service.IspSubProfile {
	var ispSvc service.IspHealthService
	profiles, err := ispSvc.GetIspSubProfiles()
	if err != nil || len(profiles) == 0 {
		return nil
	}
	asn := 0
	if ip := strings.TrimSpace(clientIP); ip != "" {
		if info := insight.DefaultResolver().Lookup(ip); info.ASN > 0 {
			asn = info.ASN
		}
	}
	return service.ResolveIspSubProfile(profiles, asn)
}

// applyIspProfileToRawConfigs applies a matched per-ISP subscription profile
// (Fragment, UDP Noise, XMUX, FinalMask) to each generated Xray JSON document.
func applyIspProfileToRawConfigs(configs []json_util.RawMessage, profile *service.IspSubProfile) []json_util.RawMessage {
	if profile == nil || len(configs) == 0 {
		return configs
	}
	out := make([]json_util.RawMessage, len(configs))
	for i, raw := range configs {
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil || doc == nil {
			out[i] = raw
			continue
		}
		if ApplyIspProfileToXrayDoc(doc, profile) {
			if updated, err := json.MarshalIndent(doc, "", "  "); err == nil {
				out[i] = updated
				continue
			}
		}
		out[i] = raw
	}
	return out
}

// ApplyIspProfileToXrayDoc mutates a decoded Xray JSON config document in-place
// with the profile's Fragment / Noise / XMUX / FinalMask rules. Returns true if
// any field was injected.
func ApplyIspProfileToXrayDoc(doc map[string]any, profile *service.IspSubProfile) bool {
	if doc == nil || profile == nil || !profile.Enabled {
		return false
	}
	rawOutbounds, ok := doc["outbounds"].([]any)
	if !ok || len(rawOutbounds) == 0 {
		return false
	}

	var customFinalMask map[string]any
	if fm := strings.TrimSpace(profile.FinalMaskJSON); fm != "" {
		_ = json.Unmarshal([]byte(fm), &customFinalMask)
	}

	needsDialerProxy := profile.FragmentEnabled || profile.NoiseEnabled
	hasFragmentTag := false
	for _, ob := range rawOutbounds {
		if m, ok := ob.(map[string]any); ok {
			if tag, _ := m["tag"].(string); tag == "fragment" {
				hasFragmentTag = true
			}
		}
	}

	modified := false
	attachedDialer := false

	for _, ob := range rawOutbounds {
		m, ok := ob.(map[string]any)
		if !ok {
			continue
		}
		proto, _ := m["protocol"].(string)
		proto = strings.ToLower(strings.TrimSpace(proto))
		if !isInjectableProxyOutbound(proto) {
			continue
		}

		stream, _ := m["streamSettings"].(map[string]any)
		if stream == nil {
			stream = map[string]any{}
			m["streamSettings"] = stream
		}
		network, _ := stream["network"].(string)
		network = strings.ToLower(strings.TrimSpace(network))

		// 1. Fragment / Noise dialerProxy (for TCP-based transports & Shadowsocks/VLESS/VMess/Trojan)
		if needsDialerProxy && proto != "hysteria" && proto != "wireguard" && proto != "masque" {
			sockopt, _ := stream["sockopt"].(map[string]any)
			if sockopt == nil {
				sockopt = map[string]any{}
				stream["sockopt"] = sockopt
			}
			if existing, _ := sockopt["dialerProxy"].(string); strings.TrimSpace(existing) == "" {
				sockopt["dialerProxy"] = "fragment"
				attachedDialer = true
				modified = true
			}
		}

		// 2. XHTTP XMUX overrides
		if profile.XmuxEnabled && (network == "xhttp" || network == "splithttp") {
			xhttp, _ := stream["xhttpSettings"].(map[string]any)
			if xhttp == nil {
				xhttp = map[string]any{}
				stream["xhttpSettings"] = xhttp
			}
			xmux, _ := xhttp["xmux"].(map[string]any)
			if xmux == nil {
				xmux = map[string]any{}
				xhttp["xmux"] = xmux
			}
			if profile.XmuxMaxConc != "" {
				xmux["maxConcurrency"] = profile.XmuxMaxConc
				modified = true
			}
			if profile.XmuxCMaxReuse != "" {
				xmux["cMaxReuseTimes"] = profile.XmuxCMaxReuse
				modified = true
			}
			if profile.XmuxHMaxReq != "" {
				xmux["hMaxRequestTimes"] = profile.XmuxHMaxReq
				modified = true
			}
		}

		// 3. Custom FinalMask JSON (only when outbound doesn't already define one)
		if len(customFinalMask) > 0 {
			if _, exists := stream["finalmask"]; !exists {
				stream["finalmask"] = customFinalMask
				modified = true
			}
		}
	}

	if attachedDialer && !hasFragmentTag {
		fragSettings := map[string]any{
			"domainStrategy": "UseIP",
		}
		if profile.FragmentEnabled {
			fragSettings["fragment"] = map[string]any{
				"packets":  nonEmptyOr(profile.FragmentPackets, "tlshello"),
				"length":   nonEmptyOr(profile.FragmentLength, "10-20"),
				"interval": nonEmptyOr(profile.FragmentInterval, "10-20"),
			}
		}
		if profile.NoiseEnabled {
			fragSettings["noises"] = []any{
				map[string]any{
					"type":   nonEmptyOr(profile.NoiseType, "rand"),
					"packet": nonEmptyOr(profile.NoisePacket, "10-20"),
					"delay":  nonEmptyOr(profile.NoiseDelay, "10-16"),
				},
			}
		}
		rawOutbounds = append(rawOutbounds, map[string]any{
			"tag":      "fragment",
			"protocol": "freedom",
			"settings": fragSettings,
		})
		doc["outbounds"] = rawOutbounds
	}

	return modified
}

func isInjectableProxyOutbound(proto string) bool {
	switch proto {
	case "vless", "vmess", "trojan", "shadowsocks", "hysteria":
		return true
	}
	return false
}

func nonEmptyOr(v, fallback string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return fallback
}

// ApplyIspProfileToLink applies compatible per-ISP profile overrides (such as
// XHTTP XMUX via the standard ?extra={"xmux":...} URI parameter) to Base64
// share links used by V2Box, Happ, Hiddify, and v2rayNG.
func ApplyIspProfileToLink(rawLink string, profile *service.IspSubProfile) string {
	if profile == nil || !profile.Enabled || !profile.XmuxEnabled {
		return rawLink
	}
	trimmed := strings.TrimSpace(rawLink)
	if !strings.HasPrefix(strings.ToLower(trimmed), "vless://") {
		return rawLink
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return rawLink
	}
	q := u.Query()
	netType := strings.ToLower(strings.TrimSpace(q.Get("type")))
	if netType != "xhttp" && netType != "splithttp" {
		return rawLink
	}

	extraMap := map[string]any{}
	if existing := strings.TrimSpace(q.Get("extra")); existing != "" {
		_ = json.Unmarshal([]byte(existing), &extraMap)
	}
	xmuxMap, _ := extraMap["xmux"].(map[string]any)
	if xmuxMap == nil {
		xmuxMap = map[string]any{}
	}
	changed := false
	if profile.XmuxMaxConc != "" {
		xmuxMap["maxConcurrency"] = profile.XmuxMaxConc
		changed = true
	}
	if profile.XmuxCMaxReuse != "" {
		xmuxMap["cMaxReuseTimes"] = profile.XmuxCMaxReuse
		changed = true
	}
	if profile.XmuxHMaxReq != "" {
		xmuxMap["hMaxRequestTimes"] = profile.XmuxHMaxReq
		changed = true
	}
	if !changed {
		return rawLink
	}
	extraMap["xmux"] = xmuxMap
	encoded, err := json.Marshal(extraMap)
	if err != nil {
		return rawLink
	}
	q.Set("extra", string(encoded))
	u.RawQuery = q.Encode()
	return u.String()
}

// ApplyIspProfileToClashProxy applies compatible per-ISP profile overrides to
// a Mihomo / Clash proxy entry (ensuring browser client-fingerprint and optional
// h2mux smux when XMUX is enabled on non-Vision TCP/XHTTP/WS proxies).
func ApplyIspProfileToClashProxy(proxy map[string]any, profile *service.IspSubProfile) bool {
	if proxy == nil || profile == nil || !profile.Enabled {
		return false
	}
	pType, _ := proxy["type"].(string)
	pType = strings.ToLower(strings.TrimSpace(pType))
	if pType != "vless" && pType != "vmess" && pType != "trojan" {
		return false
	}
	modified := false

	// Ensure browser uTLS client-fingerprint when TLS or REALITY is active.
	tlsOn, _ := proxy["tls"].(bool)
	_, hasReality := proxy["reality-opts"]
	if tlsOn || hasReality {
		if fp, _ := proxy["client-fingerprint"].(string); strings.TrimSpace(fp) == "" {
			proxy["client-fingerprint"] = "chrome"
			modified = true
		}
	}

	// Enable Mihomo smux when profile XMUX is enabled (never on xtls-rprx-vision).
	flow, _ := proxy["flow"].(string)
	if profile.XmuxEnabled && !strings.Contains(strings.ToLower(flow), "vision") {
		if _, exists := proxy["smux"]; !exists {
			proxy["smux"] = map[string]any{
				"enabled":         true,
				"protocol":        "h2mux",
				"max-connections": 4,
				"min-streams":     4,
			}
			modified = true
		}
	}
	return modified
}

// FilterOfflineNodeInbounds removes inbounds belonging to offline remote nodes
// while guaranteeing at least one inbound always remains so subscribers never
// receive an empty subscription.
func FilterOfflineNodeInbounds(inbounds []*model.Inbound, offlineNodeIDs map[int]bool) []*model.Inbound {
	if len(inbounds) <= 1 || len(offlineNodeIDs) == 0 {
		return inbounds
	}
	filtered := make([]*model.Inbound, 0, len(inbounds))
	for _, ib := range inbounds {
		if ib.NodeID != nil && *ib.NodeID > 0 && offlineNodeIDs[*ib.NodeID] {
			continue
		}
		filtered = append(filtered, ib)
	}
	if len(filtered) == 0 {
		return inbounds
	}
	return filtered
}

func applyOfflineNodeFilter(inbounds []*model.Inbound) []*model.Inbound {
	if len(inbounds) <= 1 {
		return inbounds
	}
	db := database.GetDB()
	if db == nil {
		return inbounds
	}
	var st model.Setting
	if err := db.Where("key = ?", "subHideOfflineNodes").First(&st).Error; err != nil ||
		!strings.EqualFold(strings.TrimSpace(st.Value), "true") {
		return inbounds
	}
	var nodes []model.Node
	if err := db.Where("enable = ?", true).Find(&nodes).Error; err != nil || len(nodes) == 0 {
		return inbounds
	}
	cutoff := time.Now().Add(-2 * time.Minute).Unix()
	offline := make(map[int]bool)
	for _, n := range nodes {
		if !strings.EqualFold(strings.TrimSpace(n.Status), "online") || (n.LastHeartbeat > 0 && n.LastHeartbeat < cutoff) {
			offline[n.Id] = true
		}
	}
	return FilterOfflineNodeInbounds(inbounds, offline)
}
