package handler

import (
	"context"
	"encoding/json"
	"errors"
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

func TestAssetHandlerGetDetail(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	speed := 42.5
	now := time.Now().UTC()
	lastTelemetryAt := now.Add(-2 * time.Minute)
	dataAgeSeconds := int64(120)
	dataDelaySeconds := int64(5)
	alertID := uuid.New()
	repo := &fakeAssetRepository{
		detail: &repository.AssetDetail{
			Asset: repository.VehicleAsset{
				ID:              assetID,
				TenantID:        tenantID,
				Code:            "vehicle-demo",
				Name:            "沪F9001",
				Status:          "active",
				LifecycleStatus: "operating",
				PlateNo:         "沪F9001",
				Model:           "MDVR Demo Truck",
				CreatedAt:       now,
				UpdatedAt:       now,
			},
			CurrentState: &repository.AssetStateSnapshot{
				AssetID:         assetID,
				TenantID:        tenantID,
				LastTelemetryAt: &lastTelemetryAt,
				Speed:           &speed,
				OnlineStatus:    "online",
				MotionStatus:    "moving",
				CurrentDeviceID: &deviceID,
				Runtime: repository.RuntimeSummary{
					FreshnessStatus:   repository.RuntimeFreshnessFresh,
					FreshnessReason:   "telemetry_recent",
					LatestTelemetryAt: &lastTelemetryAt,
					DataAgeSeconds:    &dataAgeSeconds,
					SourceDeviceID:    &deviceID,
				},
				UpdatedAt: now,
			},
			BoundDevices: []repository.BoundDeviceSummary{
				{
					Device: repository.Device{
						ID:              deviceID,
						TenantUUID:      tenantID,
						Name:            "MDVR",
						Status:          "active",
						LifecycleStatus: "installed",
						ProtocolHint:    "jtt808",
					},
					Runtime: repository.RuntimeSummary{
						FreshnessStatus:   repository.RuntimeFreshnessFresh,
						FreshnessReason:   "telemetry_recent",
						LatestTelemetryAt: &lastTelemetryAt,
						LastReceivedAt:    &now,
						DataAgeSeconds:    &dataAgeSeconds,
						DataDelaySeconds:  &dataDelaySeconds,
						SourceDeviceID:    &deviceID,
						SourceDeviceName:  "MDVR",
					},
				},
			},
			OpenAlerts: []*repository.AlertListItem{
				{
					Alert: repository.Alert{
						ID:         alertID,
						TenantUUID: tenantID,
						TenantID:   tenantID.String(),
						AssetID:    &assetID,
						DeviceUUID: &deviceID,
						DeviceID:   deviceID.String(),
						Type:       "overspeed",
						Severity:   "warning",
						Status:     "active",
						Title:      "Overspeed",
						Detail:     "Speed alert",
						Ts:         lastTelemetryAt,
						CreatedAt:  now,
					},
					AssetName:  "沪F9001",
					AssetCode:  "vehicle-demo",
					DeviceName: "MDVR",
					LastSeenAt: lastTelemetryAt,
				},
			},
		},
	}
	rec := serveAssetRequest(t, repo, nil, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	asset := data["asset"].(map[string]any)
	if asset["id"] != assetID.String() || asset["plate_no"] != "沪F9001" {
		t.Fatalf("unexpected asset payload: %#v", asset)
	}
	currentState, ok := data["current_state"].(map[string]any)
	if !ok {
		t.Fatalf("expected current_state payload, got %#v", data["current_state"])
	}
	currentRuntime, ok := currentState["runtime"].(map[string]any)
	if !ok {
		t.Fatalf("expected current_state.runtime payload, got %#v", currentState["runtime"])
	}
	if currentRuntime["freshness_status"] != "fresh" {
		t.Fatalf("expected fresh current runtime, got %#v", currentRuntime)
	}
	boundDevices := data["bound_devices"].([]any)
	if len(boundDevices) != 1 {
		t.Fatalf("expected one bound device, got %#v", boundDevices)
	}
	boundRuntime, ok := boundDevices[0].(map[string]any)["runtime"].(map[string]any)
	if !ok {
		t.Fatalf("expected bound device runtime payload, got %#v", boundDevices[0])
	}
	if boundRuntime["freshness_status"] != "fresh" {
		t.Fatalf("expected fresh bound device runtime, got %#v", boundRuntime)
	}
	openAlerts := data["open_alerts"].([]any)
	if len(openAlerts) != 1 {
		t.Fatalf("expected one open alert, got %#v", openAlerts)
	}
	alert := openAlerts[0].(map[string]any)
	if alert["id"] != alertID.String() || alert["status"] != "active" {
		t.Fatalf("unexpected open alert payload: %#v", alert)
	}
	if body["request_id"] == "" {
		t.Fatalf("expected request_id, got %#v", body)
	}
}

func TestAssetHandlerGetDetailEnrichesBoundDeviceMediaChannels(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	channelID := uuid.New()
	now := time.Now().UTC()
	assets := &fakeAssetRepository{
		detail: &repository.AssetDetail{
			Asset: repository.VehicleAsset{
				ID:        assetID,
				TenantID:  tenantID,
				Code:      "vehicle-video",
				Name:      "Video Vehicle",
				Status:    "active",
				CreatedAt: now,
				UpdatedAt: now,
			},
			BoundDevices: []repository.BoundDeviceSummary{
				{
					Device: repository.Device{
						ID:           deviceID,
						TenantUUID:   tenantID,
						TenantID:     tenantID.String(),
						Name:         "MDVR",
						SerialNo:     "013800001001",
						ProtocolHint: "jtt808",
						Status:       "active",
					},
				},
			},
		},
	}
	media := &fakeMediaRepository{channels: []*repository.MediaChannel{
		{
			ID:          channelID,
			TenantID:    tenantID,
			DeviceID:    deviceID,
			ChannelNo:   "CH1",
			Name:        "Front Camera",
			ChannelType: "front_camera",
			Status:      "active",
		},
	}}

	rec := serveAssetRequestWithRepositories(t, &repository.Repositories{
		Assets: assets,
		Media:  media,
		Orgs:   &fakeOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}},
	}, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	boundDevices := data["bound_devices"].([]any)
	device := boundDevices[0].(map[string]any)["device"].(map[string]any)
	channels := device["media_channels"].([]any)
	if len(channels) != 1 {
		t.Fatalf("expected one media channel, got %#v", channels)
	}
	channel := channels[0].(map[string]any)
	if channel["id"] != channelID.String() || channel["channel_no"] != "CH1" || channel["channel_type"] != "front_camera" {
		t.Fatalf("unexpected media channel payload: %#v", channel)
	}
	if media.gotChannelTenantID != tenantID || media.gotChannelDeviceID != deviceID {
		t.Fatalf("unexpected media channel query tenant=%s device=%s", media.gotChannelTenantID, media.gotChannelDeviceID)
	}
}

func TestAssetHandlerGetDetailReturnsInternalErrorForRepositoryFailure(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	repo := &fakeAssetRepository{
		scopedDetailErr: errors.New("database unavailable"),
	}

	rec := serveAssetRequest(t, repo, nil, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String())

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "common.internal_error" || errBody["message"] != "Failed to load asset details" {
		t.Fatalf("unexpected error payload: %#v", errBody)
	}
}

func TestAssetHandlerGetDetailReturnsNotFoundForRepositoryNotFound(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	repo := &fakeAssetRepository{
		scopedDetailErr: repository.ErrNotFound,
	}

	rec := serveAssetRequest(t, repo, nil, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String())

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "common.not_found" || errBody["message"] != "Asset not found" {
		t.Fatalf("unexpected error payload: %#v", errBody)
	}
}

func TestAssetHandlerList(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	now := time.Now().UTC()
	repo := &fakeAssetRepository{
		workspaceResult: &repository.PagedResult[repository.AssetListItem]{
			Items: []repository.AssetListItem{
				{
					VehicleAsset: repository.VehicleAsset{
						ID:              assetID,
						TenantID:        tenantID,
						Code:            "vehicle-list",
						Name:            "沪F9002",
						Status:          "active",
						LifecycleStatus: "operating",
						PlateNo:         "沪F9002",
						CreatedAt:       now,
						UpdatedAt:       now,
					},
					OnlineStatus:     "online",
					MotionStatus:     "moving",
					BoundDeviceCount: 1,
					OpenAlertCount:   0,
				},
			},
			Pagination: repository.Pagination{Page: 1, PageSize: 20, Total: 1, TotalPages: 1},
		},
	}
	rec := serveAssetRequest(t, repo, nil, tenantID, accountID, http.MethodGet, "/api/assets?page=1&page_size=20&keyword=沪F")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	items := data["items"].([]any)
	pagination := data["pagination"].(map[string]any)
	if len(items) != 1 {
		t.Fatalf("expected one asset item, got %#v", items)
	}
	if pagination["total"].(float64) != 1 {
		t.Fatalf("expected total 1, got %#v", pagination)
	}
	if repo.gotWorkspaceFilter.Keyword != "沪F" {
		t.Fatalf("expected keyword filter 沪F, got %#v", repo.gotWorkspaceFilter)
	}
}

func TestAssetHandlerListRejectsOutOfScopeOrganizationFilter(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	visibleOrgID := uuid.New()
	hiddenOrgID := uuid.New()
	repo := &fakeAssetRepository{}

	rec := serveAssetRequestWithScope(t, repo, nil, &repository.AccountScope{
		TenantID:        tenantID,
		OrganizationIDs: []uuid.UUID{visibleOrgID},
	}, tenantID, accountID, http.MethodGet, "/api/assets?organization_id="+hiddenOrgID.String())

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
	if repo.workspaceCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", repo.workspaceCalls)
	}
}

