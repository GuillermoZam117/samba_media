// Package store wraps the PostgreSQL connection pool and tenant-scoped transactions.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sambamedia/samba-media/internal/tenant"
)

// Store is the database access layer.
type Store struct {
	pool *pgxpool.Pool
}

// Open creates a pool and verifies connectivity.
func Open(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("store: parse dsn: %w", err)
	}
	if cfg.MaxConns < 4 {
		cfg.MaxConns = 8
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("store: open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: ping: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close closes the pool.
func (s *Store) Close() { s.pool.Close() }

// Pool returns the underlying pool for auth/session queries.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

// Ping verifies database connectivity.
func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// CurrentUser returns the PostgreSQL role used by the application pool.
func (s *Store) CurrentUser(ctx context.Context) (string, error) {
	var user string
	if err := s.pool.QueryRow(ctx, `SELECT current_user`).Scan(&user); err != nil {
		return "", fmt.Errorf("store: current_user: %w", err)
	}
	return user, nil
}

// WithTenantTx runs fn inside a transaction with app.* settings applied locally.
// Settings are reset automatically at transaction end, so pooled connections
// cannot leak tenant context.
func (s *Store) WithTenantTx(ctx context.Context, tc tenant.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("store: begin tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	clientID := ""
	if tc.ClientID != uuid.Nil {
		clientID = tc.ClientID.String()
	}
	userID := ""
	if tc.UserID != uuid.Nil {
		userID = tc.UserID.String()
	}
	platform := "false"
	if tc.PlatformAdmin {
		platform = "true"
	}
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.client_id', $1, true),
		       set_config('app.user_id', $2, true),
		       set_config('app.is_platform_admin', $3, true)`,
		clientID, userID, platform,
	); err != nil {
		return fmt.Errorf("store: set tenant context: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("store: commit tenant tx: %w", err)
	}
	return nil
}

// WithTx runs fn inside a transaction without tenant settings (auth/session tables).
func (s *Store) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("store: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("store: commit tx: %w", err)
	}
	return nil
}

// IsUniqueViolation reports whether err is a PostgreSQL unique_violation.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// IsRLSViolation reports whether err is a PostgreSQL insufficient_privilege caused by RLS.
func IsRLSViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42501"
}
