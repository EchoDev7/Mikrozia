package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/config"
	"github.com/echodev7/mikrozia/v3/internal/logger"
	webRuntime "github.com/echodev7/mikrozia/v3/internal/web/runtime"
	"github.com/echodev7/mikrozia/v3/internal/xray"

	"golang.org/x/crypto/bcrypt"
)

const (
	smartDnsSettingKey          = "smartDnsSettings"
	smartDnsCtrlSecretKey       = "smartDnsCtrlSecret"
	smartDnsPrevXrayDnsKey      = "smartDnsPrevXrayDns"
	smartDnsPrevXrayAccessKey   = "smartDnsPrevXrayAccessLog"
	smartDnsPrevFreedomStratKey = "smartDnsPrevFreedomStrategy"
	smartDnsDefaultCtrlPort     = 3153
	smartDnsCtrlUser            = "mikrozia"
	smartDnsDefaultDnsPort      = 5353
	smartDnsDefaultCacheMb      = 4
	smartDnsDefaultRateLimit    = 60
)

// SmartDnsSettings stores persistent Mikrozia Smart DNS configuration.
// Disabled by default so low-RAM MikroTik routers pay 0 MB RAM until opted in.
type SmartDnsSettings struct {
	Enabled                bool     `json:"enabled"`
	DnsPort                int      `json:"dnsPort"`
	BindXrayDns            bool     `json:"bindXrayDns"`
	Upstreams              []string `json:"upstreams"`
	UpstreamMode           string   `json:"upstreamMode"` // "fastest_addr", "parallel", "load_balance"
	CacheSizeMb            int      `json:"cacheSizeMb"`
	OptimisticCache        bool     `json:"optimisticCache"`
	RateLimit              int      `json:"rateLimit"`
	AllowedClients         []string `json:"allowedClients"`
	ActivityMonitorEnabled bool     `json:"activityMonitorEnabled"`
	QueryLogHours          int      `json:"queryLogHours"`
}

// DefaultSmartDnsSettings returns safe, MikroTik-friendly defaults (OFF by default).
func DefaultSmartDnsSettings() SmartDnsSettings {
	return SmartDnsSettings{
		Enabled:         false,
		DnsPort:         smartDnsDefaultDnsPort,
		BindXrayDns:     false,
		Upstreams:       []string{"https://dns.cloudflare.com/dns-query", "https://dns.google/dns-query", "tls://1.1.1.1"},
		UpstreamMode:    "fastest_addr",
		CacheSizeMb:     smartDnsDefaultCacheMb,
		OptimisticCache: true,
		RateLimit:       smartDnsDefaultRateLimit,
		AllowedClients: []string{
			"127.0.0.1",
			"::1",
			"10.0.0.0/8",
			"172.16.0.0/12",
			"192.168.0.0/16",
		},
		ActivityMonitorEnabled: false,
		QueryLogHours:          24,
	}
}

// SmartDnsStatus is returned by GET /panel/api/smart-dns/status.
type SmartDnsStatus struct {
	Enabled           bool             `json:"enabled"`
	Running           bool             `json:"running"`
	BinaryAvailable   bool             `json:"binaryAvailable"`
	EngineVersion     string           `json:"engineVersion,omitempty"`
	DnsPort           int              `json:"dnsPort"`
	ProtectionEnabled bool             `json:"protectionEnabled"`
	ProtectionPauseMs int64            `json:"protectionPauseMs,omitempty"`
	BindXrayDns       bool             `json:"bindXrayDns"`
	LastError         string           `json:"lastError,omitempty"`
	Stats             *SmartDnsStats   `json:"stats,omitempty"`
	Settings          SmartDnsSettings `json:"settings"`
}

// SmartDnsStats mirrors the live telemetry summary returned by the DNS engine.
type SmartDnsStats struct {
	NumDnsQueries         int64            `json:"numDnsQueries"`
	NumBlockedFiltering   int64            `json:"numBlockedFiltering"`
	NumReplacedSafebrowse int64            `json:"numReplacedSafebrowsing"`
	NumReplacedParental   int64            `json:"numReplacedParental"`
	AvgProcessingTimeMs   float64          `json:"avgProcessingTimeMs"`
	BlockedPct            float64          `json:"blockedPct"`
	TopQueriedDomains     []map[string]int `json:"topQueriedDomains"`
	TopBlockedDomains     []map[string]int `json:"topBlockedDomains"`
	TopClients            []map[string]int `json:"topClients"`
}

// SmartDnsPreset defines a 1-click Gaming / Anti-Sanction / Streaming DNS Rewrite bundle.
type SmartDnsPreset struct {
	ID      string   `json:"id"`
	NameEn  string   `json:"nameEn"`
	NameFa  string   `json:"nameFa"`
	DescEn  string   `json:"descEn"`
	DescFa  string   `json:"descFa"`
	Domains []string `json:"domains"`
}

// SmartDnsBlocklistPreset defines a curated lightweight AdBlock/Security list.
type SmartDnsBlocklistPreset struct {
	ID     string `json:"id"`
	NameEn string `json:"nameEn"`
	NameFa string `json:"nameFa"`
	URL    string `json:"url"`
}

// SmartDnsService supervises the bundled white-labeled DNS engine process
// (loopback-only control API on 127.0.0.1) and bridges Mikrozia's native API.
type SmartDnsService struct {
	mu             sync.Mutex
	cmd            *exec.Cmd
	running        bool
	ctrlPort       int
	ctrlPassword   string
	lastError      string
	httpClient     *http.Client
	settingService SettingService
}

var (
	defaultSmartDnsOnce sync.Once
	defaultSmartDns     *SmartDnsService
)

