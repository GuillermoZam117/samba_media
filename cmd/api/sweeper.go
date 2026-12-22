package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/sambamedia/samba-media/internal/config"
	"github.com/sambamedia/samba-media/internal/store"
)

// runDeviceSweeper periodically transitions devices online/stale/offline from
// their last heartbeat. It stops when ctx is canceled.
func runDeviceSweeper(ctx context.Context, st *store.Store, cfg *config.Config, logger *slog.Logger) {
	sweep := func() {
		sweepCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		updated, err := st.SweepDeviceLiveness(sweepCtx, cfg.DeviceStaleAfter, cfg.DeviceOfflineAfter, cfg.DeviceHysteresis, time.Now().UTC())
		if err != nil {
			if ctx.Err() == nil {
				logger.Warn("device liveness sweep failed", "error", err)
			}
			return
		}
		if updated > 0 {
			logger.Info("device liveness updated", "devices", updated)
		}
	}

	sweep()
	ticker := time.NewTicker(cfg.DeviceSweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}
