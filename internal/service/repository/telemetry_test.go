package repository

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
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
	if !lastSeen.Equal(ts.Add(2*time.Second)) || onlineStatus != "online" {
		t.Fatalf("unexpected device snapshot lastSeen=%s status=%s", lastSeen, onlineStatus)
	}
}

func TestTelemetryRepositoryKeepsLatestSnapshotForOutOfOrderTelemetry(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	ts := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	seedTelemetryTarget(t, db, tenantID, deviceID, identityID, assetID, "telemetry-out-of-order-"+tenantID.String(), "013800001101", ts)

	repo := NewTelemetryRepository(db)
	newerReceivedAt := ts.Add(10*time.Minute + 30*time.Second)
	if err := repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001101",
		Ts:               ts.Add(10 * time.Minute),
		ReceivedAt:       newerReceivedAt,
		Lat:              31.8,
		Lng:              121.8,
		Speed:            80,
		BatteryLevel:     floatPtr(80),
		Quality:          map[string]any{"marker": "newer"},
	}); err != nil {
		t.Fatalf("insert newer observation: %v", err)
	}
	olderReceivedAt := ts.Add(5 * time.Minute)
	if err := repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001101",
		Ts:               ts,
		ReceivedAt:       olderReceivedAt,
		Lat:              30.1,
		Lng:              120.1,
		Speed:            12,
		BatteryLevel:     floatPtr(12),
		Quality:          map[string]any{"marker": "older"},
	}); err != nil {
		t.Fatalf("insert older observation: %v", err)
	}

	var snapshotTs time.Time
	var snapshotSpeed float64
	var snapshotLng float64
	var snapshotLat float64
	if err := db.QueryRowContext(ctx, `
		SELECT last_telemetry_at, speed, ST_X(last_position), ST_Y(last_position)
		FROM asset_state_snapshots
		WHERE asset_id = $1`,
		assetID,
	).Scan(&snapshotTs, &snapshotSpeed, &snapshotLng, &snapshotLat); err != nil {
		t.Fatalf("query asset snapshot: %v", err)
	}
	if !snapshotTs.Equal(ts.Add(10*time.Minute)) || snapshotSpeed != 80 || snapshotLng != 121.8 || snapshotLat != 31.8 {
		t.Fatalf("older telemetry overwrote asset snapshot ts=%s speed=%f lng/lat=%f/%f", snapshotTs, snapshotSpeed, snapshotLng, snapshotLat)
	}

	var lastSeen time.Time
	var batteryLevel float64
	var statePayload []byte
	if err := db.QueryRowContext(ctx, `
		SELECT last_seen_at, battery_level, state_payload
		FROM device_state_snapshots
		WHERE device_id = $1`,
		deviceID,
	).Scan(&lastSeen, &batteryLevel, &statePayload); err != nil {
		t.Fatalf("query device snapshot: %v", err)
	}
	if !lastSeen.Equal(newerReceivedAt) {
		t.Fatalf("device last_seen_at should not regress, got %s want %s", lastSeen, newerReceivedAt)
	}
	var stateQuality map[string]any
	if err := json.Unmarshal(statePayload, &stateQuality); err != nil {
		t.Fatalf("unmarshal device state payload: %v", err)
	}
	if batteryLevel != 80 || stateQuality["marker"] != "newer" {
		t.Fatalf("older telemetry should not replace newer device state battery=%f payload=%s", batteryLevel, statePayload)
	}
}