// DefaultSmartDnsService returns the process-wide Smart DNS supervisor.
func DefaultSmartDnsService() *SmartDnsService {
	defaultSmartDnsOnce.Do(func() {
		defaultSmartDns = &SmartDnsService{
			ctrlPort: smartDnsDefaultCtrlPort,
			httpClient: &http.Client{
				Timeout: 5 * time.Second,
			},
		}
	})
	return defaultSmartDns
}

// GetSettings loads persistent Smart DNS settings with safe defaults.
func (s *SmartDnsService) GetSettings() SmartDnsSettings {
	def := DefaultSmartDnsSettings()
	raw, err := s.settingService.getString(smartDnsSettingKey)
	if err != nil || strings.TrimSpace(raw) == "" {
		return def
	}
	var st SmartDnsSettings
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return def
	}
	if st.DnsPort < 1 || st.DnsPort > 65535 {
		st.DnsPort = def.DnsPort
	}
	if len(st.Upstreams) == 0 {
		st.Upstreams = def.Upstreams
	}
	switch st.UpstreamMode {
	case "fastest_addr", "parallel", "load_balance":
	default:
		st.UpstreamMode = def.UpstreamMode
	}
	if st.CacheSizeMb < 1 || st.CacheSizeMb > 64 {
		st.CacheSizeMb = def.CacheSizeMb
	}
	if st.RateLimit < 0 || st.RateLimit > 10000 {
		st.RateLimit = def.RateLimit
	}
	if len(st.AllowedClients) == 0 {
		st.AllowedClients = def.AllowedClients
	}
	if st.QueryLogHours <= 0 || st.QueryLogHours > 168 {
		st.QueryLogHours = def.QueryLogHours
	}
	return st
}

// SaveSettings validates and persists Smart DNS settings, reconciling the
// running engine and optional 1-click Xray DNS binding.
func (s *SmartDnsService) SaveSettings(in SmartDnsSettings) (SmartDnsSettings, error) {
	def := DefaultSmartDnsSettings()
	if in.DnsPort < 1 || in.DnsPort > 65535 {
		return in, errors.New("DNS port must be between 1 and 65535")
	}
	if in.CacheSizeMb < 1 || in.CacheSizeMb > 64 {
		in.CacheSizeMb = def.CacheSizeMb
	}
	if in.RateLimit < 0 || in.RateLimit > 10000 {
		in.RateLimit = def.RateLimit
	}
	switch in.UpstreamMode {
	case "fastest_addr", "parallel", "load_balance":
	default:
		in.UpstreamMode = def.UpstreamMode
	}
	cleanUpstreams := make([]string, 0, len(in.Upstreams))
	for _, u := range in.Upstreams {
		if t := strings.TrimSpace(u); t != "" {
			cleanUpstreams = append(cleanUpstreams, t)
		}
	}
	if len(cleanUpstreams) == 0 {
		cleanUpstreams = def.Upstreams
	}
	in.Upstreams = cleanUpstreams

	cleanAllowed := make([]string, 0, len(in.AllowedClients))
	for _, c := range in.AllowedClients {
		if t := strings.TrimSpace(c); t != "" {
			cleanAllowed = append(cleanAllowed, t)
		}
	}
	// Never allow an empty allowed_clients list on a RouterOS/CHR host (prevents Open DNS Resolver DDoS).
	if len(cleanAllowed) == 0 {
		cleanAllowed = def.AllowedClients
	}
	in.AllowedClients = cleanAllowed
	if in.QueryLogHours <= 0 || in.QueryLogHours > 168 {
		in.QueryLogHours = def.QueryLogHours
	}

	prev := s.GetSettings()
	b, err := json.Marshal(in)
	if err != nil {
		return in, err
	}
	if err := s.settingService.saveSetting(smartDnsSettingKey, string(b)); err != nil {
		return in, err
	}

	if in.Enabled {
		if !s.IsRunning() || prev.DnsPort != in.DnsPort {
			if err := s.Restart(); err != nil {
				return in, err
			}
		} else {
			_ = s.syncLiveConfig(in)
		}
	} else if s.IsRunning() {
		s.Stop()
	}

	if prev.BindXrayDns != in.BindXrayDns || (in.BindXrayDns && in.Enabled) {
		if err := s.syncXrayDns(in.BindXrayDns && in.Enabled, in.DnsPort); err != nil {
			logger.Warning("[SmartDNS] syncXrayDns failed:", err)
		}
	}
	if prev.ActivityMonitorEnabled != in.ActivityMonitorEnabled {
		if err := s.syncXrayAccessLog(in.ActivityMonitorEnabled); err != nil {
			logger.Warning("[SmartDNS] syncXrayAccessLog failed:", err)
		}
	}
	return in, nil
}