func TestAssetHandlerListRejectsInvalidSort(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeAssetRepository{}

	rec := serveAssetRequest(t, repo, nil, tenantID, accountID, http.MethodGet, "/api/assets?sort=raw_sql:desc")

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
	if repo.workspaceCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", repo.workspaceCalls)
	}
}

func TestAssetHandlerGetTrack(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	from := time.Date(2026, 7, 6, 8, 0, 0, 0, time.UTC)
	telemetry := &fakeTelemetryRepository{
		assetTrack: []repository.TelemetryRecord{
			{
				AssetID:    &assetID,
				DeviceUUID: &deviceID,
				DeviceID:   "013800001004",
				TenantID:   tenantID.String(),
				Ts:         from.Add(10 * time.Minute),
				Lat:        31.2304,
				Lng:        121.4737,
				Speed:      36.5,
				Heading:    88,
			},
		},
	}
	rec := serveAssetRequest(t, &fakeAssetRepository{
		detail: &repository.AssetDetail{
			Asset: repository.VehicleAsset{ID: assetID, TenantID: tenantID},
		},
	}, telemetry, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String()+"/track?from="+from.Format(time.RFC3339)+"&to="+from.Add(time.Hour).Format(time.RFC3339))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	points := body["data"].([]any)
	if len(points) != 1 {
		t.Fatalf("expected one track point, got %#v", points)
	}
}

