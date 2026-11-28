package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
	if channels, ok := payload["media_channels"].([]any); !ok || len(channels) != 0 {
		t.Fatalf("expected empty media_channels array, got %#v", payload["media_channels"])
	}
	if _, ok := payload["bound_asset"]; !ok {
		t.Fatal("expected bound_asset field")
	}
}

func TestDeviceHandlerEnrichesDetailMediaChannels(t *testing.T) {
	tenantID := uuid.New()
	deviceID := uuid.New()
	componentID := uuid.New()
	mediaRepo := &fakeMediaRepository{channels: []*repository.MediaChannel{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			DeviceID:      deviceID,
			ComponentID:   &componentID,
			ComponentName: "Front Camera Component",
			ChannelNo:     "CH1",
			Name:          "Front Camera",
			ChannelType:   "front_camera",
			Status:        "active",
		},
		{
			ID:          uuid.New(),
			TenantID:    tenantID,
			DeviceID:    deviceID,
			ChannelNo:   "CH2",
			Name:        "Cabin Camera",
			ChannelType: "cabin_camera",
			Status:      "inactive",
		},
	}}
	handler := NewDeviceHandler(&repository.Repositories{Media: mediaRepo}, nil)
	device := &repository.Device{ID: deviceID, TenantUUID: tenantID, TenantID: tenantID.String()}

	if err := handler.enrichDeviceMediaChannels(context.Background(), device); err != nil {
		t.Fatalf("enrichDeviceMediaChannels returned error: %v", err)
	}
	if mediaRepo.gotChannelTenantID != tenantID || mediaRepo.gotChannelDeviceID != deviceID {
		t.Fatalf("unexpected media channel query tenant=%s device=%s", mediaRepo.gotChannelTenantID, mediaRepo.gotChannelDeviceID)
	}
	if len(device.MediaChannels) != 2 {
		t.Fatalf("expected two media channels, got %#v", device.MediaChannels)
	}

	response := newDeviceResponse(device)
	if len(response.MediaChannels) != 2 {
		t.Fatalf("expected two response media channels, got %#v", response.MediaChannels)
	}
	if response.MediaChannels[0].ChannelNo != "CH1" || response.MediaChannels[0].ComponentID == nil || *response.MediaChannels[0].ComponentID != componentID.String() {
		t.Fatalf("unexpected first media channel response: %#v", response.MediaChannels[0])
	}
	if response.MediaChannels[1].ChannelNo != "CH2" || response.MediaChannels[1].Status != "inactive" {
		t.Fatalf("unexpected second media channel response: %#v", response.MediaChannels[1])
	}
}

func TestDeviceHandlerEnrichMediaChannelsKeepsEmptyArray(t *testing.T) {
	tenantID := uuid.New()
	deviceID := uuid.New()
	handler := NewDeviceHandler(&repository.Repositories{Media: &fakeMediaRepository{}}, nil)
	device := &repository.Device{ID: deviceID, TenantUUID: tenantID, TenantID: tenantID.String()}

	if err := handler.enrichDeviceMediaChannels(context.Background(), device); err != nil {
		t.Fatalf("enrichDeviceMediaChannels returned error: %v", err)
	}
	if device.MediaChannels == nil || len(device.MediaChannels) != 0 {
		t.Fatalf("expected empty media channel slice, got %#v", device.MediaChannels)
	}
}

