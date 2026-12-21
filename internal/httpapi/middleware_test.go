package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestRequestIDMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := requestIDFrom(r); got == "" {
			t.Error("requestIDFrom returned empty inside handler")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := requestIDMiddleware(next)

	t.Run("echoes valid header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Request-Id", "  req-123  ")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if got := rec.Header().Get("X-Request-Id"); got != "req-123" {
			t.Fatalf("X-Request-Id = %q, want req-123", got)
		}
	})

	t.Run("generates uuid when missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		got := rec.Header().Get("X-Request-Id")
		if _, err := uuid.Parse(got); err != nil {
			t.Fatalf("generated X-Request-Id %q is not a UUID: %v", got, err)
		}
	})

	t.Run("replaces overlong header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Request-Id", strings.Repeat("a", 129))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		got := rec.Header().Get("X-Request-Id")
		if got == strings.Repeat("a", 129) {
			t.Fatal("overlong X-Request-Id was echoed")
		}
		if _, err := uuid.Parse(got); err != nil {
			t.Fatalf("replacement X-Request-Id %q is not a UUID: %v", got, err)
		}
	})
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	handler := securityHeadersMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
		"Cache-Control":          "no-store",
	}
	for k, v := range want {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("header %s = %q, want %q", k, got, v)
		}
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	handler := requestIDMiddleware(recoveryMiddleware(discardLogger())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})))
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("X-Request-Id", "panic-req")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if env.Error.Code != "internal_error" {
		t.Errorf("error.code = %q, want internal_error", env.Error.Code)
	}
	if env.Error.RequestID != "panic-req" {
		t.Errorf("error.requestId = %q, want panic-req", env.Error.RequestID)
	}
}

func TestLoggingMiddlewareRecordsStatus(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := requestIDMiddleware(loggingMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("short"))
	})))
	req := httptest.NewRequest(http.MethodGet, "/tea", nil)
	req.RemoteAddr = "192.0.2.10:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("decode log line: %v (raw=%q)", err, buf.String())
	}
	if got := line["status"]; got != float64(http.StatusTeapot) {
		t.Errorf("log status = %v, want 418", got)
	}
	if got := line["bytes"]; got != float64(len("short")) {
		t.Errorf("log bytes = %v, want %d", got, len("short"))
	}
	if got := line["remote_ip"]; got != "192.0.2.10" {
		t.Errorf("log remote_ip = %v, want 192.0.2.10", got)
	}
}

func TestStatusRecorderDefaults(t *testing.T) {
	rec := httptest.NewRecorder()
	sr := &statusRecorder{ResponseWriter: rec}
	n, err := sr.Write([]byte("abc"))
	if err != nil || n != 3 {
		t.Fatalf("Write = (%d, %v), want (3, nil)", n, err)
	}
	if sr.status != http.StatusOK || sr.bytes != 3 {
		t.Fatalf("status=%d bytes=%d, want 200/3", sr.status, sr.bytes)
	}
	sr.WriteHeader(http.StatusCreated)
	if sr.status != http.StatusOK {
		t.Fatalf("second WriteHeader changed status to %d", sr.status)
	}
}

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	limiter := newRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("a") || !limiter.Allow("a") {
		t.Fatal("first two attempts for key a should be allowed")
	}
	if limiter.Allow("a") {
		t.Fatal("third attempt for key a should be blocked")
	}
	if !limiter.Allow("b") {
		t.Fatal("key b should have an independent bucket")
	}
	now = now.Add(59 * time.Second)
	if limiter.Allow("a") {
		t.Fatal("key a should remain blocked inside the window")
	}
	now = now.Add(2 * time.Second)
	if !limiter.Allow("a") {
		t.Fatal("key a should be allowed after the window resets")
	}
}

func TestRateLimiterDefaultsAndCleanup(t *testing.T) {
	limiter := newRateLimiter(0, 0)
	if limiter.limit != 1 || limiter.window != time.Minute {
		t.Fatalf("defaults = limit %d window %v, want 1 / 1m", limiter.limit, limiter.window)
	}
	now := time.Unix(1000, 0)
	limiter.now = func() time.Time { return now }
	for i := 0; i < 10001; i++ {
		limiter.items[uuid.NewString()] = &rateBucket{count: 1, reset: now.Add(-time.Second)}
	}
	limiter.items["live"] = &rateBucket{count: 1, reset: now.Add(time.Minute)}
	_ = limiter.Allow("new")
	if len(limiter.items) > 3 {
		t.Fatalf("stale buckets not cleaned: %d items remain", len(limiter.items))
	}
	if _, ok := limiter.items["live"]; !ok {
		t.Fatal("live bucket was removed during cleanup")
	}
}