// ResolveBinaryPath locates the bundled immutable DNS engine binary for this arch.
func (s *SmartDnsService) ResolveBinaryPath() string {
	arch := runtime.GOARCH
	name := "mikrozia-dns-linux-" + arch
	candidates := []string{
		filepath.Join("/app/bin", name),
		filepath.Join("bin", name),
		filepath.Join("build/bin", name),
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

func (s *SmartDnsService) workDir() string {
	base := config.GetDBFolderPath()
	if strings.TrimSpace(base) == "" {
		base = "/etc/x-ui"
	}
	return filepath.Join(base, "dns")
}

func (s *SmartDnsService) ensureCtrlPassword() (string, error) {
	if s.ctrlPassword != "" {
		return s.ctrlPassword, nil
	}
	if existing, err := s.settingService.getString(smartDnsCtrlSecretKey); err == nil && len(strings.TrimSpace(existing)) >= 16 {
		s.ctrlPassword = strings.TrimSpace(existing)
		return s.ctrlPassword, nil
	}
	raw := make([]byte, 18)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	pw := hex.EncodeToString(raw)
	if err := s.settingService.saveSetting(smartDnsCtrlSecretKey, pw); err != nil {
		return "", err
	}
	s.ctrlPassword = pw
	return pw, nil
}

// StartIfEnabled starts the DNS engine at panel boot only when explicitly enabled.
func (s *SmartDnsService) StartIfEnabled() {
	st := s.GetSettings()
	if st.ActivityMonitorEnabled {
		if err := s.syncXrayAccessLog(true); err != nil {
			logger.Warning("[SmartDNS] startup syncXrayAccessLog failed:", err)
		}
	}
	if !st.Enabled {
		return
	}
	if err := s.Start(); err != nil {
		logger.Warning("[SmartDNS] startup failed:", err)
		return
	}
	if st.BindXrayDns {
		if err := s.syncXrayDns(true, st.DnsPort); err != nil {
			logger.Warning("[SmartDNS] startup syncXrayDns failed:", err)
		}
	}
}

// IsRunning reports whether the supervised DNS engine child process is active.
func (s *SmartDnsService) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running && s.cmd != nil && s.cmd.Process != nil
}

// Start launches the DNS engine with loopback-only control API and persistent config.
func (s *SmartDnsService) Start() error {
	s.mu.Lock()
	if s.running && s.cmd != nil && s.cmd.Process != nil {
		s.mu.Unlock()
		return nil
	}
	bin := s.ResolveBinaryPath()
	if bin == "" {
		s.lastError = "DNS engine binary is not installed in this environment"
		s.mu.Unlock()
		return errors.New(s.lastError)
	}
	st := s.GetSettings()
	pw, err := s.ensureCtrlPassword()
	if err != nil {
		s.lastError = err.Error()
		s.mu.Unlock()
		return err
	}
	dir := s.workDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		s.lastError = err.Error()
		s.mu.Unlock()
		return err
	}
	cfgPath := filepath.Join(dir, "config.yaml")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		if err := writeInitialSmartDnsConfig(cfgPath, s.ctrlPort, pw, st); err != nil {
			s.lastError = err.Error()
			s.mu.Unlock()
			return err
		}
	}

	ctrlAddr := fmt.Sprintf("127.0.0.1:%d", s.ctrlPort)
	cmd := exec.CommandContext(
		context.Background(),
		bin,
		"--no-check-update",
		"--no-permcheck",
		"--config", cfgPath,
		"--work-dir", dir,
		"--web-addr", ctrlAddr,
	)
	var stderrBuf smartDnsStderrBuf
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		s.lastError = err.Error()
		s.mu.Unlock()
		return err
	}
	s.cmd = cmd
	s.running = true
	s.lastError = ""
	s.mu.Unlock()

	go func(c *exec.Cmd, eb *smartDnsStderrBuf) {
		waitErr := c.Wait()
		s.mu.Lock()
		if s.cmd == c {
			s.running = false
			s.cmd = nil
			if waitErr != nil {
				msg := waitErr.Error()
				if detail := strings.TrimSpace(eb.String()); detail != "" {
					msg = msg + ": " + detail
				}
				s.lastError = msg
				logger.Warning("[SmartDNS] exited:", msg)
			}
		}
		s.mu.Unlock()
	}(cmd, &stderrBuf)

	// Wait briefly for loopback control API readiness, then sync live settings.
	dialer := &net.Dialer{Timeout: 200 * time.Millisecond}
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if !s.IsRunning() {
			s.mu.Lock()
			errMsg := s.lastError
			s.mu.Unlock()
			if errMsg == "" {
				errMsg = "Smart DNS process exited unexpectedly"
			}
			return errors.New(errMsg)
		}
		conn, dErr := dialer.DialContext(context.Background(), "tcp", ctrlAddr)
		if dErr == nil {
			_ = conn.Close()
			_ = s.syncLiveConfig(st)
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	logger.Infof("[SmartDNS] started on port %d", st.DnsPort)
	return nil
}

type smartDnsStderrBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *smartDnsStderrBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	const maxBytes = 4096
	if l.buf.Len() < maxBytes {
		rem := maxBytes - l.buf.Len()
		if len(p) > rem {
			_, _ = l.buf.Write(p[:rem])
		} else {
			_, _ = l.buf.Write(p)
		}
	}
	return len(p), nil
}

