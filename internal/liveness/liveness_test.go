package liveness

import (
	"testing"
	"time"
)

func TestClassifyThresholdsAndHysteresis(t *testing.T) {
	tr := Thresholds{Stale: 2 * time.Minute, Offline: 10 * time.Minute, Hysteresis: 5 * time.Second}
	if err := tr.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	at := func(age time.Duration) time.Time { return now.Add(-age) }

	cases := []struct {
		prev string
		age  time.Duration
		want string
	}{
		{StatusOnline, 30 * time.Second, StatusOnline},
		{StatusOnline, 2*time.Minute + 4*time.Second, StatusOnline}, // hysteresis keeps online
		{StatusOnline, 2*time.Minute + 6*time.Second, StatusStale},
		{StatusOnline, 10*time.Minute + 4*time.Second, StatusStale},
		{StatusOnline, 10*time.Minute + 6*time.Second, StatusOffline},
		{StatusStale, 2 * time.Minute, StatusOnline},
		{StatusStale, 2*time.Minute + time.Second, StatusStale},
		{StatusStale, 10*time.Minute + 4*time.Second, StatusStale},
		{StatusStale, 10*time.Minute + 6*time.Second, StatusOffline},
		{StatusOffline, 11 * time.Minute, StatusOffline},
		{StatusOffline, 30 * time.Second, StatusOnline},
		{"unassigned", time.Hour, "unassigned"},
		{"retired", time.Hour, "retired"},
		{StatusOnline, 0, StatusOffline}, // zero lastSeen
	}
	for _, tc := range cases {
		var lastSeen time.Time
		if tc.age > 0 {
			lastSeen = at(tc.age)
		}
		got := tr.Classify(tc.prev, lastSeen, now)
		if got != tc.want {
			t.Errorf("Classify(prev=%s, age=%v) = %s, want %s", tc.prev, tc.age, got, tc.want)
		}
	}
	if got := tr.Classify(StatusOnline, at(-time.Minute), now); got != StatusOnline {
		t.Errorf("future lastSeen = %s, want online", got)
	}

	bad := []Thresholds{
		{Stale: 0, Offline: time.Minute},
		{Stale: time.Minute, Offline: time.Minute},
		{Stale: time.Minute, Offline: 2 * time.Minute, Hysteresis: time.Minute},
		{Stale: time.Minute, Offline: 2 * time.Minute, Hysteresis: -time.Second},
	}
	for _, b := range bad {
		if err := b.Validate(); err == nil {
			t.Errorf("Validate(%+v) succeeded, want error", b)
		}
	}
}
