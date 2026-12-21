package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/tenant"
)

// FindUserByEmail looks up a user for password authentication.
func (s *Store) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, coalesce(display_name, ''), password_hash, status,
		       is_platform_admin, mfa_enabled, coalesce(mfa_secret, '')
		FROM auth_find_user_by_email($1)`, email).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.PasswordHash, &u.Status,
			&u.IsPlatformAdmin, &u.MFAEnabled, &u.MFASecret)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: find user by email: %w", err)
	}
	return &u, nil
}

// GetUserByID returns the public summary of a user.
func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (*UserSummary, error) {
	var u UserSummary
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, coalesce(display_name, ''), status, is_platform_admin, mfa_enabled
		FROM auth_get_user($1)`, id).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.Status, &u.IsPlatformAdmin, &u.MFAEnabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: get user: %w", err)
	}
	return &u, nil
}

// GetUserMFA returns the MFA secret and status for a user during login.
func (s *Store) GetUserMFA(ctx context.Context, id uuid.UUID) (status string, enabled bool, secret string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT status, mfa_enabled, coalesce(mfa_secret, '')
		FROM auth_get_user_mfa($1)`, id).Scan(&status, &enabled, &secret)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, "", ErrNotFound
	}
	if err != nil {
		return "", false, "", fmt.Errorf("store: get user mfa: %w", err)
	}
	return status, enabled, secret, nil
}

// LoadMemberships returns all memberships for a user across clients. RLS lets
// the user see their own memberships via app.user_id.
func (s *Store) LoadMemberships(ctx context.Context, userID uuid.UUID) ([]auth.Membership, error) {
	out := make([]auth.Membership, 0)
	err := s.WithTenantTx(ctx, tenant.Context{UserID: userID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT r.key, m.client_id, m.project_id, m.site_id
			FROM memberships m
			JOIN roles r ON r.id = m.role_id
			WHERE m.user_id = $1
			ORDER BY m.created_at, m.id`, userID)
		if err != nil {
			return fmt.Errorf("query memberships: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var role string
			var clientID, projectID, siteID uuid.NullUUID
			if err := rows.Scan(&role, &clientID, &projectID, &siteID); err != nil {
				return fmt.Errorf("scan membership: %w", err)
			}
			m := auth.Membership{Role: role}
			if clientID.Valid {
				m.ClientID = clientID.UUID
			}
			if projectID.Valid {
				m.ProjectID = projectID.UUID
			}
			if siteID.Valid {
				m.SiteID = siteID.UUID
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSession inserts a session row (pending MFA or verified).
func (s *Store) CreateSession(ctx context.Context, userID uuid.UUID, activeClientID *uuid.UUID, refreshHash string, expiresAt time.Time, mfaVerified bool) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO sessions (user_id, active_client_id, refresh_token_hash, refresh_expires_at, mfa_verified)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		userID, uuidParam(activeClientID), refreshHash, expiresAt, mfaVerified,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("store: create session: %w", err)
	}
	return id, nil
}

func scanSession(row pgx.Row) (*Session, error) {
	var sess Session
	var active uuid.NullUUID
	var lastUsed, revoked sql.NullTime
	err := row.Scan(
		&sess.ID, &sess.UserID, &active, &sess.RefreshTokenHash,
		&sess.RefreshExpiresAt, &sess.MFAVerified, &sess.CreatedAt,
		&lastUsed, &revoked,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: scan session: %w", err)
	}
	sess.ActiveClientID = ptrUUID(active)
	sess.LastUsedAt = lastUsed
	sess.RevokedAt = revoked
	return &sess, nil
}

const sessionColumns = `id, user_id, active_client_id, refresh_token_hash,
	refresh_expires_at, mfa_verified, created_at, last_used_at, revoked_at`

// GetSessionByID returns a session by id.
func (s *Store) GetSessionByID(ctx context.Context, id uuid.UUID) (*Session, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+sessionColumns+` FROM sessions WHERE id = $1`, id)
	return scanSession(row)
}

// GetSessionByRefreshHash returns a session by its refresh token hash.
func (s *Store) GetSessionByRefreshHash(ctx context.Context, hash string) (*Session, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+sessionColumns+` FROM sessions WHERE refresh_token_hash = $1`, hash)
	return scanSession(row)
}

// VerifyPendingSession marks a pending MFA session as verified and rotates its
// refresh token in one atomic update. It returns ErrNotFound if the session was
// already verified, revoked or expired.
func (s *Store) VerifyPendingSession(ctx context.Context, sessionID, userID uuid.UUID, activeClientID *uuid.UUID, refreshHash string, expiresAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET mfa_verified = true,
		    active_client_id = $3,
		    refresh_token_hash = $4,
		    refresh_expires_at = $5,
		    last_used_at = now()
		WHERE id = $1 AND user_id = $2
		  AND mfa_verified = false
		  AND revoked_at IS NULL
		  AND refresh_expires_at > now()`,
		sessionID, userID, uuidParam(activeClientID), refreshHash, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("store: verify pending session: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

// RotateSessionRefresh atomically replaces the refresh token hash. The old
// refresh token becomes unusable immediately.
func (s *Store) RotateSessionRefresh(ctx context.Context, sessionID uuid.UUID, oldHash, newHash string, expiresAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET refresh_token_hash = $3,
		    refresh_expires_at = $4,
		    last_used_at = now()
		WHERE id = $1
		  AND refresh_token_hash = $2
		  AND revoked_at IS NULL
		  AND mfa_verified = true
		  AND refresh_expires_at > now()`,
		sessionID, oldHash, newHash, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("store: rotate session refresh: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

// SetSessionActiveClient updates the explicit tenant context for a session.
// A nil client clears the context.
func (s *Store) SetSessionActiveClient(ctx context.Context, sessionID uuid.UUID, clientID *uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET active_client_id = $2, last_used_at = now()
		WHERE id = $1 AND revoked_at IS NULL AND mfa_verified = true`,
		sessionID, uuidParam(clientID),
	)
	if err != nil {
		return fmt.Errorf("store: set session active client: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

// RevokeSession revokes a session (idempotent).
func (s *Store) RevokeSession(ctx context.Context, sessionID, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions
		SET revoked_at = now()
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		sessionID, userID,
	)
	if err != nil {
		return fmt.Errorf("store: revoke session: %w", err)
	}
	return nil
}

// RecordAudit writes an audit event in its own tenant-scoped transaction.
func (s *Store) RecordAudit(ctx context.Context, tc tenant.Context, event AuditEvent) error {
	return s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		return insertAuditTx(ctx, tx, tc, event)
	})
}

func insertAuditTx(ctx context.Context, tx pgx.Tx, tc tenant.Context, event AuditEvent) error {
	tenantID := event.TenantID
	if tenantID == nil && tc.HasClient() {
		id := tc.ClientID
		tenantID = &id
	}
	var payload any
	if event.Payload != nil {
		raw, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("marshal audit payload: %w", err)
		}
		payload = string(raw)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (tenant_id, actor_type, actor_id, action, entity_type, entity_id, payload_json)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)`,
		uuidParam(tenantID), event.ActorType, event.ActorID, event.Action,
		event.EntityType, event.EntityID, payload,
	)
	if err != nil {
		return fmt.Errorf("insert audit: %w", err)
	}
	return nil
}
