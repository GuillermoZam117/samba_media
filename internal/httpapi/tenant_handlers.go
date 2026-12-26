package httpapi

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/tenant"
)

type clientList struct {
	Clients []store.Client `json:"clients"`
}

type createClientRequest struct {
	Name string `json:"name"`
}

type projectList struct {
	Projects []store.Project `json:"projects"`
}

type createProjectRequest struct {
	Name string `json:"name"`
}

type siteList struct {
	Sites []store.Site `json:"sites"`
}

type createSiteRequest struct {
	ProjectID uuid.UUID `json:"projectId"`
	Name      string    `json:"name"`
}

type deviceList struct {
	Devices []store.Device `json:"devices"`
	Total   int            `json:"total"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
}

type createDeviceRequest struct {
	Name      string     `json:"name"`
	ProjectID *uuid.UUID `json:"projectId"`
	SiteID    *uuid.UUID `json:"siteId"`
	OS        string     `json:"os"`
	Arch      string     `json:"arch"`
}

type userList struct {
	Users []store.UserSummary `json:"users"`
}

type createUserRequest struct {
	Email       string     `json:"email"`
	DisplayName string     `json:"displayName"`
	Password    string     `json:"password"`
	Role        string     `json:"role"`
	ProjectID   *uuid.UUID `json:"projectId"`
	SiteID      *uuid.UUID `json:"siteId"`
}

type createMembershipRequest struct {
	Role      string     `json:"role"`
	ProjectID *uuid.UUID `json:"projectId"`
	SiteID    *uuid.UUID `json:"siteId"`
}

type createEnrollmentRequest struct {
	ClientID   uuid.UUID  `json:"clientId"`
	ProjectID  *uuid.UUID `json:"projectId"`
	SiteID     *uuid.UUID `json:"siteId"`
	TTLSeconds *int       `json:"ttlSeconds"`
}

type createEnrollmentResponse struct {
	EnrollmentCode string    `json:"enrollmentCode"`
	ExpiresAt      time.Time `json:"expiresAt"`
}

func validName(raw string, max int) bool {
	name := strings.TrimSpace(raw)
	return name != "" && len(name) <= max
}

func validEmail(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(raw)
	if err != nil {
		return false
	}
	return strings.EqualFold(addr.Address, raw) && strings.Contains(raw, "@")
}

func validPassword(raw string) bool {
	return len(raw) >= 8 && len(raw) <= 200
}

// validateRoleScope enforces least-privilege scope requirements per role.
func validateRoleScope(role string, projectID, siteID *uuid.UUID) string {
	if !auth.IsKnownRole(role) || role == auth.RoleSuperadmin {
		return "role is not allowed"
	}
	switch role {
	case auth.RoleClientAdmin:
		if projectID != nil || siteID != nil {
			return "client_admin membership must be client-wide"
		}
	case auth.RoleProjectAdmin:
		if projectID == nil {
			return "project_admin requires projectId"
		}
	case auth.RoleSiteAdmin:
		if siteID == nil {
			return "site_admin requires siteId"
		}
	}
	return ""
}

func (s *Server) handleListClients(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requirePermission(w, r, auth.PermClientsRead)
	if !ok {
		return
	}
	clients, err := s.store.ListClients(r.Context(), id.TenantContext())
	if err != nil {
		s.logger.Error("list clients failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, clientList{Clients: clients})
}

func (s *Server) handleCreateClient(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requirePermission(w, r, auth.PermClientsWrite)
	if !ok {
		return
	}
	if !id.PlatformAdmin {
		s.auditDenied(r, id, auth.PermClientsWrite, "client", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "only platform administrators can create clients", nil)
		return
	}
	var req createClientRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	if !validName(req.Name, 200) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "name is required and must be at most 200 characters", nil)
		return
	}
	tc := tenant.Context{UserID: id.UserID, PlatformAdmin: true}
	client, err := s.store.CreateClient(r.Context(), tc, strings.TrimSpace(req.Name))
	if err != nil {
		s.logger.Error("create client failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusCreated, client)
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermProjectsRead)
	if !ok {
		return
	}
	projects, err := s.store.ListProjects(r.Context(), id.TenantContext(), scope)
	if err != nil {
		s.logger.Error("list projects failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, projectList{Projects: projects})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermProjectsWrite)
	if !ok {
		return
	}
	if !scope.All {
		s.auditDenied(r, id, auth.PermProjectsWrite, "project", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "creating projects requires client-wide scope", nil)
		return
	}
	var req createProjectRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	if !validName(req.Name, 200) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "name is required and must be at most 200 characters", nil)
		return
	}
	project, err := s.store.CreateProject(r.Context(), id.TenantContext(), strings.TrimSpace(req.Name))
	if err != nil {
		if store.IsUniqueViolation(err) {
			writeError(w, r, http.StatusConflict, "conflict", "a project with that name already exists", nil)
			return
		}
		s.logger.Error("create project failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusCreated, project)
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermProjectsRead)
	if !ok {
		return
	}
	resourceID, ok := parsePathUUID(w, r, "projectId")
	if !ok {
		return
	}
	project, err := s.store.GetProject(r.Context(), id.TenantContext(), resourceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "project", resourceID, auth.PermProjectsRead)
			return
		}
		s.logger.Error("get project failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if !scope.AllowsProject(project.ID) {
		s.auditDenied(r, id, auth.PermProjectsRead, "project", project.ID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "project is outside your scope", nil)
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (s *Server) handleListSites(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermSitesRead)
	if !ok {
		return
	}
	sites, err := s.store.ListSites(r.Context(), id.TenantContext(), scope)
	if err != nil {
		s.logger.Error("list sites failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, siteList{Sites: sites})
}

func (s *Server) handleCreateSite(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermSitesWrite)
	if !ok {
		return
	}
	var req createSiteRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	if req.ProjectID == uuid.Nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "projectId is required", nil)
		return
	}
	if !validName(req.Name, 200) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "name is required and must be at most 200 characters", nil)
		return
	}
	if !scope.AllowsProject(req.ProjectID) {
		s.auditDenied(r, id, auth.PermSitesWrite, "project", req.ProjectID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "project is outside your scope", nil)
		return
	}
	site, err := s.store.CreateSite(r.Context(), id.TenantContext(), req.ProjectID, strings.TrimSpace(req.Name))
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			s.writeNotFoundOrCrossTenant(w, r, id, "project", req.ProjectID, auth.PermSitesWrite)
		case store.IsUniqueViolation(err):
			writeError(w, r, http.StatusConflict, "conflict", "a site with that name already exists in the project", nil)
		default:
			s.logger.Error("create site failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, site)
}

func (s *Server) handleGetSite(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermSitesRead)
	if !ok {
		return
	}
	resourceID, ok := parsePathUUID(w, r, "siteId")
	if !ok {
		return
	}
	site, err := s.store.GetSite(r.Context(), id.TenantContext(), resourceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "site", resourceID, auth.PermSitesRead)
			return
		}
		s.logger.Error("get site failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if !scope.AllowsSite(site.ProjectID, site.ID) {
		s.auditDenied(r, id, auth.PermSitesRead, "site", site.ID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "site is outside your scope", nil)
		return
	}
	writeJSON(w, http.StatusOK, site)
}

func (s *Server) handleListDevices(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermDevicesRead)
	if !ok {
		return
	}
	q := r.URL.Query()
	statusFilter := strings.TrimSpace(q.Get("status"))
	switch statusFilter {
	case "", "unassigned", "online", "stale", "offline", "retired":
	default:
		writeError(w, r, http.StatusBadRequest, "validation_error", "status filter is invalid", nil)
		return
	}
	var projectFilter, siteFilter *uuid.UUID
	if raw := strings.TrimSpace(q.Get("projectId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			writeError(w, r, http.StatusBadRequest, "validation_error", "projectId must be a valid UUID", nil)
			return
		}
		projectFilter = &parsed
	}
	if raw := strings.TrimSpace(q.Get("siteId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil || parsed == uuid.Nil {
			writeError(w, r, http.StatusBadRequest, "validation_error", "siteId must be a valid UUID", nil)
			return
		}
		siteFilter = &parsed
	}
	limit := 100
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			writeError(w, r, http.StatusBadRequest, "validation_error", "limit must be an integer between 1 and 200", nil)
			return
		}
		limit = parsed
	}
	offset := 0
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			writeError(w, r, http.StatusBadRequest, "validation_error", "offset must be a non-negative integer", nil)
			return
		}
		offset = parsed
	}
	all, err := s.store.ListDevices(r.Context(), id.TenantContext(), scope)
	if err != nil {
		s.logger.Error("list devices failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	filtered := make([]store.Device, 0, len(all))
	for _, d := range all {
		if !scopeAllowsDevice(scope, &d) {
			continue
		}
		if statusFilter != "" && d.Status != statusFilter {
			continue
		}
		if projectFilter != nil && (d.ProjectID == nil || *d.ProjectID != *projectFilter) {
			continue
		}
		if siteFilter != nil && (d.SiteID == nil || *d.SiteID != *siteFilter) {
			continue
		}
		filtered = append(filtered, d)
	}
	total := len(filtered)
	page := make([]store.Device, 0)
	if offset < total {
		end := offset + limit
		if end > total {
			end = total
		}
		page = filtered[offset:end]
	}
	writeJSON(w, http.StatusOK, deviceList{Devices: page, Total: total, Limit: limit, Offset: offset})
}

func (s *Server) handleCreateDevice(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermDevicesWrite)
	if !ok {
		return
	}
	var req createDeviceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	if !validName(req.Name, 200) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "name is required and must be at most 200 characters", nil)
		return
	}
	resolvedProject := req.ProjectID
	if req.SiteID != nil {
		site, err := s.store.GetSite(r.Context(), id.TenantContext(), *req.SiteID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				s.writeNotFoundOrCrossTenant(w, r, id, "site", *req.SiteID, auth.PermDevicesWrite)
				return
			}
			s.logger.Error("create device site lookup failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		if req.ProjectID != nil && *req.ProjectID != site.ProjectID {
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "site does not belong to project", nil)
			return
		}
		projectID := site.ProjectID
		resolvedProject = &projectID
	}
	projectVal, siteVal := uuid.Nil, uuid.Nil
	if resolvedProject != nil {
		projectVal = *resolvedProject
	}
	if req.SiteID != nil {
		siteVal = *req.SiteID
	}
	if !scope.AllowsDevice(projectVal, siteVal) {
		s.auditDenied(r, id, auth.PermDevicesWrite, "device", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "device scope is outside your permissions", nil)
		return
	}
	device, err := s.store.CreateDevice(r.Context(), id.TenantContext(), store.CreateDeviceInput{
		Name:      strings.TrimSpace(req.Name),
		ProjectID: resolvedProject,
		SiteID:    req.SiteID,
		OS:        strings.TrimSpace(req.OS),
		Arch:      strings.TrimSpace(req.Arch),
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "project or site not found", nil)
		case errors.Is(err, store.ErrInvalidReference):
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "site does not belong to project", nil)
		case store.IsUniqueViolation(err):
			writeError(w, r, http.StatusConflict, "conflict", "a device with that name already exists", nil)
		default:
			s.logger.Error("create device failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, device)
}

func (s *Server) handleGetDevice(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermDevicesRead)
	if !ok {
		return
	}
	resourceID, ok := parsePathUUID(w, r, "deviceId")
	if !ok {
		return
	}
	device, err := s.store.GetDevice(r.Context(), id.TenantContext(), resourceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "device", resourceID, auth.PermDevicesRead)
			return
		}
		s.logger.Error("get device failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	projectVal, siteVal := uuid.Nil, uuid.Nil
	if device.ProjectID != nil {
		projectVal = *device.ProjectID
	}
	if device.SiteID != nil {
		siteVal = *device.SiteID
	}
	if !scope.AllowsDevice(projectVal, siteVal) {
		s.auditDenied(r, id, auth.PermDevicesRead, "device", device.ID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "device is outside your scope", nil)
		return
	}
	writeJSON(w, http.StatusOK, device)
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermUsersRead)
	if !ok {
		return
	}
	users, err := s.store.ListUsers(r.Context(), id.TenantContext(), scope)
	if err != nil {
		s.logger.Error("list users failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, userList{Users: users})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermUsersWrite)
	if !ok {
		return
	}
	if !scope.All {
		s.auditDenied(r, id, auth.PermUsersWrite, "user", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "creating users requires client-wide scope", nil)
		return
	}
	var req createUserRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.Role = strings.TrimSpace(req.Role)
	if !validEmail(req.Email) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "a valid email is required", nil)
		return
	}
	if !validPassword(req.Password) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "password must be between 8 and 200 characters", nil)
		return
	}
	if msg := validateRoleScope(req.Role, req.ProjectID, req.SiteID); msg != "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", msg, nil)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("hash password failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	summary, err := s.store.CreateUser(r.Context(), id.TenantContext(), store.CreateUserInput{
		Email:       req.Email,
		DisplayName: req.DisplayName,
		Role:        req.Role,
		ProjectID:   req.ProjectID,
		SiteID:      req.SiteID,
	}, hash)
	if err != nil {
		switch {
		case store.IsUniqueViolation(err):
			writeError(w, r, http.StatusConflict, "conflict", "email already exists", nil)
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "project or site not found", nil)
		case errors.Is(err, store.ErrInvalidReference):
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "site does not belong to project", nil)
		default:
			s.logger.Error("create user failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, summary)
}

func (s *Server) handleCreateMembership(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermUsersWrite)
	if !ok {
		return
	}
	if !scope.All {
		s.auditDenied(r, id, auth.PermUsersWrite, "membership", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "assigning roles requires client-wide scope", nil)
		return
	}
	userID, ok := parsePathUUID(w, r, "userId")
	if !ok {
		return
	}
	var req createMembershipRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	req.Role = strings.TrimSpace(req.Role)
	if msg := validateRoleScope(req.Role, req.ProjectID, req.SiteID); msg != "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", msg, nil)
		return
	}
	row, err := s.store.CreateMembership(r.Context(), id.TenantContext(), userID, req.Role, req.ProjectID, req.SiteID)
	if err != nil {
		switch {
		case store.IsUniqueViolation(err):
			writeError(w, r, http.StatusConflict, "conflict", "membership already exists", nil)
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "user, project or site not found", nil)
		case errors.Is(err, store.ErrInvalidReference):
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "site does not belong to project", nil)
		default:
			s.logger.Error("create membership failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, membershipDTO{
		Role: row.Role, ClientID: row.ClientID, ProjectID: row.ProjectID, SiteID: row.SiteID,
	})
}

func (s *Server) handleCreateEnrollment(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermEnrollmentsWrite)
	if !ok {
		return
	}
	if !s.enrollmentLimiter.Allow(id.UserID.String()) {
		writeError(w, r, http.StatusTooManyRequests, "too_many_requests", "too many enrollment codes requested; retry later", nil)
		return
	}
	var req createEnrollmentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body", nil)
		return
	}
	if req.ClientID == uuid.Nil || req.ClientID != *id.ActiveClientID {
		s.auditDenied(r, id, auth.PermEnrollmentsWrite, "enrollment_code", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "clientId must match the active client context", nil)
		return
	}
	ttl := 600
	if req.TTLSeconds != nil {
		ttl = *req.TTLSeconds
	}
	if ttl < 60 || ttl > 3600 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "ttlSeconds must be between 60 and 3600", nil)
		return
	}
	resolvedProject := req.ProjectID
	if req.SiteID != nil {
		site, err := s.store.GetSite(r.Context(), id.TenantContext(), *req.SiteID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				s.writeNotFoundOrCrossTenant(w, r, id, "site", *req.SiteID, auth.PermEnrollmentsWrite)
				return
			}
			s.logger.Error("enrollment site lookup failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
			return
		}
		if req.ProjectID != nil && *req.ProjectID != site.ProjectID {
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "site does not belong to project", nil)
			return
		}
		projectID := site.ProjectID
		resolvedProject = &projectID
	}
	projectVal, siteVal := uuid.Nil, uuid.Nil
	if resolvedProject != nil {
		projectVal = *resolvedProject
	}
	if req.SiteID != nil {
		siteVal = *req.SiteID
	}
	if !scope.AllowsDevice(projectVal, siteVal) {
		s.auditDenied(r, id, auth.PermEnrollmentsWrite, "enrollment_code", "")
		writeError(w, r, http.StatusForbidden, "forbidden", "enrollment scope is outside your permissions", nil)
		return
	}
	createdBy := id.UserID
	code, expiresAt, err := s.store.CreateEnrollment(r.Context(), id.TenantContext(), store.CreateEnrollmentInput{
		ClientID:  req.ClientID,
		ProjectID: resolvedProject,
		SiteID:    req.SiteID,
		TTL:       time.Duration(ttl) * time.Second,
		CreatedBy: &createdBy,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "project or site not found", nil)
		case errors.Is(err, store.ErrInvalidReference):
			writeError(w, r, http.StatusBadRequest, "invalid_reference", "site does not belong to project", nil)
		default:
			s.logger.Error("create enrollment failed", "request_id", requestIDFrom(r), "error", err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, createEnrollmentResponse{EnrollmentCode: code, ExpiresAt: expiresAt})
}

// writeNotFoundOrCrossTenant returns 403 (audited) when the resource exists in
// another tenant and 404 when it does not exist at all.
func (s *Server) writeNotFoundOrCrossTenant(w http.ResponseWriter, r *http.Request, id *Identity, resource string, resourceID uuid.UUID, perm string) {
	owner, exists, err := s.store.LookupResourceTenant(r.Context(), resource, resourceID)
	if err != nil {
		s.logger.Error("resource tenant lookup failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if exists && id.ActiveClientID != nil && owner != *id.ActiveClientID {
		s.auditDenied(r, id, perm, resource, resourceID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "resource is not accessible", nil)
		return
	}
	writeError(w, r, http.StatusNotFound, "not_found", resource+" not found", nil)
}
