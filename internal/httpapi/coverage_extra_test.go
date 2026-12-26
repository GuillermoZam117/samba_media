//go:build integration

package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/config"
	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/testdb"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

func sqlExec(t *testing.T, db *testdb.DB, query string, args ...any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, db.AdminDSN)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func loginFull(t *testing.T, env *testEnv, email, password string) (access, refresh string) {
	t.Helper()
	ctx := context.Background()
	resp, err := env.v1.LoginWithResponse(ctx, openapiclient.LoginRequest{
		Email:    openapi_types.Email(email),
		Password: password,
	})
	if err != nil {
		t.Fatalf("login %s: %v", email, err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil || resp.JSON200.AccessToken == nil || resp.JSON200.RefreshToken == nil {
		t.Fatalf("login %s: unexpected response %s", email, resp.GetBody())
	}
	return *resp.JSON200.AccessToken, *resp.JSON200.RefreshToken
}

func TestCoverageLoginEdges(t *testing.T) {
	env := newTestEnv(t)

	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"ghost@samba.test","password":"whatever"}`, http.StatusUnauthorized, "invalid_credentials")

	// Email is trimmed and lowercased before lookup.
	status, _, _ := env.rawJSON(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"  OPERATOR-A@samba.test  ","password":"`+seed.DefaultPassword+`"}`)
	requireStatus(t, "login trimmed email", status, http.StatusOK)

	// A valid user without any membership is rejected: no_active_client.
	hash, err := auth.HashPassword(seed.DefaultPassword)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	uid := uuid.NewString()
	sqlExec(t, env.db, `INSERT INTO users (id, email, display_name, password_hash, status, is_platform_admin, mfa_enabled, mfa_secret) VALUES ($1,'nolmfa@samba.test','No LMFA',$2,'active',false,false,NULL)`, uid, hash)
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"nolmfa@samba.test","password":"`+seed.DefaultPassword+`"}`, http.StatusForbidden, "no_active_client")
}

func TestCoverageLoginMFAAndDisabledBranches(t *testing.T) {
	env := newTestEnv(t)

	sqlExec(t, env.db, `UPDATE users SET mfa_secret='' WHERE email='admin-a@samba.test'`)
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"admin-a@samba.test","password":"`+seed.DefaultPassword+`"}`, http.StatusForbidden, "mfa_setup_required")

	sqlExec(t, env.db, `UPDATE users SET status='disabled' WHERE email='tech-a@samba.test'`)
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"tech-a@samba.test","password":"`+seed.DefaultPassword+`"}`, http.StatusUnauthorized, "invalid_credentials")
}

func TestCoverageMFAVerifyValidation(t *testing.T) {
	env := newTestEnv(t)

	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "", `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "", `{"mfaToken":"x"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "", `{"mfaToken":"x","code":"12345"}`, http.StatusBadRequest, "validation_error")

	opToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", opToken,
		`{"mfaToken":"`+opToken+`","code":"123456"}`, http.StatusUnauthorized, "invalid_mfa")

	loginResp, err := env.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email("admin-a@samba.test"),
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	if loginResp.JSON200 == nil || loginResp.JSON200.MfaToken == nil {
		t.Fatalf("login admin-a: missing mfaToken: %s", loginResp.GetBody())
	}
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"`+*loginResp.JSON200.MfaToken+`","code":"000000"}`, http.StatusUnauthorized, "invalid_mfa")
}

