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
	BootstrapDns           []string `json:"bootstrapDns"`
	FallbackDns            []string `json:"fallbackDns"`
	UpstreamMode           string   `json:"upstreamMode"` // "fastest_addr", "parallel", "load_balance"
	UpstreamTimeout        int      `json:"upstreamTimeout"`
	CacheSizeMb            int      `json:"cacheSizeMb"`
	CacheTtlMin            int      `json:"cacheTtlMin"`
	CacheTtlMax            int      `json:"cacheTtlMax"`
	OptimisticCache        bool     `json:"optimisticCache"`
	DisableIpv6            bool     `json:"disableIpv6"`
	DnssecEnabled          bool     `json:"dnssecEnabled"`
	EdnsCsEnabled          bool     `json:"ednsCsEnabled"`
	EdnsCsUseCustom        bool     `json:"ednsCsUseCustom"`
	EdnsCsCustomIp         string   `json:"ednsCsCustomIp"`
	UsePrivatePtrResolvers bool     `json:"usePrivatePtrResolvers"`
	LocalPtrUpstreams      []string `json:"localPtrUpstreams"`
	BlockingMode           string   `json:"blockingMode"` // "default", "null_ip", "nxdomain", "refused", "custom_ip"
	BlockingIpv4           string   `json:"blockingIpv4"`
	BlockingIpv6           string   `json:"blockingIpv6"`
	BlockedResponseTtl     int      `json:"blockedResponseTtl"`
	RateLimit              int      `json:"rateLimit"`
	RateLimitWhitelist     []string `json:"rateLimitWhitelist"`
	AllowedClients         []string `json:"allowedClients"`
	DisallowedClients      []string `json:"disallowedClients"`
	BlockedHosts           []string `json:"blockedHosts"`
	ActivityMonitorEnabled bool     `json:"activityMonitorEnabled"`
	QueryLogHours          int      `json:"queryLogHours"`
	StatsDays              int      `json:"statsDays"`
	SniProxyEnabled        bool     `json:"sniProxyEnabled"`
	SniProxyMode           string   `json:"sniProxyMode"` // "auto", "direct", "shared_443"
	SniProxyHttpPort       int      `json:"sniProxyHttpPort"`
	SniProxyHttpsPort      int      `json:"sniProxyHttpsPort"`
	SniProxyFallbackAddr   string   `json:"sniProxyFallbackAddr"`
	SniProxyPublicIp       string   `json:"sniProxyPublicIp"`
}

// DefaultSmartDnsSettings returns safe, MikroTik-friendly defaults (OFF by default).
func DefaultSmartDnsSettings() SmartDnsSettings {
	return SmartDnsSettings{
		Enabled:                false,
		DnsPort:                smartDnsDefaultDnsPort,
		BindXrayDns:            false,
		Upstreams:              []string{"https://dns.cloudflare.com/dns-query", "https://dns.google/dns-query", "tls://1.1.1.1"},
		BootstrapDns:           []string{"1.1.1.1", "8.8.8.8"},
		FallbackDns:            []string{},
		UpstreamMode:           "parallel",
		UpstreamTimeout:        10,
		CacheSizeMb:            smartDnsDefaultCacheMb,
		CacheTtlMin:            300,
		CacheTtlMax:            86400,
		OptimisticCache:        true,
		DisableIpv6:            true,
		DnssecEnabled:          false,
		EdnsCsEnabled:          false,
		EdnsCsUseCustom:        false,
		EdnsCsCustomIp:         "",
		UsePrivatePtrResolvers: false,
		LocalPtrUpstreams:      []string{},
		BlockingMode:           "default",
		BlockingIpv4:           "",
		BlockingIpv6:           "",
		BlockedResponseTtl:     10,
		RateLimit:              smartDnsDefaultRateLimit,
		RateLimitWhitelist:     []string{"127.0.0.1", "::1"},
		AllowedClients: []string{
			"127.0.0.1",
			"::1",
			"10.0.0.0/8",
			"172.16.0.0/12",
			"192.168.0.0/16",
		},
		DisallowedClients:      []string{},
		BlockedHosts:           []string{"version.bind", "id.server", "hostname.bind"},
		ActivityMonitorEnabled: false,
		QueryLogHours:          24,
		StatsDays:              1,
		SniProxyEnabled:        false,
		SniProxyMode:           "auto",
		SniProxyHttpPort:       sniProxyDefaultHTTPPort,
		SniProxyHttpsPort:      sniProxyDefaultHTTPSPort,
		SniProxyFallbackAddr:   "",
		SniProxyPublicIp:       "",
	}
}

// SmartDnsStatus is returned by GET /panel/api/smart-dns/status.
type SmartDnsStatus struct {
	Enabled           bool             `json:"enabled"`
	Running           bool             `json:"running"`
	BinaryAvailable   bool             `json:"binaryAvailable"`
	EngineVersion     string           `json:"engineVersion,omitempty"`
	ContainerIP       string           `json:"containerIp,omitempty"`
	DnsPort           int              `json:"dnsPort"`
	ProtectionEnabled bool             `json:"protectionEnabled"`
	ProtectionPauseMs int64            `json:"protectionPauseMs,omitempty"`
	BindXrayDns       bool             `json:"bindXrayDns"`
	LastError         string           `json:"lastError,omitempty"`
	Stats             *SmartDnsStats   `json:"stats,omitempty"`
	SniProxy          *SniProxyStatus  `json:"sniProxy,omitempty"`
	Settings          SmartDnsSettings `json:"settings"`
}

// SmartDnsStats mirrors the live telemetry summary returned by the DNS engine.
type SmartDnsStats struct {
	TimeUnits             string               `json:"timeUnits,omitempty"`
	NumDnsQueries         int64                `json:"numDnsQueries"`
	NumBlockedFiltering   int64                `json:"numBlockedFiltering"`
	NumReplacedSafebrowse int64                `json:"numReplacedSafebrowsing"`
	NumReplacedSafesearch int64                `json:"numReplacedSafesearch"`
	NumReplacedParental   int64                `json:"numReplacedParental"`
	AvgProcessingTimeMs   float64              `json:"avgProcessingTimeMs"`
	BlockedPct            float64              `json:"blockedPct"`
	CacheHits             int64                `json:"cacheHits"`
	CacheHitPct           float64              `json:"cacheHitPct"`
	DnsQueriesSeries      []int64              `json:"dnsQueries,omitempty"`
	BlockedSeries         []int64              `json:"blockedFiltering,omitempty"`
	SafebrowseSeries      []int64              `json:"replacedSafebrowsing,omitempty"`
	ParentalSeries        []int64              `json:"replacedParental,omitempty"`
	TopQueriedDomains     []map[string]int     `json:"topQueriedDomains"`
	TopBlockedDomains     []map[string]int     `json:"topBlockedDomains"`
	TopClients            []map[string]int     `json:"topClients"`
	TopUpstreamsResponses []map[string]int     `json:"topUpstreamsResponses,omitempty"`
	TopUpstreamsAvgTime   []map[string]float64 `json:"topUpstreamsAvgTime,omitempty"`
}

