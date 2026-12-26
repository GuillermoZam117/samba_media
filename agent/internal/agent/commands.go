package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/commands"
)

const (
	recordStateRunning   = "RUNNING"
	recordStatePreReboot = "PRE_REBOOT"
)

// processPendingCommands handles commands sequentially so effects are ordered
// and a failure on one command never blocks the others.
func (a *Agent) processPendingCommands(ctx context.Context, state *State, pending []PendingCommand) {
	for _, cmd := range pending {
		if ctx.Err() != nil {
			return
		}
		a.processPendingCommand(ctx, state, cmd)
	}
}

func (a *Agent) processPendingCommand(ctx context.Context, state *State, cmd PendingCommand) {
	env, hash, err := a.verifyCommand(state, cmd)
	if err != nil {
		reason := err.Error()
		a.journal("command_rejected", map[string]any{
			"commandId": cmd.CommandID, "type": cmd.Type, "reason": reason,
		})
		a.logger.Warn("rejected pending command", "command_id", cmd.CommandID, "type", cmd.Type, "reason", reason)
		a.reportRejected(ctx, state, cmd, reason)
		return
	}

	cmd.Payload = env.Payload
	now := a.now().UTC()
	records, err := a.store.LoadCommandRecords()
	if err != nil {
		a.journal("command_record_error", map[string]any{"commandId": cmd.CommandID, "error": err.Error()})
		return
	}
	if rec, exists := records[cmd.CommandID]; exists {
		if rec.Hash != "" && rec.Hash != hash {
			reason := "command hash mismatch for already seen command id"
			a.journal("command_rejected", map[string]any{"commandId": cmd.CommandID, "reason": reason})
			a.reportRejected(ctx, state, cmd, reason)
			return
		}
		// A reboot command persisted as PRE_REBOOT before execution must never
		// run again after the machine restarts; reconcile it instead.
		if rec.State == recordStatePreReboot && cmd.Type == commands.TypeReboot {
			reconcile := CommandResult{
				Status:     "SUCCEEDED",
				OutputText: `{"reconciled":true,"note":"reboot already scheduled before restart"}`,
				ErrorText:  "",
			}
			started, finished := now, now
			reconcile.StartedAt = &started
			reconcile.FinishedAt = &finished
			zero := 0
			reconcile.ExitCode = &zero
			a.finishCommand(ctx, state, cmd.CommandID, hash, reconcile)
			return
		}
		if rec.Result != nil {
			// The result was computed locally but may not have reached the
			// server before a crash or network failure; resend it without
			// executing the command again.
			if err := a.sendResult(ctx, state, cmd.CommandID, *rec.Result); err != nil {
				a.journal("command_result_error", map[string]any{"commandId": cmd.CommandID, "error": err.Error()})
			}
			return
		}
	}

	if !now.Before(env.ExpiresAt) {
		result := CommandResult{
			Status:    "EXPIRED",
			ErrorText: "command expired before execution",
		}
		started, finished := now, now
		result.StartedAt = &started
		result.FinishedAt = &finished
		a.finishCommand(ctx, state, cmd.CommandID, hash, result)
		return
	}

	if err := a.client.AckCommand(ctx, state.Token, cmd.CommandID); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			a.journal("command_skipped", map[string]any{
				"commandId": cmd.CommandID, "code": apiErr.Code,
			})
			return
		}
		a.journal("command_ack_error", map[string]any{"commandId": cmd.CommandID, "error": err.Error()})
		return
	}

	// Persist before execution. Reboot is marked PRE_REBOOT so a crash or power
	// loss can never result in a second reboot attempt for the same command.
	recordState := recordStateRunning
	if cmd.Type == commands.TypeReboot {
		recordState = recordStatePreReboot
	}
	if err := a.store.SaveCommandRecord(CommandRecord{
		CommandID: cmd.CommandID, Hash: hash, State: recordState,
		UpdatedAt: a.now().UTC(), BootID: a.bootID,
	}); err != nil {
		a.journal("command_record_error", map[string]any{"commandId": cmd.CommandID, "error": err.Error()})
		return
	}
	a.journal("command_started", map[string]any{
		"commandId": cmd.CommandID, "type": cmd.Type, "state": recordState,
	})
	a.logger.Info("executing command", "command_id", cmd.CommandID, "type", cmd.Type)

	result := a.executor.Execute(ctx, cmd)
	if cmd.Type == commands.TypeScreenshot && result.Status == "SUCCEEDED" {
		result = a.uploadScreenshot(ctx, state, cmd.CommandID, result)
	}
	a.finishCommand(ctx, state, cmd.CommandID, hash, result)
}

