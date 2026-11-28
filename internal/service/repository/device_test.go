package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDeviceRepositoryResolveIdentity(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	slug := "device-identity-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Identity Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', ' 013800001001 ', '013800001001', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}

	repo := NewDeviceRepository(db)
	resolved, err := repo.ResolveIdentity(ctx, tenantID, "jtt808", "terminal_id", "013800001001")
	if err != nil {
		t.Fatalf("ResolveIdentity returned error: %v", err)
	}
	if resolved.Device.ID != deviceID {
		t.Fatalf("expected device id %s, got %s", deviceID, resolved.Device.ID)
	}
	if resolved.Identity.ID != identityID {
		t.Fatalf("expected identity id %s, got %s", identityID, resolved.Identity.ID)
	}
}

func TestDeviceRepositoryListIdentities(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	slug := "device-identities-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Identity List Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'imei', '867725001122334', '867725001122334', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}

	repo := NewDeviceRepository(db)
	identities, err := repo.ListIdentities(ctx, tenantID, deviceID)
	if err != nil {
		t.Fatalf("ListIdentities returned error: %v", err)
	}
	if len(identities) != 1 {
		t.Fatalf("expected 1 identity, got %d", len(identities))
	}
	if identities[0].ID != identityID || identities[0].IdentityType != "imei" {
		t.Fatalf("unexpected identity: %#v", identities[0])
	}
}

func TestDeviceRepositoryListComponents(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	componentID := uuid.New()
	slug := "device-component-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "MDVR Device", "demo-mdvr", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_components (id, tenant_id, device_id, component_type, channel_no, name, semantic_type, bus_type, direction, status)
		VALUES ($1, $2, $3, 'media_channel', 'CH1', '前向摄像头', 'front_camera', 'internal', 'input', 'active')`,
		componentID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed component: %v", err)
	}

	repo := NewDeviceRepository(db)
	components, err := repo.ListComponents(ctx, tenantID, deviceID)
	if err != nil {
		t.Fatalf("ListComponents returned error: %v", err)
	}
	if len(components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(components))
	}
	if components[0].ID != componentID {
		t.Fatalf("expected component id %s, got %s", componentID, components[0].ID)
	}
	if components[0].ChannelNo != "CH1" || components[0].SemanticType != "front_camera" {
		t.Fatalf("unexpected component: %#v", components[0])
	}
}

func TestDeviceRepositoryCreateComponent(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	slug := "device-component-create-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "MDVR Device", "demo-mdvr", "jtt808")
	repo := NewDeviceRepository(db)
	component := &DeviceComponent{
		TenantID:      tenantID,
		DeviceID:      deviceID,
		ComponentType: "sensor_channel",
		ChannelNo:     "IO1",
		Name:          "Door Sensor",
		SemanticType:  "door_sensor",
		BusType:       "io",
		Direction:     "input",
		Status:        "active",
	}
	if err := repo.CreateComponent(ctx, component); err != nil {
		t.Fatalf("CreateComponent returned error: %v", err)
	}
	components, err := repo.ListComponents(ctx, tenantID, deviceID)
	if err != nil {
		t.Fatalf("ListComponents returned error: %v", err)
	}
	if len(components) != 1 || components[0].ID != component.ID || components[0].ChannelNo != "IO1" {
		t.Fatalf("unexpected created components: %#v", components)
	}
}

func TestDeviceRepositoryGetBoundAsset(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	slug := "device-bound-asset-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Bound Asset Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, '沪A1002', 'vehicle-bound-asset', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (tenant_id, asset_id, device_id, binding_role, status, effective_from)
		VALUES ($1, $2, $3, 'primary_tracker', 'active', NOW() - INTERVAL '1 minute')`,
		tenantID, assetID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	repo := NewDeviceRepository(db)
	asset, err := repo.GetBoundAsset(ctx, tenantID, deviceID, time.Now())
	if err != nil {
		t.Fatalf("GetBoundAsset returned error: %v", err)
	}
	if asset.ID != assetID || asset.AssetType != "vehicle" || asset.Name != "沪A1002" {
		t.Fatalf("unexpected asset: %#v", asset)
	}
}

