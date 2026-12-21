package service

import (
	"bufio"
	"context"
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
	maxIPDomainCacheEntries = 4096
	maxPTRCacheEntries      = 2048
	ipDomainCacheTTL        = 30 * time.Minute
	ptrCacheTTL             = 6 * time.Hour
)

type ipDomainEntry struct {
	domain    string
	expiresAt int64
}

type ptrCacheEntry struct {
	host      string
	expiresAt int64
}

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
	Node        string `json:"node,omitempty"`
	Blocked     bool   `json:"blocked,omitempty"`
}

// DomainActivityNodeStatus summarizes per-node activity feed status.
type DomainActivityNodeStatus struct {
	Name   string `json:"name"`
	Online bool   `json:"online"`
	Events int    `json:"events"`
	Local  bool   `json:"local,omitempty"`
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
	Enabled     bool                       `json:"enabled"`
	Hours       int                        `json:"hours"`
	TotalEvents int                        `json:"totalEvents"`
	Clients     []string                   `json:"clients"`
	Apps        []DomainAppSummary         `json:"apps"`
	Domains     []DomainHitSummary         `json:"domains"`
	Recent      []DomainActivityEvent      `json:"recent"`
	Nodes       []DomainActivityNodeStatus `json:"nodes,omitempty"`
}

// DomainActivityStore holds bounded, RAM-only per-client domain/app activity.
type DomainActivityStore struct {
	mu          sync.RWMutex
	events      []DomainActivityEvent
	lastDedup   map[string]int64
	ipToDomain  map[string]ipDomainEntry
	ptrCache    map[string]ptrCacheEntry
	ptrPending  map[string]struct{}
	ptrSem      chan struct{}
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
		events:     make([]DomainActivityEvent, 0, 256),
		lastDedup:  make(map[string]int64, 256),
		ipToDomain: make(map[string]ipDomainEntry, 256),
		ptrCache:   make(map[string]ptrCacheEntry, 256),
		ptrPending: make(map[string]struct{}, 32),
		ptrSem:     make(chan struct{}, 6),
	}
}

// LearnIPDomain records an IP -> domain mapping learned from Smart DNS query
// answers so subsequent raw-IP VPN connections (TUN / real-IP mode) recover
// their exact domain name. Shared CDN anycast IPs (Cloudflare / Fastly) are
// skipped to prevent cross-domain misattribution between unrelated sites.
func (s *DomainActivityStore) LearnIPDomain(rawIP, rawDomain string) {
	ip := net.ParseIP(strings.TrimSpace(rawIP))
	if ip == nil || isPrivateOrSpecialIP(ip) || isSharedCDNAnycastIP(ip) {
		return
	}
	domain := normalizeActivityDomain(rawDomain)
	if domain == "" || isNoiseResolverDomain(domain) {
		return
	}
	key := ip.String()
	now := time.Now().Unix()
	s.mu.Lock()
	if len(s.ipToDomain) >= maxIPDomainCacheEntries {
		for k, v := range s.ipToDomain {
			if v.expiresAt < now {
				delete(s.ipToDomain, k)
			}
		}
		if len(s.ipToDomain) >= maxIPDomainCacheEntries {
			s.ipToDomain = make(map[string]ipDomainEntry, 256)
		}
	}
	s.ipToDomain[key] = ipDomainEntry{
		domain:    domain,
		expiresAt: now + int64(ipDomainCacheTTL.Seconds()),
	}
	s.mu.Unlock()
}

// resolveRawIPHost maps a raw public destination IP to a domain/service using
// 3 RAM-only layers: (1) Smart DNS answer cache, (2) async PTR reverse-DNS
// cache, and (3) dedicated platform CIDR ranges (Telegram, Apple, Meta, Google,
// Cloudflare, Steam, Netflix, etc.). Private/loopback IPs return "".
func (s *DomainActivityStore) resolveRawIPHost(rawIP string) (domain string, app string, category string) {
	ip := net.ParseIP(strings.TrimSpace(rawIP))
	if ip == nil || isPrivateOrSpecialIP(ip) {
		return "", "", ""
	}
	key := ip.String()
	now := time.Now().Unix()

	s.mu.RLock()
	if ent, ok := s.ipToDomain[key]; ok && ent.expiresAt >= now {
		s.mu.RUnlock()
		a, c := ClassifyDomainApp(ent.domain)
		return ent.domain, a, c
	}
	ptrEnt, hasPTR := s.ptrCache[key]
	s.mu.RUnlock()

	if hasPTR && ptrEnt.expiresAt >= now {
		if ptrEnt.host != "" {
			if isNoiseResolverDomain(ptrEnt.host) {
				return "", "", ""
			}
			cleanHost := cleanPTRHostname(ptrEnt.host)
			a, c := ClassifyDomainApp(cleanHost)
			return cleanHost, a, c
		}
	} else {
		s.triggerAsyncPTR(key)
	}

	if d, a, c := ClassifyIPService(ip); d != "" {
		return d, a, c
	}
	return "", "", ""
}

