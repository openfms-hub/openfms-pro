package handler

import (
	"context"
	"encoding/json"
	"errors"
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

func serveMapSettingsWithSigner(t *testing.T, repo *fakeMapSettingsRepository, tenantID uuid.UUID) (*httptest.ResponseRecorder, *auth.MapProxyTokenSigner) {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(uuid.NewString(), "map-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	signer := jwtSvc.MapProxyTokenSigner()
	h := NewMapSettingsHandler(&repository.Repositories{MapSettings: repo}, nil).WithProxyTokenSigner(signer)
	req := httptest.NewRequest(http.MethodGet, "/api/map-settings", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router := chi.NewRouter()
	router.Get("/api/map-settings", h.Get)
	apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router)).ServeHTTP(rec, req)
	return rec, signer
}

func TestMapSettingsHandlerAmapReturnsSDKWithoutSecurityCode(t *testing.T) {
	tenantID := uuid.New()
	repo := &fakeMapSettingsRepository{
		settings:    &repository.MapSettings{Provider: "amap", DisplayCoordSystem: "gcj02", RenderMode: "placeholder"},
		credentials: repository.BrowserCredentials{Key: "BROWSER-KEY", SecurityCode: "SECRET-JSCODE", Source: "tenant"},
	}

	rec, signer := serveMapSettingsWithSigner(t, repo, tenantID)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "SECRET-JSCODE") {
		t.Fatalf("security code must never be returned: %s", rec.Body.String())
	}
	var body struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Data["provider"] != "amap" || body.Data["render_mode"] != "native" || body.Data["adapter_kind"] != "amap_js" {
		t.Fatalf("expected native amap_js once the SDK config is available, got %#v", body.Data)
	}
	if warning, _ := body.Data["runtime_warning"].(string); warning != "" {
		t.Fatalf("placeholder warning must be cleared for native rendering, got %q", warning)
	}
	if repo.settings.RenderMode != "placeholder" {
		t.Fatalf("handler must not mutate the repository settings, got %s", repo.settings.RenderMode)
	}
	sdk, ok := body.Data["sdk"].(map[string]any)
	if !ok || sdk["kind"] != "amap_js" || sdk["key"] != "BROWSER-KEY" || sdk["version"] != "2.0" {
		t.Fatalf("unexpected sdk: %#v", body.Data["sdk"])
	}
	host, _ := sdk["service_host"].(string)
	// AMap's security mode requires the first path segment to be exactly _AMapService.
	const prefix = "/_AMapService/"
	if !strings.HasPrefix(host, prefix) {
		t.Fatalf("unexpected service_host %q", host)
	}
	if got, err := signer.Verify(strings.TrimPrefix(host, prefix), "amap"); err != nil || got != tenantID.String() {
		t.Fatalf("service_host token must verify for the tenant, got %q err=%v", got, err)
	}
	if repo.gotTenantID != tenantID || len(repo.credentialCalls) != 1 || repo.credentialCalls[0] != "amap" {
		t.Fatalf("expected one amap credential lookup for the tenant, got %v", repo.credentialCalls)
	}
}

func TestMapSettingsHandlerRenderModeFollowsClientAdapterAndCredentials(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		credErr  error
		mode     string
		adapter  string
	}{
		{"baidu with credentials", "baidu", nil, "native", "bmapgl"},
		{"google with credentials", "google", nil, "native", "google_maps_js"},
		{"mapbox has no client adapter yet", "mapbox", nil, "placeholder", "maplibre_raster"},
		{"amap without credentials", "amap", repository.ErrMapProviderCredentialRequired, "placeholder", "maplibre_raster"},
	}
	for _, tc := range cases {
		repo := &fakeMapSettingsRepository{
			settings:       &repository.MapSettings{Provider: tc.provider, RenderMode: "placeholder", AdapterKind: "maplibre_raster", RuntimeWarning: "map_provider.placeholder_rendering"},
			credentials:    repository.BrowserCredentials{Key: "K"},
			credentialsErr: tc.credErr,
		}
		rec, _ := serveMapSettingsWithSigner(t, repo, uuid.New())
		var body struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%s: unexpected response %d %s", tc.name, rec.Code, rec.Body.String())
		}
		if body.Data["render_mode"] != tc.mode || body.Data["adapter_kind"] != tc.adapter {
			t.Fatalf("%s: expected mode=%s adapter=%s, got %#v", tc.name, tc.mode, tc.adapter, body.Data)
		}
	}
}

func TestMapSettingsHandlerBaiduAndGoogleSDKHaveNoProxy(t *testing.T) {
	for provider, kind := range map[string]string{"baidu": "bmapgl", "google": "google_maps_js"} {
		repo := &fakeMapSettingsRepository{
			settings:    &repository.MapSettings{Provider: provider},
			credentials: repository.BrowserCredentials{Key: "K-" + provider},
		}
		rec, _ := serveMapSettingsWithSigner(t, repo, uuid.New())
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), kind) || strings.Contains(rec.Body.String(), "service_host") {
			t.Fatalf("%s: unexpected response %d %s", provider, rec.Code, rec.Body.String())
		}
	}
}

func TestMapSettingsHandlerOmitsSDKWhenCredentialsUnavailableOrOSM(t *testing.T) {
	cases := map[string]*fakeMapSettingsRepository{
		"credentials missing": {settings: &repository.MapSettings{Provider: "amap"}, credentialsErr: repository.ErrMapProviderCredentialRequired},
		"provider disabled":   {settings: &repository.MapSettings{Provider: "amap"}, credentialsErr: repository.ErrMapProviderDisabled},
		"osm":                 {settings: &repository.MapSettings{Provider: "osm"}, credentials: repository.BrowserCredentials{Key: "must-not-appear"}},
	}
	for name, repo := range cases {
		rec, _ := serveMapSettingsWithSigner(t, repo, uuid.New())
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"sdk"`) || strings.Contains(rec.Body.String(), "must-not-appear") {
			t.Fatalf("%s: expected 200 without sdk, got %d %s", name, rec.Code, rec.Body.String())
		}
	}
	osm := cases["osm"]
	if len(osm.credentialCalls) != 0 {
		t.Fatalf("osm must not trigger a credential lookup, got %v", osm.credentialCalls)
	}
}

func TestMapSettingsHandlerCredentialLookupFailureIs500(t *testing.T) {
	repo := &fakeMapSettingsRepository{settings: &repository.MapSettings{Provider: "amap"}, credentialsErr: errors.New("db down")}
	rec, _ := serveMapSettingsWithSigner(t, repo, uuid.New())
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body.String())
	}
}