func TestDeviceRepositoryLoadRuntimeFresh(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	slug := "device-runtime-fresh-test-" + tenantID.String()
	ts := time.Now().UTC().Add(-2 * time.Minute).Truncate(time.Microsecond)
	receivedAt := ts.Add(5 * time.Second)
	fuelLevel := 72.5
	temperature := 21.5

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Runtime Device", "demo-jtt808-tracker", "jtt808")
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, nil, "device-runtime-fresh-asset")
	_, err := db.ExecContext(ctx, `
		INSERT INTO telemetry_observations (
			tenant_id, asset_id, device_id, asset_type, device_type,
			protocol, observed_device_id, ts, received_at, ingest_seq,
			position, coord_system, lat, lng, altitude, speed, heading,
			satellites, ignition, odometer, fuel_level, sensor_payload
		)
		VALUES (
			$1, $2, $3, 'vehicle', 'tracker',
			'jtt808', '013800001777', $4, $5, 7,
			ST_SetSRID(ST_MakePoint(121.4737, 31.2304), 4326), 'wgs84',
			31.2304, 121.4737, 8.5, 63.25, 91,
			10, true, 12345.6, $6, $7::jsonb
		)`,
		tenantID, assetID, deviceID, ts, receivedAt, fuelLevel, `{"temperature":21.5}`,
	)
	if err != nil {
		t.Fatalf("seed telemetry observation: %v", err)
	}

	device := &Device{ID: deviceID, TenantUUID: tenantID, TenantID: tenantID.String(), Name: "Runtime Device"}
	repo := NewDeviceRepository(db)
	if err := repo.LoadRuntime(ctx, tenantID, device); err != nil {
		t.Fatalf("LoadRuntime returned error: %v", err)
	}

	if device.LatestTelemetry == nil {
		t.Fatal("expected latest telemetry")
	}
	if device.Runtime.FreshnessStatus != RuntimeFreshnessFresh {
		t.Fatalf("expected fresh runtime, got %#v", device.Runtime)
	}
	if device.LatestTelemetry.Speed != 63.25 {
		t.Fatalf("expected latest telemetry speed 63.25, got %v", device.LatestTelemetry.Speed)
	}
	if device.LatestTelemetry.Temperature == nil || *device.LatestTelemetry.Temperature != temperature {
		t.Fatalf("expected latest telemetry temperature %.1f, got %#v", temperature, device.LatestTelemetry.Temperature)
	}
	if device.LatestTelemetry.AssetID == nil || *device.LatestTelemetry.AssetID != assetID {
		t.Fatalf("expected asset id %s, got %#v", assetID, device.LatestTelemetry.AssetID)
	}
	if device.LatestTelemetry.DeviceUUID == nil || *device.LatestTelemetry.DeviceUUID != deviceID {
		t.Fatalf("expected device uuid %s, got %#v", deviceID, device.LatestTelemetry.DeviceUUID)
	}
	if device.LatestTelemetry.RawProtocol != "jtt808" || device.LatestTelemetry.TenantID != tenantID.String() {
		t.Fatalf("unexpected telemetry identity fields: %#v", device.LatestTelemetry)
	}
	if device.Runtime.LatestTelemetryAt == nil || !device.Runtime.LatestTelemetryAt.Equal(ts) {
		t.Fatalf("expected runtime telemetry timestamp %s, got %#v", ts, device.Runtime.LatestTelemetryAt)
	}
	if device.Runtime.LastReceivedAt == nil || !device.Runtime.LastReceivedAt.Equal(receivedAt) {
		t.Fatalf("expected runtime received timestamp %s, got %#v", receivedAt, device.Runtime.LastReceivedAt)
	}
	if device.Runtime.SourceDeviceID == nil || *device.Runtime.SourceDeviceID != deviceID || device.Runtime.SourceDeviceName != "Runtime Device" {
		t.Fatalf("unexpected source device: %#v", device.Runtime)
	}
}