func (l *smartDnsStderrBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// Stop terminates the supervised DNS engine gracefully.
func (s *SmartDnsService) Stop() {
	s.mu.Lock()
	cmd := s.cmd
	s.cmd = nil
	s.running = false
	s.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

// Restart restarts the DNS engine process.
func (s *SmartDnsService) Restart() error {
	s.Stop()
	time.Sleep(150 * time.Millisecond)
	return s.Start()
}

func writeInitialSmartDnsConfig(cfgPath string, ctrlPort int, password string, st SmartDnsSettings) error {
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	var upstreamsYAML strings.Builder
	for _, u := range st.Upstreams {
		upstreamsYAML.WriteString("    - ")
		upstreamsYAML.WriteString(u)
		upstreamsYAML.WriteString("\n")
	}
	var allowedYAML strings.Builder
	for _, c := range st.AllowedClients {
		allowedYAML.WriteString("    - ")
		allowedYAML.WriteString(c)
		allowedYAML.WriteString("\n")
	}
	yaml := fmt.Sprintf(`http:
  pprof:
    port: 6060
    enabled: false
  address: 127.0.0.1:%d
  session_ttl: 720h
users:
  - name: %s
    password: %s
dns:
  bind_hosts:
    - 0.0.0.0
  port: %d
  protection_enabled: true
  filtering_enabled: true
  blocking_mode: default
  ratelimit: %d
  upstream_dns:
%s  bootstrap_dns:
    - 1.1.1.1
    - 8.8.8.8
  upstream_mode: %s
  cache_size: %d
  cache_ttl_min: 60
  cache_ttl_max: 86400
  cache_optimistic: %t
  allowed_clients:
%s  use_private_ptr_resolvers: false
tls:
  enabled: false
querylog:
  enabled: true
  file_enabled: false
  interval: %dh
  size_memory: 1000
statistics:
  enabled: true
  interval: 24h
dhcp:
  enabled: false
schema_version: 29
`,
		ctrlPort,
		smartDnsCtrlUser,
		string(hashBytes),
		st.DnsPort,
		st.RateLimit,
		upstreamsYAML.String(),
		st.UpstreamMode,
		st.CacheSizeMb*1024*1024,
		st.OptimisticCache,
		allowedYAML.String(),
		st.QueryLogHours,
	)
	return os.WriteFile(cfgPath, []byte(yaml), 0o600)
}

func (s *SmartDnsService) controlRequest(ctx context.Context, method, path string, body any) ([]byte, error) {
	if !s.IsRunning() {
		return nil, errors.New("Smart DNS engine is not running")
	}
	pw, err := s.ensureCtrlPassword()
	if err != nil {
		return nil, err
	}
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(b)
	}
	endpoint := fmt.Sprintf("http://127.0.0.1:%d/control%s", s.ctrlPort, path)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		return nil, err
	}
	auth := base64.StdEncoding.EncodeToString([]byte(smartDnsCtrlUser + ":" + pw))
	req.Header.Set("Authorization", "Basic "+auth)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(data))
		if msg == "" {
			msg = resp.Status
		}
		return nil, fmt.Errorf("DNS engine error (%d): %s", resp.StatusCode, msg)
	}
	return data, nil
}

func (s *SmartDnsService) syncLiveConfig(st SmartDnsSettings) error {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	_, err1 := s.controlRequest(ctx, http.MethodPost, "/dns_config", map[string]any{
		"upstream_dns":     st.Upstreams,
		"upstream_mode":    st.UpstreamMode,
		"cache_size":       st.CacheSizeMb * 1024 * 1024,
		"cache_optimistic": st.OptimisticCache,
		"ratelimit":        st.RateLimit,
	})
	_, err2 := s.controlRequest(ctx, http.MethodPost, "/access/set", map[string]any{
		"allowed_clients":    st.AllowedClients,
		"disallowed_clients": []string{},
		"blocked_hosts":      []string{"version.bind", "id.server", "hostname.bind"},
	})
	if err1 != nil {
		return err1
	}
	return err2
}

// syncXrayDns wires or restores Xray's template DNS servers AND sets the primary
// freedom outbound's settings.domainStrategy to "UseIP" so Xray-core routes VPN
// client domain lookups through 127.0.0.1:<dnsPort> instead of /etc/resolv.conf.
func (s *SmartDnsService) syncXrayDns(enable bool, dnsPort int) error {
	tplRaw, err := s.settingService.GetXrayConfigTemplate()
	if err != nil || strings.TrimSpace(tplRaw) == "" {
		return nil
	}
	var tpl map[string]any
	if err := json.Unmarshal([]byte(tplRaw), &tpl); err != nil {
		return err
	}
	dnsObj, _ := tpl["dns"].(map[string]any)
	if dnsObj == nil {
		dnsObj = map[string]any{}
	}
	outbounds, _ := tpl["outbounds"].([]any)
	findFreedom := func() map[string]any {
		for _, item := range outbounds {
			ob, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if proto, _ := ob["protocol"].(string); strings.EqualFold(proto, "freedom") {
				return ob
			}
		}
		return nil
	}

	if enable {
		if prev, err := s.settingService.getString(smartDnsPrevXrayDnsKey); err != nil || prev == "" {
			if existingServers, ok := dnsObj["servers"]; ok {
				if pb, mErr := json.Marshal(existingServers); mErr == nil {
					_ = s.settingService.saveSetting(smartDnsPrevXrayDnsKey, string(pb))
				}
			}
		}
		// Use Xray's "tcp+local://" scheme so DNS queries dial 127.0.0.1:<port>
		// directly over loopback without entering Xray's router (where geoip:private
		// -> block would drop plain 127.0.0.1 UDP DNS!). Keep "localhost" as a
		// safety fallback so VPN internet never breaks if the DNS engine stops.
		dnsObj["servers"] = []any{
			fmt.Sprintf("tcp+local://127.0.0.1:%d", dnsPort),
			"localhost",
		}
		dnsObj["queryStrategy"] = "UseIP"
		tpl["dns"] = dnsObj

		if freedom := findFreedom(); freedom != nil {
			settingsObj, _ := freedom["settings"].(map[string]any)
			if settingsObj == nil {
				settingsObj = map[string]any{}
			}
			curStrat, _ := settingsObj["domainStrategy"].(string)
			if prevStrat, pErr := s.settingService.getString(smartDnsPrevFreedomStratKey); pErr != nil || prevStrat == "" {
				if curStrat == "" {
					_ = s.settingService.saveSetting(smartDnsPrevFreedomStratKey, "__empty__")
				} else {
					_ = s.settingService.saveSetting(smartDnsPrevFreedomStratKey, curStrat)
				}
			}
			settingsObj["domainStrategy"] = "UseIP"
			freedom["settings"] = settingsObj
		}
	} else {
		if prev, err := s.settingService.getString(smartDnsPrevXrayDnsKey); err == nil && prev != "" {
			var restored any
			if json.Unmarshal([]byte(prev), &restored) == nil {
				dnsObj["servers"] = restored
				tpl["dns"] = dnsObj
			}
			_ = s.settingService.saveSetting(smartDnsPrevXrayDnsKey, "")
		}
		if freedom := findFreedom(); freedom != nil {
			if prevStrat, pErr := s.settingService.getString(smartDnsPrevFreedomStratKey); pErr == nil && prevStrat != "" {
				settingsObj, _ := freedom["settings"].(map[string]any)
				if settingsObj != nil {
					if prevStrat == "__empty__" {
						delete(settingsObj, "domainStrategy")
					} else {
						settingsObj["domainStrategy"] = prevStrat
					}
					freedom["settings"] = settingsObj
				}
				_ = s.settingService.saveSetting(smartDnsPrevFreedomStratKey, "")
			}
		}
	}
	out, err := json.MarshalIndent(tpl, "", "  ")
	if err != nil {
		return err
	}
	if string(out) == strings.TrimSpace(tplRaw) {
		return nil
	}
	if err := s.settingService.saveSetting("xrayTemplateConfig", string(out)); err != nil {
		return err
	}
	(&XrayService{}).SetToNeedRestart()
	return nil
}

