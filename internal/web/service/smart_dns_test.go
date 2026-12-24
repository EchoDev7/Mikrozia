package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
)

func TestDomainActivityStore_ClassifyIngestAndQuery(t *testing.T) {
	cases := map[string][2]string{
		"rr3---sn-4g5e6ns7.googlevideo.com":            {"YouTube", "video"},
		"youtubei.googleapis.com":                      {"YouTube", "video"},
		"yt3.ggpht.com":                                {"YouTube", "video"},
		"com-starlinkcdn-myip.svc.starlinkcdn.com":     {"Connectivity / IP Check", "probe"},
		"www.googletagmanager.com":                     {"Ads & Trackers", "ads"},
		"scontent.cdninstagram.com":                    {"Instagram", "social"},
		"instagram-p42-shv-01-fra3.fbcdn.net":          {"Instagram", "social"},
		"whatsapp-cdn-shv-01-fra3.fbcdn.net":           {"WhatsApp", "messaging"},
		"whatsapp-chatd-edge-shv-02-lga3.facebook.com": {"WhatsApp", "messaging"},
		"grok.com":                       {"Grok (xAI)", "ai"},
		"api.telegram.org":               {"Telegram", "messaging"},
		"aloha.viber.com":                {"Viber", "messaging"},
		"web.bale.ai":                    {"Bale", "messaging"},
		"api.samsungcloud.com":           {"Samsung Cloud", "system"},
		"inappcheck.itunes.apple.com":    {"Apple App Store", "system"},
		"ocsp2.apple.com":                {"Apple SSL / OCSP", "system"},
		"mobilemaps.googleapis.com":      {"Google Maps", "web"},
		"mtalk.google.com":               {"Google Push / FCM", "system"},
		"app-measurement.com":            {"Ads & Trackers", "ads"},
		"gs2.ww.prod.dl.playstation.net": {"PlayStation", "gaming"},
		"chatgpt.com":                    {"ChatGPT / OpenAI", "ai"},
		"unknown-blog.example.org":       {"example.org", "other"},
	}
	for dom, want := range cases {
		gotApp, gotCat := ClassifyDomainApp(dom)
		if gotApp != want[0] || gotCat != want[1] {
			t.Fatalf("ClassifyDomainApp(%q) = (%q, %q), want (%q, %q)", dom, gotApp, gotCat, want[0], want[1])
		}
	}

	store := NewDomainActivityStore()
	// Seed Layer-1 Smart DNS IP -> Domain answer cache for a Meta IP and a Cloudflare X/Twitter IP.
	store.LearnIPDomain("157.240.241.61", "i.instagram.com")
	store.LearnIPDomain("172.66.0.227", "x.com")

	// Unlearned generic Meta/Cloudflare IPs must NOT invent synthetic "meta.com" / "cloudflare.com".
	if d, _, _ := store.resolveRawIPHost("157.240.99.99"); d != "" {
		t.Fatalf("unlearned Meta IP should not synthesize fake domain, got %q", d)
	}
	if d, a, _ := store.resolveRawIPHost("172.66.0.227"); d != "x.com" || a != "X (Twitter)" {
		t.Fatalf("learned Cloudflare IP for X = (%q, %q), want (x.com, X (Twitter))", d, a)
	}

	today := time.Now().Format("2006/01/02")
	tmpLog := filepath.Join(t.TempDir(), "xray-access.log")
	logContent := strings.Join([]string{
		today + " 00:10:01 from tcp:5.115.10.20:51234 accepted tcp:www.youtube.com:443 [in-443 -> direct] email: Majid",
		today + " 00:10:03 from udp:5.115.10.20:51238 accepted //api.spotify.com:443 [in-443-udp -> direct] email: Majid",
		today + " 00:10:04 from tcp:5.115.10.20:51239 accepted tcp:149.154.167.91:443 [in-443-udp -> direct] email: Majid",
		today + " 00:10:04 from tcp:5.115.10.20:51240 accepted tcp:157.240.241.61:443 [in-443-udp -> direct] email: Majid",
		today + " 00:10:04 from tcp:5.115.10.20:51241 accepted tcp:1.1.1.1:853 [in-443-udp -> direct] email: Majid",
		today + " 00:10:04 from udp:5.115.10.20:51242 accepted udp:1.1.1.1:53 [in-443-udp -> direct] email: Majid",
		today + " 00:10:04 from tcp:5.115.10.20:51243 accepted tcp:one.one.one.one:443 [in-443-udp -> direct] email: Majid",
		today + " 00:10:04 from udp:5.115.10.20:51244 accepted udp:www.google.com:443 [in-443 -> blocked] email: Majid",
		today + " 00:10:05 from tcp:5.115.10.21:51235 accepted tcp:instagram.com:443 [in-443 -> direct] email: Baba",
		today + " 00:10:06 from tcp:5.115.10.20:51236 accepted tcp:192.168.1.1:443 [in-443 -> direct] email: Majid",
	}, "\n") + "\n"
	if err := os.WriteFile(tmpLog, []byte(logContent), 0o600); err != nil {
		t.Fatalf("write mock xray access log: %v", err)
	}
	n := store.IngestXrayAccessLog(tmpLog)
	if n != 5 {
		t.Fatalf("IngestXrayAccessLog = %d, want 5 (private IP 192.168.1.1 skipped; Telegram CIDR + learned Instagram IP resolved)", n)
	}
	// Re-ingesting without new lines must read 0 new events (offset tracking).
	if n2 := store.IngestXrayAccessLog(tmpLog); n2 != 0 {
		t.Fatalf("second IngestXrayAccessLog = %d, want 0", n2)
	}

	// Add a blocked DNS hit for Majid.
	store.Record("Majid", "5.115.10.20", "ads.youtube.com", "dns", true, time.Now().Unix())

	all := store.Query(true, "all", 24, 50)
	if len(all.Clients) != 2 || all.TotalEvents != 6 {
		t.Fatalf("unexpected all query: clients=%v total=%d", all.Clients, all.TotalEvents)
	}
	majidOnly := store.Query(true, "Majid", 24, 50)
	if majidOnly.TotalEvents != 5 {
		t.Fatalf("expected 5 events for Majid, got %d", majidOnly.TotalEvents)
	}
	if len(majidOnly.Apps) != 4 || majidOnly.Apps[0].App != "YouTube" || majidOnly.Apps[0].BlockedHits != 1 {
		t.Fatalf("expected YouTube + Spotify + Telegram + Instagram summary with 1 blocked hit for Majid, got %+v", majidOnly.Apps)
	}

	// Verify Steam domains are present in the PC Gaming Launchers preset.
	foundSteam := false
	for _, p := range GetSmartDnsPresets() {
		if p.ID == "gaming" {
			for _, d := range p.Domains {
				if d == "*.steampowered.com" {
					foundSteam = true
					break
				}
			}
		}
	}
	if !foundSteam {
		t.Fatalf("expected *.steampowered.com in gaming Smart DNS preset")
	}
}

