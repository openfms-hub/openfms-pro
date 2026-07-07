package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

func TestTelemetryRepositoryInsertObservationUpdatesSnapshots(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	slug := "telemetry-observation-test-" + tenantID.String()
	ts := time.Date(2026, 7, 5, 13, 20, 0, 0, time.UTC)

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Telemetry Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', '013800001001', '013800001001', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, '沪A1002', 'telemetry-vehicle', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (tenant_id, asset_id, device_id, binding_role, status, effective_from)
		VALUES ($1, $2, $3, 'primary_tracker', 'active', $4::timestamptz - INTERVAL '1 minute')`,
		tenantID, assetID, deviceID, ts,
	)
	if err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	repo := NewTelemetryRepository(db)
	err = repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001001",
		Ts:               ts,
		ReceivedAt:       ts.Add(2 * time.Second),
		Lat:              31.2304,
		Lng:              121.4737,
		Speed:            36.5,
		Heading:          88,
		Altitude:         12.3,
		Satellites:       9,
		Ignition:         true,
		Odometer:         1024.5,
		FuelLevel:        floatPtr(73.5),
		SensorPayload: map[string]any{
			"door": "closed",
		},
		Quality: map[string]any{
			"source": "test",
		},
	})
	if err != nil {
		t.Fatalf("InsertObservation returned error: %v", err)
	}

	var lng float64
	var lat float64
	err = db.QueryRowContext(ctx, `
		SELECT ST_X(position), ST_Y(position)
		FROM telemetry_observations
		WHERE tenant_id = $1 AND device_id = $2 AND ts = $3`,
		tenantID, deviceID, ts,
	).Scan(&lng, &lat)
	if err != nil {
		t.Fatalf("query observation point: %v", err)
	}
	if lng != 121.4737 || lat != 31.2304 {
		t.Fatalf("unexpected point lng/lat: %f/%f", lng, lat)
	}

	var snapshotDeviceID uuid.UUID
	var snapshotTs time.Time
	var snapshotSpeed float64
	err = db.QueryRowContext(ctx, `
		SELECT current_device_id, last_telemetry_at, speed
		FROM asset_state_snapshots
		WHERE asset_id = $1`,
		assetID,
	).Scan(&snapshotDeviceID, &snapshotTs, &snapshotSpeed)
	if err != nil {
		t.Fatalf("query asset snapshot: %v", err)
	}
	if snapshotDeviceID != deviceID || !snapshotTs.Equal(ts) || snapshotSpeed != 36.5 {
		t.Fatalf("unexpected asset snapshot device=%s ts=%s speed=%f", snapshotDeviceID, snapshotTs, snapshotSpeed)
	}

	var lastSeen time.Time
	var onlineStatus string
	err = db.QueryRowContext(ctx, `
		SELECT last_seen_at, online_status
		FROM device_state_snapshots
		WHERE device_id = $1`,
		deviceID,
	).Scan(&lastSeen, &onlineStatus)
	if err != nil {
		t.Fatalf("query device snapshot: %v", err)
	}
	if !lastSeen.Equal(ts) || onlineStatus != "online" {
		t.Fatalf("unexpected device snapshot lastSeen=%s status=%s", lastSeen, onlineStatus)
	}
}

func TestTelemetryRepositoryQueriesTargetObservations(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	slug := "telemetry-query-test-" + tenantID.String()
	from := time.Date(2026, 7, 5, 13, 0, 0, 0, time.UTC)
	firstTs := from.Add(5 * time.Minute)
	secondTs := from.Add(10 * time.Minute)

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Telemetry Query Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', '013800001002', '013800001002', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, '沪A1003', 'telemetry-query-vehicle', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed asset: %v", err)
	}

	repo := NewTelemetryRepository(db)
	for idx, ts := range []time.Time{firstTs, secondTs} {
		err = repo.InsertObservation(ctx, &TelemetryObservation{
			TenantID:         tenantID,
			AssetID:          &assetID,
			DeviceID:         deviceID,
			IdentityID:       &identityID,
			AssetType:        "vehicle",
			DeviceType:       "gps_tracker",
			Protocol:         "jtt808",
			ObservedDeviceID: "013800001002",
			Ts:               ts,
			Lat:              31.0 + float64(idx),
			Lng:              121.0 + float64(idx),
			Speed:            10 + float64(idx),
			Odometer:         100 + float64(idx*20),
		})
		if err != nil {
			t.Fatalf("InsertObservation %d returned error: %v", idx, err)
		}
	}

	latest, err := repo.GetLatestWithTenant(ctx, "013800001002", tenantID.String())
	if err != nil {
		t.Fatalf("GetLatestWithTenant returned error: %v", err)
	}
	if !latest.Ts.Equal(secondTs) || latest.Lat != 32.0 || latest.Lng != 122.0 {
		t.Fatalf("unexpected latest telemetry: %#v", latest)
	}
	if latest.AssetID == nil || *latest.AssetID != assetID {
		t.Fatalf("expected latest asset id %s, got %#v", assetID, latest.AssetID)
	}

	track, err := repo.GetTrackWithTenant(ctx, "013800001002", tenantID.String(), from, from.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("GetTrackWithTenant returned error: %v", err)
	}
	if len(track) != 2 {
		t.Fatalf("expected 2 track points, got %d", len(track))
	}

	stats, err := repo.GetStatsWithTenant(ctx, "013800001002", tenantID.String(), from, from.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("GetStatsWithTenant returned error: %v", err)
	}
	if stats.Mileage != 20 {
		t.Fatalf("expected mileage 20, got %f", stats.Mileage)
	}
}

func TestTelemetryRepositoryListAssetTrack(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	otherAssetID := uuid.New()
	slug := "telemetry-asset-track-test-" + tenantID.String()
	from := time.Date(2026, 7, 6, 8, 0, 0, 0, time.UTC)
	firstTs := from.Add(15 * time.Minute)
	secondTs := from.Add(30 * time.Minute)

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Asset Track Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', '013800001003', '013800001003', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	for _, asset := range []struct {
		id   uuid.UUID
		code string
		name string
	}{
		{assetID, "asset-track-vehicle", "沪E9001"},
		{otherAssetID, "asset-track-other", "沪E9002"},
	} {
		_, err = db.ExecContext(ctx, `
			INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
			SELECT $1, $2, id, $3, $4, 'active', 'operating'
			FROM asset_types
			WHERE code = 'vehicle'`,
			asset.id, tenantID, asset.name, asset.code,
		)
		if err != nil {
			t.Fatalf("seed asset %s: %v", asset.code, err)
		}
	}

	repo := NewTelemetryRepository(db)
	for idx, ts := range []time.Time{secondTs, firstTs} {
		err = repo.InsertObservation(ctx, &TelemetryObservation{
			TenantID:         tenantID,
			AssetID:          &assetID,
			DeviceID:         deviceID,
			IdentityID:       &identityID,
			AssetType:        "vehicle",
			DeviceType:       "gps_tracker",
			Protocol:         "jtt808",
			ObservedDeviceID: "013800001003",
			Ts:               ts,
			Lat:              31.0 + float64(idx),
			Lng:              121.0 + float64(idx),
			Speed:            20 + float64(idx),
			Heading:          90 + float64(idx),
		})
		if err != nil {
			t.Fatalf("InsertObservation %d returned error: %v", idx, err)
		}
	}
	err = repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &otherAssetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "gps_tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001003",
		Ts:               from.Add(45 * time.Minute),
		Lat:              35,
		Lng:              125,
	})
	if err != nil {
		t.Fatalf("InsertObservation other asset returned error: %v", err)
	}

	track, err := repo.ListAssetTrack(ctx, tenantID, assetID, from, from.Add(time.Hour))
	if err != nil {
		t.Fatalf("ListAssetTrack returned error: %v", err)
	}
	if len(track) != 2 {
		t.Fatalf("expected 2 track points, got %d", len(track))
	}
	if !track[0].Ts.Equal(firstTs) || !track[1].Ts.Equal(secondTs) {
		t.Fatalf("expected ascending track order, got %s then %s", track[0].Ts, track[1].Ts)
	}
	for _, point := range track {
		if point.AssetID == nil || *point.AssetID != assetID {
			t.Fatalf("expected asset id %s, got %#v", assetID, point.AssetID)
		}
	}
}

func TestTelemetryRepositoryInsertWithTenantRecordsUnknownDevice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	slug := "telemetry-unknown-test-" + tenantID.String()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Unknown Telemetry Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	repo := NewTelemetryRepository(db)
	err = repo.InsertWithTenant(ctx, &protocol.NormalizedTelemetry{
		DeviceID:         "099999999999",
		Protocol:         "jtt808",
		ObservedDeviceID: "099999999999",
		Timestamp:        time.Date(2026, 7, 5, 14, 0, 0, 0, time.UTC),
		Latitude:         31.23,
		Longitude:        121.47,
	}, tenantID.String())
	if err != nil {
		t.Fatalf("InsertWithTenant returned error: %v", err)
	}

	var seenCount int
	err = db.QueryRowContext(ctx, `
		SELECT seen_count
		FROM unknown_devices
		WHERE tenant_hint = $1
		  AND protocol = 'jtt808'
		  AND identity_type = 'terminal_id'
		  AND normalized_value = '099999999999'`,
		tenantID,
	).Scan(&seenCount)
	if err != nil {
		t.Fatalf("query unknown device: %v", err)
	}
	if seenCount != 1 {
		t.Fatalf("expected seen_count 1, got %d", seenCount)
	}
}

func floatPtr(v float64) *float64 {
	return &v
}
