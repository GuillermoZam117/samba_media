package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/store"
)

const (
	minDeviceTokenTTLSeconds = 300
	maxDeviceTokenTTLSeconds = 31536000
)

type rotateDeviceTokenRequest struct {
	TTLSeconds *int `json:"ttlSeconds"`
}

type deviceTokenRotationResponse struct {
	DeviceID  uuid.UUID  `json:"deviceId"`
	TokenID   uuid.UUID  `json:"tokenId"`
	Token     string     `json:"token"`
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

type deviceTokenRevocationResponse struct {
	DeviceID     uuid.UUID `json:"deviceId"`
	RevokedCount int       `json:"revokedCount"`
}

// authorizeDeviceWrite loads a device in the active tenant, translates missing
// resources to 403 cross-tenant / 404 not found, and enforces scope.
func (s *Server) authorizeDeviceWrite(w http.ResponseWriter, r *http.Request, id *Identity, scope auth.Scope, deviceID uuid.UUID, perm string) bool {
	device, err := s.store.GetDevice(r.Context(), id.TenantContext(), deviceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "device", deviceID, perm)
			return false
		}
		s.logger.Error("get device for authorization failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return false
	}
	projectVal, siteVal := uuid.Nil, uuid.Nil
	if device.ProjectID != nil {
		projectVal = *device.ProjectID
	}
	if device.SiteID != nil {
		siteVal = *device.SiteID
	}
	if !scope.AllowsDevice(projectVal, siteVal) {
		s.auditDenied(r, id, perm, "device", device.ID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "device is outside your scope", nil)
		return false
	}
	return true
}

func (s *Server) handleRotateDeviceToken(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermDevicesWrite)
	if !ok {
		return
	}
	deviceID, ok := parsePathUUID(w, r, "deviceId")
	if !ok {
		return
	}
	if !s.authorizeDeviceWrite(w, r, id, scope, deviceID, auth.PermDevicesWrite) {
		return
	}
	var req rotateDeviceTokenRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
			return
		}
	}
	var ttl *time.Duration
	if req.TTLSeconds != nil {
		if *req.TTLSeconds < minDeviceTokenTTLSeconds || *req.TTLSeconds > maxDeviceTokenTTLSeconds {
			writeError(w, r, http.StatusBadRequest, "validation_error",
				"ttlSeconds must be between 300 and 31536000", nil)
			return
		}
		d := time.Duration(*req.TTLSeconds) * time.Second
		ttl = &d
	}
	rotated, err := s.store.RotateDeviceToken(r.Context(), id.TenantContext(), deviceID, ttl)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "device", deviceID, auth.PermDevicesWrite)
			return
		}
		s.logger.Error("rotate device token failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, deviceTokenRotationResponse{
		DeviceID:  rotated.DeviceID,
		TokenID:   rotated.TokenID,
		Token:     rotated.Token,
		CreatedAt: rotated.CreatedAt,
		ExpiresAt: rotated.ExpiresAt,
	})
}

func (s *Server) handleRevokeDeviceTokens(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermDevicesWrite)
	if !ok {
		return
	}
	deviceID, ok := parsePathUUID(w, r, "deviceId")
	if !ok {
		return
	}
	if !s.authorizeDeviceWrite(w, r, id, scope, deviceID, auth.PermDevicesWrite) {
		return
	}
	revoked, err := s.store.RevokeDeviceTokens(r.Context(), id.TenantContext(), deviceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "device", deviceID, auth.PermDevicesWrite)
			return
		}
		s.logger.Error("revoke device tokens failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, deviceTokenRevocationResponse{DeviceID: deviceID, RevokedCount: revoked})
}