func TestSmartDnsSettingsPersistenceAndAntiOpenResolverDefault(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "smart_dns.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	svc := &SmartDnsService{ctrlPort: smartDnsDefaultCtrlPort}
	def := svc.GetSettings()
	if def.Enabled {
		t.Fatalf("Smart DNS must be disabled by default (0 MB RAM when OFF)")
	}
	if !def.OptimisticCache || def.CacheSizeMb != 4 {
		t.Fatalf("unexpected cache defaults: %+v", def)
	}
	if len(def.AllowedClients) == 0 {
		t.Fatalf("AllowedClients must default to private/loopback ranges to prevent Open DNS Resolver")
	}

	// Saving with empty AllowedClients must fail-safe back to private/loopback defaults.
	saved, err := svc.SaveSettings(SmartDnsSettings{
		Enabled:                false,
		DnsPort:                5354,
		CacheSizeMb:            8,
		OptimisticCache:        true,
		UpstreamMode:           "parallel",
		AllowedClients:         []string{},
		ActivityMonitorEnabled: true,
	})
	if err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	if saved.DnsPort != 5354 || saved.CacheSizeMb != 8 || len(saved.AllowedClients) == 0 || !saved.ActivityMonitorEnabled {
		t.Fatalf("unexpected saved settings: %+v", saved)
	}
	reloaded := svc.GetSettings()
	if reloaded.DnsPort != 5354 || reloaded.UpstreamMode != "parallel" || !reloaded.ActivityMonitorEnabled {
		t.Fatalf("reloaded settings mismatch: %+v", reloaded)
	}
}

