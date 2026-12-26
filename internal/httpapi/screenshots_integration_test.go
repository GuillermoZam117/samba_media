//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

func testPNG() []byte {
	return append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("fake-png-payload-for-tests")...)
}

func TestIntegrationScreenshotUploadDownloadScopeAndAudit(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	opA := env.loginPlain(t, "operator-a@samba.test", seed.DefaultPassword)
	opB := env.loginPlain(t, "operator-b@samba.test", seed.DefaultPassword)
	clientA := mustOpenAPIUUID(t, seed.ClientAID)

	deviceID, deviceToken, _ := env.enrollDeviceWithCaps(t, opA, clientA, "shot-test-01", commandCaps(true))
	hb, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-shot", Capabilities: ptrCaps(commandCaps(true)),
	}, bearer(deviceToken))
	if err != nil || hb.StatusCode() != http.StatusOK {
		t.Fatalf("initial heartbeat = %v, %v", hb, err)
	}

	// Create a signed screenshot command and dispatch/ack it.
	created, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeScreenshot, DeviceId: deviceID,
	}, bearer(opA))
	if err != nil {
		t.Fatalf("CreateCommand: %v", err)
	}
	requireStatus(t, "create screenshot command", created.StatusCode(), http.StatusCreated)
	commandID := created.JSON201.Command.Id

	hb, err = env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-shot", Capabilities: ptrCaps(commandCaps(true)),
	}, bearer(deviceToken))
	if err != nil || hb.StatusCode() != http.StatusOK {
		t.Fatalf("dispatch heartbeat = %v, %v", hb, err)
	}
	ack, err := env.v1.PostCommandsCommandIdAckWithResponse(ctx, commandID, bearer(deviceToken))
	if err != nil {
		t.Fatalf("ack: %v", err)
	}
	requireStatus(t, "ack screenshot command", ack.StatusCode(), http.StatusOK)

	png := testPNG()
	sum := sha256.Sum256(png)
	digest := hex.EncodeToString(sum[:])
	params := &openapiclient.UploadScreenshotParams{CommandId: &commandID}
	upload, err := env.v1.UploadScreenshotWithBodyWithResponse(ctx, params, "image/png", bytes.NewReader(png), bearer(deviceToken))
	if err != nil {
		t.Fatalf("UploadScreenshot: %v", err)
	}
	requireStatus(t, "POST /screenshots", upload.StatusCode(), http.StatusCreated)
	if upload.JSON201 == nil || upload.JSON201.ScreenshotId == nil || upload.JSON201.Sha256 == nil ||
		upload.JSON201.Url == nil || upload.JSON201.Bytes == nil {
		t.Fatalf("upload response = %s", upload.GetBody())
	}
	screenshotID := *upload.JSON201.ScreenshotId
	if *upload.JSON201.Sha256 != digest || *upload.JSON201.Bytes != len(png) {
		t.Errorf("upload digest/bytes = %s/%d, want %s/%d", *upload.JSON201.Sha256, *upload.JSON201.Bytes, digest, len(png))
	}
	if wantURL := "/v1/screenshots/" + screenshotID.String(); *upload.JSON201.Url != wantURL {
		t.Errorf("upload url = %q, want %q", *upload.JSON201.Url, wantURL)
	}

	// Upload without commandId is allowed and still audited.
	uploadNoCmd, err := env.v1.UploadScreenshotWithBodyWithResponse(ctx, nil, "image/png", bytes.NewReader(png), bearer(deviceToken))
	if err != nil {
		t.Fatalf("UploadScreenshot without command: %v", err)
	}
	requireStatus(t, "POST /screenshots without commandId", uploadNoCmd.StatusCode(), http.StatusCreated)
	if uploadNoCmd.JSON201 == nil || uploadNoCmd.JSON201.ScreenshotId == nil {
		t.Fatalf("upload without command response = %s", uploadNoCmd.GetBody())
	}

	// Operator can download the PNG in its tenant; bytes and headers match.
	download, err := env.v1.GetScreenshotWithResponse(ctx, screenshotID, bearer(opA))
	if err != nil {
		t.Fatalf("GetScreenshot: %v", err)
	}
	requireStatus(t, "GET /screenshots/{id}", download.StatusCode(), http.StatusOK)
	if !bytes.Equal(download.Body, png) {
		t.Errorf("downloaded screenshot differs from uploaded PNG (got %d bytes, want %d)", len(download.Body), len(png))
	}
	if ct := download.HTTPResponse.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/png") {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}
	if got := download.HTTPResponse.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if n := env.countAuditRows(t, "screenshot.upload", seed.ClientAID); n < 2 {
		t.Errorf("screenshot.upload audit rows = %d, want >= 2", n)
	}
	env.requireRawError(t, http.MethodGet, "/v1/screenshots/not-a-uuid", opA, "", http.StatusBadRequest, "validation_error")

	// Cross-tenant access is 403 and audited; missing resource is 404.
	cross, err := env.v1.GetScreenshotWithResponse(ctx, screenshotID, bearer(opB))
	if err != nil {
		t.Fatalf("cross-tenant GetScreenshot: %v", err)
	}
	requireErrorCode(t, "cross-tenant GET /screenshots/{id}", cross.StatusCode(), http.StatusForbidden, cross.JSON403, "forbidden")
	if n := env.countAuditRows(t, "authz.denied", seed.ClientBID); n == 0 {
		t.Error("cross-tenant screenshot access was not audited as authz.denied")
	}

	// Site-scoped technician cannot read a screenshot from a client-level device.
	techA := env.loginPlain(t, "tech-a@samba.test", seed.DefaultPassword)
	scopedDenied, err := env.v1.GetScreenshotWithResponse(ctx, screenshotID, bearer(techA))
	if err != nil {
		t.Fatalf("site-scoped GetScreenshot: %v", err)
	}
	requireErrorCode(t, "site-scoped GET /screenshots/{id}", scopedDenied.StatusCode(), http.StatusForbidden, scopedDenied.JSON403, "forbidden")
	if n := env.countAuditRows(t, "authz.denied", seed.ClientAID); n == 0 {
		t.Error("scope-denied screenshot access was not audited as authz.denied")
	}

	// A device enrolled into the technician's project/site resolves project/site on download.
	projectA1 := mustOpenAPIUUID(t, seed.ProjectA1ID)
	siteA1 := mustOpenAPIUUID(t, seed.SiteA1ID)
	ttl := 600
	enr, err := env.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId: clientA, ProjectId: &projectA1, SiteId: &siteA1, TtlSeconds: &ttl,
	}, bearer(opA))
	if err != nil {
		t.Fatalf("PostEnrollments scoped: %v", err)
	}
	requireStatus(t, "POST /enrollments scoped", enr.StatusCode(), http.StatusCreated)
	if enr.JSON201 == nil || enr.JSON201.EnrollmentCode == "" {
		t.Fatalf("scoped enrollment response = %s", enr.GetBody())
	}
	caps := commandCaps(true)
	scopedEnrolled, err := env.v1.PostDeviceEnrollWithResponse(ctx, openapiclient.EnrollRequest{
		EnrollmentCode: enr.JSON201.EnrollmentCode,
		Hostname:       "shot-scoped-01",
		Os:             "linux",
		Arch:           "amd64",
		AgentVersion:   "0.1.0",
		Capabilities:   &caps,
	})
	if err != nil {
		t.Fatalf("PostDeviceEnroll scoped: %v", err)
	}
	requireStatus(t, "POST /device/enroll scoped", scopedEnrolled.StatusCode(), http.StatusOK)
	if scopedEnrolled.JSON200 == nil {
		t.Fatalf("scoped enroll response = %s", scopedEnrolled.GetBody())
	}
	scopedUpload, err := env.v1.UploadScreenshotWithBodyWithResponse(ctx, nil, "image/png",
		bytes.NewReader(png), bearer(scopedEnrolled.JSON200.Token))
	if err != nil {
		t.Fatalf("UploadScreenshot scoped device: %v", err)
	}
	requireStatus(t, "POST /screenshots scoped device", scopedUpload.StatusCode(), http.StatusCreated)
	if scopedUpload.JSON201 == nil || scopedUpload.JSON201.ScreenshotId == nil {
		t.Fatalf("scoped upload response = %s", scopedUpload.GetBody())
	}
	scopedDownload, err := env.v1.GetScreenshotWithResponse(ctx, *scopedUpload.JSON201.ScreenshotId, bearer(techA))
	if err != nil {
		t.Fatalf("GetScreenshot scoped device: %v", err)
	}
	requireStatus(t, "GET /screenshots/{id} scoped device", scopedDownload.StatusCode(), http.StatusOK)
	if !bytes.Equal(scopedDownload.Body, png) {
		t.Errorf("scoped screenshot download differs from uploaded PNG")
	}

	missingID := openapi_types.UUID(uuid.New())
	missing, err := env.v1.GetScreenshotWithResponse(ctx, missingID, bearer(opA))
	if err != nil {
		t.Fatalf("missing GetScreenshot: %v", err)
	}
	requireErrorCode(t, "missing GET /screenshots/{id}", missing.StatusCode(), http.StatusNotFound, missing.JSON404, "not_found")
	// Validation errors: content type, command id, empty/invalid bodies.
	rawUpload := func(path, contentType, token string, body []byte) (int, []byte) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, env.ts.URL+path, bytes.NewReader(body))
		if err != nil {
			t.Fatalf("build raw upload: %v", err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := env.ts.Client().Do(req)
		if err != nil {
			t.Fatalf("raw upload %s: %v", path, err)
		}
		respBody, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode, respBody
	}
	if status, body := rawUpload("/v1/screenshots", "application/json", deviceToken, []byte(`{}`)); status != http.StatusBadRequest || decodeErrorCode(body) != "validation_error" {
		t.Fatalf("wrong content-type status=%d body=%s, want 400 validation_error", status, body)
	}
	if status, body := rawUpload("/v1/screenshots?commandId=not-a-uuid", "image/png", deviceToken, png); status != http.StatusBadRequest || decodeErrorCode(body) != "validation_error" {
		t.Fatalf("invalid commandId status=%d body=%s, want 400 validation_error", status, body)
	}
	if status, body := rawUpload("/v1/screenshots", "image/png", deviceToken, nil); status != http.StatusBadRequest || decodeErrorCode(body) != "validation_error" {
		t.Fatalf("empty body status=%d body=%s, want 400 validation_error", status, body)
	}
	if status, body := rawUpload("/v1/screenshots?commandId="+commandID.String(), "image/png", deviceToken, []byte("not-a-png")); status != http.StatusBadRequest || decodeErrorCode(body) != "validation_error" {
		t.Fatalf("non-png upload status=%d body=%s, want 400 validation_error", status, body)
	}

	// Unknown or foreign command is 404; a reboot command is 400 invalid_reference.
	unknownCmd := openapi_types.UUID(uuid.New())
	unknownParams := &openapiclient.UploadScreenshotParams{CommandId: &unknownCmd}
	unknownUpload, err := env.v1.UploadScreenshotWithBodyWithResponse(ctx, unknownParams, "image/png", bytes.NewReader(png), bearer(deviceToken))
	if err != nil {
		t.Fatalf("UploadScreenshot unknown command: %v", err)
	}
	requireErrorCode(t, "upload for unknown command", unknownUpload.StatusCode(), http.StatusNotFound, unknownUpload.JSON404, "not_found")

	rebootCmd, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeReboot, DeviceId: deviceID,
	}, bearer(opA))
	if err != nil || rebootCmd.StatusCode() != http.StatusCreated {
		t.Fatalf("create reboot command = %v, %v", rebootCmd, err)
	}
	rebootID := rebootCmd.JSON201.Command.Id
	rebootParams := &openapiclient.UploadScreenshotParams{CommandId: &rebootID}
	rebootUpload, err := env.v1.UploadScreenshotWithBodyWithResponse(ctx, rebootParams, "image/png", bytes.NewReader(png), bearer(deviceToken))
	if err != nil {
		t.Fatalf("UploadScreenshot reboot command: %v", err)
	}
	requireErrorCode(t, "upload for reboot command", rebootUpload.StatusCode(), http.StatusBadRequest, rebootUpload.JSON400, "invalid_reference")

	// Device reports the result referencing the stored screenshot; command detail exposes it.
	output := `{"screenshotId":"` + screenshotID.String() + `","url":"/v1/screenshots/` + screenshotID.String() + `"}`
	result, err := env.v1.PostCommandsCommandIdResultWithResponse(ctx, commandID, openapiclient.CommandResult{
		Status: openapiclient.CommandResultStatusSUCCEEDED, ExitCode: intPtr(0), OutputText: &output,
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("report screenshot result: %v", err)
	}
	requireStatus(t, "report screenshot result", result.StatusCode(), http.StatusOK)
	final, err := env.v1.GetCommandWithResponse(ctx, commandID, bearer(opA))
	if err != nil {
		t.Fatalf("GetCommand after screenshot: %v", err)
	}
	requireStatus(t, "GET command with screenshot result", final.StatusCode(), http.StatusOK)
	if final.JSON200 == nil || final.JSON200.Status != openapiclient.CommandStatusSUCCEEDED ||
		final.JSON200.Results == nil || len(*final.JSON200.Results) != 1 ||
		!strings.Contains(*(*final.JSON200.Results)[0].OutputText, screenshotID.String()) {
		t.Fatalf("command after screenshot = %s", final.GetBody())
	}

	// Oversize upload returns 413.
	oversize := make([]byte, (25<<20)+1)
	copy(oversize, png)
	if status, body := rawUpload("/v1/screenshots", "image/png", deviceToken, oversize); status != http.StatusRequestEntityTooLarge || decodeErrorCode(body) != "payload_too_large" {
		t.Fatalf("oversize upload status=%d body=%s, want 413 payload_too_large", status, body)
	}

	// Unauthenticated upload/download are rejected.
	if status, body := rawUpload("/v1/screenshots", "image/png", "", png); status != http.StatusUnauthorized || decodeErrorCode(body) != "unauthorized" {
		t.Fatalf("no-auth upload status=%d body=%s, want 401 unauthorized", status, body)
	}
	noAuthGet, err := http.NewRequestWithContext(ctx, http.MethodGet, env.ts.URL+"/v1/screenshots/"+screenshotID.String(), nil)
	if err != nil {
		t.Fatalf("build no-auth get: %v", err)
	}
	noAuthGetResp, err := env.ts.Client().Do(noAuthGet)
	if err != nil {
		t.Fatalf("no-auth get: %v", err)
	}
	noAuthGetBody, _ := io.ReadAll(noAuthGetResp.Body)
	_ = noAuthGetResp.Body.Close()
	if noAuthGetResp.StatusCode != http.StatusUnauthorized || decodeErrorCode(noAuthGetBody) != "unauthorized" {
		t.Fatalf("no-auth get status=%d body=%s, want 401 unauthorized", noAuthGetResp.StatusCode, noAuthGetBody)
	}
}
