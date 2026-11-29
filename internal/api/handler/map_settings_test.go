package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestMapSettingsHandlerListProviders(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	providerID := uuid.New()
	repo := &fakeMapSettingsRepository{
		providers: []repository.MapProvider{{
			ID:                 providerID,
			Code:               "osm",
			Name:               "OpenStreetMap",
			ProviderType:       "tile",
			Enabled:            true,
			IsDefault:          true,
			TileURLTemplate:    "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
			DisplayCoordSystem: "wgs84",
			Attribution:        "OpenStreetMap contributors",
			Metadata:           map[string]interface{}{},
		}},
	}

	rec := serveMapProviderRequest(t, repo, tenantID, accountID, http.MethodGet, "/api/map-providers", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "OpenStreetMap") {
		t.Fatalf("expected provider body, got %s", rec.Body.String())
	}
}

func TestMapSettingsHandlerSetDefaultProvider(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	providerID := uuid.New()
	repo := &fakeMapSettingsRepository{
		settings: &repository.MapSettings{
			Provider:                     "osm",
			TileURLTemplate:              "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
			DisplayCoordSystem:           "wgs84",
			Attribution:                  "OpenStreetMap contributors",
			RequiresCoordinateCorrection: false,
		},
	}

	rec := serveMapProviderRequest(t, repo, tenantID, accountID, http.MethodPost, "/api/map-providers/"+providerID.String()+"/set-default", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.defaultProviderID != providerID {
		t.Fatalf("expected provider %s to be set, got %s", providerID, repo.defaultProviderID)
	}
}

func TestMapSettingsHandlerUpdateProviderConfig(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	providerID := uuid.New()
	repo := &fakeMapSettingsRepository{
		updatedProvider: repository.MapProvider{
			ID:                 providerID,
			Code:               "amap",
			Name:               "AMap",
			ProviderType:       "sdk",
			Enabled:            true,
			Renderable:         false,
			CredentialRequired: true,
			CredentialStatus:   "configured",
			CredentialMask: map[string]interface{}{
				"api_key": map[string]interface{}{"configured": true, "last4": "1234"},
			},
			PublicConfig:       map[string]interface{}{"region": "cn"},
			DisplayCoordSystem: "gcj02",
			Metadata:           map[string]interface{}{},
		},
	}

	rec := serveMapProviderRequest(
		t,
		repo,
		tenantID,
		accountID,
		http.MethodPut,
		"/api/map-providers/"+providerID.String()+"/config",
		strings.NewReader(`{"enabled":true,"public_config":{"region":"cn"},"secret_config":{"api_key":"test-1234"}}`),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.configInput.ProviderID != providerID || !repo.configInput.Enabled {
		t.Fatalf("unexpected config input: %#v", repo.configInput)
	}
	if strings.Contains(rec.Body.String(), "test-1234") {
		t.Fatalf("response must not expose secret value: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "configured") {
		t.Fatalf("expected credential status, got %s", rec.Body.String())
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

func serveMapProviderRequest(
	t *testing.T,
	maps repository.MapSettingsRepository,
	tenantID uuid.UUID,
	accountID uuid.UUID,
	method string,
	target string,
	body io.Reader,
) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "map-admin", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewMapSettingsHandler(&repository.Repositories{MapSettings: maps}, nil)
	req := httptest.NewRequest(method, target, body)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/map-providers", h.ListProviders)
	router.Post("/api/map-providers/{id}/set-default", h.SetDefaultProvider)
	router.Put("/api/map-providers/{id}/config", h.UpdateProviderConfig)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeMapSettingsRepository struct {
	settings          *repository.MapSettings
	providers         []repository.MapProvider
	updatedProvider   repository.MapProvider
	configInput       repository.MapProviderConfigInput
	gotTenantID       uuid.UUID
	defaultProviderID uuid.UUID
	credentials       repository.BrowserCredentials
	credentialsErr    error
	credentialCalls   []string
	err               error
}

func (r *fakeMapSettingsRepository) Get(ctx context.Context, tenantID uuid.UUID) (*repository.MapSettings, error) {
	r.gotTenantID = tenantID
	if r.err != nil {
		return nil, r.err
	}
	return r.settings, nil
}

func (r *fakeMapSettingsRepository) ListProviders(ctx context.Context, tenantID uuid.UUID) ([]repository.MapProvider, error) {
	r.gotTenantID = tenantID
	if r.err != nil {
		return nil, r.err
	}
	return r.providers, nil
}

func (r *fakeMapSettingsRepository) UpdateProviderConfig(ctx context.Context, input repository.MapProviderConfigInput) (repository.MapProvider, error) {
	r.gotTenantID = input.TenantID
	r.configInput = input
	if r.err != nil {
		return repository.MapProvider{}, r.err
	}
	return r.updatedProvider, nil
}

func (r *fakeMapSettingsRepository) SetDefaultProvider(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (*repository.MapSettings, error) {
	r.gotTenantID = tenantID
	r.defaultProviderID = providerID
	if r.err != nil {
		return nil, r.err
	}
	return r.settings, nil
}

func (r *fakeMapSettingsRepository) ResolveBrowserCredentials(ctx context.Context, tenantID uuid.UUID, providerCode string) (repository.BrowserCredentials, error) {
	r.gotTenantID = tenantID
	r.credentialCalls = append(r.credentialCalls, providerCode)
	if r.credentialsErr != nil {
		return repository.BrowserCredentials{}, r.credentialsErr
	}
	return r.credentials, nil
}
