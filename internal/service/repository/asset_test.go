package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAssetRepositoryListVehicles(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	fleetID := uuid.New()
	assetID := uuid.New()
	slug := "asset-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Asset Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES ($1, $2, 'Fleet For Assets', 'asset-fleet', 'fleet', 'active', '/root/asset-fleet', 1)`,
		fleetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed fleet organization: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, $3, id, '沪A9001', 'vehicle-asset-test', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID, fleetID,
	)
	if err != nil {
		t.Fatalf("seed vehicle asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO vehicle_profiles (asset_id, tenant_id, plate_no, model, color)
		VALUES ($1, $2, '沪A9001', '冷链车', 'white')`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed vehicle profile: %v", err)
	}

	repo := NewAssetRepository(db)
	vehicles, err := repo.ListVehicles(ctx, tenantID, &fleetID)
	if err != nil {
		t.Fatalf("ListVehicles returned error: %v", err)
	}

	if len(vehicles) != 1 {
		t.Fatalf("expected 1 vehicle, got %d", len(vehicles))
	}
	if vehicles[0].ID != assetID {
		t.Fatalf("expected asset id %s, got %s", assetID, vehicles[0].ID)
	}
	if vehicles[0].OrgID == nil || *vehicles[0].OrgID != fleetID {
		t.Fatalf("expected fleet org id %s, got %v", fleetID, vehicles[0].OrgID)
	}
	if vehicles[0].PlateNo != "沪A9001" {
		t.Fatalf("expected plate 沪A9001, got %q", vehicles[0].PlateNo)
	}
	if vehicles[0].Model != "冷链车" {
		t.Fatalf("expected model 冷链车, got %q", vehicles[0].Model)
	}
}

func TestVehicleRepositoryListUsesAssets(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	fleetID := uuid.New()
	assetID := uuid.New()
	slug := "vehicle-wrapper-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Vehicle Wrapper Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES ($1, $2, 'Wrapper Fleet', 'vehicle-wrapper-fleet', 'fleet', 'active', '/root/vehicle-wrapper-fleet', 1)`,
		fleetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed fleet organization: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, $3, id, '京B9001', 'vehicle-wrapper-test', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID, fleetID,
	)
	if err != nil {
		t.Fatalf("seed vehicle asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO vehicle_profiles (asset_id, tenant_id, plate_no, model)
		VALUES ($1, $2, '京B9001', '牵引车')`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed vehicle profile: %v", err)
	}

	repo := NewVehicleRepository(db)
	vehicles, err := repo.List(ctx, tenantID.String(), &fleetID)
	if err != nil {
		t.Fatalf("VehicleRepository.List returned error: %v", err)
	}

	if len(vehicles) != 1 {
		t.Fatalf("expected 1 vehicle, got %d", len(vehicles))
	}
	if vehicles[0].ID != assetID {
		t.Fatalf("expected asset id %s, got %s", assetID, vehicles[0].ID)
	}
	if vehicles[0].FleetID == nil || *vehicles[0].FleetID != fleetID {
		t.Fatalf("expected fleet id %s, got %v", fleetID, vehicles[0].FleetID)
	}
	if vehicles[0].Plate != "京B9001" {
		t.Fatalf("expected plate 京B9001, got %q", vehicles[0].Plate)
	}
	if vehicles[0].Model != "牵引车" {
		t.Fatalf("expected model 牵引车, got %q", vehicles[0].Model)
	}
}

func TestAssetRepositoryListWorkspaceOrganizationFilterIncludesDescendants(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	rootOrgID := uuid.New()
	childOrgID := uuid.New()
	siblingOrgID := uuid.New()
	childAssetID := uuid.New()
	siblingAssetID := uuid.New()
	slug := "asset-workspace-descendants-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Asset Descendant Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $2, 'Root Fleet', 'root-fleet', 'fleet', 'active', '/root-fleet', 0),
			($3, $2, 'Child Team', 'child-team', 'department', 'active', '/root-fleet/child-team', 1),
			($4, $2, 'Sibling Fleet', 'sibling-fleet', 'fleet', 'active', '/sibling-fleet', 0)`,
		rootOrgID, tenantID, childOrgID, siblingOrgID,
	)
	if err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1::uuid, $2::uuid, $3::uuid, id, 'Child Vehicle', 'child-vehicle', 'active', 'operating'
		FROM asset_types WHERE code = 'vehicle'
		UNION ALL
		SELECT $4::uuid, $2::uuid, $5::uuid, id, 'Sibling Vehicle', 'sibling-vehicle', 'active', 'operating'
		FROM asset_types WHERE code = 'vehicle'`,
		childAssetID, tenantID, childOrgID, siblingAssetID, siblingOrgID,
	)
	if err != nil {
		t.Fatalf("seed assets: %v", err)
	}

	repo := NewAssetRepository(db)
	result, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		OrganizationID: &rootOrgID,
		Page:           PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace returned error: %v", err)
	}
	if result.Pagination.Total != 1 || len(result.Items) != 1 || result.Items[0].ID != childAssetID {
		t.Fatalf("expected only descendant child asset, pagination=%#v items=%#v", result.Pagination, result.Items)
	}
}

func TestVehicleRepositoryCreateWritesAssetsAndVehicleProfile(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	fleetID := uuid.New()
	slug := "vehicle-create-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Vehicle Create Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES ($1, $2, 'Create Fleet', 'vehicle-create-fleet', 'fleet', 'active', '/root/vehicle-create-fleet', 1)`,
		fleetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed fleet organization: %v", err)
	}

	repo := NewVehicleRepository(db)
	vehicle := &Vehicle{
		Plate:           "粤C9001",
		Code:            "VEH-C9001",
		Name:            "粤C9001 冷链车",
		Model:           "厢式货车",
		VIN:             "LDC613P23A1300001",
		Brand:           "东风",
		Color:           "白色",
		Status:          "active",
		LifecycleStatus: "operating",
		FleetID:         &fleetID,
		TenantID:        tenantID.String(),
	}
	if err := repo.Create(ctx, vehicle); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	var assetCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM assets a
		JOIN asset_types at ON at.id = a.asset_type_id
		WHERE a.id = $1
		  AND a.tenant_id = $2
		  AND a.org_id = $3
		  AND at.code = 'vehicle'
		  AND a.status = 'active'`,
		vehicle.ID, tenantID, fleetID,
	).Scan(&assetCount)
	if err != nil {
		t.Fatalf("query created asset: %v", err)
	}
	if assetCount != 1 {
		t.Fatalf("expected created vehicle asset, got count %d", assetCount)
	}

	var code, name, status, lifecycleStatus, plateNo, vin, brand, model, color string
	err = db.QueryRowContext(ctx, `
		SELECT a.code, a.name, a.status, a.lifecycle_status, vp.plate_no, vp.vin, vp.brand, vp.model, vp.color
		FROM assets a
		JOIN vehicle_profiles vp ON vp.asset_id = a.id AND vp.tenant_id = a.tenant_id
		WHERE a.id = $1 AND a.tenant_id = $2`,
		vehicle.ID, tenantID,
	).Scan(&code, &name, &status, &lifecycleStatus, &plateNo, &vin, &brand, &model, &color)
	if err != nil {
		t.Fatalf("query vehicle profile: %v", err)
	}
	if code != "VEH-C9001" || name != "粤C9001 冷链车" || status != "active" || lifecycleStatus != "operating" ||
		plateNo != "粤C9001" || vin != "LDC613P23A1300001" || brand != "东风" || model != "厢式货车" || color != "白色" {
		t.Fatalf("unexpected asset/profile: code=%q name=%q status=%q lifecycle=%q plate=%q vin=%q brand=%q model=%q color=%q",
			code, name, status, lifecycleStatus, plateNo, vin, brand, model, color)
	}
}

func TestVehicleRepositoryDeleteArchivesAsset(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	assetID := uuid.New()
	slug := "vehicle-delete-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Vehicle Delete Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, 'Delete Me', 'vehicle-delete-test', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed vehicle asset: %v", err)
	}

	repo := NewVehicleRepository(db)
	if err := repo.Delete(ctx, assetID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	var status, lifecycleStatus string
	err = db.QueryRowContext(ctx, `
		SELECT status, lifecycle_status
		FROM assets
		WHERE id = $1`,
		assetID,
	).Scan(&status, &lifecycleStatus)
	if err != nil {
		t.Fatalf("query archived asset: %v", err)
	}
	if status != "archived" || lifecycleStatus != "retired" {
		t.Fatalf("expected archived/retired, got %s/%s", status, lifecycleStatus)
	}
}

func TestAssetRepositoryGetDetailRuntimeAndOpenAlerts(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	fleetID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	bindingID := uuid.New()
	alertID := uuid.New()
	eventID := uuid.New()
	slug := "asset-detail-test-" + tenantID.String()
	lastSeenAt := time.Date(2026, 7, 6, 9, 30, 0, 0, time.UTC)
	receivedAt := lastSeenAt.Add(5 * time.Second)
	acknowledgedAlertSeenAt := lastSeenAt.Add(-time.Minute)
	closedAlertSeenAt := lastSeenAt.Add(time.Minute)

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Asset Detail Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES ($1, $2, 'Detail Fleet', 'asset-detail-fleet', 'fleet', 'active', '/root/asset-detail-fleet', 1)`,
		fleetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed fleet: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, $3, id, '沪D9001', 'asset-detail-vehicle', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID, fleetID,
	)
	if err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO vehicle_profiles (asset_id, tenant_id, plate_no, brand, model, color)
		VALUES ($1, $2, '沪D9001', 'OpenFMS', 'MDVR Demo Truck', 'white')`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed profile: %v", err)
	}
	seedTargetDevice(t, db, tenantID, deviceID, slug, "Detail MDVR", "demo-jtt808-tracker", "jtt808")
	_, err = db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (id, tenant_id, asset_id, device_id, binding_role, status, effective_from, installed_at)
		VALUES ($1, $2, $3, $4, 'primary_tracker', 'active', $5, $5)`,
		bindingID, tenantID, assetID, deviceID, lastSeenAt.Add(-time.Hour),
	)
	if err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES
			($1, $3, $4, 'jtt808', 'terminal_id', '013800001001', '013800001001', 'verified'),
			($2, $3, $4, 'jtt808', 'phone', '13800001001', '13800001001', 'verified')`,
		uuid.New(), uuid.New(), tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identities: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO asset_state_snapshots (
			asset_id, tenant_id, last_telemetry_at, last_position, coord_system,
			speed, heading, online_status, motion_status, ignition, current_device_id
		)
		VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint(121.4737, 31.2304), 4326), 'wgs84',
			42.5, 88, 'online', 'moving', true, $4)`,
		assetID, tenantID, lastSeenAt, deviceID,
	)
	if err != nil {
		t.Fatalf("seed asset state: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO telemetry_observations (
			tenant_id, org_id, asset_id, device_id, asset_type, device_type,
			protocol, observed_device_id, ts, received_at, ingest_seq,
			position, coord_system, lat, lng, speed, heading
		)
		VALUES (
			$1, $2, $3, $4, 'vehicle', 'tracker',
			'jtt808', '013800001001', $5, $6, 0,
			ST_SetSRID(ST_MakePoint(121.4737, 31.2304), 4326), 'wgs84',
			31.2304, 121.4737, 42.5, 88
		)`,
		tenantID, fleetID, assetID, deviceID, lastSeenAt, receivedAt,
	)
	if err != nil {
		t.Fatalf("seed telemetry observation: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO events (id, tenant_id, asset_id, device_id, event_type, severity, ts, source, payload)
		VALUES ($1, $2, $3, $4, 'overspeed', 'warning', $5, 'telemetry', '{}'::jsonb)`,
		eventID, tenantID, assetID, deviceID, lastSeenAt,
	)
	if err != nil {
		t.Fatalf("seed event: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, asset_id, device_id, event_id, type, severity, status,
			fingerprint, title, description, triggered_at, last_seen_at
		)
		VALUES ($1, $2, $3, $4, $5, 'overspeed', 'warning', 'active', $6, 'Overspeed', 'Speed alert', $7, $7)`,
		alertID, tenantID, assetID, deviceID, eventID, "fp-"+alertID.String(), lastSeenAt,
	)
	if err != nil {
		t.Fatalf("seed alert: %v", err)
	}
	acknowledgedAlertID := seedAssetAlert(t, db, tenantID, assetID, "acknowledged", "warning", acknowledgedAlertSeenAt)
	closedAlertID := seedAssetAlert(t, db, tenantID, assetID, "closed", "critical", closedAlertSeenAt)

	repo := NewAssetRepository(db)
	detail, err := repo.GetDetail(ctx, tenantID, assetID)
	if err != nil {
		t.Fatalf("GetDetail returned error: %v", err)
	}
	if detail.Asset.ID != assetID || detail.Asset.PlateNo != "沪D9001" {
		t.Fatalf("unexpected asset detail asset: %#v", detail.Asset)
	}
	if detail.CurrentState == nil || detail.CurrentState.Speed == nil || *detail.CurrentState.Speed != 42.5 {
		t.Fatalf("expected current state speed 42.5, got %#v", detail.CurrentState)
	}
	if detail.CurrentState.Runtime.LatestTelemetryAt == nil || !detail.CurrentState.Runtime.LatestTelemetryAt.Equal(lastSeenAt) {
		t.Fatalf("expected current state runtime latest telemetry %s, got %#v", lastSeenAt, detail.CurrentState.Runtime)
	}
	if detail.CurrentState.Runtime.SourceDeviceID == nil || *detail.CurrentState.Runtime.SourceDeviceID != deviceID {
		t.Fatalf("expected current state runtime source device %s, got %#v", deviceID, detail.CurrentState.Runtime)
	}
	if len(detail.BoundDevices) != 1 || detail.BoundDevices[0].Device.ID != deviceID {
		t.Fatalf("expected bound device %s, got %#v", deviceID, detail.BoundDevices)
	}
	if detail.BoundDevices[0].Runtime.LatestTelemetryAt == nil || !detail.BoundDevices[0].Runtime.LatestTelemetryAt.Equal(lastSeenAt) {
		t.Fatalf("expected bound device runtime latest telemetry %s, got %#v", lastSeenAt, detail.BoundDevices[0].Runtime)
	}
	if detail.BoundDevices[0].Runtime.LastReceivedAt == nil || !detail.BoundDevices[0].Runtime.LastReceivedAt.Equal(receivedAt) {
		t.Fatalf("expected bound device runtime received at %s, got %#v", receivedAt, detail.BoundDevices[0].Runtime)
	}
	if detail.BoundDevices[0].Runtime.SourceDeviceID == nil || *detail.BoundDevices[0].Runtime.SourceDeviceID != deviceID {
		t.Fatalf("expected bound device runtime source device %s, got %#v", deviceID, detail.BoundDevices[0].Runtime)
	}
	if detail.BoundDevices[0].Runtime.SourceDeviceName != "Detail MDVR" {
		t.Fatalf("expected bound device runtime source device name Detail MDVR, got %#v", detail.BoundDevices[0].Runtime)
	}
	if len(detail.OpenAlerts) != 2 {
		t.Fatalf("expected active and acknowledged open alerts, got %#v", detail.OpenAlerts)
	}
	if detail.OpenAlerts[0].ID != alertID || detail.OpenAlerts[1].ID != acknowledgedAlertID {
		t.Fatalf("expected active then acknowledged open alerts, got %#v", detail.OpenAlerts)
	}
	for _, openAlert := range detail.OpenAlerts {
		if openAlert.ID == closedAlertID {
			t.Fatalf("expected closed alert %s to be excluded, got %#v", closedAlertID, detail.OpenAlerts)
		}
	}
}

func TestAssetRepositoryListVehiclesScoped(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	orgAssetID := uuid.New()
	siblingAssetID := uuid.New()
	unassignedAssetID := uuid.New()
	directAssetID := uuid.New()
	slug := "asset-scope-test-" + tenantID.String()

	seedAssetScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedVehicleAsset(t, db, tenantID, orgAssetID, &orgID, "scoped-org-asset", "沪S1001")
	seedVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "scoped-sibling-asset", "沪S1002")
	seedVehicleAsset(t, db, tenantID, unassignedAssetID, nil, "scoped-unassigned-asset", "沪S1003")
	seedVehicleAsset(t, db, tenantID, directAssetID, &siblingOrgID, "scoped-direct-asset", "沪S1004")

	repo := NewAssetRepository(db)

	tenantVehicles, err := repo.ListVehiclesScoped(ctx, tenantID, nil, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesScoped tenant scope returned error: %v", err)
	}
	assertVehicleIDs(t, tenantVehicles, orgAssetID, siblingAssetID, unassignedAssetID, directAssetID)

	orgVehicles, err := repo.ListVehiclesScoped(ctx, tenantID, nil, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListVehiclesScoped organization scope returned error: %v", err)
	}
	assertVehicleIDs(t, orgVehicles, orgAssetID)

	directVehicles, err := repo.ListVehiclesScoped(ctx, tenantID, nil, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}, AssetIDs: []uuid.UUID{directAssetID}})
	if err != nil {
		t.Fatalf("ListVehiclesScoped direct asset scope returned error: %v", err)
	}
	assertVehicleIDs(t, directVehicles, orgAssetID, directAssetID)

	noScopeVehicles, err := repo.ListVehiclesScoped(ctx, tenantID, nil, &AccountScope{TenantID: tenantID})
	if err != nil {
		t.Fatalf("ListVehiclesScoped no scope returned error: %v", err)
	}
	if len(noScopeVehicles) != 0 {
		t.Fatalf("expected no-scope list to be empty, got %#v", noScopeVehicles)
	}
}

func TestAssetRepositoryListVehiclesWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	otherOrgID := uuid.New()
	slug := "asset-workspace-" + tenantID.String()

	if _, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Asset Workspace Tenant', 'active')`, tenantID, slug); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $3, 'East Fleet', 'east', 'fleet', 'active', '/east', 1),
			($2, $3, 'West Fleet', 'west', 'fleet', 'active', '/west', 1)`, orgID, otherOrgID, tenantID); err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
	seedVehicleAsset(t, db, tenantID, uuid.New(), &orgID, "VH-001", "沪A1001")
	stateAssetID := uuid.New()
	seedVehicleAsset(t, db, tenantID, stateAssetID, &orgID, "VH-002", "沪A1002")
	seedVehicleAsset(t, db, tenantID, uuid.New(), &otherOrgID, "VH-003", "沪B1003")
	archivedID := uuid.New()
	seedVehicleAsset(t, db, tenantID, archivedID, &orgID, "VH-004", "沪A1004")
	if err := NewAssetRepository(db).ArchiveVehicle(ctx, archivedID); err != nil {
		t.Fatalf("archive workspace vehicle: %v", err)
	}

	repo := NewAssetRepository(db)
	result, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		OrganizationID: &orgID,
		Keyword:        "沪A",
		Sort:           "name:asc",
		Page:           PageRequest{Page: 1, PageSize: 1},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace returned error: %v", err)
	}
	if result.Pagination.Total != 2 || result.Pagination.TotalPages != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 || result.Items[0].PlateNo != "沪A1001" {
		t.Fatalf("unexpected first page items: %#v", result.Items)
	}
	if result.Items[0].CurrentState != nil {
		t.Fatalf("expected asset without state snapshot to return no current state, got %#v", result.Items[0].CurrentState)
	}

	stateAt := time.Date(2026, 7, 18, 13, 23, 43, 0, time.UTC)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO asset_state_snapshots (
			asset_id, tenant_id, last_telemetry_at, last_position, coord_system,
			speed, heading, online_status, motion_status, ignition
		)
		VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint(121.415, 31.2005), 4326), 'wgs84',
			28, 90, 'online', 'moving', true)`,
		stateAssetID, tenantID, stateAt,
	); err != nil {
		t.Fatalf("seed asset state snapshot: %v", err)
	}

	stateResult, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		Keyword: "沪A1002",
		Page:    PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace with current state returned error: %v", err)
	}
	if len(stateResult.Items) != 1 || stateResult.Items[0].CurrentState == nil {
		t.Fatalf("expected one item with current state, got %#v", stateResult.Items)
	}
	state := stateResult.Items[0].CurrentState
	if state.Lat == nil || state.Lng == nil || *state.Lat != 31.2005 || *state.Lng != 121.415 {
		t.Fatalf("expected current state position, got %#v", state)
	}

	archived, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		Status: "archived",
		Page:   PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace archived returned error: %v", err)
	}
	assertAssetListItemIDs(t, archived.Items, archivedID)
}

