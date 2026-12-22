//go:build integration

package httpapi_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/config"
	"github.com/sambamedia/samba-media/internal/httpapi"
	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/testdb"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

type testEnv struct {
	db     *testdb.DB
	st     *store.Store
	srv    *httpapi.Server
	ts     *httptest.Server
	root   *openapiclient.ClientWithResponses
	v1     *openapiclient.ClientWithResponses
	config *config.Config
}

func defaultTestConfig(dbDSN string) *config.Config {
	return &config.Config{
		Env:                 "test",
		HTTPAddr:            ":0",
		DatabaseURL:         dbDSN,
		JWTSigningKey:       "test-jwt-signing-key-0123456789abcdef0123456789",
		AccessTokenTTL:      15 * time.Minute,
		MFATokenTTL:         5 * time.Minute,
		RefreshTokenTTL:     24 * time.Hour,
		LoginRateLimit:      1000,
		LoginRateWindow:     time.Minute,
		ShutdownTimeout:     5 * time.Second,
		RequireAdminMFA:     true,
		DeviceStaleAfter:    2 * time.Minute,
		DeviceOfflineAfter:  10 * time.Minute,
		DeviceHysteresis:    5 * time.Second,
		DeviceSweepInterval: 30 * time.Second,
		CommandKeyID:        "dev-1",
	}
}

func newTestEnv(t *testing.T, mutate ...func(*config.Config)) *testEnv {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := testdb.Create(ctx)
	if err != nil {
		t.Fatalf("testdb.Create: %v", err)
	}
	if _, err := seed.Apply(ctx, db.AdminDSN, seed.DefaultOptions()); err != nil {
		_ = db.Drop(context.Background())
		t.Fatalf("seed.Apply: %v", err)
	}
	st, err := store.Open(ctx, db.AppDSN)
	if err != nil {
		_ = db.Drop(context.Background())
		t.Fatalf("store.Open: %v", err)
	}

	cfg := defaultTestConfig(db.AppDSN)
	for _, m := range mutate {
		m(cfg)
	}
	if err := cfg.Validate(); err != nil {
		st.Close()
		_ = db.Drop(context.Background())
		t.Fatalf("config.Validate: %v", err)
	}
	tokens, err := auth.NewTokenManager(cfg.JWTSigningKey, cfg.AccessTokenTTL, cfg.MFATokenTTL)
	if err != nil {
		st.Close()
		_ = db.Drop(context.Background())
		t.Fatalf("auth.NewTokenManager: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	srv := httpapi.New(httpapi.Options{
		Config:  cfg,
		Store:   st,
		Tokens:  tokens,
		Logger:  logger,
		Version: "test",
	})
	ts := httptest.NewServer(srv.Handler())

	checker := newContractChecker(t, ts.URL)
	doer := &contractDoer{next: ts.Client(), checker: checker}
	rootClient, err := openapiclient.NewClientWithResponses(ts.URL, openapiclient.WithHTTPClient(doer))
	if err != nil {
		ts.Close()
		st.Close()
		_ = db.Drop(context.Background())
		t.Fatalf("openapiclient(root): %v", err)
	}
	v1Client, err := openapiclient.NewClientWithResponses(ts.URL+"/v1", openapiclient.WithHTTPClient(doer))
	if err != nil {
		ts.Close()
		st.Close()
		_ = db.Drop(context.Background())
		t.Fatalf("openapiclient(v1): %v", err)
	}

	t.Cleanup(func() {
		ts.Close()
		st.Close()
		_ = db.Drop(context.Background())
	})
	return &testEnv{db: db, st: st, srv: srv, ts: ts, root: rootClient, v1: v1Client, config: cfg}
}

func bearer(token string) openapiclient.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+token)
		return nil
	}
}

func mustOpenAPIUUID(t *testing.T, raw string) openapi_types.UUID {
	t.Helper()
	id, err := uuid.Parse(raw)
	if err != nil {
		t.Fatalf("uuid.Parse(%q): %v", raw, err)
	}
	return openapi_types.UUID(id)
}

func strPtr(s string) *string { return &s }
func intPtr(n int) *int       { return &n }
func int64Ptr(n int64) *int64 { return &n }

func requireStatus(t *testing.T, label string, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: status = %d, want %d", label, got, want)
	}
}

func requireErrorCode(t *testing.T, label string, status, wantStatus int, errResp *openapiclient.ErrorResponse, wantCode string) {
	t.Helper()
	requireStatus(t, label, status, wantStatus)
	if errResp == nil {
		t.Fatalf("%s: missing error response body", label)
	}
	if errResp.Error.Code != wantCode {
		t.Fatalf("%s: error.code = %q, want %q", label, errResp.Error.Code, wantCode)
	}
	if strings.TrimSpace(errResp.Error.Message) == "" {
		t.Errorf("%s: error.message is empty", label)
	}
}

func permissionSet(perms []string) map[string]bool {
	out := make(map[string]bool, len(perms))
	for _, p := range perms {
		out[p] = true
	}
	return out
}

func requirePermissions(t *testing.T, label string, perms []string, wantPresent, wantAbsent []string) {
	t.Helper()
	set := permissionSet(perms)
	for _, p := range wantPresent {
		if !set[p] {
			t.Errorf("%s: missing permission %q in %v", label, p, perms)
		}
	}
	for _, p := range wantAbsent {
		if set[p] {
			t.Errorf("%s: unexpected permission %q in %v", label, p, perms)
		}
	}
}

func (e *testEnv) countAuditRows(t *testing.T, action string, tenantID string) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, e.db.AdminDSN)
	if err != nil {
		t.Fatalf("connect admin for audit query: %v", err)
	}
	defer conn.Close(ctx)
	var count int
	if tenantID == "" {
		err = conn.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE action = $1`, action).Scan(&count)
	} else {
		err = conn.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE action = $1 AND tenant_id = $2`, action, tenantID).Scan(&count)
	}
	if err != nil {
		t.Fatalf("query audit_logs: %v", err)
	}
	return count
}