// uploadScreenshot uploads the PNG capture produced by the executor and
// enriches the result metadata with the server-side reference. A failed upload
// turns the command into a clear terminal FAILED result.
func (a *Agent) uploadScreenshot(ctx context.Context, state *State, commandID string, result CommandResult) CommandResult {
	var meta screenshotMetadata
	if err := json.Unmarshal([]byte(result.OutputText), &meta); err != nil {
		return screenshotFailure(a.now(), result, "screenshot upload failed: invalid local capture metadata")
	}
	if strings.TrimSpace(meta.Path) == "" {
		return screenshotFailure(a.now(), result, "screenshot upload failed: local capture path is missing")
	}
	uploaded, err := a.client.UploadScreenshot(ctx, state.Token, commandID, meta.Path)
	if err != nil {
		a.journal("screenshot_upload_error", map[string]any{"commandId": commandID, "error": err.Error()})
		return screenshotFailure(a.now(), result, "screenshot upload failed: "+err.Error())
	}
	meta.ScreenshotID = uploaded.ScreenshotID
	meta.URL = uploaded.URL
	if uploaded.Bytes > 0 {
		meta.Bytes = uploaded.Bytes
	}
	if uploaded.SHA256 != "" {
		meta.SHA256 = uploaded.SHA256
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		return screenshotFailure(a.now(), result, "screenshot upload failed: encode result metadata")
	}
	result.OutputText = string(raw)
	a.journal("screenshot_uploaded", map[string]any{
		"commandId": commandID, "screenshotId": uploaded.ScreenshotID, "bytes": meta.Bytes,
	})
	return result
}

func screenshotFailure(now time.Time, result CommandResult, message string) CommandResult {
	finished := now.UTC()
	result.Status = "FAILED"
	result.ErrorText = truncateText(message, 2000)
	result.ExitCode = nil
	result.FinishedAt = &finished
	return result
}

func (a *Agent) finishCommand(ctx context.Context, state *State, commandID, hash string, result CommandResult) {
	if result.StartedAt == nil || result.FinishedAt == nil {
		now := a.now().UTC()
		if result.StartedAt == nil {
			result.StartedAt = &now
		}
		if result.FinishedAt == nil {
			result.FinishedAt = &now
		}
	}
	result.ErrorText = truncateText(result.ErrorText, 2000)
	if result.Status == "" {
		result.Status = "FAILED"
	}
	if err := a.store.SaveCommandRecord(CommandRecord{
		CommandID: commandID, Hash: hash, State: result.Status, Result: &result,
		UpdatedAt: a.now().UTC(), BootID: a.bootID,
	}); err != nil {
		a.journal("command_record_error", map[string]any{"commandId": commandID, "error": err.Error()})
	}
	if err := a.sendResult(ctx, state, commandID, result); err != nil {
		a.journal("command_result_error", map[string]any{
			"commandId": commandID, "status": result.Status, "error": err.Error(),
		})
		return
	}
	a.journal("command_finished", map[string]any{
		"commandId": commandID, "status": result.Status,
	})
	a.logger.Info("command finished", "command_id", commandID, "status", result.Status)
}

