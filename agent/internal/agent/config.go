// Package agent implements the minimal cross-platform Samba Media OS agent:
// enrollment, persistent identity and periodic heartbeat.
package agent

import (
	"bufio"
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

// ParseEnvFile reads KEY=VALUE entries from path. Blank lines and lines
// starting with '#' are ignored, and single/double quotes around values are
// stripped. It is used by service installations that cannot rely on an
// inherited process environment (Windows Service).
func ParseEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("config: open env file: %w", err)
	}
	defer f.Close()
	values := map[string]string{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, raw, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("config: %s:%d: expected KEY=VALUE", path, lineNo)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("config: %s:%d: empty key", path, lineNo)
		}
		for _, r := range key {
			if !(r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
				return nil, fmt.Errorf("config: %s:%d: invalid key %q", path, lineNo, key)
			}
		}
		value := strings.TrimSpace(raw)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("config: read env file: %w", err)
	}
	return values, nil
}

// LoadConfigWithFile loads configuration from an optional KEY=VALUE env file.
// Process environment values take precedence over file values; flags can still
// override the result. An empty path behaves like LoadConfig.
func LoadConfigWithFile(path string, lookup func(string) (string, bool)) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return LoadConfig(lookup)
	}
	fileValues, err := ParseEnvFile(path)
	if err != nil {
		return Config{}, err
	}
	if lookup == nil {
		lookup = os.LookupEnv
	}
	merged := func(key string) (string, bool) {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return v, true
		}
		v, ok := fileValues[key]
		return v, ok
	}
	return LoadConfig(merged)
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
