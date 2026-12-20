package insight

import (
	"testing"
	"time"
)

func TestResolver_BuiltinIranianISPs(t *testing.T) {
	r := NewResolver()

	cases := []struct {
		ip       string
		wantASN  int
		wantLine string
	}{
		{"5.115.10.20", 197207, "mobile"},   // MCI
		{"5.122.44.88", 44244, "mobile"},    // IranCell
		{"2.180.12.34", 58224, "fixed"},     // TCI
		{"94.182.10.5", 31549, "fixed"},     // Shatel
		{"46.225.10.2", 43754, "fixed"},     // Asiatech
		{"13.49.5.18", 16509, "datacenter"}, // AWS Stockholm
		{"172.16.10.2", 0, "private"},       // Container private IP
	}
	for _, tc := range cases {
		got := r.Lookup(tc.ip)
		if got.ASN != tc.wantASN || got.LineType != tc.wantLine {
			t.Errorf("Lookup(%q) = (ASN=%d, LineType=%q, Name=%q), want (ASN=%d, LineType=%q)",
				tc.ip, got.ASN, got.LineType, got.Name, tc.wantASN, tc.wantLine)
		}
	}
}

func TestComputeScore(t *testing.T) {
	// Insufficient samples (<3)
	ins := ComputeScore(MetricsInput{Samples: 2, HealthySamples: 2})
	if ins.Status != StatusInsufficient {
		t.Fatalf("expected insufficient for 2 samples, got %s", ins.Status)
	}

	// Healthy path
	ok := ComputeScore(MetricsInput{Samples: 20, HealthySamples: 19, UnrepliedSamples: 0, EarlyDropSamples: 1})
	if ok.Status != StatusHealthy || ok.Score < 90 {
		t.Fatalf("expected healthy >=90, got %+v", ok)
	}

	// Blocked UDP/TCP path (high unreplied + switch-away)
	bad := ComputeScore(MetricsInput{Samples: 20, HealthySamples: 2, UnrepliedSamples: 15, EarlyDropSamples: 3, SwitchAwayCount: 8})
	if bad.Status != StatusBlocked || bad.Score >= 45 {
		t.Fatalf("expected blocked <45, got %+v", bad)
	}
}

func TestSwitchAwayTracker(t *testing.T) {
	tr := NewSwitchAwayTracker(30 * time.Second)
	t0 := time.Date(2026, 12, 7, 21, 0, 0, 0, time.UTC)
	mci := knownASNs[197207]

	if ev := tr.Observe("user1", 1, 443, mci, t0); ev != nil {
		t.Fatalf("expected nil on first observation, got %+v", ev)
	}
	// User switches from inbound 1 -> inbound 5 within 12 seconds.
	ev := tr.Observe("user1", 5, 8443, mci, t0.Add(12*time.Second))
	if ev == nil || ev.AbandonedInboundID != 1 || ev.NewInboundID != 5 || ev.ISP.ASN != 197207 {
		t.Fatalf("expected switch-away from 1->5 on MCI, got %+v", ev)
	}
	// Switching after window (>30s) should NOT count as switch-away.
	if ev2 := tr.Observe("user1", 7, 2083, mci, t0.Add(2*time.Minute)); ev2 != nil {
		t.Fatalf("expected nil after window expiry, got %+v", ev2)
	}
}

func TestCanonicalISP_Pishgaman49100(t *testing.T) {
	info, ok := CanonicalISP(49100)
	if !ok {
		t.Fatalf("expected CanonicalISP(49100) to match Pishgaman")
	}
	if info.Name != "Pishgaman" || info.Country != "IR" || info.LineType != "fixed" {
		t.Fatalf("unexpected CanonicalISP(49100): %+v", info)
	}
	if _, ok := CanonicalISP(0); ok {
		t.Fatalf("expected CanonicalISP(0) to return false")
	}
}

func TestBuildGeoInfo_IranProvinces(t *testing.T) {
	info, ok := buildGeoInfo("188.122.98.0/24", "ir", "Tehran Province", "Tehran")
	if !ok {
		t.Fatalf("expected buildGeoInfo to succeed")
	}
	if info.Country != "IR" || info.Province != "Tehran" || info.ProvinceFa != "تهران" {
		t.Fatalf("unexpected GeoInfo: %+v", info)
	}
	infoQom, ok := buildGeoInfo("37.148.77.0/24", "IR", "Qom Province", "Qom")
	if !ok || infoQom.Province != "Qom" || infoQom.ProvinceFa != "قم" {
		t.Fatalf("unexpected Qom GeoInfo: ok=%v info=%+v", ok, infoQom)
	}
	// Falls back to city when region is empty.
	info2, ok := buildGeoInfo("5.115.10.0/24", "IR", "", "Isfahan")
	if !ok || info2.Province != "Isfahan" || info2.ProvinceFa != "اصفهان" {
		t.Fatalf("unexpected fallback GeoInfo: ok=%v info=%+v", ok, info2)
	}
	if _, ok := buildGeoInfo("1.1.1.0/24", "US", "", ""); ok {
		t.Fatalf("expected empty region and city to return false")
	}
}

