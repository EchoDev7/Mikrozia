package service

import (
	"bufio"
	"io"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	maxDomainActivityEvents = 4000
	domainActivityMaxAge    = 24 * time.Hour
)

// DomainActivityEvent records one visited domain/SNI attributed to a client
// (from RAM-only Xray access log or Smart DNS query log). Stored strictly in
// memory — never written to SQLite/flash on MikroTik routers.
type DomainActivityEvent struct {
	Timestamp   int64  `json:"timestamp"`
	ClientEmail string `json:"clientEmail"`
	ClientIP    string `json:"clientIp,omitempty"`
	Domain      string `json:"domain"`
	App         string `json:"app"`
	Category    string `json:"category"`
	Source      string `json:"source"` // "vpn" or "dns"
	Blocked     bool   `json:"blocked,omitempty"`
}

// DomainAppSummary aggregates visits per normalized application/service.
type DomainAppSummary struct {
	App           string   `json:"app"`
	Category      string   `json:"category"`
	Hits          int      `json:"hits"`
	BlockedHits   int      `json:"blockedHits"`
	UniqueClients int      `json:"uniqueClients"`
	LastSeen      int64    `json:"lastSeen"`
	TopDomains    []string `json:"topDomains"`
}

// DomainHitSummary aggregates visits per domain.
type DomainHitSummary struct {
	Domain   string   `json:"domain"`
	App      string   `json:"app"`
	Category string   `json:"category"`
	Hits     int      `json:"hits"`
	Blocked  bool     `json:"blocked"`
	Clients  []string `json:"clients"`
	LastSeen int64    `json:"lastSeen"`
}

// DomainActivityResponse is returned by GET /panel/api/smart-dns/activity.
type DomainActivityResponse struct {
	Enabled     bool                  `json:"enabled"`
	Hours       int                   `json:"hours"`
	TotalEvents int                   `json:"totalEvents"`
	Clients     []string              `json:"clients"`
	Apps        []DomainAppSummary    `json:"apps"`
	Domains     []DomainHitSummary    `json:"domains"`
	Recent      []DomainActivityEvent `json:"recent"`
}

// DomainActivityStore holds bounded, RAM-only per-client domain/app activity.
type DomainActivityStore struct {
	mu          sync.RWMutex
	events      []DomainActivityEvent
	lastDedup   map[string]int64
	xrayLogPath string
	xrayLogOff  int64
}

var (
	defaultDomainActivityOnce sync.Once
	defaultDomainActivity     *DomainActivityStore
)

// DefaultDomainActivityStore returns the process-wide RAM-only activity store.
func DefaultDomainActivityStore() *DomainActivityStore {
	defaultDomainActivityOnce.Do(func() {
		defaultDomainActivity = NewDomainActivityStore()
	})
	return defaultDomainActivity
}

// NewDomainActivityStore creates an empty RAM-only domain activity store.
func NewDomainActivityStore() *DomainActivityStore {
	return &DomainActivityStore{
		events:    make([]DomainActivityEvent, 0, 256),
		lastDedup: make(map[string]int64, 256),
	}
}

// Clear wipes all in-memory activity events immediately.
func (s *DomainActivityStore) Clear() {
	s.mu.Lock()
	s.events = s.events[:0]
	s.lastDedup = make(map[string]int64, 64)
	s.mu.Unlock()
}

