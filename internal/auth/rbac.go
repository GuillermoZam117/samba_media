package auth

import (
	"sort"

	"github.com/google/uuid"
)

// Role keys.
const (
	RoleSuperadmin   = "superadmin"
	RoleClientAdmin  = "client_admin"
	RoleProjectAdmin = "project_admin"
	RoleSiteAdmin    = "site_admin"
	RoleOperator     = "operator"
	RoleTechnician   = "technician"
	RoleAuditor      = "auditor"
)

// Permission keys.
const (
	PermClientsRead      = "clients:read"
	PermClientsWrite     = "clients:write"
	PermProjectsRead     = "projects:read"
	PermProjectsWrite    = "projects:write"
	PermSitesRead        = "sites:read"
	PermSitesWrite       = "sites:write"
	PermDevicesRead      = "devices:read"
	PermDevicesWrite     = "devices:write"
	PermEnrollmentsWrite = "enrollments:write"
	PermCommandsRead     = "commands:read"
	PermCommandsWrite    = "commands:write"
	PermUsersRead        = "users:read"
	PermUsersWrite       = "users:write"
	PermAuditRead        = "audit:read"
)

var allPermissions = []string{
	PermClientsRead, PermClientsWrite,
	PermProjectsRead, PermProjectsWrite,
	PermSitesRead, PermSitesWrite,
	PermDevicesRead, PermDevicesWrite,
	PermEnrollmentsWrite,
	PermCommandsRead, PermCommandsWrite,
	PermUsersRead, PermUsersWrite,
	PermAuditRead,
}

var rolePermissions = map[string][]string{
	RoleSuperadmin:   allPermissions,
	RoleClientAdmin:  {PermClientsRead, PermProjectsRead, PermProjectsWrite, PermSitesRead, PermSitesWrite, PermDevicesRead, PermDevicesWrite, PermEnrollmentsWrite, PermCommandsRead, PermCommandsWrite, PermUsersRead, PermUsersWrite, PermAuditRead},
	RoleProjectAdmin: {PermProjectsRead, PermSitesRead, PermSitesWrite, PermDevicesRead, PermDevicesWrite, PermEnrollmentsWrite, PermCommandsRead, PermCommandsWrite, PermUsersRead, PermAuditRead},
	RoleSiteAdmin:    {PermProjectsRead, PermSitesRead, PermDevicesRead, PermDevicesWrite, PermEnrollmentsWrite, PermCommandsRead, PermCommandsWrite, PermAuditRead},
	RoleOperator:     {PermProjectsRead, PermSitesRead, PermDevicesRead, PermEnrollmentsWrite, PermCommandsRead, PermCommandsWrite},
	RoleTechnician:   {PermProjectsRead, PermSitesRead, PermDevicesRead, PermDevicesWrite, PermEnrollmentsWrite, PermCommandsRead, PermCommandsWrite},
	RoleAuditor:      {PermProjectsRead, PermSitesRead, PermDevicesRead, PermCommandsRead, PermUsersRead, PermAuditRead},
}

// RoleOrder is used to pick a display role when a user has multiple memberships.
var roleOrder = []string{RoleClientAdmin, RoleProjectAdmin, RoleSiteAdmin, RoleOperator, RoleTechnician, RoleAuditor}

// IsAdminRole reports whether a role requires MFA.
func IsAdminRole(role string) bool {
	switch role {
	case RoleSuperadmin, RoleClientAdmin, RoleProjectAdmin, RoleSiteAdmin:
		return true
	default:
		return false
	}
}

// IsKnownRole reports whether role is a supported role key.
func IsKnownRole(role string) bool {
	_, ok := rolePermissions[role]
	return ok
}

// PermissionsForRole returns a sorted copy of the permissions granted by role.
func PermissionsForRole(role string) []string {
	perms := append([]string(nil), rolePermissions[role]...)
	sort.Strings(perms)
	return perms
}

// HasPermission reports whether role grants perm.
func HasPermission(role, perm string) bool {
	for _, p := range rolePermissions[role] {
		if p == perm {
			return true
		}
	}
	return false
}

