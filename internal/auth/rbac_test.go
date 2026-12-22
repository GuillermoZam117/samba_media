package auth

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

var (
	clientA  = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	clientB  = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	project1 = uuid.MustParse("aaaaaaaa-1111-4111-8111-111111111111")
	project2 = uuid.MustParse("aaaaaaaa-2222-4222-8222-222222222222")
	site1    = uuid.MustParse("bbbbbbbb-1111-4111-8111-111111111111")
	site2    = uuid.MustParse("bbbbbbbb-2222-4222-8222-222222222222")
)

func TestPermissionsForRoleAreSortedAndIsolated(t *testing.T) {
	perms := PermissionsForRole(RoleOperator)
	want := []string{PermCommandsRead, PermCommandsWrite, PermDevicesRead, PermEnrollmentsWrite, PermProjectsRead, PermSitesRead}
	if !reflect.DeepEqual(perms, want) {
		t.Errorf("PermissionsForRole(operator) = %v, want %v", perms, want)
	}
	if HasPermission(RoleOperator, PermUsersWrite) {
		t.Error("operator must not have users:write")
	}
	if HasPermission(RoleAuditor, PermDevicesWrite) {
		t.Error("auditor must not have devices:write")
	}
	if !HasPermission(RoleSuperadmin, PermClientsWrite) {
		t.Error("superadmin must have clients:write")
	}
}

func TestIsAdminRole(t *testing.T) {
	for _, role := range []string{RoleSuperadmin, RoleClientAdmin, RoleProjectAdmin, RoleSiteAdmin} {
		if !IsAdminRole(role) {
			t.Errorf("IsAdminRole(%s) = false, want true", role)
		}
	}
	for _, role := range []string{RoleOperator, RoleTechnician, RoleAuditor, "unknown"} {
		if IsAdminRole(role) {
			t.Errorf("IsAdminRole(%s) = true, want false", role)
		}
	}
}

func TestEffectivePermissionsUnionsOverlappingMemberships(t *testing.T) {
	access := Access{Memberships: []Membership{
		{Role: RoleOperator, ClientID: clientA, ProjectID: project1, SiteID: site1},
		{Role: RoleTechnician, ClientID: clientA, ProjectID: project1},
		{Role: RoleAuditor, ClientID: clientB},
	}}
	got := access.EffectivePermissions(clientA)
	want := []string{
		PermCommandsRead,
		PermCommandsWrite,
		PermDevicesRead,
		PermDevicesWrite,
		PermEnrollmentsWrite,
		PermProjectsRead,
		PermSitesRead,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EffectivePermissions(clientA) = %v, want %v", got, want)
	}
	if access.Can(clientA, PermUsersWrite) {
		t.Error("memberships in clientA must not grant users:write")
	}
	if access.Can(clientB, PermDevicesWrite) {
		t.Error("clientB auditor must not grant devices:write")
	}
	if !access.Can(clientB, PermAuditRead) {
		t.Error("clientB auditor must grant audit:read")
	}
	if access.Can(uuid.New(), PermDevicesRead) {
		t.Error("unknown client must have no permissions")
	}
}

func TestPlatformAdminPermissions(t *testing.T) {
	access := Access{PlatformAdmin: true}
	noClient := access.EffectivePermissions(uuid.Nil)
	want := []string{PermClientsRead, PermClientsWrite}
	if !reflect.DeepEqual(noClient, want) {
		t.Errorf("platform admin without client = %v, want %v", noClient, want)
	}
	withClient := access.EffectivePermissions(clientA)
	if !contains(withClient, PermDevicesWrite) || !contains(withClient, PermAuditRead) {
		t.Errorf("platform admin with client missing permissions: %v", withClient)
	}
	if access.DisplayRole(uuid.Nil) != RoleSuperadmin {
		t.Errorf("DisplayRole() = %q, want superadmin", access.DisplayRole(uuid.Nil))
	}
}

