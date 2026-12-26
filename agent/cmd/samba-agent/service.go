package main

import (
	"strings"

	"github.com/sambamedia/samba-media/agent/internal/agent"
)

const (
	serviceName        = "SambaMediaAgent"
	serviceDisplayName = "Samba Media Agent"
	serviceDescription = "Samba Media OS agent: outbound heartbeat and signed commands"
)

// serviceInstallOptions describes how the Windows service should be launched.
// When EnvFile is set the service only embeds the env file path so operators
// can rotate configuration without reinstalling; otherwise the effective
// non-secret configuration is embedded as command-line flags.
type serviceInstallOptions struct {
	EnvFile string
	Config  agent.Config
}

func (o serviceInstallOptions) serviceArgs() []string {
	if path := strings.TrimSpace(o.EnvFile); path != "" {
		return []string{"--env-file", path}
	}
	args := []string{}
	if v := strings.TrimSpace(o.Config.APIURL); v != "" {
		args = append(args, "--api-url", v)
	}
	if v := strings.TrimSpace(o.Config.StateDir); v != "" {
		args = append(args, "--state-dir", v)
	}
	if o.Config.Interval > 0 {
		args = append(args, "--interval", o.Config.Interval.String())
	}
	if v := strings.TrimSpace(o.Config.CommandKeyID); v != "" {
		args = append(args, "--command-key-id", v)
	}
	if v := strings.TrimSpace(o.Config.CommandPublicKey); v != "" {
		args = append(args, "--command-public-key", v)
	}
	return args
}
