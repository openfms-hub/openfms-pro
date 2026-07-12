package handler

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestNewGeofenceResponseIncludesDisplayCoordinateContract(t *testing.T) {
	tenantID := uuid.New()
	scopeID := uuid.New()
	geofenceID := uuid.New()

	resp := newGeofenceResponse(&repository.Geofence{
		ID:                 geofenceID,
		TenantID:           tenantID.String(),
		Name:               "上海区域",
		Type:               "polygon",
		Status:             "active",
		Geometry:           "POLYGON((121 31,121.1 31,121.1 31.1,121 31.1,121 31))",
		CoordSystem:        "wgs84",
		DisplayCoordSystem: "gcj02",
		Scopes: []*repository.GeofenceScope{
			{
				ID:                 scopeID,
				ScopeType:          "organization",
				ScopeID:            uuid.New(),
				IncludeDescendants: true,
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal geofence response: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal geofence response: %v", err)
	}
	if payload["coord_system"] != "wgs84" {
		t.Fatalf("expected coord_system wgs84, got %#v", payload["coord_system"])
	}
	if payload["display_coord_system"] != "gcj02" {
		t.Fatalf("expected display_coord_system gcj02, got %#v", payload["display_coord_system"])
	}
	if _, ok := payload["display_geometry"]; !ok {
		t.Fatal("expected display_geometry field")
	}
}

func TestGeofenceHandlerTenantScopeCanManage(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	geofenceID := uuid.New()
	repo := &fakeGeofenceRepository{
		geofences: []*repository.Geofence{
			{
				ID:                 geofenceID,
				TenantUUID:         tenantID,
				TenantID:           tenantID.String(),
				Name:               "Tenant Fence",
				Type:               "polygon",
				Geometry:           "POLYGON((121 31,121.1 31,121.1 31.1,121 31.1,121 31))",
				CoordSystem:        "wgs84",
				DisplayCoordSystem: "gcj02",
				Status:             "active",
				CreatedAt:          time.Now().UTC(),
				UpdatedAt:          time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	listRec := serveGeofenceRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/geofences", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	listData := listBody["data"].(map[string]any)
	if items := listData["items"].([]any); len(items) != 1 || listData["pagination"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("unexpected list payload: %#v", listBody)
	}

	createRec := serveGeofenceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/geofences", []byte(`{
		"name":"New Fence",
		"geometry":"POLYGON((121 31,121.1 31,121.1 31.1,121 31.1,121 31))"
	}`))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create 201, got %d: %s", createRec.Code, createRec.Body.String())
	}
}

func TestGeofenceHandlerOrganizationScopeListEmptyAndDetailsForbidden(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	geofenceID := uuid.New()
	repo := &fakeGeofenceRepository{
		geofences: []*repository.Geofence{
			{
				ID:                 geofenceID,
				TenantUUID:         tenantID,
				TenantID:           tenantID.String(),
				Name:               "Hidden Fence",
				Type:               "polygon",
				Geometry:           "POLYGON((121 31,121.1 31,121.1 31.1,121 31.1,121 31))",
				CoordSystem:        "wgs84",
				DisplayCoordSystem: "gcj02",
				Status:             "active",
				CreatedAt:          time.Now().UTC(),
				UpdatedAt:          time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}

	listRec := serveGeofenceRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/geofences", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	listData := listBody["data"].(map[string]any)
	if got := listData["items"].([]any); len(got) != 0 {
		t.Fatalf("expected empty organization-scope geofence list, got %#v", got)
	}

	getRec := serveGeofenceRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/geofences/"+geofenceID.String(), nil)
	if getRec.Code != http.StatusForbidden {
		t.Fatalf("expected get 403, got %d: %s", getRec.Code, getRec.Body.String())
	}

	createRec := serveGeofenceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/geofences", []byte(`{
		"name":"Forbidden Fence",
		"geometry":"POLYGON((121 31,121.1 31,121.1 31.1,121 31.1,121 31))"
	}`))
	if createRec.Code != http.StatusForbidden {
		t.Fatalf("expected create 403, got %d: %s", createRec.Code, createRec.Body.String())
	}
}

func TestGeofenceHandlerListRejectsInvalidSort(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeGeofenceRepository{}

	rec := serveGeofenceRequest(t, repo, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/geofences?sort=raw_sql:desc", nil)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "list.invalid_sort" {
		t.Fatalf("expected list.invalid_sort, got %#v", errBody)
	}
	if repo.workspaceListCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", repo.workspaceListCalls)
	}
}

func serveGeofenceRequest(t *testing.T, geofences repository.GeofenceRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "geofence-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewGeofenceHandler(&repository.Repositories{Geofences: geofences, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "geofence-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/geofences", h.List)
	router.Post("/api/geofences", h.Create)
	router.Get("/api/geofences/{id}", h.Get)
	router.Put("/api/geofences/{id}", h.Update)
	router.Delete("/api/geofences/{id}", h.Delete)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeGeofenceRepository struct {
	geofences          []*repository.Geofence
	created            *repository.Geofence
	updated            *repository.Geofence
	deletedID          uuid.UUID
	workspaceListCalls int
}

func (r *fakeGeofenceRepository) Create(ctx context.Context, g *repository.Geofence) error {
	r.created = g
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	g.TenantUUID = uuid.MustParse(g.TenantID)
	g.CoordSystem = "wgs84"
	g.DisplayCoordSystem = "gcj02"
	g.Status = "active"
	g.CreatedAt = time.Now().UTC()
	g.UpdatedAt = g.CreatedAt
	return nil
}

func (r *fakeGeofenceRepository) GetByID(ctx context.Context, id uuid.UUID) (*repository.Geofence, error) {
	for _, geofence := range r.geofences {
		if geofence.ID == id {
			return geofence, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeGeofenceRepository) List(ctx context.Context, tenantID string) ([]*repository.Geofence, error) {
	return r.geofences, nil
}

func (r *fakeGeofenceRepository) ListGeofencesWorkspace(ctx context.Context, tenantID string, filter repository.GeofenceListFilter) (*repository.PagedResult[*repository.Geofence], error) {
	r.workspaceListCalls++
	return &repository.PagedResult[*repository.Geofence]{
		Items:      r.geofences,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(r.geofences)),
	}, nil
}

func (r *fakeGeofenceRepository) Update(ctx context.Context, g *repository.Geofence) error {
	r.updated = g
	return nil
}

func (r *fakeGeofenceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.deletedID = id
	return nil
}
