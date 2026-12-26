package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/tenant"
)

// Screenshot is a PNG capture stored for a device/command.
type Screenshot struct {
	ID        uuid.UUID  `json:"id"`
	TenantID  uuid.UUID  `json:"-"`
	DeviceID  uuid.UUID  `json:"deviceId"`
	CommandID *uuid.UUID `json:"commandId,omitempty"`
	SHA256    string     `json:"sha256"`
	Bytes     int64      `json:"bytes"`
	CreatedAt time.Time  `json:"createdAt"`
	Content   []byte     `json:"-"`
}

// CreateScreenshot stores a validated PNG for the authenticated device. When
// commandID is provided the command must belong to the same tenant and target
// the device, and must be a screenshot command.
func (s *Store) CreateScreenshot(ctx context.Context, authInfo DeviceAuth, commandID *uuid.UUID, content []byte, sha256Hex string) (*Screenshot, error) {
	if len(content) == 0 {
		return nil, errors.New("store: empty screenshot")
	}
	var out Screenshot
	err := s.WithTenantTx(ctx, tenant.Context{ClientID: authInfo.ClientID}, func(tx pgx.Tx) error {
		if commandID != nil {
			var cmdType string
			err := tx.QueryRow(ctx, `
				SELECT c.type
				FROM commands c
				JOIN command_targets t ON t.command_id = c.id
				WHERE c.id = $1 AND t.device_id = $2 AND c.tenant_id = $3`,
				*commandID, authInfo.DeviceID, authInfo.ClientID).Scan(&cmdType)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return fmt.Errorf("lookup screenshot command: %w", err)
			}
			if cmdType != "screenshot" {
				return ErrInvalidReference
			}
		}
		var cmdParam any
		if commandID != nil {
			cmdParam = *commandID
		}
		var cmdID uuid.NullUUID
		if err := tx.QueryRow(ctx, `
			INSERT INTO screenshots (tenant_id, device_id, command_id, sha256, bytes, content)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, command_id, created_at`,
			authInfo.ClientID, authInfo.DeviceID, cmdParam, sha256Hex, int64(len(content)), content).
			Scan(&out.ID, &cmdID, &out.CreatedAt); err != nil {
			return fmt.Errorf("insert screenshot: %w", err)
		}
		out.TenantID = authInfo.ClientID
		out.DeviceID = authInfo.DeviceID
		out.CommandID = ptrUUID(cmdID)
		out.SHA256 = sha256Hex
		out.Bytes = int64(len(content))
		out.Content = content
		payload := map[string]any{
			"deviceId": authInfo.DeviceID.String(),
			"sha256":   sha256Hex,
			"bytes":    len(content),
		}
		if commandID != nil {
			payload["commandId"] = commandID.String()
		}
		return insertAuditTx(ctx, tx, tenant.Context{ClientID: authInfo.ClientID}, AuditEvent{
			ActorType:  "device",
			ActorID:    authInfo.DeviceID.String(),
			Action:     "screenshot.upload",
			EntityType: "screenshot",
			EntityID:   out.ID.String(),
			Payload:    payload,
		})
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetScreenshot loads one screenshot within the active tenant (RLS scoped).
func (s *Store) GetScreenshot(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Screenshot, error) {
	var out Screenshot
	var cmdID uuid.NullUUID
	var created time.Time
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var err error
		err = tx.QueryRow(ctx, `
			SELECT id, tenant_id, device_id, command_id, sha256, bytes, created_at, content
			FROM screenshots WHERE id = $1`, id).
			Scan(&out.ID, &out.TenantID, &out.DeviceID, &cmdID, &out.SHA256, &out.Bytes, &created, &out.Content)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("get screenshot: %w", err)
		}
		out.CreatedAt = created
		out.CommandID = ptrUUID(cmdID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}
