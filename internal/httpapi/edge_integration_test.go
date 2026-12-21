//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

func (e *testEnv) loginPassword(t *testing.T, email, password string) string {
	t.Helper()
	resp, err := e.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email:    openapi_types.Email(email),
		Password: password,
	})
	if err != nil {
		t.Fatalf("login %s: %v", email, err)
	}
	requireStatus(t, "login "+email, resp.StatusCode(), http.StatusOK)
	if resp.JSON200 == nil || resp.JSON200.AccessToken == nil || *resp.JSON200.AccessToken == "" {
		t.Fatalf("login %s: missing access token: %s", email, resp.GetBody())
	}
	return *resp.JSON200.AccessToken
}

func (e *testEnv) rawJSON(t *testing.T, method, path, token, body string) (int, http.Header, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, reader)
	if err != nil {
		t.Fatalf("new raw request %s %s: %v", method, path, err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		t.Fatalf("raw %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read raw response %s %s: %v", method, path, err)
	}
	return resp.StatusCode, resp.Header.Clone(), raw
}

func (e *testEnv) requireRawError(t *testing.T, method, path, token, body string, wantStatus int, wantCode string) {
	t.Helper()
	status, _, raw := e.rawJSON(t, method, path, token, body)
	if status != wantStatus {
		t.Fatalf("%s %s: status = %d, want %d (body=%s)", method, path, status, wantStatus, raw)
	}
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("%s %s: decode error envelope: %v (body=%s)", method, path, err, raw)
	}
	if env.Error.Code != wantCode {
		t.Fatalf("%s %s: error.code = %q, want %q (body=%s)", method, path, env.Error.Code, wantCode, raw)
	}
	if strings.TrimSpace(env.Error.Message) == "" {
		t.Errorf("%s %s: error.message is empty", method, path)
	}
}

