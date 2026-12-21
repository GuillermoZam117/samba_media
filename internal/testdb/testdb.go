// Package testdb provisions ephemeral PostgreSQL databases for integration
// tests. It connects with an administrative DSN, applies the embedded
// migrations, enables the samba_app login and returns DSNs for both roles.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/db/migrations"
)

// DefaultAdminDSN points to the local development PostgreSQL used by the
// integration harness (see compose.dev.yml / Makefile). Override with
// TEST_ADMIN_DSN.
const DefaultAdminDSN = "postgres://postgres:postgres@127.0.0.1:55432/postgres?sslmode=disable"

// AdminDSN returns the configured administrative DSN.
func AdminDSN() string {
	if v := strings.TrimSpace(os.Getenv("TEST_ADMIN_DSN")); v != "" {
		return v
	}
	return DefaultAdminDSN
}

// DB is an ephemeral test database.
type DB struct {
	Name        string
	AdminDSN    string // superuser DSN bound to the ephemeral database
	AppDSN      string // samba_app (RLS enforced, NOBYPASSRLS) DSN
	AppPassword string
}

// CreateEmpty creates a new empty database without applying migrations.
func CreateEmpty(ctx context.Context) (*DB, error) {
	adminDSN := AdminDSN()
	maint, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		return nil, fmt.Errorf("testdb: connect admin: %w", err)
	}
	defer maint.Close(ctx)

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return nil, fmt.Errorf("testdb: random name: %w", err)
	}
	name := "samba_test_" + hex.EncodeToString(suffix)

	if _, err := maint.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		return nil, fmt.Errorf("testdb: create database: %w", err)
	}

	dbAdminDSN, err := replaceDSN(adminDSN, name, "", "")
	if err != nil {
		_ = dropDatabase(ctx, adminDSN, name)
		return nil, err
	}
	return &DB{Name: name, AdminDSN: dbAdminDSN}, nil
}

// EnableAppLogin sets a random password on samba_app and returns its DSN.
func (db *DB) EnableAppLogin(ctx context.Context) (string, error) {
	pwBytes := make([]byte, 18)
	if _, err := rand.Read(pwBytes); err != nil {
		return "", fmt.Errorf("testdb: random password: %w", err)
	}
	appPassword := "test_" + hex.EncodeToString(pwBytes)
	if err := migrations.EnsureAppLogin(ctx, db.AdminDSN, appPassword); err != nil {
		return "", fmt.Errorf("testdb: ensure app login: %w", err)
	}
	appDSN, err := replaceDSN(AdminDSN(), db.Name, "samba_app", appPassword)
	if err != nil {
		return "", err
	}
	db.AppPassword = appPassword
	db.AppDSN = appDSN
	return appDSN, nil
}

// Create creates a new database, migrates it and enables samba_app login.
func Create(ctx context.Context) (*DB, error) {
	db, err := CreateEmpty(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := migrations.Migrate(ctx, db.AdminDSN, 0); err != nil {
		_ = dropDatabase(ctx, AdminDSN(), db.Name)
		return nil, fmt.Errorf("testdb: migrate: %w", err)
	}
	if _, err := db.EnableAppLogin(ctx); err != nil {
		_ = dropDatabase(ctx, AdminDSN(), db.Name)
		return nil, err
	}
	return db, nil
}

// Drop terminates connections and drops the ephemeral database. It uses a
// fresh administrative connection so it also works after tests closed pools.
func (db *DB) Drop(ctx context.Context) error {
	return dropDatabase(ctx, AdminDSN(), db.Name)
}

func dropDatabase(ctx context.Context, adminDSN, name string) error {
	conn, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		return fmt.Errorf("testdb: connect admin for drop: %w", err)
	}
	defer conn.Close(ctx)
	_, _ = conn.Exec(ctx, `
		SELECT pg_terminate_backend(pid)
		FROM pg_stat_activity
		WHERE datname = $1 AND pid <> pg_backend_pid()`, name)
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()); err != nil {
		return fmt.Errorf("testdb: drop database: %w", err)
	}
	return nil
}

// replaceDSN rewrites the database name and optionally the credentials of a
// URL-style PostgreSQL DSN.
func replaceDSN(dsn, dbName, user, password string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("testdb: parse dsn: %w", err)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", fmt.Errorf("testdb: DSN must be a postgres:// URL")
	}
	u.Path = "/" + dbName
	if user != "" {
		u.User = url.UserPassword(user, password)
	}
	return u.String(), nil
}

// WaitForReady pings the given DSN until it succeeds or the timeout expires.
func WaitForReady(ctx context.Context, dsn string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		conn, err := pgx.Connect(ctx, dsn)
		if err == nil {
			_ = conn.Close(ctx)
			return nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return fmt.Errorf("testdb: database not ready after %s: %w", timeout, lastErr)
}
