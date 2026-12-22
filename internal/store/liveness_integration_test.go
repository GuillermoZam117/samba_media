//go:build integration

package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/tenant"
)

func TestIntegrationSweepDeviceLivenessAcrossTenants(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := pgx.Connect(ctx, env.db.AdminDSN)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer admin.Close(ctx)

	now := time.Now().UTC().Truncate(time.Second)
	devA := mustUUID(t, seed.DeviceA1ID)
	devB := mustUUID(t, seed.DeviceB1ID)
	tcA := tenant.Context{ClientID: mustUUID(t, seed.ClientAID)}
	tcB := tenant.Context{ClientID: mustUUID(t, seed.ClientBID)}

	setSeen := func(seen time.Time) {
		t.Helper()
		if _, err := admin.Exec(ctx, `
			UPDATE devices SET status = 'online', last_seen = $2
			WHERE id = ANY($1::uuid[])`, []string{devA.String(), devB.String()}, seen); err != nil {
			t.Fatalf("update devices last_seen: %v", err)
		}
	}
	assertStatus := func(want string) {
		t.Helper()
		for name, tc := range map[string]tenant.Context{"A": tcA, "B": tcB} {
			id := devA
			if name == "B" {
				id = devB
			}
			d, err := env.st.GetDevice(ctx, tc, id)
			if err != nil {
				t.Fatalf("GetDevice(%s): %v", name, err)
			}
			if d.Status != want {
				t.Errorf("device %s status = %q, want %q", name, d.Status, want)
			}
		}
	}

	// Inside online hysteresis window (2m stale + 5s hysteresis): stays online.
	setSeen(now.Add(-(2*time.Minute + 2*time.Second)))
	updated, err := env.st.SweepDeviceLiveness(ctx, 2*time.Minute, 10*time.Minute, 5*time.Second, now)
	if err != nil {
		t.Fatalf("SweepDeviceLiveness(online): %v", err)
	}
	if updated != 0 {
		t.Errorf("updated = %d, want 0 within hysteresis", updated)
	}
	assertStatus("online")

	// Beyond stale threshold: both tenants transition to stale.
	setSeen(now.Add(-3 * time.Minute))
	updated, err = env.st.SweepDeviceLiveness(ctx, 2*time.Minute, 10*time.Minute, 5*time.Second, now)
	if err != nil {
		t.Fatalf("SweepDeviceLiveness(stale): %v", err)
	}
	if updated != 2 {
		t.Errorf("updated = %d, want 2", updated)
	}
	assertStatus("stale")

	// Beyond critical threshold: both transition to offline and last_offline_at is set.
	setSeen(now.Add(-11 * time.Minute))
	updated, err = env.st.SweepDeviceLiveness(ctx, 2*time.Minute, 10*time.Minute, 5*time.Second, now)
	if err != nil {
		t.Fatalf("SweepDeviceLiveness(offline): %v", err)
	}
	if updated != 2 {
		t.Errorf("updated = %d, want 2", updated)
	}
	assertStatus("offline")

	var offlineAt *time.Time
	if err := admin.QueryRow(ctx, `SELECT last_offline_at FROM devices WHERE id = $1`, devA).Scan(&offlineAt); err != nil {
		t.Fatalf("query last_offline_at: %v", err)
	}
	if offlineAt == nil {
		t.Error("last_offline_at is nil after transition to offline")
	}
}