func TestAssetRepositoryOpenAlertAggregationCountsAcknowledgedAndRanksSeverity(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	acknowledgedAssetID := uuid.New()
	criticalAssetID := uuid.New()
	closedAssetID := uuid.New()
	slug := "asset-open-alerts-" + tenantID.String()
	now := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)

	seedAssetScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedVehicleAsset(t, db, tenantID, acknowledgedAssetID, &orgID, "open-alert-ack", "沪O1001")
	seedVehicleAsset(t, db, tenantID, criticalAssetID, &orgID, "open-alert-critical", "沪O1002")
	seedVehicleAsset(t, db, tenantID, closedAssetID, &orgID, "open-alert-closed", "沪O1003")
	seedAssetAlert(t, db, tenantID, acknowledgedAssetID, "acknowledged", "warning", now.Add(-3*time.Minute))
	seedAssetAlert(t, db, tenantID, acknowledgedAssetID, "closed", "critical", now.Add(-2*time.Minute))
	seedAssetAlert(t, db, tenantID, criticalAssetID, "active", "warning", now.Add(-3*time.Minute))
	seedAssetAlert(t, db, tenantID, criticalAssetID, "acknowledged", "critical", now.Add(-2*time.Minute))
	seedAssetAlert(t, db, tenantID, closedAssetID, "closed", "warning", now.Add(-time.Minute))

	repo := NewAssetRepository(db)
	result, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		Page: PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace returned error: %v", err)
	}
	items := assetListItemsByID(result.Items)

	acknowledgedItem := items[acknowledgedAssetID]
	if acknowledgedItem.OpenAlertCount != 1 || acknowledgedItem.HighestAlertSeverity != "warning" {
		t.Fatalf("expected acknowledged alert to count as warning open alert, got %#v", acknowledgedItem)
	}
	criticalItem := items[criticalAssetID]
	if criticalItem.OpenAlertCount != 2 || criticalItem.HighestAlertSeverity != "critical" {
		t.Fatalf("expected critical to outrank warning across open alerts, got %#v", criticalItem)
	}
	closedItem := items[closedAssetID]
	if closedItem.OpenAlertCount != 0 || closedItem.HighestAlertSeverity != "" {
		t.Fatalf("expected closed alert to be excluded, got %#v", closedItem)
	}

	withOpenAlerts := true
	openResult, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		HasOpenAlerts: &withOpenAlerts,
		Page:          PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace with open filter returned error: %v", err)
	}
	assertAssetListItemIDs(t, openResult.Items, acknowledgedAssetID, criticalAssetID)

	withoutOpenAlerts := false
	closedResult, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		HasOpenAlerts: &withoutOpenAlerts,
		Page:          PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace without open filter returned error: %v", err)
	}
	assertAssetListItemIDs(t, closedResult.Items, closedAssetID)
}