func TestDeviceRepositoryLoadRuntimePositionMissing(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	slug := "device-runtime-position-" + tenantID.String()
	ts := time.Now().UTC().Add(-2 * time.Minute).Truncate(time.Microsecond)
	receivedAt := ts.Add(5 * time.Second)

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Runtime No Position Device", "demo-jtt808-tracker", "jtt808")
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, nil, "device-runtime-no-position-asset")
	_, err := db.ExecContext(ctx, `
		INSERT INTO telemetry_observations (
			tenant_id, asset_id, device_id, asset_type, device_type,
			protocol, observed_device_id, ts, received_at, ingest_seq,
			speed, heading, ignition
		)
		VALUES (
			$1, $2, $3, 'vehicle', 'tracker',
			'jtt808', '013800001778', $4, $5, 8,
			48.5, 72, true
		)`,
		tenantID, assetID, deviceID, ts, receivedAt,
	)
	if err != nil {
		t.Fatalf("seed telemetry observation without position: %v", err)
	}

	device := &Device{ID: deviceID, TenantUUID: tenantID, TenantID: tenantID.String(), Name: "Runtime No Position Device"}
	repo := NewDeviceRepository(db)
	if err := repo.LoadRuntime(ctx, tenantID, device); err != nil {
		t.Fatalf("LoadRuntime returned error: %v", err)
	}

	if device.LatestTelemetry != nil {
		t.Fatalf("expected latest telemetry to be hidden without position, got %#v", device.LatestTelemetry)
	}
	if device.Runtime.FreshnessStatus != RuntimeFreshnessStale || device.Runtime.FreshnessReason != "position_missing" {
		t.Fatalf("expected position_missing runtime, got %#v", device.Runtime)
	}
	if device.Runtime.LatestTelemetryAt == nil || !device.Runtime.LatestTelemetryAt.Equal(ts) {
		t.Fatalf("expected runtime telemetry timestamp %s, got %#v", ts, device.Runtime.LatestTelemetryAt)
	}
	if device.Runtime.LastReceivedAt == nil || !device.Runtime.LastReceivedAt.Equal(receivedAt) {
		t.Fatalf("expected runtime received timestamp %s, got %#v", receivedAt, device.Runtime.LastReceivedAt)
	}
}

func TestDeviceRepositoryLoadRuntimeMissingTelemetry(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	slug := "device-runtime-missing-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Missing Runtime Device", "demo-jtt808-tracker", "jtt808")

	device := &Device{ID: deviceID, TenantUUID: tenantID, TenantID: tenantID.String(), Name: "Missing Runtime Device"}
	repo := NewDeviceRepository(db)
	if err := repo.LoadRuntime(ctx, tenantID, device); err != nil {
		t.Fatalf("LoadRuntime returned error: %v", err)
	}

	if device.LatestTelemetry != nil {
		t.Fatalf("expected no latest telemetry, got %#v", device.LatestTelemetry)
	}
	if device.Runtime.FreshnessStatus != RuntimeFreshnessMissing || device.Runtime.FreshnessReason != "telemetry_missing" {
		t.Fatalf("expected missing runtime, got %#v", device.Runtime)
	}
	if device.Runtime.SourceDeviceID == nil || *device.Runtime.SourceDeviceID != deviceID || device.Runtime.SourceDeviceName != "Missing Runtime Device" {
		t.Fatalf("unexpected source device: %#v", device.Runtime)
	}
}

