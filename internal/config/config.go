// Package config loads API configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime settings for the API server.
type Config struct {
	Env             string
	HTTPAddr        string
	DatabaseURL     string
	JWTSigningKey   string
	AccessTokenTTL  time.Duration
	MFATokenTTL     time.Duration
	RefreshTokenTTL time.Duration
	LoginRateLimit  int
	LoginRateWindow time.Duration
	ShutdownTimeout time.Duration
	RequireAdminMFA bool

	DeviceStaleAfter    time.Duration
	DeviceOfflineAfter  time.Duration
	DeviceHysteresis    time.Duration
	DeviceSweepInterval time.Duration

	CommandKeyID      string
	CommandSigningKey string
}

// Defaults used when environment variables are not set.
const (
	DefaultHTTPAddr        = ":8080"
	DefaultAccessTokenTTL  = 15 * time.Minute
	DefaultMFATokenTTL     = 5 * time.Minute
	DefaultRefreshTokenTTL = 30 * 24 * time.Hour
	DefaultLoginRateLimit  = 10
	DefaultLoginRateWindow = time.Minute
	DefaultShutdownTimeout = 10 * time.Second
	MinJWTSecretLen        = 32

	DefaultDeviceStaleAfter    = 2 * time.Minute
	DefaultDeviceOfflineAfter  = 10 * time.Minute
	DefaultDeviceHysteresis    = 5 * time.Second
	DefaultDeviceSweepInterval = 30 * time.Second
)

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return LoadFrom(os.LookupEnv)
}

// LoadFrom reads configuration using the supplied lookup function (useful for tests).
func LoadFrom(lookup func(string) (string, bool)) (*Config, error) {
	get := func(key, def string) string {
		if v, ok := lookup(key); ok {
			v = strings.TrimSpace(v)
			if v != "" {
				return v
			}
		}
		return def
	}

	cfg := &Config{
		Env:               get("APP_ENV", "development"),
		HTTPAddr:          get("HTTP_ADDR", DefaultHTTPAddr),
		DatabaseURL:       get("DATABASE_URL", ""),
		JWTSigningKey:     get("JWT_SIGNING_KEY", ""),
		RequireAdminMFA:   true,
		CommandKeyID:      get("COMMAND_KEY_ID", "dev-1"),
		CommandSigningKey: get("COMMAND_SIGNING_KEY", ""),
	}

	var err error
	if cfg.AccessTokenTTL, err = durationFrom(get, "ACCESS_TOKEN_TTL", DefaultAccessTokenTTL); err != nil {
		return nil, err
	}
	if cfg.MFATokenTTL, err = durationFrom(get, "MFA_TOKEN_TTL", DefaultMFATokenTTL); err != nil {
		return nil, err
	}
	if cfg.RefreshTokenTTL, err = durationFrom(get, "REFRESH_TOKEN_TTL", DefaultRefreshTokenTTL); err != nil {
		return nil, err
	}
	if cfg.LoginRateWindow, err = durationFrom(get, "LOGIN_RATE_WINDOW", DefaultLoginRateWindow); err != nil {
		return nil, err
	}
	if cfg.ShutdownTimeout, err = durationFrom(get, "SHUTDOWN_TIMEOUT", DefaultShutdownTimeout); err != nil {
		return nil, err
	}
	if cfg.DeviceStaleAfter, err = durationFrom(get, "DEVICE_STALE_AFTER", DefaultDeviceStaleAfter); err != nil {
		return nil, err
	}
	if cfg.DeviceOfflineAfter, err = durationFrom(get, "DEVICE_OFFLINE_AFTER", DefaultDeviceOfflineAfter); err != nil {
		return nil, err
	}
	if cfg.DeviceHysteresis, err = durationFrom(get, "DEVICE_HYSTERESIS", DefaultDeviceHysteresis); err != nil {
		return nil, err
	}
	if cfg.DeviceSweepInterval, err = durationFrom(get, "DEVICE_SWEEP_INTERVAL", DefaultDeviceSweepInterval); err != nil {
		return nil, err
	}
	if cfg.LoginRateLimit, err = intFrom(get, "LOGIN_RATE_LIMIT", DefaultLoginRateLimit); err != nil {
		return nil, err
	}
	if raw, ok := lookup("REQUIRE_ADMIN_MFA"); ok && strings.TrimSpace(raw) != "" {
		b, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("config: REQUIRE_ADMIN_MFA: %w", err)
		}
		cfg.RequireAdminMFA = b
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate checks required fields and value ranges.
func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return errors.New("config: DATABASE_URL is required")
	}
	if len(c.JWTSigningKey) < MinJWTSecretLen {
		return fmt.Errorf("config: JWT_SIGNING_KEY must be at least %d bytes", MinJWTSecretLen)
	}
	if c.HTTPAddr == "" {
		return errors.New("config: HTTP_ADDR is empty")
	}
	if c.AccessTokenTTL <= 0 || c.MFATokenTTL <= 0 || c.RefreshTokenTTL <= 0 {
		return errors.New("config: token TTLs must be positive")
	}
	if c.RefreshTokenTTL < c.AccessTokenTTL {
		return errors.New("config: REFRESH_TOKEN_TTL must be >= ACCESS_TOKEN_TTL")
	}
	if c.LoginRateLimit <= 0 || c.LoginRateWindow <= 0 {
		return errors.New("config: login rate limit and window must be positive")
	}
	if c.ShutdownTimeout <= 0 {
		return errors.New("config: SHUTDOWN_TIMEOUT must be positive")
	}
	if c.DeviceStaleAfter <= 0 || c.DeviceOfflineAfter <= 0 || c.DeviceOfflineAfter <= c.DeviceStaleAfter {
		return errors.New("config: DEVICE_OFFLINE_AFTER must be greater than DEVICE_STALE_AFTER and both positive")
	}
	if c.DeviceHysteresis < 0 || c.DeviceHysteresis >= c.DeviceOfflineAfter-c.DeviceStaleAfter {
		return errors.New("config: DEVICE_HYSTERESIS must be >= 0 and smaller than offline-stale window")
	}
	if c.DeviceSweepInterval <= 0 {
		return errors.New("config: DEVICE_SWEEP_INTERVAL must be positive")
	}
	if strings.TrimSpace(c.CommandKeyID) == "" {
		return errors.New("config: COMMAND_KEY_ID is required")
	}
	if strings.EqualFold(c.Env, "production") && strings.TrimSpace(c.CommandSigningKey) == "" {
		return errors.New("config: COMMAND_SIGNING_KEY is required in production")
	}
	return nil
}

func durationFrom(get func(string, string) string, key string, def time.Duration) (time.Duration, error) {
	raw := get(key, "")
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config: %s must be positive", key)
	}
	return d, nil
}

func intFrom(get func(string, string) string, key string, def int) (int, error) {
	raw := get(key, "")
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	return n, nil
}
