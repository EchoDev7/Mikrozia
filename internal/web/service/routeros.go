package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/routeros"
)

const (
	routerOSProbeInterval     = 2 * time.Second
	routerOSNATHealthInterval = 15 * time.Second
	routerOSStaleThreshold    = 30 * time.Second
	routerOSHistoryMax        = 60
	routerOSAvgSampleMax      = 450
	routerOSHistoryWindow     = 15 * time.Minute
	routerOSPeakWindow        = 24 * time.Hour
)

type routerOSCPUSample struct {
	at   time.Time
	load int
}

type routerOSMemSample struct {
	at      time.Time
	percent float64
}

type routerOSCPUPeakBucket struct {
	minute int64
	peak   int
}

type routerOSMemPeakBucket struct {
	minute int64
	peak   float64
}

// RouterOSManagedNATHealth summarizes Managed NAT sync health between local
// Mikrozia inbounds/services and Mikrozia-owned NAT rules on RouterOS.
type RouterOSManagedNATHealth struct {
	Enabled      bool   `json:"enabled" example:"true"`
	State        string `json:"state" example:"in_sync"`
	RuleCount    int    `json:"ruleCount" example:"4"`
	MissingCount int    `json:"missingCount" example:"0"`
	OrphanCount  int    `json:"orphanCount" example:"0"`
}

type RouterOSAPIStatus struct {
	State            string                    `json:"state" example:"not_configured"`
	CheckedAt        int64                     `json:"checkedAt" example:"0"`
	Stale            bool                      `json:"stale" example:"false"`
	Version          string                    `json:"version,omitempty" example:"7.25.2 (stable)"`
	BoardName        string                    `json:"boardName,omitempty" example:"CHR"`
	ArchitectureName string                    `json:"architectureName,omitempty" example:"x86_64"`
	UptimeSeconds    *int64                    `json:"uptimeSeconds"`
	CPULoad          *int                      `json:"cpuLoad"`
	CPUCount         *int                      `json:"cpuCount"`
	CPUFrequencyMhz  *int                      `json:"cpuFrequencyMhz"`
	CpuAvg           *float64                  `json:"cpuAvg"`
	CpuPeak          *int                      `json:"cpuPeak"`
	CpuHistory       []int                     `json:"cpuHistory"`
	MemUsed          *uint64                   `json:"memUsed"`
	MemTotal         *uint64                   `json:"memTotal"`
	MemPercent       *float64                  `json:"memPercent"`
	MemAvg           *float64                  `json:"memAvg"`
	MemPeak          *float64                  `json:"memPeak"`
	MemHistory       []float64                 `json:"memHistory"`
	ManagedNAT       *RouterOSManagedNATHealth `json:"managedNat,omitempty"`
}

type RouterOSAPIService struct {
	mu              sync.Mutex
	status          RouterOSAPIStatus
	samples         []routerOSCPUSample
	memSamples      []routerOSMemSample
	cpuPeakBuckets  []routerOSCPUPeakBucket
	memPeakBuckets  []routerOSMemPeakBucket
	lastUptime      *int64
	lastNATHealth   *RouterOSManagedNATHealth
	nextNATHealthAt time.Time
	next            time.Time
	checking        bool
	probe           func(context.Context, string, string, string) routeros.ResourceSnapshot
	natHealthProbe  func(context.Context, RouterOSAPIConfig) *RouterOSManagedNATHealth
	now             func() time.Time
}

var defaultRouterOSAPIService = &RouterOSAPIService{}

// DefaultRouterOSAPIService returns the process-wide shared RouterOSAPIService
// instance so background CPU/RAM monitoring jobs and the Overview API share one
// cached snapshot and one continuous 24h peak history even when Overview is closed.
func DefaultRouterOSAPIService() *RouterOSAPIService {
	return defaultRouterOSAPIService
}

func (s *RouterOSAPIService) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func roundTenth(v float64) float64 {
	return math.Round(v*10) / 10
}

func (s *RouterOSAPIService) recordCPUPeakLocked(at time.Time, load int) {
	minute := at.Unix() / 60
	cutoffMinute := at.Add(-routerOSPeakWindow).Unix() / 60
	kept := s.cpuPeakBuckets[:0]
	for _, b := range s.cpuPeakBuckets {
		if b.minute >= cutoffMinute {
			kept = append(kept, b)
		}
	}
	s.cpuPeakBuckets = kept
	if n := len(s.cpuPeakBuckets); n > 0 && s.cpuPeakBuckets[n-1].minute == minute {
		if load > s.cpuPeakBuckets[n-1].peak {
			s.cpuPeakBuckets[n-1].peak = load
		}
		return
	}
	s.cpuPeakBuckets = append(s.cpuPeakBuckets, routerOSCPUPeakBucket{minute: minute, peak: load})
}