// SmartDnsSafeSearchConfig mirrors AdGuard Home's SafeSearchConfig.
type SmartDnsSafeSearchConfig struct {
	Enabled    bool `json:"enabled"`
	Bing       bool `json:"bing"`
	DuckDuckGo bool `json:"duckduckgo"`
	Ecosia     bool `json:"ecosia"`
	Google     bool `json:"google"`
	Pixabay    bool `json:"pixabay"`
	Yandex     bool `json:"yandex"`
	YouTube    bool `json:"youtube"`
}

// SmartDnsProtectionModules aggregates Safe Browsing, Parental Control & SafeSearch.
type SmartDnsProtectionModules struct {
	SafeBrowsing bool                     `json:"safeBrowsing"`
	Parental     bool                     `json:"parental"`
	SafeSearch   SmartDnsSafeSearchConfig `json:"safeSearch"`
}

// SmartDnsPreset defines a 1-click Gaming / Anti-Sanction / Streaming DNS Rewrite bundle.
type SmartDnsPreset struct {
	ID       string   `json:"id"`
	Category string   `json:"category"` // "console", "gaming", "ai_dev", "streaming"
	NameEn   string   `json:"nameEn"`
	NameFa   string   `json:"nameFa"`
	DescEn   string   `json:"descEn"`
	DescFa   string   `json:"descFa"`
	Domains  []string `json:"domains"`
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
	mu               sync.Mutex
	cmd              *exec.Cmd
	running          bool
	ctrlPort         int
	ctrlPassword     string
	lastError        string
	httpClient       *http.Client
	settingService   SettingService
	activityLoopOnce sync.Once
	ddnsLoopOnce     sync.Once
	sniProxyOnce     sync.Once
	sniProxy         *SniProxyService
}

