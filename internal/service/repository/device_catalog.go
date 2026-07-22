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

type DeviceVendorInput struct {
	Code     string
	Name     string
	Status   string
	Metadata map[string]any
}

type DeviceModelInput struct {
	VendorID           uuid.UUID
	ModelCode          string
	Name               string
	DeviceType         string
	SupportedProtocols []string
	Capabilities       map[string]any
	Status             string
	Metadata           map[string]any
}

type DeviceCatalogRepository interface {
	ListVendors(ctx context.Context, filter DeviceCatalogFilter) ([]DeviceVendor, error)
	ListModels(ctx context.Context, filter DeviceCatalogFilter) ([]DeviceModel, error)
	GetModel(ctx context.Context, id uuid.UUID) (*DeviceModel, error)
	CreateVendor(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, input DeviceVendorInput) (*DeviceVendor, error)
	UpdateVendor(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, id uuid.UUID, input DeviceVendorInput) (*DeviceVendor, error)
	CreateModel(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, input DeviceModelInput) (*DeviceModel, error)
	UpdateModel(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, id uuid.UUID, input DeviceModelInput) (*DeviceModel, error)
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
	if strings.TrimSpace(filter.Status) != "" {
		args = append(args, strings.TrimSpace(filter.Status))
		where = append(where, fmt.Sprintf("v.status = $%d", len(args)))
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.TrimSpace(filter.Keyword)+"%")
		where = append(where, fmt.Sprintf("(v.code ILIKE $%d OR v.name ILIKE $%d)", len(args), len(args)))
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, code, name, status, metadata, created_at, updated_at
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

func (r *pgDeviceCatalogRepository) CreateVendor(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, input DeviceVendorInput) (*DeviceVendor, error) {
	normalized, err := normalizeDeviceVendorInput(input, true)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	metadataJSON, _ := json.Marshal(normalized.Metadata)
	vendor, err := scanDeviceVendorRow(tx.QueryRowContext(ctx, `
		INSERT INTO device_vendors (code, name, status, metadata)
		VALUES ($1, $2, $3, $4::jsonb)
		RETURNING id, code, name, status, metadata, created_at, updated_at`,
		normalized.Code, normalized.Name, normalized.Status, string(metadataJSON),
	))
	if err != nil {
		return nil, fmt.Errorf("create device vendor: %w", err)
	}
	if err := writeAudit(ctx, tx, tenantID, actorID, "device_vendor.created", "device_vendor", vendor.ID, nil, auditDeviceVendor(vendor), map[string]any{"source": "device_catalog"}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return vendor, nil
}

func (r *pgDeviceCatalogRepository) UpdateVendor(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, id uuid.UUID, input DeviceVendorInput) (*DeviceVendor, error) {
	normalized, err := normalizeDeviceVendorInput(input, false)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	before, err := scanDeviceVendorRow(tx.QueryRowContext(ctx, `SELECT id, code, name, status, metadata, created_at, updated_at FROM device_vendors WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get device vendor before update: %w", err)
	}
	metadataJSON, _ := json.Marshal(normalized.Metadata)
	vendor, err := scanDeviceVendorRow(tx.QueryRowContext(ctx, `
		UPDATE device_vendors
		SET name = $1,
		    status = $2,
		    metadata = $3::jsonb,
		    updated_at = NOW()
		WHERE id = $4
		RETURNING id, code, name, status, metadata, created_at, updated_at`,
		normalized.Name, normalized.Status, string(metadataJSON), id,
	))
	if err != nil {
		return nil, fmt.Errorf("update device vendor: %w", err)
	}
	if err := writeAudit(ctx, tx, tenantID, actorID, "device_vendor.updated", "device_vendor", vendor.ID, auditDeviceVendor(before), auditDeviceVendor(vendor), map[string]any{"source": "device_catalog"}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return vendor, nil
}

func (r *pgDeviceCatalogRepository) CreateModel(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, input DeviceModelInput) (*DeviceModel, error) {
	normalized, err := normalizeDeviceModelInput(input, true)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	protocolsJSON, _ := json.Marshal(normalized.SupportedProtocols)
	capabilitiesJSON, _ := json.Marshal(normalized.Capabilities)
	metadataJSON, _ := json.Marshal(normalized.Metadata)
	var modelID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO device_models (vendor_id, model_code, name, device_type, supported_protocols, capabilities, status, metadata)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7, $8::jsonb)
		RETURNING id`,
		normalized.VendorID, normalized.ModelCode, normalized.Name, normalized.DeviceType, string(protocolsJSON), string(capabilitiesJSON), normalized.Status, string(metadataJSON),
	).Scan(&modelID)
	if err != nil {
		return nil, fmt.Errorf("create device model: %w", err)
	}
	model, err := loadDeviceModelTx(ctx, tx, modelID)
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, tx, tenantID, actorID, "device_model.created", "device_model", model.ID, nil, auditDeviceModel(model), map[string]any{"source": "device_catalog"}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return model, nil
}

func (r *pgDeviceCatalogRepository) UpdateModel(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, id uuid.UUID, input DeviceModelInput) (*DeviceModel, error) {
	normalized, err := normalizeDeviceModelInput(input, false)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	before, err := loadDeviceModelTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	protocolsJSON, _ := json.Marshal(normalized.SupportedProtocols)
	capabilitiesJSON, _ := json.Marshal(normalized.Capabilities)
	metadataJSON, _ := json.Marshal(normalized.Metadata)
	_, err = tx.ExecContext(ctx, `
		UPDATE device_models
		SET vendor_id = $1,
		    name = $2,
		    device_type = $3,
		    supported_protocols = $4::jsonb,
		    capabilities = $5::jsonb,
		    status = $6,
		    metadata = $7::jsonb,
		    updated_at = NOW()
		WHERE id = $8`,
		normalized.VendorID, normalized.Name, normalized.DeviceType, string(protocolsJSON), string(capabilitiesJSON), normalized.Status, string(metadataJSON), id,
	)
	if err != nil {
		return nil, fmt.Errorf("update device model: %w", err)
	}
	model, err := loadDeviceModelTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, tx, tenantID, actorID, "device_model.updated", "device_model", model.ID, auditDeviceModel(before), auditDeviceModel(model), map[string]any{"source": "device_catalog"}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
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
			v.status,
			v.metadata,
			v.created_at,
			v.updated_at
		FROM device_models m
		JOIN device_vendors v ON v.id = m.vendor_id`
}

func loadDeviceModelTx(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*DeviceModel, error) {
	model, err := scanDeviceModelRow(tx.QueryRowContext(ctx, deviceModelSelect()+` WHERE m.id = $1`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load device model: %w", err)
	}
	return model, nil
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

func normalizeDeviceVendorInput(input DeviceVendorInput, requireCode bool) (DeviceVendorInput, error) {
	normalized := DeviceVendorInput{
		Code:     strings.ToLower(strings.TrimSpace(input.Code)),
		Name:     strings.TrimSpace(input.Name),
		Status:   strings.TrimSpace(input.Status),
		Metadata: coalesceMap(input.Metadata),
	}
	if requireCode && normalized.Code == "" {
		return normalized, ErrInvalidArgument
	}
	if normalized.Name == "" {
		return normalized, ErrInvalidArgument
	}
	if normalized.Status == "" {
		normalized.Status = "active"
	}
	if normalized.Status != "active" && normalized.Status != "inactive" {
		return normalized, ErrInvalidArgument
	}
	return normalized, nil
}

func normalizeDeviceModelInput(input DeviceModelInput, requireCode bool) (DeviceModelInput, error) {
	normalized := DeviceModelInput{
		VendorID:           input.VendorID,
		ModelCode:          strings.ToLower(strings.TrimSpace(input.ModelCode)),
		Name:               strings.TrimSpace(input.Name),
		DeviceType:         strings.TrimSpace(input.DeviceType),
		SupportedProtocols: normalizeStringList(input.SupportedProtocols),
		Capabilities:       coalesceMap(input.Capabilities),
		Status:             strings.TrimSpace(input.Status),
		Metadata:           coalesceMap(input.Metadata),
	}
	if normalized.VendorID == uuid.Nil || normalized.Name == "" || normalized.DeviceType == "" {
		return normalized, ErrInvalidArgument
	}
	if requireCode && normalized.ModelCode == "" {
		return normalized, ErrInvalidArgument
	}
	if normalized.Status == "" {
		normalized.Status = "active"
	}
	if normalized.Status != "active" && normalized.Status != "inactive" {
		return normalized, ErrInvalidArgument
	}
	if !stringInSet(normalized.DeviceType, []string{"gps_tracker", "mdvr", "dashcam", "obd", "sensor", "mobile_app"}) {
		return normalized, ErrInvalidArgument
	}
	if len(normalized.SupportedProtocols) == 0 {
		return normalized, ErrInvalidArgument
	}
	for _, protocol := range normalized.SupportedProtocols {
		if !stringInSet(protocol, []string{"jtt808", "jtt1078", "teltonika_fmb", "openfms_demo"}) {
			return normalized, ErrInvalidArgument
		}
	}
	return normalized, nil
}

func normalizeStringList(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		trimmed := strings.ToLower(strings.TrimSpace(value))
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}

func stringInSet(value string, allowed []string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

func auditDeviceVendor(v *DeviceVendor) map[string]any {
	return map[string]any{
		"code":   v.Code,
		"name":   v.Name,
		"status": v.Status,
	}
}

func auditDeviceModel(m *DeviceModel) map[string]any {
	return map[string]any{
		"vendor_code":         m.Vendor.Code,
		"model_code":          m.ModelCode,
		"name":                m.Name,
		"device_type":         m.DeviceType,
		"supported_protocols": m.SupportedProtocols,
		"capabilities":        m.Capabilities,
		"status":              m.Status,
	}
}