func TestDisplayRolePrecedence(t *testing.T) {
	access := Access{Memberships: []Membership{
		{Role: RoleAuditor, ClientID: clientA},
		{Role: RoleSiteAdmin, ClientID: clientA, ProjectID: project1, SiteID: site1},
		{Role: RoleOperator, ClientID: clientA, ProjectID: project1},
	}}
	if got := access.DisplayRole(clientA); got != RoleSiteAdmin {
		t.Errorf("DisplayRole() = %q, want %q", got, RoleSiteAdmin)
	}
	if got := access.DisplayRole(clientB); got != "" {
		t.Errorf("DisplayRole(clientB) = %q, want empty", got)
	}
}

func TestScopeForAllAndProject(t *testing.T) {
	access := Access{Memberships: []Membership{
		{Role: RoleProjectAdmin, ClientID: clientA, ProjectID: project1},
	}}
	scope := access.ScopeFor(clientA, PermProjectsRead)
	if scope.All {
		t.Fatal("project-scoped membership must not set All")
	}
	if !scope.AllowsProject(project1) {
		t.Error("should allow project1")
	}
	if scope.AllowsProject(project2) {
		t.Error("must not allow project2")
	}
	if !scope.AllowsSite(project1, uuid.Nil) {
		t.Error("project scope should allow project-level queries")
	}
	if !scope.AllowsSite(project1, site1) {
		t.Error("project scope should allow any site inside project1")
	}
	if scope.AllowsSite(project2, site2) {
		t.Error("project scope must not allow sites in project2")
	}
}

func TestScopeForSite(t *testing.T) {
	access := Access{Memberships: []Membership{
		{Role: RoleOperator, ClientID: clientA, ProjectID: project1, SiteID: site1},
	}}
	scope := access.ScopeFor(clientA, PermDevicesRead)
	if !scope.AllowsSite(project1, site1) {
		t.Error("should allow site1 in project1")
	}
	if scope.AllowsSite(project1, site2) {
		t.Error("must not allow site2")
	}
	if scope.AllowsSite(project2, site1) {
		t.Error("must not allow site1 under wrong project")
	}
	if !scope.AllowsProject(project1) {
		t.Error("project listing should include project of the site membership")
	}
	if scope.AllowsProject(project2) {
		t.Error("must not allow project2")
	}
	if !scope.AllowsDevice(project1, site1) {
		t.Error("site membership should allow devices on its site")
	}
	if scope.AllowsDevice(project1, uuid.Nil) {
		t.Error("site membership must not allow project-level devices")
	}
	if scope.AllowsDevice(project1, site2) {
		t.Error("site membership must not allow devices on another site")
	}
}

func TestScopeAllowsDeviceForProjectMembership(t *testing.T) {
	access := Access{Memberships: []Membership{
		{Role: RoleProjectAdmin, ClientID: clientA, ProjectID: project1},
	}}
	scope := access.ScopeFor(clientA, PermDevicesRead)
	if !scope.AllowsDevice(project1, site1) {
		t.Error("project membership should allow devices on any site of the project")
	}
	if !scope.AllowsDevice(project1, uuid.Nil) {
		t.Error("project membership should allow project-level devices")
	}
	if scope.AllowsDevice(project2, site2) {
		t.Error("project membership must not allow devices in another project")
	}
	if scope.AllowsDevice(uuid.Nil, uuid.Nil) {
		t.Error("project membership must not allow client-level devices")
	}
}

func TestScopeAll(t *testing.T) {
	access := Access{Memberships: []Membership{{Role: RoleClientAdmin, ClientID: clientA}}}
	scope := access.ScopeFor(clientA, PermDevicesRead)
	if !scope.All {
		t.Fatal("client-wide membership must set All")
	}
	if !scope.AllowsSite(project1, site1) || !scope.AllowsProject(project2) {
		t.Error("All scope must allow everything in the client")
	}
}

func TestScopeForMissingPermission(t *testing.T) {
	access := Access{Memberships: []Membership{{Role: RoleAuditor, ClientID: clientA}}}
	scope := access.ScopeFor(clientA, PermDevicesWrite)
	if scope.All || scope.AllowsProject(project1) || scope.AllowsSite(project1, site1) {
		t.Errorf("auditor must have empty scope for devices:write: %+v", scope)
	}
}

func TestIsKnownRole(t *testing.T) {
	if !IsKnownRole(RoleOperator) {
		t.Error("operator should be known")
	}
	if IsKnownRole("root") {
		t.Error("root must not be a known role")
	}
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
