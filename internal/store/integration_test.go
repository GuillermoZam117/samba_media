//go:build integration

package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/tenant"
	"github.com/sambamedia/samba-media/internal/testdb"
)

type storeEnv struct {
	db *testdb.DB
	st *store.Store
}

func newStoreEnv(t *testing.T) *storeEnv {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db, err := testdb.Create(ctx)
	if err != nil {
		t.Fatalf("testdb.Create: %v", err)
	}
	t.Cleanup(func() { _ = db.Drop(context.Background()) })
	if _, err := seed.Apply(ctx, db.AdminDSN, seed.DefaultOptions()); err != nil {
		t.Fatalf("seed.Apply: %v", err)
	}
	st, err := store.Open(ctx, db.AppDSN)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(st.Close)
	return &storeEnv{db: db, st: st}
}

func mustUUID(t *testing.T, raw string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(raw)
	if err != nil {
		t.Fatalf("uuid.Parse(%q): %v", raw, err)
	}
	return id
}

func TestIntegrationStoreRLSTenantIsolation(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	clientB := mustUUID(t, seed.ClientBID)
	projectA1 := mustUUID(t, seed.ProjectA1ID)
	projectB1 := mustUUID(t, seed.ProjectB1ID)
	deviceB1 := mustUUID(t, seed.DeviceB1ID)

	role, err := env.st.CurrentUser(ctx)
	if err != nil {
		t.Fatalf("CurrentUser: %v", err)
	}
	if role != "samba_app" {
		t.Fatalf("CurrentUser = %q, want samba_app", role)
	}

	tcA := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserOperatorAID)}
	tcB := tenant.Context{ClientID: clientB, UserID: mustUUID(t, seed.UserOperatorBID)}
	all := auth.Scope{All: true}

	projectsA, err := env.st.ListProjects(ctx, tcA, all)
	if err != nil {
		t.Fatalf("ListProjects(A): %v", err)
	}
	if len(projectsA) != 2 {
		t.Fatalf("ListProjects(A) = %d, want 2", len(projectsA))
	}
	for _, p := range projectsA {
		if p.ClientID != clientA {
			t.Errorf("project %s client = %s, want tenant A", p.ID, p.ClientID)
		}
	}

	projectsB, err := env.st.ListProjects(ctx, tcB, all)
	if err != nil {
		t.Fatalf("ListProjects(B): %v", err)
	}
	if len(projectsB) != 1 || projectsB[0].ID != projectB1 {
		t.Fatalf("ListProjects(B) = %+v, want only project B1", projectsB)
	}

	// No tenant context: RLS hides everything.
	empty, err := env.st.ListProjects(ctx, tenant.Context{}, all)
	if err != nil {
		t.Fatalf("ListProjects(no context): %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("ListProjects(no context) = %d rows, want 0", len(empty))
	}

	// Cross-tenant direct read by id is hidden by RLS.
	if _, err := env.st.GetProject(ctx, tcA, projectB1); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetProject(A, B1) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.GetDevice(ctx, tcA, deviceB1); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetDevice(A, B1) error = %v, want ErrNotFound", err)
	}

	// Cross-tenant insert is rejected by WITH CHECK.
	_, err = env.st.CreateProject(ctx, tcA, "should fail")
	if err != nil {
		t.Fatalf("sanity CreateProject(A): %v", err)
	}
	// Raw cross-tenant insert under tenant A context.
	err = env.st.WithTenantTx(ctx, tcA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO projects (client_id, name) VALUES ($1, 'cross tenant')`, clientB)
		return err
	})
	if !store.IsRLSViolation(err) {
		t.Fatalf("cross-tenant insert error = %v, want RLS violation", err)
	}

	// Insert without any tenant context fails RLS.
	err = env.st.WithTenantTx(ctx, tenant.Context{}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO projects (client_id, name) VALUES ($1, 'no context')`, clientA)
		return err
	})
	if !store.IsRLSViolation(err) {
		t.Fatalf("no-context insert error = %v, want RLS violation", err)
	}

	// Lookup helper distinguishes cross-tenant (exists) from missing.
	owner, exists, err := env.st.LookupResourceTenant(ctx, "project", projectB1)
	if err != nil || !exists || owner != clientB {
		t.Fatalf("LookupResourceTenant(B1) = (%s, %v, %v), want (%s, true, nil)", owner, exists, err, clientB)
	}
	owner, exists, err = env.st.LookupResourceTenant(ctx, "device", deviceB1)
	if err != nil || !exists || owner != clientB {
		t.Fatalf("LookupResourceTenant(device B1) = (%s, %v, %v), want (%s, true, nil)", owner, exists, err, clientB)
	}
	owner, exists, err = env.st.LookupResourceTenant(ctx, "project", uuid.New())
	if err != nil || exists || owner != uuid.Nil {
		t.Fatalf("LookupResourceTenant(random) = (%s, %v, %v), want (nil, false, nil)", owner, exists, err)
	}
	// Sanity: tenant A project resolves to A.
	if owner, exists, err := env.st.LookupResourceTenant(ctx, "project", projectA1); err != nil || !exists || owner != clientA {
		t.Fatalf("LookupResourceTenant(A1) = (%s, %v, %v), want (%s, true, nil)", owner, exists, err, clientA)
	}

	// Platform admin context still requires explicit client for tenant tables.
	tcPlatform := tenant.Context{UserID: mustUUID(t, seed.UserAdminID), PlatformAdmin: true}
	if got, err := env.st.ListProjects(ctx, tcPlatform, all); err != nil {
		t.Fatalf("ListProjects(platform, no client): %v", err)
	} else if len(got) != 0 {
		t.Fatalf("ListProjects(platform, no client) = %d, want 0", len(got))
	}
	clients, err := env.st.ListClients(ctx, tcPlatform)
	if err != nil {
		t.Fatalf("ListClients(platform): %v", err)
	}
	if len(clients) < 2 {
		t.Fatalf("ListClients(platform) = %d, want >= 2", len(clients))
	}
}

