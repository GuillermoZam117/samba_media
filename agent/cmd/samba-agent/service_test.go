package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/sambamedia/samba-media/agent/internal/agent"
)

func TestServiceArgs(t *testing.T) {
	cfg := agent.Config{
		APIURL:           "https://api.example.test",
		StateDir:         `C:\ProgramData\SambaMedia\agent`,
		Interval:         45 * time.Second,
		CommandKeyID:     "prod-1",
		CommandPublicKey: "ed25519-public-key",
		EnrollmentCode:   "must-not-be-embedded",
	}
	opts := serviceInstallOptions{Config: cfg}
	want := []string{
		"--api-url", "https://api.example.test",
		"--state-dir", `C:\ProgramData\SambaMedia\agent`,
		"--interval", "45s",
		"--command-key-id", "prod-1",
		"--command-public-key", "ed25519-public-key",
	}
	if got := opts.serviceArgs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("serviceArgs() = %#v, want %#v", got, want)
	}
	for _, arg := range opts.serviceArgs() {
		if arg == cfg.EnrollmentCode {
			t.Fatal("serviceArgs embedded the enrollment code")
		}
	}

	opts.EnvFile = `C:\ProgramData\SambaMedia\agent.env`
	wantEnv := []string{"--env-file", `C:\ProgramData\SambaMedia\agent.env`}
	if got := opts.serviceArgs(); !reflect.DeepEqual(got, wantEnv) {
		t.Fatalf("serviceArgs() with env file = %#v, want %#v", got, wantEnv)
	}
}
