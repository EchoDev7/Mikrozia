package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/logger"
)

const (
	smartDnsDynamicAuthKey = "smartDnsDynamicAuth"
	smartDnsDdnsPollPeriod = 5 * time.Minute
	smartDnsMaxAuthTokens  = 200
	smartDnsMaxDdnsEntries = 50
)

// SmartDnsAuthToken represents a 1-click "Activate My IP" Magic Link for a user or console.
type SmartDnsAuthToken struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Token         string `json:"token"`
	Enabled       bool   `json:"enabled"`
	CurrentIP     string `json:"currentIp,omitempty"`
	PreviousIP    string `json:"previousIp,omitempty"`
	LastActivated int64  `json:"lastActivated,omitempty"`
	ExpiresAt     int64  `json:"expiresAt,omitempty"` // 0 = never
	HitCount      int64  `json:"hitCount"`
	CreatedAt     int64  `json:"createdAt"`
}

// SmartDnsDdnsEntry represents an auto-resolved DDNS hostname (e.g. MikroTik Cloud *.sn.mynetname.net)
// whose resolved IPv4 is automatically added to AllowedClients for both DNS and SNI Proxy.
type SmartDnsDdnsEntry struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Hostname     string `json:"hostname"`
	Enabled      bool   `json:"enabled"`
	ResolvedIP   string `json:"resolvedIp,omitempty"`
	LastResolved int64  `json:"lastResolved,omitempty"`
	LastError    string `json:"lastError,omitempty"`
}

// SmartDnsDynamicAuthState persists Magic Link tokens and DDNS entries.
type SmartDnsDynamicAuthState struct {
	Tokens      []SmartDnsAuthToken `json:"tokens"`
	DdnsEntries []SmartDnsDdnsEntry `json:"ddnsEntries"`
}

// SmartDnsActivateResult is returned when a user opens their Magic Link URL.
type SmartDnsActivateResult struct {
	Label         string `json:"label"`
	ActivatedIP   string `json:"activatedIp"`
	PreviousIP    string `json:"previousIp,omitempty"`
	Changed       bool   `json:"changed"`
	ActivatedAt   int64  `json:"activatedAt"`
	DnsServerHint string `json:"dnsServerHint,omitempty"`
}

var (
	dynamicAuthMu sync.Mutex
)

func generateRandomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *SmartDnsService) loadDynamicAuthLocked() SmartDnsDynamicAuthState {
	raw, err := s.settingService.getString(smartDnsDynamicAuthKey)
	if err != nil || strings.TrimSpace(raw) == "" {
		return SmartDnsDynamicAuthState{
			Tokens:      []SmartDnsAuthToken{},
			DdnsEntries: []SmartDnsDdnsEntry{},
		}
	}
	var st SmartDnsDynamicAuthState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return SmartDnsDynamicAuthState{
			Tokens:      []SmartDnsAuthToken{},
			DdnsEntries: []SmartDnsDdnsEntry{},
		}
	}
	if st.Tokens == nil {
		st.Tokens = []SmartDnsAuthToken{}
	}
	if st.DdnsEntries == nil {
		st.DdnsEntries = []SmartDnsDdnsEntry{}
	}
	return st
}

func (s *SmartDnsService) saveDynamicAuthLocked(st SmartDnsDynamicAuthState) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return s.settingService.saveSetting(smartDnsDynamicAuthKey, string(b))
}

// GetDynamicAuth returns all configured Magic Link tokens and DDNS entries.
func (s *SmartDnsService) GetDynamicAuth() SmartDnsDynamicAuthState {
	dynamicAuthMu.Lock()
	defer dynamicAuthMu.Unlock()
	return s.loadDynamicAuthLocked()
}

