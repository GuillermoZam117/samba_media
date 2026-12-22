package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/commands"
	"github.com/sambamedia/samba-media/internal/store"
)

type createCommandRequest struct {
	Type           string         `json:"type"`
	DeviceID       uuid.UUID      `json:"deviceId"`
	Payload        map[string]any `json:"payload"`
	TTLSeconds     *int           `json:"ttlSeconds"`
	IdempotencyKey string         `json:"idempotencyKey"`
}

type createCommandResponse struct {
	Command   *store.Command `json:"command"`
	Duplicate bool           `json:"duplicate"`
}

type commandList struct {
	Commands []store.Command `json:"commands"`
}

type commandResultRequest struct {
	Status     string     `json:"status"`
	ExitCode   *int       `json:"exitCode"`
	OutputText string     `json:"outputText"`
	ErrorText  string     `json:"errorText"`
	StartedAt  *time.Time `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`
}

const (
	defaultCommandTTL        = 300
	maxCommandTTL            = 3600
	deviceCommandLease       = 30 * time.Second
	deviceCommandMaxAttempts = 5
)

func randomNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func capabilitySupported(caps map[string]any, typ string) bool {
	for _, key := range []string{typ, "device." + typ} {
		raw, ok := caps[key]
		if !ok {
			continue
		}
		if m, ok := raw.(map[string]any); ok {
			if supported, ok := m["supported"].(bool); ok {
				return supported
			}
		}
	}
	return true
}