// Record adds a domain/SNI visit into the bounded RAM ring buffer, deduplicating
// identical (client, domain, blocked) bursts within 10 seconds.
func (s *DomainActivityStore) Record(email, clientIP, rawDomain, source string, blocked bool, ts int64) {
	domain := normalizeActivityDomain(rawDomain)
	if domain == "" {
		return
	}
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	email = strings.TrimSpace(email)
	clientIP = strings.TrimSpace(clientIP)
	if email == "" && clientIP == "" {
		return
	}
	if source == "" {
		source = "dns"
	}

	app, cat := ClassifyDomainApp(domain)
	dedupKey := strings.ToLower(email) + "|" + clientIP + "|" + domain + "|" + source
	if blocked {
		dedupKey += "|blk"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if prev, ok := s.lastDedup[dedupKey]; ok && ts-prev >= 0 && ts-prev < 10 {
		return
	}
	s.lastDedup[dedupKey] = ts
	if len(s.lastDedup) > 4096 {
		cutoff := ts - 60
		for k, v := range s.lastDedup {
			if v < cutoff {
				delete(s.lastDedup, k)
			}
		}
	}

	s.events = append(s.events, DomainActivityEvent{
		Timestamp:   ts,
		ClientEmail: email,
		ClientIP:    clientIP,
		Domain:      domain,
		App:         app,
		Category:    cat,
		Source:      source,
		Blocked:     blocked,
	})
	if len(s.events) > maxDomainActivityEvents {
		drop := len(s.events) - maxDomainActivityEvents
		copy(s.events, s.events[drop:])
		s.events = s.events[:maxDomainActivityEvents]
	}
}

// IngestXrayAccessLog incrementally tails Xray's access log file (if present)
// without re-reading already-processed bytes, extracting (email, ip, domain)
// across all Xray protocols (REALITY, Hysteria2, XHTTP, WS, Trojan, VMess, TUIC).
func (s *DomainActivityStore) IngestXrayAccessLog(logPath string) int {
	if strings.TrimSpace(logPath) == "" {
		return 0
	}
	fi, err := os.Stat(logPath)
	if err != nil || fi.IsDir() {
		return 0
	}

	s.mu.Lock()
	offset := s.xrayLogOff
	if s.xrayLogPath != logPath || fi.Size() < offset {
		offset = 0
		if fi.Size() > 512*1024 {
			offset = fi.Size() - 512*1024
		}
		s.xrayLogPath = logPath
	}
	s.mu.Unlock()

	f, err := os.Open(logPath)
	if err != nil {
		return 0
	}
	defer f.Close()

	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return 0
		}
	}

	ingested := 0
	now := time.Now().Unix()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 16*1024), 128*1024)
	for sc.Scan() {
		line := sc.Text()
		entry := parseAccessLogFields(line)
		email := strings.TrimSpace(entry.Email)
		if email == "" || entry.ToAddress == "" {
			continue
		}
		host := extractHostFromXrayAddr(entry.ToAddress)
		if host == "" || isLikelyRawIP(host) {
			continue
		}
		clientIP := extractHostFromXrayAddr(entry.FromAddress)
		ts := now
		if !entry.DateTime.IsZero() {
			ts = entry.DateTime.Unix()
		}
		blocked := strings.EqualFold(strings.TrimSpace(entry.Outbound), "blocked") ||
			strings.EqualFold(strings.TrimSpace(entry.Outbound), "block")
		s.Record(email, clientIP, host, "vpn", blocked, ts)
		ingested++
	}
	if pos, err := f.Seek(0, io.SeekCurrent); err == nil {
		s.mu.Lock()
		s.xrayLogOff = pos
		s.mu.Unlock()
	}
	return ingested
}

// extractHostFromXrayAddr strips leading transport prefixes ("tcp:", "udp:", "//")
// and trailing ":port" from Xray access-log addresses.
func extractHostFromXrayAddr(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "tcp:")
	s = strings.TrimPrefix(s, "udp:")
	s = strings.TrimLeft(s, "/")
	if s == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		return strings.Trim(host, "[]")
	}
	return strings.Trim(s, "[]")
}

// SnapshotEvents returns recent named events (for Master multi-node activity pull).
func (s *DomainActivityStore) SnapshotEvents(hours int, limit int) []DomainActivityEvent {
	if hours <= 0 || hours > 24 {
		hours = 6
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]DomainActivityEvent, 0, min(limit, len(s.events)))
	for i := len(s.events) - 1; i >= 0 && len(out) < limit; i-- {
		ev := s.events[i]
		if ev.Timestamp < cutoff || ev.ClientEmail == "" {
			continue
		}
		out = append(out, ev)
	}
	return out
}