func (s *RouterOSAPIService) recordMemPeakLocked(at time.Time, pct float64) {
	minute := at.Unix() / 60
	cutoffMinute := at.Add(-routerOSPeakWindow).Unix() / 60
	kept := s.memPeakBuckets[:0]
	for _, b := range s.memPeakBuckets {
		if b.minute >= cutoffMinute {
			kept = append(kept, b)
		}
	}
	s.memPeakBuckets = kept
	if n := len(s.memPeakBuckets); n > 0 && s.memPeakBuckets[n-1].minute == minute {
		if pct > s.memPeakBuckets[n-1].peak {
			s.memPeakBuckets[n-1].peak = pct
		}
		return
	}
	s.memPeakBuckets = append(s.memPeakBuckets, routerOSMemPeakBucket{minute: minute, peak: pct})
}

func (s *RouterOSAPIService) pruneAndSummarizeLocked(now time.Time) (*float64, *int, []int) {
	cutoff := now.Add(-routerOSHistoryWindow)
	kept := s.samples[:0]
	for _, sample := range s.samples {
		if !sample.at.Before(cutoff) {
			kept = append(kept, sample)
		}
	}
	s.samples = kept
	if len(s.samples) > routerOSAvgSampleMax {
		s.samples = append([]routerOSCPUSample(nil), s.samples[len(s.samples)-routerOSAvgSampleMax:]...)
	}
	cutoffMinute := now.Add(-routerOSPeakWindow).Unix() / 60
	keptPeaks := s.cpuPeakBuckets[:0]
	for _, b := range s.cpuPeakBuckets {
		if b.minute >= cutoffMinute {
			keptPeaks = append(keptPeaks, b)
		}
	}
	s.cpuPeakBuckets = keptPeaks

	if len(s.samples) == 0 {
		return nil, nil, []int{}
	}
	sum := 0
	peak := s.samples[0].load
	for _, sample := range s.samples {
		sum += sample.load
		if sample.load > peak {
			peak = sample.load
		}
	}
	for _, b := range s.cpuPeakBuckets {
		if b.peak > peak {
			peak = b.peak
		}
	}
	if s == defaultRouterOSAPIService {
		if persisted := defaultOverviewPeaks.ObserveCPU(now, peak); persisted > peak {
			peak = persisted
		}
	}
	histStart := 0
	if len(s.samples) > routerOSHistoryMax {
		histStart = len(s.samples) - routerOSHistoryMax
	}
	history := make([]int, len(s.samples)-histStart)
	for i, sample := range s.samples[histStart:] {
		history[i] = sample.load
	}
	avg := roundTenth(float64(sum) / float64(len(s.samples)))
	return &avg, &peak, history
}

func (s *RouterOSAPIService) pruneAndSummarizeMemLocked(now time.Time) (*float64, *float64, []float64) {
	cutoff := now.Add(-routerOSHistoryWindow)
	kept := s.memSamples[:0]
	for _, sample := range s.memSamples {
		if !sample.at.Before(cutoff) {
			kept = append(kept, sample)
		}
	}
	s.memSamples = kept
	if len(s.memSamples) > routerOSAvgSampleMax {
		s.memSamples = append([]routerOSMemSample(nil), s.memSamples[len(s.memSamples)-routerOSAvgSampleMax:]...)
	}
	cutoffMinute := now.Add(-routerOSPeakWindow).Unix() / 60
	keptPeaks := s.memPeakBuckets[:0]
	for _, b := range s.memPeakBuckets {
		if b.minute >= cutoffMinute {
			keptPeaks = append(keptPeaks, b)
		}
	}
	s.memPeakBuckets = keptPeaks

	if len(s.memSamples) == 0 {
		return nil, nil, []float64{}
	}
	sum := 0.0
	peak := s.memSamples[0].percent
	for _, sample := range s.memSamples {
		sum += sample.percent
		if sample.percent > peak {
			peak = sample.percent
		}
	}
	for _, b := range s.memPeakBuckets {
		if b.peak > peak {
			peak = b.peak
		}
	}
	if s == defaultRouterOSAPIService {
		if persisted := defaultOverviewPeaks.ObserveMem(now, peak); persisted > peak {
			peak = persisted
		}
	}
	histStart := 0
	if len(s.memSamples) > routerOSHistoryMax {
		histStart = len(s.memSamples) - routerOSHistoryMax
	}
	history := make([]float64, len(s.memSamples)-histStart)
	for i, sample := range s.memSamples[histStart:] {
		history[i] = sample.percent
	}
	avg := roundTenth(sum / float64(len(s.memSamples)))
	peakRounded := roundTenth(peak)
	return &avg, &peakRounded, history
}