func (a *Agent) sendResult(ctx context.Context, state *State, commandID string, result CommandResult) error {
	err := a.client.ReportCommandResult(ctx, state.Token, commandID, result)
	if err == nil {
		return nil
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
		// The server already has a terminal result (DUPLICADO) or rejected the
		// state transition (EN_PROCESO/TTL); retrying would not change it.
		a.journal("command_result_conflict", map[string]any{
			"commandId": commandID, "status": result.Status, "code": apiErr.Code,
		})
		return nil
	}
	return err
}

func (a *Agent) reportRejected(ctx context.Context, state *State, cmd PendingCommand, reason string) {
	if state == nil || cmd.CommandID == "" {
		return
	}
	if _, err := uuid.Parse(cmd.CommandID); err != nil {
		return
	}
	now := a.now().UTC()
	result := CommandResult{
		Status:     "FAILED",
		ErrorText:  truncateText("command rejected: "+reason, 2000),
		StartedAt:  &now,
		FinishedAt: &now,
	}
	if err := a.client.ReportCommandResult(ctx, state.Token, cmd.CommandID, result); err != nil {
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict {
			a.journal("command_reject_report_error", map[string]any{
				"commandId": cmd.CommandID, "error": err.Error(),
			})
		}
	}
}

func (a *Agent) verifyCommand(state *State, cmd PendingCommand) (commands.Envelope, string, error) {
	var empty commands.Envelope
	if state == nil {
		return empty, "", errors.New("missing agent state")
	}
	commandID, err := uuid.Parse(cmd.CommandID)
	if err != nil || commandID == uuid.Nil {
		return empty, "", errors.New("invalid command id")
	}
	tenantID, err := uuid.Parse(cmd.TenantID)
	if err != nil || tenantID == uuid.Nil {
		return empty, "", errors.New("invalid tenant id")
	}
	deviceID, err := uuid.Parse(cmd.DeviceID)
	if err != nil || deviceID == uuid.Nil {
		return empty, "", errors.New("invalid device id")
	}
	if !commands.AllowedType(cmd.Type) {
		return empty, "", fmt.Errorf("unsupported command type %q", cmd.Type)
	}
	if cmd.KeyID == "" || cmd.KeyID != a.commandKeyID {
		return empty, "", fmt.Errorf("untrusted command key id %q", cmd.KeyID)
	}
	payload, err := commands.NormalizePayload(cmd.Type, cmd.Payload)
	if err != nil {
		return empty, "", fmt.Errorf("invalid payload: %w", err)
	}
	stateDevice, err := uuid.Parse(state.DeviceID)
	if err != nil {
		return empty, "", errors.New("persisted device id is invalid")
	}
	if deviceID != stateDevice {
		return empty, "", errors.New("command target device does not match this agent")
	}
	if state.TenantID != "" {
		stateTenant, err := uuid.Parse(state.TenantID)
		if err != nil || tenantID != stateTenant {
			return empty, "", errors.New("command tenant does not match this agent")
		}
	}
	env := commands.Envelope{
		CommandID: commandID,
		TenantID:  tenantID,
		DeviceID:  deviceID,
		Type:      cmd.Type,
		Payload:   payload,
		IssuedAt:  cmd.IssuedAt,
		ExpiresAt: cmd.ExpiresAt,
		Nonce:     strings.TrimSpace(cmd.Nonce),
	}
	if err := commands.Verify(a.commandPubKey, env, cmd.Signature); err != nil {
		return empty, "", err
	}
	if state.TenantID == "" {
		// Legacy state created before tenantId was persisted: bind it only
		// after the command signature and device target have been verified.
		state.TenantID = tenantID.String()
		_ = a.store.Save(state)
	}
	raw, err := commands.CanonicalJSON(env.Normalize())
	if err != nil {
		return empty, "", fmt.Errorf("hash command: %w", err)
	}
	sum := sha256.Sum256(raw)
	return env, hex.EncodeToString(sum[:]), nil
}

func (a *Agent) journal(event string, fields map[string]any) {
	_ = a.store.AppendJournal(event, fields)
}
