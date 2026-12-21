package store

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/tenant"
)

// ListClients returns clients visible to the caller.
func (s *Store) ListClients(ctx context.Context, tc tenant.Context) ([]Client, error) {
	out := make([]Client, 0)
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, name, status, created_at, updated_at FROM clients ORDER BY name, id`)
		if err != nil {
			return fmt.Errorf("list clients: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var c Client
			if err := rows.Scan(&c.ID, &c.Name, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
				return fmt.Errorf("scan client: %w", err)
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CreateClient creates a tenant (platform admin only by RLS).
func (s *Store) CreateClient(ctx context.Context, tc tenant.Context, name string) (*Client, error) {
	var c Client
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO clients (name) VALUES ($1)
			RETURNING id, name, status, created_at, updated_at`, name).
			Scan(&c.ID, &c.Name, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return fmt.Errorf("insert client: %w", err)
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "client.create",
			EntityType: "client",
			EntityID:   c.ID.String(),
			Payload:    map[string]any{"name": name},
		})
	})
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// GetClient returns a client visible in the supplied tenant context.
func (s *Store) GetClient(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Client, error) {
	var c Client
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id, name, status, created_at, updated_at FROM clients WHERE id = $1`, id).
			Scan(&c.ID, &c.Name, &c.Status, &c.CreatedAt, &c.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("get client: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ListProjects returns projects in the active client filtered by scope.
func (s *Store) ListProjects(ctx context.Context, tc tenant.Context, scope auth.Scope) ([]Project, error) {
	out := make([]Project, 0)
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, client_id, name, status, created_at, updated_at FROM projects ORDER BY name, id`)
		if err != nil {
			return fmt.Errorf("list projects: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var p Project
			if err := rows.Scan(&p.ID, &p.ClientID, &p.Name, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
				return fmt.Errorf("scan project: %w", err)
			}
			if scope.AllowsProject(p.ID) {
				out = append(out, p)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetProject returns one project in the active client (RLS scoped).
func (s *Store) GetProject(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Project, error) {
	var p Project
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id, client_id, name, status, created_at, updated_at FROM projects WHERE id = $1`, id).
			Scan(&p.ID, &p.ClientID, &p.Name, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("get project: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProject creates a project in the active client.
func (s *Store) CreateProject(ctx context.Context, tc tenant.Context, name string) (*Project, error) {
	var p Project
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO projects (client_id, name) VALUES ($1, $2)
			RETURNING id, client_id, name, status, created_at, updated_at`, tc.ClientID, name).
			Scan(&p.ID, &p.ClientID, &p.Name, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return fmt.Errorf("insert project: %w", err)
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "project.create",
			EntityType: "project",
			EntityID:   p.ID.String(),
			Payload:    map[string]any{"name": name},
		})
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ListSites returns sites in the active client filtered by scope.
func (s *Store) ListSites(ctx context.Context, tc tenant.Context, scope auth.Scope) ([]Site, error) {
	out := make([]Site, 0)
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, client_id, project_id, name, created_at, updated_at FROM sites ORDER BY name, id`)
		if err != nil {
			return fmt.Errorf("list sites: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var site Site
			if err := rows.Scan(&site.ID, &site.ClientID, &site.ProjectID, &site.Name, &site.CreatedAt, &site.UpdatedAt); err != nil {
				return fmt.Errorf("scan site: %w", err)
			}
			if scope.AllowsSite(site.ProjectID, site.ID) {
				out = append(out, site)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetSite returns one site in the active client (RLS scoped).
func (s *Store) GetSite(ctx context.Context, tc tenant.Context, id uuid.UUID) (*Site, error) {
	var site Site
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id, client_id, project_id, name, created_at, updated_at FROM sites WHERE id = $1`, id).
			Scan(&site.ID, &site.ClientID, &site.ProjectID, &site.Name, &site.CreatedAt, &site.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("get site: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &site, nil
}

// CreateSite creates a site under a project in the active client.
func (s *Store) CreateSite(ctx context.Context, tc tenant.Context, projectID uuid.UUID, name string) (*Site, error) {
	var site Site
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1)`, projectID).Scan(&exists); err != nil {
			return fmt.Errorf("check project: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO sites (client_id, project_id, name) VALUES ($1, $2, $3)
			RETURNING id, client_id, project_id, name, created_at, updated_at`,
			tc.ClientID, projectID, name).
			Scan(&site.ID, &site.ClientID, &site.ProjectID, &site.Name, &site.CreatedAt, &site.UpdatedAt); err != nil {
			return fmt.Errorf("insert site: %w", err)
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "site.create",
			EntityType: "site",
			EntityID:   site.ID.String(),
			Payload:    map[string]any{"name": name, "projectId": projectID.String()},
		})
	})
	if err != nil {
		return nil, err
	}
	return &site, nil
}

