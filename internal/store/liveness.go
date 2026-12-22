package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// SweepDeviceLiveness updates online/stale/offline statuses across all tenants
// using the SECURITY DEFINER SQL function. It returns the number of devices
// whose status changed.
func (s *Store) SweepDeviceLiveness(ctx context.Context, staleAfter, offlineAfter, hysteresis time.Duration, now time.Time) (int, error) {
	if staleAfter <= 0 || offlineAfter <= staleAfter {
		return 0, errors.New("store: invalid liveness thresholds")
	}
	if hysteresis < 0 || hysteresis >= offlineAfter-staleAfter {
		return 0, errors.New("store: invalid liveness hysteresis")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var updated int
	if err := s.pool.QueryRow(ctx, `SELECT sweep_device_liveness($1, $2, $3, $4)`,
		staleAfter.Seconds(), offlineAfter.Seconds(), hysteresis.Seconds(), now.UTC()).Scan(&updated); err != nil {
		return 0, fmt.Errorf("sweep device liveness: %w", err)
	}
	return updated, nil
}