func TestBearerToken(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"", ""},
		{"Bearer abc", "abc"},
		{"bearer abc", "abc"},
		{"BEARER  abc  ", "abc"},
		{"Basic abc", ""},
		{"Bearer", ""},
		{"Bearer ", ""},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		if got := bearerToken(req); got != tc.want {
			t.Errorf("bearerToken(%q) = %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestClientIP(t *testing.T) {
	cases := map[string]string{
		"192.0.2.1:4321":    "192.0.2.1",
		"[2001:db8::1]:443": "2001:db8::1",
		"192.0.2.1":         "192.0.2.1",
		"":                  "",
	}
	for addr, want := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = addr
		if got := clientIP(req); got != want {
			t.Errorf("clientIP(%q) = %q, want %q", addr, got, want)
		}
	}
}

func TestWriteJSONAndWriteError(t *testing.T) {
	t.Run("writeJSON", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeJSON(rec, http.StatusCreated, map[string]string{"ok": "yes"})
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("Content-Type = %q", ct)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["ok"] != "yes" {
			t.Fatalf("body = %q, err=%v", rec.Body.String(), err)
		}
	})

	t.Run("writeJSON nil payload", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeJSON(rec, http.StatusNoContent, nil)
		if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
			t.Fatalf("status=%d body=%q, want 204 with empty body", rec.Code, rec.Body.String())
		}
	})

	t.Run("writeError uses request id and details", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req = req.WithContext(contextWithRequestID(req, "rid-1"))
		rec := httptest.NewRecorder()
		writeError(rec, req, http.StatusBadRequest, "validation_error", "bad input", map[string]any{"field": "name"})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
		var env errorEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if env.Error.Code != "validation_error" || env.Error.Message != "bad input" || env.Error.RequestID != "rid-1" {
			t.Fatalf("envelope = %+v", env.Error)
		}
		if env.Error.Details["field"] != "name" {
			t.Fatalf("details = %+v", env.Error.Details)
		}
	})

	t.Run("requestIDFrom generates when absent", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if got := requestIDFrom(req); got == "" {
			t.Fatal("requestIDFrom returned empty without context")
		}
	})
}

func contextWithRequestID(r *http.Request, id string) context.Context {
	return context.WithValue(r.Context(), requestIDKey{}, id)
}

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	t.Run("valid single object", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok"}`))
		rec := httptest.NewRecorder()
		var dst payload
		if err := decodeJSON(rec, req, &dst); err != nil {
			t.Fatalf("decodeJSON: %v", err)
		}
		if dst.Name != "ok" {
			t.Fatalf("name = %q, want ok", dst.Name)
		}
	})

	t.Run("rejects trailing data", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok"}{"name":"second"}`))
		rec := httptest.NewRecorder()
		var dst payload
		if err := decodeJSON(rec, req, &dst); err == nil {
			t.Fatal("decodeJSON accepted trailing JSON object")
		}
	})

	t.Run("rejects empty body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()
		var dst payload
		if err := decodeJSON(rec, req, &dst); err == nil {
			t.Fatal("decodeJSON accepted nil body")
		}
	})

	t.Run("rejects malformed json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":`))
		rec := httptest.NewRecorder()
		var dst payload
		if err := decodeJSON(rec, req, &dst); err == nil {
			t.Fatal("decodeJSON accepted malformed JSON")
		}
	})

	t.Run("rejects oversized body", func(t *testing.T) {
		big := `{"name":"` + strings.Repeat("a", (1<<20)+10) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(big))
		rec := httptest.NewRecorder()
		var dst payload
		if err := decodeJSON(rec, req, &dst); err == nil {
			t.Fatal("decodeJSON accepted body over 1 MiB")
		}
	})
}

func TestIdentityHelpers(t *testing.T) {
	clientID := uuid.New()
	userID := uuid.New()
	id := &Identity{
		UserID:         userID,
		ActiveClientID: &clientID,
		PlatformAdmin:  false,
		Permissions:    []string{auth.PermProjectsRead},
		Role:           auth.RoleOperator,
		Access:         auth.Access{Memberships: []auth.Membership{{ClientID: clientID, Role: auth.RoleOperator}}},
	}
	if !id.HasPermission(auth.PermProjectsRead) {
		t.Error("HasPermission(projects:read) = false, want true")
	}
	if id.HasPermission(auth.PermClientsWrite) {
		t.Error("HasPermission(clients:write) = true, want false")
	}
	tc := id.TenantContext()
	if tc.ClientID != clientID || tc.UserID != userID || tc.PlatformAdmin {
		t.Fatalf("TenantContext = %+v", tc)
	}
	if id.ActiveClient() != clientID {
		t.Fatalf("ActiveClient = %s, want %s", id.ActiveClient(), clientID)
	}
	id.ActiveClientID = nil
	if id.ActiveClient() != uuid.Nil {
		t.Fatal("ActiveClient with nil pointer should be uuid.Nil")
	}
	if tc := id.TenantContext(); tc.ClientID != uuid.Nil {
		t.Fatalf("TenantContext without active client = %s, want Nil", tc.ClientID)
	}
	tc = id.TenantContext()
	if tc.UserID != userID {
		t.Fatalf("TenantContext user = %s, want %s", tc.UserID, userID)
	}
}