// RouterOSAPIConfig holds the single unified RouterOS API account configured
// in Panel Settings (Settings -> RouterOS).
type RouterOSAPIConfig struct {
	State            string
	Host             string
	Port             int
	Username         string
	Password         string
	ContainerComment string
}

// routerOSConfigOverride is used only by unit tests to inject RouterOS API config.
var routerOSConfigOverride func() RouterOSAPIConfig

// resolveRouterOSAPIConfig reads the single unified RouterOS API account from
// Panel Settings (Settings -> RouterOS), powering telemetry, container status/logs/restart,
// SSL port-80 status, Managed NAT, Diagnostics, and Docker Hub updates.
func resolveRouterOSAPIConfig() RouterOSAPIConfig {
	if routerOSConfigOverride != nil {
		return routerOSConfigOverride()
	}
	if database.GetDB() == nil {
		return RouterOSAPIConfig{State: "not_configured"}
	}
	var settingService SettingService
	allSetting, err := settingService.GetAllSetting()
	if err != nil || allSetting == nil {
		return RouterOSAPIConfig{State: "not_configured"}
	}
	host := strings.TrimSpace(allSetting.RouterosNatHost)
	user := strings.TrimSpace(allSetting.RouterosNatUsername)
	pass := allSetting.RouterosNatPassword
	if host == "" && user == "" && pass == "" {
		return RouterOSAPIConfig{State: "not_configured"}
	}
	if pass == "" && !allSetting.RouterosNatEnable &&
		(host == "" || host == defaultValueMap["routerosNatHost"]) &&
		(user == "" || user == defaultValueMap["routerosNatUsername"]) {
		return RouterOSAPIConfig{State: "not_configured"}
	}
	validHost, ok := routeros.ValidatePrivateHost(host)
	if !ok || user == "" || pass == "" {
		return RouterOSAPIConfig{State: "invalid_configuration"}
	}
	port := allSetting.RouterosNatPort
	if port <= 0 || port > 65535 {
		port = routeros.DefaultAPIPort
	}
	comment := strings.TrimSpace(allSetting.RouterosContainerComment)
	if comment == "" {
		comment = "[Mikrozia:container] Container"
	}
	return RouterOSAPIConfig{
		State:            "connecting",
		Host:             validHost,
		Port:             port,
		Username:         user,
		Password:         pass,
		ContainerComment: comment,
	}
}

func (s *RouterOSAPIService) effectiveRouterOSAPIConfig() RouterOSAPIConfig {
	return resolveRouterOSAPIConfig()
}

// EvaluateManagedNATHealth compares live Mikrozia-owned NAT rules from RouterOS
// against local enabled inbounds (and optional panel/sub service ports) to
// report rule count, missing rules, and orphaned rules without mutating state.
func EvaluateManagedNATHealth(
	rules []routeros.ManagedNATRule,
	inbounds []*model.Inbound,
	manageServices bool,
	webPort int,
	subEnable bool,
	subPort int,
) RouterOSManagedNATHealth {
	validInboundIDs := make(map[int]bool, len(inbounds))
	expectedInbound := make(map[string]bool)
	for _, ib := range inbounds {
		if ib == nil || (ib.NodeID != nil && *ib.NodeID > 0) {
			continue
		}
		validInboundIDs[ib.Id] = true
		if !ib.Enable {
			continue
		}
		for _, proto := range ProtocolsForInbound(ib) {
			key := fmt.Sprintf("%d:%s:%d", ib.Id, strings.ToLower(proto), ib.Port)
			expectedInbound[key] = true
		}
	}

	expectedServices := make(map[string]bool)
	if manageServices {
		if webPort > 0 {
			expectedServices[fmt.Sprintf("panel:%d", webPort)] = true
		}
		if subEnable && subPort > 0 && subPort != webPort {
			expectedServices[fmt.Sprintf("sub:%d", subPort)] = true
		}
	}

	matchedInbound := make(map[string]bool)
	matchedServices := make(map[string]bool)
	orphanCount := 0
	for _, r := range rules {
		if r.InboundID > 0 {
			if !validInboundIDs[r.InboundID] {
				orphanCount++
				continue
			}
			if !r.Disabled {
				key := fmt.Sprintf("%d:%s:%s", r.InboundID, strings.ToLower(strings.TrimSpace(r.Protocol)), strings.TrimSpace(r.DstPort))
				matchedInbound[key] = true
			}
		} else if r.Service != "" && !r.Disabled {
			key := fmt.Sprintf("%s:%s", strings.ToLower(strings.TrimSpace(r.Service)), strings.TrimSpace(r.DstPort))
			matchedServices[key] = true
		}
	}

	missingCount := 0
	for key := range expectedInbound {
		if !matchedInbound[key] {
			missingCount++
		}
	}
	for key := range expectedServices {
		if !matchedServices[key] {
			missingCount++
		}
	}

	state := "in_sync"
	if missingCount > 0 || orphanCount > 0 {
		state = "drift"
	}
	return RouterOSManagedNATHealth{
		Enabled:      true,
		State:        state,
		RuleCount:    len(rules),
		MissingCount: missingCount,
		OrphanCount:  orphanCount,
	}
}