func TestIntegrationStoreAuthSessionsAndMemberships(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	user, err := env.st.FindUserByEmail(ctx, "operator-a@samba.test")
	if err != nil {
		t.Fatalf("FindUserByEmail: %v", err)
	}
	if user.Email != "operator-a@samba.test" || !user.Active() || user.IsPlatformAdmin || user.MFAEnabled {
		t.Fatalf("unexpected operator-a user: %+v", user)
	}
	if !auth.VerifyPassword(user.PasswordHash, seed.DefaultPassword) {
		t.Fatal("seed password does not verify against stored hash")
	}
	if _, err := env.st.FindUserByEmail(ctx, "missing@samba.test"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("FindUserByEmail(missing) error = %v, want ErrNotFound", err)
	}

	tech, err := env.st.FindUserByEmail(ctx, "tech-a@samba.test")
	if err != nil {
		t.Fatalf("FindUserByEmail(tech): %v", err)
	}
	memberships, err := env.st.LoadMemberships(ctx, tech.ID)
	if err != nil {
		t.Fatalf("LoadMemberships(tech): %v", err)
	}
	if len(memberships) != 1 || memberships[0].Role != auth.RoleTechnician {
		t.Fatalf("tech memberships = %+v, want single technician membership", memberships)
	}
	if memberships[0].ProjectID != mustUUID(t, seed.ProjectA1ID) || memberships[0].SiteID != mustUUID(t, seed.SiteA1ID) {
		t.Fatalf("tech scope = %+v, want project A1 / site A1", memberships[0])
	}

	// Pending MFA session cannot be used as verified; verify promotes it.
	clientA := mustUUID(t, seed.ClientAID)
	expires := time.Now().UTC().Add(time.Hour)
	pendingID, err := env.st.CreateSession(ctx, tech.ID, nil, store.HashSecret("placeholder"), expires, false)
	if err != nil {
		t.Fatalf("CreateSession(pending): %v", err)
	}
	sess, err := env.st.GetSessionByID(ctx, pendingID)
	if err != nil {
		t.Fatalf("GetSessionByID: %v", err)
	}
	if sess.MFAVerified {
		t.Fatal("pending session MFAVerified = true, want false")
	}
	newHash := store.HashSecret("refresh-1")
	if err := env.st.VerifyPendingSession(ctx, pendingID, tech.ID, &clientA, newHash, expires); err != nil {
		t.Fatalf("VerifyPendingSession: %v", err)
	}
	verified, err := env.st.GetSessionByRefreshHash(ctx, newHash)
	if err != nil {
		t.Fatalf("GetSessionByRefreshHash: %v", err)
	}
	if !verified.MFAVerified || verified.ActiveClientID == nil || *verified.ActiveClientID != clientA {
		t.Fatalf("verified session = %+v, want mfaVerified with client A", verified)
	}

	// Rotate refresh: old hash stops working, new hash works.
	rotatedHash := store.HashSecret("refresh-2")
	if err := env.st.RotateSessionRefresh(ctx, pendingID, newHash, rotatedHash, expires); err != nil {
		t.Fatalf("RotateSessionRefresh: %v", err)
	}
	if _, err := env.st.GetSessionByRefreshHash(ctx, newHash); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("old refresh hash lookup error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.GetSessionByRefreshHash(ctx, rotatedHash); err != nil {
		t.Fatalf("new refresh hash lookup: %v", err)
	}

	// Revoke session.
	if err := env.st.RevokeSession(ctx, pendingID, tech.ID); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	revoked, err := env.st.GetSessionByID(ctx, pendingID)
	if err != nil {
		t.Fatalf("GetSessionByID(revoked): %v", err)
	}
	if !revoked.RevokedAt.Valid {
		t.Fatal("RevokedAt is null after RevokeSession")
	}
}

