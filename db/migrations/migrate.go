// Package migrations embeds and applies the versioned PostgreSQL migrations.
package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"

	"github.com/jackc/pgx/v5"
)

//go:embed *.sql
var FS embed.FS

var filePattern = regexp.MustCompile(`^(\d{4})_([a-z0-9_]+)\.sql$`)

// Migration is one embedded SQL migration.
type Migration struct {
	Version  int
	Name     string
	SQL      string
	Checksum string
}

// List returns the embedded migrations sorted by version.
func List() ([]Migration, error) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		return nil, err
	}
	migrations := make([]Migration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		match := filePattern.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		version, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, fmt.Errorf("invalid migration version in %s: %w", entry.Name(), err)
		}
		raw, err := FS.ReadFile(entry.Name())
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		migrations = append(migrations, Migration{
			Version:  version,
			Name:     match[2],
			SQL:      string(raw),
			Checksum: hex.EncodeToString(sum[:]),
		})
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Version < migrations[j].Version })
	for i := 1; i < len(migrations); i++ {
		if migrations[i].Version == migrations[i-1].Version {
			return nil, fmt.Errorf("duplicate migration version %d", migrations[i].Version)
		}
	}
	return migrations, nil
}

// LatestVersion returns the highest embedded migration version.
func LatestVersion() (int, error) {
	all, err := List()
	if err != nil {
		return 0, err
	}
	if len(all) == 0 {
		return 0, nil
	}
	return all[len(all)-1].Version, nil
}

// Migrate applies migrations up to target (0 means latest). It is idempotent and
// rejects modified already-applied migrations by checksum.
func Migrate(ctx context.Context, dsn string, target int) (int, error) {
	all, err := List()
	if err != nil {
		return 0, err
	}
	if len(all) == 0 {
		return 0, fmt.Errorf("no migrations embedded")
	}
	latest := all[len(all)-1].Version
	if target <= 0 {
		target = latest
	}
	if target > latest {
		return 0, fmt.Errorf("target version %d is newer than latest %d", target, latest)
	}

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return 0, fmt.Errorf("connect for migrations: %w", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version integer PRIMARY KEY,
			name text NOT NULL,
			checksum text NOT NULL,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		return 0, fmt.Errorf("create schema_migrations: %w", err)
	}

	applied := map[int]string{}
	rows, err := conn.Query(ctx, `SELECT version, checksum FROM schema_migrations`)
	if err != nil {
		return 0, fmt.Errorf("read schema_migrations: %w", err)
	}
	for rows.Next() {
		var version int
		var checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			rows.Close()
			return 0, err
		}
		applied[version] = checksum
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	current := 0
	for _, m := range all {
		if prev, ok := applied[m.Version]; ok {
			if prev != m.Checksum {
				return current, fmt.Errorf("migration %04d_%s checksum mismatch", m.Version, m.Name)
			}
			if m.Version > current {
				current = m.Version
			}
			continue
		}
		if m.Version > target {
			continue
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return current, fmt.Errorf("begin migration %04d: %w", m.Version, err)
		}
		if _, err := tx.Exec(ctx, m.SQL); err != nil {
			_ = tx.Rollback(ctx)
			return current, fmt.Errorf("apply migration %04d_%s: %w", m.Version, m.Name, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations (version, name, checksum) VALUES ($1, $2, $3)`,
			m.Version, m.Name, m.Checksum,
		); err != nil {
			_ = tx.Rollback(ctx)
			return current, fmt.Errorf("record migration %04d: %w", m.Version, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return current, fmt.Errorf("commit migration %04d: %w", m.Version, err)
		}
		current = m.Version
	}

	// schema_migrations es infraestructura del migrador, no de la aplicación.
	if _, err := conn.Exec(ctx, `
		DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'samba_app') THEN
				REVOKE ALL ON TABLE schema_migrations FROM samba_app;
			END IF;
		END;
		$$`); err != nil {
		return current, fmt.Errorf("revoke schema_migrations: %w", err)
	}
	return current, nil
}

// EnsureAppLogin enables LOGIN on samba_app and sets its password. It must run
// with an administrative connection (the migration owner). The role keeps
// NOSUPERUSER/NOBYPASSRLS as defined by migration 0002.
func EnsureAppLogin(ctx context.Context, adminDSN, password string) error {
	if password == "" {
		return errors.New("migrations: app password is empty")
	}
	conn, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		return fmt.Errorf("connect for app login: %w", err)
	}
	defer conn.Close(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin app login tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// samba_app is a cluster-wide role: serialize concurrent ALTER ROLE calls
	// (for example parallel integration test packages) to avoid
	// "tuple concurrently updated".
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('samba_media.samba_app_login'))`); err != nil {
		return fmt.Errorf("lock app role: %w", err)
	}

	var stmt string
	if err := tx.QueryRow(ctx,
		`SELECT format('ALTER ROLE samba_app WITH LOGIN PASSWORD %L', $1::text)`,
		password,
	).Scan(&stmt); err != nil {
		return fmt.Errorf("prepare app login statement: %w", err)
	}
	if _, err := tx.Exec(ctx, stmt); err != nil {
		return fmt.Errorf("alter samba_app login: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit app login: %w", err)
	}
	return nil
}

// CurrentVersion returns the highest applied migration version (0 if none).
func CurrentVersion(ctx context.Context, dsn string) (int, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return 0, err
	}
	defer conn.Close(ctx)
	var exists bool
	if err := conn.QueryRow(ctx,
		`SELECT to_regclass('public.schema_migrations') IS NOT NULL`).Scan(&exists); err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}
	var version int
	if err := conn.QueryRow(ctx, `SELECT coalesce(max(version), 0) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, err
	}
	return version, nil
}
