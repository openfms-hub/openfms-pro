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

func TestDriverAssignmentHandlerListUsesFiltersAndKeepsNullEndTime(t *testing.T) {
	tenantID, accountID, orgID := uuid.New(), uuid.New(), uuid.New()
	driverID, assetID, assignmentID := uuid.New(), uuid.New(), uuid.New()
	from := time.Date(2026, time.July, 15, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}}
	repo := &fakeDriverAssignmentRepository{listResult: &repository.PagedResult[*repository.DriverAssignment]{
		Items:      []*repository.DriverAssignment{{ID: assignmentID, TenantID: tenantID, DriverID: driverID, AssetID: assetID, DriverName: "Driver", AssetCode: "A1001", AssetName: "Asset", AssignmentType: "primary", Status: "current", EffectiveFrom: from}},
		Pagination: repository.Pagination{Page: 2, PageSize: 10, Total: 11, TotalPages: 2},
	}}
	path := "/api/driver-asset-assignments?page=2&page_size=10&driver_id=" + driverID.String() + "&asset_id=" + assetID.String() + "&organization_id=" + orgID.String() + "&assignment_type=primary&status=current&from=" + from.Format(time.RFC3339) + "&to=" + to.Format(time.RFC3339) + "&sort=effective_from:asc"
	rec := serveDriverAssignmentRequest(t, repo, scope, tenantID, accountID, http.MethodGet, path, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	filter := repo.gotListFilter
	if filter.Page.Page != 2 || filter.Page.PageSize != 10 || filter.DriverID == nil || *filter.DriverID != driverID || filter.AssetID == nil || *filter.AssetID != assetID || filter.OrganizationID == nil || *filter.OrganizationID != orgID || filter.Status != "current" || filter.AssignmentType != "primary" || filter.From == nil || filter.To == nil || filter.Sort != "effective_from:asc" || repo.gotListScope != scope {
		t.Fatalf("unexpected assignment list call: filter=%#v scope=%#v", filter, repo.gotListScope)
	}
	data := driverAssignmentResponseData(t, rec)
	item := data["items"].([]any)[0].(map[string]any)
	if value, exists := item["effective_to"]; !exists || value != nil {
		t.Fatalf("expected explicit null effective_to, got exists=%v value=%#v", exists, value)
	}
}

func TestDriverAssignmentHandlerValidatesListAndCreateContract(t *testing.T) {
	tenantID, accountID := uuid.New(), uuid.New()
	driverID, assetID := uuid.New(), uuid.New()
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	listTests := []struct {
		path, code string
	}{
		{path: "/api/driver-asset-assignments?driver_id=bad", code: "list.invalid_filter"},
		{path: "/api/driver-asset-assignments?assignment_type=crew", code: "list.invalid_filter"},
		{path: "/api/driver-asset-assignments?status=unknown", code: "list.invalid_filter"},
		{path: "/api/driver-asset-assignments?from=2026-07-15T00:00:00Z", code: "assignment.invalid_time"},
		{path: "/api/driver-asset-assignments?from=2026-07-16T00:00:00Z&to=2026-07-15T00:00:00Z", code: "assignment.invalid_time"},
	}
	for _, tt := range listTests {
		rec := serveDriverAssignmentRequest(t, &fakeDriverAssignmentRepository{}, scope, tenantID, accountID, http.MethodGet, tt.path, "")
		if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != tt.code {
			t.Fatalf("path %s expected 400/%s, got %d/%s", tt.path, tt.code, rec.Code, responseErrorCode(t, rec))
		}
	}

	createTests := []struct {
		name, body, code string
	}{
		{name: "unknown field", body: `{"driver_id":"` + driverID.String() + `","asset_id":"` + assetID.String() + `","assignment_type":"primary","effective_from":"2026-07-15T00:00:00Z","status":"current"}`, code: "common.bad_request"},
		{name: "missing ids", body: `{"assignment_type":"primary","effective_from":"2026-07-15T00:00:00Z"}`, code: "common.bad_request"},
		{name: "invalid type", body: `{"driver_id":"` + driverID.String() + `","asset_id":"` + assetID.String() + `","assignment_type":"crew","effective_from":"2026-07-15T00:00:00Z"}`, code: "assignment.invalid_type"},
		{name: "invalid start", body: `{"driver_id":"` + driverID.String() + `","asset_id":"` + assetID.String() + `","assignment_type":"primary","effective_from":"2026/07/15"}`, code: "assignment.invalid_time"},
		{name: "end before start", body: `{"driver_id":"` + driverID.String() + `","asset_id":"` + assetID.String() + `","assignment_type":"primary","effective_from":"2026-07-15T12:00:00Z","effective_to":"2026-07-15T10:00:00Z"}`, code: "assignment.invalid_time"},
	}
	for _, tt := range createTests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveDriverAssignmentRequest(t, &fakeDriverAssignmentRepository{}, scope, tenantID, accountID, http.MethodPost, "/api/driver-asset-assignments", tt.body)
			if rec.Code != http.StatusBadRequest || responseErrorCode(t, rec) != tt.code {
				t.Fatalf("expected 400/%s, got %d/%s: %s", tt.code, rec.Code, responseErrorCode(t, rec), rec.Body.String())
			}
		})
	}
}

