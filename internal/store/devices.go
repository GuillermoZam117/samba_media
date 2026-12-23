package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/tenant"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDevice(row rowScanner) (*Device, error) {
	var d Device
	var projectID, siteID uuid.NullUUID
	var lastSeen, capReported sql.NullTime
	var capsRaw []byte
	err := row.Scan(
		&d.ID, &d.ClientID, &projectID, &siteID, &d.Name,
		&d.OS, &d.Arch, &d.AgentVersion, &d.PlayerVersion, &d.ProtocolVersion,
		&d.Status, &lastSeen, &capsRaw, &capReported,
		&d.LastBootID, &d.BootCount, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan device: %w", err)
	}
	d.ProjectID = ptrUUID(projectID)
	d.SiteID = ptrUUID(siteID)
	d.LastSeen = ptrTime(lastSeen)
	d.CapabilitiesReported = ptrTime(capReported)
	if len(capsRaw) > 0 {
		var caps map[string]any
		if err := json.Unmarshal(capsRaw, &caps); err == nil {
			d.Capabilities = caps
		}
	}
	return &d, nil
}

const deviceColumns = `id, client_id, project_id, site_id, name,
	coalesce(os, ''), coalesce(arch, ''), coalesce(agent_version, ''),
	coalesce(player_version, ''), coalesce(protocol_version, ''),
	status, last_seen, capabilities_json, capabilities_reported_at,
	coalesce(last_boot_id, ''), boot_count, created_at, updated_at`

