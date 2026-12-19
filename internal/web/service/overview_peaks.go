package service

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
)

const (
	overviewPeaksSettingKey  = "overviewPeaks24h"
	overviewPeakTTLSeconds   = 24 * 60 * 60
	overviewPeakMinFlushSecs = 60
)

// OverviewPeaks24h stores rolling 24-hour high-water marks across restarts so
// Overview CPU, RAM, Storage, and Network 24h peaks survive container restarts
// and image upgrades without high-frequency flash writes on MikroTik.
type OverviewPeaks24h struct {
	CpuPeak       int     `json:"cpuPeak"`
	CpuPeakAt     int64   `json:"cpuPeakAt"`
	MemPeak       float64 `json:"memPeak"`
	MemPeakAt     int64   `json:"memPeakAt"`
	DiskPeak      float64 `json:"diskPeak"`
	DiskPeakAt    int64   `json:"diskPeakAt"`
	NetPeakUp     uint64  `json:"netPeakUp"`
	NetPeakUpAt   int64   `json:"netPeakUpAt"`
	NetPeakDown   uint64  `json:"netPeakDown"`
	NetPeakDownAt int64   `json:"netPeakDownAt"`
}

// AllTimeTraffic holds cumulative panel + remote-node traffic since install.
type AllTimeTraffic struct {
	Up   int64 `json:"up"`
	Down int64 `json:"down"`
}

type overviewPeaksStore struct {
	mu          sync.Mutex
	hydrated    bool
	dirty       bool
	lastFlushAt int64
	state       OverviewPeaks24h

	trafficMu       sync.Mutex
	trafficCachedAt time.Time
	trafficCached   AllTimeTraffic
}

var defaultOverviewPeaks = &overviewPeaksStore{}

func (p *overviewPeaksStore) hydrateLocked(nowUnix int64) {
	if p.hydrated {
		return
	}
	p.hydrated = true
	if testing.Testing() {
		return
	}
	db := database.GetDB()
	if db == nil {
		return
	}
	var st model.Setting
	if err := db.Where("key = ?", overviewPeaksSettingKey).First(&st).Error; err != nil {
		return
	}
	raw := strings.TrimSpace(st.Value)
	if raw == "" {
		return
	}
	var loaded OverviewPeaks24h
	if err := json.Unmarshal([]byte(raw), &loaded); err != nil {
		return
	}
	p.state = loaded
	p.pruneExpiredLocked(nowUnix)
}

func (p *overviewPeaksStore) pruneExpiredLocked(nowUnix int64) {
	cutoff := nowUnix - overviewPeakTTLSeconds
	if p.state.CpuPeakAt < cutoff {
		p.state.CpuPeak = 0
		p.state.CpuPeakAt = 0
	}
	if p.state.MemPeakAt < cutoff {
		p.state.MemPeak = 0
		p.state.MemPeakAt = 0
	}
	if p.state.DiskPeakAt < cutoff {
		p.state.DiskPeak = 0
		p.state.DiskPeakAt = 0
	}
	if p.state.NetPeakUpAt < cutoff {
		p.state.NetPeakUp = 0
		p.state.NetPeakUpAt = 0
	}
	if p.state.NetPeakDownAt < cutoff {
		p.state.NetPeakDown = 0
		p.state.NetPeakDownAt = 0
	}
}

func (p *overviewPeaksStore) maybeFlushLocked(nowUnix int64) {
	if !p.dirty || testing.Testing() {
		return
	}
	if p.lastFlushAt > 0 && nowUnix-p.lastFlushAt < overviewPeakMinFlushSecs {
		return
	}
	db := database.GetDB()
	if db == nil {
		return
	}
	encoded, err := json.Marshal(p.state)
	if err != nil {
		return
	}
	p.dirty = false
	p.lastFlushAt = nowUnix
	payload := string(encoded)
	go func() {
		var ss SettingService
		_ = ss.saveSetting(overviewPeaksSettingKey, payload)
	}()
}

