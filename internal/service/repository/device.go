package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Device struct {
	ID        uuid.UUID
	IMEI      string
	Phone     string
	Protocol  string
	Name      string
	Status    string
	TenantID  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type DeviceRepository interface {
	Create(ctx context.Context, d *Device) error
	GetByID(ctx context.Context, id uuid.UUID) (*Device, error)
	GetByIMEI(ctx context.Context, imei string) (*Device, error)
	GetByDeviceID(ctx context.Context, deviceID string) (*Device, error)
	List(ctx context.Context, tenantID string) ([]*Device, error)
	Update(ctx context.Context, d *Device) error
	UpdateStatusByIMEI(ctx context.Context, imei string, status string) error
	UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgDeviceRepository struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) DeviceRepository {
	return &pgDeviceRepository{db: db}
}

func (r *pgDeviceRepository) Create(ctx context.Context, d *Device) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	if d.TenantID == "" {
		d.TenantID = "default"
	}
	now := time.Now().UTC()
	d.CreatedAt = now
	d.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO devices (id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		d.ID, d.IMEI, d.Phone, d.Protocol, d.Name, d.Status, d.TenantID, d.CreatedAt, d.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert device: %w", err)
	}
	return nil
}

func (r *pgDeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*Device, error) {
	d, err := r.scanDevice(ctx, `SELECT id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at FROM devices WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get device by id: %w", err)
	}
	return d, nil
}

func (r *pgDeviceRepository) GetByIMEI(ctx context.Context, imei string) (*Device, error) {
	d, err := r.scanDevice(ctx, `SELECT id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at FROM devices WHERE imei = $1`, imei)
	if err != nil {
		return nil, fmt.Errorf("get device by imei: %w", err)
	}
	return d, nil
}

func (r *pgDeviceRepository) GetByDeviceID(ctx context.Context, deviceID string) (*Device, error) {
	d, err := r.scanDevice(ctx, `
		SELECT id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at
		FROM devices
		WHERE imei = $1
		   OR phone = $1
		   OR CASE WHEN length($1) > 1 THEN ltrim($1, '0') ELSE $1 END = phone
		LIMIT 1`, deviceID)
	if err != nil {
		return nil, fmt.Errorf("get device by device id: %w", err)
	}
	return d, nil
}

func (r *pgDeviceRepository) List(ctx context.Context, tenantID string) ([]*Device, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at
		FROM devices WHERE tenant_id = $1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	var devices []*Device
	for rows.Next() {
		d, err := scanDeviceRow(rows)
		if err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *pgDeviceRepository) Update(ctx context.Context, d *Device) error {
	d.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		UPDATE devices SET imei = $1, phone = $2, protocol = $3, name = $4, status = $5, tenant_id = $6, updated_at = $7
		WHERE id = $8`,
		d.IMEI, d.Phone, d.Protocol, d.Name, d.Status, d.TenantID, d.UpdatedAt, d.ID,
	)
	if err != nil {
		return fmt.Errorf("update device: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgDeviceRepository) UpdateStatusByIMEI(ctx context.Context, imei string, status string) error {
	return r.UpdateStatusByDeviceID(ctx, imei, status)
}

func (r *pgDeviceRepository) UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE devices SET status = $1, updated_at = $2
		WHERE imei = $3
		   OR phone = $3
		   OR CASE WHEN length($3) > 1 THEN ltrim($3, '0') ELSE $3 END = phone`,
		status, time.Now().UTC(), deviceID,
	)
	if err != nil {
		return fmt.Errorf("update device status: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgDeviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM devices WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete device: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgDeviceRepository) scanDevice(ctx context.Context, query string, args ...any) (*Device, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanDeviceRow(row)
}

func scanDeviceRow(scanner interface {
	Scan(dest ...any) error
}) (*Device, error) {
	var d Device
	err := scanner.Scan(&d.ID, &d.IMEI, &d.Phone, &d.Protocol, &d.Name, &d.Status, &d.TenantID, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}
