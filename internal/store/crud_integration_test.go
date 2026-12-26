//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/internal/store"
	"github.com/sambamedia/samba-media/internal/tenant"
)

func TestStoreCRUDBasics(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	tcA := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserOperatorAID)}

	// Ping
	if err := env.st.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}

	// WithTx executes a trivial transaction.
	if err := env.st.WithTx(ctx, func(tx pgx.Tx) error { return nil }); err != nil {
		t.Fatalf("WithTx: %v", err)
	}

	// GetUserByID found + not found
	u, err := env.st.GetUserByID(ctx, mustUUID(t, seed.UserOperatorAID))
	if err != nil || u == nil || u.Email != "operator-a@samba.test" {
		t.Fatalf("GetUserByID(seed user) = %v, err=%v", u, err)
	}
	if _, err := env.st.GetUserByID(ctx, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetUserByID(unknown) error = %v, want ErrNotFound", err)
	}

	// GetUserMFA for a seeded admin (MFA enabled)
	_, enabled, _, err := env.st.GetUserMFA(ctx, mustUUID(t, seed.UserAdminAID))
	if err != nil || !enabled {
		t.Fatalf("GetUserMFA(admin) = enabled=%v err=%v", enabled, err)
	}

	// ListDevices for tenant A
	devices, err := env.st.ListDevices(ctx, tcA, auth.Scope{All: true})
	if err != nil || len(devices) == 0 {
		t.Fatalf("ListDevices = %v, err=%v", devices, err)
	}

	// CreateDevice
	projA1 := mustUUID(t, seed.ProjectA1ID)
	siteA1 := mustUUID(t, seed.SiteA1ID)
	d, err := env.st.CreateDevice(ctx, tcA, store.CreateDeviceInput{
		Name: "TestDevice-Crud", ProjectID: &projA1, SiteID: &siteA1, OS: "linux", Arch: "amd64",
	})
	if err != nil || d == nil || d.Status != "unassigned" {
		t.Fatalf("CreateDevice = %v, err=%v", d, err)
	}

	// GetClient found + not found
	c, err := env.st.GetClient(ctx, tcA, clientA)
	if err != nil || c == nil || c.Name == "" {
		t.Fatalf("GetClient(client A) = %v, err=%v", c, err)
	}
	if _, err := env.st.GetClient(ctx, tcA, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetClient(unknown) error = %v, want ErrNotFound", err)
	}

	// ListSites / GetSite
	sites, err := env.st.ListSites(ctx, tcA, auth.Scope{All: true})
	if err != nil || len(sites) < 1 {
		t.Fatalf("ListSites = %v, err=%v", sites, err)
	}
	s, err := env.st.GetSite(ctx, tcA, mustUUID(t, seed.SiteA1ID))
	if err != nil || s == nil || s.Name == "" {
		t.Fatalf("GetSite = %v, err=%v", s, err)
	}

	// CreateSite
	newSite, err := env.st.CreateSite(ctx, tcA, projA1, "TestSite-Crud")
	if err != nil || newSite == nil || newSite.Name != "TestSite-Crud" {
		t.Fatalf("CreateSite = %v, err=%v", newSite, err)
	}
}

func TestStoreCRUDClientUserMembership(t *testing.T) {
	env := newStoreEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clientA := mustUUID(t, seed.ClientAID)
	tcA := tenant.Context{ClientID: clientA, UserID: mustUUID(t, seed.UserOperatorAID)}

	// ListUsers (seeded operators are visible in tenant A scope)
	users, err := env.st.ListUsers(ctx, tcA, auth.Scope{All: true})
	if err != nil || len(users) == 0 {
		t.Fatalf("ListUsers = %v, err=%v", users, err)
	}

	// CreateClient requires a platform-admin context
	tcPlatform := tenant.Context{UserID: mustUUID(t, seed.UserAdminAID), PlatformAdmin: true}
	hash, err := auth.HashPassword("Password123!")
	if err != nil {
		t.Fatalf("auth.HashPassword: %v", err)
	}
	newClient, err := env.st.CreateClient(ctx, tcPlatform, "TestClient-Crud")
	if err != nil || newClient == nil || newClient.Name != "TestClient-Crud" {
		t.Fatalf("CreateClient = %v, err=%v", newClient, err)
	}
	got, err := env.st.GetClient(ctx, tcPlatform, newClient.ID)
	if err != nil || got == nil || got.Name != "TestClient-Crud" {
		t.Fatalf("GetClient(new client) = %v, err=%v", got, err)
	}

	// CreateUser
	newUser, err := env.st.CreateUser(ctx, tcA, store.CreateUserInput{
		Email: "crud2@x.test", DisplayName: "CRUD User 2", Password: "Password123!", Role: auth.RoleOperator,
	}, hash)
	if err != nil || newUser == nil || newUser.Email != "crud2@x.test" {
		t.Fatalf("CreateUser = %v, err=%v", newUser, err)
	}
	users2, err := env.st.ListUsers(ctx, tcA, auth.Scope{All: true})
	if err != nil || len(users2) < len(users)+1 {
		t.Fatalf("ListUsers after create = %v, err=%v", users2, err)
	}

	// CreateMembership
	m, err := env.st.CreateMembership(ctx, tcA, mustUUID(t, seed.UserTechAID), auth.RoleOperator, nil, nil)
	if err != nil || m == nil {
		t.Fatalf("CreateMembership = %v, err=%v", m, err)
	}
}
