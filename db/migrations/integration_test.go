//go:build integration

package migrations_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/db/migrations"
	"github.com/sambamedia/samba-media/internal/testdb"
)

func integrationContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestIntegrationMigrationsFreshPartialAndIdempotent(t *testing.T) {
	ctx := integrationContext(t)
	db, err := testdb.CreateEmpty(ctx)
	if err != nil {
		t.Fatalf("CreateEmpty: %v", err)
	}
	t.Cleanup(func() { _ = db.Drop(context.Background()) })

	latest, err := migrations.LatestVersion()
	if err != nil {
		t.Fatalf("LatestVersion: %v", err)
	}
	if latest != 5 {
		t.Fatalf("LatestVersion = %d, want 5", latest)
	}
	all, err := migrations.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 5 || all[0].Version != 1 || all[1].Version != 2 || all[2].Version != 3 || all[3].Version != 4 || all[4].Version != 5 {
		t.Fatalf("List = %+v, want versions 1,2,3,4,5", all)
	}
	for _, m := range all {
		if len(m.Checksum) != 64 {
			t.Errorf("migration %d checksum length = %d, want 64", m.Version, len(m.Checksum))
		}
	}

	version, err := migrations.CurrentVersion(ctx, db.AdminDSN)
	if err != nil {
		t.Fatalf("CurrentVersion (empty): %v", err)
	}
	if version != 0 {
		t.Fatalf("CurrentVersion (empty) = %d, want 0", version)
	}

	// Partial migration to version 1: foundation tables only, no RLS yet.
	applied, err := migrations.Migrate(ctx, db.AdminDSN, 1)
	if err != nil {
		t.Fatalf("Migrate(target=1): %v", err)
	}
	if applied != 1 {
		t.Fatalf("Migrate(target=1) = %d, want 1", applied)
	}
	conn, err := pgx.Connect(ctx, db.AdminDSN)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer conn.Close(ctx)

	assertTableExists := func(name string, want bool) {
		t.Helper()
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+name).Scan(&exists); err != nil {
			t.Fatalf("to_regclass(%s): %v", name, err)
		}
		if exists != want {
			t.Errorf("table %s exists = %v, want %v", name, exists, want)
		}
	}
	assertTableExists("clients", true)
	assertTableExists("sessions", true)
	var fnExists bool
	if err := conn.QueryRow(ctx, `SELECT to_regprocedure('public.app_current_client_id()') IS NOT NULL`).Scan(&fnExists); err != nil {
		t.Fatalf("to_regprocedure: %v", err)
	}
	if fnExists {
		t.Error("app_current_client_id() exists after migration 1, want only after migration 2")
	}

	// Finish to latest.
	applied, err = migrations.Migrate(ctx, db.AdminDSN, 0)
	if err != nil {
		t.Fatalf("Migrate(latest): %v", err)
	}
	if applied != 5 {
		t.Fatalf("Migrate(latest) = %d, want 5 (current version after 1->latest)", applied)
	}
	version, err = migrations.CurrentVersion(ctx, db.AdminDSN)
	if err != nil || version != 5 {
		t.Fatalf("CurrentVersion = %d, %v; want 5", version, err)
	}
	if err := conn.QueryRow(ctx, `SELECT to_regprocedure('public.app_current_client_id()') IS NOT NULL`).Scan(&fnExists); err != nil || !fnExists {
		t.Fatalf("app_current_client_id() exists = %v, err = %v; want true", fnExists, err)
	}

	// Idempotent re-run.
	applied, err = migrations.Migrate(ctx, db.AdminDSN, 0)
	if err != nil {
		t.Fatalf("Migrate (idempotent): %v", err)
	}
	if applied != 5 {
		t.Fatalf("Migrate (idempotent) = %d, want 5", applied)
	}

	// Target newer than latest is rejected.
	if _, err := migrations.Migrate(ctx, db.AdminDSN, latest+1); err == nil {
		t.Error("Migrate(target>latest) succeeded, want error")
	}

	// Roles created with the right attributes. LOGIN is intentionally not
	// asserted here: samba_app is cluster-wide and may have LOGIN enabled by
	// another database/test; EnsureAppLogin is covered separately.
	var appBypass, appSuper, appLogin, authBypass bool
	if err := conn.QueryRow(ctx, `
		SELECT rolbypassrls, rolsuper, rolcanlogin
		FROM pg_roles WHERE rolname = 'samba_app'`).Scan(&appBypass, &appSuper, &appLogin); err != nil {
		t.Fatalf("read samba_app role: %v", err)
	}
	if appBypass || appSuper {
		t.Errorf("samba_app must be NOSUPERUSER/NOBYPASSRLS, got bypass=%v super=%v", appBypass, appSuper)
	}
	_ = appLogin
	if err := conn.QueryRow(ctx, `SELECT rolbypassrls FROM pg_roles WHERE rolname = 'samba_auth'`).Scan(&authBypass); err != nil {
		t.Fatalf("read samba_auth role: %v", err)
	}
	if !authBypass {
		t.Error("samba_auth must be BYPASSRLS for auth lookup functions")
	}
}