// EffectiveAllowedClients merges manual SmartDnsSettings.AllowedClients with all
// active, non-expired Magic Link IPs and enabled DDNS resolved IPs (deduplicated).
func (s *SmartDnsService) EffectiveAllowedClients(st SmartDnsSettings) []string {
	seen := make(map[string]struct{}, len(st.AllowedClients)+16)
	out := make([]string, 0, len(st.AllowedClients)+16)
	add := func(ip string) {
		v := strings.TrimSpace(ip)
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}

	for _, c := range st.AllowedClients {
		add(c)
	}

	now := time.Now().Unix()
	dynamicAuthMu.Lock()
	dyn := s.loadDynamicAuthLocked()
	dynamicAuthMu.Unlock()

	for _, tok := range dyn.Tokens {
		if !tok.Enabled || tok.CurrentIP == "" {
			continue
		}
		if tok.ExpiresAt > 0 && tok.ExpiresAt < now {
			continue
		}
		add(tok.CurrentIP)
	}
	for _, entry := range dyn.DdnsEntries {
		if !entry.Enabled || entry.ResolvedIP == "" {
			continue
		}
		add(entry.ResolvedIP)
	}
	return out
}

// syncAccessAllowlists pushes the merged EffectiveAllowedClients to both the
// running DNS engine (/control/access/set) and the built-in SNI Proxy.
func (s *SmartDnsService) syncAccessAllowlists(ctx context.Context) {
	st := s.GetSettings()
	if s.IsRunning() {
		_ = s.syncLiveConfig(st)
	}
	s.SyncSniProxyPolicy(ctx)
}

// CreateAuthToken creates a new 1-click "Activate My IP" Magic Link token.
func (s *SmartDnsService) CreateAuthToken(label string, expireDays int) (SmartDnsAuthToken, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return SmartDnsAuthToken{}, errors.New("label is required")
	}
	if len(label) > 80 {
		label = label[:80]
	}

	id, err := generateRandomHex(6)
	if err != nil {
		return SmartDnsAuthToken{}, err
	}
	tok, err := generateRandomHex(24)
	if err != nil {
		return SmartDnsAuthToken{}, err
	}

	now := time.Now().Unix()
	var exp int64
	if expireDays > 0 {
		exp = now + int64(expireDays)*86400
	}

	item := SmartDnsAuthToken{
		ID:        id,
		Label:     label,
		Token:     tok,
		Enabled:   true,
		ExpiresAt: exp,
		CreatedAt: now,
	}

	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	if len(st.Tokens) >= smartDnsMaxAuthTokens {
		dynamicAuthMu.Unlock()
		return SmartDnsAuthToken{}, fmt.Errorf("maximum number of auth tokens (%d) reached", smartDnsMaxAuthTokens)
	}
	st.Tokens = append([]SmartDnsAuthToken{item}, st.Tokens...)
	err = s.saveDynamicAuthLocked(st)
	dynamicAuthMu.Unlock()
	if err != nil {
		return SmartDnsAuthToken{}, err
	}
	return item, nil
}

// ToggleAuthToken enables or disables an existing Magic Link token and syncs allowlists.
func (s *SmartDnsService) ToggleAuthToken(ctx context.Context, id string, enabled bool) error {
	id = strings.TrimSpace(id)
	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	found := false
	for i := range st.Tokens {
		if st.Tokens[i].ID == id {
			st.Tokens[i].Enabled = enabled
			found = true
			break
		}
	}
	if !found {
		dynamicAuthMu.Unlock()
		return errors.New("auth token not found")
	}
	err := s.saveDynamicAuthLocked(st)
	dynamicAuthMu.Unlock()
	if err != nil {
		return err
	}
	s.syncAccessAllowlists(ctx)
	return nil
}

// DeleteAuthToken removes a Magic Link token and immediately revokes its IP from allowlists.
func (s *SmartDnsService) DeleteAuthToken(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	next := make([]SmartDnsAuthToken, 0, len(st.Tokens))
	found := false
	for _, t := range st.Tokens {
		if t.ID == id {
			found = true
			continue
		}
		next = append(next, t)
	}
	if !found {
		dynamicAuthMu.Unlock()
		return errors.New("auth token not found")
	}
	st.Tokens = next
	err := s.saveDynamicAuthLocked(st)
	dynamicAuthMu.Unlock()
	if err != nil {
		return err
	}
	s.syncAccessAllowlists(ctx)
	return nil
}