func TestWriteInitialSmartDnsConfig_DisablesDHCPAndEnforcesACL(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	st := DefaultSmartDnsSettings()
	if err := writeInitialSmartDnsConfig(cfgPath, 3153, "super-secret-token-123", st); err != nil {
		t.Fatalf("writeInitialSmartDnsConfig: %v", err)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	text := string(raw)
	for _, mustContain := range []string{
		"address: 127.0.0.1:3153",
		"cache_optimistic: true",
		"file_enabled: false",
		"size_memory: 10000",
		"dhcp:\n  enabled: false",
		"127.0.0.1",
		"192.168.0.0/16",
	} {
		if !strings.Contains(text, mustContain) {
			t.Fatalf("generated config.yaml missing %q", mustContain)
		}
	}
}

func TestSyncXrayDns_SetsAndRestoresFreedomUseIP(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "smart_dns_xray.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	ss := SettingService{}
	initialTpl := `{"dns":{"servers":["1.1.1.1"]},"outbounds":[{"tag":"direct","protocol":"freedom","settings":{}}]}`
	if err := ss.saveSetting("xrayTemplateConfig", initialTpl); err != nil {
		t.Fatalf("seed xrayTemplateConfig: %v", err)
	}

	svc := &SmartDnsService{ctrlPort: smartDnsDefaultCtrlPort}
	if err := svc.syncXrayDns(true, 5353); err != nil {
		t.Fatalf("syncXrayDns(true): %v", err)
	}
	got, err := ss.GetXrayConfigTemplate()
	if err != nil {
		t.Fatalf("GetXrayConfigTemplate: %v", err)
	}
	if !strings.Contains(got, `"tcp+local://127.0.0.1:5353"`) || !strings.Contains(got, `"localhost"`) || !strings.Contains(got, `"domainStrategy": "UseIPv4"`) {
		t.Fatalf("expected tcp+local://127.0.0.1:5353 DNS, localhost fallback, and freedom domainStrategy UseIPv4, got:\n%s", got)
	}

	if err := svc.syncXrayDns(false, 5353); err != nil {
		t.Fatalf("syncXrayDns(false): %v", err)
	}
	restored, err := ss.GetXrayConfigTemplate()
	if err != nil {
		t.Fatalf("GetXrayConfigTemplate(restored): %v", err)
	}
	if !strings.Contains(restored, `"1.1.1.1"`) || strings.Contains(restored, `"domainStrategy": "UseIPv4"`) {
		t.Fatalf("expected original DNS and freedom settings restored, got:\n%s", restored)
	}
}

func TestDomainActivityStore_RemoteNodeNoDuplicateOnRepeatedPull(t *testing.T) {
	store := NewDomainActivityStore()
	now := time.Now().Unix()
	batch := []DomainActivityEvent{
		{Timestamp: now - 30, ClientEmail: "Majid", ClientIP: "46.164.104.240", Domain: "www.youtube.com", Source: "vpn"},
		{Timestamp: now - 20, ClientEmail: "Majid", ClientIP: "46.164.104.240", Domain: "telegram.org", Source: "vpn"},
		{Timestamp: now - 10, ClientEmail: "Majid", ClientIP: "46.164.104.240", Domain: "api.whatsapp.net", Source: "vpn"},
	}
	// Simulate 5 repeated Master polls of the same remote node snapshot.
	for i := 0; i < 5; i++ {
		for _, ev := range batch {
			store.RecordWithNode(ev.ClientEmail, ev.ClientIP, ev.Domain, ev.Source, "se-stockholm-1", ev.Blocked, ev.Timestamp)
		}
	}
	res, nodeCounts := store.QueryWithDetails(true, "Majid", 24, 100, nil)
	if res.TotalEvents != 3 {
		t.Fatalf("expected 3 deduplicated remote events after 5 polls, got %d", res.TotalEvents)
	}
	if nodeCounts["se-stockholm-1"] != 3 {
		t.Fatalf("expected se-stockholm-1 nodeCount=3, got %d", nodeCounts["se-stockholm-1"])
	}
	// Verify chronological descending sort in recent[] even when mixed with newer/older local events.
	store.Record("Majid", "46.164.104.240", "x.com", "vpn", false, now-25)
	store.Record("Majid", "46.164.104.240", "github.com", "vpn", false, now-5)
	res2, _ := store.QueryWithDetails(true, "Majid", 24, 100, nil)
	for i := 1; i < len(res2.Recent); i++ {
		if res2.Recent[i-1].Timestamp < res2.Recent[i].Timestamp {
			t.Fatalf("recent[] not sorted descending at index %d: %d < %d", i, res2.Recent[i-1].Timestamp, res2.Recent[i].Timestamp)
		}
	}
}