// syncXrayAccessLog enables a RAM-only /tmp/xray-access.log when the opt-in
// client activity monitor is turned ON and Xray is currently access-log-free,
// restoring the previous setting when turned OFF.
func (s *SmartDnsService) syncXrayAccessLog(enable bool) error {
	tplRaw, err := s.settingService.GetXrayConfigTemplate()
	if err != nil || strings.TrimSpace(tplRaw) == "" {
		return nil
	}
	var tpl map[string]any
	if err := json.Unmarshal([]byte(tplRaw), &tpl); err != nil {
		return err
	}
	logObj, _ := tpl["log"].(map[string]any)
	if logObj == nil {
		logObj = map[string]any{}
	}
	if enable {
		cur, _ := logObj["access"].(string)
		if strings.TrimSpace(cur) == "" || strings.EqualFold(strings.TrimSpace(cur), "none") {
			_ = s.settingService.saveSetting(smartDnsPrevXrayAccessKey, cur)
			logObj["access"] = "/tmp/xray-access.log"
			tpl["log"] = logObj
		} else {
			return nil
		}
	} else {
		cur, _ := logObj["access"].(string)
		if cur != "/tmp/xray-access.log" {
			return nil
		}
		prev, _ := s.settingService.getString(smartDnsPrevXrayAccessKey)
		if prev == "" {
			prev = "none"
		}
		logObj["access"] = prev
		tpl["log"] = logObj
		_ = s.settingService.saveSetting(smartDnsPrevXrayAccessKey, "")
	}
	out, err := json.MarshalIndent(tpl, "", "  ")
	if err != nil {
		return err
	}
	if err := s.settingService.saveSetting("xrayTemplateConfig", string(out)); err != nil {
		return err
	}
	(&XrayService{}).SetToNeedRestart()
	return nil
}

// GetStatus returns full live engine status, stats, and settings.
func (s *SmartDnsService) GetStatus(ctx context.Context) *SmartDnsStatus {
	st := s.GetSettings()
	bin := s.ResolveBinaryPath()
	s.mu.Lock()
	running := s.running && s.cmd != nil && s.cmd.Process != nil
	lastErr := s.lastError
	s.mu.Unlock()

	res := &SmartDnsStatus{
		Enabled:         st.Enabled,
		Running:         running,
		BinaryAvailable: bin != "",
		DnsPort:         st.DnsPort,
		BindXrayDns:     st.BindXrayDns,
		LastError:       lastErr,
		Settings:        st,
	}
	if !running {
		return res
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/status", nil); err == nil {
		var cs struct {
			Version               string `json:"version"`
			ProtectionEnabled     bool   `json:"protection_enabled"`
			ProtectionDisabledDur int64  `json:"protection_disabled_duration"`
			Running               bool   `json:"running"`
		}
		if json.Unmarshal(raw, &cs) == nil {
			res.EngineVersion = cs.Version
			res.ProtectionEnabled = cs.ProtectionEnabled
			res.ProtectionPauseMs = cs.ProtectionDisabledDur
		}
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/stats", nil); err == nil {
		var rs struct {
			NumDnsQueries         int64            `json:"num_dns_queries"`
			NumBlockedFiltering   int64            `json:"num_blocked_filtering"`
			NumReplacedSafebrowse int64            `json:"num_replaced_safebrowsing"`
			NumReplacedParental   int64            `json:"num_replaced_parental"`
			AvgProcessingTime     float64          `json:"avg_processing_time"`
			TopQueriedDomains     []map[string]int `json:"top_queried_domains"`
			TopBlockedDomains     []map[string]int `json:"top_blocked_domains"`
			TopClients            []map[string]int `json:"top_clients"`
		}
		if json.Unmarshal(raw, &rs) == nil {
			pct := 0.0
			if rs.NumDnsQueries > 0 {
				pct = float64(rs.NumBlockedFiltering) * 100.0 / float64(rs.NumDnsQueries)
			}
			res.Stats = &SmartDnsStats{
				NumDnsQueries:         rs.NumDnsQueries,
				NumBlockedFiltering:   rs.NumBlockedFiltering,
				NumReplacedSafebrowse: rs.NumReplacedSafebrowse,
				NumReplacedParental:   rs.NumReplacedParental,
				AvgProcessingTimeMs:   rs.AvgProcessingTime * 1000.0,
				BlockedPct:            pct,
				TopQueriedDomains:     rs.TopQueriedDomains,
				TopBlockedDomains:     rs.TopBlockedDomains,
				TopClients:            rs.TopClients,
			}
		}
	}
	return res
}

