package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/tenant"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	MFARequired    bool               `json:"mfaRequired,omitempty"`
	MFAToken       string             `json:"mfaToken,omitempty"`
	AccessToken    string             `json:"accessToken,omitempty"`
	RefreshToken   string             `json:"refreshToken,omitempty"`
	TokenType      string             `json:"tokenType,omitempty"`
	ExpiresIn      int                `json:"expiresIn,omitempty"`
	User           *store.UserSummary `json:"user,omitempty"`
	ActiveClientID *uuid.UUID         `json:"activeClientId,omitempty"`
	Role           string             `json:"role,omitempty"`
	Permissions    []string           `json:"permissions,omitempty"`
}

type tokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	TokenType    string `json:"tokenType"`
	ExpiresIn    int    `json:"expiresIn"`
}

type mfaVerifyRequest struct {
	MFAToken string `json:"mfaToken"`
	Code     string `json:"code"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type contextSwitchRequest struct {
	ClientID string `json:"clientId"`
}

type contextResponse struct {
	AccessToken string    `json:"accessToken"`
	TokenType   string    `json:"tokenType"`
	ExpiresIn   int       `json:"expiresIn"`
	ClientID    uuid.UUID `json:"clientId"`
	Role        string    `json:"role"`
	Permissions []string  `json:"permissions"`
}

type membershipDTO struct {
	Role      string     `json:"role"`
	ClientID  *uuid.UUID `json:"clientId,omitempty"`
	ProjectID *uuid.UUID `json:"projectId,omitempty"`
	SiteID    *uuid.UUID `json:"siteId,omitempty"`
}

type meResponse struct {
	User           store.UserSummary `json:"user"`
	ActiveClientID *uuid.UUID        `json:"activeClientId,omitempty"`
	Role           string            `json:"role,omitempty"`
	Permissions    []string          `json:"permissions"`
	Memberships    []membershipDTO   `json:"memberships"`
}

func newOpaqueToken() (raw, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, store.HashSecret(raw), nil
}

func nonNilPermissions(perms []string) []string {
	if perms == nil {
		return []string{}
	}
	return perms
}

func (s *Server) chooseActiveClient(isPlatformAdmin bool, access auth.Access) *uuid.UUID {
	if isPlatformAdmin {
		return nil
	}
	for _, m := range access.Memberships {
		if m.ClientID != uuid.Nil {
			id := m.ClientID
			return &id
		}
	}
	return nil
}

func isAdminAccess(isPlatformAdmin bool, access auth.Access) bool {
	if isPlatformAdmin {
		return true
	}
	for _, m := range access.Memberships {
		if auth.IsAdminRole(m.Role) {
			return true
		}
	}
	return false
}

func roleFor(isPlatformAdmin bool, access auth.Access, activeClient *uuid.UUID) string {
	if isPlatformAdmin {
		return auth.RoleSuperadmin
	}
	if activeClient != nil {
		return access.DisplayRole(*activeClient)
	}
	return ""
}

func (s *Server) auditLogin(r *http.Request, userID uuid.UUID, isPlatformAdmin bool, activeClient *uuid.UUID, mfa bool) {
	tc := tenant.Context{UserID: userID, PlatformAdmin: isPlatformAdmin}
	if activeClient != nil {
		tc.ClientID = *activeClient
	}
	err := s.store.RecordAudit(r.Context(), tc, store.AuditEvent{
		ActorType:  "user",
		ActorID:    userID.String(),
		Action:     "auth.login",
		EntityType: "user",
		EntityID:   userID.String(),
		Payload:    map[string]any{"mfa": mfa},
	})
	if err != nil {
		s.logger.Error("audit login failed", "request_id", requestIDFrom(r), "error", err)
	}
}

func (s *Server) issueAccessToken(userID, sessionID uuid.UUID, activeClient *uuid.UUID, access auth.Access, role string) (string, []string, error) {
	clientID := uuid.Nil
	if activeClient != nil {
		clientID = *activeClient
	}
	perms := access.EffectivePermissions(clientID)
	token, err := s.tokens.IssueAccess(userID, sessionID, clientID, role, perms, access.PlatformAdmin)
	if err != nil {
		return "", nil, err
	}
	return token, perms, nil
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "email and password are required", nil)
		return
	}
	if !s.loginLimiter.Allow(clientIP(r) + "|" + req.Email) {
		w.Header().Set("Retry-After", "60")
		writeError(w, r, http.StatusTooManyRequests, "too_many_requests", "too many login attempts; try again later", nil)
		return
	}

	user, err := s.store.FindUserByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			// Equalize timing with a dummy Argon2id verification.
			auth.VerifyPassword(auth.DummyHash, req.Password)
			s.logger.Warn("login failed", "request_id", requestIDFrom(r), "reason", "invalid_credentials")
			writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "invalid email or password", nil)
			return
		}
		s.logger.Error("login lookup failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	passwordOK := auth.VerifyPassword(user.PasswordHash, req.Password)
	if !passwordOK || !user.Active() {
		s.logger.Warn("login failed", "request_id", requestIDFrom(r), "reason", "invalid_credentials")
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "invalid email or password", nil)
		return
	}

	memberships, err := s.store.LoadMemberships(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("login memberships failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	access := auth.Access{PlatformAdmin: user.IsPlatformAdmin, Memberships: memberships}
	admin := isAdminAccess(user.IsPlatformAdmin, access)
	if s.cfg.RequireAdminMFA && admin && !user.MFAEnabled {
		s.logger.Warn("login blocked: admin mfa not configured", "request_id", requestIDFrom(r), "user_id", user.ID.String())
		writeError(w, r, http.StatusForbidden, "mfa_setup_required", "MFA must be enabled for administrator accounts", nil)
		return
	}

	if user.MFAEnabled {
		if user.MFASecret == "" {
			writeError(w, r, http.StatusForbidden, "mfa_setup_required", "MFA is not fully configured for this account", nil)
			return
		}
		_, placeholderHash, err := newOpaqueToken()
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		expiresAt := s.now().UTC().Add(s.cfg.MFATokenTTL)
		sessionID, err := s.store.CreateSession(r.Context(), user.ID, nil, placeholderHash, expiresAt, false)
		if err != nil {
			s.logger.Error("create pending session failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		mfaToken, err := s.tokens.IssueMFA(user.ID, sessionID)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		writeJSON(w, http.StatusOK, loginResponse{MFARequired: true, MFAToken: mfaToken})
		return
	}

	activeClient := s.chooseActiveClient(user.IsPlatformAdmin, access)
	if !user.IsPlatformAdmin && activeClient == nil {
		writeError(w, r, http.StatusForbidden, "no_active_client", "user has no active client membership", nil)
		return
	}
	refreshRaw, refreshHash, err := newOpaqueToken()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	expiresAt := s.now().UTC().Add(s.cfg.RefreshTokenTTL)
	sessionID, err := s.store.CreateSession(r.Context(), user.ID, activeClient, refreshHash, expiresAt, true)
	if err != nil {
		s.logger.Error("create session failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	role := roleFor(user.IsPlatformAdmin, access, activeClient)
	accessToken, perms, err := s.issueAccessToken(user.ID, sessionID, activeClient, access, role)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	s.auditLogin(r, user.ID, user.IsPlatformAdmin, activeClient, false)
	summary := user.Summary()
	writeJSON(w, http.StatusOK, loginResponse{
		AccessToken:    accessToken,
		RefreshToken:   refreshRaw,
		TokenType:      "Bearer",
		ExpiresIn:      int(s.cfg.AccessTokenTTL.Seconds()),
		User:           &summary,
		ActiveClientID: activeClient,
		Role:           role,
		Permissions:    nonNilPermissions(perms),
	})
}

func (s *Server) handleMFAVerify(w http.ResponseWriter, r *http.Request) {
	var req mfaVerifyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.MFAToken = strings.TrimSpace(req.MFAToken)
	req.Code = strings.TrimSpace(req.Code)
	if req.MFAToken == "" || len(req.Code) != 6 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "mfaToken and a 6-digit code are required", nil)
		return
	}
	if !s.authLimiter.Allow(clientIP(r) + "|mfa") {
		w.Header().Set("Retry-After", "60")
		writeError(w, r, http.StatusTooManyRequests, "too_many_requests", "too many attempts; try again later", nil)
		return
	}
	claims, err := s.tokens.Parse(req.MFAToken)
	if err != nil || claims.Purpose != auth.TokenPurposeMFA {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	userID, err := claims.UserID()
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	sessionID, err := claims.SessionUUID()
	if err != nil || sessionID == uuid.Nil {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	sess, err := s.store.GetSessionByID(r.Context(), sessionID)
	if err != nil || sess.UserID != userID || sess.MFAVerified || sess.RevokedAt.Valid || !sess.RefreshExpiresAt.After(s.now()) {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	status, enabled, secret, err := s.store.GetUserMFA(r.Context(), userID)
	if err != nil || status != "active" || !enabled || secret == "" {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	if !auth.VerifyTOTP(secret, req.Code, s.now()) {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), userID)
	if err != nil || user.Status != "active" {
		writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
		return
	}
	memberships, err := s.store.LoadMemberships(r.Context(), userID)
	if err != nil {
		s.logger.Error("mfa memberships failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	access := auth.Access{PlatformAdmin: user.IsPlatformAdmin, Memberships: memberships}
	activeClient := s.chooseActiveClient(user.IsPlatformAdmin, access)
	if !user.IsPlatformAdmin && activeClient == nil {
		writeError(w, r, http.StatusForbidden, "no_active_client", "user has no active client membership", nil)
		return
	}
	refreshRaw, refreshHash, err := newOpaqueToken()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	expiresAt := s.now().UTC().Add(s.cfg.RefreshTokenTTL)
	if err := s.store.VerifyPendingSession(r.Context(), sessionID, userID, activeClient, refreshHash, expiresAt); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusUnauthorized, "invalid_mfa", "invalid or expired MFA challenge", nil)
			return
		}
		s.logger.Error("verify pending session failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	role := roleFor(user.IsPlatformAdmin, access, activeClient)
	accessToken, _, err := s.issueAccessToken(userID, sessionID, activeClient, access, role)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	s.auditLogin(r, user.ID, user.IsPlatformAdmin, activeClient, true)
	writeJSON(w, http.StatusOK, tokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshRaw,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.cfg.AccessTokenTTL.Seconds()),
	})
}

func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "refreshToken is required", nil)
		return
	}
	if !s.authLimiter.Allow(clientIP(r) + "|refresh") {
		w.Header().Set("Retry-After", "60")
		writeError(w, r, http.StatusTooManyRequests, "too_many_requests", "too many attempts; try again later", nil)
		return
	}
	oldHash := store.HashSecret(req.RefreshToken)
	sess, err := s.store.GetSessionByRefreshHash(r.Context(), oldHash)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusUnauthorized, "invalid_refresh", "invalid or expired refresh token", nil)
			return
		}
		s.logger.Error("refresh lookup failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if sess.RevokedAt.Valid || !sess.MFAVerified || !sess.RefreshExpiresAt.After(s.now()) {
		writeError(w, r, http.StatusUnauthorized, "invalid_refresh", "invalid or expired refresh token", nil)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), sess.UserID)
	if err != nil || user.Status != "active" {
		_ = s.store.RevokeSession(r.Context(), sess.ID, sess.UserID)
		writeError(w, r, http.StatusUnauthorized, "invalid_refresh", "invalid or expired refresh token", nil)
		return
	}
	memberships, err := s.store.LoadMemberships(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("refresh memberships failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	access := auth.Access{PlatformAdmin: user.IsPlatformAdmin, Memberships: memberships}
	activeClient := sess.ActiveClientID
	if activeClient != nil {
		valid := user.IsPlatformAdmin
		if !user.IsPlatformAdmin {
			valid = false
			for _, m := range memberships {
				if m.ClientID == *activeClient {
					valid = true
					break
				}
			}
		} else {
			tcTarget := tenant.Context{ClientID: *activeClient, UserID: user.ID, PlatformAdmin: true}
			if c, err := s.store.GetClient(r.Context(), tcTarget, *activeClient); err != nil || c.Status != "active" {
				valid = false
			}
		}
		if !valid {
			activeClient = nil
		}
	}
	if activeClient == nil && !user.IsPlatformAdmin {
		activeClient = s.chooseActiveClient(user.IsPlatformAdmin, access)
	}
	if activeClient == nil && !user.IsPlatformAdmin {
		writeError(w, r, http.StatusForbidden, "no_active_client", "user has no active client membership", nil)
		return
	}
	newRaw, newHash, err := newOpaqueToken()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	expiresAt := s.now().UTC().Add(s.cfg.RefreshTokenTTL)
	if err := s.store.RotateSessionRefresh(r.Context(), sess.ID, oldHash, newHash, expiresAt); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusUnauthorized, "invalid_refresh", "invalid or expired refresh token", nil)
			return
		}
		s.logger.Error("rotate refresh failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if !sameUUIDPtr(activeClient, sess.ActiveClientID) {
		if err := s.store.SetSessionActiveClient(r.Context(), sess.ID, activeClient); err != nil {
			s.logger.Error("update session active client failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
	}
	role := roleFor(user.IsPlatformAdmin, access, activeClient)
	accessToken, _, err := s.issueAccessToken(user.ID, sess.ID, activeClient, access, role)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, tokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRaw,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.cfg.AccessTokenTTL.Seconds()),
	})
}

func sameUUIDPtr(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	id := identityFrom(r)
	if id == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	if err := s.store.RevokeSession(r.Context(), id.SessionID, id.UserID); err != nil {
		s.logger.Error("logout failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if err := s.store.RecordAudit(r.Context(), id.TenantContext(), store.AuditEvent{
		ActorType:  "user",
		ActorID:    id.UserID.String(),
		Action:     "auth.logout",
		EntityType: "session",
		EntityID:   id.SessionID.String(),
	}); err != nil {
		s.logger.Error("audit logout failed", "request_id", requestIDFrom(r), "error", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleContextSwitch(w http.ResponseWriter, r *http.Request) {
	id := identityFrom(r)
	if id == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	var req contextSwitchRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	target, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil || target == uuid.Nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "clientId must be a valid UUID", nil)
		return
	}
	if !id.PlatformAdmin {
		allowed := false
		for _, m := range id.Access.Memberships {
			if m.ClientID == target {
				allowed = true
				break
			}
		}
		if !allowed {
			s.auditDenied(r, id, auth.PermClientsRead, "client", target.String())
			writeError(w, r, http.StatusForbidden, "forbidden", "you do not have access to this client", nil)
			return
		}
	}
	tcTarget := tenant.Context{ClientID: target, UserID: id.UserID, PlatformAdmin: id.PlatformAdmin}
	client, err := s.store.GetClient(r.Context(), tcTarget, target)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "client not found", nil)
			return
		}
		s.logger.Error("context switch client lookup failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if client.Status != "active" {
		writeError(w, r, http.StatusForbidden, "client_inactive", "client is not active", nil)
		return
	}
	if err := s.store.SetSessionActiveClient(r.Context(), id.SessionID, &target); err != nil {
		s.logger.Error("context switch update session failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	role := auth.RoleSuperadmin
	if !id.PlatformAdmin {
		role = id.Access.DisplayRole(target)
	}
	perms := id.Access.EffectivePermissions(target)
	accessToken, err := s.tokens.IssueAccess(id.UserID, id.SessionID, target, role, perms, id.PlatformAdmin)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	from := ""
	if id.ActiveClientID != nil {
		from = id.ActiveClientID.String()
	}
	if err := s.store.RecordAudit(r.Context(), tcTarget, store.AuditEvent{
		ActorType:  "user",
		ActorID:    id.UserID.String(),
		Action:     "auth.context.switch",
		EntityType: "client",
		EntityID:   target.String(),
		Payload:    map[string]any{"from": from, "to": target.String()},
	}); err != nil {
		s.logger.Error("audit context switch failed", "request_id", requestIDFrom(r), "error", err)
	}
	writeJSON(w, http.StatusOK, contextResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.cfg.AccessTokenTTL.Seconds()),
		ClientID:    target,
		Role:        role,
		Permissions: nonNilPermissions(perms),
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	id := identityFrom(r)
	if id == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	memberships := make([]membershipDTO, 0, len(id.Access.Memberships))
	for _, m := range id.Access.Memberships {
		dto := membershipDTO{Role: m.Role}
		if m.ClientID != uuid.Nil {
			v := m.ClientID
			dto.ClientID = &v
		}
		if m.ProjectID != uuid.Nil {
			v := m.ProjectID
			dto.ProjectID = &v
		}
		if m.SiteID != uuid.Nil {
			v := m.SiteID
			dto.SiteID = &v
		}
		memberships = append(memberships, dto)
	}
	writeJSON(w, http.StatusOK, meResponse{
		User:           id.User,
		ActiveClientID: id.ActiveClientID,
		Role:           id.Role,
		Permissions:    nonNilPermissions(id.Permissions),
		Memberships:    memberships,
	})
}

// auditDenied records a denied authorization attempt. Failures are logged but
// never change the response (the caller still returns 403).
func (s *Server) auditDenied(r *http.Request, id *Identity, permission, resourceType, resourceID string) {
	if id == nil {
		return
	}
	event := store.AuditEvent{
		ActorType:  "user",
		ActorID:    id.UserID.String(),
		Action:     "authz.denied",
		EntityType: resourceType,
		EntityID:   resourceID,
		Payload: map[string]any{
			"method":     r.Method,
			"path":       r.URL.Path,
			"permission": permission,
		},
	}
	if err := s.store.RecordAudit(r.Context(), id.TenantContext(), event); err != nil {
		s.logger.Error("audit denied failed", "request_id", requestIDFrom(r), "error", err)
	}
}

// requirePermission checks a permission that does not require a client context
// (e.g. clients:read/write).
func (s *Server) requirePermission(w http.ResponseWriter, r *http.Request, perm string) (*Identity, bool) {
	id := identityFrom(r)
	if id == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return nil, false
	}
	if !id.HasPermission(perm) {
		s.auditDenied(r, id, perm, "permission", perm)
		writeError(w, r, http.StatusForbidden, "forbidden", "insufficient permissions", nil)
		return nil, false
	}
	return id, true
}

// requireClientPermission checks that the identity has an active client and
// the requested permission, returning the effective scope for that permission.
func (s *Server) requireClientPermission(w http.ResponseWriter, r *http.Request, perm string) (*Identity, auth.Scope, bool) {
	id := identityFrom(r)
	if id == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return nil, auth.Scope{}, false
	}
	if id.ActiveClientID == nil {
		s.auditDenied(r, id, perm, "client_context", "")
		writeError(w, r, http.StatusForbidden, "client_context_required", "an explicit client context is required", nil)
		return nil, auth.Scope{}, false
	}
	if !id.HasPermission(perm) {
		s.auditDenied(r, id, perm, "permission", perm)
		writeError(w, r, http.StatusForbidden, "forbidden", "insufficient permissions", nil)
		return nil, auth.Scope{}, false
	}
	return id, id.Access.ScopeFor(*id.ActiveClientID, perm), true
}

// parsePathUUID parses a chi URL parameter as a non-nil UUID.
func parsePathUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	raw := chi.URLParam(r, name)
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", name+" must be a valid UUID", nil)
		return uuid.Nil, false
	}
	return id, true
}