// Membership is a role assignment scoped to a client/project/site.
type Membership struct {
	Role      string
	ClientID  uuid.UUID
	ProjectID uuid.UUID
	SiteID    uuid.UUID
}

// Access is the effective access computed from platform flag and memberships.
type Access struct {
	PlatformAdmin bool
	Memberships   []Membership
}

// EffectivePermissions returns the sorted union of permissions for clientID.
// A platform admin has all permissions; without an active client only client
// management permissions are available.
func (a Access) EffectivePermissions(clientID uuid.UUID) []string {
	if a.PlatformAdmin {
		if clientID == uuid.Nil {
			return []string{PermClientsRead, PermClientsWrite}
		}
		return PermissionsForRole(RoleSuperadmin)
	}
	set := map[string]struct{}{}
	for _, m := range a.Memberships {
		if m.ClientID != clientID {
			continue
		}
		for _, p := range rolePermissions[m.Role] {
			set[p] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Can reports whether the access has perm for clientID.
func (a Access) Can(clientID uuid.UUID, perm string) bool {
	for _, p := range a.EffectivePermissions(clientID) {
		if p == perm {
			return true
		}
	}
	return false
}

// DisplayRole returns the highest-precedence role for clientID.
func (a Access) DisplayRole(clientID uuid.UUID) string {
	if a.PlatformAdmin {
		return RoleSuperadmin
	}
	present := map[string]bool{}
	for _, m := range a.Memberships {
		if m.ClientID == clientID {
			present[m.Role] = true
		}
	}
	for _, r := range roleOrder {
		if present[r] {
			return r
		}
	}
	return ""
}

// Scope describes which projects/sites are covered by a permission.
type Scope struct {
	All          bool
	ProjectIDs   map[uuid.UUID]struct{}
	SiteProjects map[uuid.UUID]uuid.UUID
}

// AllowsProject reports whether projectID is inside the scope.
func (s Scope) AllowsProject(projectID uuid.UUID) bool {
	if s.All {
		return true
	}
	if projectID == uuid.Nil {
		return false
	}
	if _, ok := s.ProjectIDs[projectID]; ok {
		return true
	}
	for _, p := range s.SiteProjects {
		if p == projectID {
			return true
		}
	}
	return false
}

// AllowsSite reports whether projectID/siteID is inside the scope.
func (s Scope) AllowsSite(projectID, siteID uuid.UUID) bool {
	if s.All {
		return true
	}
	if siteID == uuid.Nil {
		return s.AllowsProject(projectID)
	}
	if p, ok := s.SiteProjects[siteID]; ok && p == projectID {
		return true
	}
	_, ok := s.ProjectIDs[projectID]
	return ok
}

// AllowsDevice reports whether a device assigned to projectID/siteID is in
// scope. Client-level devices (no project) and project-level devices (no site)
// are not visible to site-scoped memberships.
func (s Scope) AllowsDevice(projectID, siteID uuid.UUID) bool {
	if s.All {
		return true
	}
	if projectID == uuid.Nil {
		return false
	}
	if siteID != uuid.Nil {
		if p, ok := s.SiteProjects[siteID]; ok && p == projectID {
			return true
		}
	}
	_, ok := s.ProjectIDs[projectID]
	return ok
}

// ScopeFor computes the resource scope granted by perm for clientID.
func (a Access) ScopeFor(clientID uuid.UUID, perm string) Scope {
	scope := Scope{
		ProjectIDs:   map[uuid.UUID]struct{}{},
		SiteProjects: map[uuid.UUID]uuid.UUID{},
	}
	if a.PlatformAdmin {
		if clientID != uuid.Nil {
			scope.All = true
		}
		return scope
	}
	for _, m := range a.Memberships {
		if m.ClientID != clientID || !HasPermission(m.Role, perm) {
			continue
		}
		if m.ProjectID == uuid.Nil && m.SiteID == uuid.Nil {
			scope.All = true
			return scope
		}
		if m.SiteID != uuid.Nil {
			if m.ProjectID != uuid.Nil {
				scope.SiteProjects[m.SiteID] = m.ProjectID
			}
			continue
		}
		if m.ProjectID != uuid.Nil {
			scope.ProjectIDs[m.ProjectID] = struct{}{}
		}
	}
	return scope
}