func TestCoverageRefreshEdges(t *testing.T) {
	env := newTestEnv(t)

	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "", `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "", `{"refreshToken":"   "}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "", `{"refreshToken":"bogus"}`, http.StatusUnauthorized, "invalid_refresh")

	// Revoked session: logout then refresh.
	opAccess, opRefresh := loginFull(t, env, "operator-a@samba.test", seed.DefaultPassword)
	status, _, _ := env.rawJSON(t, http.MethodPost, "/v1/auth/logout", opAccess, "")
	requireStatus(t, "logout", status, http.StatusNoContent)
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
		fmt.Sprintf(`{"refreshToken":%q}`, opRefresh), http.StatusUnauthorized, "invalid_refresh")

	// Session without active client after memberships were removed.
	opAccess2, opRefresh2 := loginFull(t, env, "operator-a@samba.test", seed.DefaultPassword)
	_ = opAccess2
	sqlExec(t, env.db, `DELETE FROM memberships WHERE user_id = (SELECT id FROM users WHERE email='operator-a@samba.test')`)
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
		fmt.Sprintf(`{"refreshToken":%q}`, opRefresh2), http.StatusForbidden, "no_active_client")

	// Disabled user: refresh is rejected and the session is revoked.
	opbAccess, opbRefresh := loginFull(t, env, "operator-b@samba.test", seed.DefaultPassword)
	_ = opbAccess
	sqlExec(t, env.db, `UPDATE users SET status='disabled' WHERE email='operator-b@samba.test'`)
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
		fmt.Sprintf(`{"refreshToken":%q}`, opbRefresh), http.StatusUnauthorized, "invalid_refresh")
}

func TestCoverageContextSwitchEdges(t *testing.T) {
	env := newTestEnv(t)

	env.requireRawError(t, http.MethodPost, "/v1/auth/context", "", `{}`, http.StatusUnauthorized, "unauthorized")

	opToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	status, _, _ := env.rawJSON(t, http.MethodPost, "/v1/auth/context", opToken,
		`{"clientId":"`+seed.ClientAID+`"}`)
	requireStatus(t, "switch to own client", status, http.StatusOK)
	env.requireRawError(t, http.MethodPost, "/v1/auth/context", opToken,
		`{"clientId":"`+seed.ClientBID+`"}`, http.StatusForbidden, "forbidden")

	plat := env.loginWithMFA(t, "admin@samba.test", seed.DefaultPassword, seed.DefaultAdminMFASecret)
	sqlExec(t, env.db, `UPDATE clients SET status='suspended' WHERE id=$1`, seed.ClientBID)
	env.requireRawError(t, http.MethodPost, "/v1/auth/context", plat.AccessToken,
		`{"clientId":"`+seed.ClientBID+`"}`, http.StatusForbidden, "client_inactive")
}

func TestCoverageAdminAuthMiddlewareEdges(t *testing.T) {
	env := newTestEnv(t)

	env.requireRawError(t, http.MethodGet, "/v1/clients", "", "", http.StatusUnauthorized, "unauthorized")
	env.requireRawError(t, http.MethodGet, "/v1/clients", "garbage", "", http.StatusUnauthorized, "unauthorized")

	opToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	status, _, _ := env.rawJSON(t, http.MethodPost, "/v1/auth/logout", opToken, "")
	requireStatus(t, "logout", status, http.StatusNoContent)
	env.requireRawError(t, http.MethodGet, "/v1/clients", opToken, "", http.StatusUnauthorized, "unauthorized")

	opbToken := env.loginPassword(t, "operator-b@samba.test", seed.DefaultPassword)
	sqlExec(t, env.db, `UPDATE users SET status='disabled' WHERE email='operator-b@samba.test'`)
	env.requireRawError(t, http.MethodGet, "/v1/clients", opbToken, "", http.StatusUnauthorized, "unauthorized")

	loginResp, err := env.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email("admin-a@samba.test"),
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	if loginResp.JSON200 == nil || loginResp.JSON200.MfaToken == nil {
		t.Fatalf("login admin-a: missing mfaToken: %s", loginResp.GetBody())
	}
	env.requireRawError(t, http.MethodGet, "/v1/clients", *loginResp.JSON200.MfaToken, "", http.StatusUnauthorized, "unauthorized")
}

