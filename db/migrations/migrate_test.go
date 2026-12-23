package migrations

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestEmbeddedMigrations(t *testing.T) {
	all, err := List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 5 {
		t.Fatalf("List returned %d migrations, want 5", len(all))
	}
	for i, m := range all {
		wantVersion := i + 1
		if m.Version != wantVersion {
			t.Errorf("migration[%d].Version = %d, want %d", i, m.Version, wantVersion)
		}
		if m.Name == "" || strings.TrimSpace(m.SQL) == "" {
			t.Errorf("migration %d has empty name or SQL", m.Version)
		}
		if len(m.Checksum) != 64 {
			t.Errorf("migration %d checksum length = %d, want 64", m.Version, len(m.Checksum))
		}
	}
	if all[0].Version != 1 || all[1].Version != 2 || all[2].Version != 3 || all[3].Version != 4 || all[4].Version != 5 {
		t.Fatalf("versions = %d, %d, %d, %d, %d; want 1, 2, 3, 4, 5",
			all[0].Version, all[1].Version, all[2].Version, all[3].Version, all[4].Version)
	}
	latest, err := LatestVersion()
	if err != nil {
		t.Fatalf("LatestVersion: %v", err)
	}
	if latest != 5 {
		t.Fatalf("LatestVersion = %d, want 5", latest)
	}
}

func TestMigrateRejectsFutureTargetBeforeConnecting(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := Migrate(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope?sslmode=disable", 999)
	if err == nil || !strings.Contains(err.Error(), "newer than latest") {
		t.Fatalf("Migrate(target=999) error = %v, want newer-than-latest error", err)
	}
}

func TestDatabaseHelpersReportConnectionErrors(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	badDSN := "postgres://invalid:invalid@127.0.0.1:1/nope?sslmode=disable"

	if _, err := Migrate(ctx, badDSN, 1); err == nil || !strings.Contains(err.Error(), "connect for migrations") {
		t.Errorf("Migrate(bad DSN) error = %v, want connect error", err)
	}
	if err := EnsureAppLogin(ctx, badDSN, ""); err == nil || !strings.Contains(err.Error(), "password is empty") {
		t.Errorf("EnsureAppLogin(empty password) error = %v, want password error", err)
	}
	if err := EnsureAppLogin(ctx, badDSN, "secret"); err == nil || !strings.Contains(err.Error(), "connect") {
		t.Errorf("EnsureAppLogin(bad DSN) error = %v, want connect error", err)
	}
	if _, err := CurrentVersion(ctx, badDSN); err == nil {
		t.Error("CurrentVersion(bad DSN) succeeded, want error")
	}
}

func TestListReturnsEmbeddedMigrations(t *testing.T) {
	all, err := List()
	if err != nil {
		t.Fatalf("List(): %v", err)
	}
	if len(all) == 0 {
		t.Fatal("List() returned no migrations")
	}
	for i := 1; i < len(all); i++ {
		if all[i].Version <= all[i-1].Version {
			t.Fatalf("List() not sorted: %d then %d", all[i-1].Version, all[i].Version)
		}
	}
}

func TestLatestVersion(t *testing.T) {
	latest, err := LatestVersion()
	if err != nil {
		t.Fatalf("LatestVersion(): %v", err)
	}
	if latest < 1 {
		t.Fatalf("LatestVersion() = %d, want >= 1", latest)
	}
}

func TestMigrateRejectsFutureTarget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := Migrate(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope?sslmode=disable", 999); err == nil || !strings.Contains(err.Error(), "newer than latest") {
		t.Fatalf("Migrate(future target) error = %v, want future target error", err)
	}
}
