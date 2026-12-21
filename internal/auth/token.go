package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// TokenPurposeAccess identifies access tokens.
	TokenPurposeAccess = "access"
	// TokenPurposeMFA identifies short-lived MFA challenge tokens.
	TokenPurposeMFA = "mfa"

	defaultIssuer   = "samba-media-api"
	defaultAudience = "samba-media"
)

// ErrInvalidToken is returned when a JWT is malformed, expired or has an unexpected purpose.
var ErrInvalidToken = errors.New("auth: invalid token")

// Claims are the JWT claims used by the API.
type Claims struct {
	SessionID     string   `json:"sid,omitempty"`
	ClientID      string   `json:"cid,omitempty"`
	Role          string   `json:"role,omitempty"`
	Permissions   []string `json:"perm,omitempty"`
	PlatformAdmin bool     `json:"pa,omitempty"`
	Purpose       string   `json:"purpose"`
	jwt.RegisteredClaims
}

// TokenManager signs and verifies JWTs.
type TokenManager struct {
	secret    []byte
	issuer    string
	audience  string
	accessTTL time.Duration
	mfaTTL    time.Duration
	now       func() time.Time
}

// NewTokenManager validates the secret and creates a manager.
func NewTokenManager(secret string, accessTTL, mfaTTL time.Duration) (*TokenManager, error) {
	if len(secret) < 32 {
		return nil, errors.New("auth: JWT secret must be at least 32 bytes")
	}
	if accessTTL <= 0 || mfaTTL <= 0 {
		return nil, errors.New("auth: token TTLs must be positive")
	}
	return &TokenManager{
		secret:    []byte(secret),
		issuer:    defaultIssuer,
		audience:  defaultAudience,
		accessTTL: accessTTL,
		mfaTTL:    mfaTTL,
		now:       time.Now,
	}, nil
}

// AccessTTL returns the access token lifetime.
func (m *TokenManager) AccessTTL() time.Duration { return m.accessTTL }

// IssueAccess issues an access token with identity and scopes.
func (m *TokenManager) IssueAccess(userID, sessionID, clientID uuid.UUID, role string, permissions []string, platformAdmin bool) (string, error) {
	now := m.now().UTC()
	claims := Claims{
		SessionID:     sessionID.String(),
		Role:          role,
		Permissions:   append([]string(nil), permissions...),
		PlatformAdmin: platformAdmin,
		Purpose:       TokenPurposeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
		},
	}
	if clientID != uuid.Nil {
		claims.ClientID = clientID.String()
	}
	return m.sign(claims)
}

// IssueMFA issues a short-lived MFA challenge token bound to a pending session.
func (m *TokenManager) IssueMFA(userID, sessionID uuid.UUID) (string, error) {
	now := m.now().UTC()
	claims := Claims{
		SessionID: sessionID.String(),
		Purpose:   TokenPurposeMFA,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.mfaTTL)),
		},
	}
	return m.sign(claims)
}

func (m *TokenManager) sign(claims Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("auth: sign token: %w", err)
	}
	return signed, nil
}

// Parse verifies signature, issuer, audience and expiration, returning claims.
func (m *TokenManager) Parse(raw string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method %s", t.Method.Alg())
		}
		return m.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithAudience(m.audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	if claims.Purpose != TokenPurposeAccess && claims.Purpose != TokenPurposeMFA {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// UserID parses the subject claim.
func (c *Claims) UserID() (uuid.UUID, error) {
	id, err := uuid.Parse(c.Subject)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

// SessionUUID parses the session claim (empty for MFA tokens).
func (c *Claims) SessionUUID() (uuid.UUID, error) {
	if c.SessionID == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(c.SessionID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

// ClientUUID parses the active client claim (empty when no context is active).
func (c *Claims) ClientUUID() (uuid.UUID, error) {
	if c.ClientID == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(c.ClientID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}
