package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	screenshotTimeout = 20 * time.Second
	rebootTimeout     = 15 * time.Second
	maxScreenshotSize = 25 << 20
	maxCommandOutput  = 2048
	rebootReasonMax   = 200
)

// CommandExecutor executes allowlisted commands received from the server.
type CommandExecutor interface {
	Execute(ctx context.Context, cmd PendingCommand) CommandResult
}

// screenshotMetadata is the JSON outputText produced by a screenshot command.
type screenshotMetadata struct {
	Format       string `json:"format,omitempty"`
	Path         string `json:"path,omitempty"`
	Bytes        int64  `json:"bytes,omitempty"`
	SHA256       string `json:"sha256,omitempty"`
	Tool         string `json:"tool,omitempty"`
	ScreenshotID string `json:"screenshotId,omitempty"`
	URL          string `json:"url,omitempty"`
}

// SystemExecutor implements the allowlisted screenshot/reboot commands for
// the local operating system with injectable hooks for tests.
type SystemExecutor struct {
	GOOS     string
	StateDir string
	LookPath func(string) (string, error)
	Run      func(ctx context.Context, name string, args ...string) ([]byte, error)
	Getenv   func(string) string
	Now      func() time.Time
}

// NewSystemExecutor returns an executor wired to the host OS and environment.
func NewSystemExecutor(stateDir string) *SystemExecutor {
	return &SystemExecutor{
		GOOS:     runtime.GOOS,
		StateDir: stateDir,
		LookPath: exec.LookPath,
		Run:      runCommand,
		Getenv:   os.Getenv,
		Now:      time.Now,
	}
}

func (e *SystemExecutor) normalize() {
	if e.GOOS == "" {
		e.GOOS = runtime.GOOS
	}
	if e.LookPath == nil {
		e.LookPath = exec.LookPath
	}
	if e.Run == nil {
		e.Run = runCommand
	}
	if e.Getenv == nil {
		e.Getenv = os.Getenv
	}
	if e.Now == nil {
		e.Now = time.Now
	}
}

// Execute dispatches one verified pending command.
func (e *SystemExecutor) Execute(ctx context.Context, cmd PendingCommand) CommandResult {
	e.normalize()
	switch cmd.Type {
	case "screenshot":
		return e.executeScreenshot(ctx, cmd)
	case "reboot":
		return e.executeReboot(ctx, cmd)
	default:
		return failedResult(e.Now(), "unsupported command type")
	}
}

func (e *SystemExecutor) executeScreenshot(ctx context.Context, cmd PendingCommand) CommandResult {
	started := e.Now().UTC()
	timeout := screenshotTimeout
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	display := strings.TrimSpace(e.Getenv("DISPLAY"))
	wayland := strings.TrimSpace(e.Getenv("WAYLAND_DISPLAY"))
	if display == "" && wayland == "" {
		return failedAt(started, e.Now(), "screenshot unavailable: no graphical session (DISPLAY and WAYLAND_DISPLAY are not set)")
	}
	if strings.TrimSpace(e.StateDir) == "" {
		return failedAt(started, e.Now(), "screenshot unavailable: agent state directory is not configured")
	}

	outPath := filepath.Join(e.StateDir, "screenshots", filepath.Base(cmd.CommandID)+".png")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o700); err != nil {
		return failedAt(started, e.Now(), fmt.Sprintf("screenshot unavailable: create output directory: %v", err))
	}
	_ = os.Remove(outPath)

	type candidate struct {
		tool string
		args []string
	}
	candidates := []candidate{}
	if wayland != "" {
		candidates = append(candidates, candidate{tool: "grim", args: []string{outPath}})
	}
	if display != "" {
		candidates = append(candidates,
			candidate{tool: "import", args: []string{"-window", "root", outPath}},
			candidate{tool: "scrot", args: []string{outPath}},
			candidate{tool: "gnome-screenshot", args: []string{"-f", outPath}},
			candidate{tool: "ffmpeg", args: []string{"-hide_banner", "-loglevel", "error", "-f", "x11grab", "-i", display, "-frames:v", "1", "-y", outPath}},
		)
	}

	var chosen *candidate
	var chosenPath string
	for i := range candidates {
		path, err := e.LookPath(candidates[i].tool)
		if err == nil && path != "" {
			chosen = &candidates[i]
			chosenPath = path
			break
		}
	}
	if chosen == nil {
		if wayland != "" && display == "" {
			return failedAt(started, e.Now(), "screenshot unavailable on Wayland: grim is not installed")
		}
		return failedAt(started, e.Now(), "screenshot unavailable: no supported capture tool found (install grim for Wayland or imagemagick/scrot/gnome-screenshot/ffmpeg for X11)")
	}
	output, err := e.Run(cctx, chosenPath, chosen.args...)
	if err != nil {
		if errors.Is(cctx.Err(), context.DeadlineExceeded) {
			return failedAt(started, e.Now(), fmt.Sprintf("screenshot timed out after %s", timeout))
		}
		msg := fmt.Sprintf("screenshot command %s failed: %v", chosen.tool, err)
		if trimmed := sanitizeOutput(output); trimmed != "" {
			msg += ": " + trimmed
		}
		return failedAt(started, e.Now(), msg)
	}

	info, err := os.Stat(outPath)
	if err != nil {
		return failedAt(started, e.Now(), fmt.Sprintf("screenshot output missing: %v", err))
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return failedAt(started, e.Now(), "screenshot output is empty")
	}
	if info.Size() > maxScreenshotSize {
		_ = os.Remove(outPath)
		return failedAt(started, e.Now(), fmt.Sprintf("screenshot output exceeds %d bytes", maxScreenshotSize))
	}
	pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	head, err := readHead(outPath, len(pngMagic))
	if err != nil || !bytes.Equal(head, pngMagic) {
		_ = os.Remove(outPath)
		return failedAt(started, e.Now(), "screenshot output is not a valid PNG file")
	}
	digest, err := sha256File(outPath)
	if err != nil {
		return failedAt(started, e.Now(), fmt.Sprintf("hash screenshot output: %v", err))
	}
	meta := screenshotMetadata{
		Format: "png", Path: outPath, Bytes: info.Size(), SHA256: digest, Tool: chosen.tool,
	}
	raw, _ := json.Marshal(meta)
	zero := 0
	finished := e.Now().UTC()
	return CommandResult{
		Status: "SUCCEEDED", ExitCode: &zero, OutputText: string(raw),
		StartedAt: &started, FinishedAt: &finished,
	}
}

