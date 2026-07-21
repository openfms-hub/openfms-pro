package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	AssetID       *uuid.UUID
	DeviceID      *uuid.UUID
	EventType     string
	Severity      string
	Ts            time.Time
	Source        string
	Lat           *float64
	Lng           *float64
	CoordSystem   string
	Payload       map[string]any
	CorrelationID *uuid.UUID
	CreatedAt     time.Time
}

const (
	EventTypeOverspeed        = "overspeed"
	EventTypeOffline          = "offline"
	EventTypeGeofenceEnter    = "geofence_enter"
	EventTypeGeofenceExit     = "geofence_exit"
	EventTypeDeviceFault      = "device_fault"
	EventTypeSOS              = "sos"
	EventTypePowerOff         = "power_off"
	EventTypeVibration        = "vibration"
	EventTypeFatigueDriving   = "fatigue_driving"
	EventTypePositioningFault = "positioning_fault"
)

const (
	SeverityInfo     = "info"
	SeverityWarning  = "warning"
	SeverityCritical = "critical"
)

type EventFilter struct {
	AssetID   *uuid.UUID
	DeviceID  *uuid.UUID
	EventType string
	Severity  string
	From      *time.Time
	To        *time.Time
	Limit     int
}

type EventRepository interface {
	Create(ctx context.Context, event *Event) error
	List(ctx context.Context, tenantID uuid.UUID, filter EventFilter) ([]*Event, error)
}

type pgEventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) EventRepository {
	return &pgEventRepository{db: db}
}

func (r *pgEventRepository) Create(ctx context.Context, event *Event) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.TenantID == uuid.Nil {
		return errors.New("event tenant id is required")
	}
	if event.EventType == "" {
		return errors.New("event type is required")
	}
	if event.Severity == "" {
		event.Severity = "warning"
	}
	if event.Source == "" {
		event.Source = "system"
	}
	if event.Ts.IsZero() {
		event.Ts = time.Now().UTC()
	}
	payload, err := json.Marshal(mapOrEmpty(event.Payload))
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO events (
			id, tenant_id, asset_id, device_id, event_type, severity, ts, source,
			position, coord_system, payload, correlation_id
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			CASE WHEN $9::DOUBLE PRECISION IS NULL OR $10::DOUBLE PRECISION IS NULL THEN NULL ELSE ST_SetSRID(ST_MakePoint($10, $9), 4326) END,
			NULLIF($11, ''), $12::jsonb, $13
		)`,
		event.ID,
		event.TenantID,
		event.AssetID,
		event.DeviceID,
		event.EventType,
		event.Severity,
		event.Ts,
		event.Source,
		event.Lat,
		event.Lng,
		event.CoordSystem,
		string(payload),
		event.CorrelationID,
	)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}

func (r *pgEventRepository) List(ctx context.Context, tenantID uuid.UUID, filter EventFilter) ([]*Event, error) {
	query := `
		SELECT id, tenant_id, asset_id, device_id, event_type, severity, ts, source,
		       ST_Y(position), ST_X(position), COALESCE(coord_system, ''), payload,
		       correlation_id, created_at
		FROM events
		WHERE tenant_id = $1`
	args := []any{tenantID}
	argIdx := 2
	if filter.AssetID != nil {
		query += fmt.Sprintf(" AND asset_id = $%d", argIdx)
		args = append(args, *filter.AssetID)
		argIdx++
	}
	if filter.DeviceID != nil {
		query += fmt.Sprintf(" AND device_id = $%d", argIdx)
		args = append(args, *filter.DeviceID)
		argIdx++
	}
	if filter.EventType != "" {
		query += fmt.Sprintf(" AND event_type = $%d", argIdx)
		args = append(args, filter.EventType)
		argIdx++
	}
	if filter.Severity != "" {
		query += fmt.Sprintf(" AND severity = $%d", argIdx)
		args = append(args, filter.Severity)
		argIdx++
	}
	if filter.From != nil {
		query += fmt.Sprintf(" AND ts >= $%d", argIdx)
		args = append(args, *filter.From)
		argIdx++
	}
	if filter.To != nil {
		query += fmt.Sprintf(" AND ts <= $%d", argIdx)
		args = append(args, *filter.To)
		argIdx++
	}
	query += " ORDER BY ts DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		event, err := scanEventRow(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func scanEventRow(scanner interface {
	Scan(dest ...any) error
}) (*Event, error) {
	var event Event
	var payload []byte
	if err := scanner.Scan(
		&event.ID,
		&event.TenantID,
		&event.AssetID,
		&event.DeviceID,
		&event.EventType,
		&event.Severity,
		&event.Ts,
		&event.Source,
		&event.Lat,
		&event.Lng,
		&event.CoordSystem,
		&payload,
		&event.CorrelationID,
		&event.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &event.Payload); err != nil {
			return nil, fmt.Errorf("unmarshal event payload: %w", err)
		}
	}
	return &event, nil
}
