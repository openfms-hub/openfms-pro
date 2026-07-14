package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestOrganizationHandlerListFiltersFleetsAndPaginates(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	rootID := uuid.New()
	now := time.Now().UTC()
	fleetA := organizationFixture(tenantID, uuid.New(), &rootID, "Fleet A", "FLT-A", "fleet", "/root/fleet-a", now.Add(-time.Minute))
	fleetB := organizationFixture(tenantID, uuid.New(), &rootID, "Fleet B", "FLT-B", "fleet", "/root/fleet-b", now)
	department := organizationFixture(tenantID, uuid.New(), &rootID, "Operations", "DEP-OPS", "department", "/root/operations", now)
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{
		TenantID: tenantID, HasTenantScope: true,
		OrganizationIDs: []uuid.UUID{fleetA.ID, fleetB.ID, department.ID},
		Organizations:   []*repository.Organization{fleetA, fleetB, department},
	}}

	rec := serveOrganizationList(t, repo, tenantID, accountID, "/api/organizations?type=fleet&page=1&page_size=1&sort=name:asc")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	data := organizationListData(t, rec)
	items := data["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["code"] != "FLT-A" {
		t.Fatalf("expected first fleet page, got %#v", items)
	}
	pagination := data["pagination"].(map[string]any)
	if pagination["page_size"] != float64(1) || pagination["total"] != float64(2) || pagination["total_pages"] != float64(2) {
		t.Fatalf("unexpected pagination: %#v", pagination)
	}
}

func TestOrganizationHandlerListSupportsPageSizeTen(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	org := organizationFixture(tenantID, uuid.New(), nil, "Fleet", "FLT-001", "fleet", "/fleet", time.Now().UTC())
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{
		TenantID: tenantID, HasTenantScope: true,
		OrganizationIDs: []uuid.UUID{org.ID}, Organizations: []*repository.Organization{org},
	}}

	rec := serveOrganizationList(t, repo, tenantID, accountID, "/api/organizations?type=fleet&page_size=10")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	pagination := organizationListData(t, rec)["pagination"].(map[string]any)
	if pagination["page_size"] != float64(10) {
		t.Fatalf("expected page_size 10, got %#v", pagination)
	}
}

func TestOrganizationHandlerListRejectsOutOfScopeFilter(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	visibleID := uuid.New()
	hiddenID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{
		TenantID:        tenantID,
		OrganizationIDs: []uuid.UUID{visibleID},
		Organizations: []*repository.Organization{
			organizationFixture(tenantID, visibleID, nil, "Visible", "ORG-001", "company", "/visible", time.Now().UTC()),
		},
	}}

	rec := serveOrganizationList(t, repo, tenantID, accountID, "/api/organizations?organization_id="+hiddenID.String())
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body["error"].(map[string]any)["code"] != "scope.out_of_scope" {
		t.Fatalf("expected scope.out_of_scope, got %#v", body)
	}
}

func TestOrganizationHandlerTenantScopeRejectsUnknownOrganizationFilter(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	visibleID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{
		TenantID: tenantID, HasTenantScope: true,
		OrganizationIDs: []uuid.UUID{visibleID},
		Organizations: []*repository.Organization{
			organizationFixture(tenantID, visibleID, nil, "Visible", "ORG-001", "company", "/visible", time.Now().UTC()),
		},
	}}

	rec := serveOrganizationList(t, repo, tenantID, accountID, "/api/organizations?parent_id="+uuid.NewString())
	if rec.Code != http.StatusForbidden || responseErrorCode(t, rec) != "scope.out_of_scope" {
		t.Fatalf("expected tenant boundary rejection, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOrganizationHandlerListRejectsInvalidFiltersAndSort(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID}}

	for _, path := range []string{
		"/api/organizations?type=unknown",
		"/api/organizations?status=unknown",
		"/api/organizations?parent_id=bad-id",
		"/api/organizations?ancestor_id=bad-id",
	} {
		rec := serveOrganizationList(t, repo, tenantID, accountID, path)
		if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != "list.invalid_filter" {
			t.Fatalf("expected invalid filter for %s, got %d: %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := serveOrganizationList(t, repo, tenantID, accountID, "/api/organizations?sort=unsupported")
	if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != "list.invalid_sort" {
		t.Fatalf("expected invalid sort, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOrganizationHandlerListReturnsEmptyPageWithoutOrganizationScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{
		TenantID: tenantID, OrganizationIDs: []uuid.UUID{}, Organizations: []*repository.Organization{},
	}}

	rec := serveOrganizationList(t, repo, tenantID, accountID, "/api/organizations?page_size=10")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	data := organizationListData(t, rec)
	if len(data["items"].([]any)) != 0 || data["pagination"].(map[string]any)["total"] != float64(0) {
		t.Fatalf("expected empty page, got %#v", data)
	}
}

func organizationFixture(tenantID, id uuid.UUID, parentID *uuid.UUID, name, code, orgType, path string, updatedAt time.Time) *repository.Organization {
	return &repository.Organization{
		ID: id, TenantID: tenantID, ParentID: parentID, Name: name, Code: code,
		Type: orgType, Status: "active", Path: path, CreatedAt: updatedAt.Add(-time.Hour), UpdatedAt: updatedAt,
	}
}

func serveOrganizationList(t *testing.T, repo *fakeOrganizationScopeRepository, tenantID, accountID uuid.UUID, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "organization-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewOrganizationHandler(&repository.Repositories{Orgs: repo}, nil)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(http.HandlerFunc(h.List)))
	handler.ServeHTTP(rec, req)
	return rec
}

func organizationListData(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	return body["data"].(map[string]any)
}

func responseErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	return body["error"].(map[string]any)["code"].(string)
}