func TestAssetRepositoryGetDetailScopedOutOfScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	slug := "asset-detail-scope-test-" + tenantID.String()

	seedAssetScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedVehicleAsset(t, db, tenantID, assetID, &siblingOrgID, "detail-scope-sibling", "沪S2001")

	repo := NewAssetRepository(db)
	_, err := repo.GetDetailScoped(ctx, tenantID, assetID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for out-of-scope detail, got %v", err)
	}
}

func seedAssetScopeTenant(t *testing.T, db execer, tenantID uuid.UUID, slug string, orgID uuid.UUID, siblingOrgID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Asset Scope Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $2, 'Scoped Fleet', 'scoped-fleet', 'fleet', 'active', '/root/scoped-fleet', 1),
			($3, $2, 'Sibling Fleet', 'sibling-fleet', 'fleet', 'active', '/root/sibling-fleet', 1)`,
		orgID, tenantID, siblingOrgID,
	)
	if err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
}

func seedVehicleAsset(t *testing.T, db execer, tenantID uuid.UUID, assetID uuid.UUID, orgID *uuid.UUID, code string, plateNo string) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, $3, id, $5, $4, 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID, orgID, code, plateNo,
	)
	if err != nil {
		t.Fatalf("seed vehicle asset %s: %v", code, err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO vehicle_profiles (asset_id, tenant_id, plate_no)
		VALUES ($1, $2, $3)`,
		assetID, tenantID, plateNo,
	)
	if err != nil {
		t.Fatalf("seed vehicle profile %s: %v", code, err)
	}
}

