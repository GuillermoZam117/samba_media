package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("SAMBA_AGENT_STATE_DIR", t.TempDir())
	env := map[string]string{
		"SAMBA_API_URL":               "https://api.example.test",
		"SAMBA_ENROLLMENT_CODE":       "ABC123",
		"SAMBA_AGENT_INTERVAL":        "45s",
		"SAMBA_AGENT_REQUEST_TIMEOUT": "3s",
		"SAMBA_AGENT_VERSION":         "1.2.3",
	}
	cfg, err := LoadConfig(func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.APIURL != "https://api.example.test" || cfg.EnrollmentCode != "ABC123" ||
		cfg.Interval != 45*time.Second || cfg.RequestTimeout != 3*time.Second || cfg.Version != "1.2.3" {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	env["SAMBA_AGENT_INTERVAL"] = "not-a-duration"
	if _, err := LoadConfig(func(k string) (string, bool) { v, ok := env[k]; return v, ok }); err == nil {
		t.Fatal("LoadConfig accepted invalid interval")
	}

	bad := Config{APIURL: "ftp://x", StateDir: "/tmp/x", Interval: time.Second, RequestTimeout: time.Second, Version: "1"}
	if err := bad.Validate(); err == nil {
		t.Fatal("Validate accepted non-http URL")
	}
}

func TestStoreStateAndJournal(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if _, err := store.Load(); !errors.Is(err, ErrNoState) {
		t.Fatalf("Load empty error = %v, want ErrNoState", err)
	}
	st := &State{DeviceID: "dev-1", Token: "secret-token-value", APIURL: "http://127.0.0.1:18081", EnrolledAt: time.Now().UTC()}
	if err := store.Save(st); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatalf("stat state: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("state.json perm = %o, want 600", perm)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.DeviceID != st.DeviceID || got.Token != st.Token {
		t.Fatalf("Load = %+v, want %+v", got, st)
	}

	if err := store.AppendJournal("heartbeat", map[string]any{"desiredRevision": 2}); err != nil {
		t.Fatalf("AppendJournal: %v", err)
	}
	if err := store.AppendJournal("enrolled", map[string]any{"deviceId": st.DeviceID}); err != nil {
		t.Fatalf("AppendJournal 2: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("journal lines = %d, want 2", len(lines))
	}
	var entry journalEvent
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("parse journal line: %v", err)
	}
	if entry.Event != "heartbeat" {
		t.Errorf("journal event = %q, want heartbeat", entry.Event)
	}
	if strings.Contains(string(raw), st.Token) {
		t.Error("journal leaked device token")
	}
}

func TestBackoff(t *testing.T) {
	base, max := 5*time.Second, time.Minute
	noJitter := func() float64 { return 0 }
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{0, 5 * time.Second},
		{1, 10 * time.Second},
		{2, 20 * time.Second},
		{3, 40 * time.Second},
		{4, time.Minute},
		{30, time.Minute},
	}
	for _, tc := range cases {
		if got := Backoff(tc.attempt, base, max, 0, noJitter); got != tc.want {
			t.Errorf("Backoff(%d) = %v, want %v", tc.attempt, got, tc.want)
		}
	}
	low := Backoff(3, base, max, 0.2, func() float64 { return 0 })
	mid := Backoff(3, base, max, 0.2, func() float64 { return 0.5 })
	high := Backoff(3, base, max, 0.2, func() float64 { return 0.999 })
	if low != 32*time.Second || mid != 40*time.Second || high > max || high <= mid {
		t.Errorf("Backoff jitter low=%v mid=%v high=%v", low, mid, high)
	}
}

