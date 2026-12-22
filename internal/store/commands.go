package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/sambamedia/samba-media/internal/tenant"
)

var (
	// ErrCommandDuplicate indicates an idempotent replay of a command/result.
	ErrCommandDuplicate = errors.New("store: duplicate command")
	// ErrCommandInProgress indicates the command is already being processed.
	ErrCommandInProgress = errors.New("store: command in progress")
	// ErrCommandState indicates a transition is not allowed in the current state.
	ErrCommandState = errors.New("store: invalid command state")
)

const (
	CommandStatusQueued     = "QUEUED"
	CommandStatusDispatched = "DISPATCHED"
	CommandStatusAcked      = "ACKED"
	CommandStatusRunning    = "RUNNING"
	CommandStatusSucceeded  = "SUCCEEDED"
	CommandStatusFailed     = "FAILED"
	CommandStatusExpired    = "EXPIRED"
	CommandStatusCancelled  = "CANCELLED"
)

// CommandTarget is the per-device state of a command.
type CommandTarget struct {
	DeviceID uuid.UUID  `json:"deviceId"`
	Status   string     `json:"status"`
	Attempts int        `json:"attempts"`
	LockedAt *time.Time `json:"lockedAt,omitempty"`
}

// CommandResultRecord is the persisted result reported by a device.
type CommandResultRecord struct {
	DeviceID   uuid.UUID  `json:"deviceId"`
	Status     string     `json:"status"`
	ExitCode   *int       `json:"exitCode,omitempty"`
	OutputText string     `json:"outputText,omitempty"`
	ErrorText  string     `json:"errorText,omitempty"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

// Command is the admin/device representation of a signed command.
type Command struct {
	ID             uuid.UUID             `json:"id"`
	Type           string                `json:"type"`
	Payload        map[string]any        `json:"payload"`
	Signature      string                `json:"signature,omitempty"`
	KeyID          string                `json:"keyId,omitempty"`
	Status         string                `json:"status"`
	Nonce          string                `json:"nonce,omitempty"`
	IdempotencyKey string                `json:"idempotencyKey,omitempty"`
	CreatedAt      time.Time             `json:"createdAt,omitempty"`
	IssuedAt       time.Time             `json:"issuedAt,omitempty"`
	ExpiresAt      time.Time             `json:"expiresAt,omitempty"`
	Targets        []CommandTarget       `json:"targets"`
	Results        []CommandResultRecord `json:"results,omitempty"`
}

// PendingCommand is delivered to a device in the heartbeat response.
type PendingCommand struct {
	CommandID uuid.UUID      `json:"commandId"`
	DeviceID  uuid.UUID      `json:"deviceId"`
	TenantID  uuid.UUID      `json:"tenantId"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	ExpiresAt time.Time      `json:"expiresAt"`
	IssuedAt  time.Time      `json:"issuedAt"`
	Nonce     string         `json:"nonce"`
	Signature string         `json:"signature"`
	KeyID     string         `json:"keyId"`
}

// CreateCommandInput holds a validated, signed command ready to enqueue.
type CreateCommandInput struct {
	ID             uuid.UUID
	Type           string
	Payload        map[string]any
	Signature      string
	KeyID          string
	Nonce          string
	IdempotencyKey string
	CreatedBy      *uuid.UUID
	DeviceID       uuid.UUID
	IssuedAt       time.Time
	ExpiresAt      time.Time
}

// CommandResultInput is the result reported by an agent.
type CommandResultInput struct {
	Status     string
	ExitCode   *int
	OutputText string
	ErrorText  string
	StartedAt  *time.Time
	FinishedAt *time.Time
}