func (s *DomainActivityStore) triggerAsyncPTR(ipKey string) {
	s.mu.Lock()
	if _, pending := s.ptrPending[ipKey]; pending {
		s.mu.Unlock()
		return
	}
	select {
	case s.ptrSem <- struct{}{}:
		s.ptrPending[ipKey] = struct{}{}
	default:
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			delete(s.ptrPending, ipKey)
			s.mu.Unlock()
			<-s.ptrSem
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		names, err := net.DefaultResolver.LookupAddr(ctx, ipKey)
		resolved := ""
		if err == nil && len(names) > 0 {
			resolved = normalizeActivityDomain(names[0])
		}
		now := time.Now().Unix()
		s.mu.Lock()
		if len(s.ptrCache) >= maxPTRCacheEntries {
			for k, v := range s.ptrCache {
				if v.expiresAt < now {
					delete(s.ptrCache, k)
				}
			}
			if len(s.ptrCache) >= maxPTRCacheEntries {
				s.ptrCache = make(map[string]ptrCacheEntry, 256)
			}
		}
		s.ptrCache[ipKey] = ptrCacheEntry{
			host:      resolved,
			expiresAt: now + int64(ptrCacheTTL.Seconds()),
		}
		s.mu.Unlock()
	}()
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
	s.RecordWithNode(email, clientIP, rawDomain, source, "", blocked, ts)
}

// RecordWithNode records a domain/SNI visit attributed to a specific node name.
func (s *DomainActivityStore) RecordWithNode(email, clientIP, rawDomain, source, node string, blocked bool, ts int64) {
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
	dedupKey := strings.ToLower(email) + "|" + clientIP + "|" + domain + "|" + source + "|" + node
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
		Node:        strings.TrimSpace(node),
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
		host, port := extractHostPortFromXrayAddr(entry.ToAddress)
		if host == "" {
			continue
		}
		// Skip raw DNS transport ports (53 / 853) so resolver traffic (1.1.1.1:853 -> one.one.one.one)
		// never pollutes visited websites & apps.
		if port == "53" || port == "853" {
			continue
		}
		clientIP := extractHostFromXrayAddr(entry.FromAddress)
		ts := now
		if !entry.DateTime.IsZero() {
			ts = entry.DateTime.Unix()
		}
		blocked := strings.EqualFold(strings.TrimSpace(entry.Outbound), "blocked") ||
			strings.EqualFold(strings.TrimSpace(entry.Outbound), "block")
		if isLikelyRawIP(host) {
			resolvedDom, _, _ := s.resolveRawIPHost(host)
			if resolvedDom == "" {
				continue
			}
			s.Record(email, clientIP, resolvedDom, "vpn", blocked, ts)
			ingested++
			continue
		}
		if isNoiseResolverDomain(host) {
			continue
		}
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
	host, _ := extractHostPortFromXrayAddr(raw)
	return host
}

func extractHostPortFromXrayAddr(raw string) (string, string) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "tcp:")
	s = strings.TrimPrefix(s, "udp:")
	s = strings.TrimLeft(s, "/")
	if s == "" {
		return "", ""
	}
	if host, port, err := net.SplitHostPort(s); err == nil {
		return strings.Trim(host, "[]"), port
	}
	return strings.Trim(s, "[]"), ""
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
	return s.QueryWithBlocked(enabled, emailFilter, hours, limit, nil)
}

