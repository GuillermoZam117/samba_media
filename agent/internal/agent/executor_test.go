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

func TestSystemExecutorNormalizeDefaultsAndStateDirValidation(t *testing.T) {
	// Zero-value hooks are filled by normalize(); headless env fails before LookPath.
	zero := &SystemExecutor{Getenv: func(string) string { return "" }}
	res := zero.Execute(context.Background(), PendingCommand{CommandID: "cmd-1", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "no graphical session") {
		t.Fatalf("zero executor result = %+v, want FAILED no graphical session", res)
	}

	displayOnly := func(key string) string {
		if key == "DISPLAY" {
			return ":0"
		}
		return ""
	}
	noStateDir := &SystemExecutor{GOOS: "linux", Getenv: displayOnly, Now: time.Now}
	res = noStateDir.Execute(context.Background(), PendingCommand{CommandID: "cmd-2", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "state directory is not configured") {
		t.Fatalf("missing state dir result = %+v", res)
	}

	blocker := filepath.Join(t.TempDir(), "regular-file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	unwritable := &SystemExecutor{
		GOOS:     "linux",
		StateDir: blocker,
		Getenv:   displayOnly,
		LookPath: func(string) (string, error) {
			t.Fatal("LookPath called before output directory was created")
			return "", nil
		},
		Now: time.Now,
	}
	res = unwritable.Execute(context.Background(), PendingCommand{CommandID: "cmd-3", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "create output directory") {
		t.Fatalf("mkdir failure result = %+v", res)
	}
}

func TestScreenshotX11FailureModes(t *testing.T) {
	newExec := func(look func(string) (string, error), run func(context.Context, string, ...string) ([]byte, error)) *SystemExecutor {
		return &SystemExecutor{
			GOOS:     "linux",
			StateDir: t.TempDir(),
			Getenv: func(key string) string {
				if key == "DISPLAY" {
					return ":42"
				}
				return ""
			},
			LookPath: look,
			Run:      run,
			Now:      time.Now,
		}
	}

	res := newExec(func(string) (string, error) { return "", errors.New("not found") }, nil).
		Execute(context.Background(), PendingCommand{CommandID: "cmd-1", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "no supported capture tool") {
		t.Fatalf("no tool result = %+v", res)
	}

	scrotOnly := func(name string) (string, error) {
		if name == "scrot" {
			return "/usr/bin/scrot", nil
		}
		return "", errors.New("not found")
	}
	res = newExec(
		scrotOnly,
		func(context.Context, string, ...string) ([]byte, error) {
			return []byte("cannot open display"), errors.New("exit status 1")
		},
	).Execute(context.Background(), PendingCommand{CommandID: "cmd-2", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "scrot failed") || !strings.Contains(res.ErrorText, "cannot open display") {
		t.Fatalf("capture failure result = %+v", res)
	}

	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	res = newExec(
		scrotOnly,
		func(ctx context.Context, _ string, _ ...string) ([]byte, error) { return nil, ctx.Err() },
	).Execute(expired, PendingCommand{CommandID: "cmd-3", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "timed out") {
		t.Fatalf("timeout result = %+v", res)
	}

	pathTool := scrotOnly
	res = newExec(pathTool, func(context.Context, string, ...string) ([]byte, error) { return nil, nil }).
		Execute(context.Background(), PendingCommand{CommandID: "cmd-4", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "output missing") {
		t.Fatalf("missing output result = %+v", res)
	}

	res = newExec(pathTool, func(_ context.Context, _ string, args ...string) ([]byte, error) {
		return nil, os.WriteFile(args[len(args)-1], nil, 0o600)
	}).Execute(context.Background(), PendingCommand{CommandID: "cmd-5", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "output is empty") {
		t.Fatalf("empty output result = %+v", res)
	}

	res = newExec(pathTool, func(_ context.Context, _ string, args ...string) ([]byte, error) {
		out := args[len(args)-1]
		if err := os.WriteFile(out, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0o600); err != nil {
			return nil, err
		}
		return nil, os.Truncate(out, maxScreenshotSize+1)
	}).Execute(context.Background(), PendingCommand{CommandID: "cmd-6", Type: "screenshot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "exceeds") {
		t.Fatalf("oversize output result = %+v", res)
	}
}

func TestRebootValidationFallbackAndUnavailable(t *testing.T) {
	exec := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		LookPath: func(name string) (string, error) {
			if name == "shutdown" {
				return "/sbin/shutdown", nil
			}
			return "", errors.New("not found")
		},
		Run: func(context.Context, string, ...string) ([]byte, error) { return nil, nil },
		Now: time.Now,
	}
	res := exec.Execute(context.Background(), PendingCommand{
		CommandID: "cmd-1", Type: "reboot", Payload: map[string]any{"reason": 42},
	})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "reason must be a string") {
		t.Fatalf("invalid reason result = %+v", res)
	}
	res = exec.Execute(context.Background(), PendingCommand{
		CommandID: "cmd-2", Type: "reboot", Payload: map[string]any{"reason": strings.Repeat("x", rebootReasonMax+1)},
	})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "reason must be a string") {
		t.Fatalf("long reason result = %+v", res)
	}

	// Missing delay defaults to 0 and falls back to shutdown when systemctl is absent.
	res = exec.Execute(context.Background(), PendingCommand{CommandID: "cmd-3", Type: "reboot"})
	if res.Status != "SUCCEEDED" || !strings.Contains(res.OutputText, `"tool":"shutdown"`) {
		t.Fatalf("fallback reboot result = %+v", res)
	}

	none := &SystemExecutor{
		GOOS:     "linux",
		StateDir: t.TempDir(),
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
		Now:      time.Now,
	}
	res = none.Execute(context.Background(), PendingCommand{CommandID: "cmd-4", Type: "reboot"})
	if res.Status != "FAILED" || !strings.Contains(res.ErrorText, "reboot unavailable") {
		t.Fatalf("missing reboot tool result = %+v", res)
	}
}

func TestPayloadIntVariants(t *testing.T) {
	cases := []struct {
		name    string
		payload map[string]any
		want    int64
		wantErr bool
	}{
		{"missing", map[string]any{}, 5, false},
		{"nil", map[string]any{"n": nil}, 5, false},
		{"int", map[string]any{"n": 7}, 7, false},
		{"int64", map[string]any{"n": int64(8)}, 8, false},
		{"integral float", map[string]any{"n": float64(9)}, 9, false},
		{"fractional float", map[string]any{"n": 9.5}, 0, true},
		{"json number", map[string]any{"n": json.Number("10")}, 10, false},
		{"string", map[string]any{"n": "11"}, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := payloadInt(tc.payload, "n", 5)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("payloadInt(%v) err = nil, want error", tc.payload)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("payloadInt(%v) = %d, %v; want %d, nil", tc.payload, got, err, tc.want)
			}
		})
	}
}

func TestReadHeadSHA256AndTruncateHelpers(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.png")
	if _, err := readHead(missing, 8); err == nil {
		t.Fatal("readHead(missing) err = nil, want error")
	}
	if _, err := sha256File(missing); err == nil {
		t.Fatal("sha256File(missing) err = nil, want error")
	}
	short := filepath.Join(dir, "short.png")
	if err := os.WriteFile(short, []byte("abc"), 0o600); err != nil {
		t.Fatalf("write short: %v", err)
	}
	if _, err := readHead(short, 8); err == nil {
		t.Fatal("readHead(short) err = nil, want error")
	}
	if got := truncateText("abcdef", 3); got != "abc…" {
		t.Fatalf("truncateText = %q, want abc…", got)
	}

	w := &limitedWriter{max: 5}
	if n, err := w.Write([]byte("abc")); n != 3 || err != nil {
		t.Fatalf("first write = %d, %v", n, err)
	}
	if n, err := w.Write([]byte("defg")); n != 4 || err != nil {
		t.Fatalf("second write = %d, %v (want full input length 4)", n, err)
	}
	if _, err := w.Write([]byte("more")); err != nil {
		t.Fatalf("write past limit err = %v", err)
	}
	if got := w.buf.String(); got != "abcde" {
		t.Fatalf("limitedWriter buffer = %q, want abcde", got)
	}
}