func (e *testEnv) loginWithMFA(t *testing.T, email, password, totpSecret string) *openapiclient.TokenPair {
	t.Helper()
	ctx := context.Background()
	loginResp, err := e.v1.LoginWithResponse(ctx, openapiclient.LoginRequest{
		Email:    openapi_types.Email(email),
		Password: password,
	})
	if err != nil {
		t.Fatalf("login %s: %v", email, err)
	}
	requireStatus(t, "login "+email, loginResp.StatusCode(), http.StatusOK)
	body := loginResp.JSON200
	if body == nil || body.MfaRequired == nil || !*body.MfaRequired || body.MfaToken == nil {
		t.Fatalf("login %s: expected MFA challenge, body=%s", email, loginResp.GetBody())
	}
	if body.AccessToken != nil || body.RefreshToken != nil {
		t.Fatalf("login %s: tokens issued before MFA verification", email)
	}
	code, err := auth.GenerateTOTP(totpSecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateTOTP: %v", err)
	}
	mfaResp, err := e.v1.VerifyMFAWithResponse(ctx, openapiclient.MFAVerifyRequest{
		MfaToken: *body.MfaToken,
		Code:     code,
	})
	if err != nil {
		t.Fatalf("verify MFA %s: %v", email, err)
	}
	requireStatus(t, "verify MFA "+email, mfaResp.StatusCode(), http.StatusOK)
	if mfaResp.JSON200 == nil {
		t.Fatalf("verify MFA %s: empty body", email)
	}
	return mfaResp.JSON200
}

func TestIntegrationHealthReadyAndHeaders(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	health, err := env.root.GetHealthWithResponse(ctx)
	if err != nil {
		t.Fatalf("GetHealth: %v", err)
	}
	requireStatus(t, "GET /healthz", health.StatusCode(), http.StatusOK)
	if health.JSON200 == nil {
		t.Fatal("GET /healthz: empty body")
	}
	if health.JSON200.Status != openapiclient.HealthStatusOk {
		t.Errorf("health.status = %q, want ok", health.JSON200.Status)
	}
	if health.JSON200.Service == nil || *health.JSON200.Service != "samba-media-api" {
		t.Errorf("health.service = %v, want samba-media-api", health.JSON200.Service)
	}
	if health.JSON200.Version == nil || *health.JSON200.Version != "test" {
		t.Errorf("health.version = %v, want test", health.JSON200.Version)
	}
	if health.JSON200.Time == nil {
		t.Error("health.time is missing")
	}

	ready, err := env.root.GetReadyWithResponse(ctx)
	if err != nil {
		t.Fatalf("GetReady: %v", err)
	}
	requireStatus(t, "GET /readyz", ready.StatusCode(), http.StatusOK)
	if ready.JSON200 == nil {
		t.Fatal("GET /readyz: empty body")
	}
	if ready.JSON200.Status != openapiclient.ReadyStatusReady || ready.JSON200.Database != openapiclient.ReadyDatabaseOk {
		t.Errorf("ready = %+v, want status=ready database=ok", ready.JSON200)
	}
	if ready.JSON200.Role == nil || *ready.JSON200.Role != "samba_app" {
		t.Errorf("ready.role = %v, want samba_app (RLS-enforced app role)", ready.JSON200.Role)
	}

	// Raw request: request ID echo and security headers.
	req, err := http.NewRequest(http.MethodGet, env.ts.URL+"/healthz", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("X-Request-Id", "req-test-123")
	resp, err := env.ts.Client().Do(req)
	if err != nil {
		t.Fatalf("raw GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("X-Request-Id"); got != "req-test-123" {
		t.Errorf("X-Request-Id echo = %q, want req-test-123", got)
	}
	for header, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
		"Cache-Control":          "no-store",
	} {
		if got := resp.Header.Get(header); got != want {
			t.Errorf("header %s = %q, want %q", header, got, want)
		}
	}

	// Unknown route returns the structured error envelope with a request id.
	unknownReq, _ := http.NewRequest(http.MethodGet, env.ts.URL+"/does-not-exist", nil)
	unknownResp, err := env.ts.Client().Do(unknownReq)
	if err != nil {
		t.Fatalf("raw GET /does-not-exist: %v", err)
	}
	defer unknownResp.Body.Close()
	if unknownResp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown route status = %d, want 404", unknownResp.StatusCode)
	}
	rawBody, _ := io.ReadAll(unknownResp.Body)
	if !strings.Contains(string(rawBody), `"code":"not_found"`) {
		t.Errorf("unknown route body = %s, want not_found envelope", rawBody)
	}
	if unknownResp.Header.Get("X-Request-Id") == "" {
		t.Error("unknown route response is missing generated X-Request-Id")
	}
}

func TestIntegrationOperatorLoginAndTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	loginResp, err := env.v1.LoginWithResponse(ctx, openapiclient.LoginRequest{
		Email:    "operator-a@samba.test",
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login operator-a: %v", err)
	}
	requireStatus(t, "login operator-a", loginResp.StatusCode(), http.StatusOK)
	body := loginResp.JSON200
	if body == nil {
		t.Fatal("login operator-a: empty body")
	}
	if body.MfaRequired != nil && *body.MfaRequired {
		t.Error("operator-a login unexpectedly requires MFA")
	}
	if body.AccessToken == nil || body.RefreshToken == nil || *body.AccessToken == "" || *body.RefreshToken == "" {
		t.Fatalf("operator-a login missing tokens: %s", loginResp.GetBody())
	}
	if body.ActiveClientId == nil || body.ActiveClientId.String() != seed.ClientAID {
		t.Errorf("operator-a activeClientId = %v, want %s", body.ActiveClientId, seed.ClientAID)
	}
	if body.Role == nil || *body.Role != auth.RoleOperator {
		t.Errorf("operator-a role = %v, want operator", body.Role)
	}
	if body.Permissions == nil {
		t.Fatal("operator-a permissions missing")
	}
	requirePermissions(t, "operator-a", *body.Permissions,
		[]string{auth.PermProjectsRead, auth.PermSitesRead, auth.PermDevicesRead, auth.PermEnrollmentsWrite},
		[]string{auth.PermClientsRead, auth.PermClientsWrite, auth.PermProjectsWrite, auth.PermUsersWrite},
	)
	token := *body.AccessToken

	me, err := env.v1.GetMeWithResponse(ctx, bearer(token))
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	requireStatus(t, "GET /auth/me", me.StatusCode(), http.StatusOK)
	if me.JSON200 == nil || me.JSON200.User.Email != "operator-a@samba.test" {
		t.Fatalf("me = %s", me.GetBody())
	}
	if me.JSON200.Role == nil || *me.JSON200.Role != auth.RoleOperator {
		t.Errorf("me.role = %v, want operator", me.JSON200.Role)
	}
	if me.JSON200.Memberships == nil || len(*me.JSON200.Memberships) != 1 {
		t.Errorf("me.memberships = %v, want exactly 1", me.JSON200.Memberships)
	}

	// Tenant A sees only its own projects/sites/devices.
	projects, err := env.v1.ListProjectsWithResponse(ctx, bearer(token))
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	requireStatus(t, "GET /projects", projects.StatusCode(), http.StatusOK)
	if projects.JSON200 == nil || len(projects.JSON200.Projects) != 2 {
		t.Fatalf("projects = %s, want 2", projects.GetBody())
	}
	for _, p := range projects.JSON200.Projects {
		if p.ClientId.String() != seed.ClientAID {
			t.Errorf("project %s clientId = %s, want tenant A", p.Id, p.ClientId)
		}
	}

	sites, err := env.v1.ListSitesWithResponse(ctx, bearer(token))
	if err != nil {
		t.Fatalf("ListSites: %v", err)
	}
	requireStatus(t, "GET /sites", sites.StatusCode(), http.StatusOK)
	if sites.JSON200 == nil || len(sites.JSON200.Sites) != 2 {
		t.Fatalf("sites = %s, want 2", sites.GetBody())
	}

	devices, err := env.v1.ListDevicesWithResponse(ctx, nil, bearer(token))
	if err != nil {
		t.Fatalf("ListDevices: %v", err)
	}
	requireStatus(t, "GET /devices", devices.StatusCode(), http.StatusOK)
	if devices.JSON200 == nil || len(devices.JSON200.Devices) != 1 {
		t.Fatalf("devices = %s, want 1", devices.GetBody())
	}
	if devices.JSON200.Devices[0].Id.String() != seed.DeviceA1ID {
		t.Errorf("device id = %s, want %s", devices.JSON200.Devices[0].Id, seed.DeviceA1ID)
	}
	if devices.JSON200.Devices[0].Status != openapiclient.Offline {
		t.Errorf("device status = %q, want offline", devices.JSON200.Devices[0].Status)
	}

	projectA1 := mustOpenAPIUUID(t, seed.ProjectA1ID)
	projectB1 := mustOpenAPIUUID(t, seed.ProjectB1ID)
	deviceB1 := mustOpenAPIUUID(t, seed.DeviceB1ID)

	ownProject, err := env.v1.GetProjectWithResponse(ctx, projectA1, bearer(token))
	if err != nil {
		t.Fatalf("GetProject(A1): %v", err)
	}
	requireStatus(t, "GET /projects/A1", ownProject.StatusCode(), http.StatusOK)
	if ownProject.JSON200 == nil || ownProject.JSON200.Name != "Proyecto Norte" {
		t.Errorf("project A1 = %s", ownProject.GetBody())
	}

	// Cross-tenant: 403 (exists in another tenant), unknown id: 404.
	crossProject, err := env.v1.GetProjectWithResponse(ctx, projectB1, bearer(token))
	if err != nil {
		t.Fatalf("GetProject(B1): %v", err)
	}
	requireErrorCode(t, "GET /projects/B1 as tenant A", crossProject.StatusCode(), http.StatusForbidden, crossProject.JSON403, "forbidden")

	missingProject, err := env.v1.GetProjectWithResponse(ctx, openapi_types.UUID(uuid.New()), bearer(token))
	if err != nil {
		t.Fatalf("GetProject(unknown): %v", err)
	}
	requireErrorCode(t, "GET /projects/unknown", missingProject.StatusCode(), http.StatusNotFound, missingProject.JSON404, "not_found")

	crossDevice, err := env.v1.GetDeviceWithResponse(ctx, deviceB1, bearer(token))
	if err != nil {
		t.Fatalf("GetDevice(B1): %v", err)
	}
	requireErrorCode(t, "GET /devices/B1 as tenant A", crossDevice.StatusCode(), http.StatusForbidden, crossDevice.JSON403, "forbidden")

	// Role enforcement.
	listClients, err := env.v1.ListClientsWithResponse(ctx, bearer(token))
	if err != nil {
		t.Fatalf("ListClients: %v", err)
	}
	requireErrorCode(t, "GET /clients as operator", listClients.StatusCode(), http.StatusForbidden, listClients.JSON403, "forbidden")

	createProject, err := env.v1.CreateProjectWithResponse(ctx, openapiclient.CreateProjectRequest{Name: "No permitido"}, bearer(token))
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	requireErrorCode(t, "POST /projects as operator", createProject.StatusCode(), http.StatusForbidden, createProject.JSON403, "forbidden")

	switchCtx, err := env.v1.SwitchContextWithResponse(ctx, openapiclient.ContextSwitchRequest{ClientId: projectB1}, bearer(token))
	if err != nil {
		t.Fatalf("SwitchContext(B): %v", err)
	}
	requireErrorCode(t, "POST /auth/context B as operator A", switchCtx.StatusCode(), http.StatusForbidden, switchCtx.JSON403, "forbidden")

	// Authentication errors.
	noAuth, err := env.v1.ListProjectsWithResponse(ctx)
	if err != nil {
		t.Fatalf("ListProjects(no auth): %v", err)
	}
	requireErrorCode(t, "GET /projects without token", noAuth.StatusCode(), http.StatusUnauthorized, noAuth.JSON401, "unauthorized")

	badAuth, err := env.v1.ListProjectsWithResponse(ctx, bearer("not-a-valid-token"))
	if err != nil {
		t.Fatalf("ListProjects(bad token): %v", err)
	}
	requireErrorCode(t, "GET /projects with bad token", badAuth.StatusCode(), http.StatusUnauthorized, badAuth.JSON401, "unauthorized")

	// Denied authorizations are audited for tenant A.
	if n := env.countAuditRows(t, "authz.denied", seed.ClientAID); n < 4 {
		t.Errorf("authz.denied audit rows for tenant A = %d, want >= 4", n)
	}
	if n := env.countAuditRows(t, "auth.login", seed.ClientAID); n < 1 {
		t.Errorf("auth.login audit rows for tenant A = %d, want >= 1", n)
	}
}