// SetProtection enables or pauses DNS filtering (durationMs=0 for indefinite).
func (s *SmartDnsService) SetProtection(ctx context.Context, enabled bool, durationMs int64) error {
	payload := map[string]any{"enabled": enabled}
	if !enabled && durationMs > 0 {
		payload["duration"] = durationMs
	}
	_, err := s.controlRequest(ctx, http.MethodPost, "/protection", payload)
	return err
}

// ClearCache flushes the in-memory DNS cache.
func (s *SmartDnsService) ClearCache(ctx context.Context) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/cache_clear", nil)
	return err
}

// TestUpstreams validates upstream DoH/DoT/UDP servers via the DNS engine.
func (s *SmartDnsService) TestUpstreams(ctx context.Context, upstreams []string) (map[string]string, error) {
	raw, err := s.controlRequest(ctx, http.MethodPost, "/test_upstream_dns", map[string]any{
		"upstream_dns":  upstreams,
		"bootstrap_dns": []string{"1.1.1.1", "8.8.8.8"},
	})
	if err != nil {
		return nil, err
	}
	var out map[string]string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetFiltering returns active blocklists, custom rules, and curated presets.
func (s *SmartDnsService) GetFiltering(ctx context.Context) (map[string]any, error) {
	out := map[string]any{
		"presets": GetSmartDnsBlocklistPresets(),
	}
	if !s.IsRunning() {
		out["enabled"] = false
		out["filters"] = []any{}
		out["user_rules"] = []string{}
		return out, nil
	}
	raw, err := s.controlRequest(ctx, http.MethodGet, "/filtering/status", nil)
	if err != nil {
		return nil, err
	}
	var st map[string]any
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, err
	}
	st["presets"] = GetSmartDnsBlocklistPresets()
	return st, nil
}

func (s *SmartDnsService) AddBlocklist(ctx context.Context, name, listURL string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/add_url", map[string]any{
		"name":      strings.TrimSpace(name),
		"url":       strings.TrimSpace(listURL),
		"whitelist": false,
	})
	return err
}

func (s *SmartDnsService) RemoveBlocklist(ctx context.Context, listURL string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/remove_url", map[string]any{
		"url":       strings.TrimSpace(listURL),
		"whitelist": false,
	})
	return err
}

func (s *SmartDnsService) ToggleBlocklist(ctx context.Context, name, listURL string, enabled bool) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/set_url", map[string]any{
		"url":       strings.TrimSpace(listURL),
		"whitelist": false,
		"data": map[string]any{
			"name":    strings.TrimSpace(name),
			"url":     strings.TrimSpace(listURL),
			"enabled": enabled,
		},
	})
	return err
}

func (s *SmartDnsService) RefreshBlocklists(ctx context.Context) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/refresh", map[string]any{"whitelist": false})
	return err
}

func (s *SmartDnsService) SetCustomRules(ctx context.Context, rules []string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/set_rules", map[string]any{"rules": rules})
	return err
}

func (s *SmartDnsService) CheckHost(ctx context.Context, host string) (map[string]any, error) {
	q := "/filtering/check_host?name=" + url.QueryEscape(strings.TrimSpace(host))
	raw, err := s.controlRequest(ctx, http.MethodGet, q, nil)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetRewrites returns active DNS rewrite rules plus 1-click Smart DNS presets.
func (s *SmartDnsService) GetRewrites(ctx context.Context) (map[string]any, error) {
	res := map[string]any{
		"presets": GetSmartDnsPresets(),
		"rules":   []any{},
	}
	if !s.IsRunning() {
		return res, nil
	}
	raw, err := s.controlRequest(ctx, http.MethodGet, "/rewrite/list", nil)
	if err != nil {
		return nil, err
	}
	var rules []any
	if err := json.Unmarshal(raw, &rules); err != nil {
		return nil, err
	}
	res["rules"] = rules
	return res, nil
}

func (s *SmartDnsService) AddRewrite(ctx context.Context, domain, answer string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/rewrite/add", map[string]any{
		"domain": strings.TrimSpace(domain),
		"answer": strings.TrimSpace(answer),
	})
	return err
}

func (s *SmartDnsService) DeleteRewrite(ctx context.Context, domain, answer string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/rewrite/delete", map[string]any{
		"domain": strings.TrimSpace(domain),
		"answer": strings.TrimSpace(answer),
	})
	return err
}

// ApplyPreset adds all domains in a 1-click Smart DNS preset pointing to targetIP.
func (s *SmartDnsService) ApplyPreset(ctx context.Context, presetID, targetIP string) (int, error) {
	targetIP = strings.TrimSpace(targetIP)
	if net.ParseIP(targetIP) == nil {
		return 0, errors.New("target IP must be a valid IPv4/IPv6 address")
	}
	var preset *SmartDnsPreset
	for _, p := range GetSmartDnsPresets() {
		if p.ID == presetID {
			cp := p
			preset = &cp
			break
		}
	}
	if preset == nil {
		return 0, fmt.Errorf("unknown preset: %s", presetID)
	}
	added := 0
	for _, d := range preset.Domains {
		if err := s.AddRewrite(ctx, d, targetIP); err == nil {
			added++
		}
	}
	return added, nil
}

// GetQueryLog retrieves recent DNS queries and optionally feeds them into the
// RAM-only DomainActivityStore when activity monitoring is enabled.
func (s *SmartDnsService) GetQueryLog(ctx context.Context, search string, limit int) (map[string]any, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if !s.IsRunning() {
		return map[string]any{"data": []any{}}, nil
	}
	q := fmt.Sprintf("/querylog?limit=%d", limit)
	if strings.TrimSpace(search) != "" {
		q += "&search=" + url.QueryEscape(strings.TrimSpace(search))
	}
	raw, err := s.controlRequest(ctx, http.MethodGet, q, nil)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SmartDnsService) ClearQueryLog(ctx context.Context) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/querylog_clear", nil)
	return err
}