// ListDevices returns devices in the active client filtered by scope.
func (s *Store) ListDevices(ctx context.Context, tc tenant.Context, scope auth.Scope) ([]Device, error) {
	out := make([]Device, 0)
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+deviceColumns+` FROM devices ORDER BY name, id`)
		if err != nil {
			return fmt.Errorf("list devices: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			d, err := scanDevice(rows)
			if err != nil {
				return err
			}
			projectID, siteID := uuid.Nil, uuid.Nil
			if d.ProjectID != nil {
				projectID = *d.ProjectID
			}
			if d.SiteID != nil {
				siteID = *d.SiteID
			}
			if scope.AllowsDevice(projectID, siteID) {
				out = append(out, *d)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetDevice returns one device in the active client (RLS scoped).
func (s *Store) GetDevice(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Device, error) {
	var d *Device
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var err error
		d, err = scanDevice(tx.QueryRow(ctx, `SELECT `+deviceColumns+` FROM devices WHERE id = $1`, id))
		return err
	})
	if err != nil {
		return nil, err
	}
	return d, nil
}

// CreateDevice registers a device (not yet enrolled) in the active client.
func (s *Store) CreateDevice(ctx context.Context, tc tenant.Context, input CreateDeviceInput) (*Device, error) {
	var d *Device
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		projectID, siteID, err := resolveScopeRefsTx(ctx, tx, input.ProjectID, input.SiteID)
		if err != nil {
			return err
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `
			INSERT INTO devices (client_id, project_id, site_id, name, os, arch, status)
			VALUES ($1, $2, $3, $4, $5, $6, 'unassigned')
			RETURNING id`,
			tc.ClientID, uuidParam(projectID), uuidParam(siteID), input.Name, input.OS, input.Arch).Scan(&id); err != nil {
			return fmt.Errorf("insert device: %w", err)
		}
		d, err = scanDevice(tx.QueryRow(ctx, `SELECT `+deviceColumns+` FROM devices WHERE id = $1`, id))
		if err != nil {
			return err
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "device.create",
			EntityType: "device",
			EntityID:   id.String(),
			Payload: map[string]any{
				"name": input.Name, "projectId": uuidString(projectID), "siteId": uuidString(siteID),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return d, nil
}

// LookupResourceTenant returns the client_id owning a project/site/device. It
// uses a narrow SECURITY DEFINER function and returns only the tenant id so
// handlers can distinguish cross-tenant (403) from missing (404) resources.
func (s *Store) LookupResourceTenant(ctx context.Context, resource string, id uuid.UUID) (uuid.UUID, bool, error) {
	var owner uuid.NullUUID
	if err := s.pool.QueryRow(ctx, `SELECT authz_lookup_resource_tenant($1, $2)`, resource, id).Scan(&owner); err != nil {
		return uuid.Nil, false, fmt.Errorf("lookup resource tenant: %w", err)
	}
	if !owner.Valid {
		return uuid.Nil, false, nil
	}
	return owner.UUID, true, nil
}

func randomToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// HashSecret returns the SHA-256 hex digest used for enrollment codes, device
// tokens and refresh tokens. Secrets are never stored in plaintext.
func HashSecret(raw string) string { return hashToken(raw) }

// CreateEnrollment creates a single-use, hashed enrollment code and returns
// the plaintext code once.
func (s *Store) CreateEnrollment(ctx context.Context, tc tenant.Context, input CreateEnrollmentInput) (string, time.Time, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, fmt.Errorf("generate enrollment code: %w", err)
	}
	code := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	codeHash := hashToken(code)
	expiresAt := time.Now().UTC().Add(input.TTL)

	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		projectID, siteID, err := resolveScopeRefsTx(ctx, tx, input.ProjectID, input.SiteID)
		if err != nil {
			return err
		}
		var createdBy any
		if input.CreatedBy != nil && *input.CreatedBy != uuid.Nil {
			createdBy = *input.CreatedBy
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `
			INSERT INTO enrollment_codes (client_id, project_id, site_id, code_hash, expires_at, created_by)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id`,
			tc.ClientID, uuidParam(projectID), uuidParam(siteID), codeHash, expiresAt, createdBy).Scan(&id); err != nil {
			return fmt.Errorf("insert enrollment code: %w", err)
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "enrollment.create",
			EntityType: "enrollment_code",
			EntityID:   id.String(),
			Payload: map[string]any{
				"projectId": uuidString(projectID), "siteId": uuidString(siteID),
				"expiresAt": expiresAt.Format(time.RFC3339),
			},
		})
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return code, expiresAt, nil
}

// EnrollDevice consumes an enrollment code atomically, creates the device and
// issues a hashed device token (returned once).
func (s *Store) EnrollDevice(ctx context.Context, codeHash string, input EnrollInput) (*EnrollResult, error) {
	var rec struct {
		ID          uuid.UUID
		ClientID    uuid.UUID
		ProjectID   uuid.NullUUID
		SiteID      uuid.NullUUID
		ExpiresAt   time.Time
		UsedAt      sql.NullTime
		Attempts    int
		MaxAttempts int
	}
	err := s.pool.QueryRow(ctx, `
		SELECT id, client_id, project_id, site_id, expires_at, used_at, attempts, max_attempts
		FROM auth_enrollment_by_hash($1)`, codeHash).
		Scan(&rec.ID, &rec.ClientID, &rec.ProjectID, &rec.SiteID, &rec.ExpiresAt, &rec.UsedAt, &rec.Attempts, &rec.MaxAttempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidEnrollment
	}
	if err != nil {
		return nil, fmt.Errorf("lookup enrollment: %w", err)
	}

	var result EnrollResult
	invalid := false
	err = s.WithTenantTx(ctx, tenant.Context{ClientID: rec.ClientID}, func(tx pgx.Tx) error {
		var expiresAt time.Time
		var usedAt sql.NullTime
		var attempts, maxAttempts int
		err := tx.QueryRow(ctx, `
			SELECT expires_at, used_at, attempts, max_attempts
			FROM enrollment_codes WHERE id = $1 FOR UPDATE`, rec.ID).
			Scan(&expiresAt, &usedAt, &attempts, &maxAttempts)
		if errors.Is(err, pgx.ErrNoRows) {
			invalid = true
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock enrollment: %w", err)
		}
		now := time.Now().UTC()
		nextAttempts := attempts + 1
		if _, err := tx.Exec(ctx, `
			UPDATE enrollment_codes
			SET attempts = $2, last_attempt_at = now()
			WHERE id = $1`, rec.ID, nextAttempts); err != nil {
			return fmt.Errorf("update enrollment attempts: %w", err)
		}
		if usedAt.Valid || !now.Before(expiresAt) || attempts >= maxAttempts {
			invalid = true
			return nil
		}

		// Mark used (single-use) with a guarded update.
		tag, err := tx.Exec(ctx, `
			UPDATE enrollment_codes SET used_at = now()
			WHERE id = $1 AND used_at IS NULL`, rec.ID)
		if err != nil {
			return fmt.Errorf("consume enrollment: %w", err)
		}
		if tag.RowsAffected() != 1 {
			invalid = true
			return nil
		}

		deviceID := uuid.New()
		name, err := uniqueDeviceNameTx(ctx, tx, input.Hostname)
		if err != nil {
			return err
		}
		capsJSON := "{}"
		if input.Capabilities != nil {
			rawCaps, err := json.Marshal(input.Capabilities)
			if err != nil {
				return fmt.Errorf("marshal capabilities: %w", err)
			}
			capsJSON = string(rawCaps)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO devices (id, client_id, project_id, site_id, name, os, arch,
				agent_version, player_version, protocol_version, capabilities_json,
				capabilities_reported_at, status, last_seen)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, now(), 'offline', now())`,
			deviceID, rec.ClientID, uuidParam(ptrUUID(rec.ProjectID)), uuidParam(ptrUUID(rec.SiteID)),
			name, input.OS, input.Arch, input.AgentVersion, input.PlayerVersion,
			input.ProtocolVersion, capsJSON); err != nil {
			return fmt.Errorf("insert enrolled device: %w", err)
		}

		token, err := randomToken(32)
		if err != nil {
			return fmt.Errorf("generate device token: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO device_tokens (device_id, client_id, token_hash)
			VALUES ($1, $2, $3)`, deviceID, rec.ClientID, hashToken(token)); err != nil {
			return fmt.Errorf("insert device token: %w", err)
		}

		if err := insertAuditTx(ctx, tx, tenant.Context{ClientID: rec.ClientID}, AuditEvent{
			ActorType:  "device",
			ActorID:    deviceID.String(),
			Action:     "device.enroll",
			EntityType: "device",
			EntityID:   deviceID.String(),
			Payload:    map[string]any{"hostname": input.Hostname, "os": input.OS, "arch": input.Arch},
		}); err != nil {
			return err
		}

		result = EnrollResult{
			DeviceID:        deviceID,
			ClientID:        rec.ClientID,
			ProjectID:       ptrUUID(rec.ProjectID),
			SiteID:          ptrUUID(rec.SiteID),
			Token:           token,
			DesiredRevision: 0,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if invalid {
		return nil, ErrInvalidEnrollment
	}
	return &result, nil
}

func uniqueDeviceNameTx(ctx context.Context, tx pgx.Tx, base string) (string, error) {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "device"
	}
	candidate := base
	for i := 2; i <= 50; i++ {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM devices WHERE name = $1)`, candidate).Scan(&exists); err != nil {
			return "", fmt.Errorf("check device name: %w", err)
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return fmt.Sprintf("%s-%s", base, uuid.NewString()[:8]), nil
}

// DeviceTokenRotation is the one-time result of rotating a device token.
type DeviceTokenRotation struct {
	DeviceID  uuid.UUID  `json:"deviceId"`
	TokenID   uuid.UUID  `json:"tokenId"`
	Token     string     `json:"token"`
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// RotateDeviceToken revokes every active token for a device and inserts a new
// hashed token. The plaintext token is returned only once.
func (s *Store) RotateDeviceToken(ctx context.Context, tc tenant.Context, deviceID uuid.UUID, ttl *time.Duration) (*DeviceTokenRotation, error) {
	token, err := randomToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate device token: %w", err)
	}
	var out DeviceTokenRotation
	err = s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM devices WHERE id = $1)`, deviceID).Scan(&exists); err != nil {
			return fmt.Errorf("lookup device for token rotation: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx, `
			UPDATE device_tokens SET revoked_at = now()
			WHERE device_id = $1 AND revoked_at IS NULL`, deviceID); err != nil {
			return fmt.Errorf("revoke device tokens: %w", err)
		}
		var expiresAt any
		var expiresPtr *time.Time
		if ttl != nil && *ttl > 0 {
			t := time.Now().UTC().Add(*ttl)
			expiresAt = t
			expiresPtr = &t
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO device_tokens (device_id, client_id, token_hash, expires_at)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at`, deviceID, tc.ClientID, hashToken(token), expiresAt).
			Scan(&out.TokenID, &out.CreatedAt); err != nil {
			return fmt.Errorf("insert rotated device token: %w", err)
		}
		out.DeviceID = deviceID
		out.Token = token
		out.ExpiresAt = expiresPtr
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "device.token.rotate",
			EntityType: "device",
			EntityID:   deviceID.String(),
			Payload: map[string]any{
				"tokenId": out.TokenID.String(),
				"expires": expiresPtr != nil,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeDeviceTokens revokes every active token for a device within the active
// tenant and returns how many tokens were revoked.
func (s *Store) RevokeDeviceTokens(ctx context.Context, tc tenant.Context, deviceID uuid.UUID) (int, error) {
	revoked := 0
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM devices WHERE id = $1)`, deviceID).Scan(&exists); err != nil {
			return fmt.Errorf("lookup device for token revoke: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		tag, err := tx.Exec(ctx, `
			UPDATE device_tokens SET revoked_at = now()
			WHERE device_id = $1 AND revoked_at IS NULL`, deviceID)
		if err != nil {
			return fmt.Errorf("revoke device tokens: %w", err)
		}
		revoked = int(tag.RowsAffected())
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "device.token.revoke",
			EntityType: "device",
			EntityID:   deviceID.String(),
			Payload:    map[string]any{"revokedCount": revoked},
		})
	})
	if err != nil {
		return 0, err
	}
	return revoked, nil
}

// AuthenticateDeviceToken validates a device bearer token.
func (s *Store) AuthenticateDeviceToken(ctx context.Context, rawToken string) (*DeviceAuth, error) {
	var deviceID, clientID, tokenID uuid.UUID
	var revokedAt, expiresAt sql.NullTime
	err := s.pool.QueryRow(ctx, `
		SELECT device_id, client_id, token_id, revoked_at, expires_at
		FROM auth_device_by_token_hash($1)`, hashToken(rawToken)).
		Scan(&deviceID, &clientID, &tokenID, &revokedAt, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("lookup device token: %w", err)
	}
	if revokedAt.Valid {
		return nil, ErrUnauthorized
	}
	if expiresAt.Valid && !time.Now().UTC().Before(expiresAt.Time) {
		return nil, ErrUnauthorized
	}
	return &DeviceAuth{DeviceID: deviceID, ClientID: clientID, TokenID: tokenID}, nil
}

// RecordHeartbeat updates device liveness and reported versions.
func (s *Store) RecordHeartbeat(ctx context.Context, authInfo DeviceAuth, input HeartbeatInput) (int64, error) {
	tc := tenant.Context{ClientID: authInfo.ClientID}
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var caps any
		if input.Capabilities != nil {
			raw, err := json.Marshal(input.Capabilities)
			if err != nil {
				return fmt.Errorf("marshal heartbeat capabilities: %w", err)
			}
			caps = string(raw)
		}
		tag, err := tx.Exec(ctx, `
			UPDATE devices
			SET last_seen = now(),
			    status = CASE WHEN status = 'retired' THEN status ELSE 'online' END,
			    agent_version = $2,
			    protocol_version = coalesce(nullif($3, ''), protocol_version),
			    player_version = coalesce(nullif($4, ''), player_version),
			    capabilities_json = CASE WHEN $5::jsonb IS NULL THEN capabilities_json ELSE $5::jsonb END,
			    capabilities_reported_at = CASE WHEN $5::jsonb IS NULL THEN capabilities_reported_at ELSE now() END,
			    boot_count = CASE WHEN last_boot_id IS DISTINCT FROM $6 THEN boot_count + 1 ELSE boot_count END,
			    last_boot_at = CASE WHEN last_boot_id IS DISTINCT FROM $6 THEN now() ELSE last_boot_at END,
			    last_boot_id = $6
			WHERE id = $1`,
			authInfo.DeviceID, input.AgentVersion, input.ProtocolVersion,
			input.PlayerVersion, caps, input.BootID)
		if err != nil {
			return fmt.Errorf("update heartbeat device: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return ErrUnauthorized
		}
		if _, err := tx.Exec(ctx, `
			UPDATE device_tokens SET last_used_at = now()
			WHERE id = $1 AND device_id = $2`, authInfo.TokenID, authInfo.DeviceID); err != nil {
			return fmt.Errorf("update device token last_used_at: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return 0, nil
}
