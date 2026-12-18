package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

// SubInspectResponse provides a live, read-only inspection of the effective
// subscription headers, matched Per-ISP (ASN) profile, injected Xray JSON /
// Base64 / Clash blocks, and ranked inbound order for a given ISP.
type SubInspectResponse struct {
	ASN               int               `json:"asn"`
	ISPName           string            `json:"ispName"`
	EffectiveInterval string            `json:"effectiveInterval"`
	NotifyActive      bool              `json:"notifyActive"`
	Degraded          bool              `json:"degraded"`
	MatchedProfile    *IspSubProfile    `json:"matchedProfile,omitempty"`
	ActiveFeatures    []string          `json:"activeFeatures"`
	Headers           map[string]string `json:"headers"`
	InjectedJsonBlock string            `json:"injectedJsonBlock"`
	InjectedLinkExtra string            `json:"injectedLinkExtra"`
	InjectedClashHint string            `json:"injectedClashHint"`
	RankedItems       []SubPreviewItem  `json:"rankedItems"`
}

// InspectSubForISP simulates the exact live headers, Per-ISP (ASN) profile
// injection blocks, and Diversity-Aware ranking that subscribers on the given
// ISP will receive across Base64, Clash/Mihomo, and Xray JSON.
func (s *IspHealthService) InspectSubForISP(asn int, ispName string, hours int) (*SubInspectResponse, error) {
	preview, err := s.GetSubPreview(asn, ispName, hours)
	if err != nil {
		return nil, err
	}
	settings := s.GetInsightSettings()
	var ss SettingService
	baseInterval, _ := ss.getString("subUpdates")
	if strings.TrimSpace(baseInterval) == "" {
		baseInterval = "12"
	}

	degraded := false
	for _, it := range preview.Items {
		if it.Quarantined || it.Status == "blocked" || it.Status == "degraded" {
			degraded = true
			break
		}
	}
	notifyActive := settings.SubNotifyUntil > time.Now().Unix()
	effectiveInterval := baseInterval
	if notifyActive || degraded {
		effectiveInterval = "1"
	}

	profiles, _ := s.GetIspSubProfiles()
	matched := ResolveIspSubProfile(profiles, asn)

	headers := map[string]string{
		"Profile-Update-Interval": effectiveInterval,
		"Accept-CH":               "Sec-CH-UA-Model, Sec-CH-UA-Platform, Sec-CH-UA-Platform-Version",
	}
	if matched != nil {
		headers["X-Mikrozia-ISP-Profile"] = matched.Name
	}

	features := make([]string, 0, 6)
	if settings.IspHealthSortEnabled {
		features = append(features, "ISP Health + Diversity-Aware Fallback")
	}
	if settings.AutoQuarantine {
		features = append(features, "Auto-Quarantine Blocked")
	}
	if settings.SubHideOfflineNodes {
		features = append(features, "Auto-Hide Offline Nodes")
	}
	if settings.SubBestBadge {
		features = append(features, "⭐ Best Inbound Badge")
	}
	if settings.SubJsonAutoBalancer {
		features = append(features, "🛡️ Auto Smart JSON Balancer")
	}
	if settings.SubProbeEnable {
		features = append(features, "Mikrozia Probe 204")
	}

	// Build preview of exact injected JSON / Base64 extra / Clash hints when a profile matches.
	var injectedJson, injectedLinkExtra, injectedClash string
	if matched != nil {
		previewDoc := map[string]any{}
		if matched.FragmentEnabled || matched.NoiseEnabled {
			frag := map[string]any{"domainStrategy": "UseIP"}
			if matched.FragmentEnabled {
				frag["fragment"] = map[string]any{
					"packets":  matched.FragmentPackets,
					"length":   matched.FragmentLength,
					"interval": matched.FragmentInterval,
				}
			}
			if matched.NoiseEnabled {
				frag["noises"] = []any{
					map[string]any{
						"type":   matched.NoiseType,
						"packet": matched.NoisePacket,
						"delay":  matched.NoiseDelay,
					},
				}
			}
			previewDoc["dialerProxy"] = "fragment"
			previewDoc["fragmentOutbound"] = map[string]any{
				"tag":      "fragment",
				"protocol": "freedom",
				"settings": frag,
			}
		}
		if matched.XmuxEnabled {
			xmux := map[string]any{}
			if matched.XmuxMaxConc != "" {
				xmux["maxConcurrency"] = matched.XmuxMaxConc
			}
			if matched.XmuxCMaxReuse != "" {
				xmux["cMaxReuseTimes"] = matched.XmuxCMaxReuse
			}
			if matched.XmuxHMaxReq != "" {
				xmux["hMaxRequestTimes"] = matched.XmuxHMaxReq
			}
			previewDoc["xhttpXmux"] = xmux
			if rawExtra, err := json.Marshal(map[string]any{"xmux": xmux}); err == nil {
				injectedLinkExtra = "?extra=" + string(rawExtra)
			}
			injectedClash = "client-fingerprint: chrome\nsmux:\n  enabled: true\n  protocol: h2mux\n  max-connections: 4\n  min-streams: 4"
		} else {
			injectedClash = "client-fingerprint: chrome"
		}
		if strings.TrimSpace(matched.FinalMaskJSON) != "" {
			var fm map[string]any
			if err := json.Unmarshal([]byte(matched.FinalMaskJSON), &fm); err == nil {
				previewDoc["finalmask"] = fm
			}
		}
		if b, err := json.MarshalIndent(previewDoc, "", "  "); err == nil {
			injectedJson = string(b)
		}
	}

	// Count currently offline remote nodes if Auto-Hide Offline Nodes is enabled.
	if settings.SubHideOfflineNodes {
		if db := database.GetDB(); db != nil {
			var offlineCount int64
			_ = db.Model(&model.Node{}).Where("enable = ? AND status != ?", true, "online").Count(&offlineCount)
			if offlineCount > 0 {
				features = append(features, fmt.Sprintf("%d offline node(s) hidden", offlineCount))
			}
		}
	}

	return &SubInspectResponse{
		ASN:               asn,
		ISPName:           ispName,
		EffectiveInterval: effectiveInterval,
		NotifyActive:      notifyActive,
		Degraded:          degraded,
		MatchedProfile:    matched,
		ActiveFeatures:    features,
		Headers:           headers,
		InjectedJsonBlock: injectedJson,
		InjectedLinkExtra: injectedLinkExtra,
		InjectedClashHint: injectedClash,
		RankedItems:       preview.Items,
	}, nil
}