// GetClientActivity returns per-client visited sites and normalized apps from
// the RAM-only ring buffer (ingesting fresh Xray access log lines if enabled).
// Loopback (127.0.0.1 / ::1) DNS queries from Xray itself are NEVER recorded as
// anonymous "127.0.0.1" rows; instead their blocked status enriches real named
// client events, and only non-loopback LAN/Smart-DNS clients are recorded directly.
func (s *SmartDnsService) GetClientActivity(ctx context.Context, email string, hours int) *DomainActivityResponse {
	st := s.GetSettings()
	store := DefaultDomainActivityStore()
	blockedDomains := make(map[string]bool)
	if st.ActivityMonitorEnabled {
		// Map AmneziaWG peer tunnel IPs (AllowedIPs) -> username so WireGuard/AWG
		// clients querying Smart DNS are attributed by name instead of raw IP.
		awgIPToEmail := amneziawgPeerIPMap()
		// Step 1: Inspect Smart DNS querylog FIRST so Layer-1 IP -> Domain
		// answer mappings are populated before ingesting raw-IP Xray log lines.
		if s.IsRunning() {
			if raw, err := s.controlRequest(ctx, http.MethodGet, "/stats", nil); err == nil {
				var stRes struct {
					TopBlockedDomains []map[string]int `json:"top_blocked_domains"`
				}
				if json.Unmarshal(raw, &stRes) == nil {
					for _, entry := range stRes.TopBlockedDomains {
						for dom := range entry {
							if normDom := normalizeActivityDomain(dom); normDom != "" {
								blockedDomains[normDom] = true
							}
						}
					}
				}
			}
			if raw, err := s.controlRequest(ctx, http.MethodGet, "/querylog?limit=200", nil); err == nil {
				var ql struct {
					Data []struct {
						Time     string `json:"time"`
						Client   string `json:"client"`
						Reason   string `json:"reason"`
						Question struct {
							Name string `json:"name"`
						} `json:"question"`
						Answer []struct {
							Type  string `json:"type"`
							Value string `json:"value"`
						} `json:"answer"`
					} `json:"data"`
				}
				if json.Unmarshal(raw, &ql) == nil {
					for _, item := range ql.Data {
						for _, ans := range item.Answer {
							if ans.Type == "A" || ans.Type == "AAAA" {
								store.LearnIPDomain(ans.Value, item.Question.Name)
							}
						}
						blocked := strings.HasPrefix(item.Reason, "Filtered")
						normDom := normalizeActivityDomain(item.Question.Name)
						if blocked && normDom != "" {
							blockedDomains[normDom] = true
						}
						ip := strings.TrimSpace(item.Client)
						if ip == "" || ip == "127.0.0.1" || ip == "::1" || ip == "localhost" {
							continue
						}
						ts := time.Now().Unix()
						if parsed, pErr := time.Parse(time.RFC3339Nano, item.Time); pErr == nil {
							ts = parsed.Unix()
						}
						mappedEmail := awgIPToEmail[ip]
						store.Record(mappedEmail, ip, item.Question.Name, "dns", blocked, ts)
					}
				}
			}
		}
		// Step 2: Ingest local Xray access log (now enriched with Layer 1/2/3 IP resolution).
		if logPath, err := xray.GetAccessLogPath(); err == nil && strings.TrimSpace(logPath) != "" && logPath != "none" {
			store.IngestXrayAccessLog(logPath)
		} else {
			store.IngestXrayAccessLog("/tmp/xray-access.log")
		}
		// Step 3: Pull RAM-only named client activity from online remote nodes (e.g. Sweden node).
		s.pullRemoteNodeActivity(ctx, store, hours)
	}
	resp := store.Query(st.ActivityMonitorEnabled, email, hours, 100)
	if len(blockedDomains) > 0 && resp != nil {
		for i := range resp.Domains {
			if blockedDomains[resp.Domains[i].Domain] {
				resp.Domains[i].Blocked = true
			}
		}
	}
	return resp
}

// amneziawgPeerIPMap builds a lookup from each AmneziaWG peer's tunnel IP
// (AllowedIPs without CIDR prefix) to its client email for Smart DNS attribution.
func amneziawgPeerIPMap() map[string]string {
	peers := amneziawgLogActivity()
	if len(peers) == 0 {
		return nil
	}
	out := make(map[string]string, len(peers))
	for _, p := range peers {
		email := strings.TrimSpace(p.Email)
		if email == "" || strings.TrimSpace(p.AllowedIPs) == "" {
			continue
		}
		for _, part := range strings.Split(p.AllowedIPs, ",") {
			cidr := strings.TrimSpace(part)
			if cidr == "" {
				continue
			}
			if ip, _, err := net.ParseCIDR(cidr); err == nil {
				out[ip.String()] = email
			} else if ip := net.ParseIP(cidr); ip != nil {
				out[ip.String()] = email
			}
		}
	}
	return out
}

// ExportNodeActivity returns local named domain activity events for Master
// multi-node aggregation (called via node-sync scope).
func (s *SmartDnsService) ExportNodeActivity(hours int) []DomainActivityEvent {
	store := DefaultDomainActivityStore()
	if logPath, err := xray.GetAccessLogPath(); err == nil && strings.TrimSpace(logPath) != "" && logPath != "none" {
		store.IngestXrayAccessLog(logPath)
	} else {
		store.IngestXrayAccessLog("/tmp/xray-access.log")
	}
	return store.SnapshotEvents(hours, 300)
}