func TestIntegrationAuthAndValidationEdgeCases(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	operatorToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	admin := env.loginWithMFA(t, "admin-a@samba.test", seed.DefaultPassword, seed.DefaultAdminAMFASecret)
	adminToken := admin.AccessToken
	platform := env.loginWithMFA(t, "admin@samba.test", seed.DefaultPassword, seed.DefaultAdminMFASecret)
	platformToken := platform.AccessToken

	// --- Login / MFA / refresh validation ---
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "", `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "", `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"operator-a@samba.test","password":"wrong-password"}`, http.StatusUnauthorized, "invalid_credentials")

	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "", `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "", `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/mfa/verify", "",
		`{"mfaToken":"not-a-token","code":"123456"}`, http.StatusUnauthorized, "invalid_mfa")

	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "", `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "", `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/refresh", "",
		`{"refreshToken":"not-a-refresh-token"}`, http.StatusUnauthorized, "invalid_refresh")

	// --- Context switch validation ---
	env.requireRawError(t, http.MethodPost, "/v1/auth/context", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/auth/context", platformToken,
		`{"clientId":"not-a-uuid"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/auth/context", platformToken,
		`{"clientId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")
	// Non-platform user switching to a foreign client is forbidden.
	env.requireRawError(t, http.MethodPost, "/v1/auth/context", operatorToken,
		`{"clientId":"`+seed.ClientBID+`"}`, http.StatusForbidden, "forbidden")

	// --- Path UUID validation ---
	env.requireRawError(t, http.MethodGet, "/v1/projects/not-a-uuid", adminToken, "", http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodGet, "/v1/sites/not-a-uuid", adminToken, "", http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodGet, "/v1/devices/not-a-uuid", adminToken, "", http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users/not-a-uuid/memberships", adminToken,
		`{"role":"operator"}`, http.StatusBadRequest, "validation_error")

	// --- Clients / projects / sites / devices / users / memberships / enrollments validation ---
	env.requireRawError(t, http.MethodPost, "/v1/projects", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/projects", adminToken, `{"name":"  "}`, http.StatusBadRequest, "validation_error")

	env.requireRawError(t, http.MethodPost, "/v1/sites", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/sites", adminToken, `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/sites", adminToken,
		`{"projectId":"`+seed.ProjectA1ID+`","name":"   "}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/sites", adminToken,
		`{"projectId":"`+seed.ProjectB1ID+`","name":"Cross"}`, http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/sites", adminToken,
		`{"projectId":"`+uuid.NewString()+`","name":"Unknown"}`, http.StatusNotFound, "not_found")

	env.requireRawError(t, http.MethodPost, "/v1/devices", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/devices", adminToken, `{"name":"  "}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/devices", adminToken,
		`{"name":"Cross site","siteId":"`+seed.SiteB1ID+`"}`, http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/devices", adminToken,
		`{"name":"Unknown site","siteId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/devices", adminToken,
		`{"name":"Mismatch","projectId":"`+seed.ProjectA2ID+`","siteId":"`+seed.SiteA1ID+`"}`, http.StatusBadRequest, "invalid_reference")

	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"not-an-email","password":"NewPass123!","role":"operator"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"short@samba.test","password":"short","role":"operator"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"badrole@samba.test","password":"NewPass123!","role":"wizard"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"projadmin@samba.test","password":"NewPass123!","role":"project_admin"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"siteadmin@samba.test","password":"NewPass123!","role":"site_admin"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"clientadmin@samba.test","password":"NewPass123!","role":"client_admin","projectId":"`+seed.ProjectA1ID+`"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"unknownproj@samba.test","password":"NewPass123!","role":"project_admin","projectId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"unknownsite@samba.test","password":"NewPass123!","role":"site_admin","siteId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/users", adminToken,
		`{"email":"mismatch@samba.test","password":"NewPass123!","role":"site_admin","projectId":"`+seed.ProjectA2ID+`","siteId":"`+seed.SiteA1ID+`"}`, http.StatusBadRequest, "invalid_reference")

	env.requireRawError(t, http.MethodPost, "/v1/users/"+seed.UserOperatorAID+"/memberships", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/users/"+uuid.NewString()+"/memberships", adminToken,
		`{"role":"operator"}`, http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/users/"+seed.UserOperatorAID+"/memberships", adminToken,
		`{"role":"wizard"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users/"+seed.UserOperatorAID+"/memberships", adminToken,
		`{"role":"site_admin"}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/users/"+seed.UserOperatorAID+"/memberships", adminToken,
		`{"role":"project_admin","projectId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/users/"+seed.UserOperatorAID+"/memberships", adminToken,
		`{"role":"site_admin","projectId":"`+seed.ProjectA2ID+`","siteId":"`+seed.SiteA1ID+`"}`, http.StatusBadRequest, "invalid_reference")

	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken,
		`{"clientId":"`+seed.ClientAID+`","ttlSeconds":59}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken,
		`{"clientId":"`+seed.ClientAID+`","ttlSeconds":3601}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken,
		`{"clientId":"`+seed.ClientAID+`","siteId":"`+seed.SiteB1ID+`"}`, http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken,
		`{"clientId":"`+seed.ClientAID+`","siteId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")
	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken,
		`{"clientId":"`+seed.ClientAID+`","projectId":"`+seed.ProjectA2ID+`","siteId":"`+seed.SiteA1ID+`"}`, http.StatusBadRequest, "invalid_reference")
	env.requireRawError(t, http.MethodPost, "/v1/enrollments", adminToken,
		`{"clientId":"`+seed.ClientAID+`","projectId":"`+uuid.NewString()+`"}`, http.StatusNotFound, "not_found")

	// --- Device enroll / heartbeat validation ---
	env.requireRawError(t, http.MethodPost, "/v1/device/enroll", "", `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/device/enroll", "", `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/device/enroll", "",
		`{"enrollmentCode":"ABC","hostname":"`+strings.Repeat("h", 201)+`","os":"linux","arch":"amd64","agentVersion":"0.1.0"}`,
		http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/device/enroll", "",
		`{"enrollmentCode":"DOES-NOT-EXIST","hostname":"h","os":"linux","arch":"amd64","agentVersion":"0.1.0"}`,
		http.StatusUnauthorized, "invalid_enrollment")

	// Create a real enrollment + device for authenticated heartbeat validation.
	ttl := 300
	projectA1 := mustOpenAPIUUID(t, seed.ProjectA1ID)
	siteA1 := mustOpenAPIUUID(t, seed.SiteA1ID)
	enr, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId:   mustOpenAPIUUID(t, seed.ClientAID),
		ProjectId:  &projectA1,
		SiteId:     &siteA1,
		TtlSeconds: &ttl,
	}, bearer(adminToken))
	if err != nil {
		t.Fatalf("PostEnrollments: %v", err)
	}
	requireStatus(t, "POST /enrollments", enr.StatusCode(), http.StatusCreated)
	enrolled, err := env.v1.PostDeviceEnrollWithResponse(ctx, openapiclient.EnrollRequest{
		EnrollmentCode: enr.JSON201.EnrollmentCode,
		Hostname:       "edge-kiosk",
		Os:             "linux",
		Arch:           "amd64",
		AgentVersion:   "0.1.0",
	})
	if err != nil {
		t.Fatalf("PostDeviceEnroll: %v", err)
	}
	requireStatus(t, "POST /device/enroll", enrolled.StatusCode(), http.StatusOK)
	devToken := enrolled.JSON200.Token

	env.requireRawError(t, http.MethodPost, "/v1/device/heartbeat", devToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/device/heartbeat", devToken, `{}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/device/heartbeat", devToken,
		`{"agentVersion":"0.1.0","bootId":"`+strings.Repeat("b", 129)+`"}`, http.StatusBadRequest, "validation_error")

	// --- GET /sites/{siteId} scope and cross-tenant behavior ---
	siteB1 := mustOpenAPIUUID(t, seed.SiteB1ID)
	ownSite, err := env.v1.GetSiteWithResponse(ctx, siteA1, bearer(operatorToken))
	if err != nil {
		t.Fatalf("GetSite(A1): %v", err)
	}
	requireStatus(t, "GET /sites/A1", ownSite.StatusCode(), http.StatusOK)
	if ownSite.JSON200 == nil || ownSite.JSON200.Name != "Sucursal Centro" {
		t.Fatalf("site A1 = %s", ownSite.GetBody())
	}
	crossSite, err := env.v1.GetSiteWithResponse(ctx, siteB1, bearer(operatorToken))
	if err != nil {
		t.Fatalf("GetSite(B1): %v", err)
	}
	requireErrorCode(t, "GET /sites/B1 as tenant A", crossSite.StatusCode(), http.StatusForbidden, crossSite.JSON403, "forbidden")
	missingSite, err := env.v1.GetSiteWithResponse(ctx, openapi_types.UUID(uuid.New()), bearer(operatorToken))
	if err != nil {
		t.Fatalf("GetSite(unknown): %v", err)
	}
	requireErrorCode(t, "GET /sites/unknown", missingSite.StatusCode(), http.StatusNotFound, missingSite.JSON404, "not_found")

	// Technician scoped to site A1: own site 200, sibling site A2 403.
	techToken := env.loginPassword(t, "tech-a@samba.test", seed.DefaultPassword)
	siteA2 := mustOpenAPIUUID(t, seed.SiteA2ID)
	techOwnSite, err := env.v1.GetSiteWithResponse(ctx, siteA1, bearer(techToken))
	if err != nil {
		t.Fatalf("GetSite(A1) tech: %v", err)
	}
	requireStatus(t, "GET /sites/A1 tech", techOwnSite.StatusCode(), http.StatusOK)
	techOtherSite, err := env.v1.GetSiteWithResponse(ctx, siteA2, bearer(techToken))
	if err != nil {
		t.Fatalf("GetSite(A2) tech: %v", err)
	}
	requireErrorCode(t, "GET /sites/A2 as site technician", techOtherSite.StatusCode(), http.StatusForbidden, techOtherSite.JSON403, "forbidden")

	// Technician can create an enrollment inside its site scope but not outside it.
	techEnrOK, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId: mustOpenAPIUUID(t, seed.ClientAID),
		SiteId:   &siteA1,
	}, bearer(techToken))
	if err != nil {
		t.Fatalf("PostEnrollments tech in scope: %v", err)
	}
	requireStatus(t, "POST /enrollments tech in scope", techEnrOK.StatusCode(), http.StatusCreated)
	techEnrOut, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId: mustOpenAPIUUID(t, seed.ClientAID),
		SiteId:   &siteA2,
	}, bearer(techToken))
	if err != nil {
		t.Fatalf("PostEnrollments tech out of scope: %v", err)
	}
	requireErrorCode(t, "POST /enrollments tech out of scope", techEnrOut.StatusCode(), http.StatusForbidden, techEnrOut.JSON403, "forbidden")

	// Logout revokes the session: a second logout with the same token is 401.
	lo, err := env.v1.LogoutWithResponse(ctx, bearer(operatorToken))
	if err != nil {
		t.Fatalf("Logout: %v", err)
	}
	requireStatus(t, "POST /auth/logout", lo.StatusCode(), http.StatusNoContent)
	lo2, err := env.v1.LogoutWithResponse(ctx, bearer(operatorToken))
	if err != nil {
		t.Fatalf("Logout(second): %v", err)
	}
	requireErrorCode(t, "POST /auth/logout second", lo2.StatusCode(), http.StatusUnauthorized, lo2.JSON401, "unauthorized")
}

