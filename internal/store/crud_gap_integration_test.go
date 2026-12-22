//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/tenant"
)

func TestStoreGapBasicsAndErrors(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := store.Open(ctx, "not a dsn"); err == nil {
		t.Fatal("store.Open(invalid dsn) expected error")
	}
	dead := "postgres://postgres:postgres@127.0.0.1:59999/postgres?sslmode=disable"
	if _, err := store.Open(ctx, dead); err == nil {
		t.Fatal("store.Open(dead dsn) expected error")
	}
	st2, err := store.Open(ctx, env.db.AppDSN)
	if err != nil {
		t.Fatalf("store.Open(app dsn): %v", err)
	}
	st2.Close()

	user, err := env.st.CurrentUser(ctx)
	if err != nil || user != "samba_app" {
		t.Fatalf("CurrentUser = %q, err=%v", user, err)
	}

	sentinel := errors.New("boom")
	if err := env.st.WithTx(ctx, func(tx pgx.Tx) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatalf("WithTx error = %v, want sentinel", err)
	}

	if _, enabled, secret, err := env.st.GetUserMFA(ctx, mustUUID(t, seed.UserAdminID)); err != nil || !enabled || secret != seed.DefaultAdminMFASecret {
		t.Fatalf("GetUserMFA(admin) = (enabled=%v, secret=%q, err=%v)", enabled, secret, err)
	}
	if _, enabled, _, err := env.st.GetUserMFA(ctx, mustUUID(t, seed.UserOperatorAID)); err != nil || enabled {
		t.Fatalf("GetUserMFA(operator) = enabled=%v err=%v", enabled, err)
	}
	if _, _, _, err := env.st.GetUserMFA(ctx, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetUserMFA(unknown) error = %v, want ErrNotFound", err)
	}

	// Canceled context surfaces query errors for direct-pool functions.
	ctxCancel, cancelCtx := context.WithCancel(context.Background())
	cancelCtx()
	if _, err := env.st.CurrentUser(ctxCancel); err == nil {
		t.Fatal("CurrentUser with canceled ctx expected error")
	}
	if _, err := env.st.GetUserByID(ctxCancel, mustUUID(t, seed.UserAdminAID)); err == nil {
		t.Fatal("GetUserByID with canceled ctx expected error")
	}
	if _, _, _, err := env.st.GetUserMFA(ctxCancel, mustUUID(t, seed.UserAdminAID)); err == nil {
		t.Fatal("GetUserMFA with canceled ctx expected error")
	}
	if _, err := env.st.FindUserByEmail(ctxCancel, "admin@samba.test"); err == nil {
		t.Fatal("FindUserByEmail with canceled ctx expected error")
	}
	if err := env.st.RevokeSession(ctxCancel, uuid.New(), mustUUID(t, seed.UserTechAID)); err == nil {
		t.Fatal("RevokeSession with canceled ctx expected error")
	}
	if _, err := env.st.GetSessionByID(ctxCancel, uuid.New()); err == nil {
		t.Fatal("GetSessionByID with canceled ctx expected error")
	}
	if _, err := env.st.GetSessionByRefreshHash(ctxCancel, store.HashSecret("x")); err == nil {
		t.Fatal("GetSessionByRefreshHash with canceled ctx expected error")
	}
	if _, err := env.st.AuthenticateDeviceToken(ctxCancel, "x"); err == nil {
		t.Fatal("AuthenticateDeviceToken with canceled ctx expected error")
	}
	if _, _, err := env.st.LookupResourceTenant(ctxCancel, "project", mustUUID(t, seed.ProjectA1ID)); err == nil {
		t.Fatal("LookupResourceTenant with canceled ctx expected error")
	}
}