func (s *Server) handleCreateCommand(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermCommandsWrite)
	if !ok {
		return
	}
	var req createCommandRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.Type = strings.TrimSpace(req.Type)
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
	if !commands.AllowedType(req.Type) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "type must be one of: screenshot, reboot", nil)
		return
	}
	if req.DeviceID == uuid.Nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "deviceId is required", nil)
		return
	}
	if len(req.IdempotencyKey) > 200 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "idempotencyKey must be at most 200 characters", nil)
		return
	}
	ttl := defaultCommandTTL
	if req.TTLSeconds != nil {
		ttl = *req.TTLSeconds
	}
	if ttl < 1 || ttl > maxCommandTTL {
		writeError(w, r, http.StatusBadRequest, "validation_error", "ttlSeconds must be between 1 and 3600", nil)
		return
	}
	if req.Payload == nil {
		req.Payload = map[string]any{}
	}
	payload, err := commands.NormalizePayload(req.Type, req.Payload)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", err.Error(), nil)
		return
	}
	device, err := s.store.GetDevice(r.Context(), id.TenantContext(), req.DeviceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "device", req.DeviceID, auth.PermCommandsWrite)
			return
		}
		s.logger.Error("command device lookup failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	projectVal, siteVal := uuid.Nil, uuid.Nil
	if device.ProjectID != nil {
		projectVal = *device.ProjectID
	}
	if device.SiteID != nil {
		siteVal = *device.SiteID
	}
	if !scope.AllowsDevice(projectVal, siteVal) {
		s.auditDenied(r, id, auth.PermCommandsWrite, "device", device.ID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "device is outside your scope", nil)
		return
	}
	if device.Status == "retired" {
		writeError(w, r, http.StatusConflict, "conflict", "device is retired", nil)
		return
	}
	if !capabilitySupported(device.Capabilities, req.Type) {
		writeError(w, r, http.StatusBadRequest, "unsupported_command", "device reports that this command is not supported", nil)
		return
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	issuedAt := now
	expiresAt := issuedAt.Add(time.Duration(ttl) * time.Second)
	commandID := uuid.New()
	nonce, err := randomNonce()
	if err != nil {
		s.logger.Error("generate command nonce failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	env := commands.Envelope{
		CommandID: commandID,
		TenantID:  id.ActiveClient(),
		DeviceID:  device.ID,
		Type:      req.Type,
		Payload:   payload,
		IssuedAt:  issuedAt,
		ExpiresAt: expiresAt,
		Nonce:     nonce,
	}
	signature, err := s.commandSigner.Sign(env)
	if err != nil {
		s.logger.Error("sign command failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	createdBy := id.UserID
	cmd, duplicate, err := s.store.CreateCommand(r.Context(), id.TenantContext(), store.CreateCommandInput{
		ID:             commandID,
		Type:           req.Type,
		Payload:        payload,
		Signature:      signature,
		KeyID:          s.commandSigner.KeyID(),
		Nonce:          nonce,
		IdempotencyKey: req.IdempotencyKey,
		CreatedBy:      &createdBy,
		DeviceID:       device.ID,
		IssuedAt:       issuedAt,
		ExpiresAt:      expiresAt,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "device not found", nil)
		case errors.Is(err, store.ErrCommandState):
			writeError(w, r, http.StatusConflict, "conflict", "device is not eligible for commands", nil)
		default:
			s.logger.Error("create command failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	if duplicate {
		if cmd.Type != req.Type || len(cmd.Targets) != 1 || cmd.Targets[0].DeviceID != req.DeviceID {
			writeError(w, r, http.StatusConflict, "conflict", "idempotencyKey was already used with a different command", nil)
			return
		}
		writeJSON(w, http.StatusOK, createCommandResponse{Command: cmd, Duplicate: true})
		return
	}
	writeJSON(w, http.StatusCreated, createCommandResponse{Command: cmd, Duplicate: false})
}

func (s *Server) handleListCommands(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermCommandsRead)
	if !ok {
		return
	}
	var deviceFilter *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("deviceId")); raw != "" {
		deviceID, err := uuid.Parse(raw)
		if err != nil || deviceID == uuid.Nil {
			writeError(w, r, http.StatusBadRequest, "validation_error", "deviceId must be a valid UUID", nil)
			return
		}
		device, err := s.store.GetDevice(r.Context(), id.TenantContext(), deviceID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				s.writeNotFoundOrCrossTenant(w, r, id, "device", deviceID, auth.PermCommandsRead)
				return
			}
			s.logger.Error("list commands device lookup failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		if !scopeAllowsDevice(scope, device) {
			s.auditDenied(r, id, auth.PermCommandsRead, "device", device.ID.String())
			writeError(w, r, http.StatusForbidden, "forbidden", "device is outside your scope", nil)
			return
		}
		deviceFilter = &deviceID
	}
	cmdList, err := s.store.ListCommands(r.Context(), id.TenantContext(), deviceFilter, 100)
	if err != nil {
		s.logger.Error("list commands failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	out := make([]store.Command, 0, len(cmdList))
	for i := range cmdList {
		cmd := cmdList[i]
		visible, ok, err := s.filterCommandForScope(r, id, scope, &cmd)
		if err != nil {
			s.logger.Error("filter command scope failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		if ok {
			out = append(out, *visible)
		}
	}
	writeJSON(w, http.StatusOK, commandList{Commands: out})
}

func scopeAllowsDevice(scope auth.Scope, device *store.Device) bool {
	projectVal, siteVal := uuid.Nil, uuid.Nil
	if device.ProjectID != nil {
		projectVal = *device.ProjectID
	}
	if device.SiteID != nil {
		siteVal = *device.SiteID
	}
	return scope.AllowsDevice(projectVal, siteVal)
}

func (s *Server) filterCommandForScope(r *http.Request, id *Identity, scope auth.Scope, cmd *store.Command) (*store.Command, bool, error) {
	if scope.All {
		return cmd, true, nil
	}
	visible := map[uuid.UUID]bool{}
	for _, t := range cmd.Targets {
		device, err := s.store.GetDevice(r.Context(), id.TenantContext(), t.DeviceID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, false, err
		}
		if scopeAllowsDevice(scope, device) {
			visible[t.DeviceID] = true
		}
	}
	if len(visible) == 0 {
		return nil, false, nil
	}
	copyCmd := *cmd
	copyCmd.Targets = make([]store.CommandTarget, 0, len(cmd.Targets))
	for _, t := range cmd.Targets {
		if visible[t.DeviceID] {
			copyCmd.Targets = append(copyCmd.Targets, t)
		}
	}
	copyCmd.Results = make([]store.CommandResultRecord, 0, len(cmd.Results))
	for _, res := range cmd.Results {
		if visible[res.DeviceID] {
			copyCmd.Results = append(copyCmd.Results, res)
		}
	}
	return &copyCmd, true, nil
}

func (s *Server) handleGetCommand(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermCommandsRead)
	if !ok {
		return
	}
	commandID, ok := parsePathUUID(w, r, "commandId")
	if !ok {
		return
	}
	cmd, err := s.store.GetCommand(r.Context(), id.TenantContext(), commandID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "command", commandID, auth.PermCommandsRead)
			return
		}
		s.logger.Error("get command failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	visible, ok, err := s.filterCommandForScope(r, id, scope, cmd)
	if err != nil {
		s.logger.Error("filter command scope failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if !ok {
		s.auditDenied(r, id, auth.PermCommandsRead, "command", commandID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "command is outside your scope", nil)
		return
	}
	writeJSON(w, http.StatusOK, visible)
}

func (s *Server) handleCancelCommand(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermCommandsWrite)
	if !ok {
		return
	}
	commandID, ok := parsePathUUID(w, r, "commandId")
	if !ok {
		return
	}
	cmd, err := s.store.GetCommand(r.Context(), id.TenantContext(), commandID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "command", commandID, auth.PermCommandsWrite)
			return
		}
		s.logger.Error("get command for cancel failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	_, visible, err := s.filterCommandForScope(r, id, scope, cmd)
	if err != nil {
		s.logger.Error("filter command scope failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if !visible {
		s.auditDenied(r, id, auth.PermCommandsWrite, "command", commandID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "command is outside your scope", nil)
		return
	}
	cancelled, err := s.store.CancelCommand(r.Context(), id.TenantContext(), commandID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "command not found", nil)
		case errors.Is(err, store.ErrCommandState):
			writeError(w, r, http.StatusConflict, "conflict", "command is already in a terminal state", nil)
		default:
			s.logger.Error("cancel command failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, cancelled)
}

func (s *Server) handleCommandAck(w http.ResponseWriter, r *http.Request) {
	authInfo := deviceAuthFrom(r)
	if authInfo == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "device authentication required", nil)
		return
	}
	commandID, ok := parsePathUUID(w, r, "commandId")
	if !ok {
		return
	}
	if err := s.store.AckCommand(r.Context(), *authInfo, commandID, s.now().UTC()); err != nil {
		s.writeCommandDeviceError(w, r, err, "ack command")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ACKED"})
}

func (s *Server) handleCommandResult(w http.ResponseWriter, r *http.Request) {
	authInfo := deviceAuthFrom(r)
	if authInfo == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "device authentication required", nil)
		return
	}
	commandID, ok := parsePathUUID(w, r, "commandId")
	if !ok {
		return
	}
	var req commandResultRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "status is required", nil)
		return
	}
	if len(req.OutputText) > 1<<20 || len(req.ErrorText) > 1<<16 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "result text is too large", nil)
		return
	}
	err := s.store.RecordCommandResult(r.Context(), *authInfo, commandID, store.CommandResultInput{
		Status:     req.Status,
		ExitCode:   req.ExitCode,
		OutputText: req.OutputText,
		ErrorText:  req.ErrorText,
		StartedAt:  req.StartedAt,
		FinishedAt: req.FinishedAt,
	}, s.now().UTC())
	if err != nil {
		s.writeCommandDeviceError(w, r, err, "record command result")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": req.Status})
}

func (s *Server) writeCommandDeviceError(w http.ResponseWriter, r *http.Request, err error, op string) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, r, http.StatusConflict, "command_not_found", "command not found for this device", nil)
	case errors.Is(err, store.ErrCommandDuplicate):
		writeError(w, r, http.StatusConflict, "duplicate", "command was already processed", nil)
	case errors.Is(err, store.ErrCommandInProgress):
		writeError(w, r, http.StatusConflict, "in_progress", "command is already in progress", nil)
	case errors.Is(err, store.ErrCommandState):
		writeError(w, r, http.StatusConflict, "invalid_state", "command state does not allow this operation", nil)
	default:
		s.logger.Error(op+" failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
	}
}
