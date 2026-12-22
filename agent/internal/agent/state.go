package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ErrNoState indicates that no persisted device identity exists yet.
var ErrNoState = errors.New("agent state not found")

// State is the persisted device identity. Tokens are stored only in state.json
// with 0600 permissions and are never written to logs or the journal.
type State struct {
	DeviceID   string    `json:"deviceId"`
	Token      string    `json:"token"`
	APIURL     string    `json:"apiUrl,omitempty"`
	EnrolledAt time.Time `json:"enrolledAt,omitempty"`
}

// Store persists state and an append-only JSONL journal in a private directory.
type Store struct {
	dir string
}

// NewStore creates the state directory (0700) and returns a Store.
func NewStore(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("state directory is required")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

func (s *Store) statePath() string   { return filepath.Join(s.dir, "state.json") }
func (s *Store) journalPath() string { return filepath.Join(s.dir, "journal.jsonl") }

// Load reads the persisted identity or returns ErrNoState.
func (s *Store) Load() (*State, error) {
	raw, err := os.ReadFile(s.statePath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoState
	}
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, fmt.Errorf("parse state: %w", err)
	}
	if st.DeviceID == "" || st.Token == "" {
		return nil, errors.New("state is incomplete")
	}
	return &st, nil
}

// Save atomically writes the identity with 0600 permissions.
func (s *Store) Save(st *State) error {
	if st == nil || st.DeviceID == "" || st.Token == "" {
		return errors.New("refusing to save incomplete state")
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp state: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod state: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write state: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close state: %w", err)
	}
	if err := os.Rename(tmpName, s.statePath()); err != nil {
		// Windows does not replace an existing destination on rename.
		_ = os.Remove(s.statePath())
		if err2 := os.Rename(tmpName, s.statePath()); err2 != nil {
			return fmt.Errorf("rename state: %w", err2)
		}
	}
	cleanup = false
	return nil
}

type journalEvent struct {
	Time   time.Time      `json:"time"`
	Event  string         `json:"event"`
	Fields map[string]any `json:"fields,omitempty"`
}

// AppendJournal appends one structured event; callers must not include secrets.
func (s *Store) AppendJournal(event string, fields map[string]any) error {
	entry := journalEvent{Time: time.Now().UTC(), Event: event, Fields: fields}
	raw, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal journal: %w", err)
	}
	f, err := os.OpenFile(s.journalPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open journal: %w", err)
	}
	defer f.Close()
	if _, err := f.Write(append(raw, '\n')); err != nil {
		return fmt.Errorf("write journal: %w", err)
	}
	return nil
}
