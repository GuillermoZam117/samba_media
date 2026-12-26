package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/tenant"
)

// AuditLogEntry is the read model for audit events exposed to the console.
type AuditLogEntry struct {
	ID         uuid.UUID      `json:"id"`
	ActorType  string         `json:"actorType"`
	ActorID    string         `json:"actorId,omitempty"`
	Action     string         `json:"action"`
	EntityType string         `json:"entityType,omitempty"`
	EntityID   string         `json:"entityId,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
	CreatedAt  time.Time      `json:"createdAt"`
}

// ListCommandAudit returns audit events for one command in chronological order.
// The query runs inside the active tenant transaction so RLS scopes the rows.
func (s *Store) ListCommandAudit(ctx context.Context, tc tenant.Context, commandID uuid.UUID) ([]AuditLogEntry, error) {
	events := make([]AuditLogEntry, 0)
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, actor_type, coalesce(actor_id, ''), action,
			       coalesce(entity_type, ''), coalesce(entity_id, ''),
			       payload_json, created_at
			FROM audit_logs
			WHERE entity_type = 'command' AND entity_id = $1
			ORDER BY created_at ASC, id ASC`, commandID.String())
		if err != nil {
			return fmt.Errorf("list command audit: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var e AuditLogEntry
			var payloadRaw []byte
			if err := rows.Scan(&e.ID, &e.ActorType, &e.ActorID, &e.Action,
				&e.EntityType, &e.EntityID, &payloadRaw, &e.CreatedAt); err != nil {
				return fmt.Errorf("scan command audit: %w", err)
			}
			if len(payloadRaw) > 0 {
				var payload map[string]any
				if err := json.Unmarshal(payloadRaw, &payload); err == nil {
					e.Payload = payload
				}
			}
			events = append(events, e)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}