func TestDeviceRepositoryListScoped(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	orgAssetID := uuid.New()
	siblingAssetID := uuid.New()
	directAssetID := uuid.New()
	orgDeviceID := uuid.New()
	siblingDeviceID := uuid.New()
	unboundDeviceID := uuid.New()
	directDeviceID := uuid.New()
	directAssetDeviceID := uuid.New()
	slug := "device-scope-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, orgAssetID, &orgID, "device-scope-org-asset")
	seedDeviceScopeVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "device-scope-sibling-asset")
	seedDeviceScopeVehicleAsset(t, db, tenantID, directAssetID, &siblingOrgID, "device-scope-direct-asset")
	seedDeviceScopeDevice(t, db, tenantID, orgDeviceID, "Scoped Org Device")
	seedDeviceScopeDevice(t, db, tenantID, siblingDeviceID, "Scoped Sibling Device")
	seedDeviceScopeDevice(t, db, tenantID, unboundDeviceID, "Scoped Unbound Device")
	seedDeviceScopeDevice(t, db, tenantID, directDeviceID, "Scoped Direct Device")
	seedDeviceScopeDevice(t, db, tenantID, directAssetDeviceID, "Scoped Direct Asset Device")
	seedDeviceScopeBinding(t, db, tenantID, orgAssetID, orgDeviceID)
	seedDeviceScopeBinding(t, db, tenantID, siblingAssetID, siblingDeviceID)
	seedDeviceScopeBinding(t, db, tenantID, directAssetID, directAssetDeviceID)

	repo := NewDeviceRepository(db)

	tenantDevices, err := repo.ListScoped(ctx, tenantID.String(), &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListScoped tenant scope returned error: %v", err)
	}
	assertDeviceIDs(t, tenantDevices, orgDeviceID, siblingDeviceID, unboundDeviceID, directDeviceID, directAssetDeviceID)

	orgDevices, err := repo.ListScoped(ctx, tenantID.String(), &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListScoped organization scope returned error: %v", err)
	}
	assertDeviceIDs(t, orgDevices, orgDeviceID)

	directDevices, err := repo.ListScoped(ctx, tenantID.String(), &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}, DeviceIDs: []uuid.UUID{directDeviceID}})
	if err != nil {
		t.Fatalf("ListScoped direct device scope returned error: %v", err)
	}
	assertDeviceIDs(t, directDevices, orgDeviceID, directDeviceID)

	directAssetDevices, err := repo.ListScoped(ctx, tenantID.String(), &AccountScope{TenantID: tenantID, AssetIDs: []uuid.UUID{directAssetID}})
	if err != nil {
		t.Fatalf("ListScoped direct asset scope returned error: %v", err)
	}
	assertDeviceIDs(t, directAssetDevices, directAssetDeviceID)

	noScopeDevices, err := repo.ListScoped(ctx, tenantID.String(), &AccountScope{TenantID: tenantID})
	if err != nil {
		t.Fatalf("ListScoped no scope returned error: %v", err)
	}
	if len(noScopeDevices) != 0 {
		t.Fatalf("expected no-scope list to be empty, got %#v", noScopeDevices)
	}
}

func TestDeviceRepositoryListWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	firstDeviceID := uuid.New()
	secondDeviceID := uuid.New()
	slug := "device-workspace-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeDevice(t, db, tenantID, firstDeviceID, "Workspace Alpha Tracker")
	seedDeviceScopeDevice(t, db, tenantID, secondDeviceID, "Workspace Beta Camera")

	repo := NewDeviceRepository(db)
	result, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		Keyword: "Workspace",
		Page:    PageRequest{Page: 1, PageSize: 1},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListDevicesWorkspace returned error: %v", err)
	}
	if result.Pagination.Page != 1 || result.Pagination.PageSize != 1 || result.Pagination.Total != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one paged item, got %d", len(result.Items))
	}

	filtered, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		Keyword: "Beta",
		Page:    PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListDevicesWorkspace filtered returned error: %v", err)
	}
	if filtered.Pagination.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].ID != secondDeviceID {
		t.Fatalf("unexpected filtered result pagination=%#v items=%#v", filtered.Pagination, filtered.Items)
	}
}