func TestAssetHandlerGetTrackReturnsNotFoundForOutOfScopeAsset(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	hiddenOrgID := uuid.New()
	visibleOrgID := uuid.New()
	from := time.Date(2026, 7, 6, 8, 0, 0, 0, time.UTC)
	assetRepo := &fakeAssetRepository{
		detail: &repository.AssetDetail{
			Asset: repository.VehicleAsset{ID: assetID, TenantID: tenantID, OrgID: &hiddenOrgID},
		},
	}
	telemetry := &fakeTelemetryRepository{}

	rec := serveAssetRequestWithScope(t, assetRepo, telemetry, &repository.AccountScope{
		TenantID:        tenantID,
		OrganizationIDs: []uuid.UUID{visibleOrgID},
	}, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String()+"/track?from="+from.Format(time.RFC3339)+"&to="+from.Add(time.Hour).Format(time.RFC3339))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	if telemetry.listAssetTrackCalls != 0 {
		t.Fatalf("expected telemetry not to be queried for out-of-scope asset, got %d calls", telemetry.listAssetTrackCalls)
	}
	if assetRepo.getVehicleByIDCalls != 1 {
		t.Fatalf("expected minimal asset lookup, got %d calls", assetRepo.getVehicleByIDCalls)
	}
	if assetRepo.gotScopedDetailScope != nil {
		t.Fatalf("expected track precheck not to hydrate full detail, got scope %#v", assetRepo.gotScopedDetailScope)
	}
}

