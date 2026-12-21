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
		"rr3---sn-4g5e6ns7.googlevideo.com": {"YouTube", "video"},
		"yt3.ggpht.com":                     {"YouTube", "video"},
		"scontent.cdninstagram.com":         {"Instagram", "social"},
		"api.telegram.org":                  {"Telegram", "messaging"},
		"aloha.viber.com":                   {"Viber", "messaging"},
		"web.bale.ai":                       {"Bale", "messaging"},
		"api.samsungcloud.com":              {"Samsung", "system"},
		"app-measurement.com":               {"Ads & Trackers", "ads"},
		"gs2.ww.prod.dl.playstation.net":    {"PlayStation", "gaming"},
		"chatgpt.com":                       {"ChatGPT / OpenAI", "ai"},
		"unknown-blog.example.org":          {"example.org", "other"},
	}
	for dom, want := range cases {
		gotApp, gotCat := ClassifyDomainApp(dom)
		if gotApp != want[0] || gotCat != want[1] {
			t.Fatalf("ClassifyDomainApp(%q) = (%q, %q), want (%q, %q)", dom, gotApp, gotCat, want[0], want[1])
		}
	}

	store := NewDomainActivityStore()
	tmpLog := filepath.Join(t.TempDir(), "xray-access.log")
	logContent := strings.Join([]string{
		"2026/12/21 00:10:01 from tcp:5.115.10.20:51234 accepted tcp:www.youtube.com:443 [in-443 -> direct] email: Majid",
		"2026/12/21 00:10:03 from udp:5.115.10.20:51238 accepted //api.spotify.com:443 [in-443-udp -> direct] email: Majid",
		"2026/12/21 00:10:05 from tcp:5.115.10.21:51235 accepted tcp:instagram.com:443 [in-443 -> direct] email: Baba",
		"2026/12/21 00:10:06 from tcp:5.115.10.20:51236 accepted tcp:1.1.1.1:443 [in-443 -> direct] email: Majid",
	}, "\n") + "\n"
	if err := os.WriteFile(tmpLog, []byte(logContent), 0o600); err != nil {
		t.Fatalf("write mock xray access log: %v", err)
	}
	n := store.IngestXrayAccessLog(tmpLog)
	if n != 3 {
		t.Fatalf("IngestXrayAccessLog = %d, want 3 (raw IP 1.1.1.1 must be skipped, //domain must be parsed)", n)
	}
	// Re-ingesting without new lines must read 0 new events (offset tracking).
	if n2 := store.IngestXrayAccessLog(tmpLog); n2 != 0 {
		t.Fatalf("second IngestXrayAccessLog = %d, want 0", n2)
	}

	// Add a blocked DNS hit for Majid.
	store.Record("Majid", "5.115.10.20", "ads.youtube.com", "dns", true, time.Now().Unix())

	all := store.Query(true, "all", 24, 50)
	if len(all.Clients) != 2 || all.TotalEvents != 4 {
		t.Fatalf("unexpected all query: clients=%v total=%d", all.Clients, all.TotalEvents)
	}
	majidOnly := store.Query(true, "Majid", 24, 50)
	if majidOnly.TotalEvents != 3 {
		t.Fatalf("expected 3 events for Majid, got %d", majidOnly.TotalEvents)
	}
	if len(majidOnly.Apps) != 2 || majidOnly.Apps[0].App != "YouTube" || majidOnly.Apps[0].BlockedHits != 1 {
		t.Fatalf("expected YouTube + Spotify summary with 1 blocked hit for Majid, got %+v", majidOnly.Apps)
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
		"size_memory: 1000",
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
	if !strings.Contains(got, `"tcp+local://127.0.0.1:5353"`) || !strings.Contains(got, `"localhost"`) || !strings.Contains(got, `"domainStrategy": "UseIP"`) {
		t.Fatalf("expected tcp+local://127.0.0.1:5353 DNS, localhost fallback, and freedom domainStrategy UseIP, got:\n%s", got)
	}

	if err := svc.syncXrayDns(false, 5353); err != nil {
		t.Fatalf("syncXrayDns(false): %v", err)
	}
	restored, err := ss.GetXrayConfigTemplate()
	if err != nil {
		t.Fatalf("GetXrayConfigTemplate(restored): %v", err)
	}
	if !strings.Contains(restored, `"1.1.1.1"`) || strings.Contains(restored, `"domainStrategy": "UseIP"`) {
		t.Fatalf("expected original DNS and freedom settings restored, got:\n%s", restored)
	}
}
