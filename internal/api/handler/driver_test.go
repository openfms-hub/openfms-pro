package handler

import (
	"context"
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

func TestDriverHandlerListUsesScopeFiltersAndDateOnlyResponse(t *testing.T) {
	tenantID, accountID, orgID, driverID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	expiry := time.Date(2030, time.December, 31, 0, 0, 0, 0, time.UTC)
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}}
	repo := &fakeDriverRepository{listResult: &repository.PagedResult[*repository.Driver]{
		Items:      []*repository.Driver{{ID: driverID, TenantID: tenantID, OrgID: &orgID, Name: "Driver", DriverStatus: "active", PersonStatus: "active", LicenseExpiry: &expiry, LicenseStatus: "valid"}},
		Pagination: repository.Pagination{Page: 2, PageSize: 10, Total: 11, TotalPages: 2},
	}}
	rec := serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/drivers?page=2&page_size=10&keyword=drv&organization_id="+orgID.String()+"&status=active&license_status=valid&sort=license_expiry:asc", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.gotListScope != scope || repo.gotListFilter.Page.Page != 2 || repo.gotListFilter.Page.PageSize != 10 || repo.gotListFilter.Keyword != "drv" || repo.gotListFilter.OrganizationID == nil || *repo.gotListFilter.OrganizationID != orgID || repo.gotListFilter.LicenseStatus != "valid" {
		t.Fatalf("unexpected list call: filter=%#v scope=%#v", repo.gotListFilter, repo.gotListScope)
	}
	data := driverResponseData(t, rec)
	items := data["items"].([]any)
	if got := items[0].(map[string]any)["license_expiry"]; got != "2030-12-31" {
		t.Fatalf("expected date-only expiry, got %#v", got)
	}
}

func TestDriverHandlerListUsesExactDriverFilter(t *testing.T) {
	tenantID, accountID, driverID := uuid.New(), uuid.New(), uuid.New()
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	repo := &fakeDriverRepository{}
	rec := serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/drivers?driver_id="+driverID.String(), "")
	if rec.Code != http.StatusOK || repo.gotListFilter.DriverID == nil || *repo.gotListFilter.DriverID != driverID {
		t.Fatalf("expected exact driver filter, code=%d filter=%#v", rec.Code, repo.gotListFilter)
	}
	rec = serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/drivers?driver_id=bad", "")
	if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != "list.invalid_filter" {
		t.Fatalf("expected invalid driver filter response, got %d/%s", rec.Code, responseErrorCode(t, rec))
	}
}

func TestDriverHandlerCreateValidatesContractAndMapsScopeError(t *testing.T) {
	tenantID, accountID, orgID := uuid.New(), uuid.New(), uuid.New()
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}}
	tests := []struct {
		name     string
		body     string
		repoErr  error
		wantCode int
		wantErr  string
	}{
		{name: "unknown immutable field", body: `{"name":"Driver","employee_no":"D-1","driver_status":"inactive"}`, wantCode: http.StatusBadRequest, wantErr: "common.bad_request"},
		{name: "invalid name", body: `{"name":" "}`, wantCode: http.StatusBadRequest, wantErr: "driver.invalid_name"},
		{name: "invalid email", body: `{"name":"Driver","email":"not-an-email"}`, wantCode: http.StatusBadRequest, wantErr: "driver.invalid_email"},
		{name: "invalid expiry", body: `{"name":"Driver","license_expiry":"31/12/2030"}`, wantCode: http.StatusBadRequest, wantErr: "driver.invalid_license_expiry"},
		{name: "out of scope", body: `{"name":"Driver","org_id":"` + orgID.String() + `"}`, repoErr: repository.ErrDriverOutOfScope, wantCode: http.StatusForbidden, wantErr: "scope.out_of_scope"},
		{name: "employee conflict", body: `{"name":"Driver","employee_no":"D-1"}`, repoErr: repository.ErrDriverEmployeeNoConflict, wantCode: http.StatusConflict, wantErr: "driver.employee_no_conflict"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeDriverRepository{createErr: tt.repoErr}
			rec := serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/drivers", tt.body)
			if rec.Code != tt.wantCode || responseErrorCode(t, rec) != tt.wantErr {
				t.Fatalf("expected %d/%s, got %d/%s: %s", tt.wantCode, tt.wantErr, rec.Code, responseErrorCode(t, rec), rec.Body.String())
			}
		})
	}
}