func TestAssetHandlerGetTrackReturnsNotFoundForMissingAsset(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	from := time.Date(2026, 7, 6, 8, 0, 0, 0, time.UTC)
	assetRepo := &fakeAssetRepository{}
	telemetry := &fakeTelemetryRepository{}

	rec := serveAssetRequest(t, assetRepo, telemetry, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String()+"/track?from="+from.Format(time.RFC3339)+"&to="+from.Add(time.Hour).Format(time.RFC3339))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "common.not_found" || errBody["message"] != "Asset not found" {
		t.Fatalf("unexpected error payload: %#v", errBody)
	}
	if telemetry.listAssetTrackCalls != 0 {
		t.Fatalf("expected telemetry not to be queried for missing asset, got %d calls", telemetry.listAssetTrackCalls)
	}
}

func TestAssetHandlerGetTrackReturnsInternalErrorForAssetLookupFailure(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	from := time.Date(2026, 7, 6, 8, 0, 0, 0, time.UTC)
	assetRepo := &fakeAssetRepository{
		vehicleErr: errors.New("database unavailable"),
	}
	telemetry := &fakeTelemetryRepository{}

	rec := serveAssetRequest(t, assetRepo, telemetry, tenantID, accountID, http.MethodGet, "/api/assets/"+assetID.String()+"/track?from="+from.Format(time.RFC3339)+"&to="+from.Add(time.Hour).Format(time.RFC3339))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "common.internal_error" || errBody["message"] != "Failed to load asset" {
		t.Fatalf("unexpected error payload: %#v", errBody)
	}
	if telemetry.listAssetTrackCalls != 0 {
		t.Fatalf("expected telemetry not to be queried on asset lookup failure, got %d calls", telemetry.listAssetTrackCalls)
	}
}

func serveAssetRequest(t *testing.T, assets repository.AssetRepository, telemetry repository.TelemetryRepository, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAssetRequestWithScope(t, assets, telemetry, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, method, path)
}

func serveAssetRequestWithScope(t *testing.T, assets repository.AssetRepository, telemetry repository.TelemetryRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAssetRequestWithRepositories(t, &repository.Repositories{Assets: assets, Telemetry: telemetry, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, tenantID, accountID, method, path)
}

func serveAssetRequestWithRepositories(t *testing.T, repos *repository.Repositories, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "asset-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewAssetHandler(repos, nil)
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "asset-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/assets", h.List)
	router.Get("/api/assets/{id}", h.Get)
	router.Get("/api/assets/{id}/track", h.GetTrack)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeAssetRepository struct {
	vehicles             []*repository.VehicleAsset
	detail               *repository.AssetDetail
	workspaceResult      *repository.PagedResult[repository.AssetListItem]
	gotWorkspaceFilter   repository.AssetListFilter
	gotWorkspaceScope    *repository.AccountScope
	workspaceCalls       int
	scopedDetailErr      error
	vehicleErr           error
	getVehicleByIDCalls  int
	gotListScope         *repository.AccountScope
	gotScopedDetailScope *repository.AccountScope
}

func (r *fakeAssetRepository) ListVehicles(ctx context.Context, tenantID uuid.UUID, fleetID *uuid.UUID) ([]*repository.VehicleAsset, error) {
	return r.vehicles, nil
}

func (r *fakeAssetRepository) ListVehiclesScoped(ctx context.Context, tenantID uuid.UUID, orgID *uuid.UUID, scope *repository.AccountScope) ([]*repository.VehicleAsset, error) {
	r.gotListScope = scope
	return r.vehicles, nil
}

func (r *fakeAssetRepository) ListVehiclesWorkspace(ctx context.Context, tenantID uuid.UUID, filter repository.AssetListFilter, scope *repository.AccountScope) (*repository.PagedResult[repository.AssetListItem], error) {
	r.workspaceCalls++
	r.gotWorkspaceFilter = filter
	r.gotWorkspaceScope = scope
	if r.workspaceResult != nil {
		return r.workspaceResult, nil
	}
	items := make([]repository.AssetListItem, 0, len(r.vehicles))
	for _, vehicle := range r.vehicles {
		items = append(items, repository.AssetListItem{VehicleAsset: *vehicle})
	}
	return &repository.PagedResult[repository.AssetListItem]{
		Items:      items,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(items)),
	}, nil
}

