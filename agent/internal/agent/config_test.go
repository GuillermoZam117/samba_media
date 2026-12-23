package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write env file: %v", err)
	}
	return path
}

func TestParseEnvFileAndLoadConfigWithFile(t *testing.T) {
	stateDir := t.TempDir()
	path := writeEnvFile(t, strings.Join([]string{
		"# Samba Media agent config",
		"",
		"SAMBA_API_URL=https://api.example.test",
		`SAMBA_AGENT_STATE_DIR="` + stateDir + `"`,
		"SAMBA_AGENT_INTERVAL='45s'",
		"SAMBA_AGENT_VERSION=2.0.0",
		"SAMBA_COMMAND_KEY_ID=prod-1",
		"SAMBA_ENROLLMENT_CODE=123456",
	}, "\r\n"))

	values, err := ParseEnvFile(path)
	if err != nil {
		t.Fatalf("ParseEnvFile: %v", err)
	}
	if values["SAMBA_API_URL"] != "https://api.example.test" || values["SAMBA_AGENT_INTERVAL"] != "45s" ||
		values["SAMBA_AGENT_STATE_DIR"] != stateDir {
		t.Fatalf("unexpected parsed values: %+v", values)
	}

	cfg, err := LoadConfigWithFile(path, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("LoadConfigWithFile: %v", err)
	}
	if cfg.APIURL != "https://api.example.test" || cfg.StateDir != stateDir ||
		cfg.Interval != 45*time.Second || cfg.Version != "2.0.0" || cfg.CommandKeyID != "prod-1" ||
		cfg.EnrollmentCode != "123456" {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	// Process environment overrides the env file.
	cfg, err = LoadConfigWithFile(path, func(key string) (string, bool) {
		if key == "SAMBA_API_URL" {
			return "https://override.example.test", true
		}
		return "", false
	})
	if err != nil {
		t.Fatalf("LoadConfigWithFile with override: %v", err)
	}
	if cfg.APIURL != "https://override.example.test" {
		t.Fatalf("env override not applied: %+v", cfg)
	}

	// Empty path falls back to plain LoadConfig.
	t.Setenv("SAMBA_AGENT_STATE_DIR", stateDir)
	cfg, err = LoadConfigWithFile("", func(key string) (string, bool) {
		if key == "SAMBA_API_URL" {
			return "https://env.example.test", true
		}
		return "", false
	})
	if err != nil || cfg.APIURL != "https://env.example.test" {
		t.Fatalf("LoadConfigWithFile empty path = %+v, %v", cfg, err)
	}
}

func TestParseEnvFileErrors(t *testing.T) {
	if _, err := ParseEnvFile(filepath.Join(t.TempDir(), "missing.env")); err == nil {
		t.Fatal("ParseEnvFile accepted missing file")
	}
	for name, content := range map[string]string{
		"no equals":     "SAMBA_API_URL\n",
		"empty key":     "=value\n",
		"invalid key":   "BAD-KEY=value\n",
		"invalid space": "SAM BA=value\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseEnvFile(writeEnvFile(t, content)); err == nil {
				t.Fatalf("ParseEnvFile accepted %q", content)
			}
		})
	}
}