func TestIntegrationStoreEnrollmentAndDeviceLifecycle(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	projectA1 := mustUUID(t, seed.ProjectA1ID)
	siteA1 := mustUUID(t, seed.SiteA1ID)
	tcA := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserAdminAID)}

	createdBy := tcA.UserID
	code, expiresAt, err := env.st.CreateEnrollment(ctx, tcA, store.CreateEnrollmentInput{
		ClientID:  clientA,
		ProjectID: &projectA1,
		SiteID:    &siteA1,
		TTL:       5 * time.Minute,
		CreatedBy: &createdBy,
	})
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	if len(code) < 16 {
		t.Fatalf("enrollment code too short: %q", code)
	}
	if !expiresAt.After(time.Now()) {
		t.Fatalf("enrollment expiry %v is not in the future", expiresAt)
	}

	// Plaintext code must not be stored anywhere (query under tenant A context,
	// since samba_app has RLS on enrollment_codes).
	var storedHash string
	if err := env.st.WithTenantTx(ctx, tcA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT code_hash FROM enrollment_codes WHERE code_hash = $1`, store.HashSecret(code)).Scan(&storedHash)
	}); err != nil {
		t.Fatalf("enrollment code hash not found: %v", err)
	}

	// Wrong code is rejected.
	if _, err := env.st.EnrollDevice(ctx, store.HashSecret("WRONGCODE"), store.EnrollInput{
		Hostname: "bad", OS: "linux", Arch: "amd64", AgentVersion: "0.1.0",
	}); !errors.Is(err, store.ErrInvalidEnrollment) {
		t.Fatalf("EnrollDevice(wrong code) error = %v, want ErrInvalidEnrollment", err)
	}

	result, err := env.st.EnrollDevice(ctx, store.HashSecret(code), store.EnrollInput{
		Hostname:        "player-test",
		OS:              "linux",
		Arch:            "amd64",
		AgentVersion:    "0.1.0",
		ProtocolVersion: "1",
		PlayerVersion:   "0.1.0",
		Capabilities:    map[string]any{"device.reboot": map[string]any{"supported": true}},
	})
	if err != nil {
		t.Fatalf("EnrollDevice: %v", err)
	}
	if result.DeviceID == uuid.Nil || result.Token == "" {
		t.Fatalf("EnrollDevice result = %+v", result)
	}
	if result.ClientID != clientA || result.ProjectID == nil || *result.ProjectID != projectA1 ||
		result.SiteID == nil || *result.SiteID != siteA1 {
		t.Fatalf("EnrollDevice scope = %+v, want client A / project A1 / site A1", result)
	}

	// Enrollment code is single-use.
	if _, err := env.st.EnrollDevice(ctx, store.HashSecret(code), store.EnrollInput{
		Hostname: "player-test-2", OS: "linux", Arch: "amd64", AgentVersion: "0.1.0",
	}); !errors.Is(err, store.ErrInvalidEnrollment) {
		t.Fatalf("second EnrollDevice error = %v, want ErrInvalidEnrollment", err)
	}

	// Device token authenticates and the raw token is not stored.
	var tokenCount int
	if err := env.st.WithTenantTx(ctx, tcA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM device_tokens WHERE token_hash = $1`, store.HashSecret(result.Token)).Scan(&tokenCount)
	}); err != nil {
		t.Fatalf("device token hash lookup: %v", err)
	}
	if tokenCount != 1 {
		t.Fatalf("device token hash rows = %d, want 1", tokenCount)
	}
	if _, err := env.st.AuthenticateDeviceToken(ctx, result.Token+"x"); !errors.Is(err, store.ErrUnauthorized) {
		t.Fatalf("AuthenticateDeviceToken(bad) error = %v, want ErrUnauthorized", err)
	}
	authInfo, err := env.st.AuthenticateDeviceToken(ctx, result.Token)
	if err != nil {
		t.Fatalf("AuthenticateDeviceToken: %v", err)
	}
	if authInfo.DeviceID != result.DeviceID || authInfo.ClientID != clientA {
		t.Fatalf("device auth = %+v, want device %s in client A", authInfo, result.DeviceID)
	}

	// Heartbeat updates liveness and boot count once per boot id.
	if _, err := env.st.RecordHeartbeat(ctx, *authInfo, store.HeartbeatInput{
		AgentVersion: "0.1.0", ProtocolVersion: "1", PlayerVersion: "0.1.0", BootID: "boot-1",
	}); err != nil {
		t.Fatalf("RecordHeartbeat 1: %v", err)
	}
	if _, err := env.st.RecordHeartbeat(ctx, *authInfo, store.HeartbeatInput{
		AgentVersion: "0.1.0", ProtocolVersion: "1", PlayerVersion: "0.1.0", BootID: "boot-1",
	}); err != nil {
		t.Fatalf("RecordHeartbeat 2: %v", err)
	}
	if _, err := env.st.RecordHeartbeat(ctx, *authInfo, store.HeartbeatInput{
		AgentVersion: "0.1.0", ProtocolVersion: "1", PlayerVersion: "0.1.0", BootID: "boot-2",
	}); err != nil {
		t.Fatalf("RecordHeartbeat 3: %v", err)
	}

	device, err := env.st.GetDevice(ctx, tcA, result.DeviceID)
	if err != nil {
		t.Fatalf("GetDevice: %v", err)
	}
	if device.Status != "online" {
		t.Errorf("device status = %q, want online", device.Status)
	}
	if device.LastSeen == nil {
		t.Error("device lastSeen is nil after heartbeat")
	}
	if device.AgentVersion != "0.1.0" {
		t.Errorf("device agentVersion = %q, want 0.1.0", device.AgentVersion)
	}
	if device.BootCount != 2 {
		t.Errorf("device bootCount = %d, want 2 (boot-1 then boot-2)", device.BootCount)
	}
	if device.LastBootID != "boot-2" {
		t.Errorf("device lastBootID = %q, want boot-2", device.LastBootID)
	}
}