func (s *SmartDnsService) pullRemoteNodeActivity(ctx context.Context, store *DomainActivityStore, hours int) {
	nodeSvc := &NodeService{}
	nodes, err := nodeSvc.GetAll()
	if err != nil || len(nodes) == 0 {
		return
	}
	for _, n := range nodes {
		if !n.Enable || n.Status == "offline" {
			continue
		}
		nctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		var raw json.RawMessage
		var fetchErr error
		if n.OutboundTag == "" {
			raw, fetchErr = webRuntime.NewRemote(n, nil).FetchSmartDnsNodeActivity(nctx, hours)
		} else {
			nodeSvc.withOutboundBridge(n.Id, n.OutboundTag, func(proxyURL string) {
				raw, fetchErr = webRuntime.NewRemote(n, staticEgressResolver(proxyURL)).FetchSmartDnsNodeActivity(nctx, hours)
			})
		}
		cancel()
		if fetchErr != nil || len(raw) == 0 {
			continue
		}
		var evs []DomainActivityEvent
		if json.Unmarshal(raw, &evs) == nil {
			for _, ev := range evs {
				if ev.ClientEmail != "" {
					store.Record(ev.ClientEmail, ev.ClientIP, ev.Domain, "vpn", ev.Blocked, ev.Timestamp)
				}
			}
		}
	}
}

// GetSmartDnsPresets returns curated 1-click Gaming/AI/Streaming Smart DNS presets.
func GetSmartDnsPresets() []SmartDnsPreset {
	return []SmartDnsPreset{
		{
			ID:      "ps5",
			NameEn:  "PlayStation / PSN (PS4 & PS5)",
			NameFa:  "پلی\u200cاستیشن / PSN (PS4 و PS5)",
			DescEn:  "Routes PlayStation Network login, store, and game download domains.",
			DescFa:  "مسیردهی دامنه\u200cهای لاگین، استور و دانلود بازی PlayStation Network.",
			Domains: []string{"*.playstation.net", "*.playstation.com", "*.sonyentertainmentnetwork.com"},
		},
		{
			ID:      "xbox",
			NameEn:  "Xbox Live",
			NameFa:  "ایکس\u200cباکس لایو (Xbox Live)",
			DescEn:  "Routes Xbox Live authentication and multiplayer matchmaking domains.",
			DescFa:  "مسیردهی دامنه\u200cهای احراز هویت و آنلاین بازی Xbox Live.",
			Domains: []string{"*.xboxlive.com", "*.xbox.com", "login.live.com"},
		},
		{
			ID:     "gaming",
			NameEn: "PC Gaming Launchers (Steam / Epic / EA / Battle.net)",
			NameFa: "لانچرهای بازی (Steam / Epic / EA / Battle.net)",
			DescEn: "Routes popular PC gaming store and anti-cheat/login domains.",
			DescFa: "مسیردهی دامنه\u200cهای لانچرهای محبوب بازی کامپیوتری.",
			Domains: []string{
				"*.steampowered.com",
				"*.steamcommunity.com",
				"*.steamstatic.com",
				"*.battle.net",
				"*.epicgames.com",
				"*.ea.com",
				"*.riotgames.com",
			},
		},
		{
			ID:      "ai",
			NameEn:  "AI & Developer Tools (OpenAI / Claude / Docker)",
			NameFa:  "هوش مصنوعی و برنامه\u200cنویسی (OpenAI / Claude / Docker)",
			DescEn:  "Routes ChatGPT, Claude, and container registry domains.",
			DescFa:  "مسیردهی دامنه\u200cهای ChatGPT، Claude و ریجستری داکر.",
			Domains: []string{"*.openai.com", "*.chatgpt.com", "*.claude.ai", "*.anthropic.com", "registry-1.docker.io"},
		},
		{
			ID:      "streaming",
			NameEn:  "Smart TV & Streaming (Spotify / Twitch / Netflix)",
			NameFa:  "تلویزیون هوشمند و استریم (Spotify / Twitch / Netflix)",
			DescEn:  "Routes streaming media domains for Smart TVs without VPN apps.",
			DescFa:  "مسیردهی دامنه\u200cهای استریم برای تلویزیون هوشمند بدون نیاز به اپلیکیشن VPN.",
			Domains: []string{"*.spotify.com", "*.twitch.tv", "*.netflix.com"},
		},
	}
}

// GetSmartDnsBlocklistPresets returns lightweight, MikroTik-safe curated blocklists.
func GetSmartDnsBlocklistPresets() []SmartDnsBlocklistPreset {
	return []SmartDnsBlocklistPreset{
		{
			ID:     "oisd-small",
			NameEn: "OISD Small (Recommended for MikroTik)",
			NameFa: "OISD سبک (پیشنهادی برای میکروتیک)",
			URL:    "https://small.oisd.nl/",
		},
		{
			ID:     "adguard-dns",
			NameEn: "Standard Ads & Trackers Filter",
			NameFa: "فیلتر استاندارد تبلیغات و ردیاب\u200cها",
			URL:    "https://adguardteam.github.io/HostlistsRegistry/assets/filter_1.txt",
		},
		{
			ID:     "hagezi-light",
			NameEn: "HaGeZi Multi LIGHT (Zero False Positives)",
			NameFa: "HaGeZi سبک (بدون خطای مثبت)",
			URL:    "https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/adblock/light.txt",
		},
		{
			ID:     "malware-shield",
			NameEn: "Malware & Phishing Shield",
			NameFa: "سپر بدافزار و فیشینگ",
			URL:    "https://adguardteam.github.io/HostlistsRegistry/assets/filter_11.txt",
		},
	}
}
