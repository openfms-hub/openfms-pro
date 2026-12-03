package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

var errUnknownTelemetryRecorded = errors.New("unknown telemetry recorded")

type TelemetryRecord struct {
	DeviceID    string
	AssetID     *uuid.UUID
	DeviceUUID  *uuid.UUID
	Ts          time.Time
	Lat         float64
	Lng         float64
	Speed       float64
	Heading     float64
	Altitude    float64
	Ignition    bool
	Odometer    float64
	FuelLevel   *float64
	Temperature *float64
	Satellites  int
	Alarms      json.RawMessage
	RawProtocol string
	TenantID    string
}

type TelemetryObservation struct {
	TenantID         uuid.UUID
	OrgID            *uuid.UUID
	AssetID          *uuid.UUID
	DeviceID         uuid.UUID
	IdentityID       *uuid.UUID
	AssetType        string
	DeviceType       string
	Protocol         string
	ObservedDeviceID string
	Ts               time.Time
	ReceivedAt       time.Time
	IngestSeq        int
	Lat              float64
	Lng              float64
	Altitude         float64
	Speed            float64
	Heading          float64
	Accuracy         float64
	Satellites       int
	Ignition         bool
	Odometer         float64
	FuelLevel        *float64
	BatteryLevel     *float64
	SensorPayload    map[string]any
	Quality          map[string]any
	RawMessageID     *uuid.UUID
}

type TelemetryStats struct {
	DeviceID   string
	StartTime  time.Time
	EndTime    time.Time
	Mileage    float64
	OnlineTime time.Duration
	AlertCount int
}

type TelemetryRepository interface {
	Insert(ctx context.Context, tel *protocol.NormalizedTelemetry) error
	InsertWithTenant(ctx context.Context, tel *protocol.NormalizedTelemetry, tenantID string) error
	InsertObservation(ctx context.Context, observation *TelemetryObservation) error
	GetLatest(ctx context.Context, deviceID string) (*TelemetryRecord, error)
	GetLatestWithTenant(ctx context.Context, deviceID, tenantID string) (*TelemetryRecord, error)
	// GetLatestByDeviceID reads the newest observation by the internal device id, so a device without identity rows still resolves.
	GetLatestByDeviceID(ctx context.Context, tenantID, deviceID uuid.UUID) (*TelemetryRecord, error)
	GetTrack(ctx context.Context, deviceID string, from, to time.Time) ([]TelemetryRecord, error)
	GetTrackWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) ([]TelemetryRecord, error)
	ListAssetTrack(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, from, to time.Time) ([]TelemetryRecord, error)
	GetStats(ctx context.Context, deviceID string, from, to time.Time) (*TelemetryStats, error)
	GetStatsWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) (*TelemetryStats, error)
}

type pgTelemetryRepository struct {
	db *sql.DB
}

func NewTelemetryRepository(db *sql.DB) TelemetryRepository {
	return &pgTelemetryRepository{db: db}
}

func (r *pgTelemetryRepository) Insert(ctx context.Context, tel *protocol.NormalizedTelemetry) error {
	return r.InsertWithTenant(ctx, tel, "default")
}

func (r *pgTelemetryRepository) InsertWithTenant(ctx context.Context, tel *protocol.NormalizedTelemetry, tenantID string) error {
	observation, err := r.observationFromNormalizedTelemetry(ctx, tel, tenantID)
	if err != nil {
		if errors.Is(err, errUnknownTelemetryRecorded) {
			return nil
		}
		return err
	}
	return r.InsertObservation(ctx, observation)
}