// ActivateMagicToken validates rawToken in constant time, binds clientIP to that token
// (replacing any previous IP), and immediately updates both DNS and SNI Proxy allowlists.
func (s *SmartDnsService) ActivateMagicToken(ctx context.Context, rawToken, clientIP string) (*SmartDnsActivateResult, error) {
	rawToken = strings.TrimSpace(rawToken)
	if len(rawToken) < 16 {
		return nil, errors.New("invalid token")
	}
	parsedIP, err := netip.ParseAddr(strings.TrimSpace(clientIP))
	if err != nil {
		return nil, errors.New("invalid client IP address")
	}
	normIP := parsedIP.Unmap().String()
	now := time.Now().Unix()

	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	matchIdx := -1
	rawBytes := []byte(rawToken)
	for i := range st.Tokens {
		cand := []byte(st.Tokens[i].Token)
		if len(cand) == len(rawBytes) && subtle.ConstantTimeCompare(cand, rawBytes) == 1 {
			matchIdx = i
			break
		}
	}
	if matchIdx < 0 {
		dynamicAuthMu.Unlock()
		return nil, errors.New("token not found")
	}
	tok := &st.Tokens[matchIdx]
	if !tok.Enabled {
		dynamicAuthMu.Unlock()
		return nil, errors.New("token is disabled")
	}
	if tok.ExpiresAt > 0 && tok.ExpiresAt < now {
		dynamicAuthMu.Unlock()
		return nil, errors.New("token has expired")
	}

	changed := tok.CurrentIP != normIP
	prevIP := tok.CurrentIP
	if changed && prevIP != "" {
		tok.PreviousIP = prevIP
	}
	tok.CurrentIP = normIP
	tok.LastActivated = now
	tok.HitCount++
	label := tok.Label

	if err := s.saveDynamicAuthLocked(st); err != nil {
		dynamicAuthMu.Unlock()
		return nil, err
	}
	dynamicAuthMu.Unlock()

	if changed {
		s.syncAccessAllowlists(ctx)
	}
	dnsSettings := s.GetSettings()
	return &SmartDnsActivateResult{
		Label:         label,
		ActivatedIP:   normIP,
		PreviousIP:    prevIP,
		Changed:       changed,
		ActivatedAt:   now,
		DnsServerHint: dnsSettings.SniProxyPublicIp,
	}, nil
}

// AddDdnsEntry registers a DDNS hostname, resolves it immediately, and updates allowlists.
func (s *SmartDnsService) AddDdnsEntry(ctx context.Context, label, hostname string) (SmartDnsDdnsEntry, error) {
	label = strings.TrimSpace(label)
	hostname = normalizeProxyHost(hostname)
	if hostname == "" || !strings.Contains(hostname, ".") || net.ParseIP(hostname) != nil {
		return SmartDnsDdnsEntry{}, errors.New("a valid DDNS hostname is required (e.g. home.sn.mynetname.net)")
	}
	if label == "" {
		label = hostname
	}

	id, err := generateRandomHex(6)
	if err != nil {
		return SmartDnsDdnsEntry{}, err
	}
	entry := SmartDnsDdnsEntry{
		ID:       id,
		Label:    label,
		Hostname: hostname,
		Enabled:  true,
	}

	resolveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	ip, rErr := s.resolveDdnsHost(resolveCtx, hostname)
	cancel()
	if rErr != nil {
		entry.LastError = rErr.Error()
	} else {
		entry.ResolvedIP = ip
		entry.LastResolved = time.Now().Unix()
	}

	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	if len(st.DdnsEntries) >= smartDnsMaxDdnsEntries {
		dynamicAuthMu.Unlock()
		return SmartDnsDdnsEntry{}, fmt.Errorf("maximum number of DDNS entries (%d) reached", smartDnsMaxDdnsEntries)
	}
	st.DdnsEntries = append([]SmartDnsDdnsEntry{entry}, st.DdnsEntries...)
	err = s.saveDynamicAuthLocked(st)
	dynamicAuthMu.Unlock()
	if err != nil {
		return SmartDnsDdnsEntry{}, err
	}

	if entry.ResolvedIP != "" {
		s.syncAccessAllowlists(ctx)
	}
	s.ensureDdnsRefreshLoop()
	return entry, nil
}