func TestClientEnrollAndHeartbeatWithResume(t *testing.T) {
	var enrollCalls, heartbeatCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/device/enroll":
			enrollCalls.Add(1)
			if r.Header.Get("Authorization") != "" {
				t.Errorf("enroll unexpectedly sent Authorization")
			}
			if !strings.HasPrefix(r.Header.Get("User-Agent"), "samba-agent/") {
				t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
			}
			var req EnrollRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode enroll: %v", err)
			}
			if req.EnrollmentCode != "CODE1" || req.Hostname == "" || req.OS == "" || req.AgentVersion != "0.1.0" {
				t.Errorf("unexpected enroll request: %+v", req)
			}
			_ = json.NewEncoder(w).Encode(EnrollResponse{DeviceID: "device-1", Token: "dev-token", DesiredRevision: 0})
		case "/v1/device/heartbeat":
			heartbeatCalls.Add(1)
			if r.Header.Get("Authorization") != "Bearer dev-token" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"bad token"}}`))
				return
			}
			var req HeartbeatRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode heartbeat: %v", err)
			}
			if req.AgentVersion != "0.1.0" || req.BootID == "" || req.ProtocolVersion != ProtocolVersion {
				t.Errorf("unexpected heartbeat request: %+v", req)
			}
			_ = json.NewEncoder(w).Encode(HeartbeatResponse{Acknowledged: true, DesiredRevision: 3})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cfg := Config{
		APIURL:         srv.URL,
		StateDir:       t.TempDir(),
		EnrollmentCode: "CODE1",
		Interval:       time.Hour,
		RequestTimeout: 2 * time.Second,
		Version:        "0.1.0",
	}
	a, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	runOne := func(ag *Agent, wantHeartbeats int32) error {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- ag.Run(ctx) }()
		deadline := time.Now().Add(3 * time.Second)
		for heartbeatCalls.Load() < wantHeartbeats {
			if time.Now().After(deadline) {
				cancel()
				return errors.New("timed out waiting for heartbeat")
			}
			time.Sleep(5 * time.Millisecond)
		}
		// Allow the response to be decoded and journaled before canceling.
		time.Sleep(30 * time.Millisecond)
		cancel()
		return <-done
	}
	if err := runOne(a, 1); err != nil {
		t.Fatalf("Run enroll: %v", err)
	}
	if enrollCalls.Load() != 1 || heartbeatCalls.Load() != 1 {
		t.Fatalf("calls enroll=%d heartbeat=%d, want 1/1", enrollCalls.Load(), heartbeatCalls.Load())
	}

	// Second node with the same state dir and no enrollment code resumes identity.
	cfg2 := cfg
	cfg2.EnrollmentCode = ""
	a2, err := New(cfg2, nil)
	if err != nil {
		t.Fatalf("New resume: %v", err)
	}
	if err := runOne(a2, 2); err != nil {
		t.Fatalf("Run resume: %v", err)
	}
	if enrollCalls.Load() != 1 || heartbeatCalls.Load() != 2 {
		t.Fatalf("after resume calls enroll=%d heartbeat=%d, want 1/2", enrollCalls.Load(), heartbeatCalls.Load())
	}
	journal, err := os.ReadFile(filepath.Join(cfg.StateDir, "journal.jsonl"))
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	if !strings.Contains(string(journal), `"event":"enrolled"`) || !strings.Contains(string(journal), `"event":"heartbeat"`) {
		t.Errorf("journal missing lifecycle events: %s", journal)
	}
	if strings.Contains(string(journal), "dev-token") {
		t.Error("journal leaked device token")
	}
}

func TestClientAPIErrorDoesNotLeakToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"invalid token"}}`))
	}))
	defer srv.Close()
	c := NewClient(Config{APIURL: srv.URL, RequestTimeout: time.Second, Version: "0.1.0"})
	_, err := c.Heartbeat(context.Background(), "super-secret-device-token", HeartbeatRequest{AgentVersion: "0.1.0", BootID: "b"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != "unauthorized" {
		t.Fatalf("err = %v, want APIError 401 unauthorized", err)
	}
	if strings.Contains(err.Error(), "super-secret-device-token") {
		t.Fatal("error leaked device token")
	}
}

func TestCapabilitiesReportOnlyImplementedCommands(t *testing.T) {
	env := map[string]string{}
	getenv := func(key string) string { return env[key] }
	caps := capabilitiesFor("linux", getenv)
	if caps["reboot"].(map[string]any)["supported"] != true {
		t.Errorf("linux reboot capability = %v, want true", caps["reboot"])
	}
	if caps["screenshot"].(map[string]any)["supported"] != false {
		t.Errorf("linux screenshot without display = %v, want false", caps["screenshot"])
	}
	env["DISPLAY"] = ":0"
	if capabilitiesFor("linux", getenv)["screenshot"].(map[string]any)["supported"] != true {
		t.Errorf("linux screenshot with DISPLAY = false, want true")
	}
	// Windows screenshot broker is not implemented yet; do not advertise it.
	if capabilitiesFor("windows", getenv)["screenshot"].(map[string]any)["supported"] != false {
		t.Errorf("windows screenshot advertised before Session 1 broker exists")
	}
	if capabilitiesFor("windows", getenv)["reboot"].(map[string]any)["supported"] != true {
		t.Errorf("windows reboot capability = false, want true")
	}
}