func (r *pgTelemetryRepository) InsertObservation(ctx context.Context, observation *TelemetryObservation) error {
	if observation == nil {
		return errors.New("telemetry observation is nil")
	}
	if observation.TenantID == uuid.Nil {
		return errors.New("telemetry observation tenant id is required")
	}
	if observation.DeviceID == uuid.Nil {
		return errors.New("telemetry observation device id is required")
	}
	if observation.Protocol == "" {
		observation.Protocol = "unknown"
	}
	if observation.ObservedDeviceID == "" {
		observation.ObservedDeviceID = observation.DeviceID.String()
	}
	timestampFallback := observation.Ts.IsZero()
	if observation.Ts.IsZero() {
		observation.Ts = time.Now().UTC()
	}
	if observation.ReceivedAt.IsZero() {
		observation.ReceivedAt = time.Now().UTC()
	}
	qualityMap := normalizeTelemetryQuality(observation.Quality, timestampFallback, observation.Ts, observation.ReceivedAt, observation.Lat, observation.Lng)
	observation.Quality = qualityMap
	validPosition := isValidTelemetryPosition(observation.Lat, observation.Lng)
	validTelemetryTime := isValidTelemetryTime(observation.Ts, observation.ReceivedAt)
	snapshotEligible := validPosition && validTelemetryTime
	if observation.AssetType == "" && observation.AssetID != nil {
		_ = r.db.QueryRowContext(ctx, `
			SELECT asset_type.code
			FROM assets asset
			JOIN asset_types asset_type ON asset_type.id = asset.asset_type_id
			WHERE asset.id = $1 AND asset.tenant_id = $2`,
			*observation.AssetID, observation.TenantID,
		).Scan(&observation.AssetType)
	}
	if observation.DeviceType == "" {
		_ = r.db.QueryRowContext(ctx, `
			SELECT COALESCE(model.device_type, '')
			FROM devices device
			LEFT JOIN device_models model ON model.id = device.model_id
			WHERE device.id = $1 AND device.tenant_id = $2`,
			observation.DeviceID, observation.TenantID,
		).Scan(&observation.DeviceType)
	}

	sensorPayload, err := json.Marshal(mapOrEmpty(observation.SensorPayload))
	if err != nil {
		return fmt.Errorf("marshal sensor payload: %w", err)
	}
	quality, err := json.Marshal(mapOrEmpty(qualityMap))
	if err != nil {
		return fmt.Errorf("marshal quality: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert telemetry observation: %w", err)
	}
	defer tx.Rollback()

	autoIngestSeq := observation.IngestSeq == 0
	if autoIngestSeq {
		if _, err := tx.ExecContext(ctx, `
			SELECT pg_advisory_xact_lock(hashtextextended($1::TEXT || ':' || $2::TEXT || ':' || $3::TEXT, 0))`,
			observation.TenantID,
			observation.DeviceID,
			observation.Ts.Format(time.RFC3339Nano),
		); err != nil {
			return fmt.Errorf("lock telemetry ingest seq: %w", err)
		}
		if err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(ingest_seq), -1) + 1
			FROM telemetry_observations
			WHERE tenant_id = $1 AND device_id = $2 AND ts = $3`,
			observation.TenantID,
			observation.DeviceID,
			observation.Ts,
		).Scan(&observation.IngestSeq); err != nil {
			return fmt.Errorf("allocate telemetry ingest seq: %w", err)
		}
	}

	if err := insertTelemetryObservationFact(ctx, tx, observation, string(sensorPayload), string(quality), validPosition, !autoIngestSeq); err != nil {
		return fmt.Errorf("insert telemetry observation: %w", err)
	}

	if observation.AssetID != nil && snapshotEligible {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO asset_state_snapshots (
				asset_id, tenant_id, last_telemetry_at, last_position, coord_system,
				speed, heading, altitude, online_status, motion_status, ignition,
				fuel_level, battery_level, odometer, current_device_id, sensor_state, updated_at
			)
			VALUES (
				$1, $2, $3, ST_SetSRID(ST_MakePoint($4, $5), 4326), 'wgs84',
				$6, $7, $8, 'online',
				CASE WHEN COALESCE($6::DOUBLE PRECISION, 0) > 5 THEN 'moving' WHEN $9::BOOLEAN THEN 'idle' ELSE 'stopped' END,
				$9, $10, $11, $12, $13, $14::jsonb, NOW()
			)
			ON CONFLICT (asset_id) DO UPDATE
			SET last_telemetry_at = EXCLUDED.last_telemetry_at,
			    last_position = EXCLUDED.last_position,
			    coord_system = EXCLUDED.coord_system,
			    speed = EXCLUDED.speed,
			    heading = EXCLUDED.heading,
			    altitude = EXCLUDED.altitude,
			    online_status = EXCLUDED.online_status,
			    motion_status = EXCLUDED.motion_status,
			    ignition = EXCLUDED.ignition,
			    fuel_level = EXCLUDED.fuel_level,
			    battery_level = EXCLUDED.battery_level,
			    odometer = EXCLUDED.odometer,
			    current_device_id = EXCLUDED.current_device_id,
			    sensor_state = EXCLUDED.sensor_state,
			    updated_at = NOW()
			WHERE asset_state_snapshots.last_telemetry_at IS NULL
			   OR EXCLUDED.last_telemetry_at > asset_state_snapshots.last_telemetry_at`,
			*observation.AssetID,
			observation.TenantID,
			observation.Ts,
			observation.Lng,
			observation.Lat,
			observation.Speed,
			observation.Heading,
			observation.Altitude,
			observation.Ignition,
			observation.FuelLevel,
			observation.BatteryLevel,
			observation.Odometer,
			observation.DeviceID,
			string(sensorPayload),
		)
		if err != nil {
			return fmt.Errorf("upsert asset state snapshot: %w", err)
		}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO device_state_snapshots (
			device_id, tenant_id, online_status, last_seen_at, battery_level, state_payload, updated_at
		)
		VALUES ($1, $2, 'online', $3, $4, $5::jsonb, NOW())
		ON CONFLICT (device_id) DO UPDATE
		SET tenant_id = EXCLUDED.tenant_id,
		    online_status = CASE
		        WHEN device_state_snapshots.online_status = 'offline'
		         AND device_state_snapshots.updated_at > EXCLUDED.last_seen_at
		        THEN device_state_snapshots.online_status
		        ELSE EXCLUDED.online_status
		    END,
		    last_seen_at = GREATEST(COALESCE(device_state_snapshots.last_seen_at, EXCLUDED.last_seen_at), EXCLUDED.last_seen_at),
		    battery_level = CASE
		        WHEN device_state_snapshots.last_seen_at IS NULL
		          OR EXCLUDED.last_seen_at >= device_state_snapshots.last_seen_at
		        THEN EXCLUDED.battery_level
		        ELSE device_state_snapshots.battery_level
		    END,
		    state_payload = CASE
		        WHEN device_state_snapshots.last_seen_at IS NULL
		          OR EXCLUDED.last_seen_at >= device_state_snapshots.last_seen_at
		        THEN EXCLUDED.state_payload
		        ELSE device_state_snapshots.state_payload
		    END,
		    updated_at = CASE
		        WHEN device_state_snapshots.online_status = 'offline'
		         AND device_state_snapshots.updated_at > EXCLUDED.last_seen_at
		        THEN device_state_snapshots.updated_at
		        ELSE NOW()
		    END`,
		observation.DeviceID,
		observation.TenantID,
		observation.ReceivedAt,
		observation.BatteryLevel,
		string(quality),
	)
	if err != nil {
		return fmt.Errorf("upsert device state snapshot: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit telemetry observation: %w", err)
	}
	return nil
}

func insertTelemetryObservationFact(ctx context.Context, tx *sql.Tx, observation *TelemetryObservation, sensorPayload string, quality string, validPosition bool, allowUpdate bool) error {
	conflictClause := `
		ON CONFLICT (tenant_id, device_id, ts, ingest_seq) DO NOTHING`
	if allowUpdate {
		conflictClause = `
		ON CONFLICT (tenant_id, device_id, ts, ingest_seq) DO UPDATE
		SET org_id = EXCLUDED.org_id,
		    asset_id = EXCLUDED.asset_id,
		    identity_id = EXCLUDED.identity_id,
		    asset_type = EXCLUDED.asset_type,
		    device_type = EXCLUDED.device_type,
		    protocol = EXCLUDED.protocol,
		    observed_device_id = EXCLUDED.observed_device_id,
		    received_at = EXCLUDED.received_at,
		    position = EXCLUDED.position,
		    coord_system = EXCLUDED.coord_system,
		    lat = EXCLUDED.lat,
		    lng = EXCLUDED.lng,
		    altitude = EXCLUDED.altitude,
		    speed = EXCLUDED.speed,
		    heading = EXCLUDED.heading,
		    accuracy = EXCLUDED.accuracy,
		    satellites = EXCLUDED.satellites,
		    ignition = EXCLUDED.ignition,
		    odometer = EXCLUDED.odometer,
		    fuel_level = EXCLUDED.fuel_level,
		    battery_level = EXCLUDED.battery_level,
		    sensor_payload = EXCLUDED.sensor_payload,
		    quality = EXCLUDED.quality,
		    raw_message_id = EXCLUDED.raw_message_id`
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO telemetry_observations (
			tenant_id, org_id, asset_id, device_id, identity_id, asset_type, device_type,
			protocol, observed_device_id, ts, received_at, ingest_seq,
			position, coord_system, display_position, display_coord_system,
			lat, lng, altitude, speed, heading, accuracy, satellites, ignition, odometer,
			fuel_level, battery_level, sensor_payload, quality, raw_message_id
		)
		VALUES (
			$1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''),
			$8, $9, $10, $11, $12,
			CASE WHEN $27::BOOLEAN THEN ST_SetSRID(ST_MakePoint($13, $14), 4326) ELSE NULL END, 'wgs84', NULL, NULL,
			$14, $13, $15, $16, $17, $18, $19, $20, $21,
			$22, $23, $24::jsonb, $25::jsonb, $26
		)`+conflictClause,
		observation.TenantID,
		observation.OrgID,
		observation.AssetID,
		observation.DeviceID,
		observation.IdentityID,
		observation.AssetType,
		observation.DeviceType,
		observation.Protocol,
		observation.ObservedDeviceID,
		observation.Ts,
		observation.ReceivedAt,
		observation.IngestSeq,
		observation.Lng,
		observation.Lat,
		observation.Altitude,
		observation.Speed,
		observation.Heading,
		observation.Accuracy,
		observation.Satellites,
		observation.Ignition,
		observation.Odometer,
		observation.FuelLevel,
		observation.BatteryLevel,
		sensorPayload,
		quality,
		observation.RawMessageID,
		validPosition,
	)
	if err != nil {
		return err
	}
	if allowUpdate {
		return nil
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil || rowsAffected > 0 {
		return nil
	}
	return fmt.Errorf("telemetry ingest seq %d already exists for device %s at %s", observation.IngestSeq, observation.DeviceID, observation.Ts.Format(time.RFC3339Nano))
}

