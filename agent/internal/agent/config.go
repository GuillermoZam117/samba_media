// Package agent implements the minimal cross-platform Samba Media OS agent:
// enrollment, persistent identity and periodic heartbeat.
package agent

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sambamedia/samba-media/internal/commands"
)

const (
	DefaultAPIURL         = "http://127.0.0.1:18081"
	DefaultInterval       = 30 * time.Second
	DefaultRequestTimeout = 10 * time.Second
	DefaultVersion        = "0.1.0"
	ProtocolVersion       = "1"
	DefaultCommandKeyID   = "dev-1"
)

// Config holds runtime settings for the agent.
type Config struct {
	APIURL           string
	StateDir         string
	EnrollmentCode   string
	Interval         time.Duration
	RequestTimeout   time.Duration
	Version          string
	CommandKeyID     string
	CommandPublicKey string
}

// DefaultStateDir returns the per-user directory used to persist device identity.
func DefaultStateDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(base) == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "samba-media", "agent"), nil
}

// LoadConfig reads agent configuration from environment variables via lookup.
func LoadConfig(lookup func(string) (string, bool)) (Config, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	get := func(key, def string) string {
		if v, ok := lookup(key); ok {
			if v = strings.TrimSpace(v); v != "" {
				return v
			}
		}
		return def
	}
	stateDir, err := DefaultStateDir()
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		APIURL:           get("SAMBA_API_URL", DefaultAPIURL),
		StateDir:         get("SAMBA_AGENT_STATE_DIR", stateDir),
		EnrollmentCode:   get("SAMBA_ENROLLMENT_CODE", ""),
		Version:          get("SAMBA_AGENT_VERSION", DefaultVersion),
		CommandKeyID:     get("SAMBA_COMMAND_KEY_ID", DefaultCommandKeyID),
		CommandPublicKey: get("SAMBA_COMMAND_PUBLIC_KEY", ""),
	}
	if raw := get("SAMBA_AGENT_INTERVAL", DefaultInterval.String()); raw != "" {
		cfg.Interval, err = time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("config: SAMBA_AGENT_INTERVAL: %w", err)
		}
	}
	if raw := get("SAMBA_AGENT_REQUEST_TIMEOUT", DefaultRequestTimeout.String()); raw != "" {
		cfg.RequestTimeout, err = time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("config: SAMBA_AGENT_REQUEST_TIMEOUT: %w", err)
		}
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks required fields and value ranges.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.APIURL) == "" {
		return errors.New("config: APIURL is required")
	}
	u, err := url.Parse(c.APIURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("config: APIURL must be an absolute http(s) URL, got %q", c.APIURL)
	}
	if strings.TrimSpace(c.StateDir) == "" {
		return errors.New("config: StateDir is required")
	}
	if c.Interval <= 0 {
		return errors.New("config: Interval must be positive")
	}
	if c.RequestTimeout <= 0 {
		return errors.New("config: RequestTimeout must be positive")
	}
	if strings.TrimSpace(c.Version) == "" {
		return errors.New("config: Version is required")
	}
	if raw := strings.TrimSpace(c.CommandPublicKey); raw != "" {
		if _, err := commands.ParsePublicKey(raw); err != nil {
			return fmt.Errorf("config: CommandPublicKey: %w", err)
		}
	}
	return nil
}
