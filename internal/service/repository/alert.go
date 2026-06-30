package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Alert struct {
	ID            uuid.UUID
	DeviceID      string
	Type          string
	Severity      string
	Detail        string
	Ts            time.Time
	Acknowledged  bool
	AcknowledgedBy *uuid.UUID
	AcknowledgedAt *time.Time
	TenantID      string
	CreatedAt     time.Time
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
	if a.TenantID == "" {
		a.TenantID = "default"
	}
	if a.Severity == "" {
		a.Severity = "warning"
	}
	if a.Ts.IsZero() {
		a.Ts = time.Now().UTC()
	}
	a.CreatedAt = time.Now().UTC()

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO alerts (id, device_id, type, severity, detail, ts, acknowledged, acknowledged_by, acknowledged_at, tenant_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		a.ID, a.DeviceID, a.Type, a.Severity, a.Detail, a.Ts, a.Acknowledged, a.AcknowledgedBy, a.AcknowledgedAt, a.TenantID, a.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert alert: %w", err)
	}
	return nil
}

func (r *pgAlertRepository) GetByID(ctx context.Context, id uuid.UUID) (*Alert, error) {
	a, err := r.scanAlert(ctx, `SELECT id, device_id, type, severity, detail, ts, acknowledged, acknowledged_by, acknowledged_at, tenant_id, created_at FROM alerts WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get alert by id: %w", err)
	}
	return a, nil
}

func (r *pgAlertRepository) List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*Alert, error) {
	query := `SELECT id, device_id, type, severity, detail, ts, acknowledged, acknowledged_by, acknowledged_at, tenant_id, created_at FROM alerts WHERE tenant_id = $1`
	args := []any{tenantID}
	argIdx := 2

	if deviceID != nil {
		query += fmt.Sprintf(` AND device_id = $%d`, argIdx)
		args = append(args, *deviceID)
		argIdx++
	}
	if acknowledged != nil {
		query += fmt.Sprintf(` AND acknowledged = $%d`, argIdx)
		args = append(args, *acknowledged)
		argIdx++
	}
	query += ` ORDER BY ts DESC`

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
	res, err := r.db.ExecContext(ctx, `
		UPDATE alerts SET acknowledged = TRUE, acknowledged_by = $1, acknowledged_at = $2
		WHERE id = $3`,
		userID, now, id,
	)
	if err != nil {
		return fmt.Errorf("acknowledge alert: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgAlertRepository) scanAlert(ctx context.Context, query string, args ...any) (*Alert, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanAlertRow(row)
}

func scanAlertRow(scanner interface {
	Scan(dest ...any) error
}) (*Alert, error) {
	var a Alert
	err := scanner.Scan(&a.ID, &a.DeviceID, &a.Type, &a.Severity, &a.Detail, &a.Ts, &a.Acknowledged, &a.AcknowledgedBy, &a.AcknowledgedAt, &a.TenantID, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}
