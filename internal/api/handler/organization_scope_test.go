package handler

import (
	"context"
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

func TestOrganizationScopeHandlerReturnsScopeSummary(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	rootID := uuid.New()
	now := time.Now().UTC()
	repo := &fakeOrganizationScopeRepository{
		scope: &repository.AccountScope{
			TenantID:       tenantID,
			HasTenantScope: true,
			DirectScopes: []repository.DirectScope{
				{ScopeType: "tenant", ScopeID: &tenantID},
			},
			RootOrganizationIDs:      []uuid.UUID{rootID},
			OrganizationIDs:          []uuid.UUID{rootID},
			AllowUnassignedResources: true,
			AllowUnknownDevices:      true,
			Organizations: []*repository.Organization{
				{
					ID:        rootID,
					TenantID:  tenantID,
					Name:      "Default Tenant",
					Code:      "root",
					Type:      "company",
					Status:    "active",
					Path:      "/root",
					Depth:     0,
					CreatedAt: now,
					UpdatedAt: now,
				},
			},
		},
	}

	rec := serveOrganizationScope(t, repo, tenantID, accountID)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["tenant_id"] != tenantID.String() {
		t.Fatalf("expected tenant_id %s, got %#v", tenantID, data["tenant_id"])
	}
	if data["has_tenant_scope"] != true {
		t.Fatalf("expected has_tenant_scope true, got %#v", data["has_tenant_scope"])
	}
	if data["allow_unassigned_resources"] != true {
		t.Fatalf("expected allow_unassigned_resources true, got %#v", data["allow_unassigned_resources"])
	}
	if data["allow_unknown_devices"] != true {
		t.Fatalf("expected allow_unknown_devices true, got %#v", data["allow_unknown_devices"])
	}
	if len(data["direct_scopes"].([]any)) != 1 {
		t.Fatalf("expected direct scope, got %#v", data["direct_scopes"])
	}
	if len(data["root_organization_ids"].([]any)) != 1 {
		t.Fatalf("expected root organization id, got %#v", data["root_organization_ids"])
	}
	if len(data["organization_ids"].([]any)) != 1 {
		t.Fatalf("expected organization id, got %#v", data["organization_ids"])
	}
	if len(data["organizations"].([]any)) != 1 {
		t.Fatalf("expected organization, got %#v", data["organizations"])
	}
	if body["request_id"] == "" {
		t.Fatalf("expected request_id, got %#v", body)
	}
	if repo.gotTenantID != tenantID || repo.gotAccountID != accountID {
		t.Fatalf("resolver called with tenant/account %s/%s", repo.gotTenantID, repo.gotAccountID)
	}
}

func TestOrganizationScopeHandlerReturnsEmptyScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeOrganizationScopeRepository{
		scope: &repository.AccountScope{
			TenantID:            tenantID,
			DirectScopes:        []repository.DirectScope{},
			RootOrganizationIDs: []uuid.UUID{},
			OrganizationIDs:     []uuid.UUID{},
			Organizations:       []*repository.Organization{},
		},
	}

	rec := serveOrganizationScope(t, repo, tenantID, accountID)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["has_tenant_scope"] != false {
		t.Fatalf("expected has_tenant_scope false, got %#v", data["has_tenant_scope"])
	}
	if data["allow_unassigned_resources"] != false {
		t.Fatalf("expected allow_unassigned_resources false, got %#v", data["allow_unassigned_resources"])
	}
	if data["allow_unknown_devices"] != false {
		t.Fatalf("expected allow_unknown_devices false, got %#v", data["allow_unknown_devices"])
	}
	if len(data["direct_scopes"].([]any)) != 0 || len(data["organizations"].([]any)) != 0 {
		t.Fatalf("expected empty scope, got %#v", data)
	}
}

func TestOrganizationScopeHandlerUsesEnvelope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeOrganizationScopeRepository{
		scope: &repository.AccountScope{
			TenantID:            tenantID,
			DirectScopes:        []repository.DirectScope{},
			RootOrganizationIDs: []uuid.UUID{},
			OrganizationIDs:     []uuid.UUID{},
			Organizations:       []*repository.Organization{},
		},
	}

	rec := serveOrganizationScope(t, repo, tenantID, accountID)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if _, ok := body["data"]; !ok {
		t.Fatalf("expected data envelope, got %#v", body)
	}
	if _, ok := body["request_id"]; !ok {
		t.Fatalf("expected request_id envelope, got %#v", body)
	}
}