func (s *SmartDnsService) getSniProxy() *SniProxyService {
	s.sniProxyOnce.Do(func() {
		if s.sniProxy == nil {
			s.sniProxy = NewSniProxyService()
		}
	})
	return s.sniProxy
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
	if len(st.BootstrapDns) == 0 {
		st.BootstrapDns = def.BootstrapDns
	}
	if st.FallbackDns == nil {
		st.FallbackDns = []string{}
	}
	switch st.UpstreamMode {
	case "fastest_addr", "parallel", "load_balance":
	default:
		st.UpstreamMode = def.UpstreamMode
	}
	switch st.BlockingMode {
	case "default", "null_ip", "nxdomain", "refused", "custom_ip":
	default:
		st.BlockingMode = def.BlockingMode
	}
	if st.UpstreamTimeout <= 0 || st.UpstreamTimeout > 60 {
		st.UpstreamTimeout = def.UpstreamTimeout
	}
	if st.BlockedResponseTtl < 0 || st.BlockedResponseTtl > 86400 {
		st.BlockedResponseTtl = def.BlockedResponseTtl
	}
	if st.DisallowedClients == nil {
		st.DisallowedClients = []string{}
	}
	if len(st.BlockedHosts) == 0 {
		st.BlockedHosts = def.BlockedHosts
	}
	if st.LocalPtrUpstreams == nil {
		st.LocalPtrUpstreams = []string{}
	}
	if st.StatsDays != 1 && st.StatsDays != 7 && st.StatsDays != 30 {
		st.StatsDays = def.StatsDays
	}
	if st.CacheSizeMb < 1 || st.CacheSizeMb > 64 {
		st.CacheSizeMb = def.CacheSizeMb
	}
	if st.CacheTtlMin < 0 || st.CacheTtlMin > 86400 {
		st.CacheTtlMin = def.CacheTtlMin
	}
	if st.CacheTtlMax <= 0 || st.CacheTtlMax > 604800 {
		st.CacheTtlMax = def.CacheTtlMax
	}
	if st.RateLimit < 0 || st.RateLimit > 10000 {
		st.RateLimit = def.RateLimit
	}
	if len(st.RateLimitWhitelist) == 0 {
		st.RateLimitWhitelist = def.RateLimitWhitelist
	}
	if len(st.AllowedClients) == 0 {
		st.AllowedClients = def.AllowedClients
	}
	if st.QueryLogHours != 24 && st.QueryLogHours != 168 {
		st.QueryLogHours = def.QueryLogHours
	}
	if st.SniProxyMode == "" && st.SniProxyHttpPort == 0 {
		st.SniProxyHttpPort = def.SniProxyHttpPort
	}
	switch st.SniProxyMode {
	case "auto", "direct", "shared_443":
	default:
		st.SniProxyMode = def.SniProxyMode
	}
	if st.SniProxyHttpPort < 0 || st.SniProxyHttpPort > 65535 {
		st.SniProxyHttpPort = def.SniProxyHttpPort
	}
	if st.SniProxyHttpsPort <= 0 || st.SniProxyHttpsPort > 65535 {
		st.SniProxyHttpsPort = def.SniProxyHttpsPort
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
	switch in.BlockingMode {
	case "default", "null_ip", "nxdomain", "refused", "custom_ip":
	default:
		in.BlockingMode = def.BlockingMode
	}
	if in.UpstreamTimeout <= 0 || in.UpstreamTimeout > 60 {
		in.UpstreamTimeout = def.UpstreamTimeout
	}
	if in.BlockedResponseTtl < 0 || in.BlockedResponseTtl > 86400 {
		in.BlockedResponseTtl = def.BlockedResponseTtl
	}
	if in.StatsDays != 1 && in.StatsDays != 7 && in.StatsDays != 30 {
		in.StatsDays = def.StatsDays
	}
	cleanDisallowed := make([]string, 0, len(in.DisallowedClients))
	for _, c := range in.DisallowedClients {
		if t := strings.TrimSpace(c); t != "" {
			cleanDisallowed = append(cleanDisallowed, t)
		}
	}
	in.DisallowedClients = cleanDisallowed
	cleanBlockedHosts := make([]string, 0, len(in.BlockedHosts))
	for _, h := range in.BlockedHosts {
		if t := strings.TrimSpace(h); t != "" {
			cleanBlockedHosts = append(cleanBlockedHosts, t)
		}
	}
	if len(cleanBlockedHosts) == 0 {
		cleanBlockedHosts = def.BlockedHosts
	}
	in.BlockedHosts = cleanBlockedHosts
	cleanLocalPtr := make([]string, 0, len(in.LocalPtrUpstreams))
	for _, u := range in.LocalPtrUpstreams {
		if t := strings.TrimSpace(u); t != "" {
			cleanLocalPtr = append(cleanLocalPtr, t)
		}
	}
	in.LocalPtrUpstreams = cleanLocalPtr
	cleanRLWhitelist := make([]string, 0, len(in.RateLimitWhitelist))
	for _, w := range in.RateLimitWhitelist {
		if t := strings.TrimSpace(w); t != "" {
			cleanRLWhitelist = append(cleanRLWhitelist, t)
		}
	}
	in.RateLimitWhitelist = cleanRLWhitelist
	in.BlockingIpv4 = strings.TrimSpace(in.BlockingIpv4)
	in.BlockingIpv6 = strings.TrimSpace(in.BlockingIpv6)
	in.EdnsCsCustomIp = strings.TrimSpace(in.EdnsCsCustomIp)
	if in.CacheTtlMin < 0 || in.CacheTtlMin > 86400 {
		in.CacheTtlMin = def.CacheTtlMin
	}
	if in.CacheTtlMax <= 0 || in.CacheTtlMax > 604800 {
		in.CacheTtlMax = def.CacheTtlMax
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

	cleanBootstrap := make([]string, 0, len(in.BootstrapDns))
	for _, b := range in.BootstrapDns {
		if t := strings.TrimSpace(b); t != "" {
			cleanBootstrap = append(cleanBootstrap, t)
		}
	}
	if len(cleanBootstrap) == 0 {
		cleanBootstrap = def.BootstrapDns
	}
	in.BootstrapDns = cleanBootstrap

	cleanFallback := make([]string, 0, len(in.FallbackDns))
	for _, f := range in.FallbackDns {
		if t := strings.TrimSpace(f); t != "" {
			cleanFallback = append(cleanFallback, t)
		}
	}
	in.FallbackDns = cleanFallback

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
	if in.QueryLogHours != 24 && in.QueryLogHours != 168 {
		in.QueryLogHours = def.QueryLogHours
	}
	switch in.SniProxyMode {
	case "auto", "direct", "shared_443":
	default:
		in.SniProxyMode = def.SniProxyMode
	}
	if in.SniProxyHttpPort < 0 || in.SniProxyHttpPort > 65535 {
		in.SniProxyHttpPort = def.SniProxyHttpPort
	}
	if in.SniProxyHttpsPort <= 0 || in.SniProxyHttpsPort > 65535 {
		in.SniProxyHttpsPort = def.SniProxyHttpsPort
	}
	in.SniProxyFallbackAddr = strings.TrimSpace(in.SniProxyFallbackAddr)
	in.SniProxyPublicIp = strings.TrimSpace(in.SniProxyPublicIp)

	prev := s.GetSettings()
	// When Smart DNS is explicitly turned OFF on Master, also disable activity
	// monitoring and SNI Proxy so zero residual runtime listeners remain.
	if prev.Enabled && !in.Enabled {
		in.ActivityMonitorEnabled = false
		in.SniProxyEnabled = false
	}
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
	if prev.ActivityMonitorEnabled != in.ActivityMonitorEnabled || (!prev.Enabled && in.Enabled && in.ActivityMonitorEnabled) {
		if err := s.syncXrayAccessLog(in.ActivityMonitorEnabled); err != nil {
			logger.Warning("[SmartDNS] syncXrayAccessLog failed:", err)
		}
		go s.syncRemoteNodesActivityMonitor(in.ActivityMonitorEnabled)
	}
	if in.ActivityMonitorEnabled {
		s.ensureActivityCollectorLoop()
	}
	s.reconcileSniProxy(in)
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
		s.ensureActivityCollectorLoop()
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
	s.reconcileSniProxy(st)
	if dyn := s.GetDynamicAuth(); len(dyn.DdnsEntries) > 0 {
		s.ensureDdnsRefreshLoop()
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
	} else if rawCfg, rErr := os.ReadFile(cfgPath); rErr == nil {
		// Upgrade legacy 1000-entry RAM querylog buffer to 10000 (24h) or 25000 (7d) entries.
		wantMem := "size_memory: 10000\n"
		if st.QueryLogHours >= 168 {
			wantMem = "size_memory: 25000\n"
		}
		sCfg := string(rawCfg)
		patched := sCfg
		if strings.Contains(patched, "size_memory: 1000\n") {
			patched = strings.Replace(patched, "size_memory: 1000\n", wantMem, 1)
		} else if st.QueryLogHours >= 168 && strings.Contains(patched, "size_memory: 10000\n") {
			patched = strings.Replace(patched, "size_memory: 10000\n", wantMem, 1)
		}
		if patched != sCfg {
			_ = os.WriteFile(cfgPath, []byte(patched), 0o600)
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
			s.reconcileSniProxy(st)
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
	s.getSniProxy().Stop()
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
  cache_ttl_min: 300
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
  size_memory: 10000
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
	dnsPayload := map[string]any{
		"upstream_dns":              st.Upstreams,
		"bootstrap_dns":             st.BootstrapDns,
		"fallback_dns":              st.FallbackDns,
		"upstream_mode":             st.UpstreamMode,
		"upstream_timeout":          st.UpstreamTimeout,
		"cache_size":                st.CacheSizeMb * 1024 * 1024,
		"cache_ttl_min":             st.CacheTtlMin,
		"cache_ttl_max":             st.CacheTtlMax,
		"cache_optimistic":          st.OptimisticCache,
		"disable_ipv6":              st.DisableIpv6,
		"dnssec_enabled":            st.DnssecEnabled,
		"edns_cs_enabled":           st.EdnsCsEnabled,
		"edns_cs_use_custom":        st.EdnsCsUseCustom,
		"edns_cs_custom_ip":         st.EdnsCsCustomIp,
		"use_private_ptr_resolvers": st.UsePrivatePtrResolvers,
		"local_ptr_upstreams":       st.LocalPtrUpstreams,
		"blocking_mode":             st.BlockingMode,
		"blocked_response_ttl":      st.BlockedResponseTtl,
		"ratelimit":                 st.RateLimit,
		"ratelimit_whitelist":       st.RateLimitWhitelist,
	}
	if st.BlockingMode == "custom_ip" {
		dnsPayload["blocking_ipv4"] = st.BlockingIpv4
		dnsPayload["blocking_ipv6"] = st.BlockingIpv6
	}
	_, err1 := s.controlRequest(ctx, http.MethodPost, "/dns_config", dnsPayload)
	_, err2 := s.controlRequest(ctx, http.MethodPost, "/access/set", map[string]any{
		"allowed_clients":    s.EffectiveAllowedClients(st),
		"disallowed_clients": st.DisallowedClients,
		"blocked_hosts":      st.BlockedHosts,
	})
	// Sync RAM query log retention & stats retention intervals (keep file_enabled=false for RouterOS flash safety).
	_, _ = s.controlRequest(ctx, http.MethodPut, "/querylog/config/update", map[string]any{
		"enabled":  true,
		"interval": st.QueryLogHours * 3600 * 1000,
	})
	if st.StatsDays > 0 {
		_, _ = s.controlRequest(ctx, http.MethodPut, "/stats/config/update", map[string]any{
			"enabled":  true,
			"interval": st.StatsDays * 24 * 3600 * 1000,
		})
	}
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
		dnsObj["queryStrategy"] = "UseIPv4"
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
			settingsObj["domainStrategy"] = "UseIPv4"
			freedom["settings"] = settingsObj
		}

		// Automatically add a reversible QUIC (UDP/443) block rule so YouTube/Chrome/apps
		// connect immediately over HTTP/2 TCP without a 1.5–3s QUIC fallback stall.
		if routingObj, _ := tpl["routing"].(map[string]any); routingObj != nil {
			rules, _ := routingObj["rules"].([]any)
			hasQuicRule := false
			for _, r := range rules {
				rm, ok := r.(map[string]any)
				if !ok {
					continue
				}
				if tag, _ := rm["ruleTag"].(string); tag == "xui-quic-block" {
					hasQuicRule = true
					break
				}
				netStr, _ := rm["network"].(string)
				portStr := fmt.Sprint(rm["port"])
				if strings.EqualFold(netStr, "udp") && portStr == "443" {
					hasQuicRule = true
					break
				}
			}
			if !hasQuicRule {
				rules = append(rules, map[string]any{
					"type":        "field",
					"network":     "udp",
					"port":        "443",
					"outboundTag": "blocked",
					"ruleTag":     "xui-quic-block",
				})
				routingObj["rules"] = rules
				tpl["routing"] = routingObj
			}
		}
	} else {
		if routingObj, _ := tpl["routing"].(map[string]any); routingObj != nil {
			if rules, ok := routingObj["rules"].([]any); ok {
				kept := make([]any, 0, len(rules))
				for _, r := range rules {
					if rm, ok := r.(map[string]any); ok {
						if tag, _ := rm["ruleTag"].(string); tag == "xui-quic-block" {
							continue
						}
					}
					kept = append(kept, r)
				}
				routingObj["rules"] = kept
				tpl["routing"] = routingObj
			}
		}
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

// detectContainerIPv4 returns the first non-loopback private/LAN IPv4 address
// assigned to the container's veth interface (for accurate MikroTik DNS hints).
func detectContainerIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	fallback := ""
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			v4 := ipNet.IP.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			if v4.IsPrivate() {
				return v4.String()
			}
			if fallback == "" {
				fallback = v4.String()
			}
		}
	}
	return fallback
}

// GetStatus returns full live engine status, stats, and settings.
func (s *SmartDnsService) GetStatus(ctx context.Context) *SmartDnsStatus {
	st := s.GetSettings()
	bin := s.ResolveBinaryPath()
	s.mu.Lock()
	running := s.running && s.cmd != nil && s.cmd.Process != nil
	lastErr := s.lastError
	s.mu.Unlock()

	conflict := DetectLocalTCPPortConflict(st.SniProxyHttpsPort)
	sniStatus := s.getSniProxy().Status(st, conflict)
	res := &SmartDnsStatus{
		Enabled:         st.Enabled,
		Running:         running,
		BinaryAvailable: bin != "",
		ContainerIP:     detectContainerIPv4(),
		DnsPort:         st.DnsPort,
		BindXrayDns:     st.BindXrayDns,
		LastError:       lastErr,
		SniProxy:        &sniStatus,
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
			TimeUnits             string               `json:"time_units"`
			NumDnsQueries         int64                `json:"num_dns_queries"`
			NumBlockedFiltering   int64                `json:"num_blocked_filtering"`
			NumReplacedSafebrowse int64                `json:"num_replaced_safebrowsing"`
			NumReplacedSafesearch int64                `json:"num_replaced_safesearch"`
			NumReplacedParental   int64                `json:"num_replaced_parental"`
			AvgProcessingTime     float64              `json:"avg_processing_time"`
			DnsQueries            []int64              `json:"dns_queries"`
			BlockedFiltering      []int64              `json:"blocked_filtering"`
			ReplacedSafebrowsing  []int64              `json:"replaced_safebrowsing"`
			ReplacedParental      []int64              `json:"replaced_parental"`
			TopQueriedDomains     []map[string]int     `json:"top_queried_domains"`
			TopBlockedDomains     []map[string]int     `json:"top_blocked_domains"`
			TopClients            []map[string]int     `json:"top_clients"`
			TopUpstreamsResponses []map[string]int     `json:"top_upstreams_responses"`
			TopUpstreamsAvgTime   []map[string]float64 `json:"top_upstreams_avg_time"`
		}
		if json.Unmarshal(raw, &rs) == nil {
			pct := 0.0
			if rs.NumDnsQueries > 0 {
				pct = float64(rs.NumBlockedFiltering) * 100.0 / float64(rs.NumDnsQueries)
			}
			var upstreamTotal int64
			for _, item := range rs.TopUpstreamsResponses {
				for _, cnt := range item {
					upstreamTotal += int64(cnt)
				}
			}
			var cacheHits int64
			var cacheHitPct float64
			if rs.NumDnsQueries > 0 && upstreamTotal > 0 {
				answered := rs.NumDnsQueries - rs.NumBlockedFiltering - rs.NumReplacedSafebrowse - rs.NumReplacedParental
				if answered > upstreamTotal {
					cacheHits = answered - upstreamTotal
					cacheHitPct = float64(cacheHits) * 100.0 / float64(rs.NumDnsQueries)
				}
			}
			res.Stats = &SmartDnsStats{
				TimeUnits:             rs.TimeUnits,
				NumDnsQueries:         rs.NumDnsQueries,
				NumBlockedFiltering:   rs.NumBlockedFiltering,
				NumReplacedSafebrowse: rs.NumReplacedSafebrowse,
				NumReplacedSafesearch: rs.NumReplacedSafesearch,
				NumReplacedParental:   rs.NumReplacedParental,
				AvgProcessingTimeMs:   rs.AvgProcessingTime * 1000.0,
				BlockedPct:            pct,
				CacheHits:             cacheHits,
				CacheHitPct:           cacheHitPct,
				DnsQueriesSeries:      rs.DnsQueries,
				BlockedSeries:         rs.BlockedFiltering,
				SafebrowseSeries:      rs.ReplacedSafebrowsing,
				ParentalSeries:        rs.ReplacedParental,
				TopQueriedDomains:     rs.TopQueriedDomains,
				TopBlockedDomains:     rs.TopBlockedDomains,
				TopClients:            rs.TopClients,
				TopUpstreamsResponses: rs.TopUpstreamsResponses,
				TopUpstreamsAvgTime:   rs.TopUpstreamsAvgTime,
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

// ResetStats resets all collected DNS statistics counters.
func (s *SmartDnsService) ResetStats(ctx context.Context) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/stats_reset", nil)
	return err
}

// SetStatsInterval updates the statistics retention window (1, 7, or 30 days).
func (s *SmartDnsService) SetStatsInterval(ctx context.Context, days int) error {
	if days != 1 && days != 7 && days != 30 {
		days = 1
	}
	st := s.GetSettings()
	st.StatsDays = days
	if b, err := json.Marshal(st); err == nil {
		_ = s.settingService.saveSetting(smartDnsSettingKey, string(b))
	}
	_, err := s.controlRequest(ctx, http.MethodPut, "/stats/config/update", map[string]any{
		"enabled":  true,
		"interval": days * 24 * 3600 * 1000,
	})
	return err
}

// TestUpstreams validates upstream DoH/DoT/UDP servers via the DNS engine using
// the user's configured bootstrap DNS servers.
func (s *SmartDnsService) TestUpstreams(ctx context.Context, upstreams, bootstrap []string) (map[string]string, error) {
	if len(bootstrap) == 0 {
		st := s.GetSettings()
		bootstrap = st.BootstrapDns
	}
	if len(bootstrap) == 0 {
		bootstrap = []string{"1.1.1.1", "8.8.8.8"}
	}
	raw, err := s.controlRequest(ctx, http.MethodPost, "/test_upstream_dns", map[string]any{
		"upstream_dns":  upstreams,
		"bootstrap_dns": bootstrap,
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

func (s *SmartDnsService) AddBlocklist(ctx context.Context, name, listURL string, whitelist bool) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/add_url", map[string]any{
		"name":      strings.TrimSpace(name),
		"url":       strings.TrimSpace(listURL),
		"whitelist": whitelist,
	})
	return err
}

func (s *SmartDnsService) RemoveBlocklist(ctx context.Context, listURL string, whitelist bool) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/remove_url", map[string]any{
		"url":       strings.TrimSpace(listURL),
		"whitelist": whitelist,
	})
	return err
}

