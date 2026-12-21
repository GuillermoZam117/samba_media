// Package tenant defines the tenant/user context propagated to PostgreSQL RLS.
package tenant

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	// ErrEmptyClientID is returned when a client identifier is empty.
	ErrEmptyClientID = errors.New("tenant: client id is required")
	// ErrInvalidClientID is returned when a client identifier is not a valid UUID.
	ErrInvalidClientID = errors.New("tenant: invalid client id")
	// ErrEmptyUserID is returned when a user identifier is empty.
	ErrEmptyUserID = errors.New("tenant: user id is required")
	// ErrInvalidUserID is returned when a user identifier is not a valid UUID.
	ErrInvalidUserID = errors.New("tenant: invalid user id")
)

// Context is the database tenant context for a request or operation.
type Context struct {
	ClientID      uuid.UUID
	UserID        uuid.UUID
	PlatformAdmin bool
}

// HasClient reports whether a tenant client context is active.
func (c Context) HasClient() bool { return c.ClientID != uuid.Nil }

// HasUser reports whether a user context is active.
func (c Context) HasUser() bool { return c.UserID != uuid.Nil }

// ParseClientID validates and parses a client UUID.
func ParseClientID(raw string) (uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return uuid.Nil, ErrEmptyClientID
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidClientID
	}
	return id, nil
}

// ParseUserID validates and parses a user UUID.
func ParseUserID(raw string) (uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return uuid.Nil, ErrEmptyUserID
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidUserID
	}
	return id, nil
}

// ParseContext builds a context requiring a valid client id and, optionally, a user id.
func ParseContext(clientID, userID string, platformAdmin bool) (Context, error) {
	cid, err := ParseClientID(clientID)
	if err != nil {
		return Context{}, err
	}
	ctx := Context{ClientID: cid, PlatformAdmin: platformAdmin}
	if strings.TrimSpace(userID) != "" {
		uid, err := ParseUserID(userID)
		if err != nil {
			return Context{}, err
		}
		ctx.UserID = uid
	}
	return ctx, nil
}