func TestDriverHandlerCreateAndLifecycle(t *testing.T) {
	tenantID, accountID, orgID, driverID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	repo := &fakeDriverRepository{created: &repository.Driver{ID: driverID, TenantID: tenantID, OrgID: &orgID, Name: "Driver", PersonStatus: "active", DriverStatus: "active", LicenseStatus: "missing"}}
	rec := serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/drivers", `{"org_id":"`+orgID.String()+`","name":" Driver ","email":"DRIVER@example.com","employee_no":"D-1","license_expiry":"2030-12-31"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.gotCreate.OrgID == nil || *repo.gotCreate.OrgID != orgID || repo.gotCreate.LicenseExpiry == nil || repo.gotCreate.LicenseExpiry.Format("2006-01-02") != "2030-12-31" || repo.gotCreateScope != scope {
		t.Fatalf("unexpected create call: %#v", repo.gotCreate)
	}

	repo.lifecycleErr = repository.ErrInvalidDriverStatus
	rec = serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/drivers/"+driverID.String()+"/suspend", "")
	if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != "driver.invalid_status" {
		t.Fatalf("unexpected lifecycle response: %d %s", rec.Code, rec.Body.String())
	}
	repo.lifecycleErr = nil
	rec = serveDriverRequest(t, repo, scope, tenantID, accountID, http.MethodDelete, "/api/drivers/"+driverID.String(), "")
	if rec.Code != http.StatusNoContent || repo.lifecycleCalls != 2 {
		t.Fatalf("expected successful disable after suspend call, code=%d calls=%d", rec.Code, repo.lifecycleCalls)
	}
}

func serveDriverRequest(t *testing.T, drivers repository.DriverRepository, scope *repository.AccountScope, tenantID, accountID uuid.UUID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "driver-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewDriverHandler(&repository.Repositories{Drivers: drivers, Orgs: &fakeOrganizationScopeRepository{scope: scope}})
	router := chi.NewRouter()
	router.Use(apimiddleware.RequestID)
	router.Use(auth.AuthMiddleware(jwtSvc))
	router.Get("/api/drivers", h.List)
	router.Post("/api/drivers", h.Create)
	router.Route("/api/drivers/{id}", func(r chi.Router) {
		r.Get("/", h.Get)
		r.Put("/", h.Update)
		r.Delete("/", h.Disable)
		r.Post("/enable", h.Enable)
		r.Post("/suspend", h.Suspend)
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

func driverResponseData(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	return body["data"].(map[string]any)
}

type fakeDriverRepository struct {
	listResult     *repository.PagedResult[*repository.Driver]
	created        *repository.Driver
	createErr      error
	updateErr      error
	lifecycleErr   error
	gotListFilter  repository.DriverListFilter
	gotListScope   *repository.AccountScope
	gotCreate      repository.DriverCreate
	gotCreateScope *repository.AccountScope
	lifecycleCalls int
}

func (r *fakeDriverRepository) ListManagement(_ context.Context, _ uuid.UUID, filter repository.DriverListFilter, scope *repository.AccountScope) (*repository.PagedResult[*repository.Driver], error) {
	r.gotListFilter, r.gotListScope = filter, scope
	if r.listResult == nil {
		return &repository.PagedResult[*repository.Driver]{Items: []*repository.Driver{}, Pagination: repository.NewPagination(filter.Page, 0)}, nil
	}
	return r.listResult, nil
}

func (r *fakeDriverRepository) GetDetail(_ context.Context, tenantID, driverID uuid.UUID, _ *repository.AccountScope) (*repository.Driver, error) {
	if r.created != nil {
		return r.created, nil
	}
	return &repository.Driver{ID: driverID, TenantID: tenantID, Name: "Driver", PersonStatus: "active", DriverStatus: "active", LicenseStatus: "missing"}, nil
}

func (r *fakeDriverRepository) Create(_ context.Context, tenantID, _ uuid.UUID, input repository.DriverCreate, scope *repository.AccountScope) (*repository.Driver, error) {
	r.gotCreate, r.gotCreateScope = input, scope
	if r.createErr != nil {
		return nil, r.createErr
	}
	if r.created != nil {
		return r.created, nil
	}
	return &repository.Driver{ID: uuid.New(), TenantID: tenantID, Name: input.Name, PersonStatus: "active", DriverStatus: "active", LicenseStatus: "missing"}, nil
}

func (r *fakeDriverRepository) Update(_ context.Context, _, _, _ uuid.UUID, _ repository.DriverUpdate, _ *repository.AccountScope) (*repository.Driver, error) {
	if r.updateErr != nil {
		return nil, r.updateErr
	}
	return r.created, nil
}

func (r *fakeDriverRepository) Disable(ctx context.Context, tenantID, actorID, driverID uuid.UUID, scope *repository.AccountScope) error {
	return r.lifecycle(ctx, tenantID, actorID, driverID, scope)
}

func (r *fakeDriverRepository) Enable(ctx context.Context, tenantID, actorID, driverID uuid.UUID, scope *repository.AccountScope) error {
	return r.lifecycle(ctx, tenantID, actorID, driverID, scope)
}

func (r *fakeDriverRepository) Suspend(ctx context.Context, tenantID, actorID, driverID uuid.UUID, scope *repository.AccountScope) error {
	return r.lifecycle(ctx, tenantID, actorID, driverID, scope)
}

func (r *fakeDriverRepository) lifecycle(_ context.Context, _, _, _ uuid.UUID, _ *repository.AccountScope) error {
	r.lifecycleCalls++
	return r.lifecycleErr
}

var _ repository.DriverRepository = (*fakeDriverRepository)(nil)