func normalizeTelemetryQuality(in map[string]any, timestampFallback bool, ts time.Time, receivedAt time.Time, lat float64, lng float64) map[string]any {
	quality := cloneTelemetryMap(in)
	if quality == nil {
		quality = map[string]any{}
	}
	quality["source"] = firstTelemetryProtocol(quality["source"], "telemetry_ingest")
	if timestampFallback {
		quality["timestamp_fallback"] = true
	}
	if !isValidTelemetryTime(ts, receivedAt) {
		quality["invalid_time"] = true
		quality["rejection_reason"] = firstTelemetryProtocol(quality["rejection_reason"], "future_timestamp")
	}
	if !isValidTelemetryPosition(lat, lng) {
		quality["invalid_position"] = true
		quality["rejection_reason"] = firstTelemetryProtocol(quality["rejection_reason"], "invalid_position")
	}
	return quality
}

func isValidTelemetryTime(ts time.Time, receivedAt time.Time) bool {
	if ts.IsZero() || receivedAt.IsZero() {
		return true
	}
	return !ts.After(receivedAt.Add(5 * time.Minute))
}

func isValidTelemetryPosition(lat float64, lng float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return false
	}
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return false
	}
	return !(lat == 0 && lng == 0)
}

func (r *pgTelemetryRepository) GetLatest(ctx context.Context, deviceID string) (*TelemetryRecord, error) {
	return r.GetLatestWithTenant(ctx, deviceID, "default")
}

