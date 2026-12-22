//go:build integration

package seed_test

import (
	"context"
	"testing"
	"time"

	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/testdb"
)

func TestIntegrationSeedApply(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := testdb.Create(ctx)
	if err != nil {
		t.Fatalf("testdb.Create: %v", err)
	}
	t.Cleanup(func() { _ = db.Drop(context.Background()) })

	res, err := seed.Apply(ctx, db.AdminDSN, seed.DefaultOptions())
	if err != nil {
		t.Fatalf("seed.Apply: %v", err)
	}
	if res == nil {
		t.Fatal("seed.Apply returned nil result")
	}
	if len(res.Clients) != 2 || res.Clients["A"] == "" || res.Clients["B"] == "" {
		t.Fatalf("seed.Apply clients = %+v, want 2 clients with ids", res.Clients)
	}
	if len(res.Users) == 0 {
		t.Fatalf("seed.Apply users = %v, want at least one user", res.Users)
	}
	if res.Password != seed.DefaultPassword {
		t.Fatalf("seed.Apply password = %q, want %q", res.Password, seed.DefaultPassword)
	}
	if res.AdminMFASecret != seed.DefaultAdminMFASecret || res.AdminAMFASecret != seed.DefaultAdminAMFASecret {
		t.Fatalf("seed.Apply MFA secrets not propagated: %+v", res)
	}

	// Idempotency: applying again must not fail.
	if _, err := seed.Apply(ctx, db.AdminDSN, seed.DefaultOptions()); err != nil {
		t.Fatalf("seed.Apply (second run): %v", err)
	}
}
