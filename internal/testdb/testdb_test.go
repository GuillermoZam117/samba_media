//go:build integration

package testdb_test

import (
	"context"
	"testing"
	"time"

	"github.com/sambamedia/samba-media/internal/testdb"
)

func TestIntegrationTestdbCreateAndDrop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := testdb.Create(ctx)
	if err != nil {
		t.Fatalf("testdb.Create: %v", err)
	}
	if db.Name == "" || db.AppDSN == "" || db.AppPassword == "" {
		t.Fatalf("testdb.Create returned incomplete db: %+v", db)
	}
	if err := db.Drop(ctx); err != nil {
		t.Fatalf("db.Drop: %v", err)
	}
}

func TestIntegrationTestdbCreateEmptyAndDrop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := testdb.CreateEmpty(ctx)
	if err != nil {
		t.Fatalf("testdb.CreateEmpty: %v", err)
	}
	if db.Name == "" || db.AppDSN != "" {
		t.Fatalf("testdb.CreateEmpty returned incomplete db: %+v", db)
	}
	if err := db.Drop(ctx); err != nil {
		t.Fatalf("db.Drop: %v", err)
	}
}
