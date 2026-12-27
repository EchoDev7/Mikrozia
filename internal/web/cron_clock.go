package web

import (
	"context"
	"sync"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/echodev7/mikrozia/v3/internal/logger"
)

const (
	cronClockCheckInterval     = 5 * time.Second
	cronClockBackwardThreshold = 2 * time.Second
)

type clockSample struct {
	mono time.Time
	wall time.Time
}

func sampleSystemClock() clockSample {
	now := time.Now()
	return clockSample{mono: now, wall: now.Round(0)}
}

// backwardClockShift returns how far wall time fell behind monotonic time.
// Positive values above threshold indicate a backward NTP or RTC clock step.
func backwardClockShift(prev, curr clockSample) time.Duration {
	return curr.mono.Sub(prev.mono) - curr.wall.Sub(prev.wall)
}

// cronClockGuard restarts robfig/cron after a backward wall-clock jump because
// cron.Cron strips monotonic readings via Time.In and sleeps for the step size.
type cronClockGuard struct {
	cron      *cron.Cron
	interval  time.Duration
	threshold time.Duration
	sample    func() clockSample
	onResync  func(shift time.Duration)

	mu      sync.Mutex
	stopped bool
	cancel  context.CancelFunc
	done    chan struct{}
}

func startCronClockGuard(parent context.Context, c *cron.Cron) *cronClockGuard {
	return newCronClockGuard(
		parent,
		c,
		cronClockCheckInterval,
		cronClockBackwardThreshold,
		sampleSystemClock,
		func(shift time.Duration) {
			logger.Warningf("wall clock stepped backward by %s; rescheduled cron jobs", shift.Round(time.Millisecond))
		},
	)
}

func newCronClockGuard(
	parent context.Context,
	c *cron.Cron,
	interval time.Duration,
	threshold time.Duration,
	sample func() clockSample,
	onResync func(time.Duration),
) *cronClockGuard {
	ctx, cancel := context.WithCancel(parent)
	g := &cronClockGuard{
		cron:      c,
		interval:  interval,
		threshold: threshold,
		sample:    sample,
		onResync:  onResync,
		cancel:    cancel,
		done:      make(chan struct{}),
	}
	prev := sample()
	go g.run(ctx, prev)
	return g
}

func (g *cronClockGuard) run(ctx context.Context, prev clockSample) {
	defer close(g.done)
	ticker := time.NewTicker(g.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			curr := g.sample()
			shift := backwardClockShift(prev, curr)
			prev = curr
			if shift >= g.threshold {
				g.resync(shift)
			}
		}
	}
}

func (g *cronClockGuard) resync(shift time.Duration) {
	g.mu.Lock()
	if g.stopped {
		g.mu.Unlock()
		return
	}
	c := g.cron
	onResync := g.onResync
	g.mu.Unlock()

	if c != nil {
		// Stop waits for running jobs? No — Stop() only signals the loop to exit and
		// returns a context for in-flight jobs; restarting immediately re-computes
		// every entry's Next time from the updated wall clock.
		c.Stop()
		c.Start()
	}
	if onResync != nil {
		onResync(shift)
	}
}

func (g *cronClockGuard) Stop() {
	if g == nil {
		return
	}
	g.mu.Lock()
	if g.stopped {
		g.mu.Unlock()
		return
	}
	g.stopped = true
	g.mu.Unlock()
	g.cancel()
	<-g.done
}
