package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Device struct {
	ID              uuid.UUID
	TenantUUID      uuid.UUID
	OrgID           *uuid.UUID
	VendorID        *uuid.UUID
	ModelID         *uuid.UUID
	ModelCode       string
	DeviceType      string
	SerialNo        string
	ProtocolHint    string
	LifecycleStatus string
	IMEI            string
	Phone           string
	Protocol        string
	Name            string
	Status          string
	TenantID        string
	Identities      []*DeviceIdentity
	Components      []*DeviceComponent
	MediaChannels   []*MediaChannel
	BoundAsset      *BoundAssetSummary
	Runtime         RuntimeSummary
	LatestTelemetry *TelemetryRecord
	// LatestTelemetryAt is only filled by ListDevicesWorkspace (batch query); nil means no telemetry row.
	LatestTelemetryAt *time.Time
	Diagnostics       DeviceDiagnostics
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type DeviceDiagnostics struct {
	PlatformDeviceID     string
	PreferredProtocol    string
	ProtocolIdentity     string
	ProtocolIdentityType string
	OnlineStatus         string
	LastSeenAt           *time.Time
	LastTelemetryAt      *time.Time
	LastReceivedAt       *time.Time
	LastCommandType      string
	LastCommandStatus    string
	LastCommandFailure   string
	LastCommandAt        *time.Time
}

type DeviceIdentity struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	DeviceID        uuid.UUID
	Protocol        string
	IdentityType    string
	RawValue        string
	NormalizedValue string
	Status          string
}

type DeviceIdentityResolution struct {
	Device   *Device
	Identity *DeviceIdentity
}

type DeviceComponent struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	DeviceID      uuid.UUID
	ComponentType string
	ChannelNo     string
	Name          string
	SemanticType  string
	BusType       string
	Direction     string
	Unit          string
	Status        string
}

type BoundAssetSummary struct {
	ID        uuid.UUID
	OrgID     *uuid.UUID
	AssetType string
	Code      string
	Name      string
}

type DeviceListFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Status         string
	OnlineStatus   string
	DeviceType     string
	Protocol       string
	BindingState   string
	Sort           string
	Page           PageRequest
}

type DeviceRepository interface {
	Create(ctx context.Context, d *Device) error
	GetByID(ctx context.Context, id uuid.UUID) (*Device, error)
	GetByIDScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*Device, error)
	GetByIMEI(ctx context.Context, imei string) (*Device, error)
	GetByDeviceID(ctx context.Context, deviceID string) (*Device, error)
	ResolveIdentity(ctx context.Context, tenantID uuid.UUID, protocol string, identityType string, rawValue string) (*DeviceIdentityResolution, error)
	ListIdentities(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*DeviceIdentity, error)
	CreateIdentity(ctx context.Context, identity *DeviceIdentity) error
	ListComponents(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*DeviceComponent, error)
	CreateComponent(ctx context.Context, component *DeviceComponent) error
	GetBoundAsset(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*BoundAssetSummary, error)
	LoadRuntime(ctx context.Context, tenantID uuid.UUID, device *Device) error
	LoadDiagnostics(ctx context.Context, tenantID uuid.UUID, device *Device) error
	List(ctx context.Context, tenantID string) ([]*Device, error)
	ListScoped(ctx context.Context, tenantID string, scope *AccountScope) ([]*Device, error)
	ListDevicesWorkspace(ctx context.Context, tenantID string, filter DeviceListFilter, scope *AccountScope) (*PagedResult[*Device], error)
	Update(ctx context.Context, d *Device) error
	UpdateStatusByIMEI(ctx context.Context, imei string, status string) error
	UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