func TestIntegrationMFAClientAdminAndRefreshLogout(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// 1) Admin login without MFA code: challenge only.
	loginResp, err := env.v1.LoginWithResponse(ctx, openapiclient.LoginRequest{
		Email:    "admin-a@samba.test",
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	requireStatus(t, "login admin-a", loginResp.StatusCode(), http.StatusOK)
	body := loginResp.JSON200
	if body == nil || body.MfaRequired == nil || !*body.MfaRequired || body.MfaToken == nil {
		t.Fatalf("login admin-a: expected MFA challenge, body=%s", loginResp.GetBody())
	}
	if body.AccessToken != nil || body.RefreshToken != nil {
		t.Fatal("login admin-a: tokens issued before MFA verification")
	}
	mfaToken := *body.MfaToken

	// MFA challenge token is not an access token.
	misuse, err := env.v1.GetMeWithResponse(ctx, bearer(mfaToken))
	if err != nil {
		t.Fatalf("GetMe with MFA token: %v", err)
	}
	requireErrorCode(t, "GET /auth/me with MFA token", misuse.StatusCode(), http.StatusUnauthorized, misuse.JSON401, "unauthorized")

	// 2) Wrong TOTP code is rejected.
	realCode, err := auth.GenerateTOTP(seed.DefaultAdminAMFASecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateTOTP: %v", err)
	}
	n, _ := strconv.Atoi(realCode)
	wrongCode := fmt.Sprintf("%06d", (n+1)%1000000)
	wrongMFA, err := env.v1.VerifyMFAWithResponse(ctx, openapiclient.MFAVerifyRequest{MfaToken: mfaToken, Code: wrongCode})
	if err != nil {
		t.Fatalf("VerifyMFA(wrong): %v", err)
	}
	requireErrorCode(t, "POST /auth/mfa/verify wrong code", wrongMFA.StatusCode(), http.StatusUnauthorized, wrongMFA.JSON401, "invalid_mfa")

	// 3) Correct code issues tokens.
	mfaResp, err := env.v1.VerifyMFAWithResponse(ctx, openapiclient.MFAVerifyRequest{MfaToken: mfaToken, Code: realCode})
	if err != nil {
		t.Fatalf("VerifyMFA: %v", err)
	}
	requireStatus(t, "POST /auth/mfa/verify", mfaResp.StatusCode(), http.StatusOK)
	if mfaResp.JSON200 == nil || mfaResp.JSON200.AccessToken == "" || mfaResp.JSON200.RefreshToken == "" {
		t.Fatalf("VerifyMFA body = %s", mfaResp.GetBody())
	}
	access := mfaResp.JSON200.AccessToken
	refresh := mfaResp.JSON200.RefreshToken

	// 4) MFA challenge cannot be replayed once the session is verified.
	replay, err := env.v1.VerifyMFAWithResponse(ctx, openapiclient.MFAVerifyRequest{MfaToken: mfaToken, Code: realCode})
	if err != nil {
		t.Fatalf("VerifyMFA replay: %v", err)
	}
	requireErrorCode(t, "POST /auth/mfa/verify replay", replay.StatusCode(), http.StatusUnauthorized, replay.JSON401, "invalid_mfa")

	// 5) Identity and permissions for client_admin.
	me, err := env.v1.GetMeWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	requireStatus(t, "GET /auth/me admin-a", me.StatusCode(), http.StatusOK)
	if me.JSON200 == nil || me.JSON200.User.Email != "admin-a@samba.test" {
		t.Fatalf("me = %s", me.GetBody())
	}
	if me.JSON200.Role == nil || *me.JSON200.Role != auth.RoleClientAdmin {
		t.Errorf("me.role = %v, want client_admin", me.JSON200.Role)
	}
	if me.JSON200.ActiveClientId == nil || me.JSON200.ActiveClientId.String() != seed.ClientAID {
		t.Errorf("me.activeClientId = %v, want tenant A", me.JSON200.ActiveClientId)
	}
	requirePermissions(t, "client_admin", me.JSON200.Permissions,
		[]string{auth.PermProjectsWrite, auth.PermSitesWrite, auth.PermDevicesWrite, auth.PermUsersWrite, auth.PermClientsRead},
		[]string{auth.PermClientsWrite},
	)

	// 6) CRUD within tenant A, including conflict handling.
	projResp, err := env.v1.CreateProjectWithResponse(ctx, openapiclient.CreateProjectRequest{Name: "Proyecto Nuevo"}, bearer(access))
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	requireStatus(t, "POST /projects", projResp.StatusCode(), http.StatusCreated)
	if projResp.JSON201 == nil || projResp.JSON201.ClientId.String() != seed.ClientAID || projResp.JSON201.Name != "Proyecto Nuevo" {
		t.Fatalf("created project = %s", projResp.GetBody())
	}
	newProjectID := projResp.JSON201.Id

	dupProj, err := env.v1.CreateProjectWithResponse(ctx, openapiclient.CreateProjectRequest{Name: "Proyecto Nuevo"}, bearer(access))
	if err != nil {
		t.Fatalf("CreateProject duplicate: %v", err)
	}
	requireErrorCode(t, "POST /projects duplicate", dupProj.StatusCode(), http.StatusConflict, dupProj.JSON409, "conflict")

	siteResp, err := env.v1.CreateSiteWithResponse(ctx, openapiclient.CreateSiteRequest{Name: "Sucursal Nueva", ProjectId: newProjectID}, bearer(access))
	if err != nil {
		t.Fatalf("CreateSite: %v", err)
	}
	requireStatus(t, "POST /sites", siteResp.StatusCode(), http.StatusCreated)
	if siteResp.JSON201 == nil || siteResp.JSON201.ProjectId != newProjectID {
		t.Fatalf("created site = %s", siteResp.GetBody())
	}
	newSiteID := siteResp.JSON201.Id

	dupSite, err := env.v1.CreateSiteWithResponse(ctx, openapiclient.CreateSiteRequest{Name: "Sucursal Nueva", ProjectId: newProjectID}, bearer(access))
	if err != nil {
		t.Fatalf("CreateSite duplicate: %v", err)
	}
	requireErrorCode(t, "POST /sites duplicate", dupSite.StatusCode(), http.StatusConflict, dupSite.JSON409, "conflict")

	devResp, err := env.v1.CreateDeviceWithResponse(ctx, openapiclient.CreateDeviceRequest{
		Name: "Player Nuevo", SiteId: &newSiteID, Os: strPtr("linux"), Arch: strPtr("amd64"),
	}, bearer(access))
	if err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}
	requireStatus(t, "POST /devices", devResp.StatusCode(), http.StatusCreated)
	if devResp.JSON201 == nil || devResp.JSON201.Status != openapiclient.Unassigned {
		t.Fatalf("created device = %s", devResp.GetBody())
	}
	if devResp.JSON201.SiteId == nil || devResp.JSON201.SiteId.String() != newSiteID.String() {
		t.Errorf("created device siteId = %v, want %s", devResp.JSON201.SiteId, newSiteID)
	}
	if devResp.JSON201.ProjectId == nil || devResp.JSON201.ProjectId.String() != newProjectID.String() {
		t.Errorf("created device projectId = %v, want %s (derived from site)", devResp.JSON201.ProjectId, newProjectID)
	}

	dupDev, err := env.v1.CreateDeviceWithResponse(ctx, openapiclient.CreateDeviceRequest{Name: "Player Nuevo"}, bearer(access))
	if err != nil {
		t.Fatalf("CreateDevice duplicate: %v", err)
	}
	requireErrorCode(t, "POST /devices duplicate", dupDev.StatusCode(), http.StatusConflict, dupDev.JSON409, "conflict")

	userResp, err := env.v1.CreateUserWithResponse(ctx, openapiclient.CreateUserRequest{
		Email:       "new-operator-a@samba.test",
		DisplayName: strPtr("Nuevo Operador"),
		Password:    "NewPass123!",
		Role:        openapiclient.CreateUserRequestRoleOperator,
	}, bearer(access))
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	requireStatus(t, "POST /users", userResp.StatusCode(), http.StatusCreated)
	if userResp.JSON201 == nil || userResp.JSON201.Email != "new-operator-a@samba.test" {
		t.Fatalf("created user = %s", userResp.GetBody())
	}
	newUserID := userResp.JSON201.Id

	dupUser, err := env.v1.CreateUserWithResponse(ctx, openapiclient.CreateUserRequest{
		Email:    "new-operator-a@samba.test",
		Password: "NewPass123!",
		Role:     openapiclient.CreateUserRequestRoleOperator,
	}, bearer(access))
	if err != nil {
		t.Fatalf("CreateUser duplicate: %v", err)
	}
	requireErrorCode(t, "POST /users duplicate", dupUser.StatusCode(), http.StatusConflict, dupUser.JSON409, "conflict")

	// Schema-valid request with invalid role/scope combination.
	badRole, err := env.v1.CreateUserWithResponse(ctx, openapiclient.CreateUserRequest{
		Email:    "bad-role@samba.test",
		Password: "NewPass123!",
		Role:     openapiclient.CreateUserRequestRoleProjectAdmin,
	}, bearer(access))
	if err != nil {
		t.Fatalf("CreateUser invalid scope: %v", err)
	}
	requireErrorCode(t, "POST /users project_admin without projectId", badRole.StatusCode(), http.StatusBadRequest, badRole.JSON400, "validation_error")

	memResp, err := env.v1.CreateMembershipWithResponse(ctx, newUserID, openapiclient.CreateMembershipRequest{
		Role:      openapiclient.CreateMembershipRequestRoleProjectAdmin,
		ProjectId: &newProjectID,
	}, bearer(access))
	if err != nil {
		t.Fatalf("CreateMembership: %v", err)
	}
	requireStatus(t, "POST /users/{id}/memberships", memResp.StatusCode(), http.StatusCreated)
	if memResp.JSON201 == nil || memResp.JSON201.Role != openapiclient.MembershipRoleProjectAdmin {
		t.Fatalf("created membership = %s", memResp.GetBody())
	}
	dupMem, err := env.v1.CreateMembershipWithResponse(ctx, newUserID, openapiclient.CreateMembershipRequest{
		Role:      openapiclient.CreateMembershipRequestRoleProjectAdmin,
		ProjectId: &newProjectID,
	}, bearer(access))
	if err != nil {
		t.Fatalf("CreateMembership duplicate: %v", err)
	}
	requireErrorCode(t, "POST /users/{id}/memberships duplicate", dupMem.StatusCode(), http.StatusConflict, dupMem.JSON409, "conflict")

	users, err := env.v1.ListUsersWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	requireStatus(t, "GET /users", users.StatusCode(), http.StatusOK)
	foundNewUser := false
	if users.JSON200 != nil {
		for _, u := range users.JSON200.Users {
			if u.Email == "new-operator-a@samba.test" {
				foundNewUser = true
			}
			if u.Email == "operator-b@samba.test" {
				t.Error("ListUsers for tenant A leaked tenant B user")
			}
		}
	}
	if !foundNewUser {
		t.Error("ListUsers did not include the newly created user")
	}

	// Client admin sees only its own tenant and cannot create clients.
	clients, err := env.v1.ListClientsWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("ListClients: %v", err)
	}
	requireStatus(t, "GET /clients client_admin", clients.StatusCode(), http.StatusOK)
	if clients.JSON200 == nil || len(clients.JSON200.Clients) != 1 || clients.JSON200.Clients[0].Id.String() != seed.ClientAID {
		t.Fatalf("client_admin clients = %s, want only tenant A", clients.GetBody())
	}
	createClient, err := env.v1.CreateClientWithResponse(ctx, openapiclient.CreateClientRequest{Name: "No permitido"}, bearer(access))
	if err != nil {
		t.Fatalf("CreateClient as client_admin: %v", err)
	}
	requireErrorCode(t, "POST /clients as client_admin", createClient.StatusCode(), http.StatusForbidden, createClient.JSON403, "forbidden")

	// 7) Refresh token rotation and reuse detection.
	refResp, err := env.v1.RefreshSessionWithResponse(ctx, openapiclient.RefreshRequest{RefreshToken: refresh})
	if err != nil {
		t.Fatalf("RefreshSession: %v", err)
	}
	requireStatus(t, "POST /auth/refresh", refResp.StatusCode(), http.StatusOK)
	if refResp.JSON200 == nil || refResp.JSON200.AccessToken == "" || refResp.JSON200.RefreshToken == "" {
		t.Fatalf("refresh body = %s", refResp.GetBody())
	}
	if refResp.JSON200.RefreshToken == refresh {
		t.Error("refresh token was not rotated")
	}
	newAccess := refResp.JSON200.AccessToken
	newRefresh := refResp.JSON200.RefreshToken

	reuseResp, err := env.v1.RefreshSessionWithResponse(ctx, openapiclient.RefreshRequest{RefreshToken: refresh})
	if err != nil {
		t.Fatalf("RefreshSession(old): %v", err)
	}
	requireErrorCode(t, "POST /auth/refresh reused token", reuseResp.StatusCode(), http.StatusUnauthorized, reuseResp.JSON401, "invalid_refresh")

	meAfterRefresh, err := env.v1.GetMeWithResponse(ctx, bearer(newAccess))
	if err != nil {
		t.Fatalf("GetMe after refresh: %v", err)
	}
	requireStatus(t, "GET /auth/me with refreshed token", meAfterRefresh.StatusCode(), http.StatusOK)

	// 8) Logout revokes the session (access and refresh).
	logoutResp, err := env.v1.LogoutWithResponse(ctx, bearer(newAccess))
	if err != nil {
		t.Fatalf("Logout: %v", err)
	}
	requireStatus(t, "POST /auth/logout", logoutResp.StatusCode(), http.StatusNoContent)

	meAfterLogout, err := env.v1.GetMeWithResponse(ctx, bearer(newAccess))
	if err != nil {
		t.Fatalf("GetMe after logout: %v", err)
	}
	requireErrorCode(t, "GET /auth/me after logout", meAfterLogout.StatusCode(), http.StatusUnauthorized, meAfterLogout.JSON401, "unauthorized")

	refreshAfterLogout, err := env.v1.RefreshSessionWithResponse(ctx, openapiclient.RefreshRequest{RefreshToken: newRefresh})
	if err != nil {
		t.Fatalf("RefreshSession after logout: %v", err)
	}
	requireErrorCode(t, "POST /auth/refresh after logout", refreshAfterLogout.StatusCode(), http.StatusUnauthorized, refreshAfterLogout.JSON401, "invalid_refresh")
}

