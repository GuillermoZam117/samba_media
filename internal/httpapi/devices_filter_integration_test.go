//go:build integration

package httpapi_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/sambamedia/samba-media/internal/seed"
	"github.com/sambamedia/samba-media/pkg/openapiclient"
)

func TestIntegrationDeviceListFiltersPaginationAndValidation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	opA := env.loginPlain(t, "operator-a@samba.test", seed.DefaultPassword)
	opB := env.loginPlain(t, "operator-b@samba.test", seed.DefaultPassword)
	clientA := mustOpenAPIUUID(t, seed.ClientAID)

	enrolledID, _, _ := env.enrollDeviceWithCaps(t, opA, clientA, "filter-test-01", commandCaps(true))

	// Default list returns both devices plus pagination metadata.
	all, err := env.v1.ListDevicesWithResponse(ctx, nil, bearer(opA))
	if err != nil {
		t.Fatalf("ListDevices: %v", err)
	}
	requireStatus(t, "GET /devices", all.StatusCode(), http.StatusOK)
	if all.JSON200 == nil || len(all.JSON200.Devices) != 2 {
		t.Fatalf("devices = %s, want 2", all.GetBody())
	}
	if all.JSON200.Total == nil || *all.JSON200.Total != 2 || all.JSON200.Limit == nil || *all.JSON200.Limit != 100 || all.JSON200.Offset == nil || *all.JSON200.Offset != 0 {
		t.Fatalf("pagination metadata = %s", all.GetBody())
	}

	// limit=1&offset=1 returns the second device only.
	limit, offset := 1, 1
	page, err := env.v1.ListDevicesWithResponse(ctx, &openapiclient.ListDevicesParams{Limit: &limit, Offset: &offset}, bearer(opA))
	if err != nil {
		t.Fatalf("ListDevices page: %v", err)
	}
	requireStatus(t, "GET /devices paginated", page.StatusCode(), http.StatusOK)
	if page.JSON200 == nil || len(page.JSON200.Devices) != 1 || page.JSON200.Total == nil || *page.JSON200.Total != 2 {
		t.Fatalf("page = %s, want 1 of 2", page.GetBody())
	}
	if page.JSON200.Devices[0].Id != enrolledID && page.JSON200.Devices[0].Id.String() != seed.DeviceA1ID {
		t.Fatalf("page device = %s, want enrolled or seeded device", page.JSON200.Devices[0].Id)
	}

	// projectId filter narrows to the seeded device assigned to project A1.
	projectID := mustOpenAPIUUID(t, seed.ProjectA1ID)
	byProject, err := env.v1.ListDevicesWithResponse(ctx, &openapiclient.ListDevicesParams{ProjectId: &projectID}, bearer(opA))
	if err != nil {
		t.Fatalf("ListDevices project filter: %v", err)
	}
	requireStatus(t, "GET /devices?projectId", byProject.StatusCode(), http.StatusOK)
	if byProject.JSON200 == nil || len(byProject.JSON200.Devices) != 1 || byProject.JSON200.Devices[0].Id.String() != seed.DeviceA1ID {
		t.Fatalf("project filter = %s, want seeded device only", byProject.GetBody())
	}

	// status filter with no matches returns an empty array (not null).
	online := "online"
	byStatus, err := env.v1.ListDevicesWithResponse(ctx, &openapiclient.ListDevicesParams{Status: &online}, bearer(opA))
	if err != nil {
		t.Fatalf("ListDevices status filter: %v", err)
	}
	requireStatus(t, "GET /devices?status=online", byStatus.StatusCode(), http.StatusOK)
	if byStatus.JSON200 == nil || len(byStatus.JSON200.Devices) != 0 || byStatus.JSON200.Total == nil || *byStatus.JSON200.Total != 0 {
		t.Fatalf("status filter = %s, want empty", byStatus.GetBody())
	}

	// siteId filter also works and tenant B remains isolated.
	siteID := mustOpenAPIUUID(t, seed.SiteA1ID)
	bySite, err := env.v1.ListDevicesWithResponse(ctx, &openapiclient.ListDevicesParams{SiteId: &siteID}, bearer(opA))
	if err != nil {
		t.Fatalf("ListDevices site filter: %v", err)
	}
	requireStatus(t, "GET /devices?siteId", bySite.StatusCode(), http.StatusOK)
	if bySite.JSON200 == nil || len(bySite.JSON200.Devices) != 1 || bySite.JSON200.Devices[0].Id.String() != seed.DeviceA1ID {
		t.Fatalf("site filter = %s, want seeded device only", bySite.GetBody())
	}
	tenantB, err := env.v1.ListDevicesWithResponse(ctx, nil, bearer(opB))
	if err != nil {
		t.Fatalf("ListDevices tenant B: %v", err)
	}
	requireStatus(t, "GET /devices tenant B", tenantB.StatusCode(), http.StatusOK)
	if tenantB.JSON200 == nil || len(tenantB.JSON200.Devices) != 1 || tenantB.JSON200.Devices[0].Id.String() != seed.DeviceB1ID {
		t.Fatalf("tenant B devices = %s, want only seeded device B1", tenantB.GetBody())
	}

	// Invalid filters are rejected with 400 validation_error.
	badCases := []struct {
		name  string
		query string
	}{
		{"status", "status=bogus"},
		{"limit", "limit=0"},
		{"offset", "offset=-1"},
		{"projectId", "projectId=not-a-uuid"},
	}
	for _, tc := range badCases {
		// Use raw HTTP requests so the client-side contract validator does not
		// reject schema-invalid query values before they reach the server.
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, env.ts.URL+"/v1/devices?"+tc.query, nil)
		if err != nil {
			t.Fatalf("build bad %s request: %v", tc.name, err)
		}
		req.Header.Set("Authorization", "Bearer "+opA)
		resp, err := env.ts.Client().Do(req)
		if err != nil {
			t.Fatalf("ListDevices bad %s: %v", tc.name, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || decodeErrorCode(body) != "validation_error" {
			t.Errorf("GET /devices bad %s: status=%d body=%s, want 400 validation_error", tc.name, resp.StatusCode, body)
		}
	}
}