func seedAssetAlert(t *testing.T, db execer, tenantID uuid.UUID, assetID uuid.UUID, status string, severity string, seenAt time.Time) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	alertID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, asset_id, type, severity, status,
			fingerprint, title, description, triggered_at, last_seen_at
		)
		VALUES ($1, $2, $3, 'overspeed', $4, $5, $6, 'Asset Alert', 'Asset alert', $7, $7)`,
		alertID, tenantID, assetID, severity, status, "fp-"+alertID.String(), seenAt,
	)
	if err != nil {
		t.Fatalf("seed %s %s asset alert: %v", status, severity, err)
	}
	return alertID
}

func assetListItemsByID(items []AssetListItem) map[uuid.UUID]AssetListItem {
	out := make(map[uuid.UUID]AssetListItem, len(items))
	for _, item := range items {
		out[item.ID] = item
	}
	return out
}

func assertAssetListItemIDs(t *testing.T, items []AssetListItem, want ...uuid.UUID) {
	t.Helper()
	got := make(map[uuid.UUID]bool, len(items))
	for _, item := range items {
		got[item.ID] = true
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d asset items, got %d: %#v", len(want), len(got), items)
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("expected asset item %s in %#v", id, items)
		}
	}
}

func assertVehicleIDs(t *testing.T, vehicles []*VehicleAsset, want ...uuid.UUID) {
	t.Helper()
	got := make(map[uuid.UUID]bool, len(vehicles))
	for _, vehicle := range vehicles {
		got[vehicle.ID] = true
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d vehicles, got %d: %#v", len(want), len(got), vehicles)
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("expected vehicle %s in %#v", id, vehicles)
		}
	}
}
