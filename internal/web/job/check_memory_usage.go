package job

import (
	"github.com/echodev7/mikrozia/v3/internal/eventbus"
	"github.com/echodev7/mikrozia/v3/internal/web/service"

	"github.com/shirou/gopsutil/v4/mem"
)

func readRouterOSMemPercent() (float64, bool) {
	st := service.DefaultRouterOSAPIService().Status()
	if st.State == "connected" && !st.Stale && st.MemPercent != nil {
		return *st.MemPercent, true
	}
	return 0, false
}

// CheckMemJob monitors memory usage and publishes events when threshold is exceeded.
// When MikroTik RouterOS API is connected, it prefers the router's live host memory
// percentage over container-local memory counters.
type CheckMemJob struct {
	readRouterOS func() (float64, bool)
	readMem      func() (*mem.VirtualMemoryStat, error)
}

// NewCheckMemJob creates a new memory monitoring job instance.
func NewCheckMemJob() *CheckMemJob {
	return &CheckMemJob{
		readRouterOS: readRouterOSMemPercent,
		readMem:      mem.VirtualMemory,
	}
}

// Run checks memory usage and publishes a memory.high event with raw metric data.
func (j *CheckMemJob) Run() {
	if j.readRouterOS != nil {
		if percent, ok := j.readRouterOS(); ok {
			if EventBus != nil {
				EventBus.Publish(eventbus.Event{
					Type: eventbus.EventMemoryHigh,
					Data: &eventbus.SystemMetricData{
						Percent: percent,
					},
				})
			}
			return
		}
	}

	readMem := j.readMem
	if readMem == nil {
		readMem = mem.VirtualMemory
	}
	memInfo, err := readMem()
	if err != nil || memInfo == nil {
		return
	}

	if EventBus != nil {
		EventBus.Publish(eventbus.Event{
			Type: eventbus.EventMemoryHigh,
			Data: &eventbus.SystemMetricData{
				Percent: memInfo.UsedPercent,
			},
		})
	}
}