func TestDeviceHandlerCreateWritesAudit(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	devices := &fakeDeviceRepository{}
	audits := &fakeAuditRepository{}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices: devices,
		Audits:  audits,
		Orgs:    &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/devices", `{"name":"Audit GPS","model_code":"demo-jtt808-tracker","protocol_hint":"jtt808"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(audits.writes) != 1 || audits.writes[0].action != "device.created" || audits.writes[0].resourceType != "device" {
		t.Fatalf("expected device.created audit, got %#v", audits.writes)
	}
	if audits.writes[0].after["name"] != "Audit GPS" {
		t.Fatalf("expected device name in audit after data, got %#v", audits.writes[0].after)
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

func TestDeviceHandlerGetIncludesRuntimeAndLatestTelemetry(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	ts := time.Now().UTC().Add(-3 * time.Minute)
	receivedAt := ts.Add(4 * time.Second)
	temperature := 21.5
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Runtime Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		runtime: repository.BuildRuntimeSummary(repository.RuntimeSummaryInput{
			LatestTelemetryAt: &ts,
			LastReceivedAt:    &receivedAt,
			RequiresPosition:  true,
			HasPosition:       true,
			SourceDeviceID:    &deviceID,
			SourceDeviceName:  "Runtime Device",
		}),
		latestTelemetry: &repository.TelemetryRecord{
			DeviceID:    "013800001888",
			DeviceUUID:  &deviceID,
			Ts:          ts,
			Lat:         31.2304,
			Lng:         121.4737,
			Speed:       55.5,
			Heading:     120,
			Altitude:    9,
			Ignition:    true,
			Odometer:    4567.8,
			Temperature: &temperature,
			RawProtocol: "jtt808",
			TenantID:    tenantID.String(),
		},
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.loadRuntimeCalls != 1 {
		t.Fatalf("expected LoadRuntime to be called once, got %d", devices.loadRuntimeCalls)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	runtime := data["runtime"].(map[string]any)
	if runtime["freshness_status"] != string(repository.RuntimeFreshnessFresh) {
		t.Fatalf("expected fresh runtime, got %#v", runtime)
	}
	latestTelemetry := data["latest_telemetry"].(map[string]any)
	if latestTelemetry["speed"] != 55.5 {
		t.Fatalf("expected latest telemetry speed, got %#v", latestTelemetry)
	}
	if latestTelemetry["temperature"] != temperature {
		t.Fatalf("expected latest telemetry temperature, got %#v", latestTelemetry)
	}
}

func TestDeviceHandlerGetLoadRuntimeError(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Runtime Error Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		loadRuntimeErr: errors.New("runtime failed"),
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "common.internal_error" || errBody["message"] != "Failed to load device runtime" {
		t.Fatalf("unexpected error body: %#v", errBody)
	}
}

func TestDeviceHandlerUpdateRejectsRuntimeStatus(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Status Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
	}

	rec := serveDeviceRequestWithBody(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodPut, "/api/devices/"+deviceID.String(), `{"status":"offline"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.updateCalls != 0 {
		t.Fatalf("expected update not called, got %d", devices.updateCalls)
	}
}

func TestDeviceHandlerCreateIdentity(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Identity Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
	}

	rec := serveDeviceRequestWithBody(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodPost, "/api/devices/"+deviceID.String()+"/identities", `{"identity_type":"terminal_id","raw_value":"013800001999"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.createdIdentity == nil {
		t.Fatal("expected identity to be created")
	}
	if devices.createdIdentity.Protocol != "jtt808" || devices.createdIdentity.IdentityType != "terminal_id" || devices.createdIdentity.RawValue != "013800001999" {
		t.Fatalf("unexpected identity: %#v", devices.createdIdentity)
	}
}

func TestDeviceHandlerCreateComponent(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "MDVR",
			Status:          "active",
			LifecycleStatus: "installed",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices: devices,
		Orgs:    &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/devices/"+deviceID.String()+"/components", `{"component_type":"media_channel","channel_no":"CH9","name":"Rear Camera","semantic_type":"rear_camera","status":"active"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.createdComponent == nil || devices.createdComponent.ChannelNo != "CH9" || devices.createdComponent.SemanticType != "rear_camera" {
		t.Fatalf("unexpected created component: %#v", devices.createdComponent)
	}
}

func TestDeviceHandlerCreateMediaChannel(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	componentID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "MDVR",
			Status:          "active",
			LifecycleStatus: "installed",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		createdComponent: &repository.DeviceComponent{
			ID:            componentID,
			TenantID:      tenantID,
			DeviceID:      deviceID,
			ComponentType: "media_channel",
			ChannelNo:     "CH9",
			Name:          "Rear Camera",
			SemanticType:  "rear_camera",
			Status:        "active",
		},
	}
	media := &fakeMediaRepository{}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices: devices,
		Media:   media,
		Orgs:    &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/devices/"+deviceID.String()+"/media-channels", `{"component_id":"`+componentID.String()+`","channel_no":"CH9","name":"Rear Stream","channel_type":"rear_camera","status":"active"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(media.channels) != 1 || media.channels[0].ChannelNo != "CH9" || media.channels[0].ComponentID == nil || *media.channels[0].ComponentID != componentID {
		t.Fatalf("unexpected created media channel: %#v", media.channels)
	}
}

