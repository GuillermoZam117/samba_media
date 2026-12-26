package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/store"
)

const maxScreenshotUploadBytes = 25 << 20

var pngMagic = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

type screenshotUploadResponse struct {
	ScreenshotID uuid.UUID `json:"screenshotId"`
	URL          string    `json:"url"`
	SHA256       string    `json:"sha256"`
	Bytes        int64     `json:"bytes"`
}

func (s *Server) handleUploadScreenshot(w http.ResponseWriter, r *http.Request) {
	authInfo := deviceAuthFrom(r)
	if authInfo == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "device authentication required", nil)
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || !strings.EqualFold(mediaType, "image/png") {
		writeError(w, r, http.StatusBadRequest, "validation_error", "Content-Type must be image/png", nil)
		return
	}
	var commandID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("commandId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			writeError(w, r, http.StatusBadRequest, "validation_error", "commandId must be a valid UUID", nil)
			return
		}
		commandID = &parsed
	}
	if r.Body == nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "screenshot body is required", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxScreenshotUploadBytes)
	content, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large",
				fmt.Sprintf("screenshot exceeds %d bytes", maxScreenshotUploadBytes), nil)
			return
		}
		writeError(w, r, http.StatusBadRequest, "invalid_body", "could not read screenshot body", nil)
		return
	}
	if len(content) == 0 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "screenshot body is empty", nil)
		return
	}
	if len(content) > maxScreenshotUploadBytes {
		writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large",
			fmt.Sprintf("screenshot exceeds %d bytes", maxScreenshotUploadBytes), nil)
		return
	}
	if !bytes.HasPrefix(content, pngMagic) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "screenshot must be a valid PNG image", nil)
		return
	}
	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])
	shot, err := s.store.CreateScreenshot(r.Context(), *authInfo, commandID, content, digest)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "command not found for device", nil)
		case errors.Is(err, store.ErrInvalidReference):
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "command is not a screenshot command", nil)
		default:
			s.logger.Error("upload screenshot failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, screenshotUploadResponse{
		ScreenshotID: shot.ID,
		URL:          "/v1/screenshots/" + shot.ID.String(),
		SHA256:       shot.SHA256,
		Bytes:        shot.Bytes,
	})
}

func (s *Server) handleGetScreenshot(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermCommandsRead)
	if !ok {
		return
	}
	screenshotID, ok := parsePathUUID(w, r, "screenshotId")
	if !ok {
		return
	}
	shot, err := s.store.GetScreenshot(r.Context(), id.TenantContext(), screenshotID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "screenshot", screenshotID, auth.PermCommandsRead)
			return
		}
		s.logger.Error("get screenshot failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	device, err := s.store.GetDevice(r.Context(), id.TenantContext(), shot.DeviceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "screenshot device not found", nil)
			return
		}
		s.logger.Error("get screenshot device failed", "request_id", requestIDFrom(r), "error", err)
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
		s.auditDenied(r, id, auth.PermCommandsRead, "screenshot", shot.ID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "screenshot is outside your scope", nil)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="screenshot-%s.png"`, shot.ID))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(shot.Content)
}