// Query aggregates per-client visited sites and normalized apps within hours.
func (s *DomainActivityStore) Query(enabled bool, emailFilter string, hours int, limit int) *DomainActivityResponse {
	if hours <= 0 || hours > 24 {
		hours = 24
	}
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	filterLow := strings.ToLower(strings.TrimSpace(emailFilter))

	s.mu.RLock()
	snapshot := make([]DomainActivityEvent, len(s.events))
	copy(snapshot, s.events)
	s.mu.RUnlock()

	clientSet := make(map[string]struct{})
	type appAcc struct {
		app      string
		category string
		hits     int
		blocked  int
		clients  map[string]struct{}
		domains  map[string]int
		lastSeen int64
	}
	type domAcc struct {
		domain   string
		app      string
		category string
		hits     int
		blocked  bool
		clients  map[string]struct{}
		lastSeen int64
	}
	byApp := make(map[string]*appAcc)
	byDom := make(map[string]*domAcc)
	recent := make([]DomainActivityEvent, 0, limit)
	total := 0

	for i := len(snapshot) - 1; i >= 0; i-- {
		ev := snapshot[i]
		if ev.Timestamp < cutoff {
			continue
		}
		if ev.ClientEmail != "" {
			clientSet[ev.ClientEmail] = struct{}{}
		}
		if filterLow != "" && filterLow != "all" {
			if strings.ToLower(ev.ClientEmail) != filterLow && ev.ClientIP != emailFilter {
				continue
			}
		}
		total++
		if len(recent) < limit {
			recent = append(recent, ev)
		}

		who := ev.ClientEmail
		if who == "" {
			who = ev.ClientIP
		}

		aa := byApp[ev.App]
		if aa == nil {
			aa = &appAcc{
				app:      ev.App,
				category: ev.Category,
				clients:  make(map[string]struct{}),
				domains:  make(map[string]int),
			}
			byApp[ev.App] = aa
		}
		aa.hits++
		if ev.Blocked {
			aa.blocked++
		}
		if who != "" {
			aa.clients[who] = struct{}{}
		}
		aa.domains[ev.Domain]++
		if ev.Timestamp > aa.lastSeen {
			aa.lastSeen = ev.Timestamp
		}

		da := byDom[ev.Domain]
		if da == nil {
			da = &domAcc{
				domain:   ev.Domain,
				app:      ev.App,
				category: ev.Category,
				clients:  make(map[string]struct{}),
			}
			byDom[ev.Domain] = da
		}
		da.hits++
		if ev.Blocked {
			da.blocked = true
		}
		if who != "" {
			da.clients[who] = struct{}{}
		}
		if ev.Timestamp > da.lastSeen {
			da.lastSeen = ev.Timestamp
		}
	}

	clients := make([]string, 0, len(clientSet))
	for c := range clientSet {
		clients = append(clients, c)
	}
	sort.Strings(clients)

	apps := make([]DomainAppSummary, 0, len(byApp))
	for _, aa := range byApp {
		type kv struct {
			d string
			n int
		}
		dlist := make([]kv, 0, len(aa.domains))
		for d, n := range aa.domains {
			dlist = append(dlist, kv{d: d, n: n})
		}
		sort.Slice(dlist, func(i, j int) bool {
			if dlist[i].n != dlist[j].n {
				return dlist[i].n > dlist[j].n
			}
			return dlist[i].d < dlist[j].d
		})
		topD := make([]string, 0, 3)
		for i := 0; i < len(dlist) && i < 3; i++ {
			topD = append(topD, dlist[i].d)
		}
		apps = append(apps, DomainAppSummary{
			App:           aa.app,
			Category:      aa.category,
			Hits:          aa.hits,
			BlockedHits:   aa.blocked,
			UniqueClients: len(aa.clients),
			LastSeen:      aa.lastSeen,
			TopDomains:    topD,
		})
	}
	sort.Slice(apps, func(i, j int) bool {
		if apps[i].Hits != apps[j].Hits {
			return apps[i].Hits > apps[j].Hits
		}
		return apps[i].App < apps[j].App
	})

	domains := make([]DomainHitSummary, 0, len(byDom))
	for _, da := range byDom {
		cl := make([]string, 0, len(da.clients))
		for c := range da.clients {
			cl = append(cl, c)
		}
		sort.Strings(cl)
		domains = append(domains, DomainHitSummary{
			Domain:   da.domain,
			App:      da.app,
			Category: da.category,
			Hits:     da.hits,
			Blocked:  da.blocked,
			Clients:  cl,
			LastSeen: da.lastSeen,
		})
	}
	sort.Slice(domains, func(i, j int) bool {
		if domains[i].Hits != domains[j].Hits {
			return domains[i].Hits > domains[j].Hits
		}
		return domains[i].Domain < domains[j].Domain
	})
	if len(domains) > 150 {
		domains = domains[:150]
	}

	return &DomainActivityResponse{
		Enabled:     enabled,
		Hours:       hours,
		TotalEvents: total,
		Clients:     clients,
		Apps:        apps,
		Domains:     domains,
		Recent:      recent,
	}
}