func (r *fakeAssetRepository) GetVehicleByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*repository.VehicleAsset, error) {
	r.getVehicleByIDCalls++
	if r.vehicleErr != nil {
		return nil, r.vehicleErr
	}
	if r.detail == nil {
		return nil, repository.ErrNotFound
	}
	return &r.detail.Asset, nil
}

func (r *fakeAssetRepository) GetDetail(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*repository.AssetDetail, error) {
	return r.detail, nil
}

func (r *fakeAssetRepository) GetDetailScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *repository.AccountScope) (*repository.AssetDetail, error) {
	r.gotScopedDetailScope = scope
	if r.scopedDetailErr != nil {
		return nil, r.scopedDetailErr
	}
	if r.detail == nil {
		return nil, repository.ErrNotFound
	}
	return r.detail, nil
}

func (r *fakeAssetRepository) CreateVehicle(ctx context.Context, vehicle *repository.VehicleAsset) error {
	return nil
}

func (r *fakeAssetRepository) UpdateVehicle(ctx context.Context, vehicle *repository.VehicleAsset) error {
	return nil
}

func (r *fakeAssetRepository) ArchiveVehicle(ctx context.Context, id uuid.UUID) error {
	return nil
}

type fakeTelemetryRepository struct {
	assetTrack          []repository.TelemetryRecord
	listAssetTrackCalls int
}

func (r *fakeTelemetryRepository) Insert(ctx context.Context, tel *protocol.NormalizedTelemetry) error {
	return nil
}

func (r *fakeTelemetryRepository) InsertWithTenant(ctx context.Context, tel *protocol.NormalizedTelemetry, tenantID string) error {
	return nil
}

func (r *fakeTelemetryRepository) InsertObservation(ctx context.Context, observation *repository.TelemetryObservation) error {
	return nil
}

func (r *fakeTelemetryRepository) GetLatest(ctx context.Context, deviceID string) (*repository.TelemetryRecord, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeTelemetryRepository) GetLatestWithTenant(ctx context.Context, deviceID, tenantID string) (*repository.TelemetryRecord, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeTelemetryRepository) GetLatestByDeviceID(ctx context.Context, tenantID, deviceID uuid.UUID) (*repository.TelemetryRecord, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeTelemetryRepository) GetTrack(ctx context.Context, deviceID string, from, to time.Time) ([]repository.TelemetryRecord, error) {
	return nil, nil
}

func (r *fakeTelemetryRepository) GetTrackWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) ([]repository.TelemetryRecord, error) {
	return nil, nil
}

func (r *fakeTelemetryRepository) ListAssetTrack(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, from, to time.Time) ([]repository.TelemetryRecord, error) {
	r.listAssetTrackCalls++
	return r.assetTrack, nil
}

func (r *fakeTelemetryRepository) GetStats(ctx context.Context, deviceID string, from, to time.Time) (*repository.TelemetryStats, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeTelemetryRepository) GetStatsWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) (*repository.TelemetryStats, error) {
	return nil, repository.ErrNotFound
}