func TestStoreGapSessionActiveClientAndRevoke(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	techID := mustUUID(t, seed.UserTechAID)
	expires := time.Now().UTC().Add(time.Hour)

	verifiedID, err := env.st.CreateSession(ctx, techID, &clientA, store.HashSecret("gap-h1"), expires, true)
	if err != nil {
		t.Fatalf("CreateSession(verified): %v", err)
	}
	if err := env.st.SetSessionActiveClient(ctx, verifiedID, &clientA); err != nil {
		t.Fatalf("SetSessionActiveClient: %v", err)
	}
	sess, err := env.st.GetSessionByID(ctx, verifiedID)
	if err != nil {
		t.Fatalf("GetSessionByID: %v", err)
	}
	if sess.ActiveClientID == nil || *sess.ActiveClientID != clientA {
		t.Fatalf("active client = %v, want client A", sess.ActiveClientID)
	}
	if err := env.st.SetSessionActiveClient(ctx, verifiedID, nil); err != nil {
		t.Fatalf("SetSessionActiveClient(nil): %v", err)
	}
	sess, err = env.st.GetSessionByID(ctx, verifiedID)
	if err != nil {
		t.Fatalf("GetSessionByID: %v", err)
	}
	if sess.ActiveClientID != nil {
		t.Fatalf("active client = %v, want nil", sess.ActiveClientID)
	}
	if err := env.st.SetSessionActiveClient(ctx, uuid.New(), &clientA); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("SetSessionActiveClient(unknown) error = %v, want ErrNotFound", err)
	}

	pendingID, err := env.st.CreateSession(ctx, techID, nil, store.HashSecret("gap-h2"), expires, false)
	if err != nil {
		t.Fatalf("CreateSession(pending): %v", err)
	}
	if err := env.st.SetSessionActiveClient(ctx, pendingID, &clientA); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("SetSessionActiveClient(pending) error = %v, want ErrNotFound", err)
	}

	pending, err := env.st.CreateSession(ctx, techID, nil, store.HashSecret("gap-h3"), expires, false)
	if err != nil {
		t.Fatalf("CreateSession(pending2): %v", err)
	}
	wrongUser := mustUUID(t, seed.UserOperatorAID)
	if err := env.st.VerifyPendingSession(ctx, pending, wrongUser, nil, store.HashSecret("gap-h4"), expires); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("VerifyPendingSession(wrong user) error = %v, want ErrNotFound", err)
	}
	if err := env.st.VerifyPendingSession(ctx, pending, techID, nil, store.HashSecret("gap-h4"), expires); err != nil {
		t.Fatalf("VerifyPendingSession: %v", err)
	}
	if err := env.st.VerifyPendingSession(ctx, pending, techID, nil, store.HashSecret("gap-h5"), expires); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("VerifyPendingSession(second) error = %v, want ErrNotFound", err)
	}
	pending2, err := env.st.CreateSession(ctx, techID, nil, store.HashSecret("gap-h10"), expires, false)
	if err != nil {
		t.Fatalf("CreateSession(pending3): %v", err)
	}
	if err := env.st.RotateSessionRefresh(ctx, pending2, store.HashSecret("gap-h10"), store.HashSecret("gap-h11"), expires); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("RotateSessionRefresh(pending) error = %v, want ErrNotFound", err)
	}
	if err := env.st.RotateSessionRefresh(ctx, verifiedID, "wrong", store.HashSecret("gap-h7"), expires); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("RotateSessionRefresh(wrong old hash) error = %v, want ErrNotFound", err)
	}
	newHash := store.HashSecret("gap-h8")
	if err := env.st.RotateSessionRefresh(ctx, verifiedID, store.HashSecret("gap-h1"), newHash, expires); err != nil {
		t.Fatalf("RotateSessionRefresh: %v", err)
	}
	if _, err := env.st.GetSessionByRefreshHash(ctx, store.HashSecret("gap-h1")); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("old refresh hash still valid: %v", err)
	}
	if _, err := env.st.GetSessionByRefreshHash(ctx, newHash); err != nil {
		t.Fatalf("new refresh hash lookup: %v", err)
	}

	sessRev, err := env.st.CreateSession(ctx, techID, nil, store.HashSecret("gap-h9"), expires, false)
	if err != nil {
		t.Fatalf("CreateSession(revoke target): %v", err)
	}
	if err := env.st.RevokeSession(ctx, sessRev, wrongUser); err != nil {
		t.Fatalf("RevokeSession(wrong user) error = %v", err)
	}
	sessRev2, err := env.st.GetSessionByID(ctx, sessRev)
	if err != nil {
		t.Fatalf("GetSessionByID: %v", err)
	}
	if sessRev2.RevokedAt.Valid {
		t.Fatal("session revoked despite wrong user")
	}
	if err := env.st.RevokeSession(ctx, sessRev, techID); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	if err := env.st.RevokeSession(ctx, uuid.New(), techID); err != nil {
		t.Fatalf("RevokeSession(unknown) error = %v", err)
	}
}

