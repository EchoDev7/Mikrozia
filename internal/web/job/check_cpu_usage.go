package job

import (
	"github.com/echodev7/mikrozia/v3/internal/eventbus"
	"github.com/echodev7/mikrozia/v3/internal/util/sys"
	"github.com/echodev7/mikrozia/v3/internal/web/service"

	"github.com/shirou/gopsutil/v4/cpu"
)

// sharedRouterOSMetrics is reused by CPU and Memory alert jobs so both read
// from the same cached RouterOS API snapshot instead of opening duplicate dials.
var sharedRouterOSMetrics service.RouterOSAPIService

func readRouterOSCPUPercent() (float64, bool) {
	st := sharedRouterOSMetrics.Status()
	if st.State == "connected" && !st.Stale && st.CPULoad != nil {
		return float64(*st.CPULoad), true
	}
	return 0, false
}

// CheckCpuJob monitors CPU usage and publishes events when threshold is exceeded.
// When MikroTik RouterOS API is connected, it prefers the router's live host CPU
// load over container-local /proc/stat counters.
type CheckCpuJob struct {
	readRouterOS func() (float64, bool)
	readTimes    func(percpu bool) ([]cpu.TimesStat, error)
	last         cpu.TimesStat
	hasLast      bool
}

// NewCheckCpuJob creates a new CPU monitoring job instance.
func NewCheckCpuJob() *CheckCpuJob {
	return &CheckCpuJob{
		readRouterOS: readRouterOSCPUPercent,
		readTimes:    cpu.Times,
	}
}

// Run publishes a cpu.high event with the CPU usage since the previous run. It
// must not sample in place: cron.Stop, and so every panel restart, waits on it.
func (j *CheckCpuJob) Run() {
	if j.readRouterOS != nil {
		if percent, ok := j.readRouterOS(); ok {
			if EventBus != nil {
				EventBus.Publish(eventbus.Event{
					Type: eventbus.EventCPUHigh,
					Data: &eventbus.SystemMetricData{
						Percent: percent,
					},
				})
			}
			return
		}
	}

	readTimes := j.readTimes
	if readTimes == nil {
		readTimes = cpu.Times
	}
	times, err := readTimes(false)
	if err != nil || len(times) == 0 {
		return
	}
	prev, hadPrev := j.last, j.hasLast
	j.last, j.hasLast = times[0], true
	if !hadPrev {
		return
	}
	percent, ok := sys.CPUWorkPercent(prev, times[0])
	if !ok {
		return
	}

	if EventBus != nil {
		EventBus.Publish(eventbus.Event{
			Type: eventbus.EventCPUHigh,
			Data: &eventbus.SystemMetricData{
				Percent: percent,
			},
		})
	}
}
