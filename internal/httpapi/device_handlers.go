package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/store"
)

type enrollRequest struct {
	EnrollmentCode  string         `json:"enrollmentCode"`
	Hostname        string         `json:"hostname"`
	OS              string         `json:"os"`
	Arch            string         `json:"arch"`
	AgentVersion    string         `json:"agentVersion"`
	ProtocolVersion string         `json:"protocolVersion"`
	PlayerVersion   string         `json:"playerVersion"`
	Capabilities    map[string]any `json:"capabilities"`
}

type enrollResponse struct {
	DeviceID        uuid.UUID `json:"deviceId"`
	TenantID        uuid.UUID `json:"tenantId"`
	Token           string    `json:"token"`
	DesiredRevision int64     `json:"desiredRevision"`
}

type heartbeatRequest struct {
	AgentVersion    string         `json:"agentVersion"`
	ProtocolVersion string         `json:"protocolVersion"`
	BootID          string         `json:"bootId"`
	UptimeSeconds   *int           `json:"uptimeSeconds"`
	AppliedRevision *int64         `json:"appliedRevision"`
	PlayerVersion   string         `json:"playerVersion"`
	Capabilities    map[string]any `json:"capabilities"`
}

type heartbeatResponse struct {
	Acknowledged    bool                   `json:"acknowledged"`
	DesiredRevision int64                  `json:"desiredRevision"`
	DesiredStateURL string                 `json:"desiredStateUrl"`
	PendingCommands []store.PendingCommand `json:"pendingCommands"`
	Locks           []any                  `json:"locks"`
}

func (s *Server) handleDeviceEnroll(w http.ResponseWriter, r *http.Request) {
	if !s.deviceEnrollLimiter.Allow(clientIP(r)) {
		writeError(w, r, http.StatusTooManyRequests, "too_many_requests", "too many enrollment attempts; retry later", nil)
		return
	}
	var req enrollRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.EnrollmentCode = strings.ToUpper(strings.TrimSpace(req.EnrollmentCode))
	req.Hostname = strings.TrimSpace(req.Hostname)
	req.OS = strings.TrimSpace(req.OS)
	req.Arch = strings.TrimSpace(req.Arch)
	req.AgentVersion = strings.TrimSpace(req.AgentVersion)
	if req.EnrollmentCode == "" || req.Hostname == "" || req.OS == "" || req.Arch == "" || req.AgentVersion == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error",
			"enrollmentCode, hostname, os, arch and agentVersion are required", nil)
		return
	}
	if len(req.Hostname) > 200 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "hostname must be at most 200 characters", nil)
		return
	}
	result, err := s.store.EnrollDevice(r.Context(), store.HashSecret(req.EnrollmentCode), store.EnrollInput{
		Hostname:        req.Hostname,
		OS:              req.OS,
		Arch:            req.Arch,
		AgentVersion:    req.AgentVersion,
		ProtocolVersion: strings.TrimSpace(req.ProtocolVersion),
		PlayerVersion:   strings.TrimSpace(req.PlayerVersion),
		Capabilities:    req.Capabilities,
	})
	if err != nil {
		if errors.Is(err, store.ErrInvalidEnrollment) {
			writeError(w, r, http.StatusUnauthorized, "invalid_enrollment", "enrollment code is invalid, expired or already used", nil)
			return
		}
		s.logger.Error("device enroll failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, enrollResponse{
		DeviceID:        result.DeviceID,
		TenantID:        result.ClientID,
		Token:           result.Token,
		DesiredRevision: result.DesiredRevision,
	})
}

func (s *Server) handleDeviceHeartbeat(w http.ResponseWriter, r *http.Request) {
	authInfo := deviceAuthFrom(r)
	if authInfo == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "device authentication required", nil)
		return
	}
	var req heartbeatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.AgentVersion = strings.TrimSpace(req.AgentVersion)
	req.BootID = strings.TrimSpace(req.BootID)
	if req.AgentVersion == "" || req.BootID == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "agentVersion and bootId are required", nil)
		return
	}
	if len(req.BootID) > 128 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "bootId must be at most 128 characters", nil)
		return
	}
	if _, err := s.store.RecordHeartbeat(r.Context(), *authInfo, store.HeartbeatInput{
		AgentVersion:    req.AgentVersion,
		ProtocolVersion: strings.TrimSpace(req.ProtocolVersion),
		PlayerVersion:   strings.TrimSpace(req.PlayerVersion),
		BootID:          req.BootID,
		Capabilities:    req.Capabilities,
	}); err != nil {
		if errors.Is(err, store.ErrUnauthorized) {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid device token", nil)
			return
		}
		s.logger.Error("device heartbeat failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	pending, err := s.store.ClaimPendingCommands(r.Context(), *authInfo, deviceCommandLease, deviceCommandMaxAttempts, s.now())
	if err != nil {
		if errors.Is(err, store.ErrUnauthorized) {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid device token", nil)
			return
		}
		s.logger.Error("claim pending commands failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if pending == nil {
		pending = []store.PendingCommand{}
	}
	writeJSON(w, http.StatusOK, heartbeatResponse{
		Acknowledged:    true,
		DesiredRevision: 0,
		DesiredStateURL: "/v1/device/desired-state",
		PendingCommands: pending,
		Locks:           []any{},
	})
}