func TestCoverageTenantHandlerEdges(t *testing.T) {
	env := newTestEnv(t)
	plat := env.loginWithMFA(t, "admin@samba.test", seed.DefaultPassword, seed.DefaultAdminMFASecret)
	opToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	techToken := env.loginPassword(t, "tech-a@samba.test", seed.DefaultPassword)
	adminA := env.loginWithMFA(t, "admin-a@samba.test", seed.DefaultPassword, seed.DefaultAdminAMFASecret)

	env.requireRawError(t, http.MethodGet, "/v1/clients", "", "", http.StatusUnauthorized, "unauthorized")
	env.requireRawError(t, http.MethodGet, "/v1/clients", opToken, "", http.StatusForbidden, "forbidden")
	status, _, _ := env.rawJSON(t, http.MethodGet, "/v1/clients", plat.AccessToken, "")
	requireStatus(t, "list clients as platform", status, http.StatusOK)

	env.requireRawError(t, http.MethodPost, "/v1/clients", plat.AccessToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/clients", plat.AccessToken, `{"name":"  "}`, http.StatusBadRequest, "validation_error")
	status, _, _ = env.rawJSON(t, http.MethodPost, "/v1/clients", plat.AccessToken, `{"name":"Cliente X"}`)
	requireStatus(t, "create client", status, http.StatusCreated)

	env.requireRawError(t, http.MethodGet, "/v1/projects", plat.AccessToken, "", http.StatusForbidden, "client_context_required")
	env.requireRawError(t, http.MethodGet, "/v1/sites", plat.AccessToken, "", http.StatusForbidden, "client_context_required")
	env.requireRawError(t, http.MethodGet, "/v1/devices", plat.AccessToken, "", http.StatusForbidden, "client_context_required")
	env.requireRawError(t, http.MethodPost, "/v1/projects", techToken, `{"name":"X"}`, http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/projects", adminA.AccessToken, `{"name":"Proyecto Norte"}`, http.StatusConflict, "conflict")
	status, _, _ = env.rawJSON(t, http.MethodPost, "/v1/projects", adminA.AccessToken, `{"name":"Proyecto Nuevo"}`)
	requireStatus(t, "create project", status, http.StatusCreated)
	env.requireRawError(t, http.MethodGet, "/v1/projects/"+seed.ProjectB1ID, opToken, "", http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodGet, "/v1/projects/"+uuid.NewString(), opToken, "", http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/sites", opToken,
		`{"projectId":"`+uuid.NewString()+`","name":"X"}`, http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/users", techToken,
		`{"email":"x@y.z","password":"NewPass123!","role":"operator"}`, http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/users/"+uuid.NewString()+"/memberships", adminA.AccessToken,
		`{"role":"operator"}`, http.StatusNotFound, "not_found")
}

func TestCoverageReadyNotReadyOnDBFailure(t *testing.T) {
	env := newTestEnv(t)
	if err := env.db.Drop(context.Background()); err != nil {
		t.Fatalf("drop db: %v", err)
	}
	status, _, raw := env.rawJSON(t, http.MethodGet, "/readyz", "", "")
	requireStatus(t, "ready after db drop", status, http.StatusServiceUnavailable)
	t.Logf("ready body: %s", raw)
}

func TestCoverageAuthAndRefreshRateLimits(t *testing.T) {
	env := newTestEnv(t, func(cfg *config.Config) {
		cfg.LoginRateLimit = 1
	})

	for i := 0; i < 3; i++ {
		env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
			`{"mfaToken":"x","code":"123456"}`, http.StatusUnauthorized, "invalid_mfa")
	}
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"x","code":"123456"}`, http.StatusTooManyRequests, "too_many_requests")

	for i := 0; i < 3; i++ {
		env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
			`{"refreshToken":"bogus"}`, http.StatusUnauthorized, "invalid_refresh")
	}
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
		`{"refreshToken":"bogus"}`, http.StatusTooManyRequests, "too_many_requests")

	// Login limiter: with limit=1 the second attempt for the same email is 429.
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"ratelimit-test@samba.test","password":"wrong"}`, http.StatusUnauthorized, "invalid_credentials")
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"ratelimit-test@samba.test","password":"wrong"}`, http.StatusTooManyRequests, "too_many_requests")
}

func TestCoverageMFAVerifySessionAndUserEdges(t *testing.T) {
	env := newTestEnv(t)

	loginResp, err := env.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email("admin-a@samba.test"),
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	if loginResp.JSON200 == nil || loginResp.JSON200.MfaToken == nil {
		t.Fatalf("login admin-a: missing mfaToken: %s", loginResp.GetBody())
	}
	mfaToken := *loginResp.JSON200.MfaToken

	code, err := auth.GenerateTOTP(seed.DefaultAdminAMFASecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateTOTP: %v", err)
	}

	// Unknown session: delete sessions, then verify with the correct code.
	sqlExec(t, env.db, `DELETE FROM sessions`)
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"`+mfaToken+`","code":"`+code+`"}`, http.StatusUnauthorized, "invalid_mfa")

	// Disabled user: verify with the correct code.
	env2 := newTestEnv(t)
	loginResp2, err := env2.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email("admin-a@samba.test"),
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	if loginResp2.JSON200 == nil || loginResp2.JSON200.MfaToken == nil {
		t.Fatalf("login admin-a: missing mfaToken: %s", loginResp2.GetBody())
	}
	mfaToken2 := *loginResp2.JSON200.MfaToken
	sqlExec(t, env2.db, `UPDATE users SET status='disabled' WHERE email='admin-a@samba.test'`)
	env2.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"`+mfaToken2+`","code":"`+code+`"}`, http.StatusUnauthorized, "invalid_mfa")

	// Admin without client membership: verify with the correct code.
	env3 := newTestEnv(t)
	loginResp3, err := env3.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email("admin-a@samba.test"),
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	if loginResp3.JSON200 == nil || loginResp3.JSON200.MfaToken == nil {
		t.Fatalf("login admin-a: missing mfaToken: %s", loginResp3.GetBody())
	}
	mfaToken3 := *loginResp3.JSON200.MfaToken
	sqlExec(t, env3.db, `DELETE FROM memberships WHERE user_id = (SELECT id FROM users WHERE email='admin-a@samba.test')`)
	env3.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"`+mfaToken3+`","code":"`+code+`"}`, http.StatusForbidden, "no_active_client")
}