func TestDeviceHandlerCreateMediaChannelRejectsForeignComponent(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	componentID := uuid.New()
	foreignComponentID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "MDVR",
			Status:          "active",
			LifecycleStatus: "installed",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		createdComponent: &repository.DeviceComponent{
			ID:            componentID,
			TenantID:      tenantID,
			DeviceID:      deviceID,
			ComponentType: "media_channel",
			ChannelNo:     "CH1",
			Name:          "Front Camera",
			SemanticType:  "front_camera",
			Status:        "active",
		},
	}
	media := &fakeMediaRepository{}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices: devices,
		Media:   media,
		Orgs:    &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/devices/"+deviceID.String()+"/media-channels", `{"component_id":"`+foreignComponentID.String()+`","channel_no":"CH9","name":"Rear Stream","channel_type":"rear_camera","status":"active"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(media.channels) != 0 {
		t.Fatalf("expected no created media channels, got %#v", media.channels)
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

func TestDeviceHandlerDirectDeviceScopeDoesNotExposeOutOfScopeLatestTelemetryAssetID(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	ts := time.Now().UTC().Add(-3 * time.Minute)
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Direct Runtime Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		boundAsset: &repository.BoundAssetSummary{
			ID:        assetID,
			AssetType: "vehicle",
			Code:      "out-of-scope-asset",
			Name:      "Out Of Scope Asset",
		},
		runtime: repository.BuildRuntimeSummary(repository.RuntimeSummaryInput{
			LatestTelemetryAt: &ts,
			LastReceivedAt:    &ts,
			RequiresPosition:  true,
			HasPosition:       true,
			SourceDeviceID:    &deviceID,
			SourceDeviceName:  "Direct Runtime Device",
		}),
		latestTelemetry: &repository.TelemetryRecord{
			DeviceID:    "013800001889",
			AssetID:     &assetID,
			DeviceUUID:  &deviceID,
			Ts:          ts,
			Lat:         31.2304,
			Lng:         121.4737,
			Speed:       38.5,
			RawProtocol: "jtt808",
			TenantID:    tenantID.String(),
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
	latestTelemetry := data["latest_telemetry"].(map[string]any)
	if _, ok := latestTelemetry["asset_id"]; ok {
		t.Fatalf("expected out-of-scope latest telemetry asset_id to be omitted, got %#v", latestTelemetry)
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

func TestDeviceHandlerListPassesOnlineStatusFilter(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	devices := &fakeDeviceRepository{}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices?online_status=offline")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.gotListFilter.OnlineStatus != "offline" {
		t.Fatalf("expected online_status filter offline, got %q", devices.gotListFilter.OnlineStatus)
	}
	if devices.gotListFilter.Status != "" {
		t.Fatalf("online_status must not populate record status filter, got %q", devices.gotListFilter.Status)
	}
}

func TestDeviceHandlerListRejectsInvalidOnlineStatus(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	devices := &fakeDeviceRepository{}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices?online_status=sideways")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if code := body["error"].(map[string]any)["code"]; code != "device.invalid_online_status" {
		t.Fatalf("expected device.invalid_online_status, got %#v", code)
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

func TestDeviceHandlerUpdateOutOfScopeDeviceReturnsNotFound(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Out Of Scope Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		scopedGetErr: repository.ErrNotFound,
	}

	rec := serveDeviceRequestWithBody(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}, tenantID, accountID, http.MethodPut, "/api/devices/"+deviceID.String(), `{"name":"Should Not Update"}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.updateCalls != 0 {
		t.Fatalf("expected Update not to be called, got %d calls", devices.updateCalls)
	}
	if devices.gotScopedGetScope == nil {
		t.Fatal("expected scoped get to receive account scope")
	}
}

func TestDeviceHandlerDeleteOutOfScopeDeviceReturnsNotFound(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Out Of Scope Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       time.Now().UTC(),
			UpdatedAt:       time.Now().UTC(),
		},
		scopedGetErr: repository.ErrNotFound,
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}, tenantID, accountID, http.MethodDelete, "/api/devices/"+deviceID.String())

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	if devices.deleteCalls != 0 {
		t.Fatalf("expected Delete not to be called, got %d calls", devices.deleteCalls)
	}
	if devices.gotScopedGetScope == nil {
		t.Fatal("expected scoped get to receive account scope")
	}
}

func TestDeviceHandlerBindAssetReplacesTargetPrimaryBinding(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	oldDeviceID := uuid.New()
	assetID := uuid.New()
	oldBindingID := uuid.New()
	now := time.Now().UTC()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Replacement Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       now,
			UpdatedAt:       now,
		},
		boundAsset: &repository.BoundAssetSummary{ID: assetID, AssetType: "vehicle", Code: "A1002", Name: "沪A1002"},
	}
	bindings := &fakeAssetDeviceBindingRepository{
		targetBindings: []*repository.AssetDeviceBinding{
			{
				ID:            oldBindingID,
				TenantID:      tenantID,
				AssetID:       assetID,
				DeviceID:      oldDeviceID,
				BindingRole:   "primary_tracker",
				Status:        "active",
				EffectiveFrom: now.Add(-time.Hour),
			},
		},
	}
	audits := &fakeAuditRepository{}
	assets := &fakeAssetRepository{
		detail: &repository.AssetDetail{
			Asset: repository.VehicleAsset{
				ID:       assetID,
				TenantID: tenantID,
				Code:     "A1002",
				Name:     "沪A1002",
				Status:   "active",
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices:  devices,
		Assets:   assets,
		Bindings: bindings,
		Audits:   audits,
		Orgs:     &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/devices/"+deviceID.String()+"/asset-binding", `{"asset_id":"`+assetID.String()+`"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(bindings.endedIDs) != 1 || bindings.endedIDs[0] != oldBindingID {
		t.Fatalf("expected old target binding to be ended, got %#v", bindings.endedIDs)
	}
	if bindings.bound == nil {
		t.Fatal("expected replacement binding to be created")
	}
	if bindings.bound.AssetID != assetID || bindings.bound.DeviceID != deviceID || bindings.bound.BindingRole != "primary_tracker" {
		t.Fatalf("unexpected created binding: %#v", bindings.bound)
	}
	if assets.gotScopedDetailScope != scope {
		t.Fatal("expected asset lookup to use account scope")
	}
	if len(audits.writes) != 2 {
		t.Fatalf("expected end and create audit writes, got %#v", audits.writes)
	}
	if audits.writes[0].action != "asset_device_binding.ended" || audits.writes[1].action != "asset_device_binding.created" {
		t.Fatalf("unexpected audit actions: %#v", audits.writes)
	}
}

func TestDeviceHandlerBindAssetUsesRequestedBindingRole(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	now := time.Now().UTC()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Video Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       now,
			UpdatedAt:       now,
		},
		boundAsset: &repository.BoundAssetSummary{ID: assetID, AssetType: "vehicle", Code: "A1002", Name: "沪A1002"},
	}
	bindings := &fakeAssetDeviceBindingRepository{}
	audits := &fakeAuditRepository{}
	assets := &fakeAssetRepository{
		detail: &repository.AssetDetail{Asset: repository.VehicleAsset{ID: assetID, TenantID: tenantID, Code: "A1002", Name: "沪A1002", Status: "active"}},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices: devices, Assets: assets, Bindings: bindings, Audits: audits, Orgs: &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/devices/"+deviceID.String()+"/asset-binding", `{"asset_id":"`+assetID.String()+`","binding_role":"video_device"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if bindings.bound == nil || bindings.bound.BindingRole != "video_device" {
		t.Fatalf("expected video_device binding, got %#v", bindings.bound)
	}
	if len(bindings.endedIDs) != 0 {
		t.Fatalf("expected no target primary replacement for video role, got %#v", bindings.endedIDs)
	}
	if len(audits.writes) != 1 || audits.writes[0].action != "asset_device_binding.created" || audits.writes[0].after["binding_role"] != "video_device" {
		t.Fatalf("expected created audit for video binding, got %#v", audits.writes)
	}
}

func TestDeviceHandlerUnbindAssetEndsActiveBinding(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	bindingID := uuid.New()
	now := time.Now().UTC()
	devices := &fakeDeviceRepository{
		byID: &repository.Device{
			ID:              deviceID,
			TenantUUID:      tenantID,
			TenantID:        tenantID.String(),
			Name:            "Bound Device",
			Status:          "active",
			LifecycleStatus: "installed",
			ProtocolHint:    "jtt808",
			CreatedAt:       now,
			UpdatedAt:       now,
		},
	}
	bindings := &fakeAssetDeviceBindingRepository{activeByDevice: &repository.AssetDeviceBinding{
		ID:            bindingID,
		TenantID:      tenantID,
		AssetID:       assetID,
		DeviceID:      deviceID,
		BindingRole:   "primary_tracker",
		Status:        "active",
		EffectiveFrom: now.Add(-time.Hour),
	}}
	audits := &fakeAuditRepository{}
	assets := &fakeAssetRepository{
		detail: &repository.AssetDetail{Asset: repository.VehicleAsset{ID: assetID, TenantID: tenantID, Code: "A1002", Name: "沪A1002", Status: "active"}},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveDeviceRequestWithRepositories(t, &repository.Repositories{
		Devices: devices, Assets: assets, Bindings: bindings, Audits: audits, Orgs: &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodDelete, "/api/devices/"+deviceID.String()+"/asset-binding", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(bindings.endedIDs) != 1 || bindings.endedIDs[0] != bindingID {
		t.Fatalf("expected active binding to be ended, got %#v", bindings.endedIDs)
	}
	if len(audits.writes) != 1 || audits.writes[0].action != "asset_device_binding.ended" || audits.writes[0].resourceID != bindingID {
		t.Fatalf("expected ended audit for binding, got %#v", audits.writes)
	}
}

func serveDeviceRequest(t *testing.T, devices repository.DeviceRepository, telemetry repository.TelemetryRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	return serveDeviceRequestWithBody(t, devices, telemetry, scope, tenantID, accountID, method, path, "")
}

func serveDeviceRequestWithBody(t *testing.T, devices repository.DeviceRepository, telemetry repository.TelemetryRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "device-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewDeviceHandler(&repository.Repositories{Devices: devices, Telemetry: telemetry, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "device-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/devices", h.List)
	router.Get("/api/devices/{id}", h.Get)
	router.Get("/api/devices/{id}/location", h.GetLocation)
	router.Get("/api/devices/{id}/track", h.GetTrack)
	router.Get("/api/devices/{id}/stats", h.GetStats)
	router.Get("/api/devices/{id}/identities", h.ListIdentities)
	router.Post("/api/devices/{id}/identities", h.CreateIdentity)
	router.Get("/api/devices/{id}/components", h.ListComponents)
	router.Put("/api/devices/{id}", h.Update)
	router.Delete("/api/devices/{id}", h.Delete)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

func serveDeviceRequestWithRepositories(t *testing.T, repos *repository.Repositories, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "device-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewDeviceHandler(repos, nil)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "device-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Post("/api/devices", h.Create)
	router.Post("/api/devices/{id}/asset-binding", h.BindAsset)
	router.Delete("/api/devices/{id}/asset-binding", h.UnbindAsset)
	router.Post("/api/devices/{id}/components", h.CreateComponent)
	router.Post("/api/devices/{id}/media-channels", h.CreateMediaChannel)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeDeviceRepository struct {
	byID               *repository.Device
	boundAsset         *repository.BoundAssetSummary
	runtime            repository.RuntimeSummary
	latestTelemetry    *repository.TelemetryRecord
	loadRuntimeErr     error
	loadRuntimeCalls   int
	scopedGetErr       error
	scopedList         []*repository.Device
	gotScopedGetScope  *repository.AccountScope
	gotListScope       *repository.AccountScope
	gotListFilter      repository.DeviceListFilter
	workspaceListCalls int
	updateCalls        int
	deleteCalls        int
	createdIdentity    *repository.DeviceIdentity
	createdComponent   *repository.DeviceComponent
}

func (r *fakeDeviceRepository) Create(ctx context.Context, d *repository.Device) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	if d.TenantUUID == uuid.Nil {
		if parsed, err := uuid.Parse(d.TenantID); err == nil {
			d.TenantUUID = parsed
		}
	}
	if d.Status == "" {
		d.Status = "active"
	}
	if d.LifecycleStatus == "" {
		d.LifecycleStatus = "installed"
	}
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
	if r.createdIdentity != nil {
		return []*repository.DeviceIdentity{r.createdIdentity}, nil
	}
	return []*repository.DeviceIdentity{}, nil
}

func (r *fakeDeviceRepository) CreateIdentity(ctx context.Context, identity *repository.DeviceIdentity) error {
	r.createdIdentity = identity
	if identity.ID == uuid.Nil {
		identity.ID = uuid.New()
	}
	if identity.Status == "" {
		identity.Status = "verified"
	}
	return nil
}

func (r *fakeDeviceRepository) ListComponents(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*repository.DeviceComponent, error) {
	if r.createdComponent != nil {
		return []*repository.DeviceComponent{r.createdComponent}, nil
	}
	return []*repository.DeviceComponent{}, nil
}

func (r *fakeDeviceRepository) CreateComponent(ctx context.Context, component *repository.DeviceComponent) error {
	r.createdComponent = component
	if component.ID == uuid.Nil {
		component.ID = uuid.New()
	}
	if component.Status == "" {
		component.Status = "active"
	}
	return nil
}

func (r *fakeDeviceRepository) GetBoundAsset(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*repository.BoundAssetSummary, error) {
	if r.boundAsset != nil {
		return r.boundAsset, nil
	}
	return nil, repository.ErrNotFound
}

func (r *fakeDeviceRepository) LoadRuntime(ctx context.Context, tenantID uuid.UUID, device *repository.Device) error {
	r.loadRuntimeCalls++
	if r.loadRuntimeErr != nil {
		return r.loadRuntimeErr
	}
	device.Runtime = r.runtime
	device.LatestTelemetry = r.latestTelemetry
	return nil
}

func (r *fakeDeviceRepository) LoadDiagnostics(ctx context.Context, tenantID uuid.UUID, device *repository.Device) error {
	device.Diagnostics = repository.DeviceDiagnostics{
		PlatformDeviceID:  device.ID.String(),
		PreferredProtocol: device.ProtocolHint,
		OnlineStatus:      "unknown",
	}
	return nil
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
	r.gotListFilter = filter
	return &repository.PagedResult[*repository.Device]{
		Items:      r.scopedList,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(r.scopedList)),
	}, nil
}

func (r *fakeDeviceRepository) Update(ctx context.Context, d *repository.Device) error {
	r.updateCalls++
	return nil
}

func (r *fakeDeviceRepository) UpdateStatusByIMEI(ctx context.Context, imei string, status string) error {
	return nil
}

func (r *fakeDeviceRepository) UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error {
	return nil
}

func (r *fakeDeviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.deleteCalls++
	return nil
}

type fakeAssetDeviceBindingRepository struct {
	activeByDevice *repository.AssetDeviceBinding
	targetBindings []*repository.AssetDeviceBinding
	endedIDs       []uuid.UUID
	bound          *repository.AssetDeviceBinding
}

func (r *fakeAssetDeviceBindingRepository) GetActiveByDevice(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*repository.AssetDeviceBinding, error) {
	if r.activeByDevice == nil {
		return nil, repository.ErrNotFound
	}
	return r.activeByDevice, nil
}

func (r *fakeAssetDeviceBindingRepository) GetActiveByAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) ([]*repository.AssetDeviceBinding, error) {
	return r.targetBindings, nil
}

func (r *fakeAssetDeviceBindingRepository) Bind(ctx context.Context, binding *repository.AssetDeviceBinding) error {
	r.bound = binding
	return nil
}

func (r *fakeAssetDeviceBindingRepository) End(ctx context.Context, tenantID uuid.UUID, bindingID uuid.UUID, endedAt time.Time) error {
	r.endedIDs = append(r.endedIDs, bindingID)
	return nil
}

var _ repository.TelemetryRepository = (*fakeTelemetryRepository)(nil)
var _ = protocol.NormalizedTelemetry{}

func TestDeviceHandlerListIncludesLatestTelemetryAt(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	ts := time.Now().UTC().Add(-time.Minute).Truncate(time.Second)
	devices := &fakeDeviceRepository{
		scopedList: []*repository.Device{
			{ID: uuid.New(), TenantUUID: tenantID, TenantID: tenantID.String(), Name: "Reported", Status: "active", LifecycleStatus: "installed", LatestTelemetryAt: &ts},
			{ID: uuid.New(), TenantUUID: tenantID, TenantID: tenantID.String(), Name: "Silent", Status: "active", LifecycleStatus: "installed"},
		},
	}

	rec := serveDeviceRequest(t, devices, &fakeTelemetryRepository{}, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/devices")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	items := body["data"].(map[string]any)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected two devices, got %d", len(items))
	}
	reported := items[0].(map[string]any)
	if reported["latest_telemetry_at"] != ts.Format(time.RFC3339Nano) {
		t.Fatalf("expected latest_telemetry_at %s, got %#v", ts.Format(time.RFC3339Nano), reported["latest_telemetry_at"])
	}
	silent := items[1].(map[string]any)
	value, present := silent["latest_telemetry_at"]
	if !present || value != nil {
		t.Fatalf("expected explicit null latest_telemetry_at for silent device, got present=%v value=%#v", present, value)
	}
}