func TestTelemetryRepositoryPreservesSameTimestampObservations(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	ts := time.Date(2026, 9, 1, 11, 0, 0, 0, time.UTC)
	seedTelemetryTarget(t, db, tenantID, deviceID, identityID, assetID, "telemetry-same-ts-"+tenantID.String(), "013800001102", ts)

	repo := NewTelemetryRepository(db)
	for idx, lng := range []float64{121.1, 121.2} {
		if err := repo.InsertObservation(ctx, &TelemetryObservation{
			TenantID:         tenantID,
			AssetID:          &assetID,
			DeviceID:         deviceID,
			IdentityID:       &identityID,
			AssetType:        "vehicle",
			DeviceType:       "tracker",
			Protocol:         "jtt808",
			ObservedDeviceID: "013800001102",
			Ts:               ts,
			ReceivedAt:       ts.Add(time.Duration(idx) * time.Second),
			Lat:              31.1 + float64(idx)/10,
			Lng:              lng,
			Speed:            float64(30 + idx),
		}); err != nil {
			t.Fatalf("insert same timestamp observation %d: %v", idx, err)
		}
	}

	rows, err := db.QueryContext(ctx, `
		SELECT ingest_seq, lng
		FROM telemetry_observations
		WHERE tenant_id = $1 AND device_id = $2 AND ts = $3
		ORDER BY ingest_seq ASC`,
		tenantID, deviceID, ts,
	)
	if err != nil {
		t.Fatalf("query observations: %v", err)
	}
	defer rows.Close()
	var gotSeq []int
	var gotLng []float64
	for rows.Next() {
		var seq int
		var lng float64
		if err := rows.Scan(&seq, &lng); err != nil {
			t.Fatalf("scan observation: %v", err)
		}
		gotSeq = append(gotSeq, seq)
		gotLng = append(gotLng, lng)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows error: %v", err)
	}
	if len(gotSeq) != 2 || gotSeq[0] != 0 || gotSeq[1] != 1 || gotLng[0] != 121.1 || gotLng[1] != 121.2 {
		t.Fatalf("unexpected same timestamp observations seq=%v lng=%v", gotSeq, gotLng)
	}
}

