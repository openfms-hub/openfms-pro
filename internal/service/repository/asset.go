package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type VehicleAsset struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	OrgID           *uuid.UUID
	Code            string
	Name            string
	Status          string
	LifecycleStatus string
	PlateNo         string
	VIN             string
	Brand           string
	Model           string
	Color           string
	CurrentDeviceID *uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AssetRepository interface {
	ListVehicles(ctx context.Context, tenantID uuid.UUID, fleetID *uuid.UUID) ([]*VehicleAsset, error)
	GetVehicleByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*VehicleAsset, error)
	CreateVehicle(ctx context.Context, vehicle *VehicleAsset) error
	UpdateVehicle(ctx context.Context, vehicle *VehicleAsset) error
	ArchiveVehicle(ctx context.Context, id uuid.UUID) error
}

type pgAssetRepository struct {
	db *sql.DB
}

func NewAssetRepository(db *sql.DB) AssetRepository {
	return &pgAssetRepository{db: db}
}

func (r *pgAssetRepository) ListVehicles(ctx context.Context, tenantID uuid.UUID, fleetID *uuid.UUID) ([]*VehicleAsset, error) {
	query := vehicleAssetSelect() + `
		WHERE a.tenant_id = $1
		  AND at.code = 'vehicle'
		  AND a.status <> 'archived'`
	args := []any{tenantID}
	if fleetID != nil {
		query += ` AND a.org_id = $2`
		args = append(args, *fleetID)
	}
	query += ` ORDER BY a.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list vehicle assets: %w", err)
	}
	defer rows.Close()

	var vehicles []*VehicleAsset
	for rows.Next() {
		vehicle, err := scanVehicleAssetRow(rows)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, rows.Err()
}

func (r *pgAssetRepository) GetVehicleByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*VehicleAsset, error) {
	vehicle, err := r.scanVehicleAsset(ctx, vehicleAssetSelect()+`
		WHERE a.tenant_id = $1
		  AND a.id = $2
		  AND at.code = 'vehicle'
		  AND a.status <> 'archived'`, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get vehicle asset by id: %w", err)
	}
	return vehicle, nil
}

func (r *pgAssetRepository) CreateVehicle(ctx context.Context, vehicle *VehicleAsset) error {
	if vehicle.ID == uuid.Nil {
		vehicle.ID = uuid.New()
	}
	if vehicle.Code == "" {
		vehicle.Code = "vehicle-" + vehicle.ID.String()
	}
	if vehicle.Name == "" {
		vehicle.Name = vehicle.PlateNo
	}
	if vehicle.Name == "" {
		vehicle.Name = vehicle.Code
	}
	if vehicle.Status == "" {
		vehicle.Status = "active"
	}
	if vehicle.LifecycleStatus == "" {
		vehicle.LifecycleStatus = "operating"
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create vehicle asset: %w", err)
	}
	defer tx.Rollback()

	var assetTypeID uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT id FROM asset_types WHERE code = 'vehicle'`).Scan(&assetTypeID); err != nil {
		return fmt.Errorf("get vehicle asset type: %w", err)
	}

	now := time.Now().UTC()
	vehicle.CreatedAt = now
	vehicle.UpdatedAt = now
	_, err = tx.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		vehicle.ID,
		vehicle.TenantID,
		vehicle.OrgID,
		assetTypeID,
		vehicle.Name,
		vehicle.Code,
		vehicle.Status,
		vehicle.LifecycleStatus,
		vehicle.CreatedAt,
		vehicle.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert vehicle asset: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO vehicle_profiles (asset_id, tenant_id, plate_no, vin, brand, model, color)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''))`,
		vehicle.ID,
		vehicle.TenantID,
		vehicle.PlateNo,
		vehicle.VIN,
		vehicle.Brand,
		vehicle.Model,
		vehicle.Color,
	)
	if err != nil {
		return fmt.Errorf("insert vehicle profile: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create vehicle asset: %w", err)
	}
	return nil
}

func (r *pgAssetRepository) UpdateVehicle(ctx context.Context, vehicle *VehicleAsset) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update vehicle asset: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE assets
		SET org_id = $1,
		    name = $2,
		    updated_at = $3
		WHERE id = $4
		  AND tenant_id = $5`,
		vehicle.OrgID,
		vehicle.Name,
		time.Now().UTC(),
		vehicle.ID,
		vehicle.TenantID,
	)
	if err != nil {
		return fmt.Errorf("update vehicle asset: %w", err)
	}
	if err := checkRowsAffected(res); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO vehicle_profiles (asset_id, tenant_id, plate_no, vin, brand, model, color)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''))
		ON CONFLICT (asset_id) DO UPDATE
		SET plate_no = EXCLUDED.plate_no,
		    vin = EXCLUDED.vin,
		    brand = EXCLUDED.brand,
		    model = EXCLUDED.model,
		    color = EXCLUDED.color`,
		vehicle.ID,
		vehicle.TenantID,
		vehicle.PlateNo,
		vehicle.VIN,
		vehicle.Brand,
		vehicle.Model,
		vehicle.Color,
	)
	if err != nil {
		return fmt.Errorf("upsert vehicle profile: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update vehicle asset: %w", err)
	}
	return nil
}

func (r *pgAssetRepository) ArchiveVehicle(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE assets
		SET status = 'archived',
		    lifecycle_status = 'retired',
		    updated_at = $1
		WHERE id = $2`,
		time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("archive vehicle asset: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgAssetRepository) scanVehicleAsset(ctx context.Context, query string, args ...any) (*VehicleAsset, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanVehicleAssetRow(row)
}

func vehicleAssetSelect() string {
	return `
		SELECT
			a.id,
			a.tenant_id,
			a.org_id,
			a.code,
			a.name,
			a.status,
			a.lifecycle_status,
			COALESCE(vp.plate_no, ''),
			COALESCE(vp.vin, ''),
			COALESCE(vp.brand, ''),
			COALESCE(vp.model, ''),
			COALESCE(vp.color, ''),
			s.current_device_id,
			a.created_at,
			a.updated_at
		FROM assets a
		JOIN asset_types at ON at.id = a.asset_type_id
		LEFT JOIN vehicle_profiles vp ON vp.asset_id = a.id
		LEFT JOIN asset_state_snapshots s ON s.asset_id = a.id`
}

func scanVehicleAssetRow(scanner interface {
	Scan(dest ...any) error
}) (*VehicleAsset, error) {
	var vehicle VehicleAsset
	if err := scanner.Scan(
		&vehicle.ID,
		&vehicle.TenantID,
		&vehicle.OrgID,
		&vehicle.Code,
		&vehicle.Name,
		&vehicle.Status,
		&vehicle.LifecycleStatus,
		&vehicle.PlateNo,
		&vehicle.VIN,
		&vehicle.Brand,
		&vehicle.Model,
		&vehicle.Color,
		&vehicle.CurrentDeviceID,
		&vehicle.CreatedAt,
		&vehicle.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &vehicle, nil
}
