// Command samba-agent is the minimal Samba Media OS agent: it enrolls once,
// persists its device identity and sends periodic outbound heartbeats.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/sambamedia/samba-media/agent/internal/agent"
)

func main() {
	var (
		apiURL     = flag.String("api-url", "", "central API base URL (overrides SAMBA_API_URL)")
		stateDir   = flag.String("state-dir", "", "directory for identity/journal (overrides SAMBA_AGENT_STATE_DIR)")
		interval   = flag.Duration("interval", 0, "heartbeat interval (overrides SAMBA_AGENT_INTERVAL)")
		version    = flag.String("version", "", "reported agent version (overrides SAMBA_AGENT_VERSION)")
		keyID      = flag.String("command-key-id", "", "accepted command key id (overrides SAMBA_COMMAND_KEY_ID)")
		publicKey  = flag.String("command-public-key", "", "command Ed25519 public key (overrides SAMBA_COMMAND_PUBLIC_KEY)")
		envFile    = flag.String("env-file", "", "path to KEY=VALUE env file (overrides SAMBA_AGENT_ENV_FILE when set)")
		installSvc = flag.Bool("install-service", false, "install the Windows service and exit (Windows only)")
		uninstSvc  = flag.Bool("uninstall-service", false, "stop and remove the Windows service and exit (Windows only)")
		showVer    = flag.Bool("version-only", false, "print version and exit")
	)
	flag.Parse()

	if *uninstSvc {
		if err := uninstallPlatformService(); err != nil {
			fmt.Fprintf(os.Stderr, "samba-agent: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("service removed:", serviceName)
		return
	}

	envPath := strings.TrimSpace(*envFile)
	if envPath == "" {
		if v, ok := os.LookupEnv("SAMBA_AGENT_ENV_FILE"); ok {
			envPath = strings.TrimSpace(v)
		}
	}
	cfg, err := agent.LoadConfigWithFile(envPath, os.LookupEnv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "samba-agent: %v\n", err)
		os.Exit(2)
	}
	if *showVer {
		fmt.Println(cfg.Version)
		return
	}
	if *apiURL != "" {
		cfg.APIURL = *apiURL
	}
	if *stateDir != "" {
		cfg.StateDir = *stateDir
	}
	if *interval > 0 {
		cfg.Interval = *interval
	}
	if *version != "" {
		cfg.Version = *version
	}
	if *keyID != "" {
		cfg.CommandKeyID = *keyID
	}
	if *publicKey != "" {
		cfg.CommandPublicKey = *publicKey
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "samba-agent: %v\n", err)
		os.Exit(2)
	}

	if *installSvc {
		opts := serviceInstallOptions{EnvFile: envPath, Config: cfg}
		if err := installPlatformService(opts); err != nil {
			fmt.Fprintf(os.Stderr, "samba-agent: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("service installed:", serviceName)
		return
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if isWindowsService() {
		if err := runPlatformService(cfg, logger); err != nil {
			logger.Error("service stopped with error", "error", err)
			os.Exit(1)
		}
		return
	}

	a, err := agent.New(cfg, logger)
	if err != nil {
		logger.Error("initialization failed", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := a.Run(ctx); err != nil {
		logger.Error("agent stopped with error", "error", err)
		os.Exit(1)
	}
}