func defaultNATHealthProbe(ctx context.Context, cfg RouterOSAPIConfig) *RouterOSManagedNATHealth {
	db := database.GetDB()
	if db == nil {
		return nil
	}
	var settingService SettingService
	allSetting, err := settingService.GetAllSetting()
	if err != nil || allSetting == nil {
		return nil
	}
	if !allSetting.RouterosNatEnable {
		return &RouterOSManagedNATHealth{
			Enabled: false,
			State:   "disabled",
		}
	}
	natCfg := routeros.NATConnConfig{
		Host:     cfg.Host,
		Port:     cfg.Port,
		Username: cfg.Username,
		Password: cfg.Password,
	}
	rules, state := (routeros.Client{}).ListManagedNATRules(ctx, natCfg)
	if state != "ok" {
		return &RouterOSManagedNATHealth{
			Enabled: true,
			State:   "error",
		}
	}
	var inbounds []*model.Inbound
	if err := db.Find(&inbounds).Error; err != nil {
		return &RouterOSManagedNATHealth{
			Enabled:   true,
			State:     "error",
			RuleCount: len(rules),
		}
	}
	health := EvaluateManagedNATHealth(
		rules,
		inbounds,
		allSetting.RouterosNatManageServices,
		allSetting.WebPort,
		allSetting.SubEnable,
		allSetting.SubPort,
	)
	return &health
}

