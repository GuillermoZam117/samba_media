package agent

import (
	"context"
	"crypto/ed25519"
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	mrand "math/rand/v2"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/sambamedia/samba-media/internal/commands"
)

// Agent enrolls once, persists its identity and sends periodic heartbeats.
type Agent struct {
	cfg           Config
	client        *Client
	store         *Store
	logger        *slog.Logger
	executor      CommandExecutor
	commandKeyID  string
	commandPubKey ed25519.PublicKey
	now           func() time.Time
	randFloat     func() float64
	bootID        string
	started       time.Time
	hostname      string
}

// New creates an agent from configuration and starts no goroutines until Run.
func New(cfg Config, logger *slog.Logger) (*Agent, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	store, err := NewStore(cfg.StateDir)
	if err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}
	hostname, err := os.Hostname()
	if err != nil || strings.TrimSpace(hostname) == "" {
		hostname = "unknown"
	}
	keyID := strings.TrimSpace(cfg.CommandKeyID)
	if keyID == "" {
		keyID = DefaultCommandKeyID
	}
	var pub ed25519.PublicKey
	if rawKey := strings.TrimSpace(cfg.CommandPublicKey); rawKey != "" {
		pub, err = commands.ParsePublicKey(rawKey)
		if err != nil {
			return nil, fmt.Errorf("command public key: %w", err)
		}
	} else {
		pub = commands.DevPublicKey()
	}
	return &Agent{
		cfg:           cfg,
		client:        NewClient(cfg),
		store:         store,
		logger:        logger,
		executor:      NewSystemExecutor(cfg.StateDir),
		commandKeyID:  keyID,
		commandPubKey: pub,
		now:           time.Now,
		randFloat:     func() float64 { return mrand.Float64() },
		bootID:        detectBootID(),
		started:       time.Now(),
		hostname:      hostname,
	}, nil
}

// Run enrolls if needed and blocks sending heartbeats until ctx is canceled.
func (a *Agent) Run(ctx context.Context) error {
	state, err := a.store.Load()
	switch {
	case errors.Is(err, ErrNoState):
		if strings.TrimSpace(a.cfg.EnrollmentCode) == "" {
			return errors.New("no stored identity and SAMBA_ENROLLMENT_CODE is not set")
		}
		resp, err := a.client.Enroll(ctx, EnrollRequest{
			EnrollmentCode:  a.cfg.EnrollmentCode,
			Hostname:        a.hostname,
			OS:              runtime.GOOS,
			Arch:            runtime.GOARCH,
			AgentVersion:    a.cfg.Version,
			ProtocolVersion: ProtocolVersion,
			Capabilities:    a.capabilities(),
		})
		if err != nil {
			return fmt.Errorf("enroll device: %w", err)
		}
		state = &State{
			DeviceID:   resp.DeviceID,
			TenantID:   resp.TenantID,
			Token:      resp.Token,
			APIURL:     a.cfg.APIURL,
			EnrolledAt: a.now().UTC(),
		}
		if err := a.store.Save(state); err != nil {
			return err
		}
		_ = a.store.AppendJournal("enrolled", map[string]any{
			"deviceId": resp.DeviceID, "hostname": a.hostname, "os": runtime.GOOS,
			"arch": runtime.GOARCH, "agentVersion": a.cfg.Version,
		})
		a.logger.Info("device enrolled", "device_id", resp.DeviceID, "os", runtime.GOOS, "arch", runtime.GOARCH)
	case err != nil:
		return err
	default:
		a.logger.Info("resuming persisted identity", "device_id", state.DeviceID)
	}

	attempt := 0
	for {
		if ctx.Err() != nil {
			return nil
		}
		if err := a.heartbeatOnce(ctx, state); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			a.logger.Warn("heartbeat failed", "error", err, "attempt", attempt+1)
			_ = a.store.AppendJournal("heartbeat_error", map[string]any{"error": err.Error()})
			wait := Backoff(attempt, minDuration(5*time.Second, a.cfg.Interval), a.cfg.Interval, 0.2, a.randFloat)
			attempt++
			if !a.sleep(ctx, wait) {
				return nil
			}
			continue
		}
		attempt = 0
		wait := a.cfg.Interval + time.Duration(a.randFloat()*0.25*float64(a.cfg.Interval))
		if !a.sleep(ctx, wait) {
			return nil
		}
	}
}

func (a *Agent) heartbeatOnce(ctx context.Context, state *State) error {
	resp, err := a.client.Heartbeat(ctx, state.Token, HeartbeatRequest{
		AgentVersion:    a.cfg.Version,
		ProtocolVersion: ProtocolVersion,
		BootID:          a.bootID,
		UptimeSeconds:   int(a.now().Sub(a.started).Seconds()),
		Capabilities:    a.capabilities(),
	})
	if err != nil {
		return err
	}
	_ = a.store.AppendJournal("heartbeat", map[string]any{
		"desiredRevision": resp.DesiredRevision, "pendingCommands": len(resp.PendingCommands),
	})
	a.logger.Debug("heartbeat acknowledged", "desired_revision", resp.DesiredRevision, "pending_commands", len(resp.PendingCommands))
	if len(resp.PendingCommands) > 0 {
		a.processPendingCommands(ctx, state, resp.PendingCommands)
	}
	return nil
}

func (a *Agent) sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		d = time.Millisecond
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func (a *Agent) capabilities() map[string]any {
	return capabilitiesFor(runtime.GOOS, os.Getenv)
}

// capabilitiesFor reports only implemented capabilities. Windows screenshot
// requires the Session 1 broker (pending), so it is not advertised even when a
// graphical session exists; Linux detects DISPLAY/WAYLAND_DISPLAY.
func capabilitiesFor(goos string, getenv func(string) string) map[string]any {
	hasDisplay := goos != "windows" && (getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != "")
	reboot := goos == "linux" || goos == "windows"
	return map[string]any{
		"heartbeat":  map[string]any{"supported": true},
		"screenshot": map[string]any{"supported": hasDisplay},
		"reboot":     map[string]any{"supported": reboot},
	}
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

func detectBootID() string {
	if runtime.GOOS == "linux" {
		if raw, err := os.ReadFile("/proc/sys/kernel/random/boot_id"); err == nil {
			if id := strings.TrimSpace(string(raw)); id != "" {
				return id
			}
		}
	}
	buf := make([]byte, 16)
	if _, err := crand.Read(buf); err == nil {
		return hex.EncodeToString(buf)
	}
	return fmt.Sprintf("boot-%d", time.Now().UnixNano())
}