func TestIntegrationEnsureAppLoginKeepsRLSAndLeastPrivilege(t *testing.T) {
	ctx := integrationContext(t)
	db, err := testdb.Create(ctx)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = db.Drop(context.Background()) })

	appConn, err := pgx.Connect(ctx, db.AppDSN)
	if err != nil {
		t.Fatalf("connect as samba_app: %v", err)
	}
	defer appConn.Close(ctx)

	var currentUser string
	if err := appConn.QueryRow(ctx, `SELECT current_user`).Scan(&currentUser); err != nil {
		t.Fatalf("current_user: %v", err)
	}
	if currentUser != "samba_app" {
		t.Fatalf("current_user = %q, want samba_app", currentUser)
	}

	var bypass, super bool
	if err := appConn.QueryRow(ctx, `
		SELECT r.rolbypassrls, r.rolsuper FROM pg_roles r WHERE r.rolname = current_user`).Scan(&bypass, &super); err != nil {
		t.Fatalf("role attributes: %v", err)
	}
	if bypass || super {
		t.Errorf("samba_app attributes bypass=%v super=%v, want false/false", bypass, super)
	}

	// samba_app cannot read the migrator table.
	if _, err := appConn.Exec(ctx, `SELECT version FROM schema_migrations`); err == nil {
		t.Error("samba_app can read schema_migrations, want permission denied")
	} else if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("schema_migrations error = %v, want permission denied", err)
	}

	// samba_app cannot escalate to the BYPASSRLS role.
	if _, err := appConn.Exec(ctx, `SET ROLE samba_auth`); err == nil {
		t.Error("samba_app can SET ROLE samba_auth, want permission denied")
	}

	// Auth SECURITY DEFINER functions are callable.
	if _, err := appConn.Exec(ctx, `SELECT * FROM auth_find_user_by_email('nobody@samba.test')`); err != nil {
		t.Errorf("auth_find_user_by_email not callable: %v", err)
	}
}

func TestIntegrationMigrateRejectsChecksumMismatch(t *testing.T) {
	ctx := integrationContext(t)
	db, err := testdb.Create(ctx)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = db.Drop(context.Background()) })

	conn, err := pgx.Connect(ctx, db.AdminDSN)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, `UPDATE schema_migrations SET checksum = 'tampered' WHERE version = 1`); err != nil {
		t.Fatalf("tamper checksum: %v", err)
	}
	if _, err := migrations.Migrate(ctx, db.AdminDSN, 0); err == nil {
		t.Fatal("Migrate() succeeded with tampered checksum, want error")
	} else if !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Migrate() error = %v, want checksum mismatch", err)
	}
}
