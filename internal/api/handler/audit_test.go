package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestAuditHandlerListParsesFilters(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	actorID := uuid.New()
	resourceID := uuid.New()
	repo := &fakeAuditRepository{listResult: &repository.PagedResult[*repository.AuditLog]{
		Items: []*repository.AuditLog{newTestAuditLog(tenantID, actorID, resourceID)},
		Pagination: repository.Pagination{
			Page: 2, PageSize: 10, Total: 1, TotalPages: 1,
		},
	}}
	path := "/api/audit-logs?page=2&page_size=10&actor_account_id=" + actorID.String() + "&action=assignment.created&resource_type=driver_asset_assignment&resource_id=" + resourceID.String() + "&from=2026-07-15T00:00:00Z&to=2026-07-16T00:00:00Z&keyword=admin&sort=action:asc"
	rec := serveAuditRequest(t, repo, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, path)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.gotListFilter.Page.Page != 2 || repo.gotListFilter.Page.PageSize != 10 {
		t.Fatalf("unexpected page: %#v", repo.gotListFilter.Page)
	}
	if repo.gotListFilter.ActorAccountID == nil || *repo.gotListFilter.ActorAccountID != actorID {
		t.Fatalf("actor filter not parsed: %#v", repo.gotListFilter.ActorAccountID)
	}
	if repo.gotListFilter.ResourceID == nil || *repo.gotListFilter.ResourceID != resourceID {
		t.Fatalf("resource filter not parsed: %#v", repo.gotListFilter.ResourceID)
	}
	if repo.gotListFilter.Action != "assignment.created" || repo.gotListFilter.ResourceType != "driver_asset_assignment" || repo.gotListFilter.Keyword != "admin" || repo.gotListFilter.Sort != "action:asc" {
		t.Fatalf("unexpected filter: %#v", repo.gotListFilter)
	}
	if repo.gotListFilter.From == nil || repo.gotListFilter.To == nil {
		t.Fatalf("expected time window")
	}
}

func TestAuditHandlerRejectsInvalidFilters(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	tests := []struct {
		path string
		code string
	}{
		{path: "/api/audit-logs?actor_account_id=bad", code: "list.invalid_filter"},
		{path: "/api/audit-logs?resource_id=bad", code: "list.invalid_filter"},
		{path: "/api/audit-logs?sort=raw_sql:desc", code: "list.invalid_sort"},
		{path: "/api/audit-logs?from=2026-07-15T00:00:00Z", code: "audit.invalid_time"},
		{path: "/api/audit-logs?from=2026-07-16T00:00:00Z&to=2026-07-15T00:00:00Z", code: "audit.invalid_time"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := serveAuditRequest(t, &fakeAuditRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, tt.path)
			if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != tt.code {
				t.Fatalf("expected 400/%s, got %d/%s: %s", tt.code, rec.Code, responseErrorCode(t, rec), rec.Body.String())
			}
		})
	}
}

func TestAuditHandlerRequiresTenantScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	rec := serveAuditRequest(t, &fakeAuditRepository{}, &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}, tenantID, accountID, http.MethodGet, "/api/audit-logs")

	if rec.Code != http.StatusForbidden || responseErrorCode(t, rec) != "scope.tenant_required" {
		t.Fatalf("expected tenant scope error, got %d/%s", rec.Code, responseErrorCode(t, rec))
	}
}

func TestAuditHandlerGetMapsNotFound(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	auditID := uuid.New()
	rec := serveAuditRequest(t, &fakeAuditRepository{getErr: repository.ErrNotFound}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/audit-logs/"+auditID.String())

	if rec.Code != http.StatusNotFound || responseErrorCode(t, rec) != "audit.not_found" {
		t.Fatalf("expected audit not found, got %d/%s", rec.Code, responseErrorCode(t, rec))
	}
}

func serveAuditRequest(t *testing.T, audits repository.AuditRepository, scope *repository.AccountScope, tenantID, accountID uuid.UUID, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("audit-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "audit-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewAuditHandler(&repository.Repositories{Audits: audits, Orgs: &fakeOrganizationScopeRepository{scope: scope}})
	router := chi.NewRouter()
	router.Use(apimiddleware.RequestID)
	router.Use(auth.AuthMiddleware(jwtSvc))
	router.Get("/api/audit-logs", h.List)
	router.Get("/api/audit-logs/{id}", h.Get)
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func newTestAuditLog(tenantID, actorID, resourceID uuid.UUID) *repository.AuditLog {
	return &repository.AuditLog{
		ID:               uuid.New(),
		TenantID:         tenantID,
		ActorAccountID:   &actorID,
		ActorUsername:    "admin",
		ActorDisplayName: "Admin",
		Action:           "assignment.created",
		ResourceType:     "driver_asset_assignment",
		ResourceID:       &resourceID,
		OccurredAt:       time.Date(2026, 7, 15, 8, 0, 0, 0, time.UTC),
		Metadata:         []byte(`{}`),
	}
}

type fakeAuditRepository struct {
	listResult    *repository.PagedResult[*repository.AuditLog]
	listErr       error
	getResult     *repository.AuditLog
	getErr        error
	gotListFilter repository.AuditLogListFilter
	writes        []fakeAuditWrite
}

type fakeAuditWrite struct {
	tenantID     uuid.UUID
	actorID      uuid.UUID
	action       string
	resourceType string
	resourceID   uuid.UUID
	before       map[string]any
	after        map[string]any
	metadata     map[string]any
}

func (r *fakeAuditRepository) List(_ context.Context, tenantID uuid.UUID, filter repository.AuditLogListFilter) (*repository.PagedResult[*repository.AuditLog], error) {
	r.gotListFilter = filter
	if r.listErr != nil {
		return nil, r.listErr
	}
	if r.listResult != nil {
		return r.listResult, nil
	}
	return &repository.PagedResult[*repository.AuditLog]{Items: []*repository.AuditLog{}, Pagination: repository.NewPagination(filter.Page, 0)}, nil
}

func (r *fakeAuditRepository) GetByID(_ context.Context, tenantID uuid.UUID, id uuid.UUID) (*repository.AuditLog, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if r.getResult != nil {
		return r.getResult, nil
	}
	return newTestAuditLog(tenantID, uuid.New(), uuid.New()), nil
}

func (r *fakeAuditRepository) Write(_ context.Context, tenantID, actorID uuid.UUID, action, resourceType string, resourceID uuid.UUID, before, after, metadata map[string]any) error {
	r.writes = append(r.writes, fakeAuditWrite{
		tenantID: tenantID, actorID: actorID, action: action, resourceType: resourceType, resourceID: resourceID,
		before: before, after: after, metadata: metadata,
	})
	return nil
}