func TestTelemetryRepositoryPreservesConcurrentSameTimestampObservations(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	ts := time.Date(2026, 9, 1, 11, 30, 0, 0, time.UTC)
	seedTelemetryTarget(t, db, tenantID, deviceID, identityID, assetID, "telemetry-concurrent-"+tenantID.String(), "013800001104", ts)

	repo := NewTelemetryRepository(db)
	const observationCount = 6
	var wg sync.WaitGroup
	errs := make(chan error, observationCount)
	for idx := 0; idx < observationCount; idx++ {
		idx := idx
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- repo.InsertObservation(ctx, &TelemetryObservation{
				TenantID:         tenantID,
				AssetID:          &assetID,
				DeviceID:         deviceID,
				IdentityID:       &identityID,
				AssetType:        "vehicle",
				DeviceType:       "tracker",
				Protocol:         "jtt808",
				ObservedDeviceID: "013800001104",
				Ts:               ts,
				ReceivedAt:       ts.Add(time.Duration(idx) * time.Second),
				Lat:              31.5 + float64(idx)/100,
				Lng:              121.5 + float64(idx)/100,
				Speed:            float64(50 + idx),
			})
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("insert concurrent same timestamp observation: %v", err)
		}
	}

	var count int
	var minSeq int
	var maxSeq int
	var distinctSeq int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*), MIN(ingest_seq), MAX(ingest_seq), COUNT(DISTINCT ingest_seq)
		FROM telemetry_observations
		WHERE tenant_id = $1 AND device_id = $2 AND ts = $3`,
		tenantID, deviceID, ts,
	).Scan(&count, &minSeq, &maxSeq, &distinctSeq); err != nil {
		t.Fatalf("query concurrent observations: %v", err)
	}
	if count != observationCount || distinctSeq != observationCount || minSeq != 0 || maxSeq != observationCount-1 {
		t.Fatalf("unexpected concurrent ingest_seq count=%d distinct=%d min=%d max=%d", count, distinctSeq, minSeq, maxSeq)
	}
}

func TestTelemetryRepositoryRejectsInvalidCurrentStateQuality(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	ts := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	seedTelemetryTarget(t, db, tenantID, deviceID, identityID, assetID, "telemetry-invalid-quality-"+tenantID.String(), "013800001103", ts)

	repo := NewTelemetryRepository(db)
	if err := repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001103",
		Ts:               ts,
		ReceivedAt:       ts.Add(time.Second),
		Lat:              31.3,
		Lng:              121.3,
		Speed:            40,
	}); err != nil {
		t.Fatalf("insert valid observation: %v", err)
	}
	if err := repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001103",
		Ts:               ts.Add(2 * time.Minute),
		ReceivedAt:       ts.Add(2*time.Minute + time.Second),
		Lat:              0,
		Lng:              0,
		Speed:            99,
	}); err != nil {
		t.Fatalf("insert invalid position observation: %v", err)
	}
	if err := repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001103",
		Ts:               ts.Add(20 * time.Minute),
		ReceivedAt:       ts.Add(3 * time.Second),
		Lat:              31.4,
		Lng:              121.4,
		Speed:            100,
	}); err != nil {
		t.Fatalf("insert future time observation: %v", err)
	}

	var snapshotTs time.Time
	var snapshotSpeed float64
	if err := db.QueryRowContext(ctx, `
		SELECT last_telemetry_at, speed
		FROM asset_state_snapshots
		WHERE asset_id = $1`,
		assetID,
	).Scan(&snapshotTs, &snapshotSpeed); err != nil {
		t.Fatalf("query asset snapshot: %v", err)
	}
	if !snapshotTs.Equal(ts) || snapshotSpeed != 40 {
		t.Fatalf("invalid observation polluted snapshot ts=%s speed=%f", snapshotTs, snapshotSpeed)
	}

	var qualityRaw []byte
	if err := db.QueryRowContext(ctx, `
		SELECT quality
		FROM telemetry_observations
		WHERE tenant_id = $1 AND device_id = $2 AND ts = $3`,
		tenantID, deviceID, ts.Add(2*time.Minute),
	).Scan(&qualityRaw); err != nil {
		t.Fatalf("query invalid position quality: %v", err)
	}
	var quality map[string]any
	if err := json.Unmarshal(qualityRaw, &quality); err != nil {
		t.Fatalf("unmarshal quality: %v", err)
	}
	if quality["invalid_position"] != true || quality["rejection_reason"] != "invalid_position" {
		t.Fatalf("expected invalid position quality, got %#v", quality)
	}

	if err := db.QueryRowContext(ctx, `
		SELECT quality
		FROM telemetry_observations
		WHERE tenant_id = $1 AND device_id = $2 AND ts = $3`,
		tenantID, deviceID, ts.Add(20*time.Minute),
	).Scan(&qualityRaw); err != nil {
		t.Fatalf("query future time quality: %v", err)
	}
	quality = map[string]any{}
	if err := json.Unmarshal(qualityRaw, &quality); err != nil {
		t.Fatalf("unmarshal future quality: %v", err)
	}
	if quality["invalid_time"] != true || quality["rejection_reason"] != "future_timestamp" {
		t.Fatalf("expected future time quality, got %#v", quality)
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
	// A point with an out-of-range longitude is stored with quality.invalid_position and
	// must never reach the track, otherwise it stretches the map viewport.
	err = repo.InsertObservation(ctx, &TelemetryObservation{
		TenantID:         tenantID,
		AssetID:          &assetID,
		DeviceID:         deviceID,
		IdentityID:       &identityID,
		AssetType:        "vehicle",
		DeviceType:       "gps_tracker",
		Protocol:         "jtt808",
		ObservedDeviceID: "013800001003",
		Ts:               from.Add(20 * time.Minute),
		Lat:              31.5,
		Lng:              4220.98,
	})
	if err != nil {
		t.Fatalf("InsertObservation invalid position returned error: %v", err)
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

func seedTelemetryTarget(t *testing.T, db execer, tenantID uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, assetID uuid.UUID, slug string, terminalID string, ts time.Time) {
	t.Helper()
	ctx := context.Background()
	seedTargetDevice(t, db, tenantID, deviceID, slug, "Telemetry Correctness Device", "demo-jtt808-tracker", "jtt808")
	if _, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', $4, $4, 'verified')`,
		identityID, tenantID, deviceID, terminalID,
	); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, $3, $3, 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID, "asset-"+assetID.String(),
	); err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (tenant_id, asset_id, device_id, binding_role, status, effective_from)
		VALUES ($1, $2, $3, 'primary_tracker', 'active', $4::timestamptz - INTERVAL '1 minute')`,
		tenantID, assetID, deviceID, ts,
	); err != nil {
		t.Fatalf("seed binding: %v", err)
	}
}

func TestTelemetryRepositoryDoesNotRevertNewerOfflineStatus(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	assetID := uuid.New()
	ts := time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC)
	seedTelemetryTarget(t, db, tenantID, deviceID, identityID, assetID, "telemetry-offline-race-"+tenantID.String(), "013800001201", ts)

	repo := NewTelemetryRepository(db)
	insert := func(offset time.Duration) {
		t.Helper()
		at := ts.Add(offset)
		if err := repo.InsertObservation(ctx, &TelemetryObservation{
			TenantID:         tenantID,
			AssetID:          &assetID,
			DeviceID:         deviceID,
			IdentityID:       &identityID,
			AssetType:        "vehicle",
			DeviceType:       "tracker",
			Protocol:         "jtt808",
			ObservedDeviceID: "013800001201",
			Ts:               at,
			ReceivedAt:       at,
			Lat:              31.8,
			Lng:              121.8,
			Speed:            10,
		}); err != nil {
			t.Fatalf("insert observation at +%s: %v", offset, err)
		}
	}
	deviceStatus := func() (string, time.Time) {
		t.Helper()
		var status string
		var lastSeen time.Time
		if err := db.QueryRowContext(ctx, `
			SELECT online_status, last_seen_at
			FROM device_state_snapshots
			WHERE device_id = $1`,
			deviceID,
		).Scan(&status, &lastSeen); err != nil {
			t.Fatalf("query device snapshot: %v", err)
		}
		return status, lastSeen
	}

	insert(0)
	if status, _ := deviceStatus(); status != "online" {
		t.Fatalf("first telemetry should mark device online, got %s", status)
	}

	// The gateway reports the disconnect; the offline record is newer than the last telemetry received.
	if _, err := db.ExecContext(ctx, `
		UPDATE device_state_snapshots
		SET online_status = 'offline', updated_at = $2
		WHERE device_id = $1`,
		deviceID, ts.Add(10*time.Second),
	); err != nil {
		t.Fatalf("mark device offline: %v", err)
	}

	// Telemetry received before the offline record but persisted afterwards must not revive the device.
	insert(5 * time.Second)
	status, lastSeen := deviceStatus()
	if status != "offline" {
		t.Fatalf("late telemetry overwrote newer offline status, got %s", status)
	}
	if !lastSeen.Equal(ts.Add(5 * time.Second)) {
		t.Fatalf("last_seen_at should still advance, got %s want %s", lastSeen, ts.Add(5*time.Second))
	}

	// Telemetry received after the offline record means the device reconnected.
	insert(20 * time.Second)
	if status, _ := deviceStatus(); status != "online" {
		t.Fatalf("telemetry after the offline record should restore online, got %s", status)
	}
}

func TestTelemetryRepositoryGetLatestByDeviceIDWithoutIdentity(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	slug := "telemetry-latest-by-device-" + tenantID.String()
	base := time.Date(2026, 7, 5, 13, 5, 0, 0, time.UTC)

	// No device_identities row: the device has telemetry but no IMEI to look it up by.
	seedTargetDevice(t, db, tenantID, deviceID, slug, "Latest By Device", "demo-jtt808-tracker", "jtt808")
	repo := NewTelemetryRepository(db)
	for idx, ts := range []time.Time{base, base.Add(5 * time.Minute)} {
		err := repo.InsertObservation(ctx, &TelemetryObservation{
			TenantID:         tenantID,
			DeviceID:         deviceID,
			AssetType:        "vehicle",
			DeviceType:       "gps_tracker",
			Protocol:         "jtt808",
			ObservedDeviceID: "no-identity-device",
			Ts:               ts,
			Lat:              31.0 + float64(idx),
			Lng:              121.0 + float64(idx),
		})
		if err != nil {
			t.Fatalf("InsertObservation %d returned error: %v", idx, err)
		}
	}

	latest, err := repo.GetLatestByDeviceID(ctx, tenantID, deviceID)
	if err != nil {
		t.Fatalf("GetLatestByDeviceID returned error: %v", err)
	}
	if !latest.Ts.Equal(base.Add(5*time.Minute)) || latest.Lat != 32.0 || latest.Lng != 122.0 {
		t.Fatalf("unexpected latest telemetry: %#v", latest)
	}

	// The identity based lookup cannot find this device; that is the gap GetLatestByDeviceID closes.
	if _, err := repo.GetLatestWithTenant(ctx, "no-identity-device", tenantID.String()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected identity lookup to report not found, got %v", err)
	}
	if _, err := repo.GetLatestByDeviceID(ctx, tenantID, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected unknown device to report not found, got %v", err)
	}
	if _, err := repo.GetLatestByDeviceID(ctx, uuid.New(), deviceID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected other tenant to report not found, got %v", err)
	}
}