func TestDeviceRepositoryListWorkspaceFiltersByOnlineStatus(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	onlineID := uuid.New()
	offlineID := uuid.New()
	noSnapshotID := uuid.New()
	slug := "device-online-filter-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeDevice(t, db, tenantID, onlineID, "Online Filter Online")
	seedDeviceScopeDevice(t, db, tenantID, offlineID, "Online Filter Offline")
	seedDeviceScopeDevice(t, db, tenantID, noSnapshotID, "Online Filter NoSnapshot")
	if _, err := db.ExecContext(ctx, `
		INSERT INTO device_state_snapshots (device_id, tenant_id, online_status)
		VALUES ($1, $3, 'online'), ($2, $3, 'offline')`,
		onlineID, offlineID, tenantID,
	); err != nil {
		t.Fatalf("seed device state snapshots: %v", err)
	}

	repo := NewDeviceRepository(db)
	scope := &AccountScope{TenantID: tenantID, HasTenantScope: true}
	cases := []struct {
		onlineStatus string
		want         []uuid.UUID
	}{
		{"online", []uuid.UUID{onlineID}},
		{"offline", []uuid.UUID{offlineID}},
		{"unknown", []uuid.UUID{noSnapshotID}},
		{"", []uuid.UUID{onlineID, offlineID, noSnapshotID}},
	}
	for _, tc := range cases {
		result, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
			OnlineStatus: tc.onlineStatus,
			Page:         PageRequest{Page: 1, PageSize: 20},
		}, scope)
		if err != nil {
			t.Fatalf("online_status=%q: %v", tc.onlineStatus, err)
		}
		if int(result.Pagination.Total) != len(tc.want) {
			t.Fatalf("online_status=%q: expected total %d, got %d", tc.onlineStatus, len(tc.want), result.Pagination.Total)
		}
		assertDeviceIDs(t, result.Items, tc.want...)
	}
}

func TestDeviceRepositoryListWorkspaceHidesRetiredByDefault(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	activeDeviceID := uuid.New()
	retiredDeviceID := uuid.New()
	slug := "device-workspace-retired-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeDevice(t, db, tenantID, activeDeviceID, "Visible Active Device")
	seedDeviceScopeDevice(t, db, tenantID, retiredDeviceID, "Hidden Retired Device")
	if err := NewDeviceRepository(db).Delete(ctx, retiredDeviceID); err != nil {
		t.Fatalf("retire device: %v", err)
	}

	repo := NewDeviceRepository(db)
	defaultResult, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		Page: PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListDevicesWorkspace returned error: %v", err)
	}
	if defaultResult.Pagination.Total != 1 || len(defaultResult.Items) != 1 || defaultResult.Items[0].ID != activeDeviceID {
		t.Fatalf("expected only active device by default, pagination=%#v items=%#v", defaultResult.Pagination, defaultResult.Items)
	}

	retiredResult, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		Status: "retired",
		Page:   PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListDevicesWorkspace retired filter returned error: %v", err)
	}
	if retiredResult.Pagination.Total != 1 || len(retiredResult.Items) != 1 || retiredResult.Items[0].ID != retiredDeviceID {
		t.Fatalf("expected retired device when explicitly filtered, pagination=%#v items=%#v", retiredResult.Pagination, retiredResult.Items)
	}
}

