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
	ID              uuid.UUID
	DeviceID        *uuid.UUID
	Plate           string
	Code            string
	Name            string
	Model           string
	VIN             string
	Brand           string
	Color           string
	Status          string
	LifecycleStatus string
	FleetID         *uuid.UUID
	TenantID        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type VehicleRepository interface {
	Create(ctx context.Context, v *Vehicle) error
	GetByID(ctx context.Context, id uuid.UUID) (*Vehicle, error)
	List(ctx context.Context, tenantID string, fleetID *uuid.UUID) ([]*Vehicle, error)
	Update(ctx context.Context, v *Vehicle) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgVehicleRepository struct {
	db     *sql.DB
	assets AssetRepository
}

func NewVehicleRepository(db *sql.DB) VehicleRepository {
	return &pgVehicleRepository{db: db, assets: NewAssetRepository(db)}
}

func (r *pgVehicleRepository) Create(ctx context.Context, v *Vehicle) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	tenantID, err := r.resolveVehicleTenantID(ctx, v.TenantID)
	if err != nil {
		return err
	}

	asset := &VehicleAsset{
		ID:              v.ID,
		TenantID:        tenantID,
		OrgID:           v.FleetID,
		Code:            v.Code,
		Name:            firstNonEmptyString(v.Name, v.Plate, v.Code),
		Status:          v.Status,
		LifecycleStatus: v.LifecycleStatus,
		PlateNo:         v.Plate,
		VIN:             v.VIN,
		Brand:           v.Brand,
		Model:           v.Model,
		Color:           v.Color,
	}
	if err := r.assets.CreateVehicle(ctx, asset); err != nil {
		return err
	}
	if v.DeviceID != nil {
		if err := r.createPrimaryBinding(ctx, tenantID, v.ID, *v.DeviceID); err != nil {
			return err
		}
	}
	v.TenantID = tenantID.String()
	v.Code = asset.Code
	v.Name = asset.Name
	v.Status = asset.Status
	v.LifecycleStatus = asset.LifecycleStatus
	v.CreatedAt = asset.CreatedAt
	v.UpdatedAt = asset.UpdatedAt
	return nil
}

func (r *pgVehicleRepository) GetByID(ctx context.Context, id uuid.UUID) (*Vehicle, error) {
	tenantID, err := r.resolveVehicleTenantID(ctx, "")
	if err != nil {
		return nil, err
	}
	asset, err := r.assets.GetVehicleByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get vehicle by id: %w", err)
	}
	return vehicleFromAsset(asset), nil
}

func (r *pgVehicleRepository) List(ctx context.Context, tenantID string, fleetID *uuid.UUID) ([]*Vehicle, error) {
	resolvedTenantID, err := r.resolveVehicleTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	assets, err := r.assets.ListVehicles(ctx, resolvedTenantID, fleetID)
	if err != nil {
		return nil, fmt.Errorf("list vehicles: %w", err)
	}

	vehicles := make([]*Vehicle, 0, len(assets))
	for _, asset := range assets {
		vehicles = append(vehicles, vehicleFromAsset(asset))
	}
	return vehicles, nil
}

func (r *pgVehicleRepository) Update(ctx context.Context, v *Vehicle) error {
	tenantID, err := r.resolveVehicleTenantID(ctx, v.TenantID)
	if err != nil {
		return err
	}
	asset := &VehicleAsset{
		ID:              v.ID,
		TenantID:        tenantID,
		OrgID:           v.FleetID,
		Code:            v.Code,
		Name:            firstNonEmptyString(v.Name, v.Plate, v.Code),
		Status:          v.Status,
		LifecycleStatus: v.LifecycleStatus,
		PlateNo:         v.Plate,
		VIN:             v.VIN,
		Brand:           v.Brand,
		Model:           v.Model,
		Color:           v.Color,
	}
	return r.assets.UpdateVehicle(ctx, asset)
}

func (r *pgVehicleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.assets.ArchiveVehicle(ctx, id)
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

func (r *pgVehicleRepository) resolveVehicleTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve vehicle tenant: %w", err)
	}
	return tenant.ID, nil
}

func vehicleFromAsset(asset *VehicleAsset) *Vehicle {
	if asset == nil {
		return nil
	}
	return &Vehicle{
		ID:              asset.ID,
		DeviceID:        asset.CurrentDeviceID,
		Plate:           asset.PlateNo,
		Code:            asset.Code,
		Name:            asset.Name,
		Model:           asset.Model,
		VIN:             asset.VIN,
		Brand:           asset.Brand,
		Color:           asset.Color,
		Status:          asset.Status,
		LifecycleStatus: asset.LifecycleStatus,
		FleetID:         asset.OrgID,
		TenantID:        asset.TenantID.String(),
		CreatedAt:       asset.CreatedAt,
		UpdatedAt:       asset.UpdatedAt,
	}
}

func (r *pgVehicleRepository) createPrimaryBinding(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, deviceID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (tenant_id, asset_id, device_id, binding_role, status, effective_from, installed_at)
		VALUES ($1, $2, $3, 'primary_tracker', 'active', NOW(), NOW())
		ON CONFLICT DO NOTHING`,
		tenantID, assetID, deviceID,
	)
	if err != nil {
		return fmt.Errorf("create vehicle device binding: %w", err)
	}
	return nil
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
