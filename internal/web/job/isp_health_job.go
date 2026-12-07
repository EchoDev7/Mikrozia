package job

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/config"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/web/service"
)

// IspHealthJob periodically samples local RouterOS Conntrack + Xray online
// telemetry (every 30s), pulls remote-node rollups (every 2m), refreshes the
// offline ip2asn-v4.tsv.gz database (every 24h), and dispatches optional
// Telegram smart alerts.
type IspHealthJob struct {
	svc           service.IspHealthService
	mu            sync.Mutex
	lastNodeSync  time.Time
	lastAsnSync   time.Time
	lastAlertPush time.Time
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
	shouldSyncASN := j.lastAsnSync.IsZero() || time.Since(j.lastAsnSync) >= 24*time.Hour
	if shouldSyncASN {
		j.lastAsnSync = time.Now()
	}
	shouldPushAlerts := j.lastAlertPush.IsZero() || time.Since(j.lastAlertPush) >= 5*time.Minute
	if shouldPushAlerts {
		j.lastAlertPush = time.Now()
	}
	j.mu.Unlock()

	if shouldSyncNodes {
		j.svc.SyncRemoteNodes(ctx, 24)
		j.svc.ProbeRouterOSGateway(ctx)
	}
	if shouldPushAlerts {
		j.svc.DispatchTelegramAlerts()
	}
	if shouldSyncASN {
		go func() {
			geodataDir := filepath.Join(config.GetDBFolderPath(), "geodata")
			_ = insight.DefaultResolver().SyncIP2ASNDatabase(context.Background(), geodataDir)
		}()
	}
}