func (r *pgTelemetryRepository) GetLatestWithTenant(ctx context.Context, deviceID, tenantID string) (*TelemetryRecord, error) {
	tenantUUID, deviceUUID, _, err := r.resolveTelemetryDevice(ctx, tenantID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("get latest telemetry: %w", err)
	}
	row := r.db.QueryRowContext(ctx, telemetryObservationSelect()+`
		WHERE observation.tenant_id = $1 AND observation.device_id = $2
		ORDER BY observation.ts DESC, observation.ingest_seq DESC
		LIMIT 1`, tenantUUID, deviceUUID)
	rec, err := scanTelemetryRow(row)
	if err != nil {
		return nil, fmt.Errorf("get latest telemetry: %w", err)
	}
	return rec, nil
}

func (r *pgTelemetryRepository) GetLatestByDeviceID(ctx context.Context, tenantID, deviceID uuid.UUID) (*TelemetryRecord, error) {
	row := r.db.QueryRowContext(ctx, telemetryObservationSelect()+`
		WHERE observation.tenant_id = $1 AND observation.device_id = $2
		ORDER BY observation.ts DESC, observation.ingest_seq DESC
		LIMIT 1`, tenantID, deviceID)
	rec, err := scanTelemetryRow(row)
	if err != nil {
		return nil, fmt.Errorf("get latest telemetry by device: %w", err)
	}
	return rec, nil
}