func (s *SmartDnsService) ToggleBlocklist(ctx context.Context, name, listURL, newURL string, enabled, whitelist bool) error {
	targetURL := strings.TrimSpace(newURL)
	if targetURL == "" {
		targetURL = strings.TrimSpace(listURL)
	}
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/set_url", map[string]any{
		"url":       strings.TrimSpace(listURL),
		"whitelist": whitelist,
		"data": map[string]any{
			"name":    strings.TrimSpace(name),
			"url":     targetURL,
			"enabled": enabled,
		},
	})
	return err
}

func (s *SmartDnsService) RefreshBlocklists(ctx context.Context, whitelist bool) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/refresh", map[string]any{"whitelist": whitelist})
	return err
}

// SetFilteringConfig updates global filtering enabled state & auto-update interval (hours).
func (s *SmartDnsService) SetFilteringConfig(ctx context.Context, enabled bool, intervalHours int) error {
	if intervalHours < 0 {
		intervalHours = 24
	}
	_, err := s.controlRequest(ctx, http.MethodPost, "/filtering/config", map[string]any{
		"enabled":  enabled,
		"interval": intervalHours,
	})
	return err
}

// GetProtectionModules reads Safe Browsing, Parental Control, and SafeSearch status.
func (s *SmartDnsService) GetProtectionModules(ctx context.Context) (*SmartDnsProtectionModules, error) {
	out := &SmartDnsProtectionModules{}
	if !s.IsRunning() {
		return out, nil
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/safebrowsing/status", nil); err == nil {
		var r struct {
			Enabled bool `json:"enabled"`
		}
		if json.Unmarshal(raw, &r) == nil {
			out.SafeBrowsing = r.Enabled
		}
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/parental/status", nil); err == nil {
		var r struct {
			Enabled bool `json:"enabled"`
		}
		if json.Unmarshal(raw, &r) == nil {
			out.Parental = r.Enabled
		}
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/safesearch/status", nil); err == nil {
		_ = json.Unmarshal(raw, &out.SafeSearch)
	}
	return out, nil
}

