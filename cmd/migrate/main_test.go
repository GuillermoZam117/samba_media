package main

import (
	"strings"
	"testing"
)

func TestRunNoDSN(t *testing.T) {
	t.Setenv("MIGRATE_DATABASE_URL", "")
	t.Setenv("DATABASE_URL", "")
	err := run()
	if err == nil || !strings.Contains(err.Error(), "no DSN provided") {
		t.Fatalf("run() error = %v, want no DSN provided", err)
	}
}
