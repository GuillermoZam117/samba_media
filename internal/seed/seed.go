// Package seed loads deterministic development/demo fixtures: two tenants,
// users, memberships and devices. It is intended for local development, tests
// and UAT only; it refuses to run when APP_ENV=production and requires a
// database role that can bypass RLS (superuser or BYPASSRLS).
package seed

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/auth"
)

// Fixed UUIDs for reproducible demos, UAT and smoke tests.
const (
	ClientAID = "11111111-1111-4111-8111-111111111111"
	ClientBID = "22222222-2222-4222-8222-222222222222"

	ProjectA1ID = "aaaaaaaa-1111-4111-8111-111111111111"
	ProjectA2ID = "aaaaaaaa-2222-4222-8222-222222222222"
	ProjectB1ID = "aaaaaaaa-3333-4333-8333-333333333333"

	SiteA1ID = "bbbbbbbb-1111-4111-8111-111111111111"
	SiteA2ID = "bbbbbbbb-2222-4222-8222-222222222222"
	SiteB1ID = "bbbbbbbb-3333-4333-8333-333333333333"

	UserAdminID     = "00000000-0000-4000-8000-000000000001"
	UserAdminAID    = "00000000-0000-4000-8000-000000000002"
	UserOperatorAID = "00000000-0000-4000-8000-000000000003"
	UserOperatorBID = "00000000-0000-4000-8000-000000000004"
	UserTechAID     = "00000000-0000-4000-8000-000000000005"

	DeviceA1ID = "dddddddd-1111-4111-8111-111111111111"
	DeviceB1ID = "dddddddd-2222-4222-8222-222222222222"

	// Dev-only defaults. Override with SEED_PASSWORD, SEED_ADMIN_MFA_SECRET and
	// SEED_ADMIN_A_MFA_SECRET. Never reuse these values outside local/dev.
	DefaultPassword        = "DemoPass123!"
	DefaultAdminMFASecret  = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	DefaultAdminAMFASecret = "KRSXG5CTMVRXEZLUKRSXG5CTMVRXEZLU"
)

// Options configures the seeded credentials.
type Options struct {
	Password        string
	AdminMFASecret  string
	AdminAMFASecret string
}

// DefaultOptions returns the dev defaults.
func DefaultOptions() Options {
	return Options{
		Password:        DefaultPassword,
		AdminMFASecret:  DefaultAdminMFASecret,
		AdminAMFASecret: DefaultAdminAMFASecret,
	}
}

// OptionsFromEnv reads SEED_PASSWORD and TOTP secrets from the environment,
// falling back to dev defaults.
func OptionsFromEnv() Options {
	opts := DefaultOptions()
	if v := strings.TrimSpace(os.Getenv("SEED_PASSWORD")); v != "" {
		opts.Password = v
	}
	if v := strings.TrimSpace(os.Getenv("SEED_ADMIN_MFA_SECRET")); v != "" {
		opts.AdminMFASecret = v
	}
	if v := strings.TrimSpace(os.Getenv("SEED_ADMIN_A_MFA_SECRET")); v != "" {
		opts.AdminAMFASecret = v
	}
	return opts
}

// Result reports the seeded identifiers and dev credentials.
type Result struct {
	Clients         map[string]string
	Users           []string
	AdminMFASecret  string
	AdminAMFASecret string
	Password        string
}