// ObserveCPU updates the persisted 24h CPU peak and returns the effective peak.
func (p *overviewPeaksStore) ObserveCPU(now time.Time, load int) int {
	nowUnix := now.Unix()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hydrateLocked(nowUnix)
	p.pruneExpiredLocked(nowUnix)
	if load > p.state.CpuPeak || p.state.CpuPeakAt == 0 {
		p.state.CpuPeak = load
		p.state.CpuPeakAt = nowUnix
		p.dirty = true
	}
	p.maybeFlushLocked(nowUnix)
	return p.state.CpuPeak
}

// ObserveMem updates the persisted 24h RAM peak and returns the effective peak.
func (p *overviewPeaksStore) ObserveMem(now time.Time, pct float64) float64 {
	nowUnix := now.Unix()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hydrateLocked(nowUnix)
	p.pruneExpiredLocked(nowUnix)
	if pct > p.state.MemPeak || p.state.MemPeakAt == 0 {
		p.state.MemPeak = pct
		p.state.MemPeakAt = nowUnix
		p.dirty = true
	}
	p.maybeFlushLocked(nowUnix)
	return p.state.MemPeak
}

// ObserveDisk updates the persisted 24h Disk peak and returns the effective peak.
func (p *overviewPeaksStore) ObserveDisk(now time.Time, pct float64) float64 {
	nowUnix := now.Unix()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hydrateLocked(nowUnix)
	p.pruneExpiredLocked(nowUnix)
	if pct > p.state.DiskPeak || p.state.DiskPeakAt == 0 {
		p.state.DiskPeak = pct
		p.state.DiskPeakAt = nowUnix
		p.dirty = true
	}
	p.maybeFlushLocked(nowUnix)
	return p.state.DiskPeak
}

// ObserveNet updates the persisted 24h network Up/Down peaks and returns them.
func (p *overviewPeaksStore) ObserveNet(now time.Time, up, down uint64) (uint64, uint64) {
	nowUnix := now.Unix()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hydrateLocked(nowUnix)
	p.pruneExpiredLocked(nowUnix)
	if up > p.state.NetPeakUp || p.state.NetPeakUpAt == 0 {
		p.state.NetPeakUp = up
		p.state.NetPeakUpAt = nowUnix
		p.dirty = true
	}
	if down > p.state.NetPeakDown || p.state.NetPeakDownAt == 0 {
		p.state.NetPeakDown = down
		p.state.NetPeakDownAt = nowUnix
		p.dirty = true
	}
	p.maybeFlushLocked(nowUnix)
	return p.state.NetPeakUp, p.state.NetPeakDown
}

// ResetRouterOSPeaks clears persisted CPU/RAM peaks when the RouterOS host
// identity changes or the user switches routers.
func (p *overviewPeaksStore) ResetRouterOSPeaks() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.state.CpuPeak = 0
	p.state.CpuPeakAt = 0
	p.state.MemPeak = 0
	p.state.MemPeakAt = 0
	p.dirty = true
}

// GetAllTimeInboundTraffic returns cumulative up/down bytes across all inbounds
// (local + synced remote nodes) since install, cached for 15s to keep
// /panel/api/server/status fast.
func (p *overviewPeaksStore) GetAllTimeInboundTraffic(now time.Time) AllTimeTraffic {
	p.trafficMu.Lock()
	if !p.trafficCachedAt.IsZero() && now.Sub(p.trafficCachedAt) < 15*time.Second {
		cached := p.trafficCached
		p.trafficMu.Unlock()
		return cached
	}
	p.trafficMu.Unlock()

	db := database.GetDB()
	if db == nil {
		return AllTimeTraffic{}
	}
	var row struct {
		Up   int64
		Down int64
	}
	if err := db.Model(&model.Inbound{}).
		Select("COALESCE(SUM(up), 0) as up, COALESCE(SUM(down), 0) as down").
		Scan(&row).Error; err != nil {
		return AllTimeTraffic{}
	}
	res := AllTimeTraffic{Up: row.Up, Down: row.Down}

	p.trafficMu.Lock()
	p.trafficCached = res
	p.trafficCachedAt = now
	p.trafficMu.Unlock()
	return res
}
