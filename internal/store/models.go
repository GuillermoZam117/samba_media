package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrNotFound is returned when a row does not exist or is hidden by RLS.
	ErrNotFound = errors.New("store: not found")
	// ErrInvalidEnrollment is returned for an invalid, expired, used or exhausted enrollment code.
	ErrInvalidEnrollment = errors.New("store: invalid enrollment")
	// ErrUnauthorized is returned when a device token is invalid, revoked or expired.
	ErrUnauthorized = errors.New("store: unauthorized")
	// ErrInvalidReference is returned when a project/site reference is inconsistent.
	ErrInvalidReference = errors.New("store: invalid reference")
)

// User is the authentication record for a user.
type User struct {
	ID              uuid.UUID
	Email           string
	DisplayName     string
	PasswordHash    string
	Status          string
	IsPlatformAdmin bool
	MFAEnabled      bool
	MFASecret       string
}

// Active reports whether the user account can authenticate.
func (u User) Active() bool { return u.Status == "active" }

// UserSummary is the public representation of a user (OpenAPI UserSummary).
type UserSummary struct {
	ID              uuid.UUID `json:"id"`
	Email           string    `json:"email"`
	DisplayName     string    `json:"displayName,omitempty"`
	Status          string    `json:"status"`
	IsPlatformAdmin bool      `json:"isPlatformAdmin,omitempty"`
	MFAEnabled      bool      `json:"mfaEnabled,omitempty"`
}

// Summary converts a User to UserSummary.
func (u User) Summary() UserSummary {
	return UserSummary{
		ID:              u.ID,
		Email:           u.Email,
		DisplayName:     u.DisplayName,
		Status:          u.Status,
		IsPlatformAdmin: u.IsPlatformAdmin,
		MFAEnabled:      u.MFAEnabled,
	}
}

// MembershipRow is a role assignment scoped to client/project/site.
type MembershipRow struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Role      string
	ClientID  *uuid.UUID
	ProjectID *uuid.UUID
	SiteID    *uuid.UUID
}

// Session is a login session with rotating refresh tokens.
type Session struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	ActiveClientID   *uuid.UUID
	RefreshTokenHash string
	RefreshExpiresAt time.Time
	MFAVerified      bool
	CreatedAt        time.Time
	LastUsedAt       sql.NullTime
	RevokedAt        sql.NullTime
}

// Client is a tenant.
type Client struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// Project is a tenant project.
type Project struct {
	ID        uuid.UUID `json:"id"`
	ClientID  uuid.UUID `json:"clientId"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// Site is a project site.
type Site struct {
	ID        uuid.UUID `json:"id"`
	ClientID  uuid.UUID `json:"clientId"`
	ProjectID uuid.UUID `json:"projectId"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// Device is a managed device.
type Device struct {
	ID                   uuid.UUID      `json:"id"`
	ClientID             uuid.UUID      `json:"clientId"`
	ProjectID            *uuid.UUID     `json:"projectId,omitempty"`
	SiteID               *uuid.UUID     `json:"siteId,omitempty"`
	Name                 string         `json:"name"`
	OS                   string         `json:"os,omitempty"`
	Arch                 string         `json:"arch,omitempty"`
	AgentVersion         string         `json:"agentVersion,omitempty"`
	PlayerVersion        string         `json:"playerVersion,omitempty"`
	ProtocolVersion      string         `json:"protocolVersion,omitempty"`
	Status               string         `json:"status"`
	LastSeen             *time.Time     `json:"lastSeen,omitempty"`
	Capabilities         map[string]any `json:"capabilities,omitempty"`
	CapabilitiesReported *time.Time     `json:"-"`
	LastBootID           string         `json:"-"`
	BootCount            int            `json:"-"`
	CreatedAt            time.Time      `json:"createdAt,omitempty"`
	UpdatedAt            time.Time      `json:"updatedAt,omitempty"`
}

// EnrollResult is the successful device enrollment result.
type EnrollResult struct {
	DeviceID        uuid.UUID
	ClientID        uuid.UUID
	ProjectID       *uuid.UUID
	SiteID          *uuid.UUID
	Token           string
	DesiredRevision int64
}

// DeviceAuth is the authenticated device identity from a bearer token.
type DeviceAuth struct {
	DeviceID uuid.UUID
	ClientID uuid.UUID
	TokenID  uuid.UUID
}

// AuditEvent is an append-only audit record.
type AuditEvent struct {
	TenantID   *uuid.UUID
	ActorType  string
	ActorID    string
	Action     string
	EntityType string
	EntityID   string
	Payload    map[string]any
}

// CreateUserInput holds data to create a user and initial membership.
type CreateUserInput struct {
	Email       string
	DisplayName string
	Password    string
	Role        string
	ProjectID   *uuid.UUID
	SiteID      *uuid.UUID
}

// CreateDeviceInput holds data to register a device.
type CreateDeviceInput struct {
	Name      string
	ProjectID *uuid.UUID
	SiteID    *uuid.UUID
	OS        string
	Arch      string
}

// CreateEnrollmentInput holds data to create an enrollment code.
type CreateEnrollmentInput struct {
	ClientID  uuid.UUID
	ProjectID *uuid.UUID
	SiteID    *uuid.UUID
	TTL       time.Duration
	CreatedBy *uuid.UUID
}

// EnrollInput is the device enroll request payload.
type EnrollInput struct {
	Hostname        string
	OS              string
	Arch            string
	AgentVersion    string
	ProtocolVersion string
	PlayerVersion   string
	Capabilities    map[string]any
}

// HeartbeatInput is the heartbeat payload persisted by the API.
type HeartbeatInput struct {
	AgentVersion    string
	ProtocolVersion string
	PlayerVersion   string
	BootID          string
	Capabilities    map[string]any
}

func ptrUUID(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	id := n.UUID
	return &id
}

func uuidParam(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return *id
}

func ptrTime(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}