func TestDeviceRepositoryListWorkspaceOrganizationFilterIncludesDescendantAssetBindings(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	rootOrgID := uuid.New()
	childOrgID := uuid.New()
	siblingOrgID := uuid.New()
	childAssetID := uuid.New()
	siblingAssetID := uuid.New()
	childDeviceID := uuid.New()
	siblingDeviceID := uuid.New()
	slug := "device-workspace-descendants-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Device Descendant Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $2, 'Root Fleet', 'device-root-fleet', 'fleet', 'active', '/device-root-fleet', 0),
			($3, $2, 'Child Team', 'device-child-team', 'team', 'active', '/device-root-fleet/child-team', 1),
			($4, $2, 'Sibling Fleet', 'device-sibling-fleet', 'fleet', 'active', '/device-sibling-fleet', 0)`,
		rootOrgID, tenantID, childOrgID, siblingOrgID,
	)
	if err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
	seedDeviceScopeDevice(t, db, tenantID, childDeviceID, "Child Bound Device")
	seedDeviceScopeDevice(t, db, tenantID, siblingDeviceID, "Sibling Bound Device")
	seedDeviceScopeVehicleAsset(t, db, tenantID, childAssetID, &childOrgID, "device-child-asset")
	seedDeviceScopeVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "device-sibling-asset")
	seedDeviceScopeBinding(t, db, tenantID, childAssetID, childDeviceID)
	seedDeviceScopeBinding(t, db, tenantID, siblingAssetID, siblingDeviceID)

	repo := NewDeviceRepository(db)
	result, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		OrganizationID: &rootOrgID,
		Page:           PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListDevicesWorkspace returned error: %v", err)
	}
	if result.Pagination.Total != 1 || len(result.Items) != 1 || result.Items[0].ID != childDeviceID {
		t.Fatalf("expected only descendant child-bound device, pagination=%#v items=%#v", result.Pagination, result.Items)
	}
}

func TestDeviceRepositoryGetByIDScopedOutOfScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	slug := "device-detail-scope-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &siblingOrgID, "device-detail-scope-asset")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Out Of Scope Device")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)

	repo := NewDeviceRepository(db)
	_, err := repo.GetByIDScoped(ctx, tenantID, deviceID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for out-of-scope detail, got %v", err)
	}
}

func TestDeviceRepositoryUpdateStatusByDeviceIDUpdatesRuntimeSnapshot(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	slug := "device-status-snapshot-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Runtime Status Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', '013800001002', '013800001002', 'verified')`,
		uuid.New(), tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}

	repo := NewDeviceRepository(db)
	if err := repo.UpdateStatusByDeviceID(ctx, "013800001002", "online"); err != nil {
		t.Fatalf("UpdateStatusByDeviceID online returned error: %v", err)
	}
	if err := repo.UpdateStatusByDeviceID(ctx, "013800001002", "offline"); err != nil {
		t.Fatalf("UpdateStatusByDeviceID offline returned error: %v", err)
	}

	var deviceStatus string
	var onlineStatus string
	var lastSeen sql.NullTime
	if err := db.QueryRowContext(ctx, `
		SELECT device.status, snapshot.online_status, snapshot.last_seen_at
		FROM devices device
		JOIN device_state_snapshots snapshot ON snapshot.device_id = device.id
		WHERE device.id = $1`,
		deviceID,
	).Scan(&deviceStatus, &onlineStatus, &lastSeen); err != nil {
		t.Fatalf("query runtime status: %v", err)
	}
	if deviceStatus != "active" {
		t.Fatalf("devices.status changed to %q, want active", deviceStatus)
	}
	if onlineStatus != "offline" {
		t.Fatalf("online_status = %q, want offline", onlineStatus)
	}
	if !lastSeen.Valid {
		t.Fatal("expected last_seen_at to be preserved after offline update")
	}
}

func TestDeviceRepositoryGetByIDScopedDirectAssetScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	slug := "device-direct-asset-" + tenantID.String()[:32]

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &siblingOrgID, "device-direct-asset-scope-asset")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Direct Asset Scoped Device")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)

	repo := NewDeviceRepository(db)
	device, err := repo.GetByIDScoped(ctx, tenantID, deviceID, &AccountScope{TenantID: tenantID, AssetIDs: []uuid.UUID{assetID}})
	if err != nil {
		t.Fatalf("GetByIDScoped direct asset scope returned error: %v", err)
	}
	if device.ID != deviceID {
		t.Fatalf("expected device %s, got %s", deviceID, device.ID)
	}
}

func seedTargetDevice(t *testing.T, db execer, tenantID uuid.UUID, deviceID uuid.UUID, slug string, name string, modelCode string, protocol string) {
	t.Helper()
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Device Test Tenant', 'active')
		ON CONFLICT (id) DO NOTHING`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO devices (id, tenant_id, model_id, vendor_id, name, serial_no, protocol_hint, status, lifecycle_status)
		SELECT $1, $2, model.id, model.vendor_id, $3, $4, $5, 'active', 'installed'
		FROM device_models model
		WHERE model.model_code = $6`,
		deviceID, tenantID, name, "SN-"+deviceID.String(), protocol, modelCode,
	)
	if err != nil {
		t.Fatalf("seed device: %v", err)
	}
}

