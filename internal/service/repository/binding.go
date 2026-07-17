package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type AssetDeviceBinding struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	AssetID       uuid.UUID
	DeviceID      uuid.UUID
	BindingRole   string
	Status        string
	EffectiveFrom time.Time
	EffectiveTo   *time.Time
	InstalledAt   *time.Time
	RemovedAt     *time.Time
	Notes         string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AssetDeviceBindingRepository interface {
	GetActiveByDevice(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*AssetDeviceBinding, error)
	GetActiveByAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) ([]*AssetDeviceBinding, error)
	Bind(ctx context.Context, binding *AssetDeviceBinding) error
	End(ctx context.Context, tenantID uuid.UUID, bindingID uuid.UUID, endedAt time.Time) error
}

type pgAssetDeviceBindingRepository struct {
	db *sql.DB
}

func NewAssetDeviceBindingRepository(db *sql.DB) AssetDeviceBindingRepository {
	return &pgAssetDeviceBindingRepository{db: db}
}

func (r *pgAssetDeviceBindingRepository) GetActiveByDevice(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*AssetDeviceBinding, error) {
	binding, err := r.scanBinding(ctx, bindingSelect()+`
		WHERE tenant_id = $1
		  AND device_id = $2
		  AND status = 'active'
		  AND effective_from <= $3
		  AND (effective_to IS NULL OR effective_to > $3)
		ORDER BY effective_from DESC
		LIMIT 1`, tenantID, deviceID, ts)
	if err != nil {
		return nil, fmt.Errorf("get active binding by device: %w", err)
	}
	return binding, nil
}

func (r *pgAssetDeviceBindingRepository) GetActiveByAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) ([]*AssetDeviceBinding, error) {
	rows, err := r.db.QueryContext(ctx, bindingSelect()+`
		WHERE tenant_id = $1
		  AND asset_id = $2
		  AND status = 'active'
		  AND effective_to IS NULL
		ORDER BY effective_from DESC`, tenantID, assetID)
	if err != nil {
		return nil, fmt.Errorf("get active bindings by asset: %w", err)
	}
	defer rows.Close()

	var bindings []*AssetDeviceBinding
	for rows.Next() {
		binding, err := scanBindingRow(rows)
		if err != nil {
			return nil, err
		}
		bindings = append(bindings, binding)
	}
	return bindings, rows.Err()
}

func (r *pgAssetDeviceBindingRepository) Bind(ctx context.Context, binding *AssetDeviceBinding) error {
	if binding.ID == uuid.Nil {
		binding.ID = uuid.New()
	}
	if binding.BindingRole == "" {
		binding.BindingRole = "primary_tracker"
	}
	if !isValidAssetDeviceBindingRole(binding.BindingRole) {
		return ErrInvalidArgument
	}
	if binding.Status == "" {
		binding.Status = "active"
	}
	if binding.EffectiveFrom.IsZero() {
		binding.EffectiveFrom = time.Now().UTC()
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (id, tenant_id, asset_id, device_id, binding_role, status, effective_from, installed_at, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''))`,
		binding.ID,
		binding.TenantID,
		binding.AssetID,
		binding.DeviceID,
		binding.BindingRole,
		binding.Status,
		binding.EffectiveFrom,
		binding.InstalledAt,
		binding.Notes,
	)
	if err != nil {
		return fmt.Errorf("bind asset device: %w", err)
	}
	return nil
}

func (r *pgAssetDeviceBindingRepository) End(ctx context.Context, tenantID uuid.UUID, bindingID uuid.UUID, endedAt time.Time) error {
	if endedAt.IsZero() {
		endedAt = time.Now().UTC()
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE asset_device_bindings
		SET status = 'ended',
		    effective_to = $1,
		    removed_at = $1,
		    updated_at = $1
		WHERE tenant_id = $2 AND id = $3`,
		endedAt, tenantID, bindingID,
	)
	if err != nil {
		return fmt.Errorf("end asset device binding: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgAssetDeviceBindingRepository) scanBinding(ctx context.Context, query string, args ...any) (*AssetDeviceBinding, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanBindingRow(row)
}

func bindingSelect() string {
	return `
		SELECT id, tenant_id, asset_id, device_id, binding_role, status, effective_from, effective_to,
		       installed_at, removed_at, COALESCE(notes, ''), created_at, updated_at
		FROM asset_device_bindings`
}

func scanBindingRow(scanner interface {
	Scan(dest ...any) error
}) (*AssetDeviceBinding, error) {
	var binding AssetDeviceBinding
	if err := scanner.Scan(
		&binding.ID,
		&binding.TenantID,
		&binding.AssetID,
		&binding.DeviceID,
		&binding.BindingRole,
		&binding.Status,
		&binding.EffectiveFrom,
		&binding.EffectiveTo,
		&binding.InstalledAt,
		&binding.RemovedAt,
		&binding.Notes,
		&binding.CreatedAt,
		&binding.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &binding, nil
}
