package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerServesEmbeddedAssets(t *testing.T) {
	h := Handler()
	cases := []struct {
		path        string
		contentType string
		body        string
	}{
		{"/", "text/html", "<!doctype html>"},
		{"/index.html", "text/html", "Samba Media"},
		{"/app.js", "text/javascript", "commandIdempotencyKey"},
		{"/styles.css", "text/css", ".status-online"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", tc.path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tc.contentType) {
			t.Errorf("GET %s Content-Type = %q, want contains %q", tc.path, ct, tc.contentType)
		}
		if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Errorf("GET %s CSP = %q", tc.path, csp)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("GET %s missing nosniff header", tc.path)
		}
		if rec.Body.Len() < 100 {
			t.Errorf("GET %s body too small (%d bytes)", tc.path, rec.Body.Len())
		}
		if !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("GET %s body missing %q", tc.path, tc.body)
		}
	}
}

func TestHandlerRejectsUnknownAndUnsupported(t *testing.T) {
	h := Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/../secrets.txt", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown asset status = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST status = %d, want 405", rec.Code)
	}
	if rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("Allow header = %q", rec.Header().Get("Allow"))
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/app.js", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Errorf("HEAD /app.js status=%d body_len=%d, want 200 and empty body", rec.Code, rec.Body.Len())
	}
	if rec.Header().Get("Content-Length") == "" || rec.Header().Get("Content-Length") == "0" {
		t.Errorf("HEAD /app.js Content-Length = %q", rec.Header().Get("Content-Length"))
	}
}
