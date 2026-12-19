package sub

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database/model"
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

func TestApplyIspProfileToLinkAndClashAndOfflineNodes(t *testing.T) {
	prof := &service.IspSubProfile{
		ID:            "xhttp-prof",
		ASN:           197207,
		Enabled:       true,
		XmuxEnabled:   true,
		XmuxMaxConc:   "8-16",
		XmuxCMaxReuse: "32-64",
		XmuxHMaxReq:   "600-900",
	}

	raw := "vless://uuid@example.com:8443?type=xhttp&security=reality&path=%2Fapi#XHTTP-Test"
	got := ApplyIspProfileToLink(raw, prof)
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}
	var extra map[string]any
	if err := json.Unmarshal([]byte(u.Query().Get("extra")), &extra); err != nil {
		t.Fatalf("extra json parse failed: %v (raw=%s)", err, got)
	}
	xmux, _ := extra["xmux"].(map[string]any)
	if xmux["maxConcurrency"] != "8-16" || xmux["hMaxRequestTimes"] != "600-900" {
		t.Fatalf("unexpected link xmux: %+v", xmux)
	}
	if u.Fragment != "XHTTP-Test" {
		t.Fatalf("fragment=%q want XHTTP-Test", u.Fragment)
	}

	// Non-XHTTP link should stay untouched.
	tcpLink := "vless://uuid@example.com:443?type=tcp&security=reality#TCP"
	if ApplyIspProfileToLink(tcpLink, prof) != tcpLink {
		t.Fatalf("expected non-xhttp link to remain untouched")
	}

	// Clash proxy gets client-fingerprint, and NEVER injects smux (Xray-core does not support sp.mux.sing-box.arpa).
	clashProxy := map[string]any{
		"name": "XHTTP-1",
		"type": "vless",
		"tls":  true,
	}
	if !ApplyIspProfileToClashProxy(clashProxy, prof) {
		t.Fatalf("expected clash proxy modification")
	}
	if clashProxy["client-fingerprint"] != "chrome" {
		t.Fatalf("client-fingerprint=%v want chrome", clashProxy["client-fingerprint"])
	}
	if _, hasSmux := clashProxy["smux"]; hasSmux {
		t.Fatalf("expected no smux on Xray-backed Clash proxy, got %+v", clashProxy["smux"])
	}

	// Offline node filter drops offline remote node while keeping local fallback.
	n1, n2 := 1, 2
	inbounds := []*model.Inbound{
		{Id: 1, Remark: "Local"},
		{Id: 2, Remark: "Sweden-Offline", NodeID: &n1},
		{Id: 3, Remark: "Germany-Online", NodeID: &n2},
	}
	filtered := FilterOfflineNodeInbounds(inbounds, map[int]bool{1: true})
	if len(filtered) != 2 || filtered[0].Id != 1 || filtered[1].Id != 3 {
		t.Fatalf("filtered ids = %+v, want [1,3]", filtered)
	}
	// Safety guard: never drop ALL inbounds if every inbound is on an offline node.
	allOffline := FilterOfflineNodeInbounds([]*model.Inbound{{Id: 2, NodeID: &n1}}, map[int]bool{1: true})
	if len(allOffline) != 1 {
		t.Fatalf("expected safety guard to keep at least 1 inbound")
	}
}

func TestSplitWSPathEarlyData(t *testing.T) {
	cases := []struct {
		in       string
		wantPath string
		wantED   int
	}{
		{"/api/v2/stream?ed=2048", "/api/v2/stream", 2048},
		{"/ws?foo=bar&ed=2560", "/ws?foo=bar", 2560},
		{"/ws", "/ws", 0},
		{"/?ed=2048", "/", 2048},
		{"/ws?ed=invalid", "/ws?ed=invalid", 0},
	}
	for _, tc := range cases {
		gotPath, gotED := splitWSPathEarlyData(tc.in)
		if gotPath != tc.wantPath || gotED != tc.wantED {
			t.Fatalf("splitWSPathEarlyData(%q) = (%q, %d), want (%q, %d)", tc.in, gotPath, gotED, tc.wantPath, tc.wantED)
		}
	}
}

func TestSubClash_ExplicitSmuxDisabledAndWSEarlyData(t *testing.T) {
	svc := &SubClashService{}
	proxy := map[string]any{"type": "vless"}
	stream := map[string]any{
		"wsSettings": map[string]any{
			"path": "/api/v2/stream?ed=2048",
			"host": "example.com",
		},
	}
	if !svc.applyTransport(proxy, "ws", stream) {
		t.Fatalf("applyTransport(ws) returned false")
	}
	wsOpts, ok := proxy["ws-opts"].(map[string]any)
	if !ok {
		t.Fatalf("missing ws-opts: %+v", proxy)
	}
	if wsOpts["path"] != "/api/v2/stream" {
		t.Fatalf("ws-opts.path = %v, want /api/v2/stream", wsOpts["path"])
	}
	if wsOpts["max-early-data"] != 2048 {
		t.Fatalf("ws-opts.max-early-data = %v, want 2048", wsOpts["max-early-data"])
	}
	if wsOpts["early-data-header-name"] != "Sec-WebSocket-Protocol" {
		t.Fatalf("ws-opts.early-data-header-name = %v, want Sec-WebSocket-Protocol", wsOpts["early-data-header-name"])
	}
}