func TestCleanISPNameAndEffectiveRankScore(t *testing.T) {
	if got := CleanISPName("COGENT-174 - Cogent Communications, LLC"); got != "Cogent Communications" {
		t.Fatalf("CleanISPName(COGENT) = %q", got)
	}
	if got := CleanISPName("awasr Awaser Oman LLC"); got != "Awaser Oman" {
		t.Fatalf("CleanISPName(awasr) = %q", got)
	}
	if got := CleanISPName("YOTTASRC YottaSrc"); got != "YottaSrc" {
		t.Fatalf("CleanISPName(YOTTASRC) = %q", got)
	}
	if got := CleanISPName("AS-SHATELMOBILE Aria Shatel PJSC"); got != "Aria Shatel" {
		t.Fatalf("CleanISPName(AS-SHATELMOBILE) = %q", got)
	}
	if got := CleanISPName("IR-THR-PTE Pishgaman Toseeh Private Joint Stock Company"); got != "Pishgaman Toseeh" {
		t.Fatalf("CleanISPName(IR-THR-PTE) = %q", got)
	}
	// Multi-device per-account app attribution: Device 1 on MCI (Happ) and
	// Device 2 on Shatel (V2Box) keep separate apps even after mobile CGNAT IP rotation.
	es := NewEventStore()
	if app := es.RecordClientApp("user1", "5.112.1.2", "Happ/2.4 (iOS)"); app != "Happ" {
		t.Fatalf("RecordClientApp(MCI) = %q, want Happ", app)
	}
	if app := es.RecordClientApp("user1", "94.182.10.5", "V2Box/5.16 (iOS)"); app != "V2Box" {
		t.Fatalf("RecordClientApp(Shatel) = %q, want V2Box", app)
	}
	// Device 1 rotates IP within MCI (AS197207) -> still resolves to Happ!
	if got := es.LookupClientAppForUser("USER1", "5.115.99.88"); got != "Happ" {
		t.Fatalf("LookupClientAppForUser(MCI rotated IP) = %q, want Happ", got)
	}
	// Device 2 rotates IP within Shatel (AS31549) -> still resolves to V2Box!
	if got := es.LookupClientAppForUser("USER1", "94.183.44.12"); got != "V2Box" {
		t.Fatalf("LookupClientAppForUser(Shatel rotated IP) = %q, want V2Box", got)
	}
	// Proven 3000-sample 89% path must outrank a 4-sample 96% path.
	proven := EffectiveRankScore(89, 3000)
	tiny := EffectiveRankScore(96, 4)
	if proven <= tiny {
		t.Fatalf("expected proven (%.2f) > tiny (%.2f)", proven, tiny)
	}
}