func (e *SystemExecutor) executeReboot(ctx context.Context, cmd PendingCommand) CommandResult {
	started := e.Now().UTC()
	cctx, cancel := context.WithTimeout(ctx, rebootTimeout)
	defer cancel()

	delay, err := payloadInt(cmd.Payload, "delaySeconds", 0)
	if err != nil || delay < 0 || delay > 3600 {
		return failedAt(started, e.Now(), "reboot payload delaySeconds must be an integer between 0 and 3600")
	}
	reason := "Samba Media remote reboot"
	if raw, ok := cmd.Payload["reason"]; ok {
		s, ok := raw.(string)
		if !ok || len([]rune(s)) > rebootReasonMax {
			return failedAt(started, e.Now(), "reboot payload reason must be a string of at most 200 characters")
		}
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			reason = trimmed
		}
	}

	var tool string
	var toolPath string
	var args []string
	switch e.GOOS {
	case "windows":
		tool = "shutdown"
		args = []string{"/r", "/t", strconv.FormatInt(delay, 10), "/c", reason}
		toolPath, err = e.LookPath(tool)
	default:
		if delay > 0 {
			minutes := (delay + 59) / 60
			if minutes < 1 {
				minutes = 1
			}
			tool = "shutdown"
			args = []string{"-r", "+" + strconv.FormatInt(minutes, 10)}
			toolPath, err = e.LookPath(tool)
		} else {
			if path, lookErr := e.LookPath("systemctl"); lookErr == nil && path != "" {
				tool = "systemctl"
				args = []string{"reboot", "--no-block"}
				toolPath = path
			} else {
				tool = "shutdown"
				args = []string{"-r", "now"}
				toolPath, err = e.LookPath(tool)
			}
		}
	}
	if err != nil || toolPath == "" {
		return failedAt(started, e.Now(), fmt.Sprintf("reboot unavailable: %s not found", tool))
	}
	output, err := e.Run(cctx, toolPath, args...)
	if err != nil {
		msg := fmt.Sprintf("reboot command %s failed: %v", tool, err)
		if trimmed := sanitizeOutput(output); trimmed != "" {
			msg += ": " + trimmed
		}
		return failedAt(started, e.Now(), msg)
	}
	meta := struct {
		Scheduled    bool   `json:"scheduled"`
		DelaySeconds int64  `json:"delaySeconds"`
		Tool         string `json:"tool"`
		Reason       string `json:"reason"`
	}{Scheduled: true, DelaySeconds: delay, Tool: tool, Reason: reason}
	raw, _ := json.Marshal(meta)
	zero := 0
	finished := e.Now().UTC()
	return CommandResult{
		Status: "SUCCEEDED", ExitCode: &zero, OutputText: string(raw),
		StartedAt: &started, FinishedAt: &finished,
	}
}

func failedResult(now time.Time, msg string) CommandResult {
	return CommandResult{Status: "FAILED", ErrorText: msg, StartedAt: &now, FinishedAt: &now}
}

func failedAt(started, now time.Time, msg string) CommandResult {
	finished := now.UTC()
	return CommandResult{
		Status: "FAILED", ErrorText: truncateText(msg, 4096),
		StartedAt: &started, FinishedAt: &finished,
	}
}

func payloadInt(payload map[string]any, key string, def int64) (int64, error) {
	raw, ok := payload[key]
	if !ok || raw == nil {
		return def, nil
	}
	switch v := raw.(type) {
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case float64:
		if v != float64(int64(v)) {
			return 0, errors.New("not an integer")
		}
		return int64(v), nil
	case json.Number:
		return v.Int64()
	default:
		return 0, errors.New("not a number")
	}
}

func readHead(path string, n int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, n)
	_, err = io.ReadFull(f, buf)
	if err != nil {
		return nil, err
	}
	return buf, nil
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sanitizeOutput(raw []byte) string {
	return truncateText(strings.TrimSpace(string(raw)), maxCommandOutput)
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

type limitedWriter struct {
	buf bytes.Buffer
	max int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	remaining := w.max - w.buf.Len()
	if remaining > 0 {
		if len(p) > remaining {
			w.buf.Write(p[:remaining])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

func runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out := &limitedWriter{max: 8 << 10}
	cmd.Stdout = out
	cmd.Stderr = out
	err := cmd.Run()
	return out.buf.Bytes(), err
}
