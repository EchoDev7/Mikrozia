package web

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

func TestCronClockGuard_ResyncsOnBackwardWallClockStep(t *testing.T) {
	base := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	var step atomic.Int32
	samples := []clockSample{
		{mono: base, wall: base},
		{mono: base.Add(5 * time.Second), wall: base.Add(5 * time.Second)},
		// Wall clock jumps backward by 10 minutes while monotonic advances 5s
		{mono: base.Add(10 * time.Second), wall: base.Add(-10 * time.Minute)},
	}

	c := cron.New(cron.WithSeconds())
	c.Start()
	defer c.Stop()

	resynced := make(chan time.Duration, 2)
	g := newCronClockGuard(
		context.Background(),
		c,
		5*time.Millisecond,
		2*time.Second,
		func() clockSample {
			i := int(step.Add(1) - 1)
			if i >= len(samples) {
				return samples[len(samples)-1]
			}
			return samples[i]
		},
		func(shift time.Duration) {
			resynced <- shift
		},
	)
	defer g.Stop()

	select {
	case shift := <-resynced:
		if shift < 9*time.Minute {
			t.Fatalf("expected backward shift >= 9m, got %s", shift)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cronClockGuard to resync on backward clock step")
	}
}