// DeleteDdnsEntry removes a DDNS entry and updates allowlists.
func (s *SmartDnsService) DeleteDdnsEntry(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	next := make([]SmartDnsDdnsEntry, 0, len(st.DdnsEntries))
	found := false
	for _, e := range st.DdnsEntries {
		if e.ID == id {
			found = true
			continue
		}
		next = append(next, e)
	}
	if !found {
		dynamicAuthMu.Unlock()
		return errors.New("DDNS entry not found")
	}
	st.DdnsEntries = next
	err := s.saveDynamicAuthLocked(st)
	dynamicAuthMu.Unlock()
	if err != nil {
		return err
	}
	s.syncAccessAllowlists(ctx)
	return nil
}

// RefreshAllDdns re-resolves all enabled DDNS hostnames and updates allowlists if any IP changed.
func (s *SmartDnsService) RefreshAllDdns(ctx context.Context) (int, error) {
	dynamicAuthMu.Lock()
	st := s.loadDynamicAuthLocked()
	entries := append([]SmartDnsDdnsEntry(nil), st.DdnsEntries...)
	dynamicAuthMu.Unlock()

	if len(entries) == 0 {
		return 0, nil
	}

	changedCount := 0
	now := time.Now().Unix()
	for i := range entries {
		if !entries[i].Enabled {
			continue
		}
		rCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		ip, err := s.resolveDdnsHost(rCtx, entries[i].Hostname)
		cancel()
		if err != nil {
			entries[i].LastError = err.Error()
			continue
		}
		entries[i].LastError = ""
		entries[i].LastResolved = now
		if entries[i].ResolvedIP != ip {
			entries[i].ResolvedIP = ip
			changedCount++
		}
	}

	dynamicAuthMu.Lock()
	cur := s.loadDynamicAuthLocked()
	byID := make(map[string]SmartDnsDdnsEntry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
	}
	for i := range cur.DdnsEntries {
		if updated, ok := byID[cur.DdnsEntries[i].ID]; ok {
			cur.DdnsEntries[i].ResolvedIP = updated.ResolvedIP
			cur.DdnsEntries[i].LastResolved = updated.LastResolved
			cur.DdnsEntries[i].LastError = updated.LastError
		}
	}
	err := s.saveDynamicAuthLocked(cur)
	dynamicAuthMu.Unlock()
	if err != nil {
		return changedCount, err
	}
	if changedCount > 0 {
		s.syncAccessAllowlists(ctx)
	}
	return changedCount, nil
}

func (s *SmartDnsService) resolveDdnsHost(ctx context.Context, hostname string) (string, error) {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(dCtx context.Context, _, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(dCtx, "udp", "1.1.1.1:53")
		},
	}
	addrs, err := resolver.LookupNetIP(ctx, "ip4", hostname)
	if err != nil || len(addrs) == 0 {
		// Fallback to 8.8.8.8:53
		resolver.Dial = func(dCtx context.Context, _, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(dCtx, "udp", "8.8.8.8:53")
		}
		addrs, err = resolver.LookupNetIP(ctx, "ip4", hostname)
		if err != nil {
			return "", err
		}
	}
	for _, a := range addrs {
		ip := a.Unmap()
		if ip.IsValid() && !ip.IsLoopback() && !ip.IsUnspecified() {
			return ip.String(), nil
		}
	}
	return "", fmt.Errorf("no IPv4 address resolved for %s", hostname)
}

// ensureDdnsRefreshLoop starts a lightweight 5-minute background refresher for DDNS entries.
func (s *SmartDnsService) ensureDdnsRefreshLoop() {
	s.ddnsLoopOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(smartDnsDdnsPollPeriod)
			defer ticker.Stop()
			for range ticker.C {
				dyn := s.GetDynamicAuth()
				hasEnabled := false
				for _, e := range dyn.DdnsEntries {
					if e.Enabled {
						hasEnabled = true
						break
					}
				}
				if !hasEnabled {
					continue
				}
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				if changed, err := s.RefreshAllDdns(ctx); err != nil {
					logger.Warning("[SmartDNS] DDNS refresh error:", err)
				} else if changed > 0 {
					logger.Infof("[SmartDNS] DDNS refreshed: %d hostname(s) updated allowlists", changed)
				}
				cancel()
			}
		}()
	})
}
