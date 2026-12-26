//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sambamedia/samba-media/internal/commands"
	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

func (e *testEnv) loginPlain(t *testing.T, email, password string) string {
	t.Helper()
	resp, err := e.v1.LoginWithResponse(context.Background(), openapiclient.LoginRequest{
		Email: openapi_types.Email(email), Password: password,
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

func (e *testEnv) enrollDeviceWithCaps(t *testing.T, token string, clientID openapi_types.UUID, hostname string, caps openapiclient.CapabilitiesMap) (openapi_types.UUID, string, openapi_types.UUID) {
	t.Helper()
	ctx := context.Background()
	ttl := 600
	enr, err := e.v1.PostEnrollmentsWithResponse(ctx, openapiclient.CreateEnrollmentRequest{
		ClientId: clientID, TtlSeconds: &ttl,
	}, bearer(token))
	if err != nil {
		t.Fatalf("PostEnrollments: %v", err)
	}
	requireStatus(t, "POST /enrollments", enr.StatusCode(), http.StatusCreated)
	if enr.JSON201 == nil || enr.JSON201.EnrollmentCode == "" {
		t.Fatalf("enrollment response = %s", enr.GetBody())
	}
	enrolled, err := e.v1.PostDeviceEnrollWithResponse(ctx, openapiclient.EnrollRequest{
		EnrollmentCode: enr.JSON201.EnrollmentCode,
		Hostname:       hostname,
		Os:             "linux",
		Arch:           "amd64",
		AgentVersion:   "0.1.0",
		Capabilities:   &caps,
	})
	if err != nil {
		t.Fatalf("PostDeviceEnroll: %v", err)
	}
	requireStatus(t, "POST /device/enroll", enrolled.StatusCode(), http.StatusOK)
	if enrolled.JSON200 == nil || enrolled.JSON200.Token == "" || enrolled.JSON200.TenantId == nil {
		t.Fatalf("enroll response = %s", enrolled.GetBody())
	}
	return enrolled.JSON200.DeviceId, enrolled.JSON200.Token, *enrolled.JSON200.TenantId
}

func commandCaps(screenshot bool) openapiclient.CapabilitiesMap {
	return openapiclient.CapabilitiesMap{
		"screenshot": {Supported: screenshot},
		"reboot":     {Supported: true},
	}
}

func parseCommandEnvelope(t *testing.T, cmd openapiclient.Command) commands.Envelope {
	t.Helper()
	if cmd.Signature == nil || cmd.KeyId == nil || cmd.Nonce == nil || cmd.IssuedAt == nil || cmd.ExpiresAt == nil {
		t.Fatalf("command missing signature metadata: %+v", cmd)
	}
	payload := map[string]any{}
	if cmd.Payload != nil {
		payload = *cmd.Payload
	}
	return commands.Envelope{
		CommandID: uuid.UUID(cmd.Id),
		TenantID:  uuid.MustParse(seed.ClientAID),
		DeviceID:  uuid.Nil, // set by caller
		Type:      string(cmd.Type),
		Payload:   payload,
		IssuedAt:  cmd.IssuedAt.UTC(),
		ExpiresAt: cmd.ExpiresAt.UTC(),
		Nonce:     *cmd.Nonce,
	}
}

func decodeErrorCode(body []byte) string {
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &env)
	return env.Error.Code
}

func TestIntegrationSignedCommandLifecycleAuditAndIsolation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	opA := env.loginPlain(t, "operator-a@samba.test", seed.DefaultPassword)
	opB := env.loginPlain(t, "operator-b@samba.test", seed.DefaultPassword)
	clientA := mustOpenAPIUUID(t, seed.ClientAID)

	deviceID, deviceToken, tenantID := env.enrollDeviceWithCaps(t, opA, clientA, "cmd-test-01", commandCaps(true))
	if tenantID.String() != seed.ClientAID {
		t.Fatalf("enroll tenantId = %s, want %s", tenantID, seed.ClientAID)
	}
	devUUID := uuid.UUID(deviceID)

	// Heartbeat makes the device online and reports no pending commands.
	hb0, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-1", Capabilities: ptrCaps(commandCaps(true)),
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("heartbeat initial: %v", err)
	}
	requireStatus(t, "initial heartbeat", hb0.StatusCode(), http.StatusOK)

	// Invalid allowlist is rejected by the server even if a client bypasses the schema enum.
	rawReq, err := http.NewRequestWithContext(ctx, http.MethodPost, env.ts.URL+"/v1/commands",
		strings.NewReader(fmt.Sprintf(`{"type":"shell","deviceId":%q,"payload":{"cmd":"id"}}`, deviceID.String())))
	if err != nil {
		t.Fatalf("build raw create command: %v", err)
	}
	rawReq.Header.Set("Content-Type", "application/json")
	rawReq.Header.Set("Authorization", "Bearer "+opA)
	rawResp, err := env.ts.Client().Do(rawReq)
	if err != nil {
		t.Fatalf("raw create shell command: %v", err)
	}
	rawBody, _ := io.ReadAll(rawResp.Body)
	_ = rawResp.Body.Close()
	if rawResp.StatusCode != http.StatusBadRequest || decodeErrorCode(rawBody) != "validation_error" {
		t.Fatalf("shell command status=%d body=%s, want 400 validation_error", rawResp.StatusCode, rawBody)
	}

	badPayload, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeScreenshot, DeviceId: deviceID,
		Payload: &map[string]any{"shell": "id"},
	}, bearer(opA))
	if err != nil {
		t.Fatalf("CreateCommand bad payload: %v", err)
	}
	requireErrorCode(t, "create screenshot with unknown option", badPayload.StatusCode(), http.StatusBadRequest, badPayload.JSON400, "validation_error")

	// Cross-tenant operator cannot create a command for tenant A device.
	cross, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeScreenshot, DeviceId: deviceID,
	}, bearer(opB))
	if err != nil {
		t.Fatalf("CreateCommand cross tenant: %v", err)
	}
	requireStatus(t, "cross-tenant create command", cross.StatusCode(), http.StatusForbidden)
	if code := decodeErrorCode(cross.Body); code != "forbidden" {
		t.Errorf("cross-tenant error code = %q, want forbidden", code)
	}

	// Create a signed screenshot command with idempotency key.
	idem := "replay-key-1"
	created, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type:           openapiclient.CreateCommandRequestTypeScreenshot,
		DeviceId:       deviceID,
		Payload:        &map[string]any{"format": "png"},
		TtlSeconds:     intPtr(120),
		IdempotencyKey: &idem,
	}, bearer(opA))
	if err != nil {
		t.Fatalf("CreateCommand: %v", err)
	}
	requireStatus(t, "POST /commands", created.StatusCode(), http.StatusCreated)
	if created.JSON201 == nil || created.JSON201.Duplicate {
		t.Fatalf("create command response = %s", created.GetBody())
	}
	cmd := created.JSON201.Command
	if cmd.Status != openapiclient.CommandStatusQUEUED || len(cmd.Targets) != 1 {
		t.Fatalf("created command = %+v", cmd)
	}
	if cmd.Targets[0].DeviceId != deviceID || cmd.Targets[0].Status != openapiclient.CommandTargetStatusQUEUED {
		t.Errorf("created target = %+v", cmd.Targets[0])
	}
	envl := parseCommandEnvelope(t, cmd)
	envl.DeviceID = devUUID
	if err := commands.Verify(commands.DevPublicKey(), envl, *cmd.Signature); err != nil {
		t.Fatalf("server signature does not verify with dev public key: %v", err)
	}
	if *cmd.KeyId != "dev-1" || *cmd.Nonce == "" || !cmd.ExpiresAt.After(*cmd.IssuedAt) {
		t.Errorf("signature metadata = keyId=%v nonce=%v issued=%v expires=%v", cmd.KeyId, cmd.Nonce, cmd.IssuedAt, cmd.ExpiresAt)
	}

	// Replaying the same idempotency key returns the original command, not a new one.
	replay, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type:           openapiclient.CreateCommandRequestTypeScreenshot,
		DeviceId:       deviceID,
		Payload:        &map[string]any{"format": "png"},
		TtlSeconds:     intPtr(120),
		IdempotencyKey: &idem,
	}, bearer(opA))
	if err != nil {
		t.Fatalf("CreateCommand replay: %v", err)
	}
	requireStatus(t, "replay create command", replay.StatusCode(), http.StatusOK)
	if replay.JSON200 == nil || !replay.JSON200.Duplicate || replay.JSON200.Command.Id != cmd.Id {
		t.Fatalf("replay response = %s", replay.GetBody())
	}

	// Another idempotency key is a different command.
	created2, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type:           openapiclient.CreateCommandRequestTypeScreenshot,
		DeviceId:       deviceID,
		Payload:        &map[string]any{"format": "png"},
		IdempotencyKey: strPtr("replay-key-2"),
	}, bearer(opA))
	if err != nil {
		t.Fatalf("CreateCommand second: %v", err)
	}
	requireStatus(t, "create second command", created2.StatusCode(), http.StatusCreated)
	if created2.JSON201.Command.Id == cmd.Id {
		t.Fatal("different idempotency key returned same command id")
	}

	// Cross-tenant read is forbidden without leaking the command.
	crossGet, err := env.v1.GetCommandWithResponse(ctx, cmd.Id, bearer(opB))
	if err != nil {
		t.Fatalf("GetCommand cross tenant: %v", err)
	}
	requireStatus(t, "cross-tenant get command", crossGet.StatusCode(), http.StatusForbidden)
	if code := decodeErrorCode(crossGet.Body); code != "forbidden" {
		t.Errorf("cross-tenant get code = %q, want forbidden", code)
	}

	// Heartbeat dispatches queued commands in creation order with verifiable signatures.
	hb1, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-1", Capabilities: ptrCaps(commandCaps(true)),
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("heartbeat 1: %v", err)
	}
	requireStatus(t, "heartbeat dispatch", hb1.StatusCode(), http.StatusOK)
	if hb1.JSON200 == nil || hb1.JSON200.PendingCommands == nil || len(*hb1.JSON200.PendingCommands) != 2 {
		t.Fatalf("heartbeat pending = %s, want 2 commands", hb1.GetBody())
	}
	pendingList := *hb1.JSON200.PendingCommands
	if *pendingList[0].CommandId != cmd.Id || *pendingList[1].CommandId != created2.JSON201.Command.Id {
		t.Fatalf("pending order = %v, %v; want first command then second", pendingList[0].CommandId, pendingList[1].CommandId)
	}
	for _, pending := range pendingList {
		if pending.KeyId == nil || pending.Signature == nil || pending.Nonce == nil ||
			pending.TenantId == nil || pending.DeviceId == nil || pending.Type == nil || pending.IssuedAt == nil || pending.ExpiresAt == nil || pending.Payload == nil {
			t.Fatalf("pending command incomplete: %+v", pending)
		}
		verifyEnv := commands.Envelope{
			CommandID: uuid.UUID(*pending.CommandId),
			TenantID:  uuid.UUID(*pending.TenantId),
			DeviceID:  uuid.UUID(*pending.DeviceId),
			Type:      *pending.Type,
			Payload:   *pending.Payload,
			IssuedAt:  pending.IssuedAt.UTC(),
			ExpiresAt: pending.ExpiresAt.UTC(),
			Nonce:     *pending.Nonce,
		}
		if err := commands.Verify(commands.DevPublicKey(), verifyEnv, *pending.Signature); err != nil {
			t.Fatalf("pending command %s signature does not verify: %v", *pending.CommandId, err)
		}
	}

	// Immediate second heartbeat does not re-dispatch leased commands.
	hb2, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-1", Capabilities: ptrCaps(commandCaps(true)),
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("heartbeat 2: %v", err)
	}
	requireStatus(t, "heartbeat second poll", hb2.StatusCode(), http.StatusOK)
	if hb2.JSON200 == nil || hb2.JSON200.PendingCommands == nil || len(*hb2.JSON200.PendingCommands) != 0 {
		t.Fatalf("second heartbeat pending = %s, want no re-dispatch while leased", hb2.GetBody())
	}

	// Device ACKs and reports a result; duplicate ack/result are rejected with 409.
	ack, err := env.v1.PostCommandsCommandIdAckWithResponse(ctx, cmd.Id, bearer(deviceToken))
	if err != nil {
		t.Fatalf("ack: %v", err)
	}
	requireStatus(t, "POST /commands/{id}/ack", ack.StatusCode(), http.StatusOK)
	ackDup, err := env.v1.PostCommandsCommandIdAckWithResponse(ctx, cmd.Id, bearer(deviceToken))
	if err != nil {
		t.Fatalf("ack duplicate: %v", err)
	}
	requireStatus(t, "duplicate ack", ackDup.StatusCode(), http.StatusConflict)
	if code := decodeErrorCode(ackDup.Body); code != "in_progress" {
		t.Errorf("duplicate ack code = %q, want in_progress", code)
	}
	output := `{"path":"/var/lib/samba/screenshots/cmd.png","bytes":1234}`
	result, err := env.v1.PostCommandsCommandIdResultWithResponse(ctx, cmd.Id, openapiclient.CommandResult{
		Status:     openapiclient.CommandResultStatusSUCCEEDED,
		ExitCode:   intPtr(0),
		OutputText: &output,
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	requireStatus(t, "POST /commands/{id}/result", result.StatusCode(), http.StatusOK)
	resultDup, err := env.v1.PostCommandsCommandIdResultWithResponse(ctx, cmd.Id, openapiclient.CommandResult{
		Status: openapiclient.CommandResultStatusSUCCEEDED, ExitCode: intPtr(0), OutputText: &output,
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("result duplicate: %v", err)
	}
	requireStatus(t, "duplicate result", resultDup.StatusCode(), http.StatusConflict)
	if code := decodeErrorCode(resultDup.Body); code != "duplicate" {
		t.Errorf("duplicate result code = %q, want duplicate", code)
	}

	// Admin sees final status and result; the other command is still queued.
	final, err := env.v1.GetCommandWithResponse(ctx, cmd.Id, bearer(opA))
	if err != nil {
		t.Fatalf("GetCommand final: %v", err)
	}
	requireStatus(t, "GET /commands/{id}", final.StatusCode(), http.StatusOK)
	if final.JSON200 == nil || final.JSON200.Status != openapiclient.CommandStatusSUCCEEDED {
		t.Fatalf("final command = %s, want SUCCEEDED", final.GetBody())
	}
	if final.JSON200.Results == nil || len(*final.JSON200.Results) != 1 || (*final.JSON200.Results)[0].Status != openapiclient.CommandResultRecordStatusSUCCEEDED {
		t.Errorf("final results = %+v", final.JSON200.Results)
	}

	list, err := env.v1.ListCommandsWithResponse(ctx, &openapiclient.ListCommandsParams{DeviceId: &deviceID}, bearer(opA))
	if err != nil {
		t.Fatalf("ListCommands: %v", err)
	}
	requireStatus(t, "GET /commands", list.StatusCode(), http.StatusOK)
	if list.JSON200 == nil || len(list.JSON200.Commands) != 2 {
		t.Fatalf("commands list = %s, want 2 commands", list.GetBody())
	}

	for _, action := range []string{"command.created", "command.validated", "command.signed", "command.queued", "command.dispatched", "command.acked", "command.running", "command.succeeded"} {
		if n := env.countAuditRows(t, action, seed.ClientAID); n == 0 {
			t.Errorf("audit action %q has no rows", action)
		}
	}

	// Command audit endpoint returns the chronological trail for a visible command
	// and does not leak cross-tenant commands.
	auditResp, err := env.v1.GetCommandAuditWithResponse(ctx, cmd.Id, bearer(opA))
	if err != nil {
		t.Fatalf("GET /commands/{id}/audit: %v", err)
	}
	requireStatus(t, "GET /commands/{id}/audit", auditResp.StatusCode(), http.StatusOK)
	if auditResp.JSON200 == nil || len(auditResp.JSON200.Events) < 8 {
		t.Fatalf("command audit = %s, want >= 8 events", auditResp.GetBody())
	}
	actions := map[string]bool{}
	for _, ev := range auditResp.JSON200.Events {
		actions[string(ev.Action)] = true
		if ev.Id == uuid.Nil || ev.CreatedAt.IsZero() || ev.ActorType == "" {
			t.Errorf("incomplete audit event: %+v", ev)
		}
	}
	for _, want := range []string{"command.created", "command.dispatched", "command.acked", "command.running", "command.succeeded"} {
		if !actions[want] {
			t.Errorf("command audit missing action %q; events=%v", want, actions)
		}
	}
	crossAudit, err := env.v1.GetCommandAuditWithResponse(ctx, cmd.Id, bearer(opB))
	if err != nil {
		t.Fatalf("cross-tenant command audit: %v", err)
	}
	requireStatus(t, "cross-tenant GET /commands/{id}/audit", crossAudit.StatusCode(), http.StatusForbidden)
	if code := decodeErrorCode(crossAudit.Body); code != "forbidden" {
		t.Errorf("cross-tenant audit error code = %q, want forbidden", code)
	}
}

func ptrCaps(c openapiclient.CapabilitiesMap) *openapiclient.CapabilitiesMap { return &c }

func TestIntegrationCommandExpiryCancelAndConcurrentClaim(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	opA := env.loginPlain(t, "operator-a@samba.test", seed.DefaultPassword)
	clientA := mustOpenAPIUUID(t, seed.ClientAID)
	deviceID, deviceToken, _ := env.enrollDeviceWithCaps(t, opA, clientA, "cmd-test-02", commandCaps(true))

	// Expired command is not dispatched and ends EXPIRED with audit.
	expiring, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeScreenshot, DeviceId: deviceID,
		TtlSeconds: intPtr(1),
	}, bearer(opA))
	if err != nil {
		t.Fatalf("create expiring command: %v", err)
	}
	requireStatus(t, "create expiring command", expiring.StatusCode(), http.StatusCreated)
	expiringID := expiring.JSON201.Command.Id
	time.Sleep(1200 * time.Millisecond)

	hbExpired, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
		AgentVersion: "0.1.0", BootId: "boot-exp",
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("heartbeat expired: %v", err)
	}
	requireStatus(t, "heartbeat with expired command", hbExpired.StatusCode(), http.StatusOK)
	if hbExpired.JSON200.PendingCommands != nil && len(*hbExpired.JSON200.PendingCommands) != 0 {
		t.Fatalf("expired command was dispatched: %s", hbExpired.GetBody())
	}
	expiredGet, err := env.v1.GetCommandWithResponse(ctx, expiringID, bearer(opA))
	if err != nil {
		t.Fatalf("get expired command: %v", err)
	}
	requireStatus(t, "get expired command", expiredGet.StatusCode(), http.StatusOK)
	if expiredGet.JSON200.Status != openapiclient.CommandStatusEXPIRED {
		t.Errorf("expired command status = %q, want EXPIRED", expiredGet.JSON200.Status)
	}
	if env.countAuditRows(t, "command.expired", seed.ClientAID) == 0 {
		t.Error("command.expired audit missing")
	}

	// Cancelled command is not dispatched and cannot be cancelled again.
	toCancel, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeReboot, DeviceId: deviceID,
		Payload: &map[string]any{"delaySeconds": float64(0)},
	}, bearer(opA))
	if err != nil {
		t.Fatalf("create cancel command: %v", err)
	}
	requireStatus(t, "create cancel command", toCancel.StatusCode(), http.StatusCreated)
	cancelled, err := env.v1.CancelCommandWithResponse(ctx, toCancel.JSON201.Command.Id, bearer(opA))
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	requireStatus(t, "cancel command", cancelled.StatusCode(), http.StatusOK)
	if cancelled.JSON200 == nil || cancelled.JSON200.Status != openapiclient.CommandStatusCANCELLED {
		t.Fatalf("cancelled = %s", cancelled.GetBody())
	}
	cancelAgain, err := env.v1.CancelCommandWithResponse(ctx, toCancel.JSON201.Command.Id, bearer(opA))
	if err != nil {
		t.Fatalf("cancel again: %v", err)
	}
	requireStatus(t, "cancel terminal command", cancelAgain.StatusCode(), http.StatusConflict)

	// Concurrent heartbeats race for a single command: exactly one receives it.
	race, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeScreenshot, DeviceId: deviceID,
	}, bearer(opA))
	if err != nil {
		t.Fatalf("create race command: %v", err)
	}
	requireStatus(t, "create race command", race.StatusCode(), http.StatusCreated)
	raceID := race.JSON201.Command.Id

	const workers = 4
	var wg sync.WaitGroup
	results := make(chan int, workers)
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := env.v1.PostDeviceHeartbeatWithResponse(ctx, openapiclient.HeartbeatRequest{
				AgentVersion: "0.1.0", BootId: "boot-race",
			}, bearer(deviceToken))
			if err != nil {
				errs <- err
				return
			}
			if resp.JSON200 == nil || resp.JSON200.PendingCommands == nil {
				errs <- fmt.Errorf("heartbeat status %d body %s", resp.StatusCode(), resp.GetBody())
				return
			}
			count := 0
			for _, p := range *resp.JSON200.PendingCommands {
				if p.CommandId != nil && *p.CommandId == raceID {
					count++
				}
			}
			results <- count
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent heartbeat: %v", err)
	}
	total := 0
	for n := range results {
		total += n
	}
	if total != 1 {
		t.Fatalf("concurrent heartbeats received race command %d times, want exactly 1", total)
	}

	// Concurrent ACKs: only one succeeds, duplicate returns 409.
	var ackWG sync.WaitGroup
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		ackWG.Add(1)
		go func() {
			defer ackWG.Done()
			resp, err := env.v1.PostCommandsCommandIdAckWithResponse(ctx, raceID, bearer(deviceToken))
			if err != nil {
				errs <- err
				return
			}
			statuses <- resp.StatusCode()
		}()
	}
	ackWG.Wait()
	close(statuses)
	okCount, conflictCount := 0, 0
	for st := range statuses {
		switch st {
		case http.StatusOK:
			okCount++
		case http.StatusConflict:
			conflictCount++
		default:
			t.Errorf("ack status = %d, want 200 or 409", st)
		}
	}
	if okCount != 1 || conflictCount != 1 {
		t.Fatalf("concurrent ack results ok=%d conflict=%d, want 1/1", okCount, conflictCount)
	}
	finish, err := env.v1.PostCommandsCommandIdResultWithResponse(ctx, raceID, openapiclient.CommandResult{
		Status: openapiclient.CommandResultStatusFAILED, ErrorText: strPtr("no display"),
	}, bearer(deviceToken))
	if err != nil {
		t.Fatalf("finish race command: %v", err)
	}
	requireStatus(t, "result race command", finish.StatusCode(), http.StatusOK)
	final, err := env.v1.GetCommandWithResponse(ctx, raceID, bearer(opA))
	if err != nil {
		t.Fatalf("get race command: %v", err)
	}
	if final.JSON200 == nil || final.JSON200.Status != openapiclient.CommandStatusFAILED {
		t.Fatalf("race final = %s, want FAILED", final.GetBody())
	}

	// Unsupported capability rejects the command clearly.
	unsupportedDevice, _, _ := env.enrollDeviceWithCaps(t, opA, clientA, "cmd-test-03", commandCaps(false))
	unsup, err := env.v1.CreateCommandWithResponse(ctx, openapiclient.CreateCommandRequest{
		Type: openapiclient.CreateCommandRequestTypeScreenshot, DeviceId: unsupportedDevice,
	}, bearer(opA))
	if err != nil {
		t.Fatalf("create unsupported command: %v", err)
	}
	requireErrorCode(t, "screenshot on device without capability", unsup.StatusCode(), http.StatusBadRequest, unsup.JSON400, "unsupported_command")
}