// QueryWithBlocked aggregates per-client visited sites and normalized apps,
// applying Smart DNS blocked-domain status consistently across recent events,
// domain summaries, and app blockedHits counters.
func (s *DomainActivityStore) QueryWithBlocked(enabled bool, emailFilter string, hours int, limit int, blockedDomains map[string]bool) *DomainActivityResponse {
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
		if len(blockedDomains) > 0 && blockedDomains[ev.Domain] {
			ev.Blocked = true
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
	{"grok.com", "Grok (xAI)", "ai"},
	{"x.ai", "Grok (xAI)", "ai"},
	{"gemini.google.com", "Google Gemini", "ai"},
	{"github.com", "GitHub", "dev"},
	{"githubusercontent.com", "GitHub", "dev"},
	{"docker.io", "Docker", "dev"},
	{"docker.com", "Docker", "dev"},
	// Connectivity & IP-Check Probes (filterable in Tab 3 UI)
	{"captive.apple.com", "Connectivity / IP Check", "probe"},
	{"connectivitycheck.gstatic.com", "Connectivity / IP Check", "probe"},
	{"clients3.google.com", "Connectivity / IP Check", "probe"},
	{"msftconnecttest.com", "Connectivity / IP Check", "probe"},
	{"detectportal.firefox.com", "Connectivity / IP Check", "probe"},
	{"ip-api.com", "Connectivity / IP Check", "probe"},
	{"ipapi.co", "Connectivity / IP Check", "probe"},
	{"ipinfo.io", "Connectivity / IP Check", "probe"},
	{"my-ip.io", "Connectivity / IP Check", "probe"},
	{"ip.sb", "Connectivity / IP Check", "probe"},
	{"ipwho.is", "Connectivity / IP Check", "probe"},
	{"country.is", "Connectivity / IP Check", "probe"},
	{"ifconfig.me", "Connectivity / IP Check", "probe"},
	{"icanhazip.com", "Connectivity / IP Check", "probe"},
	{"ipify.org", "Connectivity / IP Check", "probe"},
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
	{"dns.google", "Google DNS", "web"},
	{"googleapis.com", "Google", "web"},
	{"gstatic.com", "Google", "web"},
	{"googleusercontent.com", "Google", "web"},
	{"gvt1.com", "Google", "web"},
	{"gvt2.com", "Google", "web"},
	{"1e100.net", "Google", "web"},
	{"meta.com", "Meta (IG / WA / FB)", "social"},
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
	// Refine Meta CDN / shared-domain hostnames (e.g. instagram-*.fbcdn.net,
	// whatsapp-chatd-edge-*.facebook.com) before falling back to Facebook.
	if strings.HasSuffix(d, ".fbcdn.net") || strings.HasSuffix(d, ".facebook.com") {
		if strings.Contains(d, "instagram") || strings.HasPrefix(d, "ig-") {
			return "Instagram", "social"
		}
		if strings.Contains(d, "whatsapp") || strings.HasPrefix(d, "wa-") {
			return "WhatsApp", "messaging"
		}
	}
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

type cidrAppRule struct {
	net      *net.IPNet
	domain   string
	app      string
	category string
}

var platformCIDRRules []cidrAppRule

func init() {
	defs := []struct {
		cidr, domain, app, cat string
	}{
		// Telegram dedicated ranges
		{"91.108.4.0/22", "telegram.org", "Telegram", "messaging"},
		{"91.108.8.0/22", "telegram.org", "Telegram", "messaging"},
		{"91.108.12.0/22", "telegram.org", "Telegram", "messaging"},
		{"91.108.16.0/22", "telegram.org", "Telegram", "messaging"},
		{"91.108.20.0/22", "telegram.org", "Telegram", "messaging"},
		{"91.108.56.0/22", "telegram.org", "Telegram", "messaging"},
		{"149.154.160.0/20", "telegram.org", "Telegram", "messaging"},
		{"185.76.151.0/24", "telegram.org", "Telegram", "messaging"},
		// Apple (owns entire 17.0.0.0/8)
		{"17.0.0.0/8", "apple.com", "Apple", "system"},
		// Meta (Instagram / WhatsApp / Facebook)
		{"157.240.0.0/16", "meta.com", "Meta (IG / WA / FB)", "social"},
		{"31.13.24.0/21", "meta.com", "Meta (IG / WA / FB)", "social"},
		{"31.13.64.0/18", "meta.com", "Meta (IG / WA / FB)", "social"},
		{"57.141.0.0/16", "meta.com", "Meta (IG / WA / FB)", "social"},
		{"57.144.0.0/14", "meta.com", "Meta (IG / WA / FB)", "social"},
		{"179.60.192.0/22", "meta.com", "Meta (IG / WA / FB)", "social"},
		{"185.60.216.0/22", "meta.com", "Meta (IG / WA / FB)", "social"},
		// Google / YouTube / FCM / Google DNS
		{"8.8.8.8/32", "dns.google", "Google DNS", "web"},
		{"8.8.4.4/32", "dns.google", "Google DNS", "web"},
		{"142.250.0.0/15", "google.com", "Google", "web"},
		{"172.217.0.0/16", "google.com", "Google", "web"},
		{"216.58.192.0/19", "google.com", "Google", "web"},
		{"74.125.0.0/16", "google.com", "Google", "web"},
		{"192.179.0.0/16", "google.com", "Google", "web"},
		// Cloudflare
		{"1.1.1.1/32", "cloudflare.com", "Cloudflare", "cloud"},
		{"1.0.0.1/32", "cloudflare.com", "Cloudflare", "cloud"},
		{"104.16.0.0/12", "cloudflare.com", "Cloudflare", "cloud"},
		{"172.64.0.0/13", "cloudflare.com", "Cloudflare", "cloud"},
		{"162.158.0.0/15", "cloudflare.com", "Cloudflare", "cloud"},
		{"188.114.96.0/20", "cloudflare.com", "Cloudflare", "cloud"},
		// GitHub dedicated ranges
		{"140.82.112.0/20", "github.com", "GitHub", "dev"},
		{"185.199.108.0/22", "github.com", "GitHub", "dev"},
		// Steam / Valve
		{"155.133.224.0/19", "steampowered.com", "Steam", "gaming"},
		{"162.254.192.0/21", "steampowered.com", "Steam", "gaming"},
		{"205.196.6.0/24", "steampowered.com", "Steam", "gaming"},
		{"208.64.200.0/22", "steampowered.com", "Steam", "gaming"},
		// Netflix
		{"23.246.0.0/18", "netflix.com", "Netflix", "video"},
		{"37.77.184.0/21", "netflix.com", "Netflix", "video"},
		{"45.57.0.0/17", "netflix.com", "Netflix", "video"},
		{"198.38.96.0/19", "netflix.com", "Netflix", "video"},
		{"198.45.48.0/20", "netflix.com", "Netflix", "video"},
		// X (Twitter)
		{"104.244.42.0/24", "x.com", "X (Twitter)", "social"},
		{"199.16.156.0/22", "x.com", "X (Twitter)", "social"},
		{"199.59.148.0/22", "x.com", "X (Twitter)", "social"},
		// Microsoft
		{"13.64.0.0/11", "microsoft.com", "Microsoft", "system"},
		{"20.0.0.0/11", "microsoft.com", "Microsoft", "system"},
		{"40.64.0.0/10", "microsoft.com", "Microsoft", "system"},
		{"52.96.0.0/12", "microsoft.com", "Microsoft", "system"},
		{"204.79.197.0/24", "microsoft.com", "Microsoft", "system"},
		// Amazon / AWS
		{"52.0.0.0/11", "amazonaws.com", "AWS", "cloud"},
		{"54.64.0.0/11", "amazonaws.com", "AWS", "cloud"},
		{"3.0.0.0/9", "amazonaws.com", "AWS", "cloud"},
	}
	platformCIDRRules = make([]cidrAppRule, 0, len(defs))
	for _, d := range defs {
		if _, n, err := net.ParseCIDR(d.cidr); err == nil {
			platformCIDRRules = append(platformCIDRRules, cidrAppRule{
				net:      n,
				domain:   d.domain,
				app:      d.app,
				category: d.cat,
			})
		}
	}
}

// ClassifyIPService maps dedicated major-platform IP ranges to a synthetic
// domain and normalized app/category when a TUN client connects by raw IP.
func ClassifyIPService(ip net.IP) (string, string, string) {
	if ip == nil {
		return "", "", ""
	}
	for _, r := range platformCIDRRules {
		if r.net.Contains(ip) {
			return r.domain, r.app, r.category
		}
	}
	return "", "", ""
}

var sharedCDNCIDRs []*net.IPNet

func init() {
	for _, cidr := range []string{
		"151.101.0.0/16",  // Fastly shared anycast
		"104.16.0.0/12",   // Cloudflare shared anycast
		"172.64.0.0/13",   // Cloudflare shared anycast
		"162.158.0.0/15",  // Cloudflare shared anycast
		"188.114.96.0/20", // Cloudflare shared anycast
	} {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			sharedCDNCIDRs = append(sharedCDNCIDRs, n)
		}
	}
}

func isSharedCDNAnycastIP(ip net.IP) bool {
	for _, n := range sharedCDNCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func isNoiseResolverDomain(domain string) bool {
	d := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	switch d {
	case "one.one.one.one", "dns.google", "dns.quad9.net", "dns.cloudflare.com":
		return true
	}
	return strings.HasSuffix(d, ".in-addr.arpa") || strings.HasSuffix(d, ".ip6.arpa")
}

func cleanPTRHostname(host string) string {
	d := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if strings.HasSuffix(d, ".1e100.net") {
		return "google.com"
	}
	return d
}

func isPrivateOrSpecialIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}