func TestIntegrationPlatformAdminContextSwitchEnrollmentAndHeartbeat(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	tokens := env.loginWithMFA(t, "admin@samba.test", seed.DefaultPassword, seed.DefaultAdminMFASecret)
	access := tokens.AccessToken

	// Platform admin starts without an active client: only client management.
	me, err := env.v1.GetMeWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("GetMe admin: %v", err)
	}
	requireStatus(t, "GET /auth/me admin", me.StatusCode(), http.StatusOK)
	if me.JSON200 == nil || me.JSON200.User.Email != "admin@samba.test" {
		t.Fatalf("admin me = %s", me.GetBody())
	}
	if me.JSON200.User.IsPlatformAdmin == nil || !*me.JSON200.User.IsPlatformAdmin {
		t.Error("admin user isPlatformAdmin is not true")
	}
	if me.JSON200.ActiveClientId != nil {
		t.Errorf("admin activeClientId = %v, want nil before context switch", me.JSON200.ActiveClientId)
	}
	requirePermissions(t, "platform admin (no client)", me.JSON200.Permissions,
		[]string{auth.PermClientsRead, auth.PermClientsWrite},
		[]string{auth.PermProjectsWrite},
	)

	noCtx, err := env.v1.ListProjectsWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("ListProjects without context: %v", err)
	}
	requireErrorCode(t, "GET /projects without active client", noCtx.StatusCode(), http.StatusForbidden, noCtx.JSON403, "client_context_required")

	clients, err := env.v1.ListClientsWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("ListClients admin: %v", err)
	}
	requireStatus(t, "GET /clients admin", clients.StatusCode(), http.StatusOK)
	if clients.JSON200 == nil || len(clients.JSON200.Clients) < 2 {
		t.Fatalf("admin clients = %s, want at least tenants A and B", clients.GetBody())
	}
	seenA, seenB := false, false
	for _, c := range clients.JSON200.Clients {
		if c.Id.String() == seed.ClientAID {
			seenA = true
		}
		if c.Id.String() == seed.ClientBID {
			seenB = true
		}
	}
	if !seenA || !seenB {
		t.Errorf("admin clients missing A or B: seenA=%v seenB=%v", seenA, seenB)
	}

	clientA := mustOpenAPIUUID(t, seed.ClientAID)
	clientB := mustOpenAPIUUID(t, seed.ClientBID)
	projectA1 := mustOpenAPIUUID(t, seed.ProjectA1ID)
	projectB1 := mustOpenAPIUUID(t, seed.ProjectB1ID)
	siteA1 := mustOpenAPIUUID(t, seed.SiteA1ID)
	siteA2 := mustOpenAPIUUID(t, seed.SiteA2ID)
	projectA2 := mustOpenAPIUUID(t, seed.ProjectA2ID)

	// Switch to tenant B.
	swB, err := env.v1.SwitchContextWithResponse(ctx, openapiclient.ContextSwitchRequest{ClientId: clientB}, bearer(access))
	if err != nil {
		t.Fatalf("SwitchContext(B): %v", err)
	}
	requireStatus(t, "POST /auth/context B", swB.StatusCode(), http.StatusOK)
	if swB.JSON200 == nil || swB.JSON200.ClientId != clientB || swB.JSON200.AccessToken == "" {
		t.Fatalf("context switch B = %s", swB.GetBody())
	}
	requirePermissions(t, "platform admin (client B)", swB.JSON200.Permissions,
		[]string{auth.PermClientsRead, auth.PermProjectsWrite, auth.PermDevicesWrite, auth.PermEnrollmentsWrite},
		nil,
	)
	tokenB := swB.JSON200.AccessToken

	// The previous token is bound to the old session context.
	oldToken, err := env.v1.ListProjectsWithResponse(ctx, bearer(access))
	if err != nil {
		t.Fatalf("ListProjects with old token: %v", err)
	}
	requireErrorCode(t, "GET /projects with pre-switch token", oldToken.StatusCode(), http.StatusUnauthorized, oldToken.JSON401, "session_context_changed")

	projectsB, err := env.v1.ListProjectsWithResponse(ctx, bearer(tokenB))
	if err != nil {
		t.Fatalf("ListProjects(B): %v", err)
	}
	requireStatus(t, "GET /projects in context B", projectsB.StatusCode(), http.StatusOK)
	if projectsB.JSON200 == nil || len(projectsB.JSON200.Projects) != 1 || projectsB.JSON200.Projects[0].Id != projectB1 {
		t.Fatalf("projects in context B = %s, want only project B1", projectsB.GetBody())
	}

	crossProject, err := env.v1.GetProjectWithResponse(ctx, projectA1, bearer(tokenB))
	if err != nil {
		t.Fatalf("GetProject(A1) in context B: %v", err)
	}
	requireErrorCode(t, "GET /projects/A1 in context B", crossProject.StatusCode(), http.StatusForbidden, crossProject.JSON403, "forbidden")

	// Enrollment code must match the active client context.
	wrongClient, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{ClientId: clientA}, bearer(tokenB))
	if err != nil {
		t.Fatalf("PostEnrollments wrong client: %v", err)
	}
	requireErrorCode(t, "POST /enrollments mismatched clientId", wrongClient.StatusCode(), http.StatusForbidden, wrongClient.JSON403, "forbidden")

	ttl := 600
	enrResp, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId:   clientB,
		ProjectId:  &projectB1,
		TtlSeconds: &ttl,
	}, bearer(tokenB))
	if err != nil {
		t.Fatalf("PostEnrollments: %v", err)
	}
	requireStatus(t, "POST /enrollments", enrResp.StatusCode(), http.StatusCreated)
	if enrResp.JSON201 == nil || enrResp.JSON201.EnrollmentCode == "" {
		t.Fatalf("enrollment = %s", enrResp.GetBody())
	}
	if !enrResp.JSON201.ExpiresAt.After(time.Now()) {
		t.Errorf("enrollment expiresAt %v is not in the future", enrResp.JSON201.ExpiresAt)
	}
	code := enrResp.JSON201.EnrollmentCode

	// Device enrolls with the one-time code.
	enrollResp, err := env.v1.PostDeviceEnrollWithResponse(ctx, openapiclient.EnrollRequest{
		EnrollmentCode:  code,
		Hostname:        "kiosk-test-01",
		Os:              "linux",
		Arch:            "amd64",
		AgentVersion:    "0.1.0",
		ProtocolVersion: strPtr("1"),
		PlayerVersion:   strPtr("0.1.0"),
	})
	if err != nil {
		t.Fatalf("PostDeviceEnroll: %v", err)
	}
	requireStatus(t, "POST /device/enroll", enrollResp.StatusCode(), http.StatusOK)
	if enrollResp.JSON200 == nil || enrollResp.JSON200.Token == "" || enrollResp.JSON200.DeviceId.String() == "" {
		t.Fatalf("enroll response = %s", enrollResp.GetBody())
	}
	if enrollResp.JSON200.DesiredRevision == nil || *enrollResp.JSON200.DesiredRevision != 0 {
		t.Errorf("enroll desiredRevision = %v, want 0", enrollResp.JSON200.DesiredRevision)
	}
	enrolledDeviceID := enrollResp.JSON200.DeviceId
	deviceToken := enrollResp.JSON200.Token

	// Enrollment code is single-use.
	reuseEnroll, err := env.v1.PostDeviceEnrollWithResponse(ctx, openapiclient.EnrollRequest{
		EnrollmentCode: code, Hostname: "kiosk-test-02", Os: "linux", Arch: "amd64", AgentVersion: "0.1.0",
	})
	if err != nil {
		t.Fatalf("PostDeviceEnroll reuse: %v", err)
	}
	requireErrorCode(t, "POST /device/enroll reused code", reuseEnroll.StatusCode(), http.StatusUnauthorized, reuseEnroll.JSON401, "invalid_enrollment")

	// Heartbeat authentication failures.
	hbBad, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-1",
	}, bearer("bogus-device-token"))
	if err != nil {
		t.Fatalf("PostDeviceHeartbeat bad token: %v", err)
	}
	requireErrorCode(t, "POST /device/heartbeat bad token", hbBad.StatusCode(), http.StatusUnauthorized, hbBad.JSON401, "unauthorized")

	hbNoAuth, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-1",
	})
	if err != nil {
		t.Fatalf("PostDeviceHeartbeat no auth: %v", err)
	}
	requireErrorCode(t, "POST /device/heartbeat no token", hbNoAuth.StatusCode(), http.StatusUnauthorized, hbNoAuth.JSON401, "unauthorized")

	// Heartbeat succeeds and returns the contract shape.
	hbResp, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion:    "0.1.0",
		BootId:          "boot-1",
		ProtocolVersion: strPtr("1"),
		PlayerVersion:   strPtr("0.1.0"),
		UptimeSeconds:   intPtr(42),
		AppliedRevision: int64Ptr(0),
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("PostDeviceHeartbeat: %v", err)
	}
	requireStatus(t, "POST /device/heartbeat", hbResp.StatusCode(), http.StatusOK)
	if hbResp.JSON200 == nil || !hbResp.JSON200.Acknowledged {
		t.Fatalf("heartbeat = %s", hbResp.GetBody())
	}
	if hbResp.JSON200.DesiredRevision == nil || *hbResp.JSON200.DesiredRevision != 0 {
		t.Errorf("heartbeat desiredRevision = %v, want 0", hbResp.JSON200.DesiredRevision)
	}
	if hbResp.JSON200.DesiredStateUrl == nil || *hbResp.JSON200.DesiredStateUrl != "/v1/device/desired-state" {
		t.Errorf("heartbeat desiredStateUrl = %v, want /v1/device/desired-state", hbResp.JSON200.DesiredStateUrl)
	}
	if hbResp.JSON200.PendingCommands == nil || len(*hbResp.JSON200.PendingCommands) != 0 {
		t.Errorf("heartbeat pendingCommands = %v, want empty array", hbResp.JSON200.PendingCommands)
	}
	if hbResp.JSON200.Locks == nil || len(*hbResp.JSON200.Locks) != 0 {
		t.Errorf("heartbeat locks = %v, want empty array", hbResp.JSON200.Locks)
	}

	// Device is now online in tenant B.
	deviceResp, err := env.v1.GetDeviceWithResponse(ctx, enrolledDeviceID, bearer(tokenB))
	if err != nil {
		t.Fatalf("GetDevice(enrolled): %v", err)
	}
	requireStatus(t, "GET /devices/{enrolled}", deviceResp.StatusCode(), http.StatusOK)
	if deviceResp.JSON200 == nil {
		t.Fatal("GetDevice(enrolled): empty body")
	}
	if deviceResp.JSON200.Status != openapiclient.Online {
		t.Errorf("enrolled device status = %q, want online", deviceResp.JSON200.Status)
	}
	if deviceResp.JSON200.LastSeen == nil {
		t.Error("enrolled device lastSeen is missing after heartbeat")
	}
	if deviceResp.JSON200.AgentVersion == nil || *deviceResp.JSON200.AgentVersion != "0.1.0" {
		t.Errorf("enrolled device agentVersion = %v, want 0.1.0", deviceResp.JSON200.AgentVersion)
	}
	if deviceResp.JSON200.ClientId.String() != seed.ClientBID {
		t.Errorf("enrolled device clientId = %s, want tenant B", deviceResp.JSON200.ClientId)
	}

	// Switch back to tenant A: tenant B device is no longer accessible.
	swA, err := env.v1.SwitchContextWithResponse(ctx, openapiclient.ContextSwitchRequest{ClientId: clientA}, bearer(tokenB))
	if err != nil {
		t.Fatalf("SwitchContext(A): %v", err)
	}
	requireStatus(t, "POST /auth/context A", swA.StatusCode(), http.StatusOK)
	if swA.JSON200 == nil || swA.JSON200.ClientId != clientA {
		t.Fatalf("context switch A = %s", swA.GetBody())
	}
	tokenA := swA.JSON200.AccessToken

	crossDevice, err := env.v1.GetDeviceWithResponse(ctx, enrolledDeviceID, bearer(tokenA))
	if err != nil {
		t.Fatalf("GetDevice(B device) in context A: %v", err)
	}
	requireErrorCode(t, "GET /devices/B in context A", crossDevice.StatusCode(), http.StatusForbidden, crossDevice.JSON403, "forbidden")

	devicesA, err := env.v1.ListDevicesWithResponse(ctx, nil, bearer(tokenA))
	if err != nil {
		t.Fatalf("ListDevices(A): %v", err)
	}
	requireStatus(t, "GET /devices in context A", devicesA.StatusCode(), http.StatusOK)
	if devicesA.JSON200 == nil || len(devicesA.JSON200.Devices) != 1 || devicesA.JSON200.Devices[0].Id.String() != seed.DeviceA1ID {
		t.Fatalf("devices in context A = %s, want only seeded device A1", devicesA.GetBody())
	}

	// Platform admin can create a new client.
	createdClient, err := env.v1.CreateClientWithResponse(ctx, openapiclient.CreateClientRequest{Name: "Cliente Demo C"}, bearer(tokenA))
	if err != nil {
		t.Fatalf("CreateClient: %v", err)
	}
	requireStatus(t, "POST /clients", createdClient.StatusCode(), http.StatusCreated)
	if createdClient.JSON201 == nil || createdClient.JSON201.Name != "Cliente Demo C" || createdClient.JSON201.Status != openapiclient.ClientStatusActive {
		t.Fatalf("created client = %s", createdClient.GetBody())
	}

	// Audit trail: context switches, enrollment creation, enrollment and heartbeat.
	if n := env.countAuditRows(t, "auth.context.switch", ""); n < 2 {
		t.Errorf("auth.context.switch audit rows = %d, want >= 2", n)
	}
	if n := env.countAuditRows(t, "enrollment.create", seed.ClientBID); n < 1 {
		t.Errorf("enrollment.create audit rows for tenant B = %d, want >= 1", n)
	}
	if n := env.countAuditRows(t, "device.enroll", seed.ClientBID); n < 1 {
		t.Errorf("device.enroll audit rows for tenant B = %d, want >= 1", n)
	}
	if n := env.countAuditRows(t, "authz.denied", seed.ClientBID); n < 1 {
		t.Errorf("authz.denied audit rows for tenant B = %d, want >= 1", n)
	}

	// Technician is restricted to project A1 / site A1.
	techLogin, err := env.v1.LoginWithResponse(ctx, openapiclient.LoginRequest{
		Email:    "tech-a@samba.test",
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login tech-a: %v", err)
	}
	requireStatus(t, "login tech-a", techLogin.StatusCode(), http.StatusOK)
	if techLogin.JSON200 == nil || techLogin.JSON200.AccessToken == nil {
		t.Fatalf("tech login = %s", techLogin.GetBody())
	}
	techToken := *techLogin.JSON200.AccessToken
	if techLogin.JSON200.Role == nil || *techLogin.JSON200.Role != auth.RoleTechnician {
		t.Errorf("tech role = %v, want technician", techLogin.JSON200.Role)
	}
	requirePermissions(t, "technician", *techLogin.JSON200.Permissions,
		[]string{auth.PermProjectsRead, auth.PermDevicesWrite, auth.PermEnrollmentsWrite},
		[]string{auth.PermProjectsWrite, auth.PermUsersWrite, auth.PermClientsRead},
	)

	techProjects, err := env.v1.ListProjectsWithResponse(ctx, bearer(techToken))
	if err != nil {
		t.Fatalf("ListProjects(tech): %v", err)
	}
	requireStatus(t, "GET /projects tech", techProjects.StatusCode(), http.StatusOK)
	if techProjects.JSON200 == nil || len(techProjects.JSON200.Projects) != 1 || techProjects.JSON200.Projects[0].Id != projectA1 {
		t.Fatalf("tech projects = %s, want only project A1", techProjects.GetBody())
	}

	techOutOfScope, err := env.v1.GetProjectWithResponse(ctx, projectA2, bearer(techToken))
	if err != nil {
		t.Fatalf("GetProject(A2) tech: %v", err)
	}
	requireErrorCode(t, "GET /projects/A2 as site technician", techOutOfScope.StatusCode(), http.StatusForbidden, techOutOfScope.JSON403, "forbidden")

	techDevices, err := env.v1.ListDevicesWithResponse(ctx, nil, bearer(techToken))
	if err != nil {
		t.Fatalf("ListDevices(tech): %v", err)
	}
	requireStatus(t, "GET /devices tech", techDevices.StatusCode(), http.StatusOK)
	if techDevices.JSON200 == nil || len(techDevices.JSON200.Devices) != 1 || techDevices.JSON200.Devices[0].Id.String() != seed.DeviceA1ID {
		t.Fatalf("tech devices = %s, want only seeded device A1", techDevices.GetBody())
	}

	techCreateOut, err := env.v1.CreateDeviceWithResponse(ctx, openapiclient.CreateDeviceRequest{
		Name: "Fuera de alcance", SiteId: &siteA2,
	}, bearer(techToken))
	if err != nil {
		t.Fatalf("CreateDevice out of scope: %v", err)
	}
	requireErrorCode(t, "POST /devices outside site scope", techCreateOut.StatusCode(), http.StatusForbidden, techCreateOut.JSON403, "forbidden")

	techCreateOK, err := env.v1.CreateDeviceWithResponse(ctx, openapiclient.CreateDeviceRequest{
		Name: "Dentro de alcance", SiteId: &siteA1,
	}, bearer(techToken))
	if err != nil {
		t.Fatalf("CreateDevice in scope: %v", err)
	}
	requireStatus(t, "POST /devices inside site scope", techCreateOK.StatusCode(), http.StatusCreated)
	if techCreateOK.JSON201 == nil || techCreateOK.JSON201.Status != openapiclient.Unassigned {
		t.Fatalf("tech created device = %s", techCreateOK.GetBody())
	}
}

func TestIntegrationLoginRateLimit(t *testing.T) {
	env := newTestEnv(t, func(cfg *config.Config) {
		cfg.LoginRateLimit = 3
	})
	ctx := context.Background()

	req := openapiclient.LoginRequest{Email: "ratelimit@samba.test", Password: "wrong-password"}
	for i := 1; i <= 3; i++ {
		resp, err := env.v1.LoginWithResponse(ctx, req)
		if err != nil {
			t.Fatalf("login attempt %d: %v", i, err)
		}
		requireErrorCode(t, fmt.Sprintf("login attempt %d", i), resp.StatusCode(), http.StatusUnauthorized, resp.JSON401, "invalid_credentials")
	}
	blocked, err := env.v1.LoginWithResponse(ctx, req)
	if err != nil {
		t.Fatalf("login attempt 4: %v", err)
	}
	requireErrorCode(t, "login attempt 4", blocked.StatusCode(), http.StatusTooManyRequests, blocked.JSON429, "too_many_requests")
	if retryAfter := blocked.HTTPResponse.Header.Get("Retry-After"); retryAfter != "60" {
		t.Errorf("Retry-After = %q, want 60", retryAfter)
	}
}