// resolveScopeRefsTx validates project/site references inside the tenant and
// derives project_id from site_id when needed.
func resolveScopeRefsTx(ctx context.Context, tx pgx.Tx, projectID, siteID *uuid.UUID) (*uuid.UUID, *uuid.UUID, error) {
	if siteID != nil {
		var siteProject uuid.UUID
		err := tx.QueryRow(ctx, `SELECT project_id FROM sites WHERE id = $1`, *siteID).Scan(&siteProject)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrNotFound
		}
		if err != nil {
			return nil, nil, fmt.Errorf("resolve site: %w", err)
		}
		if projectID != nil && *projectID != siteProject {
			return nil, nil, ErrInvalidReference
		}
		projectID = &siteProject
	}
	if projectID != nil {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1)`, *projectID).Scan(&exists); err != nil {
			return nil, nil, fmt.Errorf("resolve project: %w", err)
		}
		if !exists {
			return nil, nil, ErrNotFound
		}
	}
	return projectID, siteID, nil
}

// CreateUser creates a user and their initial membership atomically. The user
// UUID is generated client-side so the insert does not rely on RETURNING under
// the users SELECT RLS policy (membership does not exist yet).
func (s *Store) CreateUser(ctx context.Context, tc tenant.Context, input CreateUserInput, passwordHash string) (*UserSummary, error) {
	userID := uuid.New()
	var summary UserSummary
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		projectID, siteID, err := resolveScopeRefsTx(ctx, tx, input.ProjectID, input.SiteID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, email, display_name, password_hash, status, is_platform_admin, mfa_enabled)
			VALUES ($1, $2, $3, $4, 'active', false, false)`,
			userID, input.Email, input.DisplayName, passwordHash); err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO memberships (user_id, role_id, client_id, project_id, site_id)
			VALUES ($1, (SELECT id FROM roles WHERE key = $2), $3, $4, $5)`,
			userID, input.Role, tc.ClientID, uuidParam(projectID), uuidParam(siteID)); err != nil {
			return fmt.Errorf("insert membership: %w", err)
		}
		summary = UserSummary{
			ID:          userID,
			Email:       input.Email,
			DisplayName: input.DisplayName,
			Status:      "active",
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "user.create",
			EntityType: "user",
			EntityID:   userID.String(),
			Payload: map[string]any{
				"email": input.Email, "role": input.Role,
				"projectId": uuidString(projectID), "siteId": uuidString(siteID),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

// ListUsers returns users in the active client filtered by scope.
func (s *Store) ListUsers(ctx context.Context, tc tenant.Context, scope auth.Scope) ([]UserSummary, error) {
	type userAgg struct {
		summary     UserSummary
		projectIDs  map[uuid.UUID]struct{}
		siteIDs     map[uuid.UUID]struct{}
		clientLevel bool
	}
	aggs := map[uuid.UUID]*userAgg{}
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT u.id, u.email, coalesce(u.display_name, ''), u.status,
			       u.is_platform_admin, u.mfa_enabled, m.project_id, m.site_id
			FROM users u
			JOIN memberships m ON m.user_id = u.id
			WHERE m.client_id = $1
			ORDER BY u.email, u.id`, tc.ClientID)
		if err != nil {
			return fmt.Errorf("list users: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var u UserSummary
			var projectID, siteID uuid.NullUUID
			if err := rows.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Status,
				&u.IsPlatformAdmin, &u.MFAEnabled, &projectID, &siteID); err != nil {
				return fmt.Errorf("scan user: %w", err)
			}
			agg, ok := aggs[u.ID]
			if !ok {
				agg = &userAgg{
					summary:    u,
					projectIDs: map[uuid.UUID]struct{}{},
					siteIDs:    map[uuid.UUID]struct{}{},
				}
				aggs[u.ID] = agg
			}
			if projectID.Valid {
				agg.projectIDs[projectID.UUID] = struct{}{}
			}
			if siteID.Valid {
				agg.siteIDs[siteID.UUID] = struct{}{}
			}
			if !projectID.Valid && !siteID.Valid {
				agg.clientLevel = true
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	out := make([]UserSummary, 0, len(aggs))
	for _, agg := range aggs {
		if scope.All || agg.clientLevel {
			out = append(out, agg.summary)
			continue
		}
		visible := false
		for pid := range agg.projectIDs {
			if _, ok := scope.ProjectIDs[pid]; ok {
				visible = true
				break
			}
		}
		if !visible {
			for sid := range agg.siteIDs {
				if _, ok := scope.SiteProjects[sid]; ok {
					visible = true
					break
				}
			}
		}
		if visible {
			out = append(out, agg.summary)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Email == out[j].Email {
			return out[i].ID.String() < out[j].ID.String()
		}
		return out[i].Email < out[j].Email
	})
	return out, nil
}

// CreateMembership adds a scoped role membership for an existing tenant user.
func (s *Store) CreateMembership(ctx context.Context, tc tenant.Context, userID uuid.UUID, role string, projectID, siteID *uuid.UUID) (*MembershipRow, error) {
	var row MembershipRow
	err := s.WithTenantTx(ctx, tc, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&exists); err != nil {
			return fmt.Errorf("check user: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		resolvedProject, resolvedSite, err := resolveScopeRefsTx(ctx, tx, projectID, siteID)
		if err != nil {
			return err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `
			INSERT INTO memberships (user_id, role_id, client_id, project_id, site_id)
			VALUES ($1, (SELECT id FROM roles WHERE key = $2), $3, $4, $5)
			RETURNING id`,
			userID, role, tc.ClientID, uuidParam(resolvedProject), uuidParam(resolvedSite)).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert membership: %w", err)
		}
		clientID := tc.ClientID
		row = MembershipRow{
			ID: id, UserID: userID, Role: role,
			ClientID: &clientID, ProjectID: resolvedProject, SiteID: resolvedSite,
		}
		return insertAuditTx(ctx, tx, tc, AuditEvent{
			ActorType:  "user",
			ActorID:    tc.UserID.String(),
			Action:     "membership.create",
			EntityType: "user",
			EntityID:   userID.String(),
			Payload: map[string]any{
				"role": role, "projectId": uuidString(resolvedProject), "siteId": uuidString(resolvedSite),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func uuidString(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}
