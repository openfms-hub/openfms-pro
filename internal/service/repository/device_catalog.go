package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type DeviceVendor struct {
	ID        uuid.UUID
	Code      string
	Name      string
	Status    string
	Metadata  map[string]any
	CreatedAt time.Time
	UpdatedAt time.Time
}

type DeviceModel struct {
	ID                 uuid.UUID
	Vendor             DeviceVendor
	ModelCode          string
	Name               string
	DeviceType         string
	SupportedProtocols []string
	Capabilities       map[string]any
	Status             string
	Metadata           map[string]any
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type DeviceCatalogFilter struct {
	Status     string
	DeviceType string
	Protocol   string
	Keyword    string
}

type DeviceCatalogRepository interface {
	ListVendors(ctx context.Context, filter DeviceCatalogFilter) ([]DeviceVendor, error)
	ListModels(ctx context.Context, filter DeviceCatalogFilter) ([]DeviceModel, error)
	GetModel(ctx context.Context, id uuid.UUID) (*DeviceModel, error)
}

type pgDeviceCatalogRepository struct {
	db *sql.DB
}

func NewDeviceCatalogRepository(db *sql.DB) DeviceCatalogRepository {
	return &pgDeviceCatalogRepository{db: db}
}

func (r *pgDeviceCatalogRepository) ListVendors(ctx context.Context, filter DeviceCatalogFilter) ([]DeviceVendor, error) {
	where := []string{"1 = 1"}
	args := []any{}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.TrimSpace(filter.Keyword)+"%")
		where = append(where, fmt.Sprintf("(v.code ILIKE $%d OR v.name ILIKE $%d)", len(args), len(args)))
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, code, name, 'active', metadata, created_at, updated_at
		FROM device_vendors v
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY name ASC`, args...)
	if err != nil {
		return nil, fmt.Errorf("list device vendors: %w", err)
	}
	defer rows.Close()

	items := []DeviceVendor{}
	for rows.Next() {
		item, err := scanDeviceVendorRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *pgDeviceCatalogRepository) ListModels(ctx context.Context, filter DeviceCatalogFilter) ([]DeviceModel, error) {
	where := []string{"1 = 1"}
	args := []any{}
	if strings.TrimSpace(filter.Status) != "" {
		args = append(args, strings.TrimSpace(filter.Status))
		where = append(where, fmt.Sprintf("m.status = $%d", len(args)))
	}
	if strings.TrimSpace(filter.DeviceType) != "" {
		args = append(args, strings.TrimSpace(filter.DeviceType))
		where = append(where, fmt.Sprintf("m.device_type = $%d", len(args)))
	}
	if strings.TrimSpace(filter.Protocol) != "" {
		args = append(args, strings.TrimSpace(filter.Protocol))
		where = append(where, fmt.Sprintf("m.supported_protocols ? $%d", len(args)))
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.TrimSpace(filter.Keyword)+"%")
		where = append(where, fmt.Sprintf("(m.model_code ILIKE $%d OR m.name ILIKE $%d OR v.code ILIKE $%d OR v.name ILIKE $%d)", len(args), len(args), len(args), len(args)))
	}
	rows, err := r.db.QueryContext(ctx, deviceModelSelect()+`
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY v.name ASC, m.name ASC`, args...)
	if err != nil {
		return nil, fmt.Errorf("list device models: %w", err)
	}
	defer rows.Close()

	items := []DeviceModel{}
	for rows.Next() {
		item, err := scanDeviceModelRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *pgDeviceCatalogRepository) GetModel(ctx context.Context, id uuid.UUID) (*DeviceModel, error) {
	model, err := scanDeviceModelRow(r.db.QueryRowContext(ctx, deviceModelSelect()+` WHERE m.id = $1`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get device model: %w", err)
	}
	return model, nil
}

func deviceModelSelect() string {
	return `
		SELECT
			m.id,
			m.model_code,
			m.name,
			m.device_type,
			m.supported_protocols,
			m.capabilities,
			m.status,
			m.metadata,
			m.created_at,
			m.updated_at,
			v.id,
			v.code,
			v.name,
			'active',
			v.metadata,
			v.created_at,
			v.updated_at
		FROM device_models m
		JOIN device_vendors v ON v.id = m.vendor_id`
}

func scanDeviceVendorRow(scanner interface{ Scan(dest ...any) error }) (*DeviceVendor, error) {
	var item DeviceVendor
	var metadata []byte
	if err := scanner.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &metadata, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return nil, err
	}
	item.Metadata = decodeJSONMap(metadata)
	return &item, nil
}

func scanDeviceModelRow(scanner interface{ Scan(dest ...any) error }) (*DeviceModel, error) {
	var item DeviceModel
	var supportedProtocols, capabilities, metadata, vendorMetadata []byte
	if err := scanner.Scan(
		&item.ID,
		&item.ModelCode,
		&item.Name,
		&item.DeviceType,
		&supportedProtocols,
		&capabilities,
		&item.Status,
		&metadata,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.Vendor.ID,
		&item.Vendor.Code,
		&item.Vendor.Name,
		&item.Vendor.Status,
		&vendorMetadata,
		&item.Vendor.CreatedAt,
		&item.Vendor.UpdatedAt,
	); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(supportedProtocols, &item.SupportedProtocols)
	item.Capabilities = decodeJSONMap(capabilities)
	item.Metadata = decodeJSONMap(metadata)
	item.Vendor.Metadata = decodeJSONMap(vendorMetadata)
	return &item, nil
}