func TestCoverageAdminAuthMiddlewareSessionEdges(t *testing.T) {
	env := newTestEnv(t)

	opToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	sqlExec(t, env.db, `DELETE FROM sessions`)
	env.requireRawError(t, http.MethodGet, "/v1/clients", opToken, "", http.StatusUnauthorized, "unauthorized")

	opToken2 := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	sqlExec(t, env.db, `DELETE FROM memberships WHERE user_id = (SELECT id FROM users WHERE email='operator-a@samba.test')`)
	env.requireRawError(t, http.MethodGet, "/v1/clients", opToken2, "", http.StatusUnauthorized, "client_context_invalid")
}

func TestCoverageRefreshTokenExpiryEdge(t *testing.T) {
	env := newTestEnv(t)
	_, opRefresh := loginFull(t, env, "operator-a@samba.test", seed.DefaultPassword)
	sqlExec(t, env.db, `UPDATE sessions SET refresh_expires_at = now() - interval '1 hour' WHERE user_id = (SELECT id FROM users WHERE email='operator-a@samba.test')`)
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
		fmt.Sprintf(`{"refreshToken":%q}`, opRefresh), http.StatusUnauthorized, "invalid_refresh")
}

func TestCoverageMFAVerifyRevokedSessionEdge(t *testing.T) {
	env := newTestEnv(t)
	loginResp, err := env.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email("admin-a@samba.test"),
		Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("login admin-a: %v", err)
	}
	if loginResp.JSON200 == nil || loginResp.JSON200.MfaToken == nil {
		t.Fatalf("login admin-a: missing mfaToken: %s", loginResp.GetBody())
	}
	sqlExec(t, env.db, `UPDATE sessions SET revoked_at = now() WHERE user_id = (SELECT id FROM users WHERE email='admin-a@samba.test')`)
	code, err := auth.GenerateTOTP(seed.DefaultAdminAMFASecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateTOTP: %v", err)
	}
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"`+*loginResp.JSON200.MfaToken+`","code":"`+code+`"}`, http.StatusUnauthorized, "invalid_mfa")
}