// Apply inserts the seed fixtures idempotently. dsn must be a superuser or
// BYPASSRLS connection because RLS is FORCEd on tenant tables.
func Apply(ctx context.Context, dsn string, opts Options) (*Result, error) {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return nil, fmt.Errorf("refusing to seed demo data with APP_ENV=production")
	}
	if len(opts.Password) < 8 {
		return nil, fmt.Errorf("seed password must be at least 8 characters")
	}
	if _, err := auth.GenerateTOTP(opts.AdminMFASecret, time.Now()); err != nil {
		return nil, fmt.Errorf("invalid admin TOTP secret: %w", err)
	}
	if _, err := auth.GenerateTOTP(opts.AdminAMFASecret, time.Now()); err != nil {
		return nil, fmt.Errorf("invalid admin-a TOTP secret: %w", err)
	}

	hash, err := auth.HashPassword(opts.Password)
	if err != nil {
		return nil, fmt.Errorf("hash seed password: %w", err)
	}

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(ctx)

	var super, bypass bool
	if err := conn.QueryRow(ctx, `
		SELECT r.rolsuper, r.rolbypassrls
		FROM pg_roles r WHERE r.rolname = current_user`).Scan(&super, &bypass); err != nil {
		return nil, fmt.Errorf("check role privileges: %w", err)
	}
	if !super && !bypass {
		return nil, fmt.Errorf("seed requires a superuser or BYPASSRLS role (current role cannot bypass RLS)")
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	exec := func(sql string, args ...any) error {
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			return fmt.Errorf("seed exec: %w", err)
		}
		return nil
	}

	for _, c := range []struct{ id, name string }{
		{ClientAID, "Cliente Demo A"},
		{ClientBID, "Cliente Demo B"},
	} {
		if err := exec(`INSERT INTO clients (id, name) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, c.id, c.name); err != nil {
			return nil, err
		}
	}

	for _, p := range []struct{ id, clientID, name string }{
		{ProjectA1ID, ClientAID, "Proyecto Norte"},
		{ProjectA2ID, ClientAID, "Proyecto Sur"},
		{ProjectB1ID, ClientBID, "Proyecto Cliente B"},
	} {
		if err := exec(`INSERT INTO projects (id, client_id, name) VALUES ($1, $2, $3) ON CONFLICT (id) DO NOTHING`,
			p.id, p.clientID, p.name); err != nil {
			return nil, err
		}
	}
	for _, s := range []struct{ id, clientID, projectID, name string }{
		{SiteA1ID, ClientAID, ProjectA1ID, "Sucursal Centro"},
		{SiteA2ID, ClientAID, ProjectA2ID, "Sucursal Sur"},
		{SiteB1ID, ClientBID, ProjectB1ID, "Sucursal B"},
	} {
		if err := exec(`INSERT INTO sites (id, client_id, project_id, name) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`,
			s.id, s.clientID, s.projectID, s.name); err != nil {
			return nil, err
		}
	}

	adminSecret := opts.AdminMFASecret
	adminASecret := opts.AdminAMFASecret
	users := []struct {
		id, email, displayName string
		platformAdmin          bool
		mfaEnabled             bool
		mfaSecret              *string
	}{
		{UserAdminID, "admin@samba.test", "Admin Plataforma", true, true, &adminSecret},
		{UserAdminAID, "admin-a@samba.test", "Admin Cliente A", false, true, &adminASecret},
		{UserOperatorAID, "operator-a@samba.test", "Operador A", false, false, nil},
		{UserOperatorBID, "operator-b@samba.test", "Operador B", false, false, nil},
		{UserTechAID, "tech-a@samba.test", "Técnico Sitio A", false, false, nil},
	}
	for _, u := range users {
		if err := exec(`
			INSERT INTO users (id, email, display_name, password_hash, status, is_platform_admin, mfa_enabled, mfa_secret)
			VALUES ($1, $2, $3, $4, 'active', $5, $6, $7)
			ON CONFLICT (id) DO NOTHING`,
			u.id, u.email, u.displayName, hash, u.platformAdmin, u.mfaEnabled, u.mfaSecret); err != nil {
			return nil, err
		}
	}

	projA1 := ProjectA1ID
	siteA1 := SiteA1ID
	memberships := []struct {
		userID    string
		role      string
		clientID  string
		projectID *string
		siteID    *string
	}{
		{UserAdminAID, auth.RoleClientAdmin, ClientAID, nil, nil},
		{UserOperatorAID, auth.RoleOperator, ClientAID, nil, nil},
		{UserOperatorBID, auth.RoleOperator, ClientBID, nil, nil},
		{UserTechAID, auth.RoleTechnician, ClientAID, &projA1, &siteA1},
	}
	for _, m := range memberships {
		if err := exec(`
			INSERT INTO memberships (user_id, role_id, client_id, project_id, site_id)
			VALUES ($1, (SELECT id FROM roles WHERE key = $2), $3, $4, $5)
			ON CONFLICT DO NOTHING`,
			m.userID, m.role, m.clientID, m.projectID, m.siteID); err != nil {
			return nil, err
		}
	}

	if err := exec(`
		INSERT INTO devices (id, client_id, project_id, site_id, name, os, arch, status)
		VALUES ($1, $2, $3, $4, 'Player Recepción A', 'linux', 'amd64', 'offline')
		ON CONFLICT (id) DO NOTHING`,
		DeviceA1ID, ClientAID, ProjectA1ID, SiteA1ID); err != nil {
		return nil, err
	}
	if err := exec(`
		INSERT INTO devices (id, client_id, project_id, site_id, name, os, arch, status)
		VALUES ($1, $2, $3, $4, 'Player Sucursal B', 'linux', 'amd64', 'offline')
		ON CONFLICT (id) DO NOTHING`,
		DeviceB1ID, ClientBID, ProjectB1ID, SiteB1ID); err != nil {
		return nil, err
	}

	if err := exec(`
		INSERT INTO audit_logs (tenant_id, actor_type, actor_id, action, entity_type, entity_id, payload_json)
		VALUES (NULL, 'system', 'seed', 'seed.apply', 'system', 'dev-seed', '{"env":"development"}'::jsonb)`); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &Result{
		Clients:         map[string]string{"A": ClientAID, "B": ClientBID},
		Users:           []string{"admin@samba.test", "admin-a@samba.test", "operator-a@samba.test", "operator-b@samba.test", "tech-a@samba.test"},
		AdminMFASecret:  adminSecret,
		AdminAMFASecret: adminASecret,
		Password:        opts.Password,
	}, nil
}