// SetProtectionModules updates Safe Browsing, Parental Control, and SafeSearch modules.
func (s *SmartDnsService) SetProtectionModules(ctx context.Context, in SmartDnsProtectionModules) error {
	sbPath := "/safebrowsing/disable"
	if in.SafeBrowsing {
		sbPath = "/safebrowsing/enable"
	}
	if _, err := s.controlRequest(ctx, http.MethodPost, sbPath, nil); err != nil {
		return err
	}
	parPath := "/parental/disable"
	if in.Parental {
		parPath = "/parental/enable"
	}
	if _, err := s.controlRequest(ctx, http.MethodPost, parPath, nil); err != nil {
		return err
	}
	_, err := s.controlRequest(ctx, http.MethodPut, "/safesearch/settings", in.SafeSearch)
	return err
}

// GetBlockedServices returns all available services and currently blocked service IDs.
func (s *SmartDnsService) GetBlockedServices(ctx context.Context) (map[string]any, error) {
	out := map[string]any{
		"services": []any{},
		"blocked":  []string{},
	}
	if !s.IsRunning() {
		return out, nil
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/blocked_services/all", nil); err == nil {
		var allObj struct {
			BlockedServices []map[string]any `json:"blocked_services"`
		}
		if json.Unmarshal(raw, &allObj) == nil && allObj.BlockedServices != nil {
			// Strip large inline SVG icon_svg payloads to keep response fast & lightweight.
			slim := make([]map[string]any, 0, len(allObj.BlockedServices))
			for _, svc := range allObj.BlockedServices {
				slim = append(slim, map[string]any{
					"id":       svc["id"],
					"name":     svc["name"],
					"group_id": svc["group_id"],
				})
			}
			out["services"] = slim
		}
	}
	if raw, err := s.controlRequest(ctx, http.MethodGet, "/blocked_services/get", nil); err == nil {
		var sched struct {
			IDs      []string       `json:"ids"`
			Schedule map[string]any `json:"schedule"`
		}
		if json.Unmarshal(raw, &sched) == nil {
			if sched.IDs != nil {
				out["blocked"] = sched.IDs
			}
			if sched.Schedule != nil {
				out["schedule"] = sched.Schedule
			}
		}
	}
	return out, nil
}

// UpdateBlockedServices updates the global blocked services list and optional schedule.
func (s *SmartDnsService) UpdateBlockedServices(ctx context.Context, ids []string, schedule map[string]any) error {
	if ids == nil {
		ids = []string{}
	}
	if schedule == nil {
		schedule = map[string]any{"time_zone": "Local"}
	} else if _, ok := schedule["time_zone"]; !ok {
		schedule["time_zone"] = "Local"
	}
	_, err := s.controlRequest(ctx, http.MethodPut, "/blocked_services/update", map[string]any{
		"ids":      ids,
		"schedule": schedule,
	})
	return err
}

// GetTlsStatus returns current DoH/DoT/DoQ encryption status plus Mikrozia panel
// certificate paths so operators can reuse the existing panel SSL certificate in 1 click.
func (s *SmartDnsService) GetTlsStatus(ctx context.Context) (map[string]any, error) {
	panelCert, _ := s.settingService.GetCertFile()
	panelKey, _ := s.settingService.GetKeyFile()
	if !s.IsRunning() {
		return map[string]any{
			"enabled":       false,
			"panelCertFile": strings.TrimSpace(panelCert),
			"panelKeyFile":  strings.TrimSpace(panelKey),
		}, nil
	}
	raw, err := s.controlRequest(ctx, http.MethodGet, "/tls/status", nil)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	out["panelCertFile"] = strings.TrimSpace(panelCert)
	out["panelKeyFile"] = strings.TrimSpace(panelKey)
	return out, nil
}

// ValidateTls checks TLS certificate, private key, and ports via /control/tls/validate
// without applying them yet.
func (s *SmartDnsService) ValidateTls(ctx context.Context, payload map[string]any) (map[string]any, error) {
	raw, err := s.controlRequest(ctx, http.MethodPost, "/tls/validate", payload)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out, nil
}

// ConfigureTls updates DoH/DoT/DoQ encryption settings on the DNS engine.
func (s *SmartDnsService) ConfigureTls(ctx context.Context, payload map[string]any) (map[string]any, error) {
	raw, err := s.controlRequest(ctx, http.MethodPost, "/tls/configure", payload)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out, nil
}

// GetAppleProfile downloads an iOS/macOS .mobileconfig profile for DoH or DoT.
func (s *SmartDnsService) GetAppleProfile(ctx context.Context, kind, host string) ([]byte, error) {
	path := "/apple/doh.mobileconfig"
	if strings.EqualFold(kind, "dot") {
		path = "/apple/dot.mobileconfig"
	}
	if strings.TrimSpace(host) != "" {
		path += "?host=" + url.QueryEscape(strings.TrimSpace(host))
	}
	return s.controlRequest(ctx, http.MethodGet, path, nil)
}

