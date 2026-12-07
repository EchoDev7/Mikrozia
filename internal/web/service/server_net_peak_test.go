package service

import (
	"testing"
	"time"
)

func TestNetIOPeak24hWindow(t *testing.T) {
	svc := &ServerService{}
	t0 := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	// Burst at t0 (24 Mbps down ≈ 3_000_000 B/s, 8 Mbps up ≈ 1_000_000 B/s).
	peakUp, peakDown := svc.recordNetIOPeak(t0, 1_000_000, 3_000_000)
	if peakUp != 1_000_000 || peakDown != 3_000_000 {
		t.Fatalf("expected initial peak (1000000, 3000000), got (%d, %d)", peakUp, peakDown)
	}

	// Lower sample in the same minute keeps the higher peak.
	peakUp, peakDown = svc.recordNetIOPeak(t0.Add(20*time.Second), 200_000, 500_000)
	if peakUp != 1_000_000 || peakDown != 3_000_000 {
		t.Fatalf("expected same-minute peak retained, got (%d, %d)", peakUp, peakDown)
	}

	// Higher sample 10 minutes later raises peakUp while retaining peakDown.
	peakUp, peakDown = svc.recordNetIOPeak(t0.Add(10*time.Minute), 1_500_000, 400_000)
	if peakUp != 1_500_000 || peakDown != 3_000_000 {
		t.Fatalf("expected combined 24h peak (1500000, 3000000), got (%d, %d)", peakUp, peakDown)
	}

	// 23h59m after t0: original t0 download peak is still inside the 24h window.
	peakUp, peakDown = svc.recordNetIOPeak(t0.Add(23*time.Hour+59*time.Minute), 100_000, 100_000)
	if peakUp != 1_500_000 || peakDown != 3_000_000 {
		t.Fatalf("expected t0 peak still valid at 23h59m, got (%d, %d)", peakUp, peakDown)
	}

	// 24h01m after t0: t0 bucket expires, leaving the t0+10m bucket (1_500_000 up, 400_000 down).
	peakUp, peakDown = svc.recordNetIOPeak(t0.Add(24*time.Hour+time.Minute), 120_000, 150_000)
	if peakUp != 1_500_000 || peakDown != 400_000 {
		t.Fatalf("expected t0 bucket expired at 24h01m -> (1500000, 400000), got (%d, %d)", peakUp, peakDown)
	}
}