func (r *pgTelemetryRepository) GetTrack(ctx context.Context, deviceID string, from, to time.Time) ([]TelemetryRecord, error) {
	return r.GetTrackWithTenant(ctx, deviceID, "default", from, to)
}

func (r *pgTelemetryRepository) GetTrackWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) ([]TelemetryRecord, error) {
	tenantUUID, deviceUUID, _, err := r.resolveTelemetryDevice(ctx, tenantID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, telemetryObservationSelect()+`
		WHERE observation.tenant_id = $1
		  AND observation.device_id = $2
		  AND observation.ts >= $3
		  AND observation.ts <= $4
		ORDER BY observation.ts ASC, observation.ingest_seq ASC`, tenantUUID, deviceUUID, from, to)
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	defer rows.Close()

	var records []TelemetryRecord
	for rows.Next() {
		rec, err := scanTelemetryRow(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

func (r *pgTelemetryRepository) ListAssetTrack(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, from, to time.Time) ([]TelemetryRecord, error) {
	rows, err := r.db.QueryContext(ctx, telemetryObservationSelect()+`
		WHERE observation.tenant_id = $1
		  AND observation.asset_id = $2
		  AND observation.ts >= $3
		  AND observation.ts <= $4
		  AND COALESCE(observation.quality->>'invalid_position', 'false') <> 'true'
		  AND observation.lat BETWEEN -90 AND 90
		  AND observation.lng BETWEEN -180 AND 180
		ORDER BY observation.ts ASC, observation.ingest_seq ASC
		LIMIT 5000`, tenantID, assetID, from, to)
	if err != nil {
		return nil, fmt.Errorf("list asset track: %w", err)
	}
	defer rows.Close()

	var records []TelemetryRecord
	for rows.Next() {
		rec, err := scanTelemetryRow(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

func (r *pgTelemetryRepository) GetStats(ctx context.Context, deviceID string, from, to time.Time) (*TelemetryStats, error) {
	return r.GetStatsWithTenant(ctx, deviceID, "default", from, to)
}

func (r *pgTelemetryRepository) GetStatsWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) (*TelemetryStats, error) {
	tenantUUID, deviceUUID, _, err := r.resolveTelemetryDevice(ctx, tenantID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("get telemetry stats: %w", err)
	}

	var stats TelemetryStats
	stats.DeviceID = deviceID
	stats.StartTime = from
	stats.EndTime = to

	row := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(MAX(odometer) - MIN(odometer), 0),
			COALESCE(EXTRACT(EPOCH FROM (MAX(ts) - MIN(ts))), 0)
		FROM telemetry_observations
		WHERE device_id = $1 AND tenant_id = $2 AND ts >= $3 AND ts <= $4`,
		deviceUUID, tenantUUID, from, to)

	var onlineSeconds float64
	err = row.Scan(&stats.Mileage, &onlineSeconds)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get telemetry stats: %w", err)
	}
	stats.OnlineTime = time.Duration(onlineSeconds) * time.Second

	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM alerts
		WHERE device_id = $1 AND tenant_id = $2 AND triggered_at >= $3 AND triggered_at <= $4`,
		deviceUUID, tenantUUID, from, to).Scan(&stats.AlertCount)
	if err != nil {
		return nil, fmt.Errorf("get alert count: %w", err)
	}

	return &stats, nil
}

func normalizeTenantID(tenantID string) string {
	if tenantID == "" {
		return "default"
	}
	return tenantID
}

func (r *pgTelemetryRepository) observationFromNormalizedTelemetry(ctx context.Context, tel *protocol.NormalizedTelemetry, tenantID string) (*TelemetryObservation, error) {
	if tel == nil {
		return nil, errors.New("telemetry is nil")
	}
	protocolName := firstTelemetryProtocol(tel.Protocol, tel.RawProtocol, "jtt808")
	observedDeviceID := firstTelemetryProtocol(tel.ObservedDeviceID, tel.DeviceID)
	if observedDeviceID == "" {
		return nil, errors.New("telemetry observed device id is required")
	}
	identityType := telemetryIdentityType(protocolName)
	tenantUUID, deviceUUID, identity, err := r.resolveTelemetryDeviceWithIdentity(ctx, tenantID, protocolName, identityType, observedDeviceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, r.upsertUnknownTelemetry(ctx, tenantID, tel, protocolName, identityType, observedDeviceID)
		}
		return nil, err
	}

	ts := tel.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	receivedAt := tel.ReceivedAt
	if receivedAt.IsZero() {
		receivedAt = time.Now().UTC()
	}

	observation := &TelemetryObservation{
		TenantID:         tenantUUID,
		DeviceID:         deviceUUID,
		IdentityID:       &identity.ID,
		Protocol:         protocolName,
		ObservedDeviceID: observedDeviceID,
		Ts:               ts,
		ReceivedAt:       receivedAt,
		Lat:              tel.Latitude,
		Lng:              tel.Longitude,
		Altitude:         tel.Altitude,
		Speed:            tel.Speed,
		Heading:          tel.Heading,
		Accuracy:         tel.Accuracy,
		Satellites:       tel.Satellites,
		Ignition:         tel.Ignition,
		Odometer:         tel.Odometer,
		FuelLevel:        tel.FuelLevel,
		SensorPayload:    cloneTelemetryMap(tel.SensorPayload),
		Quality:          cloneTelemetryMap(tel.Quality),
	}
	if observation.SensorPayload == nil {
		observation.SensorPayload = map[string]any{}
	}
	if tel.Temperature != nil {
		observation.SensorPayload["temperature"] = *tel.Temperature
	}
	if len(tel.Alarms) > 0 {
		observation.SensorPayload["alarms"] = tel.Alarms
	}
	if observation.Quality == nil {
		observation.Quality = map[string]any{}
	}
	observation.Quality["source"] = firstTelemetryProtocol(observation.Quality["source"], "telemetry_ingest")

	if err := r.populateObservationContext(ctx, observation); err != nil {
		return nil, err
	}
	return observation, nil
}

func (r *pgTelemetryRepository) populateObservationContext(ctx context.Context, observation *TelemetryObservation) error {
	_ = r.db.QueryRowContext(ctx, `
		SELECT device.org_id, COALESCE(model.device_type, '')
		FROM devices device
		LEFT JOIN device_models model ON model.id = device.model_id
		WHERE device.id = $1 AND device.tenant_id = $2`,
		observation.DeviceID, observation.TenantID,
	).Scan(&observation.OrgID, &observation.DeviceType)

	row := r.db.QueryRowContext(ctx, `
		SELECT binding.asset_id, asset.org_id, asset_type.code
		FROM asset_device_bindings binding
		JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
		JOIN asset_types asset_type ON asset_type.id = asset.asset_type_id
		WHERE binding.tenant_id = $1
		  AND binding.device_id = $2
		  AND binding.status = 'active'
		  AND binding.effective_from <= $3
		  AND (binding.effective_to IS NULL OR binding.effective_to > $3)
		ORDER BY binding.effective_from DESC
		LIMIT 1`, observation.TenantID, observation.DeviceID, observation.Ts)

	var assetID uuid.UUID
	var orgID *uuid.UUID
	var assetType string
	if err := row.Scan(&assetID, &orgID, &assetType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("resolve telemetry binding: %w", err)
	}
	observation.AssetID = &assetID
	observation.OrgID = orgID
	observation.AssetType = assetType
	return nil
}

func (r *pgTelemetryRepository) resolveTelemetryDevice(ctx context.Context, tenantID string, deviceID string) (uuid.UUID, uuid.UUID, *DeviceIdentity, error) {
	protocols := []string{"jtt808", "jtt1078", "teltonika_fmb"}
	identityTypes := []string{"imei", "terminal_id", "phone", "msisdn", "client_id", "vendor_device_id"}
	for _, protocolName := range protocols {
		for _, identityType := range identityTypes {
			tenantUUID, deviceUUID, identity, err := r.resolveTelemetryDeviceWithIdentity(ctx, tenantID, protocolName, identityType, deviceID)
			if err == nil {
				return tenantUUID, deviceUUID, identity, nil
			}
			if !errors.Is(err, ErrNotFound) {
				return uuid.Nil, uuid.Nil, nil, err
			}
		}
	}
	return uuid.Nil, uuid.Nil, nil, ErrNotFound
}

func (r *pgTelemetryRepository) resolveTelemetryDeviceWithIdentity(ctx context.Context, tenantID string, protocolName string, identityType string, rawValue string) (uuid.UUID, uuid.UUID, *DeviceIdentity, error) {
	tenantUUID, err := r.resolveTelemetryTenantID(ctx, tenantID)
	if err != nil {
		return uuid.Nil, uuid.Nil, nil, err
	}
	normalizedValue := normalizeDeviceIdentity(identityType, rawValue)
	row := r.db.QueryRowContext(ctx, `
		SELECT id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status
		FROM device_identities
		WHERE tenant_id = $1
		  AND protocol = $2
		  AND identity_type = $3
		  AND normalized_value = $4
		  AND status NOT IN ('released', 'blocked')
		ORDER BY last_seen_at DESC NULLS LAST, created_at DESC
		LIMIT 1`, tenantUUID, protocolName, identityType, normalizedValue)
	var identity DeviceIdentity
	if err := row.Scan(
		&identity.ID,
		&identity.TenantID,
		&identity.DeviceID,
		&identity.Protocol,
		&identity.IdentityType,
		&identity.RawValue,
		&identity.NormalizedValue,
		&identity.Status,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, uuid.Nil, nil, ErrNotFound
		}
		return uuid.Nil, uuid.Nil, nil, err
	}
	return tenantUUID, identity.DeviceID, &identity, nil
}

func (r *pgTelemetryRepository) resolveTelemetryTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve telemetry tenant: %w", err)
	}
	return tenant.ID, nil
}

