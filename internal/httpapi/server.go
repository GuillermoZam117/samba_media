// Package httpapi implements the HTTP surface of the Samba Media API.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/admin"
	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/commands"
	"github.com/sambamedia/samba-media/internal/config"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/tenant"
)

// Server wires configuration, persistence and HTTP handlers.
type Server struct {
	cfg          *config.Config
	store        *store.Store
	tokens       *auth.TokenManager
	logger       *slog.Logger
	version      string
	loginLimiter *rateLimiter
	authLimiter  *rateLimiter
	// Public and authenticated enrollment endpoints are fixed-window limited
	// in-memory per API instance to curb code brute force and issuance abuse.
	enrollmentLimiter   *rateLimiter
	deviceEnrollLimiter *rateLimiter
	commandSigner       *commands.Signer
	now                 func() time.Time
}

// Options are dependencies for New.
type Options struct {
	Config        *config.Config
	Store         *store.Store
	Tokens        *auth.TokenManager
	Logger        *slog.Logger
	Version       string
	CommandSigner *commands.Signer
}

// New creates a Server.
func New(opts Options) *Server {
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	signer := opts.CommandSigner
	if signer == nil {
		signer = commands.DevSigner()
	}
	return &Server{
		cfg:                 opts.Config,
		store:               opts.Store,
		tokens:              opts.Tokens,
		logger:              logger,
		version:             version,
		loginLimiter:        newRateLimiter(opts.Config.LoginRateLimit, opts.Config.LoginRateWindow),
		authLimiter:         newRateLimiter(opts.Config.LoginRateLimit*3, opts.Config.LoginRateWindow),
		enrollmentLimiter:   newRateLimiter(60, time.Minute),
		deviceEnrollLimiter: newRateLimiter(120, time.Minute),
		commandSigner:       signer,
		now:                 time.Now,
	}
}

// Handler builds the HTTP router.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(requestIDMiddleware)
	r.Use(securityHeadersMiddleware)
	r.Use(loggingMiddleware(s.logger))
	r.Use(recoveryMiddleware(s.logger))

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		writeError(w, req, http.StatusNotFound, "not_found", "route not found", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		writeError(w, req, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
	})

	r.Get("/healthz", s.handleHealth)
	r.Get("/readyz", s.handleReady)

	r.Get("/admin", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/admin/", http.StatusMovedPermanently)
	})
	r.Handle("/admin/*", http.StripPrefix("/admin", admin.Handler()))

	r.Route("/v1", func(v1 chi.Router) {
		v1.Post("/auth/login", s.handleLogin)
		v1.Post("/auth/mfa/verify", s.handleMFAVerify)
		v1.Post("/auth/refresh", s.handleRefresh)

		v1.Group(func(authed chi.Router) {
			authed.Use(s.adminAuthMiddleware)
			authed.Post("/auth/logout", s.handleLogout)
			authed.Post("/auth/context", s.handleContextSwitch)
			authed.Get("/auth/me", s.handleMe)

			authed.Get("/clients", s.handleListClients)
			authed.Post("/clients", s.handleCreateClient)

			authed.Get("/projects", s.handleListProjects)
			authed.Post("/projects", s.handleCreateProject)
			authed.Get("/projects/{projectId}", s.handleGetProject)

			authed.Get("/sites", s.handleListSites)
			authed.Post("/sites", s.handleCreateSite)
			authed.Get("/sites/{siteId}", s.handleGetSite)

			authed.Get("/devices", s.handleListDevices)
			authed.Post("/devices", s.handleCreateDevice)
			authed.Get("/devices/{deviceId}", s.handleGetDevice)
			authed.Post("/devices/{deviceId}/tokens/rotate", s.handleRotateDeviceToken)
			authed.Post("/devices/{deviceId}/tokens/revoke", s.handleRevokeDeviceTokens)

			authed.Get("/users", s.handleListUsers)
			authed.Post("/users", s.handleCreateUser)
			authed.Post("/users/{userId}/memberships", s.handleCreateMembership)

			authed.Post("/enrollments", s.handleCreateEnrollment)

			authed.Post("/commands", s.handleCreateCommand)
			authed.Get("/commands", s.handleListCommands)
			authed.Get("/commands/{commandId}", s.handleGetCommand)
			authed.Get("/commands/{commandId}/audit", s.handleCommandAudit)
			authed.Post("/commands/{commandId}/cancel", s.handleCancelCommand)

			authed.Get("/screenshots/{screenshotId}", s.handleGetScreenshot)
		})

		v1.Post("/device/enroll", s.handleDeviceEnroll)
		v1.Group(func(dev chi.Router) {
			dev.Use(s.deviceAuthMiddleware)
			dev.Post("/device/heartbeat", s.handleDeviceHeartbeat)
			dev.Post("/commands/{commandId}/ack", s.handleCommandAck)
			dev.Post("/commands/{commandId}/result", s.handleCommandResult)
			dev.Post("/screenshots", s.handleUploadScreenshot)
		})
	})

	return r
}