func (r *pgDeviceRepository) LoadDiagnostics(ctx context.Context, tenantID uuid.UUID, device *Device) error {
	if device == nil {
		return errors.New("device is nil")
	}
	device.Diagnostics = DeviceDiagnostics{
		PlatformDeviceID:  device.ID.String(),
		PreferredProtocol: firstNonEmptyDeviceString(device.ProtocolHint, device.Protocol),
		OnlineStatus:      "unknown",
	}

	var onlineStatus sql.NullString
	var lastSeenAt sql.NullTime
	if err := r.db.QueryRowContext(ctx, `
		SELECT online_status, last_seen_at
		FROM device_state_snapshots
		WHERE tenant_id = $1 AND device_id = $2`, tenantID, device.ID).Scan(&onlineStatus, &lastSeenAt); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("load device diagnostics state: %w", err)
	}
	if onlineStatus.Valid {
		device.Diagnostics.OnlineStatus = onlineStatus.String
	}
	if lastSeenAt.Valid {
		device.Diagnostics.LastSeenAt = &lastSeenAt.Time
	}

	var protocol, identityType, rawValue sql.NullString
	if err := r.db.QueryRowContext(ctx, `
		SELECT protocol, identity_type, raw_value
		FROM device_identities identity
		WHERE identity.tenant_id = $1
		  AND identity.device_id = $2
		  AND identity.status NOT IN ('released', 'blocked')
		ORDER BY
		  CASE WHEN identity.last_seen_at IS NULL THEN 1 ELSE 0 END,
		  identity.last_seen_at DESC NULLS LAST,
		  CASE
		    WHEN identity.protocol = NULLIF($3, '') AND identity.identity_type IN ('terminal_id', 'phone', 'msisdn') THEN 0
		    WHEN identity.identity_type IN ('terminal_id', 'phone', 'msisdn') THEN 1
		    WHEN identity.identity_type = 'imei' THEN 2
		    WHEN identity.identity_type = 'vendor_device_id' THEN 3
		    ELSE 4
		  END,
		  identity.created_at DESC
		LIMIT 1`, tenantID, device.ID, device.Diagnostics.PreferredProtocol).Scan(&protocol, &identityType, &rawValue); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("load device diagnostics identity: %w", err)
	}
	if protocol.Valid {
		device.Diagnostics.PreferredProtocol = protocol.String
	}
	if identityType.Valid {
		device.Diagnostics.ProtocolIdentityType = identityType.String
	}
	if rawValue.Valid {
		device.Diagnostics.ProtocolIdentity = rawValue.String
	}

	var telemetryAt, receivedAt sql.NullTime
	var telemetryProtocol sql.NullString
	if err := r.db.QueryRowContext(ctx, `
		SELECT ts, received_at, protocol
		FROM telemetry_observations
		WHERE tenant_id = $1 AND device_id = $2
		ORDER BY ts DESC, ingest_seq DESC
		LIMIT 1`, tenantID, device.ID).Scan(&telemetryAt, &receivedAt, &telemetryProtocol); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("load device diagnostics telemetry: %w", err)
	}
	if telemetryAt.Valid {
		device.Diagnostics.LastTelemetryAt = &telemetryAt.Time
	}
	if receivedAt.Valid {
		device.Diagnostics.LastReceivedAt = &receivedAt.Time
	}
	if telemetryProtocol.Valid && device.Diagnostics.PreferredProtocol == "" {
		device.Diagnostics.PreferredProtocol = telemetryProtocol.String
	}

	var commandType, commandStatus, failureReason sql.NullString
	var commandAt sql.NullTime
	if err := r.db.QueryRowContext(ctx, `
		SELECT command_type, status, failure_reason, created_at
		FROM asset_commands
		WHERE tenant_id = $1 AND device_id = $2
		ORDER BY created_at DESC
		LIMIT 1`, tenantID, device.ID).Scan(&commandType, &commandStatus, &failureReason, &commandAt); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("load device diagnostics command: %w", err)
	}
	if commandType.Valid {
		device.Diagnostics.LastCommandType = commandType.String
	}
	if commandStatus.Valid {
		device.Diagnostics.LastCommandStatus = commandStatus.String
	}
	if failureReason.Valid {
		device.Diagnostics.LastCommandFailure = failureReason.String
	}
	if commandAt.Valid {
		device.Diagnostics.LastCommandAt = &commandAt.Time
	}
	return nil
}

func firstNonEmptyDeviceString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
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
	tenantID, err := r.resolveDeviceTenantID(ctx, d.TenantID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	d.CreatedAt = now
	d.UpdatedAt = now

	protocol := d.ProtocolHint
	if protocol == "" {
		protocol = d.Protocol
	}
	if protocol == "" {
		protocol = "jtt808"
	}
	status := d.Status
	if status == "" || status == "offline" || status == "online" {
		status = "active"
	}
	lifecycleStatus := d.LifecycleStatus
	if lifecycleStatus == "" {
		lifecycleStatus = "installed"
	}

	var modelID *uuid.UUID
	if d.ModelID != nil {
		modelID = d.ModelID
	} else if strings.TrimSpace(d.ModelCode) != "" {
		var resolvedModelID uuid.UUID
		if err := r.db.QueryRowContext(ctx, `SELECT id FROM device_models WHERE model_code = $1`, strings.TrimSpace(d.ModelCode)).Scan(&resolvedModelID); err == nil {
			modelID = &resolvedModelID
		}
	} else {
		modelCode := "demo-jtt808-tracker"
		if protocol == "teltonika_fmb" || protocol == "teltonika" {
			modelCode = "demo-teltonika-fmb"
			protocol = "teltonika_fmb"
		}
		var resolvedModelID uuid.UUID
		if err := r.db.QueryRowContext(ctx, `SELECT id FROM device_models WHERE model_code = $1`, modelCode).Scan(&resolvedModelID); err == nil {
			modelID = &resolvedModelID
		}
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO devices (id, tenant_id, org_id, vendor_id, model_id, name, serial_no, protocol_hint, status, lifecycle_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10, $11, $12)`,
		d.ID, tenantID, d.OrgID, d.VendorID, modelID, d.Name, d.SerialNo, protocol, status, lifecycleStatus, d.CreatedAt, d.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "uq_devices_tenant_serial" {
			return ErrDeviceSerialConflict
		}
		return fmt.Errorf("insert device: %w", err)
	}
	if d.IMEI != "" {
		if err := r.upsertIdentity(ctx, tenantID, d.ID, protocol, "imei", d.IMEI); err != nil {
			return err
		}
	}
	if d.Phone != "" {
		if err := r.upsertIdentity(ctx, tenantID, d.ID, protocol, "phone", d.Phone); err != nil {
			return err
		}
		if protocol == "jtt808" || protocol == "jtt1078" {
			if err := r.upsertIdentity(ctx, tenantID, d.ID, protocol, "terminal_id", d.Phone); err != nil {
				return err
			}
		}
	}
	d.TenantUUID = tenantID
	d.TenantID = tenantID.String()
	d.ProtocolHint = protocol
	d.Protocol = protocol
	d.Status = status
	d.LifecycleStatus = lifecycleStatus
	return nil
}

func (r *pgDeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*Device, error) {
	d, err := r.scanDevice(ctx, deviceSelect()+` WHERE d.id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get device by id: %w", err)
	}
	return d, nil
}

