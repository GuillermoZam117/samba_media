package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/commands"
)

type stubExecutor struct {
	calls  int
	before func()
	result CommandResult
}

func (s *stubExecutor) Execute(ctx context.Context, cmd PendingCommand) CommandResult {
	s.calls++
	if s.before != nil {
		s.before()
	}
	return s.result
}

type recordedResult struct {
	CommandID string
	Result    CommandResult
}

type fakeCommandAPI struct {
	mu              sync.Mutex
	acks            []string
	results         []recordedResult
	conflictResults bool
	srv             *httptest.Server
}

func newFakeCommandAPI(t *testing.T) *fakeCommandAPI {
	t.Helper()
	f := &fakeCommandAPI{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer dev-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"bad token"}}`))
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 4 || parts[0] != "v1" || parts[1] != "commands" {
			http.NotFound(w, r)
			return
		}
		commandID, action := parts[2], parts[3]
		switch action {
		case "ack":
			f.mu.Lock()
			f.acks = append(f.acks, commandID)
			f.mu.Unlock()
			_, _ = w.Write([]byte(`{"status":"ACKED"}`))
		case "result":
			var res CommandResult
			if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
				t.Errorf("decode result: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			f.mu.Lock()
			f.results = append(f.results, recordedResult{CommandID: commandID, Result: res})
			conflict := f.conflictResults
			f.mu.Unlock()
			if conflict {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"error":{"code":"duplicate","message":"already processed"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"status":"OK"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeCommandAPI) snapshot() ([]string, []recordedResult) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.acks...), append([]recordedResult(nil), f.results...)
}

func newTestAgent(t *testing.T, apiURL string) (*Agent, *State) {
	t.Helper()
	cfg := Config{
		APIURL:         apiURL,
		StateDir:       t.TempDir(),
		Interval:       time.Hour,
		RequestTimeout: 2 * time.Second,
		Version:        "0.1.0",
	}
	a, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	state := &State{
		DeviceID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		TenantID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		Token:    "dev-token",
	}
	if err := a.store.Save(state); err != nil {
		t.Fatalf("save state: %v", err)
	}
	return a, state
}

func signedPending(t *testing.T, state *State, typ string, payload map[string]any, issued, expires time.Time) PendingCommand {
	t.Helper()
	normalized, err := commands.NormalizePayload(typ, payload)
	if err != nil {
		t.Fatalf("NormalizePayload: %v", err)
	}
	env := commands.Envelope{
		CommandID: uuid.New(),
		TenantID:  uuid.MustParse(state.TenantID),
		DeviceID:  uuid.MustParse(state.DeviceID),
		Type:      typ,
		Payload:   normalized,
		IssuedAt:  issued,
		ExpiresAt: expires,
		Nonce:     "nonce-test",
	}
	sig, err := commands.DevSigner().Sign(env)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	return PendingCommand{
		CommandID: env.CommandID.String(),
		TenantID:  env.TenantID.String(),
		DeviceID:  env.DeviceID.String(),
		Type:      typ,
		Payload:   payload,
		IssuedAt:  issued,
		ExpiresAt: expires,
		Nonce:     env.Nonce,
		Signature: sig,
		KeyID:     "dev-1",
	}
}

func TestAgentProcessesSignedScreenshotAndDeduplicates(t *testing.T) {
	api := newFakeCommandAPI(t)
	agent, state := newTestAgent(t, api.srv.URL)
	now := time.Now().UTC()
	exec := &stubExecutor{result: CommandResult{Status: "SUCCEEDED", OutputText: `{"path":"/tmp/x.png"}`, ExitCode: intPtrTest(0)}}
	agent.executor = exec

	cmd := signedPending(t, state, "screenshot", map[string]any{"format": "png"}, now.Add(-time.Second), now.Add(time.Minute))
	agent.processPendingCommand(context.Background(), state, cmd)
	if exec.calls != 1 {
		t.Fatalf("executor calls = %d, want 1", exec.calls)
	}
	acks, results := api.snapshot()
	if len(acks) != 1 || acks[0] != cmd.CommandID {
		t.Fatalf("acks = %v, want [%s]", acks, cmd.CommandID)
	}
	if len(results) != 1 || results[0].Result.Status != "SUCCEEDED" || results[0].CommandID != cmd.CommandID {
		t.Fatalf("results = %+v, want one SUCCEEDED", results)
	}
	records, err := agent.store.LoadCommandRecords()
	if err != nil {
		t.Fatalf("LoadCommandRecords: %v", err)
	}
	rec, ok := records[cmd.CommandID]
	if !ok || rec.State != "SUCCEEDED" || rec.Result == nil {
		t.Fatalf("local record = %+v, ok=%v", rec, ok)
	}
	info, err := os.Stat(filepath.Join(agent.cfg.StateDir, "commands.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("commands.json stat = %v, %v; want 0600", info, err)
	}

	// Redelivery does not execute again; it only resends the stored result.
	agent.processPendingCommand(context.Background(), state, cmd)
	if exec.calls != 1 {
		t.Fatalf("executor calls after redelivery = %d, want 1", exec.calls)
	}
	acks, results = api.snapshot()
	if len(acks) != 1 || len(results) != 2 {
		t.Fatalf("after redelivery acks=%d results=%d, want 1/2", len(acks), len(results))
	}
}

func TestAgentRejectsTamperedExpiredAndWrongTarget(t *testing.T) {
	api := newFakeCommandAPI(t)
	agent, state := newTestAgent(t, api.srv.URL)
	now := time.Now().UTC()
	exec := &stubExecutor{result: CommandResult{Status: "SUCCEEDED"}}
	agent.executor = exec

	tampered := signedPending(t, state, "reboot", map[string]any{"delaySeconds": float64(0)}, now.Add(-time.Second), now.Add(time.Minute))
	tampered.Payload["delaySeconds"] = float64(10)
	agent.processPendingCommand(context.Background(), state, tampered)

	badKey := signedPending(t, state, "reboot", map[string]any{"delaySeconds": float64(0)}, now.Add(-time.Second), now.Add(time.Minute))
	badKey.KeyID = "other-key"
	agent.processPendingCommand(context.Background(), state, badKey)

	wrongTarget := signedPending(t, state, "reboot", map[string]any{"delaySeconds": float64(0)}, now.Add(-time.Second), now.Add(time.Minute))
	wrongTarget.DeviceID = uuid.New().String()
	agent.processPendingCommand(context.Background(), state, wrongTarget)

	if exec.calls != 0 {
		t.Fatalf("executor called %d times for rejected commands, want 0", exec.calls)
	}
	acks, results := api.snapshot()
	if len(acks) != 0 {
		t.Fatalf("acks = %v, want none for rejected commands", acks)
	}
	if len(results) != 3 {
		t.Fatalf("results = %d, want 3 error reports", len(results))
	}
	for _, r := range results {
		if r.Result.Status != "FAILED" {
			t.Errorf("rejected result status = %q, want FAILED", r.Result.Status)
		}
		if r.Result.ErrorText == "" {
			t.Error("rejected result missing errorText")
		}
	}
	records, _ := agent.store.LoadCommandRecords()
	if _, poisoned := records[wrongTarget.CommandID]; poisoned {
		t.Error("invalid command was persisted locally")
	}
}

func TestAgentExpiredCommandReportsExpired(t *testing.T) {
	api := newFakeCommandAPI(t)
	agent, state := newTestAgent(t, api.srv.URL)
	now := time.Now().UTC()
	exec := &stubExecutor{result: CommandResult{Status: "SUCCEEDED"}}
	agent.executor = exec
	cmd := signedPending(t, state, "screenshot", nil, now.Add(-2*time.Minute), now.Add(-time.Minute))
	agent.processPendingCommand(context.Background(), state, cmd)
	if exec.calls != 0 {
		t.Fatalf("executor called %d times for expired command", exec.calls)
	}
	acks, results := api.snapshot()
	if len(acks) != 0 {
		t.Fatalf("acks = %v, want none", acks)
	}
	if len(results) != 1 || results[0].Result.Status != "EXPIRED" {
		t.Fatalf("results = %+v, want EXPIRED", results)
	}
}

func TestAgentRebootPersistsPreRebootAndReconcilesAfterBoot(t *testing.T) {
	api := newFakeCommandAPI(t)
	agent, state := newTestAgent(t, api.srv.URL)
	now := time.Now().UTC()
	cmd := signedPending(t, state, "reboot", map[string]any{"delaySeconds": float64(5)}, now.Add(-time.Second), now.Add(time.Minute))

	var sawPreReboot bool
	exec := &stubExecutor{
		result: CommandResult{Status: "SUCCEEDED", OutputText: `{"scheduled":true}`},
		before: func() {
			records, err := agent.store.LoadCommandRecords()
			if err != nil {
				t.Errorf("load records before reboot: %v", err)
				return
			}
			if rec, ok := records[cmd.CommandID]; ok && rec.State == recordStatePreReboot {
				sawPreReboot = true
			}
		},
	}
	agent.executor = exec
	// Simulate a crash right after execution: the result is never delivered to
	// the server, so the command is redelivered after reboot.
	api.conflictResults = true
	agent.processPendingCommand(context.Background(), state, cmd)
	if !sawPreReboot {
		t.Fatal("PRE_REBOOT record was not persisted before executor ran")
	}
	if exec.calls != 1 {
		t.Fatalf("executor calls = %d, want 1", exec.calls)
	}
	// Reset local terminal record to PRE_REBOOT to emulate process death before result persistence,
	// then process the redelivered command on the next boot.
	agent2, err := New(Config{APIURL: api.srv.URL, StateDir: agent.cfg.StateDir, Interval: time.Hour, RequestTimeout: 2 * time.Second, Version: "0.1.0"}, nil)
	if err != nil {
		t.Fatalf("New agent2: %v", err)
	}
	api.conflictResults = false
	if err := agent2.store.SaveCommandRecord(CommandRecord{
		CommandID: cmd.CommandID, Hash: mustCommandHash(t, agent2, state, cmd), State: recordStatePreReboot, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("save pre-reboot record: %v", err)
	}
	exec2 := &stubExecutor{result: CommandResult{Status: "SUCCEEDED"}}
	agent2.executor = exec2
	agent2.processPendingCommand(context.Background(), state, cmd)
	if exec2.calls != 0 {
		t.Fatalf("agent rebooted again after restart: executor calls=%d, want 0", exec2.calls)
	}
	_, results := api.snapshot()
	if len(results) < 2 || results[len(results)-1].Result.Status != "SUCCEEDED" ||
		!strings.Contains(results[len(results)-1].Result.OutputText, "reconciled") {
		t.Fatalf("reconciled results = %+v, want final SUCCEEDED reconciled", results)
	}
}

func mustCommandHash(t *testing.T, agent *Agent, state *State, cmd PendingCommand) string {
	t.Helper()
	_, hash, err := agent.verifyCommand(state, cmd)
	if err != nil {
		t.Fatalf("verifyCommand: %v", err)
	}
	return hash
}

func TestAgentResultConflictIsIgnored(t *testing.T) {
	api := newFakeCommandAPI(t)
	agent, state := newTestAgent(t, api.srv.URL)
	now := time.Now().UTC()
	exec := &stubExecutor{result: CommandResult{Status: "SUCCEEDED"}}
	agent.executor = exec
	api.conflictResults = true
	cmd := signedPending(t, state, "screenshot", nil, now.Add(-time.Second), now.Add(time.Minute))
	agent.processPendingCommand(context.Background(), state, cmd)
	records, err := agent.store.LoadCommandRecords()
	if err != nil {
		t.Fatalf("LoadCommandRecords: %v", err)
	}
	rec := records[cmd.CommandID]
	if rec.State != "SUCCEEDED" || rec.Result == nil {
		t.Fatalf("record after conflict = %+v, want local SUCCEEDED", rec)
	}
}

func intPtrTest(v int) *int { return &v }

func TestConfigCommandKeyDefaultsAndValidation(t *testing.T) {
	t.Setenv("SAMBA_AGENT_STATE_DIR", t.TempDir())
	cfg, err := LoadConfig(func(k string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.CommandKeyID != DefaultCommandKeyID || cfg.CommandPublicKey != "" {
		t.Fatalf("command key defaults = %q/%q", cfg.CommandKeyID, cfg.CommandPublicKey)
	}
	bad := cfg
	bad.CommandPublicKey = "not-a-valid-key"
	if err := bad.Validate(); err == nil {
		t.Fatal("Validate accepted invalid command public key")
	}
}