func TestIntegrationAdditionalAuthAndScopeBranches(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	admin := env.loginWithMFA(t, "admin-a@samba.test", seed.DefaultPassword, seed.DefaultAdminAMFASecret)
	adminToken := admin.AccessToken
	platform := env.loginWithMFA(t, "admin@samba.test", seed.DefaultPassword, seed.DefaultAdminMFASecret)
	platformToken := platform.AccessToken
	operatorToken := env.loginPassword(t, "operator-a@samba.test", seed.DefaultPassword)
	techToken := env.loginPassword(t, "tech-a@samba.test", seed.DefaultPassword)

	// Unauthenticated logout.
	env.requireRawError(t, http.MethodPost, "/v1/auth/logout", "", "", http.StatusUnauthorized, "unauthorized")

	// Platform admin creates a client: validation branches.
	env.requireRawError(t, http.MethodPost, "/v1/clients", platformToken, `{`, http.StatusBadRequest, "invalid_json")
	env.requireRawError(t, http.MethodPost, "/v1/clients", platformToken, `{"name":"   "}`, http.StatusBadRequest, "validation_error")

	// Missing permission on tenant endpoints.
	env.requireRawError(t, http.MethodGet, "/v1/users", operatorToken, "", http.StatusForbidden, "forbidden")
	env.requireRawError(t, http.MethodPost, "/v1/projects", techToken, `{"name":"No"}`, http.StatusForbidden, "forbidden")

	// Technician lists only its scoped site.
	sites, err := env.v1.ListSitesWithResponse(ctx, bearer(techToken))
	if err != nil {
		t.Fatalf("ListSites tech: %v", err)
	}
	requireStatus(t, "GET /sites tech", sites.StatusCode(), http.StatusOK)
	if sites.JSON200 == nil || len(sites.JSON200.Sites) != 1 || sites.JSON200.Sites[0].Id.String() != seed.SiteA1ID {
		t.Fatalf("tech sites = %s, want only site A1", sites.GetBody())
	}

	// Device outside technician site scope: operator can read, technician gets 403.
	siteA2 := mustOpenAPIUUID(t, seed.SiteA2ID)
	createdDevice, err := env.v1.CreateDeviceWithResponse(ctx, openapiclient.CreateDeviceRequest{
		Name: "Pantalla Sucursal Norte", SiteId: &siteA2,
	}, bearer(adminToken))
	if err != nil {
		t.Fatalf("CreateDevice(A2): %v", err)
	}
	requireStatus(t, "POST /devices A2", createdDevice.StatusCode(), http.StatusCreated)
	deviceA2 := createdDevice.JSON201.Id

	opDevice, err := env.v1.GetDeviceWithResponse(ctx, deviceA2, bearer(operatorToken))
	if err != nil {
		t.Fatalf("GetDevice(A2) operator: %v", err)
	}
	requireStatus(t, "GET /devices/A2 operator", opDevice.StatusCode(), http.StatusOK)
	techDevice, err := env.v1.GetDeviceWithResponse(ctx, deviceA2, bearer(techToken))
	if err != nil {
		t.Fatalf("GetDevice(A2) tech: %v", err)
	}
	requireErrorCode(t, "GET /devices/A2 tech", techDevice.StatusCode(), http.StatusForbidden, techDevice.JSON403, "forbidden")

	// Operator (client-wide) can create enrollments.
	enr, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId: mustOpenAPIUUID(t, seed.ClientAID),
		SiteId:   &siteA2,
	}, bearer(operatorToken))
	if err != nil {
		t.Fatalf("PostEnrollments operator: %v", err)
	}
	requireStatus(t, "POST /enrollments operator", enr.StatusCode(), http.StatusCreated)

	// A client_admin without MFA is blocked from logging in.
	createdAdmin, err := env.v1.CreateUserWithResponse(ctx, openapiclient.CreateUserRequest{
		Email:       "admin-sin-mfa@samba.test",
		DisplayName: strPtr("Admin sin MFA"),
		Password:    "NewPass123!",
		Role:        openapiclient.CreateUserRequestRoleClientAdmin,
	}, bearer(adminToken))
	if err != nil {
		t.Fatalf("CreateUser client_admin: %v", err)
	}
	requireStatus(t, "POST /users client_admin", createdAdmin.StatusCode(), http.StatusCreated)
	env.requireRawError(t, http.MethodPost, "/v1/auth/login", "",
		`{"email":"admin-sin-mfa@samba.test","password":"NewPass123!"}`, http.StatusForbidden, "mfa_setup_required")

	// Non-platform client_admin switching to its own client is allowed.
	sw, err := env.v1.SwitchContextWithResponse(ctx, openapiclient.ContextSwitchRequest{
		ClientId: mustOpenAPIUUID(t, seed.ClientAID),
	}, bearer(adminToken))
	if err != nil {
		t.Fatalf("SwitchContext(A) client_admin: %v", err)
	}
	requireStatus(t, "POST /auth/context A client_admin", sw.StatusCode(), http.StatusOK)
	if sw.JSON200 == nil || sw.JSON200.Role != "client_admin" {
		t.Fatalf("client_admin switch = %s", sw.GetBody())
	}
	swMe, err := env.v1.GetMeWithResponse(ctx, bearer(sw.JSON200.AccessToken))
	if err != nil {
		t.Fatalf("GetMe after client_admin switch: %v", err)
	}
	requireStatus(t, "GET /auth/me after switch", swMe.StatusCode(), http.StatusOK)

	// Platform admin switches to B and refreshes: context survives rotation.
	clientB := mustOpenAPIUUID(t, seed.ClientBID)
	swB, err := env.v1.SwitchContextWithResponse(ctx, openapiclient.ContextSwitchRequest{ClientId: clientB}, bearer(platformToken))
	if err != nil {
		t.Fatalf("SwitchContext(B) platform: %v", err)
	}
	requireStatus(t, "POST /auth/context B platform", swB.StatusCode(), http.StatusOK)
	ref, err := env.v1.RefreshSessionWithResponse(ctx, openapiclient.RefreshRequest{RefreshToken: platform.RefreshToken})
	if err != nil {
		t.Fatalf("RefreshSession platform after switch: %v", err)
	}
	requireStatus(t, "POST /auth/refresh platform", ref.StatusCode(), http.StatusOK)
	if ref.JSON200 == nil || ref.JSON200.AccessToken == "" || ref.JSON200.RefreshToken == "" {
		t.Fatalf("platform refresh = %s", ref.GetBody())
	}
	refMe, err := env.v1.GetMeWithResponse(ctx, bearer(ref.JSON200.AccessToken))
	if err != nil {
		t.Fatalf("GetMe after platform refresh: %v", err)
	}
	requireStatus(t, "GET /auth/me after platform refresh", refMe.StatusCode(), http.StatusOK)
	if refMe.JSON200 == nil || refMe.JSON200.ActiveClientId == nil || refMe.JSON200.ActiveClientId.String() != seed.ClientBID {
		t.Fatalf("platform activeClientId after refresh = %s, want tenant B", refMe.GetBody())
	}
	// Old pre-refresh platform token still works (same session context) until logout.
	lo, err := env.v1.LogoutWithResponse(ctx, bearer(ref.JSON200.AccessToken))
	if err != nil {
		t.Fatalf("Logout platform: %v", err)
	}
	requireStatus(t, "POST /auth/logout platform", lo.StatusCode(), http.StatusNoContent)
}