// GetClients returns persistent and runtime DNS clients (for MikroTik LAN device management).
func (s *SmartDnsService) GetClients(ctx context.Context) (map[string]any, error) {
	if !s.IsRunning() {
		return map[string]any{"clients": []any{}, "auto_clients": []any{}}, nil
	}
	raw, err := s.controlRequest(ctx, http.MethodGet, "/clients", nil)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SmartDnsService) AddClient(ctx context.Context, payload map[string]any) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/clients/add", payload)
	return err
}

func (s *SmartDnsService) UpdateClient(ctx context.Context, name string, data map[string]any) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/clients/update", map[string]any{
		"name": name,
		"data": data,
	})
	return err
}

func (s *SmartDnsService) DeleteClient(ctx context.Context, name string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/clients/delete", map[string]any{
		"name": name,
	})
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
	if err == nil {
		s.SyncSniProxyPolicy(ctx)
	}
	return err
}

func (s *SmartDnsService) DeleteRewrite(ctx context.Context, domain, answer string) error {
	_, err := s.controlRequest(ctx, http.MethodPost, "/rewrite/delete", map[string]any{
		"domain": strings.TrimSpace(domain),
		"answer": strings.TrimSpace(answer),
	})
	if err == nil {
		s.SyncSniProxyPolicy(ctx)
	}
	return err
}

func (s *SmartDnsService) UpdateRewrite(ctx context.Context, target, update map[string]any) error {
	_, err := s.controlRequest(ctx, http.MethodPut, "/rewrite/update", map[string]any{
		"target": target,
		"update": update,
	})
	if err == nil {
		s.SyncSniProxyPolicy(ctx)
	}
	return err
}

// GetSniProxyStatus returns the live SNI Proxy state and port-443 conflict detection.
func (s *SmartDnsService) GetSniProxyStatus() SniProxyStatus {
	st := s.GetSettings()
	conflict := DetectLocalTCPPortConflict(st.SniProxyHttpsPort)
	return s.getSniProxy().Status(st, conflict)
}

// SyncSniProxyPolicy refreshes the SNI Proxy's allowed client CIDRs and active rewrite domains.
func (s *SmartDnsService) SyncSniProxyPolicy(ctx context.Context) {
	st := s.GetSettings()
	var domains []string
	if s.IsRunning() {
		if raw, err := s.controlRequest(ctx, http.MethodGet, "/rewrite/list", nil); err == nil {
			var rules []struct {
				Domain  string `json:"domain"`
				Answer  string `json:"answer"`
				Enabled *bool  `json:"enabled"`
			}
			if json.Unmarshal(raw, &rules) == nil {
				for _, r := range rules {
					if r.Enabled != nil && !*r.Enabled {
						continue
					}
					if d := strings.TrimSpace(r.Domain); d != "" {
						domains = append(domains, d)
					}
				}
			}
		}
	}
	var extraSelf []string
	if st.SniProxyPublicIp != "" {
		extraSelf = append(extraSelf, st.SniProxyPublicIp)
	}
	upstreams := append([]string(nil), st.Upstreams...)
	upstreams = append(upstreams, st.BootstrapDns...)
	upstreams = append(upstreams, st.FallbackDns...)
	s.getSniProxy().UpdatePolicy(s.EffectiveAllowedClients(st), domains, upstreams, extraSelf)
}

// reconcileSniProxy starts, restarts, or stops the SNI Proxy based on SmartDnsSettings.
func (s *SmartDnsService) reconcileSniProxy(st SmartDnsSettings) {
	proxy := s.getSniProxy()
	if !st.Enabled || !st.SniProxyEnabled {
		proxy.Stop()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	s.SyncSniProxyPolicy(ctx)
	cancel()
	conflict := DetectLocalTCPPortConflict(st.SniProxyHttpsPort)
	if err := proxy.Start(st, conflict); err != nil {
		logger.Warning("[SmartDNS] SNI Proxy start failed:", err)
	}
}

// TestSniProxyDomain checks whether domain matches an active Smart DNS Rewrite rule and
// verifies live external DNS resolution + TCP/443 upstream reachability.
func (s *SmartDnsService) TestSniProxyDomain(ctx context.Context, domain string) SniProxyTestResult {
	s.SyncSniProxyPolicy(ctx)
	norm := normalizeProxyHost(domain)
	answer := ""
	if s.IsRunning() {
		if raw, err := s.controlRequest(ctx, http.MethodGet, "/rewrite/list", nil); err == nil {
			var rules []struct {
				Domain  string `json:"domain"`
				Answer  string `json:"answer"`
				Enabled *bool  `json:"enabled"`
			}
			if json.Unmarshal(raw, &rules) == nil {
				for _, r := range rules {
					if r.Enabled != nil && !*r.Enabled {
						continue
					}
					rd := normalizeProxyHost(r.Domain)
					if rd == norm || (strings.HasPrefix(rd, "*.") && (norm == rd[2:] || strings.HasSuffix(norm, rd[1:]))) {
						answer = strings.TrimSpace(r.Answer)
						break
					}
				}
			}
		}
	}
	return s.getSniProxy().TestDomain(ctx, norm, answer)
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

// RemovePreset removes all active rewrite rules belonging to presetID and refreshes SNI Proxy policy.
func (s *SmartDnsService) RemovePreset(ctx context.Context, presetID string) (int, error) {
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
	domainSet := make(map[string]struct{}, len(preset.Domains))
	for _, d := range preset.Domains {
		domainSet[strings.ToLower(strings.TrimSpace(d))] = struct{}{}
	}
	raw, err := s.controlRequest(ctx, http.MethodGet, "/rewrite/list", nil)
	if err != nil {
		return 0, err
	}
	var rules []struct {
		Domain string `json:"domain"`
		Answer string `json:"answer"`
	}
	if err := json.Unmarshal(raw, &rules); err != nil {
		return 0, err
	}
	removed := 0
	for _, r := range rules {
		if _, ok := domainSet[strings.ToLower(strings.TrimSpace(r.Domain))]; ok {
			if dErr := s.DeleteRewrite(ctx, r.Domain, r.Answer); dErr == nil {
				removed++
			}
		}
	}
	return removed, nil
}

// GetQueryLog retrieves recent DNS queries with optional search & response_status filter.
func (s *SmartDnsService) GetQueryLog(ctx context.Context, search, responseStatus string, limit int) (map[string]any, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if !s.IsRunning() {
		return map[string]any{"data": []any{}}, nil
	}
	q := fmt.Sprintf("/querylog?limit=%d", limit)
	if strings.TrimSpace(search) != "" {
		q += "&search=" + url.QueryEscape(strings.TrimSpace(search))
	}
	if st := strings.TrimSpace(responseStatus); st != "" && st != "all" {
		q += "&response_status=" + url.QueryEscape(st)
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

// ensureActivityCollectorLoop runs a lightweight 30s background ingestion tick
// so both Master and remote nodes continuously capture Smart DNS LearnIPDomain
// answers + Xray access log entries for the full 24h/7d retention window even
// when no admin browser is open. Does zero work when ActivityMonitorEnabled is OFF.
func (s *SmartDnsService) ensureActivityCollectorLoop() {
	s.activityLoopOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				st := s.GetSettings()
				if !st.ActivityMonitorEnabled {
					continue
				}
				ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
				s.ingestLocalActivity(ctx, DefaultDomainActivityStore(), nil)
				cancel()
			}
		}()
	})
}

