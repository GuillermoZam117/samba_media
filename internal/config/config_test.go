package config

import (
	"strings"
	"testing"
	"time"
)

func mapLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := values[key]
		return v, ok
	}
}

func baseEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":     "postgres://samba_app:secret@localhost:55432/samba_media?sslmode=disable",
		"JWT_SIGNING_KEY":  strings.Repeat("k", 32),
		"ACCESS_TOKEN_TTL": "10m",
	}
}

func TestLoadFromDefaults(t *testing.T) {
	cfg, err := LoadFrom(mapLookup(baseEnv()))
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.HTTPAddr != DefaultHTTPAddr {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, DefaultHTTPAddr)
	}
	if cfg.AccessTokenTTL != 10*time.Minute {
		t.Errorf("AccessTokenTTL = %v, want 10m", cfg.AccessTokenTTL)
	}
	if cfg.RefreshTokenTTL != DefaultRefreshTokenTTL {
		t.Errorf("RefreshTokenTTL = %v, want %v", cfg.RefreshTokenTTL, DefaultRefreshTokenTTL)
	}
	if !cfg.RequireAdminMFA {
		t.Error("RequireAdminMFA should default to true")
	}
	if cfg.LoginRateLimit != DefaultLoginRateLimit {
		t.Errorf("LoginRateLimit = %d, want %d", cfg.LoginRateLimit, DefaultLoginRateLimit)
	}
	if cfg.DeviceStaleAfter != DefaultDeviceStaleAfter || cfg.DeviceOfflineAfter != DefaultDeviceOfflineAfter ||
		cfg.DeviceHysteresis != DefaultDeviceHysteresis || cfg.DeviceSweepInterval != DefaultDeviceSweepInterval {
		t.Errorf("device liveness defaults = %v/%v/%v/%v", cfg.DeviceStaleAfter, cfg.DeviceOfflineAfter, cfg.DeviceHysteresis, cfg.DeviceSweepInterval)
	}
	if cfg.CommandKeyID != "dev-1" || cfg.CommandSigningKey != "" {
		t.Errorf("command signing defaults = %q/%q", cfg.CommandKeyID, cfg.CommandSigningKey)
	}
}

func TestLoadFromProductionRequiresCommandSigningKey(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	if _, err := LoadFrom(mapLookup(env)); err == nil || !strings.Contains(err.Error(), "COMMAND_SIGNING_KEY") {
		t.Fatalf("production without COMMAND_SIGNING_KEY error = %v", err)
	}
	env["COMMAND_SIGNING_KEY"] = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	if _, err := LoadFrom(mapLookup(env)); err != nil {
		t.Fatalf("production with signing key: %v", err)
	}
}

func TestLoadFromRejectsMissingDatabaseURL(t *testing.T) {
	env := baseEnv()
	delete(env, "DATABASE_URL")
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}

func TestLoadFromRejectsShortJWTKey(t *testing.T) {
	env := baseEnv()
	env["JWT_SIGNING_KEY"] = "short"
	_, err := LoadFrom(mapLookup(env))
	if err == nil || !strings.Contains(err.Error(), "JWT_SIGNING_KEY") {
		t.Fatalf("expected JWT_SIGNING_KEY error, got %v", err)
	}
}

func TestLoadFromRejectsInvalidDuration(t *testing.T) {
	env := baseEnv()
	env["ACCESS_TOKEN_TTL"] = "not-a-duration"
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected duration error")
	}
}

func TestLoadFromRejectsZeroRateLimit(t *testing.T) {
	env := baseEnv()
	env["LOGIN_RATE_LIMIT"] = "0"
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected rate limit validation error")
	}
}

func TestLoadFromRejectsInvalidRequireAdminMFA(t *testing.T) {
	env := baseEnv()
	env["REQUIRE_ADMIN_MFA"] = "maybe"
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected bool parse error")
	}
}

func TestLoadFromRejectsInvalidLivenessThresholds(t *testing.T) {
	env := baseEnv()
	env["DEVICE_STALE_AFTER"] = "10m"
	env["DEVICE_OFFLINE_AFTER"] = "5m"
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected offline <= stale validation error")
	}
	env = baseEnv()
	env["DEVICE_HYSTERESIS"] = "10m"
	env["DEVICE_STALE_AFTER"] = "2m"
	env["DEVICE_OFFLINE_AFTER"] = "3m"
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected hysteresis >= offline-stale validation error")
	}
}

func TestLoadFromRejectsRefreshShorterThanAccess(t *testing.T) {
	env := baseEnv()
	env["REFRESH_TOKEN_TTL"] = "5m"
	if _, err := LoadFrom(mapLookup(env)); err == nil {
		t.Fatal("expected refresh TTL validation error")
	}
}