func (r *pgTelemetryRepository) upsertUnknownTelemetry(ctx context.Context, tenantID string, tel *protocol.NormalizedTelemetry, protocolName string, identityType string, observedDeviceID string) error {
	tenantUUID, err := r.resolveTelemetryTenantID(ctx, tenantID)
	if err != nil {
		return err
	}
	normalizedValue := normalizeDeviceIdentity(identityType, observedDeviceID)
	receivedAt := tel.ReceivedAt
	if receivedAt.IsZero() {
		receivedAt = time.Now().UTC()
	}
	payload, err := json.Marshal(map[string]any{
		"device_id":  tel.DeviceID,
		"lat":        tel.Latitude,
		"lng":        tel.Longitude,
		"speed":      tel.Speed,
		"heading":    tel.Heading,
		"receivedAt": receivedAt,
	})
	if err != nil {
		return fmt.Errorf("marshal unknown telemetry payload: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin unknown telemetry: %w", err)
	}
	defer tx.Rollback()

	var unknownID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO unknown_devices (
			tenant_hint, protocol, identity_type, raw_value, normalized_value,
			first_seen_at, last_seen_at, seen_count, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $6, 1, '{"source":"telemetry_ingest"}'::jsonb)
		ON CONFLICT (tenant_hint, protocol, identity_type, normalized_value)
		WHERE tenant_hint IS NOT NULL
		DO UPDATE
		SET raw_value = EXCLUDED.raw_value,
		    last_seen_at = EXCLUDED.last_seen_at,
		    seen_count = unknown_devices.seen_count + 1,
		    updated_at = NOW()
		RETURNING id`, tenantUUID, protocolName, identityType, observedDeviceID, normalizedValue, receivedAt).Scan(&unknownID)
	if err != nil {
		return fmt.Errorf("upsert unknown device: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO unknown_device_observations (unknown_device_id, received_at, sample_payload, metadata)
		VALUES ($1, $2, $3::jsonb, '{"source":"telemetry_ingest"}'::jsonb)`,
		unknownID, receivedAt, string(payload),
	)
	if err != nil {
		return fmt.Errorf("insert unknown device observation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit unknown telemetry: %w", err)
	}
	return errUnknownTelemetryRecorded
}

