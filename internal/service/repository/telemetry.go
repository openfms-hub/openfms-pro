package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

type TelemetryRecord struct {
	DeviceID    string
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
	GetLatest(ctx context.Context, deviceID string) (*TelemetryRecord, error)
	GetLatestWithTenant(ctx context.Context, deviceID, tenantID string) (*TelemetryRecord, error)
	GetTrack(ctx context.Context, deviceID string, from, to time.Time) ([]TelemetryRecord, error)
	GetTrackWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) ([]TelemetryRecord, error)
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
	if tenantID == "" {
		tenantID = "default"
	}

	var alarmsJSON []byte
	if len(tel.Alarms) > 0 {
		var err error
		alarmsJSON, err = json.Marshal(tel.Alarms)
		if err != nil {
			return fmt.Errorf("marshal alarms: %w", err)
		}
	}

	ts := tel.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO telemetry (device_id, ts, lat, lng, speed, heading, altitude, ignition, odometer, fuel_level, temperature, satellites, alarms, raw_protocol, tenant_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		tel.DeviceID, ts, tel.Latitude, tel.Longitude, tel.Speed, tel.Heading, tel.Altitude,
		tel.Ignition, tel.Odometer, tel.FuelLevel, tel.Temperature, tel.Satellites, alarmsJSON, tel.RawProtocol, tenantID,
	)
	if err != nil {
		return fmt.Errorf("insert telemetry: %w", err)
	}
	return nil
}

func (r *pgTelemetryRepository) GetLatest(ctx context.Context, deviceID string) (*TelemetryRecord, error) {
	return r.GetLatestWithTenant(ctx, deviceID, "default")
}

func (r *pgTelemetryRepository) GetLatestWithTenant(ctx context.Context, deviceID, tenantID string) (*TelemetryRecord, error) {
	tenantID = normalizeTenantID(tenantID)

	row := r.db.QueryRowContext(ctx, `
		SELECT device_id, ts, lat, lng, speed, heading, altitude, ignition, odometer, fuel_level, temperature, satellites, alarms, raw_protocol, tenant_id
		FROM telemetry WHERE device_id = $1 AND tenant_id = $2 ORDER BY ts DESC LIMIT 1`, deviceID, tenantID)
	rec, err := scanTelemetryRow(row)
	if err != nil {
		return nil, fmt.Errorf("get latest telemetry: %w", err)
	}
	return rec, nil
}

func (r *pgTelemetryRepository) GetTrack(ctx context.Context, deviceID string, from, to time.Time) ([]TelemetryRecord, error) {
	return r.GetTrackWithTenant(ctx, deviceID, "default", from, to)
}

func (r *pgTelemetryRepository) GetTrackWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) ([]TelemetryRecord, error) {
	tenantID = normalizeTenantID(tenantID)

	rows, err := r.db.QueryContext(ctx, `
		SELECT device_id, ts, lat, lng, speed, heading, altitude, ignition, odometer, fuel_level, temperature, satellites, alarms, raw_protocol, tenant_id
		FROM telemetry WHERE device_id = $1 AND tenant_id = $2 AND ts >= $3 AND ts <= $4 ORDER BY ts ASC`, deviceID, tenantID, from, to)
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

func (r *pgTelemetryRepository) GetStats(ctx context.Context, deviceID string, from, to time.Time) (*TelemetryStats, error) {
	return r.GetStatsWithTenant(ctx, deviceID, "default", from, to)
}

func (r *pgTelemetryRepository) GetStatsWithTenant(ctx context.Context, deviceID, tenantID string, from, to time.Time) (*TelemetryStats, error) {
	tenantID = normalizeTenantID(tenantID)

	var stats TelemetryStats
	stats.DeviceID = deviceID
	stats.StartTime = from
	stats.EndTime = to

	row := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(MAX(odometer) - MIN(odometer), 0),
			COALESCE(EXTRACT(EPOCH FROM (MAX(ts) - MIN(ts))), 0)
		FROM telemetry WHERE device_id = $1 AND tenant_id = $2 AND ts >= $3 AND ts <= $4`, deviceID, tenantID, from, to)

	var onlineSeconds float64
	err := row.Scan(&stats.Mileage, &onlineSeconds)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get telemetry stats: %w", err)
	}
	stats.OnlineTime = time.Duration(onlineSeconds) * time.Second

	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM alerts WHERE device_id = $1 AND tenant_id = $2 AND ts >= $3 AND ts <= $4`, deviceID, tenantID, from, to).Scan(&stats.AlertCount)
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

func scanTelemetryRow(scanner interface {
	Scan(dest ...any) error
}) (*TelemetryRecord, error) {
	var rec TelemetryRecord
	var alarms []byte
	var rawProtocol sql.NullString
	err := scanner.Scan(
		&rec.DeviceID, &rec.Ts, &rec.Lat, &rec.Lng, &rec.Speed, &rec.Heading, &rec.Altitude,
		&rec.Ignition, &rec.Odometer, &rec.FuelLevel, &rec.Temperature, &rec.Satellites,
		&alarms, &rawProtocol, &rec.TenantID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if alarms != nil {
		rec.Alarms = json.RawMessage(alarms)
	}
	if rawProtocol.Valid {
		rec.RawProtocol = rawProtocol.String
	}
	return &rec, nil
}
