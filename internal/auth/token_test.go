package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestManager(t *testing.T) *TokenManager {
	t.Helper()
	tm, err := NewTokenManager(testSecret, 15*time.Minute, 5*time.Minute)
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	fixed := time.Unix(1700000000, 0).UTC()
	tm.now = func() time.Time { return fixed }
	return tm
}

func TestNewTokenManagerValidation(t *testing.T) {
	if _, err := NewTokenManager("short", time.Minute, time.Minute); err == nil {
		t.Error("expected error for short secret")
	}
	if _, err := NewTokenManager(testSecret, 0, time.Minute); err == nil {
		t.Error("expected error for zero access TTL")
	}
	if _, err := NewTokenManager(testSecret, time.Minute, 0); err == nil {
		t.Error("expected error for zero MFA TTL")
	}
}

func TestIssueAndParseAccessToken(t *testing.T) {
	tm := newTestManager(t)
	userID, sessionID, clientID := uuid.New(), uuid.New(), uuid.New()
	token, err := tm.IssueAccess(userID, sessionID, clientID, RoleOperator, []string{PermDevicesRead}, false)
	if err != nil {
		t.Fatalf("IssueAccess() error = %v", err)
	}
	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.Purpose != TokenPurposeAccess {
		t.Errorf("Purpose = %q, want %q", claims.Purpose, TokenPurposeAccess)
	}
	if got, _ := claims.UserID(); got != userID {
		t.Errorf("UserID() = %s, want %s", got, userID)
	}
	if got, _ := claims.SessionUUID(); got != sessionID {
		t.Errorf("SessionUUID() = %s, want %s", got, sessionID)
	}
	if got, _ := claims.ClientUUID(); got != clientID {
		t.Errorf("ClientUUID() = %s, want %s", got, clientID)
	}
	if claims.Role != RoleOperator {
		t.Errorf("Role = %q, want %q", claims.Role, RoleOperator)
	}
	if len(claims.Permissions) != 1 || claims.Permissions[0] != PermDevicesRead {
		t.Errorf("Permissions = %v", claims.Permissions)
	}
}

func TestIssueMFAAndParse(t *testing.T) {
	tm := newTestManager(t)
	userID, sessionID := uuid.New(), uuid.New()
	token, err := tm.IssueMFA(userID, sessionID)
	if err != nil {
		t.Fatalf("IssueMFA() error = %v", err)
	}
	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.Purpose != TokenPurposeMFA {
		t.Errorf("Purpose = %q, want %q", claims.Purpose, TokenPurposeMFA)
	}
	if got, _ := claims.SessionUUID(); got != sessionID {
		t.Errorf("SessionUUID() = %s, want %s", got, sessionID)
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	tm := newTestManager(t)
	token, err := tm.IssueAccess(uuid.New(), uuid.New(), uuid.Nil, RoleAuditor, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Unix(1700000000, 0).UTC()
	tm.now = func() time.Time { return base.Add(16 * time.Minute) }
	if _, err := tm.Parse(token); err == nil {
		t.Fatal("expected expired token error")
	}
}

func TestParseRejectsWrongSecretAndTampering(t *testing.T) {
	tm := newTestManager(t)
	token, err := tm.IssueAccess(uuid.New(), uuid.New(), uuid.Nil, RoleAuditor, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewTokenManager("another-secret-another-secret-1234", time.Minute, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Parse(token); err == nil {
		t.Error("expected error parsing with another secret")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token format")
	}
	parts[1] = parts[1] + "x"
	if _, err := tm.Parse(strings.Join(parts, ".")); err == nil {
		t.Error("expected error for tampered token")
	}
}

func TestParseRejectsUnknownPurpose(t *testing.T) {
	tm := newTestManager(t)
	// Build a token with a valid signature but an unknown purpose via internal sign.
	claims := Claims{
		Purpose:          "refresh",
		RegisteredClaims: jwtRegisteredClaimsForTest(tm),
	}
	raw, err := tm.sign(claims)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tm.Parse(raw); err == nil {
		t.Fatal("expected error for unknown purpose")
	}
}

func TestClaimsParsingRejectsBadUUIDs(t *testing.T) {
	c := &Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: "bad"}, SessionID: "bad", ClientID: "bad"}
	if _, err := c.UserID(); err == nil {
		t.Error("expected error for bad subject")
	}
	if _, err := c.SessionUUID(); err == nil {
		t.Error("expected error for bad session")
	}
	if _, err := c.ClientUUID(); err == nil {
		t.Error("expected error for bad client")
	}
	empty := &Claims{}
	if id, err := empty.SessionUUID(); err != nil || id != uuid.Nil {
		t.Errorf("empty SessionUUID() = %s, %v", id, err)
	}
	if id, err := empty.ClientUUID(); err != nil || id != uuid.Nil {
		t.Errorf("empty ClientUUID() = %s, %v", id, err)
	}
}