// Identity is the authenticated admin/user request context.
type Identity struct {
	User           store.UserSummary
	UserID         uuid.UUID
	SessionID      uuid.UUID
	ActiveClientID *uuid.UUID
	PlatformAdmin  bool
	Role           string
	Permissions    []string
	Access         auth.Access
}

// HasPermission reports whether the identity has perm in its active context.
func (id *Identity) HasPermission(perm string) bool {
	for _, p := range id.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

// TenantContext returns the RLS context for store calls.
func (id *Identity) TenantContext() tenant.Context {
	tc := tenant.Context{UserID: id.UserID, PlatformAdmin: id.PlatformAdmin}
	if id.ActiveClientID != nil {
		tc.ClientID = *id.ActiveClientID
	}
	return tc
}

// ActiveClient returns the active client id or uuid.Nil.
func (id *Identity) ActiveClient() uuid.UUID {
	if id.ActiveClientID == nil {
		return uuid.Nil
	}
	return *id.ActiveClientID
}

type identityKey struct{}
type deviceAuthKey struct{}

func identityFrom(r *http.Request) *Identity {
	id, _ := r.Context().Value(identityKey{}).(*Identity)
	return id
}

func deviceAuthFrom(r *http.Request) *store.DeviceAuth {
	da, _ := r.Context().Value(deviceAuthKey{}).(*store.DeviceAuth)
	return da
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func (s *Server) adminAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := bearerToken(r)
		if raw == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="samba-media"`)
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
			return
		}
		claims, err := s.tokens.Parse(raw)
		if err != nil || claims.Purpose != auth.TokenPurposeAccess {
			w.Header().Set("WWW-Authenticate", `Bearer realm="samba-media", error="invalid_token"`)
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
			return
		}
		userID, err := claims.UserID()
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
			return
		}
		sessionID, err := claims.SessionUUID()
		if err != nil || sessionID == uuid.Nil {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
			return
		}
		claimClient, err := claims.ClientUUID()
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
			return
		}

		sess, err := s.store.GetSessionByID(r.Context(), sessionID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
				return
			}
			s.logger.Error("load session failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		if sess.UserID != userID || sess.RevokedAt.Valid || !sess.MFAVerified || !sess.RefreshExpiresAt.After(s.now()) {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
			return
		}
		sessionClient := uuid.Nil
		if sess.ActiveClientID != nil {
			sessionClient = *sess.ActiveClientID
		}
		if sessionClient != claimClient {
			writeError(w, r, http.StatusUnauthorized, "session_context_changed", "session context changed; refresh the session", nil)
			return
		}

		user, err := s.store.GetUserByID(r.Context(), userID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
				return
			}
			s.logger.Error("load user failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		if user.Status != "active" {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
			return
		}
		memberships, err := s.store.LoadMemberships(r.Context(), userID)
		if err != nil {
			s.logger.Error("load memberships failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		access := auth.Access{PlatformAdmin: user.IsPlatformAdmin, Memberships: memberships}
		if sess.ActiveClientID != nil && !user.IsPlatformAdmin {
			allowed := false
			for _, m := range memberships {
				if m.ClientID == *sess.ActiveClientID {
					allowed = true
					break
				}
			}
			if !allowed {
				writeError(w, r, http.StatusUnauthorized, "client_context_invalid", "active client is no longer available; refresh the session", nil)
				return
			}
		}
		perms := access.EffectivePermissions(sessionClient)
		role := ""
		if user.IsPlatformAdmin {
			role = auth.RoleSuperadmin
		} else if sess.ActiveClientID != nil {
			role = access.DisplayRole(*sess.ActiveClientID)
		}
		identity := &Identity{
			User:           *user,
			UserID:         userID,
			SessionID:      sessionID,
			ActiveClientID: sess.ActiveClientID,
			PlatformAdmin:  user.IsPlatformAdmin,
			Role:           role,
			Permissions:    perms,
			Access:         access,
		}
		ctx := context.WithValue(r.Context(), identityKey{}, identity)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) deviceAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := bearerToken(r)
		if raw == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="samba-media-device"`)
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "device authentication required", nil)
			return
		}
		authInfo, err := s.store.AuthenticateDeviceToken(r.Context(), raw)
		if err != nil {
			if errors.Is(err, store.ErrUnauthorized) {
				w.Header().Set("WWW-Authenticate", `Bearer realm="samba-media-device", error="invalid_token"`)
				writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid device token", nil)
				return
			}
			s.logger.Error("device auth failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		ctx := context.WithValue(r.Context(), deviceAuthKey{}, authInfo)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
