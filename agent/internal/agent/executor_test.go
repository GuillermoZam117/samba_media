package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScreenshotHeadlessFailsClean(t *testing.T) {
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		Getenv:   func(string) string { return "" },
		LookPath: func(string) (string, error) { t.Fatal("LookPath called in headless mode"); return "", nil },
		Now:      time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-1", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "no graphical session") {
		t.Fatalf("headless result = %+v, want FAILED with no graphical session", res)
	}
}

func TestScreenshotWaylandWithoutGrimFailsClean(t *testing.T) {
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		Getenv: func(key string) string {
			if key == "WAYLAND_DISPLAY" {
				return "wayland-0"
			}
			return ""
		},
		LookPath: func(name string) (string, error) { return "", errors.New("not found") },
		Now:      time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-1", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "grim") {
		t.Fatalf("wayland result = %+v, want FAILED mentioning grim", res)
	}
}

func TestScreenshotX11CapturesPNGMetadata(t *testing.T) {
	dir := t.TempDir()
	pngBytes := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("fake-png-body")...)
	var ranName string
	var ranArgs []string
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: dir,
		Getenv: func(key string) string {
			if key == "DISPLAY" {
				return ":99"
			}
			return ""
		},
		LookPath: func(name string) (string, error) {
			if name == "import" {
				return "/usr/bin/import", nil
			}
			return "", errors.New("not found")
		},
		Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			ranName, ranArgs = name, append([]string(nil), args...)
			if len(args) != 3 || args[0] != "-window" || args[1] != "root" {
				t.Fatalf("unexpected import args: %v", args)
			}
			return nil, os.WriteFile(args[2], pngBytes, 0o600)
		},
		Now: time.Now,
	}
	cmdID := "11111111-1111-4111-8111-111111111111"
	res := exec.Execute(context.Background(), PendingCommand{CommandID: cmdID, Type: "screenshot"})
	if res.Status != "SUCCEEDED" || res.ExitCode == nil || *res.ExitCode != 0 {
		t.Fatalf("screenshot result = %+v, want SUCCEEDED exit 0", res)
	}
	if ranName != "/usr/bin/import" || len(ranArgs) != 3 {
		t.Fatalf("ran %q %v", ranName, ranArgs)
	}
	var meta struct {
		Format string `json:"format"`
		Path   string `json:"path"`
		Bytes  int64  `json:"bytes"`
		SHA256 string `json:"sha256"`
		Tool   string `json:"tool"`
	}
	if err := json.Unmarshal([]byte(res.OutputText), &meta); err != nil {
		t.Fatalf("output metadata JSON: %v (%s)", err, res.OutputText)
	}
	wantSum := sha256.Sum256(pngBytes)
	if meta.Format != "png" || meta.Bytes != int64(len(pngBytes)) || meta.SHA256 != hex.EncodeToString(wantSum[:]) || meta.Tool != "import" {
		t.Fatalf("metadata = %+v", meta)
	}
	if wantPath := filepath.Join(dir, "screenshots", cmdID+".png"); meta.Path != wantPath {
		t.Errorf("metadata path = %q, want %q", meta.Path, wantPath)
	}
	info, err := os.Stat(meta.Path)
	if err != nil || info.Size() != int64(len(pngBytes)) {
		t.Fatalf("captured file stat = %v, %v", info, err)
	}
}

func TestScreenshotNonPNGOutputFails(t *testing.T) {
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		Getenv: func(key string) string {
			if key == "DISPLAY" {
				return ":1"
			}
			return ""
		},
		LookPath: func(name string) (string, error) {
			if name == "scrot" {
				return "/usr/bin/scrot", nil
			}
			return "", errors.New("not found")
		},
		Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			if name != "/usr/bin/scrot" || len(args) != 1 {
				t.Fatalf("unexpected capture command %q %v", name, args)
			}
			return nil, os.WriteFile(args[0], []byte("not a png"), 0o600)
		},
		Now: time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-1", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "PNG") {
		t.Fatalf("non-png result = %+v, want FAILED mentioning PNG", res)
	}
}

func TestRebootLinuxDelayAndImmediate(t *testing.T) {
	var gotName string
	var gotArgs []string
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		LookPath: func(name string) (string, error) {
			switch name {
			case "shutdown":
				return "/sbin/shutdown", nil
			case "systemctl":
				return "/bin/systemctl", nil
			}
			return "", errors.New("not found")
		},
		Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			gotName, gotArgs = name, append([]string(nil), args...)
			return nil, nil
		},
		Now: time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{
		CommandID: "cmd-1", Type: "reboot", Payload: map[string]any{"delaySeconds": float64(30), "reason": "maintenance"},
	})
	if res.Status != "SUCCEEDED" {
		t.Fatalf("delayed reboot result = %+v", res)
	}
	if gotName != "/sbin/shutdown" || strings.Join(gotArgs, " ") != "-r +1" {
		t.Fatalf("delayed reboot ran %q %v", gotName, gotArgs)
	}
	res = exec.Execute(context.Background(), PendingCommand{
		CommandID: "cmd-2", Type: "reboot", Payload: map[string]any{"delaySeconds": float64(0)},
	})
	if res.Status != "SUCCEEDED" {
		t.Fatalf("immediate reboot result = %+v", res)
	}
	if gotName != "/bin/systemctl" || strings.Join(gotArgs, " ") != "reboot --no-block" {
		t.Fatalf("immediate reboot ran %q %v", gotName, gotArgs)
	}
}

func TestRebootWindowsAndFailure(t *testing.T) {
	var gotName string
	var gotArgs []string
	fail := false
	exec := &SystemExecutor{
		GOOS:     "windows",
		StateDir: t.TempDir(),
		LookPath: func(name string) (string, error) { return `C:\Windows\System32\shutdown.exe`, nil },
		Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			gotName, gotArgs = name, append([]string(nil), args...)
			if fail {
				return []byte("access denied"), errors.New("exit status 1")
			}
			return nil, nil
		},
		Now: time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{
		CommandID: "cmd-1", Type: "reboot", Payload: map[string]any{"delaySeconds": float64(15), "reason": "window"},
	})
	if res.Status != "SUCCEEDED" {
		t.Fatalf("windows reboot result = %+v", res)
	}
	if gotName != `C:\Windows\System32\shutdown.exe` || strings.Join(gotArgs, " ") != "/r /t 15 /c window" {
		t.Fatalf("windows reboot ran %q %v", gotName, gotArgs)
	}
	fail = true
	res = exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-2", Type: "reboot", Payload: map[string]any{"delaySeconds": float64(0)}})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "access denied") {
		t.Fatalf("failed reboot result = %+v", res)
	}
}

func TestRebootRejectsInvalidPayloadAndUnknownType(t *testing.T) {
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		Getenv:   os.Getenv,
		LookPath: func(string) (string, error) { t.Fatal("LookPath should not be called"); return "", nil },
		Now:      time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-1", Type: "reboot", Payload: map[string]any{"delaySeconds": float64(-1)}})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "delaySeconds") {
		t.Fatalf("invalid delay result = %+v", res)
	}
	res = exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-2", Type: "shell"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "unsupported") {
		t.Fatalf("unknown type result = %+v", res)
	}
}