func TestDriverAssignmentHandlerCreateEndAndErrorMapping(t *testing.T) {
	tenantID, accountID := uuid.New(), uuid.New()
	driverID, assetID, assignmentID := uuid.New(), uuid.New(), uuid.New()
	from := time.Date(2030, time.January, 1, 8, 0, 0, 0, time.UTC)
	item := &repository.DriverAssignment{ID: assignmentID, TenantID: tenantID, DriverID: driverID, AssetID: assetID, DriverName: "Driver", AssetCode: "A1001", AssetName: "Asset", AssignmentType: "temporary", Status: "upcoming", EffectiveFrom: from}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	repo := &fakeDriverAssignmentRepository{created: item, ended: item}
	body := `{"driver_id":"` + driverID.String() + `","asset_id":"` + assetID.String() + `","assignment_type":"temporary","effective_from":"2030-01-01T08:00:00Z"}`
	rec := serveDriverAssignmentRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/driver-asset-assignments", body)
	if rec.Code != http.StatusCreated || repo.gotCreate.DriverID != driverID || repo.gotCreate.AssetID != assetID || repo.gotCreate.EffectiveFrom != from || repo.gotCreateScope != scope {
		t.Fatalf("unexpected create response/call: code=%d input=%#v", rec.Code, repo.gotCreate)
	}

	endAt := "2030-01-01T12:00:00Z"
	rec = serveDriverAssignmentRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/driver-asset-assignments/"+assignmentID.String()+"/end", `{"effective_to":"`+endAt+`"}`)
	if rec.Code != http.StatusOK || repo.gotEnd.EffectiveTo == nil || repo.gotEnd.EffectiveTo.Format(time.RFC3339) != endAt {
		t.Fatalf("unexpected end response/call: code=%d input=%#v", rec.Code, repo.gotEnd)
	}

	errorsToCodes := map[error]string{
		repository.ErrAssignmentOutOfScope:         "scope.out_of_scope",
		repository.ErrAssignmentDriverInactive:     "assignment.driver_inactive",
		repository.ErrAssignmentAssetInactive:      "assignment.asset_inactive",
		repository.ErrAssignmentDriverTimeConflict: "assignment.driver_time_conflict",
		repository.ErrAssignmentAssetTimeConflict:  "assignment.asset_time_conflict",
		repository.ErrAssignmentAlreadyEnded:       "assignment.already_ended",
	}
	for repoErr, wantCode := range errorsToCodes {
		repo.createErr = repoErr
		rec = serveDriverAssignmentRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/driver-asset-assignments", body)
		if responseErrorCode(t, rec) != wantCode {
			t.Fatalf("error %v expected %s, got %d/%s", repoErr, wantCode, rec.Code, responseErrorCode(t, rec))
		}
	}
}

func serveDriverAssignmentRequest(t *testing.T, assignments repository.DriverAssignmentRepository, scope *repository.AccountScope, tenantID, accountID uuid.UUID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "assignment-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewDriverAssignmentHandler(&repository.Repositories{Assignments: assignments, Orgs: &fakeOrganizationScopeRepository{scope: scope}})
	router := chi.NewRouter()
	router.Use(apimiddleware.RequestID)
	router.Use(auth.AuthMiddleware(jwtSvc))
	router.Get("/api/driver-asset-assignments", h.List)
	router.Post("/api/driver-asset-assignments", h.Create)
	router.Get("/api/driver-asset-assignments/{id}", h.Get)
	router.Post("/api/driver-asset-assignments/{id}/end", h.End)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func driverAssignmentResponseData(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	return body["data"].(map[string]any)
}

type fakeDriverAssignmentRepository struct {
	listResult     *repository.PagedResult[*repository.DriverAssignment]
	created        *repository.DriverAssignment
	ended          *repository.DriverAssignment
	createErr      error
	endErr         error
	gotListFilter  repository.DriverAssignmentListFilter
	gotListScope   *repository.AccountScope
	gotCreate      repository.DriverAssignmentCreate
	gotCreateScope *repository.AccountScope
	gotEnd         repository.DriverAssignmentEnd
}

func (r *fakeDriverAssignmentRepository) ListManagement(_ context.Context, _ uuid.UUID, filter repository.DriverAssignmentListFilter, scope *repository.AccountScope) (*repository.PagedResult[*repository.DriverAssignment], error) {
	r.gotListFilter, r.gotListScope = filter, scope
	if r.listResult == nil {
		return &repository.PagedResult[*repository.DriverAssignment]{Items: []*repository.DriverAssignment{}, Pagination: repository.NewPagination(filter.Page, 0)}, nil
	}
	return r.listResult, nil
}

func (r *fakeDriverAssignmentRepository) GetDetail(_ context.Context, tenantID, assignmentID uuid.UUID, _ *repository.AccountScope) (*repository.DriverAssignment, error) {
	return &repository.DriverAssignment{ID: assignmentID, TenantID: tenantID, Status: "current"}, nil
}

func (r *fakeDriverAssignmentRepository) Create(_ context.Context, _, _ uuid.UUID, input repository.DriverAssignmentCreate, scope *repository.AccountScope) (*repository.DriverAssignment, error) {
	r.gotCreate, r.gotCreateScope = input, scope
	if r.createErr != nil {
		return nil, r.createErr
	}
	return r.created, nil
}

func (r *fakeDriverAssignmentRepository) End(_ context.Context, _, _, _ uuid.UUID, input repository.DriverAssignmentEnd, _ *repository.AccountScope) (*repository.DriverAssignment, error) {
	r.gotEnd = input
	if r.endErr != nil {
		return nil, r.endErr
	}
	return r.ended, nil
}

var _ repository.DriverAssignmentRepository = (*fakeDriverAssignmentRepository)(nil)
