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
	"syscall"

	"github.com/sambamedia/samba-media/agent/internal/agent"
)

func main() {
	cfg, err := agent.LoadConfig(os.LookupEnv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "samba-agent: %v\n", err)
		os.Exit(2)
	}

	var (
		apiURL   = flag.String("api-url", "", "central API base URL (overrides SAMBA_API_URL)")
		stateDir = flag.String("state-dir", "", "directory for identity/journal (overrides SAMBA_AGENT_STATE_DIR)")
		interval = flag.Duration("interval", 0, "heartbeat interval (overrides SAMBA_AGENT_INTERVAL)")
		version  = flag.String("version", "", "reported agent version (overrides SAMBA_AGENT_VERSION)")
		showVer  = flag.Bool("version-only", false, "print version and exit")
	)
	flag.Parse()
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
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "samba-agent: %v\n", err)
		os.Exit(2)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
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