func seedDeviceScopeTenant(t *testing.T, db execer, tenantID uuid.UUID, slug string, orgID uuid.UUID, siblingOrgID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Device Scope Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $2, 'Device Scoped Fleet', 'device-scoped-fleet', 'fleet', 'active', '/root/device-scoped-fleet', 1),
			($3, $2, 'Device Sibling Fleet', 'device-sibling-fleet', 'fleet', 'active', '/root/device-sibling-fleet', 1)`,
		orgID, tenantID, siblingOrgID,
	)
	if err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
}

func seedDeviceScopeVehicleAsset(t *testing.T, db execer, tenantID uuid.UUID, assetID uuid.UUID, orgID *uuid.UUID, code string) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, $3, id, $4, $4, 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID, orgID, code,
	)
	if err != nil {
		t.Fatalf("seed vehicle asset %s: %v", code, err)
	}
}

func seedDeviceScopeDevice(t *testing.T, db execer, tenantID uuid.UUID, deviceID uuid.UUID, name string) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO devices (id, tenant_id, model_id, vendor_id, name, serial_no, protocol_hint, status, lifecycle_status)
		SELECT $1, $2, model.id, model.vendor_id, $3, $4, 'jtt808', 'active', 'installed'
		FROM device_models model
		WHERE model.model_code = 'demo-jtt808-tracker'`,
		deviceID, tenantID, name, "SN-"+deviceID.String(),
	)
	if err != nil {
		t.Fatalf("seed device %s: %v", name, err)
	}
}

func seedDeviceScopeBinding(t *testing.T, db execer, tenantID uuid.UUID, assetID uuid.UUID, deviceID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (tenant_id, asset_id, device_id, binding_role, status, effective_from)
		VALUES ($1, $2, $3, 'primary_tracker', 'active', NOW() - INTERVAL '1 minute')`,
		tenantID, assetID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed device binding: %v", err)
	}
}

func assertDeviceIDs(t *testing.T, devices []*Device, want ...uuid.UUID) {
	t.Helper()
	got := make(map[uuid.UUID]bool, len(devices))
	for _, device := range devices {
		got[device.ID] = true
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d devices, got %d: %#v", len(want), len(got), devices)
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("expected device %s in %#v", id, devices)
		}
	}
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func TestDeviceRepositoryListWorkspaceReportsLatestTelemetryAt(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	reportedID := uuid.New()
	silentID := uuid.New()
	assetID := uuid.New()
	slug := "device-latest-ts-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeDevice(t, db, tenantID, reportedID, "Latest Telemetry Reported")
	seedDeviceScopeDevice(t, db, tenantID, silentID, "Latest Telemetry Silent")
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, nil, "latest-telemetry-asset")

	older := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Microsecond)
	newer := time.Now().UTC().Add(-2 * time.Minute).Truncate(time.Microsecond)
	for seq, ts := range []time.Time{older, newer} {
		_, err := db.ExecContext(ctx, `
			INSERT INTO telemetry_observations (
				tenant_id, asset_id, device_id, asset_type, device_type,
				protocol, observed_device_id, ts, received_at, ingest_seq,
				position, coord_system, lat, lng, speed, heading
			)
			VALUES (
				$1, $2, $3, 'vehicle', 'tracker',
				'jtt808', '013800001999', $4, $4, $5,
				ST_SetSRID(ST_MakePoint(121.4737, 31.2304), 4326), 'wgs84',
				31.2304, 121.4737, 10, 90
			)`,
			tenantID, assetID, reportedID, ts, seq+1,
		)
		if err != nil {
			t.Fatalf("seed telemetry observation: %v", err)
		}
	}

	repo := NewDeviceRepository(db)
	result, err := repo.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		Keyword: "Latest Telemetry",
		Page:    PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListDevicesWorkspace returned error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("expected two devices, got %d", len(result.Items))
	}
	for _, device := range result.Items {
		switch device.ID {
		case reportedID:
			if device.LatestTelemetryAt == nil || !device.LatestTelemetryAt.Equal(newer) {
				t.Fatalf("expected latest telemetry %s, got %v", newer, device.LatestTelemetryAt)
			}
		case silentID:
			if device.LatestTelemetryAt != nil {
				t.Fatalf("expected nil latest telemetry for silent device, got %v", device.LatestTelemetryAt)
			}
		default:
			t.Fatalf("unexpected device %s", device.ID)
		}
	}
}
