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

type Alert struct {
	ID             uuid.UUID
	TenantUUID     uuid.UUID
	AssetID        *uuid.UUID
	DeviceUUID     *uuid.UUID
	RuleID         *uuid.UUID
	EventID        *uuid.UUID
	DeviceID       string
	Type           string
	Severity       string
	Detail         string
	Ts             time.Time
	Status         string
	Fingerprint    string
	Title          string
	Acknowledged   bool
	AcknowledgedBy *uuid.UUID
	AcknowledgedAt *time.Time
	TenantID       string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type AlertRepository interface {
	Create(ctx context.Context, a *Alert) error
	GetByID(ctx context.Context, id uuid.UUID) (*Alert, error)
	List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*Alert, error)
	Acknowledge(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type pgAlertRepository struct {
	db *sql.DB
}

func NewAlertRepository(db *sql.DB) AlertRepository {
	return &pgAlertRepository{db: db}
}

func (r *pgAlertRepository) Create(ctx context.Context, a *Alert) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	tenantID, err := r.resolveAlertTenantID(ctx, a.TenantID)
	if err != nil {
		return err
	}
	deviceID, err := r.resolveAlertDeviceID(ctx, tenantID, a)
	if err != nil {
		return err
	}
	if a.Severity == "" {
		a.Severity = "warning"
	}
	if a.Status == "" {
		a.Status = "active"
	}
	if a.Ts.IsZero() {
		a.Ts = time.Now().UTC()
	}
	if a.Title == "" {
		a.Title = alertTitle(a.Type)
	}
	if a.Fingerprint == "" {
		a.Fingerprint = fmt.Sprintf("%s:%s:%s", tenantID, firstAlertString(deviceID, a.DeviceID), a.Type)
	}
	a.CreatedAt = time.Now().UTC()
	a.UpdatedAt = a.CreatedAt

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, asset_id, device_id, rule_id, event_id, type, severity, status,
			fingerprint, title, description, triggered_at, last_seen_at,
			acknowledged_at, acknowledged_by, metadata, created_at, updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, NULLIF($12, ''), $13, $13,
			$14, $15, '{}'::jsonb, $16, $17
		)
		ON CONFLICT (id) DO UPDATE
		SET asset_id = EXCLUDED.asset_id,
		    device_id = EXCLUDED.device_id,
		    rule_id = EXCLUDED.rule_id,
		    event_id = EXCLUDED.event_id,
		    type = EXCLUDED.type,
		    severity = EXCLUDED.severity,
		    status = EXCLUDED.status,
		    fingerprint = EXCLUDED.fingerprint,
		    title = EXCLUDED.title,
		    description = EXCLUDED.description,
		    last_seen_at = EXCLUDED.last_seen_at,
		    updated_at = EXCLUDED.updated_at`,
		a.ID,
		tenantID,
		a.AssetID,
		deviceID,
		a.RuleID,
		a.EventID,
		a.Type,
		a.Severity,
		a.Status,
		a.Fingerprint,
		a.Title,
		a.Detail,
		a.Ts,
		a.AcknowledgedAt,
		a.AcknowledgedBy,
		a.CreatedAt,
		a.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert alert: %w", err)
	}
	a.TenantUUID = tenantID
	a.TenantID = tenantID.String()
	a.DeviceUUID = deviceID
	if deviceID != nil {
		a.DeviceID = deviceID.String()
	}
	a.Acknowledged = a.Status == "acknowledged"
	return nil
}

func (r *pgAlertRepository) GetByID(ctx context.Context, id uuid.UUID) (*Alert, error) {
	a, err := r.scanAlert(ctx, alertSelect()+` WHERE alert.id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get alert by id: %w", err)
	}
	return a, nil
}