func (r *pgDeviceRepository) GetByIDScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*Device, error) {
	d, err := r.scanDevice(ctx, deviceSelect()+` WHERE d.tenant_id = $1 AND d.id = $2`, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get scoped device by id: %w", err)
	}
	if scope.CanSeeDevice(&d.ID, nil) {
		return d, nil
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT asset.id, asset.org_id
		FROM asset_device_bindings binding
		JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
		WHERE binding.tenant_id = $1
		  AND binding.device_id = $2
		  AND binding.status = 'active'
		  AND binding.effective_from <= NOW()
		  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
		  AND asset.status <> 'archived'`, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get scoped device asset orgs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var assetID uuid.UUID
		var orgID *uuid.UUID
		if err := rows.Scan(&assetID, &orgID); err != nil {
			return nil, err
		}
		if scope.CanSeeDevice(&d.ID, orgID) || scope.CanSeeAsset(&assetID, orgID) {
			return d, nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotFound
}

func (r *pgDeviceRepository) GetByIMEI(ctx context.Context, imei string) (*Device, error) {
	resolved, err := r.resolveAnyIdentity(ctx, "imei", imei)
	if err != nil {
		return nil, fmt.Errorf("get device by imei: %w", err)
	}
	return resolved.Device, nil
}

func (r *pgDeviceRepository) GetByDeviceID(ctx context.Context, deviceID string) (*Device, error) {
	resolved, err := r.resolveAnyIdentity(ctx, "", deviceID)
	if err != nil {
		return nil, fmt.Errorf("get device by device id: %w", err)
	}
	return resolved.Device, nil
}

func (r *pgDeviceRepository) ResolveIdentity(ctx context.Context, tenantID uuid.UUID, protocol string, identityType string, rawValue string) (*DeviceIdentityResolution, error) {
	normalized := normalizeDeviceIdentity(identityType, rawValue)
	row := r.db.QueryRowContext(ctx, `
		SELECT
			identity.id,
			identity.tenant_id,
			identity.device_id,
			identity.protocol,
			identity.identity_type,
			identity.raw_value,
			identity.normalized_value,
			identity.status,
			device.id,
			device.tenant_id,
			device.org_id,
			device.vendor_id,
			device.model_id,
			COALESCE(model.model_code, ''),
			COALESCE(model.device_type, ''),
			COALESCE(device.name, ''),
			COALESCE(device.serial_no, ''),
			COALESCE(device.protocol_hint, ''),
			device.status,
			device.lifecycle_status,
			device.created_at,
			device.updated_at
		FROM device_identities identity
		JOIN devices device ON device.id = identity.device_id
		LEFT JOIN device_models model ON model.id = device.model_id
		WHERE identity.tenant_id = $1
		  AND identity.protocol = $2
		  AND identity.identity_type = $3
		  AND identity.normalized_value = $4
		  AND identity.status NOT IN ('released', 'blocked')
		LIMIT 1`,
		tenantID, protocol, identityType, normalized,
	)

	var identity DeviceIdentity
	var device Device
	if err := row.Scan(
		&identity.ID,
		&identity.TenantID,
		&identity.DeviceID,
		&identity.Protocol,
		&identity.IdentityType,
		&identity.RawValue,
		&identity.NormalizedValue,
		&identity.Status,
		&device.ID,
		&device.TenantUUID,
		&device.OrgID,
		&device.VendorID,
		&device.ModelID,
		&device.ModelCode,
		&device.DeviceType,
		&device.Name,
		&device.SerialNo,
		&device.ProtocolHint,
		&device.Status,
		&device.LifecycleStatus,
		&device.CreatedAt,
		&device.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	device.TenantID = device.TenantUUID.String()
	device.Protocol = device.ProtocolHint
	setDeviceCompatibilityFields(&device, &identity)

	return &DeviceIdentityResolution{
		Device:   &device,
		Identity: &identity,
	}, nil
}

func (r *pgDeviceRepository) ListIdentities(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*DeviceIdentity, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status
		FROM device_identities
		WHERE tenant_id = $1
		  AND device_id = $2
		  AND status NOT IN ('released', 'blocked')
		ORDER BY identity_type ASC, protocol ASC, created_at ASC`, tenantID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("list device identities: %w", err)
	}
	defer rows.Close()

	var identities []*DeviceIdentity
	for rows.Next() {
		var identity DeviceIdentity
		if err := rows.Scan(
			&identity.ID,
			&identity.TenantID,
			&identity.DeviceID,
			&identity.Protocol,
			&identity.IdentityType,
			&identity.RawValue,
			&identity.NormalizedValue,
			&identity.Status,
		); err != nil {
			return nil, err
		}
		identities = append(identities, &identity)
	}
	return identities, rows.Err()
}

