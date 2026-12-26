package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sambamedia/samba-media/internal/config"
)

func TestAdminConsoleRoutes(t *testing.T) {
	s := New(Options{Config: &config.Config{LoginRateLimit: 10, LoginRateWindow: time.Minute}, Logger: discardLogger()})
	handler := s.Handler()

	t.Run("redirects /admin to /admin/", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
		if rec.Code != http.StatusMovedPermanently {
			t.Fatalf("status = %d, want 301", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/admin/" {
			t.Fatalf("Location = %q, want /admin/", loc)
		}
	})

	for _, tc := range []struct {
		path        string
		contentType string
		marker      string
	}{
		{"/admin/", "text/html", "Acceso de operador"},
		{"/admin/app.js", "text/javascript", "commandIdempotencyKey"},
		{"/admin/styles.css", "text/css", ".status-online"},
	} {
		t.Run("serves "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tc.contentType) {
				t.Errorf("Content-Type = %q, want contains %q", ct, tc.contentType)
			}
			if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
				t.Errorf("CSP = %q", csp)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", rec.Header().Get("Cache-Control"))
			}
			body, _ := io.ReadAll(rec.Body)
			if !strings.Contains(string(body), tc.marker) {
				t.Errorf("body missing %q", tc.marker)
			}
		})
	}

	t.Run("unknown admin path 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/missing.txt", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})
}