func (r *pgAlertRepository) List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*Alert, error) {
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	query := alertSelect() + ` WHERE alert.tenant_id = $1`
	args := []any{resolvedTenantID}
	argIdx := 2

	if deviceID != nil {
		if parsed, err := uuid.Parse(*deviceID); err == nil {
			query += fmt.Sprintf(` AND alert.device_id = $%d`, argIdx)
			args = append(args, parsed)
		} else {
			query += fmt.Sprintf(` AND alert.metadata ->> 'observed_device_id' = $%d`, argIdx)
			args = append(args, *deviceID)
		}
		argIdx++
	}
	if acknowledged != nil {
		if *acknowledged {
			query += ` AND alert.status = 'acknowledged'`
		} else {
			query += ` AND alert.status <> 'acknowledged'`
		}
		argIdx++
	}
	query += ` ORDER BY alert.triggered_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*Alert
	for rows.Next() {
		a, err := scanAlertRow(rows)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (r *pgAlertRepository) Acknowledge(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin acknowledge alert: %w", err)
	}
	defer tx.Rollback()

	var tenantID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		UPDATE alerts
		SET status = 'acknowledged',
		    acknowledged_by = $1,
		    acknowledged_at = $2,
		    updated_at = $2
		WHERE id = $3
		RETURNING tenant_id`,
		userID, now, id,
	).Scan(&tenantID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("acknowledge alert: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO alert_events (tenant_id, alert_id, event_type, actor_account_id, occurred_at, payload)
		VALUES ($1, $2, 'acknowledged', $3, $4, '{}'::jsonb)`,
		tenantID, id, userID, now,
	)
	if err != nil {
		return fmt.Errorf("insert acknowledged alert event: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit acknowledge alert: %w", err)
	}
	return nil
}

func (r *pgAlertRepository) scanAlert(ctx context.Context, query string, args ...any) (*Alert, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanAlertRow(row)
}

func scanAlertRow(scanner interface {
	Scan(dest ...any) error
}) (*Alert, error) {
	var a Alert
	var metadata []byte
	err := scanner.Scan(
		&a.ID,
		&a.TenantUUID,
		&a.AssetID,
		&a.DeviceUUID,
		&a.RuleID,
		&a.EventID,
		&a.Type,
		&a.Severity,
		&a.Status,
		&a.Fingerprint,
		&a.Title,
		&a.Detail,
		&a.Ts,
		&a.AcknowledgedAt,
		&a.AcknowledgedBy,
		&metadata,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.TenantID = a.TenantUUID.String()
	if a.DeviceUUID != nil {
		a.DeviceID = a.DeviceUUID.String()
	}
	a.Acknowledged = a.Status == "acknowledged"
	if len(metadata) > 0 && a.DeviceID == "" {
		var values map[string]any
		if err := json.Unmarshal(metadata, &values); err == nil {
			if observed, ok := values["observed_device_id"].(string); ok {
				a.DeviceID = observed
			}
		}
	}
	return &a, nil
}

func alertSelect() string {
	return `
		SELECT
			alert.id,
			alert.tenant_id,
			alert.asset_id,
			alert.device_id,
			alert.rule_id,
			alert.event_id,
			alert.type,
			alert.severity,
			alert.status,
			alert.fingerprint,
			alert.title,
			COALESCE(alert.description, ''),
			alert.triggered_at,
			alert.acknowledged_at,
			alert.acknowledged_by,
			alert.metadata,
			alert.created_at,
			alert.updated_at
		FROM alerts alert`
}

func (r *pgAlertRepository) resolveAlertTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve alert tenant: %w", err)
	}
	return tenant.ID, nil
}

func (r *pgAlertRepository) resolveAlertDeviceID(ctx context.Context, tenantID uuid.UUID, alert *Alert) (*uuid.UUID, error) {
	if alert.DeviceUUID != nil {
		return alert.DeviceUUID, nil
	}
	if alert.DeviceID == "" {
		return nil, nil
	}
	if parsed, err := uuid.Parse(alert.DeviceID); err == nil {
		return &parsed, nil
	}
	resolved, err := NewDeviceRepository(r.db).ResolveIdentity(ctx, tenantID, "jtt808", "terminal_id", alert.DeviceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &resolved.Device.ID, nil
}

func alertTitle(alertType string) string {
	switch alertType {
	case "overspeed":
		return "Overspeed"
	case "offline":
		return "Device Offline"
	case "geofence_enter":
		return "Geofence Enter"
	case "geofence_exit":
		return "Geofence Exit"
	default:
		return alertType
	}
}

func firstAlertString(values ...any) string {
	for _, value := range values {
		switch typed := value.(type) {
		case *uuid.UUID:
			if typed != nil {
				return typed.String()
			}
		case string:
			if typed != "" {
				return typed
			}
		}
	}
	return "unknown"
}
