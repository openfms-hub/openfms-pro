package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Vehicle struct {
	ID        uuid.UUID
	DeviceID  *uuid.UUID
	Plate     string
	Model     string
	FleetID   *uuid.UUID
	TenantID  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type VehicleRepository interface {
	Create(ctx context.Context, v *Vehicle) error
	GetByID(ctx context.Context, id uuid.UUID) (*Vehicle, error)
	List(ctx context.Context, tenantID string, fleetID *uuid.UUID) ([]*Vehicle, error)
	Update(ctx context.Context, v *Vehicle) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgVehicleRepository struct {
	db *sql.DB
}

func NewVehicleRepository(db *sql.DB) VehicleRepository {
	return &pgVehicleRepository{db: db}
}

func (r *pgVehicleRepository) Create(ctx context.Context, v *Vehicle) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	if v.TenantID == "" {
		v.TenantID = "default"
	}
	now := time.Now().UTC()
	v.CreatedAt = now
	v.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO vehicles (id, device_id, plate, model, fleet_id, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		v.ID, v.DeviceID, v.Plate, v.Model, v.FleetID, v.TenantID, v.CreatedAt, v.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert vehicle: %w", err)
	}
	return nil
}

func (r *pgVehicleRepository) GetByID(ctx context.Context, id uuid.UUID) (*Vehicle, error) {
	v, err := r.scanVehicle(ctx, `SELECT id, device_id, plate, model, fleet_id, tenant_id, created_at, updated_at FROM vehicles WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get vehicle by id: %w", err)
	}
	return v, nil
}

func (r *pgVehicleRepository) List(ctx context.Context, tenantID string, fleetID *uuid.UUID) ([]*Vehicle, error) {
	var rows *sql.Rows
	var err error
	if fleetID != nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, device_id, plate, model, fleet_id, tenant_id, created_at, updated_at
			FROM vehicles WHERE tenant_id = $1 AND fleet_id = $2 ORDER BY created_at DESC`, tenantID, fleetID)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, device_id, plate, model, fleet_id, tenant_id, created_at, updated_at
			FROM vehicles WHERE tenant_id = $1 ORDER BY created_at DESC`, tenantID)
	}
	if err != nil {
		return nil, fmt.Errorf("list vehicles: %w", err)
	}
	defer rows.Close()

	var vehicles []*Vehicle
	for rows.Next() {
		v, err := scanVehicleRow(rows)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, rows.Err()
}

func (r *pgVehicleRepository) Update(ctx context.Context, v *Vehicle) error {
	v.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		UPDATE vehicles SET device_id = $1, plate = $2, model = $3, fleet_id = $4, tenant_id = $5, updated_at = $6
		WHERE id = $7`,
		v.DeviceID, v.Plate, v.Model, v.FleetID, v.TenantID, v.UpdatedAt, v.ID,
	)
	if err != nil {
		return fmt.Errorf("update vehicle: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgVehicleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM vehicles WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete vehicle: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgVehicleRepository) scanVehicle(ctx context.Context, query string, args ...any) (*Vehicle, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanVehicleRow(row)
}

func scanVehicleRow(scanner interface {
	Scan(dest ...any) error
}) (*Vehicle, error) {
	var v Vehicle
	err := scanner.Scan(&v.ID, &v.DeviceID, &v.Plate, &v.Model, &v.FleetID, &v.TenantID, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &v, nil
}