func (r *pgDeviceRepository) ListComponents(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*DeviceComponent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, device_id, component_type, channel_no, COALESCE(name, ''), semantic_type,
		       COALESCE(bus_type, ''), COALESCE(direction, ''), COALESCE(unit, ''), status
		FROM device_components
		WHERE tenant_id = $1 AND device_id = $2
		ORDER BY component_type ASC, channel_no ASC`, tenantID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("list device components: %w", err)
	}
	defer rows.Close()

	var components []*DeviceComponent
	for rows.Next() {
		var component DeviceComponent
		if err := rows.Scan(
			&component.ID,
			&component.TenantID,
			&component.DeviceID,
			&component.ComponentType,
			&component.ChannelNo,
			&component.Name,
			&component.SemanticType,
			&component.BusType,
			&component.Direction,
			&component.Unit,
			&component.Status,
		); err != nil {
			return nil, err
		}
		components = append(components, &component)
	}
	return components, rows.Err()
}

func (r *pgDeviceRepository) CreateComponent(ctx context.Context, component *DeviceComponent) error {
	if component == nil || component.TenantID == uuid.Nil || component.DeviceID == uuid.Nil {
		return ErrInvalidArgument
	}
	component.ComponentType = strings.TrimSpace(component.ComponentType)
	component.ChannelNo = strings.TrimSpace(component.ChannelNo)
	component.SemanticType = strings.TrimSpace(component.SemanticType)
	component.Name = strings.TrimSpace(component.Name)
	component.BusType = strings.TrimSpace(component.BusType)
	component.Direction = strings.TrimSpace(component.Direction)
	component.Unit = strings.TrimSpace(component.Unit)
	component.Status = strings.TrimSpace(component.Status)
	if component.ComponentType == "" || component.ChannelNo == "" || component.SemanticType == "" {
		return ErrInvalidArgument
	}
	if component.Status == "" {
		component.Status = "active"
	}
	if component.ID == uuid.Nil {
		component.ID = uuid.New()
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO device_components (
			id, tenant_id, device_id, component_type, channel_no, name,
			semantic_type, bus_type, direction, unit, status
		)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), $11)`,
		component.ID,
		component.TenantID,
		component.DeviceID,
		component.ComponentType,
		component.ChannelNo,
		component.Name,
		component.SemanticType,
		component.BusType,
		component.Direction,
		component.Unit,
		component.Status,
	)
	if err != nil {
		return fmt.Errorf("create device component: %w", err)
	}
	return nil
}

func (r *pgDeviceRepository) CreateIdentity(ctx context.Context, identity *DeviceIdentity) error {
	if identity == nil {
		return ErrInvalidArgument
	}
	if identity.TenantID == uuid.Nil || identity.DeviceID == uuid.Nil {
		return ErrInvalidArgument
	}
	protocol := strings.TrimSpace(identity.Protocol)
	identityType := strings.TrimSpace(identity.IdentityType)
	rawValue := strings.TrimSpace(identity.RawValue)
	if protocol == "" || identityType == "" || rawValue == "" {
		return ErrInvalidArgument
	}
	status := strings.TrimSpace(identity.Status)
	if status == "" {
		status = "verified"
	}
	if !isValidDeviceIdentityType(identityType) {
		return ErrInvalidArgument
	}
	if status != "unknown" && status != "pending" && status != "verified" && status != "released" && status != "blocked" {
		return ErrInvalidArgument
	}
	if identity.ID == uuid.Nil {
		identity.ID = uuid.New()
	}
	identity.NormalizedValue = normalizeDeviceIdentity(identityType, rawValue)
	var verifiedAt *time.Time
	if status == "verified" {
		now := time.Now().UTC()
		verifiedAt = &now
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO device_identities (
			id,
			tenant_id,
			device_id,
			protocol,
			identity_type,
			raw_value,
			normalized_value,
			status,
			first_seen_at,
			last_seen_at,
			verified_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW(), $9)`,
		identity.ID,
		identity.TenantID,
		identity.DeviceID,
		protocol,
		identityType,
		rawValue,
		identity.NormalizedValue,
		status,
		verifiedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDeviceIdentityConflict
		}
		return fmt.Errorf("create device identity: %w", err)
	}
	identity.Protocol = protocol
	identity.IdentityType = identityType
	identity.RawValue = rawValue
	identity.Status = status
	return nil
}

func (r *pgDeviceRepository) GetBoundAsset(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, ts time.Time) (*BoundAssetSummary, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT asset.id, asset.org_id, asset_type.code, asset.code, asset.name
		FROM asset_device_bindings binding
		JOIN assets asset ON asset.id = binding.asset_id
		JOIN asset_types asset_type ON asset_type.id = asset.asset_type_id
		WHERE binding.tenant_id = $1
		  AND binding.device_id = $2
		  AND binding.status = 'active'
		  AND binding.effective_from <= $3
		  AND (binding.effective_to IS NULL OR binding.effective_to > $3)
		ORDER BY binding.effective_from DESC
		LIMIT 1`, tenantID, deviceID, ts)

	var asset BoundAssetSummary
	if err := row.Scan(&asset.ID, &asset.OrgID, &asset.AssetType, &asset.Code, &asset.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get bound asset: %w", err)
	}
	return &asset, nil
}

