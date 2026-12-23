//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

func TestIntegrationDeviceTokenRotationAndRevocation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	opA := env.loginPlain(t, "operator-a@samba.test", seed.DefaultPassword)
	adminA := env.loginWithMFA(t, "admin-a@samba.test", seed.DefaultPassword, seed.DefaultAdminAMFASecret)
	clientA := mustOpenAPIUUID(t, seed.ClientAID)

	deviceID, oldToken, _ := env.enrollDeviceWithCaps(t, opA, clientA, "token-rotate-01", commandCaps(true))
	heartbeat := func(token string) int {
		t.Helper()
		resp, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
			AgentVersion: "0.1.0",
			BootId:       "boot-token",
			Capabilities: ptrCaps(commandCaps(true)),
		}, bearer(token))
		if err != nil {
			t.Fatalf("PostDeviceHeartbeat: %v", err)
		}
		return resp.StatusCode()
	}
	if code := heartbeat(oldToken); code != http.StatusOK {
		t.Fatalf("heartbeat with original token = %d, want 200", code)
	}

	// Operator lacks devices:write.
	opRotate, err := env.v1.RotateDeviceTokenWithResponse(ctx, deviceID, openapiclient.RotateDeviceTokenRequest{}, bearer(opA))
	if err != nil {
		t.Fatalf("RotateDeviceToken as operator: %v", err)
	}
	requireErrorCode(t, "rotate as operator", opRotate.StatusCode(), http.StatusForbidden, opRotate.JSON403, "forbidden")

	// TTL bounds are validated server-side even if a client bypasses the schema.
	env.requireRawError(t, http.MethodPost, "/v1/devices/"+deviceID.String()+"/tokens/rotate", adminA.AccessToken,
		`{"ttlSeconds":299}`, http.StatusBadRequest, "validation_error")
	env.requireRawError(t, http.MethodPost, "/v1/devices/"+deviceID.String()+"/tokens/rotate", adminA.AccessToken,
		`{`, http.StatusBadRequest, "invalid_json")

	// Missing device returns 404.
	missingID := openapi_types.UUID(uuid.New())
	missing, err := env.v1.RotateDeviceTokenWithResponse(ctx, missingID, openapiclient.RotateDeviceTokenRequest{}, bearer(adminA.AccessToken))
	if err != nil {
		t.Fatalf("RotateDeviceToken missing: %v", err)
	}
	requireErrorCode(t, "rotate missing device", missing.StatusCode(), http.StatusNotFound, missing.JSON404, "not_found")

	// Cross-tenant device returns audited 403.
	platform := env.loginWithMFA(t, "admin@samba.test", seed.DefaultPassword, seed.DefaultAdminMFASecret)
	status, _, raw := env.rawJSON(t, http.MethodPost, "/v1/auth/context", platform.AccessToken,
		`{"clientId":"`+seed.ClientBID+`"}`)
	requireStatus(t, "platform context switch to client B", status, http.StatusOK)
	var switched struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.Unmarshal(raw, &switched); err != nil || switched.AccessToken == "" {
		t.Fatalf("context switch response = %s (%v)", raw, err)
	}
	cross, err := env.v1.RotateDeviceTokenWithResponse(ctx, deviceID, openapiclient.RotateDeviceTokenRequest{}, bearer(switched.AccessToken))
	if err != nil {
		t.Fatalf("RotateDeviceToken cross tenant: %v", err)
	}
	requireErrorCode(t, "rotate cross tenant", cross.StatusCode(), http.StatusForbidden, cross.JSON403, "forbidden")
	if n := env.countAuditRows(t, "authz.denied", seed.ClientBID); n == 0 {
		t.Fatal("cross-tenant rotate was not audited as authz.denied")
	}

	// Rotate with TTL: old token stops working, new token works.
	ttl := 600
	rotated, err := env.v1.RotateDeviceTokenWithResponse(ctx, deviceID, openapiclient.RotateDeviceTokenRequest{TtlSeconds: &ttl}, bearer(adminA.AccessToken))
	if err != nil {
		t.Fatalf("RotateDeviceToken: %v", err)
	}
	requireStatus(t, "rotate device token", rotated.StatusCode(), http.StatusOK)
	if rotated.JSON200 == nil {
		t.Fatalf("rotate response empty: %s", rotated.GetBody())
	}
	rotation := rotated.JSON200
	if rotation.DeviceId != deviceID || rotation.TokenId.String() == uuid.Nil.String() {
		t.Errorf("unexpected rotation ids: %+v", rotation)
	}
	if rotation.Token == "" || rotation.Token == oldToken || len(rotation.Token) < 32 {
		t.Errorf("unexpected rotated token length=%d", len(rotation.Token))
	}
	if rotation.ExpiresAt == nil || !rotation.ExpiresAt.After(rotation.CreatedAt) {
		t.Errorf("expected expiresAt after createdAt, got created=%v expires=%v", rotation.CreatedAt, rotation.ExpiresAt)
	}
	if code := heartbeat(oldToken); code != http.StatusUnauthorized {
		t.Fatalf("heartbeat with rotated-out token = %d, want 401", code)
	}
	if code := heartbeat(rotation.Token); code != http.StatusOK {
		t.Fatalf("heartbeat with rotated token = %d, want 200", code)
	}
	if n := env.countAuditRows(t, "device.token.rotate", seed.ClientAID); n == 0 {
		t.Fatal("device.token.rotate was not audited")
	}

	// Revoke invalidates the rotated token.
	revoked, err := env.v1.RevokeDeviceTokensWithResponse(ctx, deviceID, bearer(adminA.AccessToken))
	if err != nil {
		t.Fatalf("RevokeDeviceTokens: %v", err)
	}
	requireStatus(t, "revoke device tokens", revoked.StatusCode(), http.StatusOK)
	if revoked.JSON200 == nil || revoked.JSON200.DeviceId != deviceID || revoked.JSON200.RevokedCount != 1 {
		t.Fatalf("revoke response = %s", revoked.GetBody())
	}
	if code := heartbeat(rotation.Token); code != http.StatusUnauthorized {
		t.Fatalf("heartbeat after revoke = %d, want 401", code)
	}
	again, err := env.v1.RevokeDeviceTokensWithResponse(ctx, deviceID, bearer(adminA.AccessToken))
	if err != nil {
		t.Fatalf("RevokeDeviceTokens again: %v", err)
	}
	requireStatus(t, "revoke again", again.StatusCode(), http.StatusOK)
	if again.JSON200 == nil || again.JSON200.RevokedCount != 0 {
		t.Fatalf("second revoke response = %s", again.GetBody())
	}
	if n := env.countAuditRows(t, "device.token.revoke", seed.ClientAID); n < 2 {
		t.Fatalf("device.token.revoke audit rows = %d, want >= 2", n)
	}
	missingRevoke, err := env.v1.RevokeDeviceTokensWithResponse(ctx, missingID, bearer(adminA.AccessToken))
	if err != nil {
		t.Fatalf("RevokeDeviceTokens missing: %v", err)
	}
	requireErrorCode(t, "revoke missing device", missingRevoke.StatusCode(), http.StatusNotFound, missingRevoke.JSON404, "not_found")
}
