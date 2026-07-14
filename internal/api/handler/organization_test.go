package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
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
	}, managementResult: &repository.PagedResult[repository.Organization]{
		Items:      []repository.Organization{*fleetA},
		Pagination: repository.NewPagination(repository.PageRequest{Page: 1, PageSize: 1}, 2),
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
	if repo.gotManagementFilter.Type != "fleet" || repo.gotManagementFilter.Sort != "name:asc" || repo.gotManagementFilter.Page.PageSize != 1 {
		t.Fatalf("unexpected repository filter: %#v", repo.gotManagementFilter)
	}
}

func TestOrganizationHandlerListSupportsPageSizeTen(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	org := organizationFixture(tenantID, uuid.New(), nil, "Fleet", "FLT-001", "fleet", "/fleet", time.Now().UTC())
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{
		TenantID: tenantID, HasTenantScope: true,
		OrganizationIDs: []uuid.UUID{org.ID}, Organizations: []*repository.Organization{org},
	}, managementResult: &repository.PagedResult[repository.Organization]{
		Items: []repository.Organization{*org}, Pagination: repository.NewPagination(repository.PageRequest{Page: 1, PageSize: 10}, 1),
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

func TestOrganizationHandlerCreate(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	parentID := uuid.New()
	repo := &fakeOrganizationScopeRepository{
		scope: &repository.AccountScope{TenantID: tenantID, HasTenantScope: true},
		details: map[uuid.UUID]*repository.OrganizationDetail{
			parentID: {Organization: repository.Organization{ID: parentID, TenantID: tenantID, Name: "Root", Status: "active"}},
		},
	}
	body := `{"parent_id":"` + parentID.String() + `","name":"  Pudong Operations  ","code":"PD-OPS","type":"department"}`
	rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPost, "/api/organizations", body)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.createdOrganization == nil || repo.createdOrganization.Name != "Pudong Operations" || repo.createdOrganization.ParentID == nil || *repo.createdOrganization.ParentID != parentID {
		t.Fatalf("unexpected created organization: %#v", repo.createdOrganization)
	}
	data := organizationResponseData(t, rec)
	if data["status"] != "active" || data["code"] != "PD-OPS" {
		t.Fatalf("unexpected create response: %#v", data)
	}
}

func TestOrganizationHandlerWriteRequiresTenantScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	parentID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{parentID}}}
	body := `{"parent_id":"` + parentID.String() + `","name":"Team","code":"TEAM-01","type":"department"}`
	rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPost, "/api/organizations", body)

	if rec.Code != http.StatusForbidden || responseErrorCode(t, rec) != "organization.tenant_scope_required" {
		t.Fatalf("expected tenant scope rejection, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.createdOrganization != nil {
		t.Fatal("repository create should not be called")
	}
}

func TestOrganizationHandlerCreateValidatesFieldsAndRejectsProtectedFields(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	parentID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}}
	tests := []struct {
		body string
		code string
	}{
		{`{"parent_id":"` + parentID.String() + `","name":" ","code":"TEAM-01","type":"department"}`, "organization.invalid_name"},
		{`{"parent_id":"` + parentID.String() + `","name":"Team","code":"bad code","type":"department"}`, "organization.invalid_code"},
		{`{"parent_id":"` + parentID.String() + `","name":"Team","code":"TEAM-01","type":"unknown"}`, "organization.invalid_type"},
		{`{"parent_id":"` + parentID.String() + `","name":"Team","code":"TEAM-01","type":"department","path":"/client"}`, "common.bad_request"},
	}
	for _, tt := range tests {
		rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPost, "/api/organizations", tt.body)
		if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != tt.code {
			t.Fatalf("body %s: expected %s, got %d: %s", tt.body, tt.code, rec.Code, rec.Body.String())
		}
	}
}