func serveOrganizationScope(t *testing.T, repo *fakeOrganizationScopeRepository, tenantID uuid.UUID, accountID uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "scope-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewOrganizationScopeHandler(&repository.Repositories{Orgs: repo}, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/organization-scope", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "test-request-id")
	rec := httptest.NewRecorder()

	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(http.HandlerFunc(h.Get)))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeOrganizationScopeRepository struct {
	scope                  *repository.AccountScope
	gotTenantID            uuid.UUID
	gotAccountID           uuid.UUID
	managementResult       *repository.PagedResult[repository.Organization]
	managementErr          error
	gotManagementFilter    repository.OrganizationListFilter
	details                map[uuid.UUID]*repository.OrganizationDetail
	detailErr              error
	createdOrganization    *repository.Organization
	createOrganizationErr  error
	updatedOrganization    *repository.Organization
	updateOrganizationErr  error
	archivedOrganization   uuid.UUID
	archiveOrganizationErr error
}

func (r *fakeOrganizationScopeRepository) List(ctx context.Context, tenantID uuid.UUID, orgType *string) ([]*repository.Organization, error) {
	return nil, nil
}

func (r *fakeOrganizationScopeRepository) ListAll(ctx context.Context, tenantID uuid.UUID) ([]*repository.Organization, error) {
	return nil, nil
}

func (r *fakeOrganizationScopeRepository) ListByPathPrefix(ctx context.Context, tenantID uuid.UUID, pathPrefix string) ([]*repository.Organization, error) {
	return nil, nil
}

func (r *fakeOrganizationScopeRepository) ListFleets(ctx context.Context, tenantID uuid.UUID) ([]*repository.Organization, error) {
	return nil, nil
}

func (r *fakeOrganizationScopeRepository) GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*repository.Organization, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeOrganizationScopeRepository) ResolveAccountScope(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID) (*repository.AccountScope, error) {
	r.gotTenantID = tenantID
	r.gotAccountID = accountID
	return r.scope, nil
}

func (r *fakeOrganizationScopeRepository) CreateFleet(ctx context.Context, org *repository.Organization) error {
	return nil
}

func (r *fakeOrganizationScopeRepository) UpdateFleet(ctx context.Context, org *repository.Organization) error {
	return nil
}

func (r *fakeOrganizationScopeRepository) DeleteFleet(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error {
	return nil
}

func (r *fakeOrganizationScopeRepository) ListManagement(ctx context.Context, tenantID uuid.UUID, filter repository.OrganizationListFilter, scope *repository.AccountScope) (*repository.PagedResult[repository.Organization], error) {
	r.gotManagementFilter = filter
	if r.managementErr != nil {
		return nil, r.managementErr
	}
	if r.managementResult != nil {
		return r.managementResult, nil
	}
	return &repository.PagedResult[repository.Organization]{
		Items:      []repository.Organization{},
		Pagination: repository.NewPagination(filter.Page, 0),
	}, nil
}

func (r *fakeOrganizationScopeRepository) GetDetail(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *repository.AccountScope) (*repository.OrganizationDetail, error) {
	if r.detailErr != nil {
		return nil, r.detailErr
	}
	if detail := r.details[id]; detail != nil {
		return detail, nil
	}
	return nil, repository.ErrNotFound
}

func (r *fakeOrganizationScopeRepository) CreateOrganization(ctx context.Context, org *repository.Organization) error {
	r.createdOrganization = org
	if r.createOrganizationErr != nil {
		return r.createOrganizationErr
	}
	org.ID = uuid.New()
	org.Status = "active"
	org.Path = "/root/" + org.Code
	org.Depth = 1
	org.CreatedAt = time.Now().UTC()
	org.UpdatedAt = org.CreatedAt
	return nil
}

func (r *fakeOrganizationScopeRepository) UpdateOrganization(ctx context.Context, org *repository.Organization) error {
	r.updatedOrganization = org
	if r.updateOrganizationErr != nil {
		return r.updateOrganizationErr
	}
	org.Code = "existing-code"
	org.Path = "/root/existing-code"
	org.Depth = 1
	org.CreatedAt = time.Now().UTC().Add(-time.Hour)
	org.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *fakeOrganizationScopeRepository) ArchiveOrganization(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error {
	r.archivedOrganization = id
	return r.archiveOrganizationErr
}
