package insight

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxEventBufferSize = 4000
	eventRetentionAge  = 24 * time.Hour
)

// ConnectionEvent captures one observed user/IP telemetry sample for
// per-cell drill-down (exact user email, IP, client app, signal, and reason).
type ConnectionEvent struct {
	Timestamp   int64  `json:"timestamp"`
	NodeId      int    `json:"nodeId"`
	NodeName    string `json:"nodeName"`
	InboundId   int    `json:"inboundId"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	ASN         int    `json:"asn"`
	ISPName     string `json:"ispName"`
	ClientEmail string `json:"clientEmail,omitempty"`
	ClientIP    string `json:"clientIp"`
	ClientApp   string `json:"clientApp,omitempty"`
	Province    string `json:"province,omitempty"`
	Signal      string `json:"signal"` // "healthy", "unreplied", "early_drop", "throttled", "switch_away", "sub_retry"
	Detail      string `json:"detail,omitempty"`
	Bytes       int64  `json:"bytes,omitempty"`
}

// SubBypassEvent is emitted when a subscriber fetches an ISP-sorted
// subscription whose #1 recommended inbound is skipped in favor of a lower
// fallback inbound within 5 minutes (detecting pre-server blackholed paths).
type SubBypassEvent struct {
	BypassedNodeID    int
	BypassedInboundID int
	BypassedPort      int
	BypassedProtocol  string
	ISP               ISPInfo
}

type subTopOffer struct {
	nodeID    int
	inboundID int
	port      int
	protocol  string
	isp       ISPInfo
	offeredAt int64
	consumed  bool
}

// EventStore is a thread-safe bounded rolling buffer of recent connection
// events (24h window, max 4000 entries) plus subscription-fetch retry and
// top-config bypass tracking.
type EventStore struct {
	mu                sync.RWMutex
	events            []ConnectionEvent
	subFetchHist      map[string][]int64            // key: "ip|subId" -> recent unix timestamps
	subTopOffers      map[string]subTopOffer        // key: clientIP -> latest #1 offered inbound
	ipAppMap          map[string]string             // key: clientIP -> latest detected User-Agent app
	ipAppOwner        map[string]string             // key: clientIP -> lowercase email that recorded ipAppMap ("" if anonymous, "*" if shared)
	emailIPAppMap     map[string]string             // key: "lowerEmail|clientIP" -> exact account+IP app
	emailPrefixAppMap map[string]string             // key: "lowerEmail|prefix24" -> latest app on that /24
	emailASNAppMap    map[string]string             // key: "lowerEmail|asn" -> latest app on that ISP ASN
	emailBoundASNs    map[string]map[int]struct{}   // key: lowercase email -> set of ASNs with explicit app bindings
	emailAppMap       map[string]string             // key: lowercase email -> latest detected User-Agent app
	emailDevices      map[string][]ClientDeviceInfo // key: lowercase email -> observed non-HWID / sub-fetch devices
	onPersist         func(ConnectionEvent)
	hydrated          bool
}

// SetPersistHook registers a callback invoked asynchronously whenever a new
// (non-deduped) ConnectionEvent is recorded (used to persist to SQLite).
func (s *EventStore) SetPersistHook(fn func(ConnectionEvent)) {
	s.mu.Lock()
	s.onPersist = fn
	s.mu.Unlock()
}

// HydrateOnce populates the in-memory event ring from persistent storage once
// after startup (surviving container restarts and upgrades).
func (s *EventStore) HydrateOnce(loader func() []ConnectionEvent) {
	s.mu.Lock()
	if s.hydrated {
		s.mu.Unlock()
		return
	}
	s.hydrated = true
	s.mu.Unlock()

	loaded := loader()
	if len(loaded) == 0 {
		return
	}
	s.mu.Lock()
	if len(loaded) > maxEventBufferSize {
		loaded = loaded[len(loaded)-maxEventBufferSize:]
	}
	s.events = append(loaded, s.events...)
	if len(s.events) > maxEventBufferSize {
		s.events = s.events[len(s.events)-maxEventBufferSize:]
	}
	for _, ev := range loaded {
		if ev.ClientApp != "" {
			s.recordAppLocked(ev.ClientEmail, ev.ClientIP, ev.ASN, ev.ClientApp)
		}
	}
	s.mu.Unlock()
}

// Clear removes matching events (inboundId <= 0 clears all events AND all
// in-memory attribution/retry/device caches so a full history reset leaves zero
// stale state behind).
func (s *EventStore) Clear(inboundId int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if inboundId <= 0 {
		s.events = s.events[:0]
		s.subFetchHist = make(map[string][]int64)
		s.subTopOffers = make(map[string]subTopOffer)
		s.ipAppMap = make(map[string]string)
		s.ipAppOwner = make(map[string]string)
		s.emailIPAppMap = make(map[string]string)
		s.emailPrefixAppMap = make(map[string]string)
		s.emailASNAppMap = make(map[string]string)
		s.emailBoundASNs = make(map[string]map[int]struct{})
		s.emailAppMap = make(map[string]string)
		s.emailDevices = make(map[string][]ClientDeviceInfo)
		return
	}
	kept := s.events[:0]
	for _, ev := range s.events {
		if ev.InboundId != inboundId {
			kept = append(kept, ev)
		}
	}
	s.events = kept
}

var defaultEventStore = NewEventStore()

// DefaultEventStore returns the process-wide rolling connection event store.
func DefaultEventStore() *EventStore {
	return defaultEventStore
}

// NewEventStore creates a fresh EventStore (primarily for unit tests).
func NewEventStore() *EventStore {
	return &EventStore{
		events:            make([]ConnectionEvent, 0, 256),
		subFetchHist:      make(map[string][]int64),
		subTopOffers:      make(map[string]subTopOffer),
		ipAppMap:          make(map[string]string),
		ipAppOwner:        make(map[string]string),
		emailIPAppMap:     make(map[string]string),
		emailPrefixAppMap: make(map[string]string),
		emailASNAppMap:    make(map[string]string),
		emailBoundASNs:    make(map[string]map[int]struct{}),
		emailAppMap:       make(map[string]string),
		emailDevices:      make(map[string][]ClientDeviceInfo),
	}
}

// Record appends one ConnectionEvent, deduplicating identical (node, inbound,
// ip, signal) entries within 25 seconds so 30s polling does not flood the list.
func (s *EventStore) Record(ev ConnectionEvent) {
	if ev.Timestamp == 0 {
		ev.Timestamp = time.Now().Unix()
	}
	s.mu.Lock()
	if ev.ClientApp == "" {
		ev.ClientApp = s.lookupAppLocked(ev.ClientEmail, ev.ClientIP, ev.ASN)
	} else {
		s.recordAppLocked(ev.ClientEmail, ev.ClientIP, ev.ASN, ev.ClientApp)
	}

	// Lightweight dedupe against last 64 events.
	startCheck := len(s.events) - 64
	if startCheck < 0 {
		startCheck = 0
	}
	for i := len(s.events) - 1; i >= startCheck; i-- {
		prev := s.events[i]
		if ev.Timestamp-prev.Timestamp > 25 {
			break
		}
		if prev.NodeId == ev.NodeId && prev.InboundId == ev.InboundId &&
			prev.ClientIP == ev.ClientIP && prev.Signal == ev.Signal {
			// Update email/bytes/timestamp in place if richer info arrived.
			if ev.ClientEmail != "" && prev.ClientEmail == "" {
				s.events[i].ClientEmail = ev.ClientEmail
			}
			if ev.Bytes > prev.Bytes {
				s.events[i].Bytes = ev.Bytes
			}
			s.events[i].Timestamp = ev.Timestamp
			s.mu.Unlock()
			return
		}
	}

	if len(s.events) >= maxEventBufferSize {
		copy(s.events, s.events[maxEventBufferSize/4:])
		s.events = s.events[:len(s.events)-maxEventBufferSize/4]
	}
	s.events = append(s.events, ev)
	hook := s.onPersist
	s.mu.Unlock()
	if hook != nil {
		hook(ev)
	}
}

// ObserveSubFetch records a subscription link fetch for (clientIP, subId,
// userAgent) and returns true if this IP has refreshed the same sub >= 3 times
// within 5 minutes (a strong signal that the user's current config is failing).
func (s *EventStore) ObserveSubFetch(clientIP, subId, userAgent string, isp ISPInfo, now time.Time) bool {
	if clientIP == "" {
		return false
	}
	app := ParseClientApp(userAgent)
	ts := now.Unix()
	key := clientIP + "|" + subId

	s.mu.Lock()
	defer s.mu.Unlock()

	if app != "" {
		if len(s.ipAppMap) > 5000 {
			s.ipAppMap = make(map[string]string, 256)
		}
		s.ipAppMap[clientIP] = app
	}

	cutoff := ts - 300 // 5 minutes
	hist := s.subFetchHist[key]
	pruned := hist[:0]
	for _, t := range hist {
		if t >= cutoff {
			pruned = append(pruned, t)
		}
	}
	pruned = append(pruned, ts)
	s.subFetchHist[key] = pruned

	if len(s.subFetchHist) > 5000 {
		for k, v := range s.subFetchHist {
			if len(v) == 0 || v[len(v)-1] < cutoff {
				delete(s.subFetchHist, k)
			}
		}
	}

	if len(pruned) >= 3 {
		// Record a sub_retry frustration event for this ISP.
		s.events = append(s.events, ConnectionEvent{
			Timestamp: ts,
			ASN:       isp.ASN,
			ISPName:   isp.Name,
			ClientIP:  clientIP,
			ClientApp: app,
			Signal:    "sub_retry",
			Detail:    "Rapid subscription refresh (>=3x in 5m)",
		})
		return true
	}
	return false
}

// LookupClientApp returns the most recently observed VPN app name for clientIP.
func (s *EventStore) LookupClientApp(clientIP string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ipAppMap[clientIP]
}

// RecordClientApp associates a detected VPN app (parsed from userAgent) with
// clientIP, (email, /24), (email, ASN), and email so multi-device accounts on
// different carriers keep separate per-device app attribution even across
// mobile CGNAT IP changes and remote-node syncs.
func (s *EventStore) RecordClientApp(email, clientIP, userAgent string) string {
	app := ParseClientApp(userAgent)
	if app == "" {
		return ""
	}
	asn := 0
	if clientIP != "" {
		asn = DefaultResolver().Lookup(clientIP).ASN
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recordAppLocked(email, clientIP, asn, app)
	return app
}

// RecordClientDevice captures app + device/OS metadata observed on a
// subscription fetch (even when the client app does not send X-HWID headers)
// so User Lookup can surface Android/Samsung/Hiddify/v2rayNG devices accurately.
func (s *EventStore) RecordClientDevice(email, clientIP, ua, deviceOS, osVersion, deviceModel string) {
	cleanEmail := toLowerASCII(strings.TrimSpace(email))
	if cleanEmail == "" {
		return
	}
	info := ParseDeviceFromHeaders(ua, deviceOS, osVersion, deviceModel)
	if info.App == "" && info.DeviceOs == "" && info.DeviceModel == "" {
		return
	}
	info.LastSeen = time.Now().Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if info.App != "" {
		asn := 0
		if clientIP != "" {
			asn = DefaultResolver().Lookup(clientIP).ASN
		}
		s.recordAppLocked(cleanEmail, clientIP, asn, info.App)
	}
	if len(s.emailDevices) > 5000 {
		s.emailDevices = make(map[string][]ClientDeviceInfo, 256)
	}
	list := s.emailDevices[cleanEmail]
	for i := range list {
		if list[i].App == info.App && list[i].DeviceOs == info.DeviceOs && list[i].DeviceModel == info.DeviceModel {
			if info.OsVersion != "" {
				list[i].OsVersion = info.OsVersion
			}
			list[i].LastSeen = info.LastSeen
			s.emailDevices[cleanEmail] = list
			return
		}
	}
	if len(list) >= 12 {
		list = list[1:]
	}
	s.emailDevices[cleanEmail] = append(list, info)
}

// LookupClientDevices returns a copy of non-HWID / sub-fetch observed devices
// for the given subscriber email (newest first).
func (s *EventStore) LookupClientDevices(email string) []ClientDeviceInfo {
	cleanEmail := toLowerASCII(strings.TrimSpace(email))
	if cleanEmail == "" {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	src := s.emailDevices[cleanEmail]
	if len(src) == 0 {
		return nil
	}
	out := make([]ClientDeviceInfo, len(src))
	copy(out, src)
	return out
}

func (s *EventStore) recordAppLocked(email, clientIP string, asn int, app string) {
	if app == "" {
		return
	}
	cleanIP := strings.TrimSpace(clientIP)
	cleanEmail := toLowerASCII(strings.TrimSpace(email))
	if cleanIP != "" {
		if len(s.ipAppMap) > 5000 {
			s.ipAppMap = make(map[string]string, 256)
			s.ipAppOwner = make(map[string]string, 256)
		}
		s.ipAppMap[cleanIP] = app
		if cleanEmail != "" {
			if prevOwner, ok := s.ipAppOwner[cleanIP]; !ok || prevOwner == "" || prevOwner == cleanEmail {
				s.ipAppOwner[cleanIP] = cleanEmail
			} else {
				s.ipAppOwner[cleanIP] = "*"
			}
		}
	}
	if cleanEmail != "" {
		if len(s.emailAppMap) > 5000 {
			s.emailAppMap = make(map[string]string, 256)
		}
		s.emailAppMap[cleanEmail] = app
		if cleanIP != "" {
			if len(s.emailIPAppMap) > 5000 {
				s.emailIPAppMap = make(map[string]string, 256)
			}
			s.emailIPAppMap[cleanEmail+"|"+cleanIP] = app
		}
		if p24, _, ok := ipv4Prefix24(cleanIP); ok {
			if len(s.emailPrefixAppMap) > 5000 {
				s.emailPrefixAppMap = make(map[string]string, 256)
			}
			s.emailPrefixAppMap[cleanEmail+"|"+p24] = app
		}
		if asn > 0 {
			if len(s.emailASNAppMap) > 5000 {
				s.emailASNAppMap = make(map[string]string, 256)
				s.emailBoundASNs = make(map[string]map[int]struct{}, 256)
			}
			s.emailASNAppMap[cleanEmail+"|"+strconv.Itoa(asn)] = app
			if s.emailBoundASNs[cleanEmail] == nil {
				s.emailBoundASNs[cleanEmail] = make(map[int]struct{}, 2)
			}
			s.emailBoundASNs[cleanEmail][asn] = struct{}{}
		}
	}
}

func (s *EventStore) lookupAppLocked(email, clientIP string, asn int) string {
	cleanIP := strings.TrimSpace(clientIP)
	cleanEmail := toLowerASCII(strings.TrimSpace(email))
	if cleanEmail != "" {
		// 1. Exact (account, clientIP) match — never bleeds across different users
		//    sharing home Wi-Fi or mobile CGNAT IPs.
		if cleanIP != "" {
			if app := s.emailIPAppMap[cleanEmail+"|"+cleanIP]; app != "" {
				return app
			}
		}
		// 2. Same account + /24 mobile CGNAT subnet.
		if p24, _, ok := ipv4Prefix24(cleanIP); ok {
			if app := s.emailPrefixAppMap[cleanEmail+"|"+p24]; app != "" {
				return app
			}
		}
		// 3. Same account + ISP ASN (separates e.g. Device 1 on MCI vs Device 2 on Shatel).
		if asn > 0 {
			if app := s.emailASNAppMap[cleanEmail+"|"+strconv.Itoa(asn)]; app != "" {
				return app
			}
		}
		// 4. Account-level fallback ONLY when the query has no ASN or this account
		//    does not have an explicit app bound to a different carrier ASN
		//    (prevents e.g. iPhone/Hiddify on MCI from bleeding onto MacBook/Happ on Shatel).
		otherASNBound := false
		if asn > 0 {
			if bound := s.emailBoundASNs[cleanEmail]; len(bound) > 0 {
				if _, sameASN := bound[asn]; !sameASN {
					otherASNBound = true
				}
			}
		}
		if !otherASNBound {
			if app := s.emailAppMap[cleanEmail]; app != "" {
				return app
			}
		}
		// 5. Anonymous IP-level fallback ONLY when no other account owns this IP
		//    (prevents shared Wi-Fi/CGNAT cross-user app bleed).
		if cleanIP != "" {
			owner := s.ipAppOwner[cleanIP]
			if owner == "" || owner == cleanEmail {
				if app := s.ipAppMap[cleanIP]; app != "" {
					return app
				}
			}
		}
		return ""
	}
	// Anonymous events (e.g. Conntrack-only before email attribution) may still
	// use the IP-level cache.
	if cleanIP != "" {
		if app := s.ipAppMap[cleanIP]; app != "" {
			return app
		}
	}
	return ""
}

// LookupClientAppForUser returns the most specific observed VPN app name using
// multi-level resolution: exact IP -> (email, /24) -> (email, ASN) -> email.
func (s *EventStore) LookupClientAppForUser(email, clientIP string) string {
	asn := 0
	if clientIP != "" {
		asn = DefaultResolver().Lookup(clientIP).ASN
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lookupAppLocked(email, clientIP, asn)
}

// ObserveSubTopOffer records the #1 top-ranked inbound delivered to clientIP
// during a subscription fetch so Mikrozia Insight can detect if the subscriber
// silently skips it (indicating a pre-server blackholed path).
func (s *EventStore) ObserveSubTopOffer(clientIP string, nodeID, inboundID, port int, protocol string, isp ISPInfo, now time.Time) {
	if clientIP == "" || inboundID <= 0 {
		return
	}
	ts := now.Unix()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.subTopOffers) > 4096 {
		cutoff := ts - 300
		for k, v := range s.subTopOffers {
			if v.offeredAt < cutoff {
				delete(s.subTopOffers, k)
			}
		}
	}
	s.subTopOffers[clientIP] = subTopOffer{
		nodeID:    nodeID,
		inboundID: inboundID,
		port:      port,
		protocol:  protocol,
		isp:       isp,
		offeredAt: ts,
	}
}

// CheckSubBypass checks whether clientIP recently fetched a subscription whose
// #1 config was skipped in favor of a different inbound within 5 minutes.
// Marks the offer consumed on first match so each fetch is scored at most once.
func (s *EventStore) CheckSubBypass(clientIP string, connectedNodeID, connectedInboundID int, now time.Time) *SubBypassEvent {
	if clientIP == "" || connectedInboundID <= 0 {
		return nil
	}
	ts := now.Unix()
	s.mu.Lock()
	defer s.mu.Unlock()
	offer, ok := s.subTopOffers[clientIP]
	if !ok || offer.consumed || ts-offer.offeredAt > 300 || ts < offer.offeredAt {
		return nil
	}
	offer.consumed = true
	s.subTopOffers[clientIP] = offer
	if offer.nodeID == connectedNodeID && offer.inboundID == connectedInboundID {
		return nil
	}
	return &SubBypassEvent{
		BypassedNodeID:    offer.nodeID,
		BypassedInboundID: offer.inboundID,
		BypassedPort:      offer.port,
		BypassedProtocol:  offer.protocol,
		ISP:               offer.isp,
	}
}

// Query returns up to limit recent events matching the optional filters
// (newest first) within the last hours.
func (s *EventStore) Query(nodeId, inboundId, asn int, ispName string, hours, limit int) []ConnectionEvent {
	if hours <= 0 {
		hours = 24
	}
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	if minCutoff := time.Now().Add(-eventRetentionAge).Unix(); cutoff < minCutoff {
		cutoff = minCutoff
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]ConnectionEvent, 0, min(limit, 32))
	for i := len(s.events) - 1; i >= 0 && len(out) < limit; i-- {
		ev := s.events[i]
		if ev.Timestamp < cutoff {
			break
		}
		if nodeId >= 0 && ev.NodeId != nodeId {
			continue
		}
		if inboundId > 0 && ev.InboundId != inboundId {
			continue
		}
		if asn > 0 && ev.ASN != asn {
			continue
		}
		if asn == 0 && ispName != "" && ev.ISPName != ispName {
			continue
		}
		out = append(out, ev)
	}
	return out
}

// ParseClientApp extracts a clean, human-readable VPN client app name from a
// subscription HTTP User-Agent string.
func ParseClientApp(ua string) string {
	if ua == "" {
		return ""
	}
	type matcher struct {
		needle string
		label  string
	}
	known := []matcher{
		{"happ", "Happ"},
		{"v2rayng", "v2rayNG"},
		{"v2rayn", "v2rayN"},
		{"v2raytun", "v2RayTun"},
		{"streisand", "Streisand"},
		{"shadowrocket", "Shadowrocket"},
		{"hiddify", "Hiddify"},
		{"karing", "Karing"},
		{"flclash", "FlClash"},
		{"nekobox", "NekoBox"},
		{"nekoray", "NekoRay"},
		{"clash-verge", "Clash Verge"},
		{"clash.meta", "Clash Meta"},
		{"mihomo", "Mihomo"},
		{"clash", "Clash"},
		{"sing-box", "sing-box"},
		{"sfa/", "sing-box Android"},
		{"sfi/", "sing-box iOS"},
		{"v2box", "V2Box"},
		{"foxy", "FoXray"},
		{"foxray", "FoXray"},
		{"fair", "FairVPN"},
		{"incy", "Incy"},
		{"amnezia", "AmneziaVPN"},
		{"wireguard", "WireGuard"},
		{"napsternetv", "NapsternetV"},
		{"npv", "NPV Tunnel"},
		{"mahsang", "MahsaNG"},
		{"quantumult", "Quantumult X"},
		{"loon", "Loon"},
		{"stash", "Stash"},
		{"surge", "Surge"},
	}
	lower := toLowerASCII(ua)
	for _, m := range known {
		if containsASCII(lower, m.needle) {
			return m.label
		}
	}
	return ""
}

func toLowerASCII(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

func containsASCII(s, sub string) bool {
	if len(sub) == 0 || len(sub) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