func (r *pgDeviceRepository) LoadRuntime(ctx context.Context, tenantID uuid.UUID, device *Device) error {
	if device == nil {
		return errors.New("device is nil")
	}
	sourceDeviceID := device.ID

	row := r.db.QueryRowContext(ctx, `
		SELECT
			observation.observed_device_id,
			observation.asset_id,
			observation.device_id,
			observation.ts,
			observation.received_at,
			observation.lat,
			observation.lng,
			COALESCE(observation.speed, 0),
			COALESCE(observation.heading, 0),
			COALESCE(observation.altitude, 0),
			COALESCE(observation.ignition, FALSE),
			COALESCE(observation.odometer, 0),
			observation.fuel_level,
			(NULLIF(observation.sensor_payload ->> 'temperature', ''))::DOUBLE PRECISION,
			COALESCE(observation.satellites, 0),
			COALESCE(observation.sensor_payload -> 'alarms', 'null'::jsonb),
			observation.protocol,
			observation.tenant_id::TEXT
		FROM telemetry_observations observation
		WHERE observation.tenant_id = $1
		  AND observation.device_id = $2
		ORDER BY observation.ts DESC, observation.ingest_seq DESC
		LIMIT 1`, tenantID, device.ID)

	var rec TelemetryRecord
	var deviceUUID uuid.UUID
	var rawProtocol sql.NullString
	var alarms []byte
	var receivedAt time.Time
	var lat sql.NullFloat64
	var lng sql.NullFloat64
	var temperature sql.NullFloat64
	err := row.Scan(
		&rec.DeviceID,
		&rec.AssetID,
		&deviceUUID,
		&rec.Ts,
		&receivedAt,
		&lat,
		&lng,
		&rec.Speed,
		&rec.Heading,
		&rec.Altitude,
		&rec.Ignition,
		&rec.Odometer,
		&rec.FuelLevel,
		&temperature,
		&rec.Satellites,
		&alarms,
		&rawProtocol,
		&rec.TenantID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			device.LatestTelemetry = nil
			device.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
				RequiresPosition: true,
				HasPosition:      false,
				SourceDeviceID:   &sourceDeviceID,
				SourceDeviceName: device.Name,
			})
			return nil
		}
		return fmt.Errorf("load device runtime: %w", err)
	}

	rec.DeviceUUID = &deviceUUID
	rec.Alarms = alarms
	if rawProtocol.Valid {
		rec.RawProtocol = rawProtocol.String
	}
	hasPosition := lat.Valid && lng.Valid
	if hasPosition {
		rec.Lat = lat.Float64
		rec.Lng = lng.Float64
		if temperature.Valid {
			rec.Temperature = &temperature.Float64
		}
		device.LatestTelemetry = &rec
	} else {
		device.LatestTelemetry = nil
	}
	device.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: &rec.Ts,
		LastReceivedAt:    &receivedAt,
		RequiresPosition:  true,
		HasPosition:       hasPosition,
		SourceDeviceID:    &sourceDeviceID,
		SourceDeviceName:  device.Name,
	})
	return nil
}

func (r *pgDeviceRepository) List(ctx context.Context, tenantID string) ([]*Device, error) {
	resolvedTenantID, err := r.resolveDeviceTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, deviceSelect()+`
		WHERE d.tenant_id = $1
		ORDER BY d.created_at DESC`, resolvedTenantID)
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

