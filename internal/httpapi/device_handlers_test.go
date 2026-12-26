package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
)

func TestDeviceEnrollRateLimit(t *testing.T) {
	s := &Server{deviceEnrollLimiter: newRateLimiter(1, time.Minute)}
	body := `{"enrollmentCode":"x"}`
	do := func() int {
		req := httptest.NewRequest(http.MethodPost, "/v1/device/enroll", strings.NewReader(body))
		rec := httptest.NewRecorder()
		s.handleDeviceEnroll(rec, req)
		return rec.Code
	}
	if code := do(); code != http.StatusBadRequest {
		t.Fatalf("first enroll invalid body status = %d, want 400", code)
	}
	if code := do(); code != http.StatusTooManyRequests {
		t.Fatalf("second enroll status = %d, want 429", code)
	}
}

func TestCreateEnrollmentRateLimit(t *testing.T) {
	s := &Server{enrollmentLimiter: newRateLimiter(1, time.Minute)}
	clientID := uuid.New()
	id := &Identity{
		UserID:         uuid.New(),
		ActiveClientID: &clientID,
		Permissions:    []string{auth.PermEnrollmentsWrite},
	}
	body := fmt.Sprintf(`{"clientId":%q,"ttlSeconds":0}`, clientID)
	do := func() int {
		req := httptest.NewRequest(http.MethodPost, "/v1/enrollments", strings.NewReader(body))
		req = req.WithContext(context.WithValue(req.Context(), identityKey{}, id))
		rec := httptest.NewRecorder()
		s.handleCreateEnrollment(rec, req)
		return rec.Code
	}
	if code := do(); code != http.StatusBadRequest {
		t.Fatalf("first create enrollment invalid body status = %d, want 400", code)
	}
	if code := do(); code != http.StatusTooManyRequests {
		t.Fatalf("second create enrollment status = %d, want 429", code)
	}
}
