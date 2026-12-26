// Package liveness classifies device online/stale/offline state from the last
// heartbeat, applying hysteresis to avoid flapping near thresholds.
package liveness

import (
	"errors"
	"time"
)

const (
	StatusOnline  = "online"
	StatusStale   = "stale"
	StatusOffline = "offline"
)

// Thresholds controls when a device leaves online/stale state.
type Thresholds struct {
	Stale      time.Duration
	Offline    time.Duration
	Hysteresis time.Duration
}

// Validate checks that thresholds are coherent.
func (t Thresholds) Validate() error {
	if t.Stale <= 0 || t.Offline <= 0 {
		return errors.New("liveness: stale and offline thresholds must be positive")
	}
	if t.Offline <= t.Stale {
		return errors.New("liveness: offline threshold must be greater than stale threshold")
	}
	if t.Hysteresis < 0 || t.Hysteresis >= t.Offline-t.Stale {
		return errors.New("liveness: hysteresis must be in [0, offline-stale)")
	}
	return nil
}

// Classify returns the effective status for a device given its previous status
// and last heartbeat. Unassigned and retired devices are left untouched.
func (t Thresholds) Classify(previous string, lastSeen, now time.Time) string {
	switch previous {
	case "unassigned", "retired":
		return previous
	}
	if lastSeen.IsZero() {
		return StatusOffline
	}
	age := now.Sub(lastSeen)
	if age < 0 {
		age = 0
	}
	staleThreshold := t.Stale
	offlineThreshold := t.Offline
	switch previous {
	case StatusOnline:
		staleThreshold += t.Hysteresis
		offlineThreshold += t.Hysteresis
	case StatusStale:
		offlineThreshold += t.Hysteresis
	}
	switch {
	case age <= staleThreshold:
		return StatusOnline
	case age <= offlineThreshold:
		return StatusStale
	default:
		return StatusOffline
	}
}