func (r *pgDeviceRepository) ListScoped(ctx context.Context, tenantID string, scope *AccountScope) ([]*Device, error) {
	if !scope.HasBusinessScope() {
		return []*Device{}, nil
	}
	if scope.HasTenantScope {
		return r.List(ctx, tenantID)
	}

	resolvedTenantID, err := r.resolveDeviceTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	query := deviceSelect() + `
		WHERE d.tenant_id = $1`
	args := []any{resolvedTenantID}

	scopeConditions := make([]string, 0, 3)
	boundAssetConditions := make([]string, 0, 2)
	if len(scope.OrganizationIDs) > 0 {
		boundAssetConditions = append(boundAssetConditions, uuidInCondition("asset.org_id", scope.OrganizationIDs, &args))
	}
	if len(scope.AssetIDs) > 0 {
		boundAssetConditions = append(boundAssetConditions, uuidInCondition("asset.id", scope.AssetIDs, &args))
	}
	if len(boundAssetConditions) > 0 {
		scopeConditions = append(scopeConditions, `EXISTS (
			SELECT 1
			FROM asset_device_bindings binding
			JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
			WHERE binding.tenant_id = d.tenant_id
			  AND binding.device_id = d.id
			  AND binding.status = 'active'
			  AND binding.effective_from <= NOW()
			  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
			  AND asset.status <> 'archived'
			  AND (`+strings.Join(boundAssetConditions, ` OR `)+`)
		)`)
	}
	if len(scope.DeviceIDs) > 0 {
		scopeConditions = append(scopeConditions, uuidInCondition("d.id", scope.DeviceIDs, &args))
	}
	if len(scopeConditions) == 0 {
		return []*Device{}, nil
	}
	query += ` AND (` + strings.Join(scopeConditions, ` OR `) + `)`
	query += ` ORDER BY d.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list scoped devices: %w", err)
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

func (r *pgDeviceRepository) ListDevicesWorkspace(ctx context.Context, tenantID string, filter DeviceListFilter, scope *AccountScope) (*PagedResult[*Device], error) {
	resolvedTenantID, err := r.resolveDeviceTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	page := filter.Page.Normalize()
	if scope != nil {
		if !scope.HasBusinessScope() || (scope.TenantID != uuid.Nil && scope.TenantID != resolvedTenantID) {
			return &PagedResult[*Device]{Items: []*Device{}, Pagination: NewPagination(page, 0)}, nil
		}
	}

	where, args, visible := buildDeviceListWhere(resolvedTenantID, filter, scope)
	if !visible {
		return &PagedResult[*Device]{Items: []*Device{}, Pagination: NewPagination(page, 0)}, nil
	}
	sortExpr, err := deviceListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	countQuery := `SELECT COUNT(*) FROM devices d LEFT JOIN device_models m ON m.id = d.model_id ` + where
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace devices: %w", err)
	}

	args = append(args, page.PageSize, page.Offset())
	query := deviceSelect() + where + ` ORDER BY ` + sortExpr + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace devices: %w", err)
	}
	defer rows.Close()

	items := []*Device{}
	for rows.Next() {
		device, err := scanDeviceRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, device)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachLatestTelemetryAt(ctx, resolvedTenantID, items); err != nil {
		return nil, err
	}
	return &PagedResult[*Device]{Items: items, Pagination: NewPagination(page, total)}, nil
}

// attachLatestTelemetryAt fills LatestTelemetryAt for a page of devices with one grouped query,
// so clients can skip /devices/:id/location for devices that have no telemetry (it returns 404).
func (r *pgDeviceRepository) attachLatestTelemetryAt(ctx context.Context, tenantID uuid.UUID, devices []*Device) error {
	if len(devices) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(devices))
	for _, device := range devices {
		ids = append(ids, device.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT observation.device_id, MAX(observation.ts)
		FROM telemetry_observations observation
		WHERE observation.tenant_id = $1
		  AND observation.device_id = ANY($2)
		GROUP BY observation.device_id`, tenantID, ids)
	if err != nil {
		return fmt.Errorf("load device latest telemetry time: %w", err)
	}
	defer rows.Close()
	latest := make(map[uuid.UUID]time.Time, len(devices))
	for rows.Next() {
		var id uuid.UUID
		var ts time.Time
		if err := rows.Scan(&id, &ts); err != nil {
			return fmt.Errorf("scan device latest telemetry time: %w", err)
		}
		latest[id] = ts
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, device := range devices {
		if ts, ok := latest[device.ID]; ok {
			tsCopy := ts
			device.LatestTelemetryAt = &tsCopy
		}
	}
	return nil
}