func TestStoreGapCrudScopes(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	tc := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserOperatorAID)}
	projA1 := mustUUID(t, seed.ProjectA1ID)
	projA2 := mustUUID(t, seed.ProjectA2ID)
	siteA1 := mustUUID(t, seed.SiteA1ID)
	techID := mustUUID(t, seed.UserTechAID)
	badSite := uuid.New()
	badProj := uuid.New()

	d, err := env.st.CreateDevice(ctx, tc, store.CreateDeviceInput{
		Name: "GapSiteOnly", SiteID: &siteA1, OS: "linux", Arch: "amd64",
	})
	if err != nil || d == nil || d.ProjectID == nil || d.SiteID == nil {
		t.Fatalf("CreateDevice(site only) = %+v, err=%v", d, err)
	}
	d2, err := env.st.CreateDevice(ctx, tc, store.CreateDeviceInput{
		Name: "GapProjOnly", ProjectID: &projA1, OS: "linux", Arch: "amd64",
	})
	if err != nil || d2 == nil || d2.ProjectID == nil || d2.SiteID != nil {
		t.Fatalf("CreateDevice(project only) = %+v, err=%v", d2, err)
	}
	if _, err := env.st.CreateDevice(ctx, tc, store.CreateDeviceInput{
		Name: "GapMismatch", ProjectID: &projA2, SiteID: &siteA1,
	}); !errors.Is(err, store.ErrInvalidReference) {
		t.Fatalf("CreateDevice(mismatch) error = %v, want ErrInvalidReference", err)
	}
	if _, err := env.st.CreateDevice(ctx, tc, store.CreateDeviceInput{
		Name: "GapBadSite", SiteID: &badSite,
	}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("CreateDevice(bad site) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.CreateDevice(ctx, tc, store.CreateDeviceInput{
		Name: "GapBadProject", ProjectID: &badProj,
	}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("CreateDevice(bad project) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.CreateDevice(ctx, tc, store.CreateDeviceInput{Name: "GapSiteOnly"}); err == nil {
		t.Fatal("CreateDevice(duplicate name) expected error")
	}

	if _, err := env.st.GetSite(ctx, tc, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetSite(unknown) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.GetProject(ctx, tc, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetProject(unknown) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.CreateSite(ctx, tc, mustUUID(t, seed.ProjectB1ID), "GapCrossProject"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("CreateSite(cross tenant project) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.CreateProject(ctx, tc, "Proyecto Norte"); err == nil {
		t.Fatal("CreateProject(duplicate name) expected error")
	}
	if _, err := env.st.CreateClient(ctx, tenant.Context{}, "NoPlatformClient"); err == nil {
		t.Fatal("CreateClient without platform admin expected error")
	}

	hash, err := auth.HashPassword("Password123!")
	if err != nil {
		t.Fatalf("auth.HashPassword: %v", err)
	}
	if _, err := env.st.CreateUser(ctx, tc, store.CreateUserInput{
		Email: "gap-site@x.test", Role: auth.RoleOperator, SiteID: &siteA1,
	}, hash); err != nil {
		t.Fatalf("CreateUser(site only): %v", err)
	}
	if _, err := env.st.CreateUser(ctx, tc, store.CreateUserInput{
		Email: "gap-proj@x.test", Role: auth.RoleOperator, ProjectID: &projA1,
	}, hash); err != nil {
		t.Fatalf("CreateUser(project only): %v", err)
	}
	if _, err := env.st.CreateUser(ctx, tc, store.CreateUserInput{
		Email: "gap-mismatch@x.test", Role: auth.RoleOperator, ProjectID: &projA2, SiteID: &siteA1,
	}, hash); !errors.Is(err, store.ErrInvalidReference) {
		t.Fatalf("CreateUser(mismatch) error = %v, want ErrInvalidReference", err)
	}
	if _, err := env.st.CreateUser(ctx, tc, store.CreateUserInput{
		Email: "gap-badref@x.test", Role: auth.RoleOperator, SiteID: &badSite,
	}, hash); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("CreateUser(bad site) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.CreateUser(ctx, tc, store.CreateUserInput{
		Email: "operator-a@samba.test", Role: auth.RoleOperator,
	}, hash); err == nil {
		t.Fatal("CreateUser(duplicate email) expected error")
	}
	if _, err := env.st.CreateUser(ctx, tc, store.CreateUserInput{
		Email: "gap-badrole@x.test", Role: "bogus",
	}, hash); err == nil {
		t.Fatal("CreateUser(bogus role) expected error")
	}

	if _, err := env.st.CreateMembership(ctx, tc, uuid.New(), auth.RoleOperator, nil, nil); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("CreateMembership(unknown user) error = %v, want ErrNotFound", err)
	}
	if _, err := env.st.CreateMembership(ctx, tc, techID, "bogus", nil, nil); err == nil {
		t.Fatal("CreateMembership(bogus role) expected error")
	}
	if _, err := env.st.CreateMembership(ctx, tc, techID, auth.RoleTechnician, &projA2, &siteA1); !errors.Is(err, store.ErrInvalidReference) {
		t.Fatalf("CreateMembership(mismatch) error = %v, want ErrInvalidReference", err)
	}
	if _, err := env.st.CreateMembership(ctx, tc, techID, auth.RoleTechnician, &badProj, nil); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("CreateMembership(bad project) error = %v, want ErrNotFound", err)
	}
	m, err := env.st.CreateMembership(ctx, tc, techID, auth.RoleTechnician, &projA1, nil)
	if err != nil || m == nil || m.UserID != techID || m.ProjectID == nil || *m.ProjectID != projA1 || m.SiteID != nil {
		t.Fatalf("CreateMembership(project only) = %+v, err=%v", m, err)
	}

	users, err := env.st.ListUsers(ctx, tenant.Context{ClientID: clientA}, auth.Scope{})
	if err != nil {
		t.Fatalf("ListUsers(scope {}) = err %v", err)
	}
	for _, u := range users {
		if u.Email == "tech-a@samba.test" {
			t.Fatal("ListUsers(scope {}) should hide scoped user")
		}
	}
	if len(users) < 2 {
		t.Fatalf("ListUsers(scope {}) = %d users, want >= 2", len(users))
	}
	all, err := env.st.ListUsers(ctx, tenant.Context{ClientID: clientA}, auth.Scope{All: true})
	if err != nil {
		t.Fatalf("ListUsers(All) = err %v", err)
	}
	found := false
	for _, u := range all {
		if u.Email == "tech-a@samba.test" {
			found = true
		}
	}
	if !found {
		t.Fatal("ListUsers(All) missing tech-a user")
	}
}