func telemetryObservationSelect() string {
	return `
		SELECT
			observation.observed_device_id,
			observation.asset_id,
			observation.device_id,
			observation.ts,
			observation.lat,
			observation.lng,
			COALESCE(observation.speed, 0),
			COALESCE(observation.heading, 0),
			COALESCE(observation.altitude, 0),
			COALESCE(observation.ignition, FALSE),
			COALESCE(observation.odometer, 0),
			observation.fuel_level,
			(observation.sensor_payload ->> 'temperature')::DOUBLE PRECISION,
			COALESCE(observation.satellites, 0),
			COALESCE(observation.sensor_payload -> 'alarms', 'null'::jsonb),
			observation.protocol,
			observation.tenant_id::TEXT
		FROM telemetry_observations observation`
}

func scanTelemetryRow(scanner interface {
	Scan(dest ...any) error
}) (*TelemetryRecord, error) {
	var rec TelemetryRecord
	var deviceUUID uuid.UUID
	var alarms json.RawMessage
	var rawProtocol sql.NullString
	err := scanner.Scan(
		&rec.DeviceID, &rec.AssetID, &deviceUUID, &rec.Ts, &rec.Lat, &rec.Lng, &rec.Speed, &rec.Heading, &rec.Altitude,
		&rec.Ignition, &rec.Odometer, &rec.FuelLevel, &rec.Temperature, &rec.Satellites,
		&alarms, &rawProtocol, &rec.TenantID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rec.DeviceUUID = &deviceUUID
	rec.Alarms = alarms
	if rawProtocol.Valid {
		rec.RawProtocol = rawProtocol.String
	}
	return &rec, nil
}

func mapOrEmpty(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	return in
}

func cloneTelemetryMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func firstTelemetryProtocol(values ...any) string {
	for _, value := range values {
		switch typed := value.(type) {
		case string:
			if strings.TrimSpace(typed) != "" {
				return strings.TrimSpace(typed)
			}
		}
	}
	return ""
}

func telemetryIdentityType(protocolName string) string {
	switch protocolName {
	case "jtt808", "jtt1078":
		return "terminal_id"
	case "teltonika_fmb":
		return "imei"
	default:
		return "imei"
	}
}