func (r *pgDeviceRepository) Update(ctx context.Context, d *Device) error {
	tenantID, err := r.resolveDeviceTenantID(ctx, d.TenantID)
	if err != nil {
		return err
	}
	d.UpdatedAt = time.Now().UTC()
	protocol := d.ProtocolHint
	if protocol == "" {
		protocol = d.Protocol
	}
	var modelID *uuid.UUID
	if d.ModelID != nil {
		modelID = d.ModelID
	} else if strings.TrimSpace(d.ModelCode) != "" {
		var resolvedModelID uuid.UUID
		if err := r.db.QueryRowContext(ctx, `SELECT id FROM device_models WHERE model_code = $1`, strings.TrimSpace(d.ModelCode)).Scan(&resolvedModelID); err == nil {
			modelID = &resolvedModelID
		}
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE devices
		SET name = $1,
		    protocol_hint = COALESCE(NULLIF($2, ''), protocol_hint),
		    status = $3,
		    serial_no = NULLIF($4, ''),
		    lifecycle_status = COALESCE(NULLIF($5, ''), lifecycle_status),
		    model_id = COALESCE($6, model_id),
		    updated_at = $7
		WHERE id = $8 AND tenant_id = $9`,
		d.Name, protocol, d.Status, d.SerialNo, d.LifecycleStatus, modelID, d.UpdatedAt, d.ID, tenantID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "uq_devices_tenant_serial" {
			return ErrDeviceSerialConflict
		}
		return fmt.Errorf("update device: %w", err)
	}
	if err := checkRowsAffected(res); err != nil {
		return err
	}
	if protocol == "" {
		protocol = d.Protocol
	}
	if protocol == "" {
		protocol = "jtt808"
	}
	if d.IMEI != "" {
		if err := r.upsertIdentity(ctx, tenantID, d.ID, protocol, "imei", d.IMEI); err != nil {
			return err
		}
	}
	if d.Phone != "" {
		if err := r.upsertIdentity(ctx, tenantID, d.ID, protocol, "phone", d.Phone); err != nil {
			return err
		}
	}
	return nil
}

func buildDeviceListWhere(tenantID uuid.UUID, filter DeviceListFilter, scope *AccountScope) (string, []any, bool) {
	args := []any{tenantID}
	conditions := []string{`d.tenant_id = $1`}

	scopeConditions := make([]string, 0, 3)
	if scope != nil && !scope.HasTenantScope {
		boundAssetConditions := make([]string, 0, 2)
		if len(scope.OrganizationIDs) > 0 {
			boundAssetConditions = append(boundAssetConditions, uuidInCondition("asset.org_id", scope.OrganizationIDs, &args))
		}
		if len(scope.AssetIDs) > 0 {
			boundAssetConditions = append(boundAssetConditions, uuidInCondition("asset.id", scope.AssetIDs, &args))
		}
		if len(boundAssetConditions) > 0 {
			scopeConditions = append(scopeConditions, `EXISTS (
				SELECT 1
				FROM asset_device_bindings binding
				JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
				WHERE binding.tenant_id = d.tenant_id
				  AND binding.device_id = d.id
				  AND binding.status = 'active'
				  AND binding.effective_from <= NOW()
				  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
				  AND asset.status <> 'archived'
				  AND (`+strings.Join(boundAssetConditions, ` OR `)+`)
			)`)
		}
		if len(scope.DeviceIDs) > 0 {
			scopeConditions = append(scopeConditions, uuidInCondition("d.id", scope.DeviceIDs, &args))
		}
		if len(scopeConditions) == 0 {
			return "", nil, false
		}
		conditions = append(conditions, `(`+strings.Join(scopeConditions, ` OR `)+`)`)
	}

	if filter.OrganizationID != nil {
		args = append(args, *filter.OrganizationID)
		conditions = append(conditions, fmt.Sprintf(`(EXISTS (
			SELECT 1
			FROM organizations selected_org
			JOIN organizations device_org
			  ON device_org.tenant_id = selected_org.tenant_id
			 AND (device_org.path = selected_org.path OR device_org.path LIKE selected_org.path || '/%%')
			WHERE selected_org.tenant_id = d.tenant_id
			  AND selected_org.id = $%d
			  AND device_org.id = d.org_id
		) OR EXISTS (
			SELECT 1
			FROM asset_device_bindings binding
			JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
			JOIN organizations selected_org ON selected_org.tenant_id = asset.tenant_id AND selected_org.id = $%d
			JOIN organizations asset_org ON asset_org.id = asset.org_id AND asset_org.tenant_id = asset.tenant_id
			WHERE binding.tenant_id = d.tenant_id
			  AND binding.device_id = d.id
			  AND binding.status = 'active'
			  AND binding.effective_from <= NOW()
			  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
			  AND (asset_org.path = selected_org.path OR asset_org.path LIKE selected_org.path || '/%%')
		))`, len(args), len(args)))
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		conditions = append(conditions, fmt.Sprintf(`(
			LOWER(COALESCE(d.name, '')) LIKE $%d OR
			LOWER(COALESCE(d.serial_no, '')) LIKE $%d OR
			EXISTS (
				SELECT 1
				FROM device_identities identity
				WHERE identity.tenant_id = d.tenant_id
				  AND identity.device_id = d.id
				  AND LOWER(identity.raw_value) LIKE $%d
			)
		)`, len(args), len(args), len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf(`d.status = $%d`, len(args)))
	} else {
		conditions = append(conditions, `d.status <> 'retired'`)
	}
	if filter.OnlineStatus != "" {
		// Same definition as the dashboard device summary: no snapshot means 'unknown'.
		args = append(args, filter.OnlineStatus)
		conditions = append(conditions, fmt.Sprintf(`COALESCE((
			SELECT state.online_status
			FROM device_state_snapshots state
			WHERE state.device_id = d.id AND state.tenant_id = d.tenant_id
			LIMIT 1
		), 'unknown') = $%d`, len(args)))
	}
	if filter.DeviceType != "" {
		args = append(args, filter.DeviceType)
		conditions = append(conditions, fmt.Sprintf(`m.device_type = $%d`, len(args)))
	}
	if filter.Protocol != "" {
		args = append(args, filter.Protocol)
		conditions = append(conditions, fmt.Sprintf(`d.protocol_hint = $%d`, len(args)))
	}
	if filter.BindingState == "bound" || filter.BindingState == "unbound" {
		exists := `EXISTS (
			SELECT 1 FROM asset_device_bindings binding
			WHERE binding.tenant_id = d.tenant_id
			  AND binding.device_id = d.id
			  AND binding.status = 'active'
			  AND binding.effective_from <= NOW()
			  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
		)`
		if filter.BindingState == "unbound" {
			exists = "NOT " + exists
		}
		conditions = append(conditions, exists)
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args, true
}

func deviceListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "created_at:desc":
		return "d.created_at DESC", nil
	case "created_at:asc":
		return "d.created_at ASC", nil
	case "name:asc":
		return "d.name ASC", nil
	case "name:desc":
		return "d.name DESC", nil
	case "last_seen_at:desc":
		return "d.updated_at DESC, d.created_at DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func (r *pgDeviceRepository) UpdateStatusByIMEI(ctx context.Context, imei string, status string) error {
	return r.UpdateStatusByDeviceID(ctx, imei, status)
}

func (r *pgDeviceRepository) UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error {
	resolved, err := r.resolveAnyIdentity(ctx, "", deviceID)
	if err != nil {
		return fmt.Errorf("update device status: %w", err)
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO device_state_snapshots (
			device_id, tenant_id, online_status, last_seen_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (device_id)
		DO UPDATE SET
			online_status = EXCLUDED.online_status,
			last_seen_at = CASE
				WHEN EXCLUDED.online_status = 'online' THEN EXCLUDED.last_seen_at
				ELSE device_state_snapshots.last_seen_at
			END,
			updated_at = EXCLUDED.updated_at`,
		resolved.Device.ID, resolved.Device.TenantID, status, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("update device status: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgDeviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE devices
		SET status = 'retired', lifecycle_status = 'retired', updated_at = $1
		WHERE id = $2`, time.Now().UTC(), id)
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
	err := scanner.Scan(
		&d.ID,
		&d.TenantUUID,
		&d.OrgID,
		&d.VendorID,
		&d.ModelID,
		&d.ModelCode,
		&d.DeviceType,
		&d.Name,
		&d.SerialNo,
		&d.ProtocolHint,
		&d.Status,
		&d.LifecycleStatus,
		&d.IMEI,
		&d.Phone,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	d.TenantID = d.TenantUUID.String()
	d.Protocol = d.ProtocolHint
	return &d, nil
}

func deviceSelect() string {
	return `
		SELECT
			d.id,
			d.tenant_id,
			d.org_id,
			d.vendor_id,
			d.model_id,
			COALESCE(m.model_code, ''),
			COALESCE(m.device_type, ''),
			COALESCE(d.name, ''),
			COALESCE(d.serial_no, ''),
			COALESCE(d.protocol_hint, ''),
			d.status,
			d.lifecycle_status,
			COALESCE(imei_identity.raw_value, ''),
			COALESCE(phone_identity.raw_value, ''),
			d.created_at,
			d.updated_at
		FROM devices d
		LEFT JOIN device_models m ON m.id = d.model_id
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id
			  AND identity.device_id = d.id
			  AND identity.identity_type = 'imei'
			  AND identity.status NOT IN ('released', 'blocked')
			ORDER BY identity.verified_at DESC NULLS LAST, identity.created_at DESC
			LIMIT 1
		) imei_identity ON TRUE
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id
			  AND identity.device_id = d.id
			  AND identity.identity_type IN ('phone', 'msisdn', 'terminal_id')
			  AND identity.status NOT IN ('released', 'blocked')
			ORDER BY
				CASE identity.identity_type WHEN 'phone' THEN 0 WHEN 'msisdn' THEN 1 ELSE 2 END,
				identity.verified_at DESC NULLS LAST,
				identity.created_at DESC
			LIMIT 1
		) phone_identity ON TRUE`
}

func (r *pgDeviceRepository) resolveAnyIdentity(ctx context.Context, preferredType string, rawValue string) (*DeviceIdentityResolution, error) {
	identityTypes := []string{preferredType}
	if preferredType == "" {
		identityTypes = []string{"imei", "terminal_id", "phone", "msisdn", "client_id", "vendor_device_id"}
	}
	protocols := []string{"jtt808", "jtt1078", "teltonika_fmb"}
	for _, identityType := range identityTypes {
		if identityType == "" {
			continue
		}
		for _, protocol := range protocols {
			normalized := normalizeDeviceIdentity(identityType, rawValue)
			row := r.db.QueryRowContext(ctx, `
				SELECT tenant_id
				FROM device_identities
				WHERE protocol = $1
				  AND identity_type = $2
				  AND normalized_value = $3
				  AND status NOT IN ('released', 'blocked')
				ORDER BY last_seen_at DESC NULLS LAST, created_at DESC
				LIMIT 1`, protocol, identityType, normalized)
			var tenantID uuid.UUID
			if err := row.Scan(&tenantID); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					continue
				}
				return nil, err
			}
			return r.ResolveIdentity(ctx, tenantID, protocol, identityType, rawValue)
		}
	}
	return nil, ErrNotFound
}

func normalizeDeviceIdentity(identityType string, value string) string {
	normalized := strings.TrimSpace(value)
	switch identityType {
	case "phone", "msisdn":
		if len(normalized) > 1 {
			normalized = strings.TrimLeft(normalized, "0")
			if normalized == "" {
				return "0"
			}
		}
	}
	return normalized
}

func isValidDeviceIdentityType(identityType string) bool {
	switch identityType {
	case "imei", "terminal_id", "phone", "iccid", "msisdn", "client_id", "vendor_device_id":
		return true
	default:
		return false
	}
}

func setDeviceCompatibilityFields(device *Device, identity *DeviceIdentity) {
	if identity == nil {
		return
	}
	switch identity.IdentityType {
	case "imei":
		device.IMEI = identity.RawValue
	case "phone", "msisdn", "terminal_id":
		device.Phone = identity.RawValue
	}
}

func (r *pgDeviceRepository) resolveDeviceTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve device tenant: %w", err)
	}
	return tenant.ID, nil
}

func (r *pgDeviceRepository) upsertIdentity(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, protocol string, identityType string, rawValue string) error {
	rawValue = strings.TrimSpace(rawValue)
	if rawValue == "" {
		return nil
	}
	normalized := normalizeDeviceIdentity(identityType, rawValue)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO device_identities (
			tenant_id,
			device_id,
			protocol,
			identity_type,
			raw_value,
			normalized_value,
			status,
			first_seen_at,
			last_seen_at,
			verified_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, 'verified', NOW(), NOW(), NOW())
		ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
		WHERE tenant_id IS NOT NULL
		DO UPDATE
		SET device_id = EXCLUDED.device_id,
		    raw_value = EXCLUDED.raw_value,
		    status = 'verified',
		    last_seen_at = NOW(),
		    verified_at = COALESCE(device_identities.verified_at, NOW()),
		    updated_at = NOW()`,
		tenantID,
		deviceID,
		protocol,
		identityType,
		rawValue,
		normalized,
	)
	if err != nil {
		return fmt.Errorf("upsert device identity: %w", err)
	}
	return nil
}