func normalizeActivityDomain(raw string) string {
	d := strings.ToLower(strings.TrimSpace(raw))
	d = strings.TrimSuffix(d, ".")
	if d == "" || !strings.Contains(d, ".") || strings.ContainsAny(d, " /\\") {
		return ""
	}
	if isLikelyRawIP(d) {
		return ""
	}
	return d
}

func isLikelyRawIP(s string) bool {
	if strings.Contains(s, ":") {
		return true
	}
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' {
			return false
		}
	}
	return true
}

type domainAppRule struct {
	suffix   string
	app      string
	category string
}

var domainAppRules = []domainAppRule{
	// Video & Streaming
	{"youtube.com", "YouTube", "video"},
	{"youtu.be", "YouTube", "video"},
	{"googlevideo.com", "YouTube", "video"},
	{"ytimg.com", "YouTube", "video"},
	{"ggpht.com", "YouTube", "video"},
	{"netflix.com", "Netflix", "video"},
	{"nflxvideo.net", "Netflix", "video"},
	{"twitch.tv", "Twitch", "video"},
	{"ttvnw.net", "Twitch", "video"},
	{"spotify.com", "Spotify", "music"},
	{"scdn.co", "Spotify", "music"},
	{"soundcloud.com", "SoundCloud", "music"},
	{"disneyplus.com", "Disney+", "video"},
	// Social & Messaging
	{"instagram.com", "Instagram", "social"},
	{"cdninstagram.com", "Instagram", "social"},
	{"threads.net", "Threads", "social"},
	{"telegram.org", "Telegram", "messaging"},
	{"t.me", "Telegram", "messaging"},
	{"telegram.me", "Telegram", "messaging"},
	{"whatsapp.com", "WhatsApp", "messaging"},
	{"whatsapp.net", "WhatsApp", "messaging"},
	{"wa.me", "WhatsApp", "messaging"},
	{"viber.com", "Viber", "messaging"},
	{"bale.ai", "Bale", "messaging"},
	{"ble.ir", "Bale", "messaging"},
	{"eitaa.com", "Eitaa", "messaging"},
	{"eitaa.ir", "Eitaa", "messaging"},
	{"rubika.ir", "Rubika", "messaging"},
	{"signal.org", "Signal", "messaging"},
	{"skype.com", "Skype", "messaging"},
	{"skypeassets.com", "Skype", "messaging"},
	{"tiktok.com", "TikTok", "social"},
	{"tiktokv.com", "TikTok", "social"},
	{"tiktokcdn.com", "TikTok", "social"},
	{"x.com", "X (Twitter)", "social"},
	{"twitter.com", "X (Twitter)", "social"},
	{"twimg.com", "X (Twitter)", "social"},
	{"facebook.com", "Facebook", "social"},
	{"fbcdn.net", "Facebook", "social"},
	{"fb.com", "Facebook", "social"},
	{"messenger.com", "Facebook", "social"},
	{"discord.com", "Discord", "messaging"},
	{"discordapp.com", "Discord", "messaging"},
	{"discord.gg", "Discord", "messaging"},
	{"snapchat.com", "Snapchat", "social"},
	{"reddit.com", "Reddit", "social"},
	{"redd.it", "Reddit", "social"},
	{"pinterest.com", "Pinterest", "social"},
	{"pinimg.com", "Pinterest", "social"},
	{"linkedin.com", "LinkedIn", "social"},
	// Gaming
	{"playstation.net", "PlayStation", "gaming"},
	{"playstation.com", "PlayStation", "gaming"},
	{"sonyentertainmentnetwork.com", "PlayStation", "gaming"},
	{"xboxlive.com", "Xbox", "gaming"},
	{"xbox.com", "Xbox", "gaming"},
	{"steampowered.com", "Steam", "gaming"},
	{"steamcommunity.com", "Steam", "gaming"},
	{"steamstatic.com", "Steam", "gaming"},
	{"steamcontent.com", "Steam", "gaming"},
	{"epicgames.com", "Epic Games", "gaming"},
	{"battle.net", "Battle.net", "gaming"},
	{"blizzard.com", "Battle.net", "gaming"},
	{"ea.com", "EA Games", "gaming"},
	{"riotgames.com", "Riot Games", "gaming"},
	// AI & Developer
	{"openai.com", "ChatGPT / OpenAI", "ai"},
	{"chatgpt.com", "ChatGPT / OpenAI", "ai"},
	{"claude.ai", "Claude", "ai"},
	{"anthropic.com", "Claude", "ai"},
	{"gemini.google.com", "Google Gemini", "ai"},
	{"github.com", "GitHub", "dev"},
	{"githubusercontent.com", "GitHub", "dev"},
	{"docker.io", "Docker", "dev"},
	{"docker.com", "Docker", "dev"},
	// Ads & Trackers
	{"app-measurement.com", "Ads & Trackers", "ads"},
	{"google-analytics.com", "Ads & Trackers", "ads"},
	{"doubleclick.net", "Ads & Trackers", "ads"},
	{"googlesyndication.com", "Ads & Trackers", "ads"},
	{"clarity.ms", "Ads & Trackers", "ads"},
	{"adsafeprotected.com", "Ads & Trackers", "ads"},
	{"app-analytics-services.com", "Ads & Trackers", "ads"},
	// Big Tech & Cloud
	{"apple.com", "Apple", "system"},
	{"icloud.com", "Apple iCloud", "system"},
	{"mzstatic.com", "Apple", "system"},
	{"cdn-apple.com", "Apple", "system"},
	{"aaplimg.com", "Apple", "system"},
	{"apple-dns.net", "Apple", "system"},
	{"samsung.com", "Samsung", "system"},
	{"samsungcloud.com", "Samsung", "system"},
	{"samsungapps.com", "Samsung", "system"},
	{"samsungpositioning.com", "Samsung", "system"},
	{"samsungiotcloud.com", "Samsung", "system"},
	{"samsungqbe.com", "Samsung", "system"},
	{"google.com", "Google", "web"},
	{"googleapis.com", "Google", "web"},
	{"gstatic.com", "Google", "web"},
	{"googleusercontent.com", "Google", "web"},
	{"gvt1.com", "Google", "web"},
	{"gvt2.com", "Google", "web"},
	{"1e100.net", "Google", "web"},
	{"microsoft.com", "Microsoft", "system"},
	{"office.com", "Microsoft", "system"},
	{"live.com", "Microsoft", "system"},
	{"windows.com", "Microsoft", "system"},
	{"windowsupdate.com", "Microsoft", "system"},
	{"msn.com", "Microsoft", "system"},
	{"amazon.com", "Amazon", "web"},
	{"amazonaws.com", "AWS", "cloud"},
	{"cloudflare.com", "Cloudflare", "cloud"},
	{"zoom.us", "Zoom", "messaging"},
	{"binance.com", "Binance", "finance"},
}

// ClassifyDomainApp maps a domain/SNI into a normalized human-readable service
// name and category (e.g. "googlevideo.com" -> ("YouTube", "video")).
func ClassifyDomainApp(domain string) (string, string) {
	d := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	for _, r := range domainAppRules {
		if d == r.suffix || strings.HasSuffix(d, "."+r.suffix) {
			return r.app, r.category
		}
	}
	// Fallback to registrable second-level domain label.
	parts := strings.Split(d, ".")
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "." + parts[len(parts)-1], "other"
	}
	return d, "other"
}