func TestOrganizationHandlerGetDetail(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	orgID := uuid.New()
	parentID := uuid.New()
	detail := &repository.OrganizationDetail{
		Organization: repository.Organization{ID: orgID, TenantID: tenantID, ParentID: &parentID, Name: "Operations", Code: "OPS", Type: "department", Status: "active", Path: "/root/OPS", Depth: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		ParentName:   "Root", DirectChildCount: 2, DescendantCount: 3, DirectAssetCount: 4, AccountScopeCount: 1,
	}
	repo := &fakeOrganizationScopeRepository{
		scope:   &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}},
		details: map[uuid.UUID]*repository.OrganizationDetail{orgID: detail},
	}
	rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodGet, "/api/organizations/"+orgID.String(), "")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	data := organizationResponseData(t, rec)
	if data["parent_name"] != "Root" || data["descendant_count"] != float64(3) || data["direct_asset_count"] != float64(4) {
		t.Fatalf("unexpected detail response: %#v", data)
	}
}

func TestOrganizationHandlerUpdateAndArchive(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	orgID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}}

	updateBody := `{"name":"Updated Operations","type":"department","status":"inactive"}`
	rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPut, "/api/organizations/"+orgID.String(), updateBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.updatedOrganization == nil || repo.updatedOrganization.Status != "inactive" || repo.updatedOrganization.Name != "Updated Operations" {
		t.Fatalf("unexpected update: %#v", repo.updatedOrganization)
	}

	rec = serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodDelete, "/api/organizations/"+orgID.String(), "")
	if rec.Code != http.StatusNoContent || repo.archivedOrganization != orgID {
		t.Fatalf("expected archived organization, status=%d id=%s body=%s", rec.Code, repo.archivedOrganization, rec.Body.String())
	}
}

func TestOrganizationHandlerUpdateRejectsInvalidStatusAndProtectedFields(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	orgID := uuid.New()
	repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}}

	rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPut, "/api/organizations/"+orgID.String(), `{"name":"Team","type":"fleet","status":"archived"}`)
	if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != "organization.invalid_status" {
		t.Fatalf("expected invalid status, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPut, "/api/organizations/"+orgID.String(), `{"name":"Team","type":"fleet","status":"active","code":"NEW"}`)
	if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != "common.bad_request" {
		t.Fatalf("expected protected field rejection, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOrganizationHandlerMapsLifecycleErrors(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	orgID := uuid.New()
	tests := []struct {
		err  error
		code string
	}{
		{repository.ErrNotFound, "organization.not_found"},
		{repository.ErrOrganizationRootProtected, "organization.root_protected"},
		{repository.ErrOrganizationParentInactive, "organization.parent_inactive"},
		{repository.ErrOrganizationHasActiveChildren, "organization.has_active_children"},
		{repository.ErrOrganizationInUse, "organization.in_use"},
		{repository.ErrOrganizationArchived, "organization.archived"},
	}
	for _, tt := range tests {
		repo := &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, updateOrganizationErr: tt.err}
		rec := serveOrganizationRequest(t, repo, tenantID, accountID, http.MethodPut, "/api/organizations/"+orgID.String(), `{"name":"Team","type":"fleet","status":"active"}`)
		wantStatus := http.StatusConflict
		if tt.err == repository.ErrNotFound {
			wantStatus = http.StatusNotFound
		}
		if rec.Code != wantStatus || responseErrorCode(t, rec) != tt.code {
			t.Fatalf("error %v: expected %d %s, got %d: %s", tt.err, wantStatus, tt.code, rec.Code, rec.Body.String())
		}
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

func serveOrganizationRequest(t *testing.T, repo *fakeOrganizationScopeRepository, tenantID, accountID uuid.UUID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "organization-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewOrganizationHandler(&repository.Repositories{Orgs: repo}, nil)
	router := chi.NewRouter()
	router.Use(apimiddleware.RequestID)
	router.Use(auth.AuthMiddleware(jwtSvc))
	router.Get("/api/organizations", h.List)
	router.Post("/api/organizations", h.Create)
	router.Route("/api/organizations/{id}", func(r chi.Router) {
		r.Get("/", h.Get)
		r.Put("/", h.Update)
		r.Delete("/", h.Delete)
	})
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func organizationResponseData(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	return body["data"].(map[string]any)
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