// CreateCommand inserts a signed command and its target. If IdempotencyKey
// already exists for the tenant, it returns the existing command with
// duplicate=true and does not enqueue a new one.
func (s *Store) CreateCommand(ctx context.Context, tc tenant.Context, input CreateCommandInput) (*Command, bool, error) {
	if input.ID == uuid.Nil || input.DeviceID == uuid.Nil || input.Signature == "" || input.KeyID == "" || input.Nonce == "" {
		return nil, false, errors.New("store: incomplete command input")
	}
	var out *Command
	duplicate := false
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if input.IdempotencyKey != "" {
			existingID, err := commandIDByIdempotencyTx(ctx, tx, input.IdempotencyKey)
			if err != nil {
				return err
			}
			if existingID != uuid.Nil {
				cmd, err := loadCommandTx(ctx, tx, existingID)
				if err != nil {
					return err
				}
				out, duplicate = cmd, true
				return nil
			}
		}
		var deviceStatus string
		if err := tx.QueryRow(ctx, `SELECT status FROM devices WHERE id = $1`, input.DeviceID).Scan(&deviceStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("lookup command device: %w", err)
		}
		if deviceStatus == "retired" {
			return ErrCommandState
		}
		payloadRaw, err := json.Marshal(input.Payload)
		if err != nil {
			return fmt.Errorf("marshal command payload: %w", err)
		}
		var idem any
		if input.IdempotencyKey != "" {
			idem = input.IdempotencyKey
		}
		var createdBy any
		if input.CreatedBy != nil && *input.CreatedBy != uuid.Nil {
			createdBy = *input.CreatedBy
		}
		var tag pgconn.CommandTag
		if input.IdempotencyKey != "" {
			tag, err = tx.Exec(ctx, `
				INSERT INTO commands (id, tenant_id, type, payload_json, signature, key_id, created_by,
					idempotency_key, created_at, issued_at, expires_at, nonce, status)
				VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10, $11, $12, 'QUEUED')
				ON CONFLICT (tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING`,
				input.ID, tc.ClientID, input.Type, string(payloadRaw), input.Signature, input.KeyID,
				createdBy, idem, input.IssuedAt.UTC(), input.IssuedAt.UTC(), input.ExpiresAt.UTC(), input.Nonce)
		} else {
			tag, err = tx.Exec(ctx, `
				INSERT INTO commands (id, tenant_id, type, payload_json, signature, key_id, created_by,
					created_at, issued_at, expires_at, nonce, status)
				VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10, $11, 'QUEUED')`,
				input.ID, tc.ClientID, input.Type, string(payloadRaw), input.Signature, input.KeyID,
				createdBy, input.IssuedAt.UTC(), input.IssuedAt.UTC(), input.ExpiresAt.UTC(), input.Nonce)
		}
		if err != nil {
			return fmt.Errorf("insert command: %w", err)
		}
		if tag.RowsAffected() == 0 {
			existingID, err := commandIDByIdempotencyTx(ctx, tx, input.IdempotencyKey)
			if err != nil {
				return err
			}
			cmd, err := loadCommandTx(ctx, tx, existingID)
			if err != nil {
				return err
			}
			out, duplicate = cmd, true
			return nil
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO command_targets (command_id, device_id, tenant_id, status, attempts)
			VALUES ($1, $2, $3, 'QUEUED', 0)`,
			input.ID, input.DeviceID, tc.ClientID); err != nil {
			return fmt.Errorf("insert command target: %w", err)
		}
		// Audit every logical lifecycle transition up to QUEUED.
		events := []struct {
			action string
			status string
		}{
			{"command.created", "CREATED"},
			{"command.validated", "VALIDATED"},
			{"command.signed", "SIGNED"},
			{"command.queued", "QUEUED"},
		}
		for _, ev := range events {
			if err := insertAuditTx(ctx, tx, tc, AuditEvent{
				ActorType:  "user",
				ActorID:    tc.UserID.String(),
				Action:     ev.action,
				EntityType: "command",
				EntityID:   input.ID.String(),
				Payload: map[string]any{
					"status": ev.status, "type": input.Type, "deviceId": input.DeviceID.String(),
					"expiresAt": input.ExpiresAt.UTC().Format(time.RFC3339Nano), "keyId": input.KeyID,
				},
			}); err != nil {
				return err
			}
		}
		cmd, err := loadCommandTx(ctx, tx, input.ID)
		if err != nil {
			return err
		}
		out = cmd
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return out, duplicate, nil
}

func commandIDByIdempotencyTx(ctx context.Context, tx pgx.Tx, key string) (uuid.UUID, error) {
	if key == "" {
		return uuid.Nil, nil
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM commands WHERE idempotency_key = $1`, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("lookup command idempotency: %w", err)
	}
	return id, nil
}

func loadCommandTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*Command, error) {
	var c Command
	var payloadRaw []byte
	var createdBy uuid.NullUUID
	var idem sql.NullString
	err := tx.QueryRow(ctx, `
		SELECT id, type, payload_json, signature, key_id, status, nonce,
		       idempotency_key, created_at, issued_at, expires_at, created_by
		FROM commands WHERE id = $1`, id).
		Scan(&c.ID, &c.Type, &payloadRaw, &c.Signature, &c.KeyID, &c.Status, &c.Nonce,
			&idem, &c.CreatedAt, &c.IssuedAt, &c.ExpiresAt, &createdBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load command: %w", err)
	}
	if len(payloadRaw) > 0 {
		if err := json.Unmarshal(payloadRaw, &c.Payload); err != nil {
			return nil, fmt.Errorf("decode command payload: %w", err)
		}
	}
	if c.Payload == nil {
		c.Payload = map[string]any{}
	}
	if idem.Valid {
		c.IdempotencyKey = idem.String
	}
	c.Targets = []CommandTarget{}
	rows, err := tx.Query(ctx, `
		SELECT device_id, status, attempts, locked_at
		FROM command_targets WHERE command_id = $1 ORDER BY device_id`, id)
	if err != nil {
		return nil, fmt.Errorf("load command targets: %w", err)
	}
	for rows.Next() {
		var t CommandTarget
		var locked sql.NullTime
		if err := rows.Scan(&t.DeviceID, &t.Status, &t.Attempts, &locked); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan command target: %w", err)
		}
		t.LockedAt = ptrTime(locked)
		c.Targets = append(c.Targets, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rrows, err := tx.Query(ctx, `
		SELECT device_id, status, exit_code, output_text, error_text, started_at, finished_at
		FROM command_results WHERE command_id = $1 ORDER BY device_id`, id)
	if err != nil {
		return nil, fmt.Errorf("load command results: %w", err)
	}
	for rrows.Next() {
		var r CommandResultRecord
		var exitCode sql.NullInt64
		var outText, errText sql.NullString
		var started, finished sql.NullTime
		if err := rrows.Scan(&r.DeviceID, &r.Status, &exitCode, &outText, &errText, &started, &finished); err != nil {
			rrows.Close()
			return nil, fmt.Errorf("scan command result: %w", err)
		}
		if exitCode.Valid {
			v := int(exitCode.Int64)
			r.ExitCode = &v
		}
		r.OutputText = outText.String
		r.ErrorText = errText.String
		r.StartedAt = ptrTime(started)
		r.FinishedAt = ptrTime(finished)
		c.Results = append(c.Results, r)
	}
	rrows.Close()
	return &c, rrows.Err()
}

// GetCommand returns a tenant command including targets/results, expiring
// stale targets first.
func (s *Store) GetCommand(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Command, error) {
	var out *Command
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if _, err := expireCommandsTx(ctx, tx, tc.ClientID, time.Now().UTC()); err != nil {
			return err
		}
		cmd, err := loadCommandTx(ctx, tx, id)
		if err != nil {
			return err
		}
		out = cmd
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListCommands returns recent tenant commands, optionally filtered by device.
func (s *Store) ListCommands(ctx context.Context, tc tenant.Context, deviceID *uuid.UUID, limit int) ([]Command, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	out := []Command{}
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if _, err := expireCommandsTx(ctx, tx, tc.ClientID, time.Now().UTC()); err != nil {
			return err
		}
		var rows pgx.Rows
		var err error
		if deviceID != nil {
			rows, err = tx.Query(ctx, `
				SELECT c.id FROM commands c
				JOIN command_targets t ON t.command_id = c.id
				WHERE t.device_id = $1
				ORDER BY c.created_at DESC LIMIT $2`, *deviceID, limit)
		} else {
			rows, err = tx.Query(ctx, `SELECT id FROM commands ORDER BY created_at DESC LIMIT $1`, limit)
		}
		if err != nil {
			return fmt.Errorf("list commands: %w", err)
		}
		ids := []uuid.UUID{}
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, id := range ids {
			cmd, err := loadCommandTx(ctx, tx, id)
			if err != nil {
				return err
			}
			out = append(out, *cmd)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CancelCommand cancels all non-terminal targets of a queued/running command.
func (s *Store) CancelCommand(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Command, error) {
	var out *Command
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if _, err := expireCommandsTx(ctx, tx, tc.ClientID, time.Now().UTC()); err != nil {
			return err
		}
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM commands WHERE id = $1 FOR UPDATE`, id).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock command for cancel: %w", err)
		}
		switch status {
		case CommandStatusSucceeded, CommandStatusFailed, CommandStatusExpired, CommandStatusCancelled, "VERIFIED":
			return ErrCommandState
		}
		if _, err := tx.Exec(ctx, `
			UPDATE command_targets SET status = 'CANCELLED', locked_at = NULL
			WHERE command_id = $1 AND status IN ('QUEUED','DISPATCHED','ACKED','RUNNING')`, id); err != nil {
			return fmt.Errorf("cancel command targets: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM command_locks WHERE command_id = $1`, id); err != nil {
			return fmt.Errorf("delete command locks: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE commands SET status = 'CANCELLED' WHERE id = $1`, id); err != nil {
			return fmt.Errorf("cancel command: %w", err)
		}
		if err := insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType: "user", ActorID: tc.UserID.String(), Action: "command.cancelled",
			EntityType: "command", EntityID: id.String(), Payload: map[string]any{"status": "CANCELLED"},
		}); err != nil {
			return err
		}
		cmd, err := loadCommandTx(ctx, tx, id)
		if err != nil {
			return err
		}
		out = cmd
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func expireCommandsTx(ctx context.Context, tx pgx.Tx, clientID uuid.UUID, now time.Time) (int, error) {
	type row struct {
		commandID uuid.UUID
		deviceID  uuid.UUID
	}
	rows, err := tx.Query(ctx, `
		SELECT t.command_id, t.device_id
		FROM command_targets t
		JOIN commands c ON c.id = t.command_id
		WHERE t.tenant_id = $1
		  AND c.expires_at <= $2
		  AND t.status IN ('QUEUED','DISPATCHED','ACKED')
		FOR UPDATE OF t`, clientID, now.UTC())
	if err != nil {
		return 0, fmt.Errorf("select expired commands: %w", err)
	}
	expired := []row{}
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.commandID, &r.deviceID); err != nil {
			rows.Close()
			return 0, err
		}
		expired = append(expired, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	commandIDs := map[uuid.UUID]struct{}{}
	for _, r := range expired {
		if _, err := tx.Exec(ctx, `
			UPDATE command_targets SET status = 'EXPIRED', locked_at = NULL
			WHERE command_id = $1 AND device_id = $2`, r.commandID, r.deviceID); err != nil {
			return 0, fmt.Errorf("expire command target: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM command_locks WHERE command_id = $1 AND device_id = $2`,
			r.commandID, r.deviceID); err != nil {
			return 0, fmt.Errorf("delete expired lock: %w", err)
		}
		if err := insertAuditTx(ctx, tx, tenant.Context{ClientID: clientID}, AuditEvent{
			ActorType: "system", ActorID: "expiry", Action: "command.expired",
			EntityType: "command", EntityID: r.commandID.String(),
			Payload: map[string]any{"status": "EXPIRED", "deviceId": r.deviceID.String()},
		}); err != nil {
			return 0, err
		}
		commandIDs[r.commandID] = struct{}{}
	}
	for id := range commandIDs {
		if err := recalcCommandStatusTx(ctx, tx, id); err != nil {
			return 0, err
		}
	}
	return len(expired), nil
}

func recalcCommandStatusTx(ctx context.Context, tx pgx.Tx, commandID uuid.UUID) error {
	rows, err := tx.Query(ctx, `SELECT status FROM command_targets WHERE command_id = $1`, commandID)
	if err != nil {
		return fmt.Errorf("load target statuses: %w", err)
	}
	statuses := []string{}
	for rows.Next() {
		var st string
		if err := rows.Scan(&st); err != nil {
			rows.Close()
			return err
		}
		statuses = append(statuses, st)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(statuses) == 0 {
		return nil
	}
	counts := map[string]int{}
	for _, st := range statuses {
		counts[st]++
	}
	total := len(statuses)
	var next string
	switch {
	case counts[CommandStatusSucceeded] == total:
		next = CommandStatusSucceeded
	case counts[CommandStatusCancelled] == total:
		next = CommandStatusCancelled
	case counts[CommandStatusExpired] == total:
		next = CommandStatusExpired
	case counts[CommandStatusSucceeded]+counts[CommandStatusFailed]+counts[CommandStatusExpired]+counts[CommandStatusCancelled] == total:
		next = CommandStatusFailed
	case counts[CommandStatusRunning] > 0:
		next = CommandStatusRunning
	case counts[CommandStatusAcked] > 0:
		next = CommandStatusAcked
	case counts[CommandStatusDispatched] > 0:
		next = CommandStatusDispatched
	default:
		next = CommandStatusQueued
	}
	if _, err := tx.Exec(ctx, `UPDATE commands SET status = $2 WHERE id = $1 AND status <> $2`, commandID, next); err != nil {
		return fmt.Errorf("update command status: %w", err)
	}
	return nil
}

// ClaimPendingCommands expires stale commands and leases up to 10 pending
// commands for the authenticated device. Concurrent pollers cannot claim the
// same target due to row locks and SKIP LOCKED.
func (s *Store) ClaimPendingCommands(ctx context.Context, authInfo DeviceAuth, leaseTTL time.Duration, maxAttempts int, now time.Time) ([]PendingCommand, error) {
	if leaseTTL <= 0 {
		return nil, errors.New("store: lease TTL must be positive")
	}
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	now = now.UTC()
	tc := tenant.Context{ClientID: authInfo.ClientID}
	out := []PendingCommand{}
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if _, err := expireCommandsTx(ctx, tx, authInfo.ClientID, now); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT c.id, c.tenant_id, c.type, c.payload_json, c.signature, c.key_id,
			       c.issued_at, c.expires_at, c.nonce, t.device_id, t.status, t.attempts
			FROM command_targets t
			JOIN commands c ON c.id = t.command_id
			LEFT JOIN command_locks l ON l.command_id = t.command_id AND l.device_id = t.device_id
			WHERE t.tenant_id = $1
			  AND t.device_id = $2
			  AND t.attempts < LEAST(t.max_attempts, $3::int)
			  AND c.expires_at > $4
			  AND (
			    t.status = 'QUEUED'
			    OR (t.status = 'DISPATCHED' AND (l.locked_until IS NULL OR l.locked_until <= $4))
			    OR (t.status IN ('ACKED','RUNNING') AND t.updated_at <= $5)
			  )
			ORDER BY c.created_at ASC, c.id ASC
			FOR UPDATE OF t SKIP LOCKED
			LIMIT 10`, authInfo.ClientID, authInfo.DeviceID, maxAttempts, now, now.Add(-leaseTTL))
		if err != nil {
			return fmt.Errorf("claim commands: %w", err)
		}
		type candidate struct {
			cmdID     uuid.UUID
			tenantID  uuid.UUID
			typ       string
			payload   []byte
			signature string
			keyID     string
			issuedAt  time.Time
			expiresAt time.Time
			nonce     string
			deviceID  uuid.UUID
			status    string
			attempts  int
		}
		candidates := []candidate{}
		for rows.Next() {
			var c candidate
			if err := rows.Scan(&c.cmdID, &c.tenantID, &c.typ, &c.payload, &c.signature, &c.keyID,
				&c.issuedAt, &c.expiresAt, &c.nonce, &c.deviceID, &c.status, &c.attempts); err != nil {
				rows.Close()
				return fmt.Errorf("scan pending command: %w", err)
			}
			candidates = append(candidates, c)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		seenCommands := map[uuid.UUID]struct{}{}
		for _, c := range candidates {
			if _, err := tx.Exec(ctx, `
				UPDATE command_targets
				SET status = 'DISPATCHED', attempts = attempts + 1, locked_at = $3
				WHERE command_id = $1 AND device_id = $2`, c.cmdID, c.deviceID, now); err != nil {
				return fmt.Errorf("lease command target: %w", err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO command_locks (command_id, device_id, locked_at, locked_until)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (command_id, device_id)
				DO UPDATE SET locked_at = EXCLUDED.locked_at, locked_until = EXCLUDED.locked_until`,
				c.cmdID, c.deviceID, now, now.Add(leaseTTL)); err != nil {
				return fmt.Errorf("upsert command lock: %w", err)
			}
			if c.status != CommandStatusDispatched {
				if err := insertAuditTx(ctx, tx, tc, AuditEvent{
					ActorType: "device", ActorID: authInfo.DeviceID.String(), Action: "command.dispatched",
					EntityType: "command", EntityID: c.cmdID.String(),
					Payload: map[string]any{"status": "DISPATCHED", "attempt": c.attempts + 1, "deviceId": authInfo.DeviceID.String()},
				}); err != nil {
					return err
				}
			}
			seenCommands[c.cmdID] = struct{}{}
			var payload map[string]any
			if err := json.Unmarshal(c.payload, &payload); err != nil {
				return fmt.Errorf("decode pending payload: %w", err)
			}
			if payload == nil {
				payload = map[string]any{}
			}
			out = append(out, PendingCommand{
				CommandID: c.cmdID,
				DeviceID:  authInfo.DeviceID,
				TenantID:  c.tenantID,
				Type:      c.typ,
				Payload:   payload,
				ExpiresAt: c.expiresAt,
				IssuedAt:  c.issuedAt,
				Nonce:     c.nonce,
				Signature: c.signature,
				KeyID:     c.keyID,
			})
		}
		for id := range seenCommands {
			if err := recalcCommandStatusTx(ctx, tx, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func commandHash(signature, payload string) string {
	sum := sha256.Sum256([]byte(signature + "|" + payload))
	return hex.EncodeToString(sum[:])
}

// AckCommand marks a dispatched command as running for the authenticated
// device. Duplicate/replayed ACKs return ErrCommandInProgress or ErrCommandState.
func (s *Store) AckCommand(ctx context.Context, authInfo DeviceAuth, commandID uuid.UUID, now time.Time) error {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	tc := tenant.Context{ClientID: authInfo.ClientID}
	return s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var commandStatus, targetStatus, signature string
		var payloadRaw []byte
		var expiresAt time.Time
		err := tx.QueryRow(ctx, `
			SELECT c.status, t.status, c.signature, c.payload_json, c.expires_at
			FROM commands c JOIN command_targets t ON t.command_id = c.id
			WHERE c.id = $1 AND t.device_id = $2
			FOR UPDATE OF t`, commandID, authInfo.DeviceID).
			Scan(&commandStatus, &targetStatus, &signature, &payloadRaw, &expiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock command for ack: %w", err)
		}
		switch targetStatus {
		case CommandStatusAcked, CommandStatusRunning:
			return ErrCommandInProgress
		case CommandStatusSucceeded, CommandStatusFailed, CommandStatusExpired, CommandStatusCancelled:
			return ErrCommandDuplicate
		case CommandStatusQueued:
			return ErrCommandState
		case CommandStatusDispatched:
		default:
			return ErrCommandState
		}
		if !now.Before(expiresAt) {
			if _, err := tx.Exec(ctx, `UPDATE command_targets SET status='EXPIRED', locked_at=NULL WHERE command_id=$1 AND device_id=$2`, commandID, authInfo.DeviceID); err != nil {
				return err
			}
			_, _ = tx.Exec(ctx, `DELETE FROM command_locks WHERE command_id=$1 AND device_id=$2`, commandID, authInfo.DeviceID)
			_ = insertAuditTx(ctx, tx, tc, AuditEvent{
				ActorType: "device", ActorID: authInfo.DeviceID.String(), Action: "command.expired",
				EntityType: "command", EntityID: commandID.String(),
				Payload: map[string]any{"status": "EXPIRED", "deviceId": authInfo.DeviceID.String()},
			})
			_ = recalcCommandStatusTx(ctx, tx, commandID)
			return ErrCommandState
		}
		if _, err := tx.Exec(ctx, `UPDATE command_targets SET status='ACKED', locked_at=NULL WHERE command_id=$1 AND device_id=$2`, commandID, authInfo.DeviceID); err != nil {
			return fmt.Errorf("ack command target: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM command_locks WHERE command_id=$1 AND device_id=$2`, commandID, authInfo.DeviceID); err != nil {
			return fmt.Errorf("release command lock: %w", err)
		}
		if err := insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType: "device", ActorID: authInfo.DeviceID.String(), Action: "command.acked",
			EntityType: "command", EntityID: commandID.String(),
			Payload: map[string]any{"status": "ACKED", "deviceId": authInfo.DeviceID.String()},
		}); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE command_targets SET status='RUNNING', locked_at=NULL WHERE command_id=$1 AND device_id=$2`, commandID, authInfo.DeviceID); err != nil {
			return fmt.Errorf("mark command running: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO command_executions (command_id, device_id, state, command_hash)
			VALUES ($1, $2, 'RUNNING', $3)
			ON CONFLICT (command_id, device_id, state) DO NOTHING`,
			commandID, authInfo.DeviceID, commandHash(signature, string(payloadRaw))); err != nil {
			return fmt.Errorf("insert command execution: %w", err)
		}
		if err := insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType: "device", ActorID: authInfo.DeviceID.String(), Action: "command.running",
			EntityType: "command", EntityID: commandID.String(),
			Payload: map[string]any{"status": "RUNNING", "deviceId": authInfo.DeviceID.String()},
		}); err != nil {
			return err
		}
		return recalcCommandStatusTx(ctx, tx, commandID)
	})
}