func TestStoreGapEnrollAndDevice(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	projA1 := mustUUID(t, seed.ProjectA1ID)
	siteA1 := mustUUID(t, seed.SiteA1ID)
	tc := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserAdminAID)}

	createCode := func(ttl time.Duration) (string, error) {
		code, _, err := env.st.CreateEnrollment(ctx, tc, store.CreateEnrollmentInput{
			ClientID: clientA, ProjectID: &projA1, SiteID: &siteA1, TTL: ttl,
		})
		return code, err
	}

	code, err := createCode(-time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment(expired): %v", err)
	}
	if _, err := env.st.EnrollDevice(ctx, store.HashSecret(code), store.EnrollInput{
		Hostname: "x", OS: "linux", Arch: "amd64", AgentVersion: "1", ProtocolVersion: "1", PlayerVersion: "1",
	}); !errors.Is(err, store.ErrInvalidEnrollment) {
		t.Fatalf("EnrollDevice(expired code) error = %v, want ErrInvalidEnrollment", err)
	}

	code, err = createCode(time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	if err := env.st.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE enrollment_codes SET attempts = max_attempts WHERE code_hash = $1`, store.HashSecret(code))
		return err
	}); err != nil {
		t.Fatalf("bump attempts: %v", err)
	}
	if _, err := env.st.EnrollDevice(ctx, store.HashSecret(code), store.EnrollInput{
		Hostname: "x", OS: "linux", Arch: "amd64", AgentVersion: "1", ProtocolVersion: "1", PlayerVersion: "1",
	}); !errors.Is(err, store.ErrInvalidEnrollment) {
		t.Fatalf("EnrollDevice(exhausted code) error = %v, want ErrInvalidEnrollment", err)
	}

	code1, err := createCode(time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	code2, err := createCode(time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	r1, err := env.st.EnrollDevice(ctx, store.HashSecret(code1), store.EnrollInput{
		Hostname: "DupHost", OS: "linux", Arch: "amd64", AgentVersion: "1", ProtocolVersion: "1", PlayerVersion: "1",
	})
	if err != nil {
		t.Fatalf("EnrollDevice(1): %v", err)
	}
	r2, err := env.st.EnrollDevice(ctx, store.HashSecret(code2), store.EnrollInput{
		Hostname: "DupHost", OS: "linux", Arch: "amd64", AgentVersion: "1", ProtocolVersion: "1", PlayerVersion: "1",
	})
	if err != nil {
		t.Fatalf("EnrollDevice(2): %v", err)
	}
	d1, err := env.st.GetDevice(ctx, tc, r1.DeviceID)
	if err != nil || d1 == nil || d1.Name != "DupHost" {
		t.Fatalf("device 1 = %+v, err=%v", d1, err)
	}
	d2, err := env.st.GetDevice(ctx, tc, r2.DeviceID)
	if err != nil || d2 == nil || d2.Name != "DupHost-2" {
		t.Fatalf("device 2 = %+v, err=%v", d2, err)
	}

	code3, err := createCode(time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	r3, err := env.st.EnrollDevice(ctx, store.HashSecret(code3), store.EnrollInput{
		OS: "linux", Arch: "amd64", AgentVersion: "1", ProtocolVersion: "1", PlayerVersion: "1",
	})
	if err != nil {
		t.Fatalf("EnrollDevice(empty hostname): %v", err)
	}
	d3, err := env.st.GetDevice(ctx, tc, r3.DeviceID)
	if err != nil || d3 == nil || d3.Name != "device" {
		t.Fatalf("device 3 = %+v, err=%v", d3, err)
	}

	// Device token lifecycle and heartbeats.
	hbInput := store.EnrollInput{Hostname: "GHeart", OS: "linux", Arch: "amd64", AgentVersion: "1.0.0", ProtocolVersion: "1", PlayerVersion: "1.0.0"}
	codeH, err := createCode(time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	res, err := env.st.EnrollDevice(ctx, store.HashSecret(codeH), hbInput)
	if err != nil {
		t.Fatalf("EnrollDevice(GHeart): %v", err)
	}
	authInfo, err := env.st.AuthenticateDeviceToken(ctx, res.Token)
	if err != nil {
		t.Fatalf("AuthenticateDeviceToken: %v", err)
	}
	if authInfo.DeviceID != res.DeviceID || authInfo.ClientID != clientA || authInfo.TokenID == uuid.Nil {
		t.Fatalf("device auth = %+v", authInfo)
	}

	if _, err := env.st.RecordHeartbeat(ctx, store.DeviceAuth{DeviceID: uuid.New(), ClientID: clientA, TokenID: uuid.New()}, store.HeartbeatInput{
		AgentVersion: "1", ProtocolVersion: "1", PlayerVersion: "1", BootID: "b",
	}); !errors.Is(err, store.ErrUnauthorized) {
		t.Fatalf("RecordHeartbeat(unknown device) error = %v, want ErrUnauthorized", err)
	}

	if _, err := env.st.RecordHeartbeat(ctx, *authInfo, store.HeartbeatInput{
		AgentVersion: "", ProtocolVersion: "", PlayerVersion: "", BootID: "boot-g",
	}); err != nil {
		t.Fatalf("RecordHeartbeat(empty versions): %v", err)
	}
	dev, err := env.st.GetDevice(ctx, tc, res.DeviceID)
	if err != nil || dev.AgentVersion != "" || dev.ProtocolVersion != "1" || dev.PlayerVersion != "1.0.0" || dev.BootCount != 1 {
		t.Fatalf("device after heartbeat = %+v, err=%v", dev, err)
	}

	if _, err := env.st.RecordHeartbeat(ctx, *authInfo, store.HeartbeatInput{
		AgentVersion: "2.0.0", ProtocolVersion: "2", PlayerVersion: "2.0.0", BootID: "boot-cap",
		Capabilities: map[string]any{"device.reboot": map[string]any{"supported": false}},
	}); err != nil {
		t.Fatalf("RecordHeartbeat(caps): %v", err)
	}
	dev, err = env.st.GetDevice(ctx, tc, res.DeviceID)
	if err != nil || dev.AgentVersion != "2.0.0" || dev.BootCount != 2 {
		t.Fatalf("device after caps heartbeat = %+v, err=%v", dev, err)
	}
	reboot, ok := dev.Capabilities["device.reboot"].(map[string]any)
	if !ok || reboot["supported"] != false {
		t.Fatalf("device capabilities = %v", dev.Capabilities)
	}

	if err := env.st.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE device_tokens SET revoked_at = now() WHERE id = $1`, authInfo.TokenID)
		return err
	}); err != nil {
		t.Fatalf("revoke token: %v", err)
	}
	if _, err := env.st.AuthenticateDeviceToken(ctx, res.Token); !errors.Is(err, store.ErrUnauthorized) {
		t.Fatalf("AuthenticateDeviceToken(revoked) error = %v, want ErrUnauthorized", err)
	}

	code4, err := createCode(time.Minute)
	if err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	res2, err := env.st.EnrollDevice(ctx, store.HashSecret(code4), hbInput)
	if err != nil {
		t.Fatalf("EnrollDevice(2): %v", err)
	}
	authInfo2, err := env.st.AuthenticateDeviceToken(ctx, res2.Token)
	if err != nil {
		t.Fatalf("AuthenticateDeviceToken(2): %v", err)
	}
	if err := env.st.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE device_tokens SET expires_at = now() - interval '1 hour' WHERE id = $1`, authInfo2.TokenID)
		return err
	}); err != nil {
		t.Fatalf("expire token: %v", err)
	}
	if _, err := env.st.AuthenticateDeviceToken(ctx, res2.Token); !errors.Is(err, store.ErrUnauthorized) {
		t.Fatalf("AuthenticateDeviceToken(expired) error = %v, want ErrUnauthorized", err)
	}
}
