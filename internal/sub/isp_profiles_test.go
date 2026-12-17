package sub

import (
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/web/service"
)

func TestResolveIspSubProfilePriority(t *testing.T) {
	profiles := []service.IspSubProfile{
		{ID: "global", ASN: 0, Name: "Global Default", Enabled: true},
		{ID: "mci-disabled", ASN: 197207, Name: "MCI Disabled", Enabled: false},
		{ID: "shatel", ASN: 34369, Name: "Shatel Mobile", Enabled: true},
	}

	if got := service.ResolveIspSubProfile(profiles, 34369); got == nil || got.ID != "shatel" {
		t.Fatalf("ASN 34369 got %+v, want shatel", got)
	}
	// Disabled exact match falls back to enabled global ASN=0 profile.
	if got := service.ResolveIspSubProfile(profiles, 197207); got == nil || got.ID != "global" {
		t.Fatalf("ASN 197207 got %+v, want global fallback", got)
	}
	if got := service.ResolveIspSubProfile(profiles, 99999); got == nil || got.ID != "global" {
		t.Fatalf("unknown ASN got %+v, want global fallback", got)
	}
}

func TestApplyIspProfileToXrayDoc(t *testing.T) {
	doc := map[string]any{
		"remarks": "XHTTP-REALITY",
		"outbounds": []any{
			map[string]any{
				"tag":      "proxy",
				"protocol": "vless",
				"streamSettings": map[string]any{
					"network":       "xhttp",
					"security":      "reality",
					"xhttpSettings": map[string]any{"path": "/api", "mode": "auto"},
				},
			},
			map[string]any{
				"tag":      "direct",
				"protocol": "freedom",
			},
		},
	}

	profile := &service.IspSubProfile{
		ID:               "strict-mobile",
		ASN:              197207,
		Name:             "Strict Mobile",
		Enabled:          true,
		FragmentEnabled:  true,
		FragmentPackets:  "tlshello",
		FragmentLength:   "10-20",
		FragmentInterval: "10-20",
		NoiseEnabled:     true,
		NoiseType:        "rand",
		NoisePacket:      "10-20",
		NoiseDelay:       "10-16",
		XmuxEnabled:      true,
		XmuxMaxConc:      "8-16",
		XmuxCMaxReuse:    "32-64",
		XmuxHMaxReq:      "600-900",
		FinalMaskJSON:    `{"tcp":[{"type":"header-http"}]}`,
	}

	if !ApplyIspProfileToXrayDoc(doc, profile) {
		t.Fatalf("expected ApplyIspProfileToXrayDoc to report modification")
	}

	outbounds := doc["outbounds"].([]any)
	if len(outbounds) != 3 {
		t.Fatalf("outbounds len = %d, want 3 (proxy + direct + fragment)", len(outbounds))
	}

	proxy := outbounds[0].(map[string]any)
	stream := proxy["streamSettings"].(map[string]any)
	sockopt := stream["sockopt"].(map[string]any)
	if sockopt["dialerProxy"] != "fragment" {
		t.Fatalf("dialerProxy = %v, want fragment", sockopt["dialerProxy"])
	}
	xmux := stream["xhttpSettings"].(map[string]any)["xmux"].(map[string]any)
	if xmux["maxConcurrency"] != "8-16" || xmux["cMaxReuseTimes"] != "32-64" || xmux["hMaxRequestTimes"] != "600-900" {
		t.Fatalf("unexpected xmux: %+v", xmux)
	}
	if _, ok := stream["finalmask"].(map[string]any); !ok {
		t.Fatalf("expected finalmask to be injected")
	}

	fragOut := outbounds[2].(map[string]any)
	if fragOut["tag"] != "fragment" || fragOut["protocol"] != "freedom" {
		t.Fatalf("unexpected fragment outbound: %+v", fragOut)
	}
	fragSettings := fragOut["settings"].(map[string]any)
	if fragSettings["fragment"].(map[string]any)["packets"] != "tlshello" {
		t.Fatalf("unexpected fragment settings: %+v", fragSettings)
	}
	if len(fragSettings["noises"].([]any)) != 1 {
		t.Fatalf("expected 1 noise entry")
	}
}
