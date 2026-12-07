package service

import (
	"testing"
	"time"
)

func TestRouterOSAPIServiceTracks24hPeakAnd15mAvg(t *testing.T) {
	s := &RouterOSAPIService{}
	base := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)

	// Record a high spike at t=0
	s.samples = append(s.samples, routerOSCPUSample{at: base, load: 92})
	s.recordCPUPeakLocked(base, 92)
	s.memSamples = append(s.memSamples, routerOSMemSample{at: base, percent: 84.5})
	s.recordMemPeakLocked(base, 84.5)

	// 20 minutes later (> 15m avg window, < 24h peak window): low steady load
	t20 := base.Add(20 * time.Minute)
	s.samples = append(s.samples, routerOSCPUSample{at: t20, load: 10})
	s.recordCPUPeakLocked(t20, 10)
	s.memSamples = append(s.memSamples, routerOSMemSample{at: t20, percent: 20.0})
	s.recordMemPeakLocked(t20, 20.0)

	cpuAvg, cpuPeak, cpuHist := s.pruneAndSummarizeLocked(t20)
	if cpuAvg == nil || *cpuAvg != 10.0 {
		t.Fatalf("expected 15m cpuAvg=10.0 after 20m, got %v", cpuAvg)
	}
	if cpuPeak == nil || *cpuPeak != 92 {
		t.Fatalf("expected 24h cpuPeak=92 to persist after 20m, got %v", cpuPeak)
	}
	if len(cpuHist) != 1 || cpuHist[0] != 10 {
		t.Fatalf("expected 15m sparkline history=[10], got %v", cpuHist)
	}

	memAvg, memPeak, _ := s.pruneAndSummarizeMemLocked(t20)
	if memAvg == nil || *memAvg != 20.0 {
		t.Fatalf("expected 15m memAvg=20.0 after 20m, got %v", memAvg)
	}
	if memPeak == nil || *memPeak != 84.5 {
		t.Fatalf("expected 24h memPeak=84.5 to persist after 20m, got %v", memPeak)
	}

	// 24 hours + 2 minutes later: old spike ages out of the 24h peak window
	t25h := base.Add(24*time.Hour + 2*time.Minute)
	s.samples = append(s.samples, routerOSCPUSample{at: t25h, load: 15})
	s.recordCPUPeakLocked(t25h, 15)
	_, expiredPeak, _ := s.pruneAndSummarizeLocked(t25h)
	if expiredPeak == nil || *expiredPeak != 15 {
		t.Fatalf("expected 24h cpuPeak to expire to 15 after >24h, got %v", expiredPeak)
	}
}