// Status coalesces all viewers into at most one four-second probe per two seconds.
func (s *RouterOSAPIService) Status() RouterOSAPIStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.currentTime()
	cfg := s.effectiveRouterOSAPIConfig()
	if cfg.State != "connecting" {
		s.samples = nil
		s.memSamples = nil
		s.cpuPeakBuckets = nil
		s.memPeakBuckets = nil
		s.lastUptime = nil
		s.lastNATHealth = nil
		s.nextNATHealthAt = time.Time{}
		s.status = RouterOSAPIStatus{State: cfg.State, CpuHistory: []int{}, MemHistory: []float64{}}
		s.next = time.Time{}
		return RouterOSAPIStatus{State: cfg.State, CpuHistory: []int{}, MemHistory: []float64{}}
	}
	if s.status.State == "" || s.status.State == "not_configured" || s.status.State == "invalid_configuration" {
		s.status.State = "connecting"
	}
	if !s.checking && !now.Before(s.next) {
		s.checking = true
		probe := s.probe
		if probe == nil {
			probe = (routeros.Client{}).ResourceSnapshot
		}
		needNATProbe := !now.Before(s.nextNATHealthAt) || s.lastNATHealth == nil
		natProbe := s.natHealthProbe
		if natProbe == nil {
			natProbe = defaultNATHealthProbe
		}
		go func() {
			snap := probe(context.Background(), cfg.Host, cfg.Username, cfg.Password)
			var probedNAT *RouterOSManagedNATHealth
			if snap.State == "connected" && needNATProbe {
				probedNAT = natProbe(context.Background(), cfg)
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			doneAt := s.currentTime()
			currentCfg := s.effectiveRouterOSAPIConfig()
			if currentCfg.State != "connecting" {
				s.samples = nil
				s.memSamples = nil
				s.cpuPeakBuckets = nil
				s.memPeakBuckets = nil
				s.lastUptime = nil
				s.lastNATHealth = nil
				s.nextNATHealthAt = time.Time{}
				s.status = RouterOSAPIStatus{State: currentCfg.State, CpuHistory: []int{}, MemHistory: []float64{}}
				s.next, s.checking = time.Time{}, false
				return
			}
			if snap.State == "connected" && snap.CPULoad != nil {
				if s.lastUptime != nil && snap.UptimeSeconds != nil && *snap.UptimeSeconds < *s.lastUptime {
					s.samples = nil
					s.memSamples = nil
					s.cpuPeakBuckets = nil
					s.memPeakBuckets = nil
				}
				var uptimePtr *int64
				if snap.UptimeSeconds != nil {
					up := *snap.UptimeSeconds
					s.lastUptime = &up
					uptimePtr = &up
				}
				if needNATProbe {
					if probedNAT != nil {
						cp := *probedNAT
						s.lastNATHealth = &cp
					}
					s.nextNATHealthAt = doneAt.Add(routerOSNATHealthInterval)
				}
				var natHealthCopy *RouterOSManagedNATHealth
				if s.lastNATHealth != nil {
					cp := *s.lastNATHealth
					natHealthCopy = &cp
				}
				s.samples = append(s.samples, routerOSCPUSample{at: doneAt, load: *snap.CPULoad})
				s.recordCPUPeakLocked(doneAt, *snap.CPULoad)
				avg, peak, history := s.pruneAndSummarizeLocked(doneAt)
				loadVal := *snap.CPULoad
				var cntPtr, freqPtr *int
				if snap.CPUCount != nil {
					c := *snap.CPUCount
					cntPtr = &c
				}
				if snap.CPUFrequencyMhz != nil {
					f := *snap.CPUFrequencyMhz
					freqPtr = &f
				}

				var memUsedPtr, memTotalPtr *uint64
				var memPctPtr *float64
				if snap.MemUsed != nil && snap.MemTotal != nil && *snap.MemTotal > 0 && *snap.MemUsed <= *snap.MemTotal {
					u := *snap.MemUsed
					tot := *snap.MemTotal
					pct := roundTenth(float64(u) / float64(tot) * 100)
					memUsedPtr = &u
					memTotalPtr = &tot
					memPctPtr = &pct
					s.memSamples = append(s.memSamples, routerOSMemSample{at: doneAt, percent: pct})
					s.recordMemPeakLocked(doneAt, pct)
				}
				memAvg, memPeak, memHistory := s.pruneAndSummarizeMemLocked(doneAt)

				s.status = RouterOSAPIStatus{
					State:            "connected",
					CheckedAt:        doneAt.Unix(),
					Version:          snap.Version,
					BoardName:        snap.BoardName,
					ArchitectureName: snap.ArchitectureName,
					UptimeSeconds:    uptimePtr,
					CPULoad:          &loadVal,
					CPUCount:         cntPtr,
					CPUFrequencyMhz:  freqPtr,
					CpuAvg:           avg,
					CpuPeak:          peak,
					CpuHistory:       history,
					MemUsed:          memUsedPtr,
					MemTotal:         memTotalPtr,
					MemPercent:       memPctPtr,
					MemAvg:           memAvg,
					MemPeak:          memPeak,
					MemHistory:       memHistory,
					ManagedNAT:       natHealthCopy,
				}
			} else {
				avg, peak, history := s.pruneAndSummarizeLocked(doneAt)
				memAvg, memPeak, memHistory := s.pruneAndSummarizeMemLocked(doneAt)
				state := snap.State
				if state == "" || state == "connected" {
					state = "invalid_reply"
				}
				s.status = RouterOSAPIStatus{
					State:      state,
					CheckedAt:  doneAt.Unix(),
					CpuAvg:     avg,
					CpuPeak:    peak,
					CpuHistory: history,
					MemAvg:     memAvg,
					MemPeak:    memPeak,
					MemHistory: memHistory,
				}
			}
			s.next, s.checking = doneAt.Add(routerOSProbeInterval), false
		}()
	}
	avg, peak, history := s.pruneAndSummarizeLocked(now)
	memAvg, memPeak, memHistory := s.pruneAndSummarizeMemLocked(now)
	status := s.status
	status.CpuAvg = avg
	status.CpuPeak = peak
	status.CpuHistory = history
	status.MemAvg = memAvg
	status.MemPeak = memPeak
	status.MemHistory = memHistory
	status.Stale = status.CheckedAt != 0 && now.Sub(time.Unix(status.CheckedAt, 0)) > routerOSStaleThreshold
	return status
}
