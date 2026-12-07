package job

import (
	"context"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/web/service"
)

// IspHealthJob periodically samples local RouterOS Conntrack + Xray online
// telemetry (every 30s) and pulls remote-node rollups (every 2m) to power the
// Mikrozia Insight ISP Health Matrix.
type IspHealthJob struct {
	svc          service.IspHealthService
	mu           sync.Mutex
	lastNodeSync time.Time
}

func NewIspHealthJob() *IspHealthJob {
	return &IspHealthJob{}
}

func (j *IspHealthJob) Run() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	j.svc.CollectLocal(ctx)

	j.mu.Lock()
	shouldSyncNodes := j.lastNodeSync.IsZero() || time.Since(j.lastNodeSync) >= 2*time.Minute
	if shouldSyncNodes {
		j.lastNodeSync = time.Now()
	}
	j.mu.Unlock()

	if shouldSyncNodes {
		j.svc.SyncRemoteNodes(ctx, 24)
	}
}
