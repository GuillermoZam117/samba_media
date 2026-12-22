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
	TenantID   string    `json:"tenantId,omitempty"`
	Token      string    `json:"token"`
	APIURL     string    `json:"apiUrl,omitempty"`
	EnrolledAt time.Time `json:"enrolledAt,omitempty"`
}

// CommandRecord is the durable local state of a processed command. It is
// written before execution (especially before reboot) and finalized once the
// agent has a terminal result.
type CommandRecord struct {
	CommandID string         `json:"commandId"`
	Hash      string         `json:"hash"`
	State     string         `json:"state"`
	Result    *CommandResult `json:"result,omitempty"`
	UpdatedAt time.Time      `json:"updatedAt"`
	BootID    string         `json:"bootId,omitempty"`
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

func (s *Store) statePath() string    { return filepath.Join(s.dir, "state.json") }
func (s *Store) journalPath() string  { return filepath.Join(s.dir, "journal.jsonl") }
func (s *Store) commandsPath() string { return filepath.Join(s.dir, "commands.json") }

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
	return writePrivateFile(s.statePath(), raw)
}

// LoadCommandRecords reads local command records; a missing file yields an
// empty map.
func (s *Store) LoadCommandRecords() (map[string]CommandRecord, error) {
	raw, err := os.ReadFile(s.commandsPath())
	if errors.Is(err, os.ErrNotExist) {
		return map[string]CommandRecord{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read command records: %w", err)
	}
	records := map[string]CommandRecord{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &records); err != nil {
			return nil, fmt.Errorf("parse command records: %w", err)
		}
	}
	if records == nil {
		records = map[string]CommandRecord{}
	}
	return records, nil
}

// SaveCommandRecord updates one local command record atomically with 0600
// permissions, pruning old records to keep the file bounded.
func (s *Store) SaveCommandRecord(rec CommandRecord) error {
	if rec.CommandID == "" || rec.State == "" {
		return errors.New("refusing to save incomplete command record")
	}
	records, err := s.LoadCommandRecords()
	if err != nil {
		return err
	}
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = time.Now().UTC()
	}
	rec.UpdatedAt = rec.UpdatedAt.UTC()
	records[rec.CommandID] = rec
	cutoff := time.Now().UTC().Add(-7 * 24 * time.Hour)
	for id, r := range records {
		if !r.UpdatedAt.IsZero() && r.UpdatedAt.Before(cutoff) && id != rec.CommandID {
			delete(records, id)
		}
	}
	raw, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal command records: %w", err)
	}
	return writePrivateFile(s.commandsPath(), raw)
}

func writePrivateFile(path string, raw []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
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
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		// Windows does not replace an existing destination on rename.
		_ = os.Remove(path)
		if err2 := os.Rename(tmpName, path); err2 != nil {
			return fmt.Errorf("rename temp file: %w", err2)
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
