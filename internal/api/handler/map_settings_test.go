package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestMapSettingsHandlerAllowsAuthenticatedTenantWithoutBusinessScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeMapSettingsRepository{
		settings: &repository.MapSettings{
			Provider:                     "osm",
			TileURLTemplate:              "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
			DisplayCoordSystem:           "wgs84",
			Attribution:                  "OpenStreetMap contributors",
			RequiresCoordinateCorrection: false,
		},
	}

	rec := serveMapSettingsRequest(t, repo, tenantID, accountID)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["provider"] != "osm" || data["display_coord_system"] != "wgs84" {
		t.Fatalf("unexpected map settings payload: %#v", data)
	}
	if repo.gotTenantID != tenantID {
		t.Fatalf("expected tenant %s, got %s", tenantID, repo.gotTenantID)
	}
}

func serveMapSettingsRequest(t *testing.T, maps repository.MapSettingsRepository, tenantID uuid.UUID, accountID uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "map-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewMapSettingsHandler(&repository.Repositories{MapSettings: maps}, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/map-settings", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/map-settings", h.Get)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeMapSettingsRepository struct {
	settings    *repository.MapSettings
	gotTenantID uuid.UUID
	err         error
}

func (r *fakeMapSettingsRepository) Get(ctx context.Context, tenantID uuid.UUID) (*repository.MapSettings, error) {
	r.gotTenantID = tenantID
	if r.err != nil {
		return nil, r.err
	}
	return r.settings, nil
}
