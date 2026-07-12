package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestNewDeviceResponseIncludesTargetDeviceRelations(t *testing.T) {
	tenantID := uuid.New()
	deviceID := uuid.New()

	resp := newDeviceResponse(&repository.Device{
		ID:              deviceID,
		TenantUUID:      tenantID,
		TenantID:        tenantID.String(),
		ModelCode:       "demo-mdvr",
		DeviceType:      "mdvr",
		ProtocolHint:    "jtt808",
		Name:            "MDVR Device",
		Status:          "active",
		LifecycleStatus: "installed",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal device response: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal device response: %v", err)
	}
	if _, ok := payload["identities"]; !ok {
		t.Fatal("expected identities field")
	}
	if _, ok := payload["components"]; !ok {
		t.Fatal("expected components field")
	}
	if _, ok := payload["bound_asset"]; !ok {
		t.Fatal("expected bound_asset field")
	}
}

func TestDeviceHandlerOrganizationUserCannotReadSiblingDeviceByID(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		scopedGetErr: repository.ErrNotFound,
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}, tenantID, accountID, http.MethodGet, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.gotScopedGetScope == nil {
		t.Fatalf("expected scoped get to receive account scope")
	}
}

func TestDeviceHandlerTenantUserCanReadUnboundDevice(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Unbound Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["id"] != deviceID.String() {
		t.Fatalf("expected device id %s, got %#v", deviceID, data)
	}
}

func TestDeviceHandlerDirectDeviceScopeDoesNotExposeOutOfScopeBoundAsset(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Direct Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		boundAsset: &repository.BoundAssetSummary{
			ID:        assetID,
			AssetType: "vehicle",
			Code:      "sibling-asset",
			Name:      "Sibling Asset",
		},
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, DeviceIDs: []uuid.UUID{deviceID}}, tenantID, accountID, http.MethodGet, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["bound_asset"] != nil {
		t.Fatalf("expected out-of-scope bound_asset to be hidden, got %#v", data["bound_asset"])
	}
}

func TestDeviceHandlerOrganizationScopeExposesVisibleBoundAsset(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	orgID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Org Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		boundAsset: &repository.BoundAssetSummary{
			ID:        assetID,
			OrgID:     &orgID,
			AssetType: "vehicle",
			Code:      "visible-asset",
			Name:      "Visible Asset",
		},
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}}, tenantID, accountID, http.MethodGet, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	boundAsset, ok := data["bound_asset"].(map[string]any)
	if !ok {
		t.Fatalf("expected visible bound_asset, got %#v", data["bound_asset"])
	}
	if boundAsset["id"] != assetID.String() {
		t.Fatalf("expected bound asset %s, got %#v", assetID, boundAsset)
	}
}

func TestDeviceHandlerNoScopeListReturnsEmpty(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	devices := &fakeDeviceRepository{
		scopedList: []*repository.Device{},
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID}, tenantID, accountID, http.MethodGet, "/api/devices")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	items := data["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("expected empty device list, got %#v", data)
	}
	if devices.gotListScope == nil {
		t.Fatalf("expected scoped list to receive account scope")
	}
}

func TestDeviceHandlerListRejectsOutOfScopeOrganizationFilter(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	visibleOrgID := uuid.New()
	hiddenOrgID := uuid.New()
	devices := &fakeDeviceRepository{}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{
		TenantID:        tenantID,
		OrganizationIDs: []uuid.UUID{visibleOrgID},
	}, tenantID, accountID, http.MethodGet, "/api/devices?organization_id="+hiddenOrgID.String())

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "scope.out_of_scope" {
		t.Fatalf("expected scope.out_of_scope, got %#v", errBody)
	}
	if devices.workspaceListCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", devices.workspaceListCalls)
	}
}

func TestDeviceHandlerListRejectsInvalidSort(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	devices := &fakeDeviceRepository{}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices?sort=raw_sql:desc")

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
	if devices.workspaceListCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", devices.workspaceListCalls)
	}
}

func serveDeviceRequest(t *testing.T, devices repository.DeviceRepository, telemetry repository.TelemetryRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "device-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewDeviceHandler(&repository.Repositories{Devices: devices, Telemetry: telemetry, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "device-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/devices", h.List)
	router.Get("/api/devices/{id}", h.Get)
	router.Get("/api/devices/{id}/location", h.GetLocation)
	router.Get("/api/devices/{id}/track", h.GetTrack)
	router.Get("/api/devices/{id}/stats", h.GetStats)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeDeviceRepository struct {
	byID               *repository.Device
	boundAsset         *repository.BoundAssetSummary
	scopedGetErr       error
	scopedList         []*repository.Device
	gotScopedGetScope  *repository.AccountScope
	gotListScope       *repository.AccountScope
	workspaceListCalls int
}

func (r *fakeDeviceRepository) Create(ctx context.Context, d *repository.Device) error {
	return nil
}

func (r *fakeDeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*repository.Device, error) {
	if r.byID == nil {
		return nil, repository.ErrNotFound
	}
	return r.byID, nil
}

func (r *fakeDeviceRepository) GetByIDScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *repository.AccountScope) (*repository.Device, error) {
	r.gotScopedGetScope = scope
	if r.scopedGetErr != nil {
		return nil, r.scopedGetErr
	}
	if r.byID == nil {
		return nil, repository.ErrNotFound
	}
	return r.byID, nil
}

func (r *fakeDeviceRepository) GetByIMEI(ctx context.Context, imei string) (*repository.Device, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeDeviceRepository) GetByDeviceID(ctx context.Context, deviceID string) (*repository.Device, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeDeviceRepository) ResolveIdentity(ctx context.Context, tenantID uuid.UUID, protocol string, identityType string, rawValue string) (*repository.DeviceIdentityResolution, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeDeviceRepository) ListIdentities(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*repository.DeviceIdentity, error) {
	return []*repository.DeviceIdentity{}, nil
}

func (r *fakeDeviceRepository) ListComponents(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*repository.DeviceComponent, error) {
	return []*repository.DeviceComponent{}, nil
}

func (r *fakeDeviceRepository) GetBoundAsset(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*repository.BoundAssetSummary, error) {
	if r.boundAsset != nil {
		return r.boundAsset, nil
	}
	return nil, repository.ErrNotFound
}

func (r *fakeDeviceRepository) List(ctx context.Context, tenantID string) ([]*repository.Device, error) {
	return r.scopedList, nil
}

func (r *fakeDeviceRepository) ListScoped(ctx context.Context, tenantID string, scope *repository.AccountScope) ([]*repository.Device, error) {
	r.gotListScope = scope
	return r.scopedList, nil
}

func (r *fakeDeviceRepository) ListDevicesWorkspace(ctx context.Context, tenantID string, filter repository.DeviceListFilter, scope *repository.AccountScope) (*repository.PagedResult[*repository.Device], error) {
	r.workspaceListCalls++
	r.gotListScope = scope
	return &repository.PagedResult[*repository.Device]{
		Items:      r.scopedList,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(r.scopedList)),
	}, nil
}

func (r *fakeDeviceRepository) Update(ctx context.Context, d *repository.Device) error {
	return nil
}

func (r *fakeDeviceRepository) UpdateStatusByIMEI(ctx context.Context, imei string, status string) error {
	return nil
}

func (r *fakeDeviceRepository) UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error {
	return nil
}

func (r *fakeDeviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

var _ repository.TelemetryRepository = (*fakeTelemetryRepository)(nil)
var _ = protocol.NormalizedTelemetry{}
