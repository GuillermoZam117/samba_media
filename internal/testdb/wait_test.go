package testdb

import (
	"context"
	"testing"
	"time"
)

func TestWaitForReadyBadDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err := WaitForReady(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope?sslmode=disable", 100*time.Millisecond)
	if err == nil {
		t.Fatal("WaitForReady(bad DSN) succeeded, want error")
	}
}

func TestAdminDSNOverride(t *testing.T) {
	t.Setenv("TEST_ADMIN_DSN", "postgres://user:pass@host/db?sslmode=disable")
	if AdminDSN() != "postgres://user:pass@host/db?sslmode=disable" {
		t.Fatalf("AdminDSN() = %q", AdminDSN())
	}
}