func TestAppBulkProbeAndSubBypassAndProvinceNorm(t *testing.T) {
	// 1. App bulk ping test (>=3 distinct inbounds within 10s) must NOT emit Switch-Away.
	tr := NewSwitchAwayTracker(35 * time.Second)
	t0 := time.Date(2026, 12, 13, 18, 0, 0, 0, time.UTC)
	mci := knownASNs[197207]
	_ = tr.Observe("ip:1.2.3.4", 1, 443, mci, t0)
	_ = tr.Observe("ip:1.2.3.4", 2, 2083, mci, t0.Add(2*time.Second))
	if ev := tr.Observe("ip:1.2.3.4", 3, 2087, mci, t0.Add(4*time.Second)); ev != nil {
		t.Fatalf("expected app bulk probe (>=3 inbounds in 10s) to suppress Switch-Away, got %+v", ev)
	}

	// 2. Sub-Bypass detects skipping #1 offered inbound within 5m.
	st := NewEventStore()
	st.ObserveSubTopOffer("5.115.10.20", 0, 10, 443, "hysteria", mci, t0)
	bp := st.CheckSubBypass("5.115.10.20", 0, 11, t0.Add(60*time.Second))
	if bp == nil || bp.BypassedInboundID != 10 {
		t.Fatalf("expected SubBypassEvent for inbound 10, got %+v", bp)
	}
	// Second check must be consumed (nil).
	if bp2 := st.CheckSubBypass("5.115.10.20", 0, 12, t0.Add(90*time.Second)); bp2 != nil {
		t.Fatalf("expected consumed SubBypass offer to return nil, got %+v", bp2)
	}

	// 3. Diacritic province normalization collapses Ostān-e Tehrān -> Tehran / تهران.
	if got := NormalizeProvince("Ostān-e Tehrān"); got != "Tehran" {
		t.Fatalf("NormalizeProvince(Ostān-e Tehrān) = %q, want Tehran", got)
	}
	if got := IranProvinceFa("Ostān-e Tehrān"); got != "تهران" {
		t.Fatalf("IranProvinceFa(Ostān-e Tehrān) = %q, want تهران", got)
	}
	if info, ok := CanonicalISP(34369); !ok || info.Name != "Shatel Mobile" {
		t.Fatalf("expected CanonicalISP(34369) Shatel Mobile, got ok=%v info=%+v", ok, info)
	}
	if info, ok := CanonicalISP(213535); !ok || info.LineType != "datacenter" {
		t.Fatalf("expected CanonicalISP(213535) datacenter, got ok=%v info=%+v", ok, info)
	}

	// 4. Concurrent multi-inbound client (V2Box/Happ active on 2 inbounds in same tick)
	// must NOT emit Switch-Away ping-pong.
	tr2 := NewSwitchAwayTracker(35 * time.Second)
	_ = tr2.ObserveWithActive("ip:5.106.1.1", 9, 2096, mci, t0, map[int]bool{9: true})
	concurrent := map[int]bool{9: true, 12: true}
	if ev := tr2.ObserveWithActive("ip:5.106.1.1", 12, 8443, mci, t0.Add(30*time.Second), concurrent); ev != nil {
		t.Fatalf("expected concurrent multi-inbound active set to suppress Switch-Away, got %+v", ev)
	}
	if ev := tr2.ObserveWithActive("ip:5.106.1.1", 9, 2096, mci, t0.Add(30*time.Second), concurrent); ev != nil {
		t.Fatalf("expected same-tick return to inbound 9 to suppress Switch-Away, got %+v", ev)
	}
	// True abandonment (only inbound 12 active now, inbound 9 gone) SHOULD emit Switch-Away.
	if ev := tr2.ObserveWithActive("ip:5.106.1.1", 12, 8443, mci, t0.Add(45*time.Second), map[int]bool{12: true}); ev == nil || ev.AbandonedInboundID != 9 || ev.NewInboundID != 12 {
		t.Fatalf("expected genuine single-inbound Switch-Away 9->12, got %+v", ev)
	}
}