func TestIntegrationStoreAuditAppendOnly(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	tcA := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserAdminAID)}
	if err := env.st.RecordAudit(ctx, tcA, store.AuditEvent{
		ActorType: "user", ActorID: tcA.UserID.String(), Action: "test.event",
		EntityType: "test", EntityID: "1", Payload: map[string]any{"ok": true},
	}); err != nil {
		t.Fatalf("RecordAudit: %v", err)
	}
	// samba_app must not be able to update or delete audit rows.
	var count int
	if err := env.st.Pool().QueryRow(ctx, `SELECT count(*) FROM audit_logs`).Scan(&count); err != nil {
		t.Fatalf("count audit_logs (no context): %v", err)
	}
	if count != 0 {
		t.Fatalf("audit_logs without tenant context = %d rows, want 0", count)
	}
	var visible int
	err := env.st.WithTenantTx(ctx, tcA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE action = 'test.event'`).Scan(&visible)
	})
	if err != nil {
		t.Fatalf("count audit_logs (tenant A): %v", err)
	}
	if visible != 1 {
		t.Fatalf("audit_logs test.event in tenant A = %d, want 1", visible)
	}
	err = env.st.WithTenantTx(ctx, tcA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE audit_logs SET action = 'tampered' WHERE action = 'test.event'`)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("update audit_logs error = %v, want permission denied", err)
	}
	err = env.st.WithTenantTx(ctx, tcA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM audit_logs WHERE action = 'test.event'`)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("delete audit_logs error = %v, want permission denied", err)
	}
}