// RecordCommandResult stores an agent result and finalizes the target. Repeated
// or conflicting results are rejected without duplicating effects.
func (s *Store) RecordCommandResult(ctx context.Context, authInfo DeviceAuth, commandID uuid.UUID, input CommandResultInput, now time.Time) error {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	switch input.Status {
	case "DUPLICATE":
		return ErrCommandDuplicate
	case "EN_PROCESO":
		return ErrCommandInProgress
	case CommandStatusSucceeded, CommandStatusFailed, CommandStatusExpired, CommandStatusCancelled:
	default:
		return ErrCommandState
	}
	tc := tenant.Context{ClientID: authInfo.ClientID}
	return s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var commandStatus, targetStatus, signature string
		var payloadRaw []byte
		err := tx.QueryRow(ctx, `
			SELECT c.status, t.status, c.signature, c.payload_json
			FROM commands c JOIN command_targets t ON t.command_id = c.id
			WHERE c.id = $1 AND t.device_id = $2
			FOR UPDATE OF t`, commandID, authInfo.DeviceID).
			Scan(&commandStatus, &targetStatus, &signature, &payloadRaw)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock command for result: %w", err)
		}
		switch targetStatus {
		case CommandStatusSucceeded, CommandStatusFailed, CommandStatusExpired, CommandStatusCancelled:
			if targetStatus == input.Status {
				return ErrCommandDuplicate
			}
			return ErrCommandState
		}
		execState := "ABORTED"
		switch input.Status {
		case CommandStatusSucceeded:
			execState = "SUCCEEDED"
		case CommandStatusFailed:
			execState = "FAILED"
		}
		var exitCode any
		if input.ExitCode != nil {
			exitCode = *input.ExitCode
		}
		var output, errText any
		if input.OutputText != "" {
			output = input.OutputText
		}
		if input.ErrorText != "" {
			errText = input.ErrorText
		}
		var started, finished any
		if input.StartedAt != nil {
			started = input.StartedAt.UTC()
		}
		if input.FinishedAt != nil {
			finished = input.FinishedAt.UTC()
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO command_results (command_id, device_id, status, exit_code, output_text, error_text, started_at, finished_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (command_id, device_id) DO NOTHING`,
			commandID, authInfo.DeviceID, input.Status, exitCode, output, errText, started, finished)
		if err != nil {
			return fmt.Errorf("insert command result: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrCommandDuplicate
		}
		if _, err := tx.Exec(ctx, `UPDATE command_targets SET status = $3, locked_at = NULL WHERE command_id = $1 AND device_id = $2`,
			commandID, authInfo.DeviceID, input.Status); err != nil {
			return fmt.Errorf("finalize command target: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM command_locks WHERE command_id = $1 AND device_id = $2`,
			commandID, authInfo.DeviceID); err != nil {
			return fmt.Errorf("release command lock: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO command_executions (command_id, device_id, state, command_hash, finished_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (command_id, device_id, state) DO UPDATE SET finished_at = EXCLUDED.finished_at`,
			commandID, authInfo.DeviceID, execState, commandHash(signature, string(payloadRaw)), now); err != nil {
			return fmt.Errorf("insert command execution result: %w", err)
		}
		if err := recalcCommandStatusTx(ctx, tx, commandID); err != nil {
			return err
		}
		auditPayload := map[string]any{
			"status": input.Status, "deviceId": authInfo.DeviceID.String(),
		}
		if input.ExitCode != nil {
			auditPayload["exitCode"] = *input.ExitCode
		}
		if input.ErrorText != "" {
			if len(input.ErrorText) > 500 {
				auditPayload["errorText"] = input.ErrorText[:500]
			} else {
				auditPayload["errorText"] = input.ErrorText
			}
		}
		if input.OutputText != "" {
			auditPayload["hasOutput"] = true
		}
		if err := insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType: "device", ActorID: authInfo.DeviceID.String(), Action: "command." + commandResultAction(input.Status),
			EntityType: "command", EntityID: commandID.String(), Payload: auditPayload,
		}); err != nil {
			return err
		}
		return nil
	})
}

func commandResultAction(status string) string {
	switch status {
	case CommandStatusSucceeded:
		return "succeeded"
	case CommandStatusFailed:
		return "failed"
	case CommandStatusExpired:
		return "expired"
	case CommandStatusCancelled:
		return "cancelled"
	default:
		return "result"
	}
}