func TestSharedIPIsolationDeviceDetectionAndFullClear(t *testing.T) {
	es := NewEventStore()
	sharedIP := "37.202.129.117"

	// User A (som) uses V2Box on iPhone on shared Wi-Fi/CGNAT IP.
	es.RecordClientApp("som", sharedIP, "V2Box/5.16 (iOS)")
	// User B (Baba) has never used V2Box on that IP — must NOT inherit som's V2Box!
	if got := es.LookupClientAppForUser("Baba", sharedIP); got != "" {
		t.Fatalf("shared IP bled app %q onto Baba; want empty string", got)
	}
	// Once Baba fetches sub with v2rayNG on Samsung Android (no X-HWID), both
	// users keep independent apps on the exact same IP!
	es.RecordClientDevice("Baba", sharedIP, "v2rayNG/1.9.10 (Linux; Android 14; SM-S918B)", "", "", "")
	if got := es.LookupClientAppForUser("Baba", sharedIP); got != "v2rayNG" {
		t.Fatalf("LookupClientAppForUser(Baba, sharedIP) = %q, want v2rayNG", got)
	}
	if got := es.LookupClientAppForUser("som", sharedIP); got != "V2Box" {
		t.Fatalf("LookupClientAppForUser(som, sharedIP) = %q, want V2Box", got)
	}
	devs := es.LookupClientDevices("Baba")
	if len(devs) != 1 || devs[0].App != "v2rayNG" || devs[0].DeviceOs != "Android" || devs[0].OsVersion != "14" || devs[0].DeviceModel != "Samsung SM-S918B" {
		t.Fatalf("unexpected Baba devices: %+v", devs)
	}
	if got := HumanizeDeviceModel("iPhone13,4"); got != "iPhone 12 Pro Max" {
		t.Fatalf("HumanizeDeviceModel(iPhone13,4) = %q", got)
	}

	// Full clear (inboundId=0) must wipe ALL in-memory app/device caches too.
	es.Clear(0)
	if got := es.LookupClientAppForUser("som", sharedIP); got != "" {
		t.Fatalf("after Clear(0), som app = %q, want empty", got)
	}
	if got := es.LookupClientDevices("Baba"); len(got) != 0 {
		t.Fatalf("after Clear(0), Baba devices = %+v, want empty", got)
	}

	// ComputeScore must cap at 99 whenever any drops exist, reserving 100 for 0-drop paths.
	withDrops := ComputeScore(MetricsInput{
		Samples:          809,
		HealthySamples:   805,
		EarlyDropSamples: 4,
	})
	if withDrops.Score != 99 {
		t.Fatalf("ComputeScore(4 early drops / 809) = %d, want 99", withDrops.Score)
	}
	perfect := ComputeScore(MetricsInput{
		Samples:        660,
		HealthySamples: 660,
	})
	if perfect.Score != 100 {
		t.Fatalf("ComputeScore(660/660 clean) = %d, want 100", perfect.Score)
	}

	// SwitchAwayTracker.Reset() clears tracked state.
	tr := NewSwitchAwayTracker(35 * time.Second)
	t0 := time.Date(2026, 12, 16, 21, 0, 0, 0, time.UTC)
	mci := knownASNs[197207]
	_ = tr.Observe("ip:1.2.3.4", 1, 443, mci, t0)
	tr.Reset()
	if ev := tr.Observe("ip:1.2.3.4", 2, 2083, mci, t0.Add(5*time.Second)); ev != nil {
		t.Fatalf("expected nil after SwitchAwayTracker.Reset(), got %+v", ev)
	}

	// Cross-ASN fallback guard: if Majid's iPhone/Hiddify is bound to MCI (AS197207),
	// it must NOT bleed onto Majid's MacBook on Shatel (AS31549) before MacBook refreshes.
	es2 := NewEventStore()
	es2.RecordClientApp("Majid", "5.112.1.2", "HiddifyNext/2.5 (iOS)")
	if got := es2.LookupClientAppForUser("Majid", "94.182.10.5"); got != "" {
		t.Fatalf("cross-ASN fallback bled %q from MCI onto Shatel; want empty", got)
	}
	// Same carrier (MCI rotated IP) still resolves to Hiddify.
	if got := es2.LookupClientAppForUser("Majid", "5.115.99.88"); got != "Hiddify" {
		t.Fatalf("same-ASN MCI rotated IP = %q, want Hiddify", got)
	}
	// Once MacBook refreshes on Shatel with Happ, both carriers stay cleanly separated.
	es2.RecordClientApp("Majid", "94.182.10.5", "Happ/6.4.0/macos")
	if got := es2.LookupClientAppForUser("Majid", "94.183.44.12"); got != "Happ" {
		t.Fatalf("Shatel rotated IP = %q, want Happ", got)
	}
	if got := es2.LookupClientAppForUser("Majid", "5.115.99.88"); got != "Hiddify" {
		t.Fatalf("MCI rotated IP after Shatel refresh = %q, want Hiddify", got)
	}
}

func TestLatencyRankingAndDiversityFallback(t *testing.T) {
	// Closer node (100ms) beats farther node (300ms) on equal score/samples.
	eu := EffectiveRankWithLatency(100, 200, 100)
	us := EffectiveRankWithLatency(100, 200, 300)
	if eu <= us {
		t.Fatalf("expected closer node (%.2f) > farther node (%.2f)", eu, us)
	}
	// Genuine health advantage still beats latency.
	healthyFar := EffectiveRankWithLatency(98, 200, 300)
	degradedNear := EffectiveRankWithLatency(82, 200, 50)
	if healthyFar <= degradedNear {
		t.Fatalf("expected healthy far node (%.2f) > degraded near node (%.2f)", healthyFar, degradedNear)
	}

	// Diversity-Aware Fallback: if #1 and #2 are both (Node 1, UDP), promote the
	// first healthy (Node 0, TCP) candidate to #2 while keeping #1 untouched.
	type cand struct {
		id       int
		node     int
		netProto string
		score    int
	}
	list := []cand{
		{id: 1, node: 1, netProto: "udp", score: 100},
		{id: 2, node: 1, netProto: "udp", score: 99},
		{id: 3, node: 0, netProto: "tcp", score: 50}, // unhealthy, must be skipped
		{id: 4, node: 0, netProto: "tcp", score: 97}, // healthy diff node + diff transport -> promoted!
	}
	ApplyDiversityFallback(
		list,
		func(c cand) int { return c.score },
		func(c cand) int { return c.node },
		func(c cand) string { return c.netProto },
	)
	if list[0].id != 1 || list[1].id != 4 || list[2].id != 2 || list[3].id != 3 {
		t.Fatalf("unexpected DiversityFallback order: %+v", list)
	}
}

