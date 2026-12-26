package httpapi

import (
	"testing"
	"time"

	"github.com/sambamedia/samba-media/internal/config"
)

func TestNewDefaults(t *testing.T) {
	cfg := &config.Config{}
	s := New(Options{Config: cfg})
	if s.version != "dev" {
		t.Errorf("version = %q, want %q", s.version, "dev")
	}
	if s.logger == nil {
		t.Error("logger should default to slog.Default")
	}
	if s.loginLimiter == nil || s.loginLimiter.limit != 1 || s.loginLimiter.window != time.Minute {
		t.Errorf("loginLimiter = %+v, want limit 1 window 1m", s.loginLimiter)
	}
	if s.authLimiter == nil || s.authLimiter.limit != 1 || s.authLimiter.window != time.Minute {
		t.Errorf("authLimiter = %+v, want limit 1 window 1m", s.authLimiter)
	}
}