// ingestLocalActivity seeds Layer-1 IP->Domain mappings from this node's own
// Smart DNS /querylog FIRST, then incrementally ingests local Xray access logs.
func (s *SmartDnsService) ingestLocalActivity(ctx context.Context, store *DomainActivityStore, blockedDomains map[string]bool) {
	awgIPToEmail := amneziawgPeerIPMap()
	if s.IsRunning() {
		if blockedDomains != nil {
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
		}
		if raw, err := s.controlRequest(ctx, http.MethodGet, "/querylog?limit=1000", nil); err == nil {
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
					if blocked && normDom != "" && blockedDomains != nil {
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
	if logPath, err := xray.GetAccessLogPath(); err == nil && strings.TrimSpace(logPath) != "" && logPath != "none" {
		store.IngestXrayAccessLog(logPath)
	} else {
		store.IngestXrayAccessLog("/tmp/xray-access.log")
	}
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
		s.ensureActivityCollectorLoop()
		s.ingestLocalActivity(ctx, store, blockedDomains)
		// Pull RAM-only named client activity from online remote nodes (e.g. Sweden node).
		remoteNodes := s.pullRemoteNodeActivity(ctx, store, hours)
		resp, nodeCounts := store.QueryWithDetails(st.ActivityMonitorEnabled, email, hours, 100, blockedDomains)
		if resp != nil {
			nodes := make([]DomainActivityNodeStatus, 0, 1+len(remoteNodes))
			nodes = append(nodes, DomainActivityNodeStatus{
				Name:   "Master",
				Online: true,
				Events: nodeCounts[""],
				Local:  true,
			})
			for _, rn := range remoteNodes {
				rn.Events = nodeCounts[rn.Name]
				nodes = append(nodes, rn)
			}
			resp.Nodes = nodes
		}
		return resp
	}
	return store.QueryWithBlocked(st.ActivityMonitorEnabled, email, hours, 100, blockedDomains)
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
// multi-node aggregation (called via node-sync scope), seeding LearnIPDomain
// from this node's Smart DNS querylog first so raw-IP flows resolve accurately.
func (s *SmartDnsService) ExportNodeActivity(ctx context.Context, hours int) []DomainActivityEvent {
	store := DefaultDomainActivityStore()
	s.ensureActivityCollectorLoop()
	s.ingestLocalActivity(ctx, store, nil)
	return store.SnapshotEvents(hours, 1000)
}

// SetNodeActivityMonitor enables or restores RAM-only Xray access logging on
// this node when synced by Master, without starting the local DNS engine.
func (s *SmartDnsService) SetNodeActivityMonitor(enabled bool) error {
	return s.syncXrayAccessLog(enabled)
}

func (s *SmartDnsService) syncRemoteNodesActivityMonitor(enabled bool) {
	nodeSvc := &NodeService{}
	nodes, err := nodeSvc.GetAll()
	if err != nil || len(nodes) == 0 {
		return
	}
	for _, n := range nodes {
		if !n.Enable || n.Status == "offline" {
			continue
		}
		nctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		var syncErr error
		if n.OutboundTag == "" {
			syncErr = webRuntime.NewRemote(n, nil).SetSmartDnsNodeActivity(nctx, enabled)
		} else {
			nodeSvc.withOutboundBridge(n.Id, n.OutboundTag, func(proxyURL string) {
				syncErr = webRuntime.NewRemote(n, staticEgressResolver(proxyURL)).SetSmartDnsNodeActivity(nctx, enabled)
			})
		}
		cancel()
		if syncErr != nil {
			logger.Warning("[SmartDNS] syncRemoteNodesActivityMonitor failed for node", n.Name, ":", syncErr)
		}
	}
}

func (s *SmartDnsService) pullRemoteNodeActivity(ctx context.Context, store *DomainActivityStore, hours int) []DomainActivityNodeStatus {
	nodeSvc := &NodeService{}
	nodes, err := nodeSvc.GetAll()
	if err != nil || len(nodes) == 0 {
		return nil
	}
	out := make([]DomainActivityNodeStatus, 0, len(nodes))
	for _, n := range nodes {
		if !n.Enable {
			continue
		}
		if n.Status == "offline" {
			out = append(out, DomainActivityNodeStatus{Name: n.Name, Online: false, Events: 0})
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
		if fetchErr != nil {
			out = append(out, DomainActivityNodeStatus{Name: n.Name, Online: false, Events: 0})
			continue
		}
		count := 0
		if len(raw) > 0 {
			var evs []DomainActivityEvent
			if json.Unmarshal(raw, &evs) == nil {
				for _, ev := range evs {
					if ev.ClientEmail != "" {
						store.RecordWithNode(ev.ClientEmail, ev.ClientIP, ev.Domain, "vpn", n.Name, ev.Blocked, ev.Timestamp)
						count++
					}
				}
			}
		}
		out = append(out, DomainActivityNodeStatus{Name: n.Name, Online: true, Events: count})
	}
	return out
}

// GetSmartDnsPresets returns curated 1-click Console/Gaming/AI/Dev/Streaming Smart DNS packs.
func GetSmartDnsPresets() []SmartDnsPreset {
	return []SmartDnsPreset{
		{
			ID:       "ps5",
			Category: "console",
			NameEn:   "PlayStation / PSN (PS4 & PS5)",
			NameFa:   "پلی\u200cاستیشن / PSN (PS4 و PS5)",
			DescEn:   "Routes PlayStation Network login, store, party, and firmware/download domains.",
			DescFa:   "مسیردهی دامنه\u200cهای لاگین، استور، پارتی و دانلود بازی PlayStation Network.",
			Domains: []string{
				"*.playstation.net",
				"*.playstation.com",
				"*.playstation.org",
				"*.sonyentertainmentnetwork.com",
				"*.sie.sony.com",
				"*.gaikai.com",
			},
		},
		{
			ID:       "xbox",
			Category: "console",
			NameEn:   "Xbox Live, Game Pass & Minecraft",
			NameFa:   "ایکس\u200cباکس لایو، گیم\u200cپس و ماینکرفت",
			DescEn:   "Routes Xbox Live authentication, Game Pass store, Forza/Halo, and Minecraft/Mojang sign-in.",
			DescFa:   "مسیردهی احراز هویت Xbox Live، گیم\u200cپس، فورتزا/هیلو و ماینکرفت.",
			Domains: []string{
				"*.xboxlive.com",
				"*.xbox.com",
				"*.xboxservices.com",
				"*.xboxab.com",
				"*.xboxgamepass.com",
				"login.live.com",
				"account.live.com",
				"*.msgamestudios.com",
				"*.forzamotorsport.net",
				"*.halowaypoint.com",
				"*.minecraft.net",
				"*.minecraftservices.com",
				"*.mojang.com",
			},
		},
		{
			ID:       "nintendo",
			Category: "console",
			NameEn:   "Nintendo Switch / eShop",
			NameFa:   "نینتندو سوییچ / eShop",
			DescEn:   "Routes Nintendo Switch account sign-in, eShop store, and online services.",
			DescFa:   "مسیردهی دامنه\u200cهای اکانت، فروشگاه eShop و سرویس\u200cهای آنلاین نینتندو سوییچ.",
			Domains: []string{
				"*.nintendo.net",
				"*.nintendo.com",
				"*.nintendowifi.net",
				"*.nintendo.co.jp",
			},
		},
		{
			ID:       "steam",
			Category: "gaming",
			NameEn:   "Steam (Store & Community)",
			NameFa:   "استیم (استور، کامیونیتی و لاگین)",
			DescEn:   "Routes Steam Store, Community, Login, and CDN metadata domains.",
			DescFa:   "مسیردهی دامنه\u200cهای فروشگاه، کامیونیتی و ورود به حساب Steam.",
			Domains: []string{
				"*.steampowered.com",
				"*.steamcommunity.com",
				"*.steamstatic.com",
				"*.steamcontent.com",
			},
		},
		{
			ID:       "epic_ea_riot",
			Category: "gaming",
			NameEn:   "Epic / Fortnite / EA / Riot & Anti-Cheat",
			NameFa:   "اپیک، فورتنایت، EA، رایت و آنتی\u200cچیت\u200cها",
			DescEn:   "Routes Epic Games / EOS, Fortnite, Rocket League, EA / FC, Riot / Valorant, Easy Anti-Cheat, and BattlEye.",
			DescFa:   "مسیردهی Epic، فورتنایت، راکت لیگ، EA / FC، ولورانت و آنتی\u200cچیت\u200cهای Easy Anti-Cheat و BattlEye.",
			Domains: []string{
				"*.epicgames.com",
				"*.epicgames.dev",
				"*.unrealengine.com",
				"*.easy.ac",
				"*.battleye.com",
				"*.psyonix.com",
				"*.ea.com",
				"*.origin.com",
				"*.riotgames.com",
				"*.riotcdn.net",
				"*.pvp.net",
				"*.playvalorant.com",
				"*.leagueoflegends.com",
			},
		},
		{
			ID:       "activision_ubisoft_rockstar",
			Category: "gaming",
			NameEn:   "Call of Duty / Battle.net / Rockstar / Ubisoft / 2K",
			NameFa:   "کال\u200cآودیوتی / Battle.net / راک\u200cاستار / یوبیسافت / 2K",
			DescEn:   "Routes Activision / Demonware (CoD/Warzone), Battle.net, Rockstar (GTA), Ubisoft, 2K, and Destiny 2 (Bungie).",
			DescFa:   "مسیردهی اکتیویژن و Demonware (وارزون)، Battle.net، راک\u200cاستار، یوبیسافت، 2K و Destiny 2.",
			Domains: []string{
				"*.battle.net",
				"*.blizzard.com",
				"*.activision.com",
				"*.callofduty.com",
				"*.demonware.net",
				"*.rockstargames.com",
				"*.rsg.sc",
				"*.take2games.com",
				"*.2k.com",
				"*.ubisoft.com",
				"*.ubi.com",
				"*.bungie.net",
			},
		},
		{
			ID:       "mobile_gaming",
			Category: "gaming",
			NameEn:   "Mobile & Global Online (Supercell / PUBG / Genshin / War Thunder)",
			NameFa:   "بازی\u200cهای موبایل و آنلاین (سوپرسل / پابجی / گنشین / War Thunder)",
			DescEn:   "Routes Supercell, PUBG Mobile, Roblox, HoYoverse (Genshin/Honkai), Wargaming, and Gaijin (War Thunder).",
			DescFa:   "مسیردهی سوپرسل، پابجی، روبلاکس، گنشین ایمپکت (HoYoverse)، World of Tanks و War Thunder.",
			Domains: []string{
				"*.supercell.com",
				"*.supercellid.com",
				"*.pubgmobile.com",
				"*.krafton.com",
				"*.roblox.com",
				"*.rbxcdn.com",
				"*.hoyoverse.com",
				"*.hoyolab.com",
				"*.mihoyo.com",
				"*.wargaming.net",
				"*.gaijin.net",
				"*.warthunder.com",
			},
		},
		{
			ID:       "discord",
			Category: "gaming",
			NameEn:   "Discord (Chat & Gaming Voice)",
			NameFa:   "دیسکورد (چت و ویس گیمینگ)",
			DescEn:   "Routes Discord login, web/desktop API, invites, and media domains.",
			DescFa:   "مسیردهی دامنه\u200cهای ورود، API، لینک دعوت و مدیای دیسکورد.",
			Domains: []string{
				"*.discord.com",
				"*.discordapp.com",
				"*.discord.gg",
				"*.discordapp.net",
				"*.discord.media",
			},
		},
		{
			ID:       "ai",
			Category: "ai_dev",
			NameEn:   "AI Assistants (ChatGPT / Claude / Gemini / Cursor)",
			NameFa:   "هوش مصنوعی (ChatGPT / Claude / Gemini / Cursor)",
			DescEn:   "Routes OpenAI ChatGPT, Anthropic Claude, Google Gemini, Cursor, and Perplexity.",
			DescFa:   "مسیردهی دامنه\u200cهای ChatGPT، کلود، جمنای، Cursor و Perplexity.",
			Domains: []string{
				"*.openai.com",
				"*.chatgpt.com",
				"*.oaistatic.com",
				"*.oaiusercontent.com",
				"*.claude.ai",
				"*.anthropic.com",
				"gemini.google.com",
				"generativelanguage.googleapis.com",
				"*.cursor.sh",
				"*.cursor.com",
				"*.perplexity.ai",
			},
		},
		{
			ID:       "dev_cloud",
			Category: "ai_dev",
			NameEn:   "Developer & Cloud (Docker / Android / JetBrains / NVIDIA)",
			NameFa:   "برنامه\u200cنویسی و کلود (Docker / Android / JetBrains / NVIDIA)",
			DescEn:   "Routes Docker Hub, GitHub Container Registry, Android Studio, Firebase, JetBrains, NVIDIA, and npm.",
			DescFa:   "مسیردهی ریجستری داکر، گیت\u200cهاب، اندروید استودیو، فایربیس، JetBrains و NVIDIA.",
			Domains: []string{
				"registry-1.docker.io",
				"auth.docker.io",
				"production.cloudflare.docker.com",
				"*.ghcr.io",
				"dl.google.com",
				"developer.android.com",
				"*.firebaseio.com",
				"*.jetbrains.com",
				"*.nvidia.com",
				"*.npmjs.org",
			},
		},
		{
			ID:       "streaming",
			Category: "streaming",
			NameEn:   "Smart TV & Streaming (Spotify / Twitch / Netflix / SoundCloud)",
			NameFa:   "تلویزیون هوشمند و استریم (Spotify / Twitch / Netflix / SoundCloud)",
			DescEn:   "Routes streaming media domains for Smart TVs and consoles without VPN apps.",
			DescFa:   "مسیردهی دامنه\u200cهای استریم برای تلویزیون هوشمند و کنسول\u200cها بدون نیاز به اپلیکیشن VPN.",
			Domains: []string{
				"*.spotify.com",
				"*.scdn.co",
				"*.twitch.tv",
				"*.ttvnw.net",
				"*.netflix.com",
				"*.nflxso.net",
				"*.soundcloud.com",
			},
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