func TestEffectiveRankFair_EliminatesProtocolSampleInflation(t *testing.T) {
	// Live Shatel Mobile scenario:
	// - Hysteria2: 2.75 GB, 100% pass (2538/2539), 0 early drops, 1 switch-away
	// - AmneziaWG: 103 MB, 98.8% pass (16749/16945), 185 early drops, 4 switch-aways
	hy2Score := ComputeScore(MetricsInput{
		Samples:          2539,
		HealthySamples:   2538,
		UnrepliedSamples: 1,
		EarlyDropSamples: 0,
		SwitchAwayCount:  1,
	})
	awgScore := ComputeScore(MetricsInput{
		Samples:          16945,
		HealthySamples:   16749,
		UnrepliedSamples: 11,
		EarlyDropSamples: 185,
		SwitchAwayCount:  4,
	})
	hy2Rank := EffectiveRankFair(hy2Score.ExactScore, 2539, int64(2.75*1024*1024*1024), 0)
	awgRank := EffectiveRankFair(awgScore.ExactScore, 16945, int64(103*1024*1024), 0)
	if hy2Rank <= awgRank {
		t.Fatalf("expected clean 2.75GB Hysteria2 (%.3f) to outrank 103MB AmneziaWG (%.3f)", hy2Rank, awgRank)
	}

	// Small-sample protection still prevents 10-sample 100/100 from beating 2500-sample 99/100.
	tinyRank := EffectiveRankFair(100.0, 10, 1024*1024, 0)
	if tinyRank >= hy2Rank {
		t.Fatalf("expected proven Hysteria2 (%.3f) to outrank 10-sample path (%.3f)", hy2Rank, tinyRank)
	}

	// Probe-only / low-byte damping (live TCI scenario):
	// 311 automated app pings totaling 240 KB (790 B/sample) at 100/100 must NOT
	// beat a 30,420-sample / 1.29 GB production path at 99.27/100.
	probeRank := EffectiveRankFair(100.0, 311, 245632, 0)
	prodRank := EffectiveRankFair(99.27, 30420, 1385126952, 0)
	if probeRank >= prodRank {
		t.Fatalf("expected 1.29GB production path (%.3f) to outrank 240KB probe-only path (%.3f)", prodRank, probeRank)
	}

	// Zero-byte path at 100/100 must NOT beat a proven multi-MB path at 99/100.
	zeroByteRank := EffectiveRankFair(100.0, 40, 0, 0)
	if zeroByteRank >= prodRank {
		t.Fatalf("expected proven path (%.3f) to outrank zero-byte path (%.3f)", prodRank, zeroByteRank)
	}
}

func TestCGNATAndDatacenterClassification(t *testing.T) {
	r := NewResolver()
	for _, ip := range []string{"100.64.0.1", "100.100.50.10", "100.127.255.254"} {
		info := r.Lookup(ip)
		if info.LineType != "private" {
			t.Fatalf("Lookup(%s).LineType = %q, want private (RFC 6598 CGNAT)", ip, info.LineType)
		}
	}
	// 100.150.1.2 is outside 100.64.0.0/10 (public T-Mobile USA block), must NOT be private.
	if info := r.Lookup("100.150.1.2"); info.LineType == "private" {
		t.Fatalf("Lookup(100.150.1.2).LineType = private, expected non-private")
	}

	for _, desc := range []string{
		"VPS Dedicated",
		"DMZHOST TECHOFF SRV LIMITED",
		"ExpressHost Ltd",
		"HostRoyale",
		"SELECTEL-MSK JSC Selectel",
		"Hurricane Electric LLC",
		"Sharktech",
		"M247 Europe SRL",
		"MEVSPACE sp. z o.o.",
		"Latitude.sh Ltda",
		"QWARTA",
		"GSL Networks Pty LTD",
	} {
		if got := GuessLineType(desc); got != "datacenter" {
			t.Fatalf("GuessLineType(%q) = %q, want datacenter", desc, got)
		}
	}
}
