package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

type AssetStateSnapshot struct {
	AssetID            uuid.UUID
	TenantID           uuid.UUID
	LastTelemetryAt    *time.Time
	Lat                *float64
	Lng                *float64
	CoordSystem        string
	DisplayLat         *float64
	DisplayLng         *float64
	DisplayCoordSystem string
	Speed              *float64
	Heading            *float64
	Altitude           *float64
	OnlineStatus       string
	MotionStatus       string
	Ignition           *bool
	FuelLevel          *float64
	BatteryLevel       *float64
	Odometer           *float64
	CurrentDeviceID    *uuid.UUID
	Runtime            RuntimeSummary
	UpdatedAt          time.Time
}

type BoundDeviceSummary struct {
	Binding AssetDeviceBinding
	Device  Device
	Runtime RuntimeSummary
}

type AssetDetail struct {
	Asset        VehicleAsset
	CurrentState *AssetStateSnapshot
	BoundDevices []BoundDeviceSummary
	OpenAlerts   []*AlertListItem
}

type AssetListFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Status         string
	AssetType      string
	OnlineStatus   string
	MotionStatus   string
	HasOpenAlerts  *bool
	Sort           string
	Page           PageRequest
}

type AssetListItem struct {
	VehicleAsset
	OrgName              string
	OnlineStatus         string
	MotionStatus         string
	LastTelemetryAt      *time.Time
	CurrentState         *AssetStateSnapshot
	BoundDeviceCount     int
	OpenAlertCount       int
	HighestAlertSeverity string
}

type AssetRepository interface {
	ListVehicles(ctx context.Context, tenantID uuid.UUID, fleetID *uuid.UUID) ([]*VehicleAsset, error)
	ListVehiclesScoped(ctx context.Context, tenantID uuid.UUID, orgID *uuid.UUID, scope *AccountScope) ([]*VehicleAsset, error)
	ListVehiclesWorkspace(ctx context.Context, tenantID uuid.UUID, filter AssetListFilter, scope *AccountScope) (*PagedResult[AssetListItem], error)
	GetVehicleByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*VehicleAsset, error)
	GetDetail(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*AssetDetail, error)
	GetDetailScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetDetail, error)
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

func (r *pgAssetRepository) ListVehiclesScoped(ctx context.Context, tenantID uuid.UUID, orgID *uuid.UUID, scope *AccountScope) ([]*VehicleAsset, error) {
	if !scope.HasBusinessScope() {
		return []*VehicleAsset{}, nil
	}
	if scope.HasTenantScope {
		return r.ListVehicles(ctx, tenantID, orgID)
	}

	query := vehicleAssetSelect() + `
		WHERE a.tenant_id = $1
		  AND at.code = 'vehicle'
		  AND a.status <> 'archived'`
	args := []any{tenantID}

	scopeConditions := make([]string, 0, 2)
	if len(scope.OrganizationIDs) > 0 {
		scopeConditions = append(scopeConditions, uuidInCondition("a.org_id", scope.OrganizationIDs, &args))
	}
	if len(scope.AssetIDs) > 0 {
		scopeConditions = append(scopeConditions, uuidInCondition("a.id", scope.AssetIDs, &args))
	}
	if len(scopeConditions) == 0 {
		return []*VehicleAsset{}, nil
	}
	query += ` AND (` + strings.Join(scopeConditions, ` OR `) + `)`
	if orgID != nil {
		args = append(args, *orgID)
		query += fmt.Sprintf(` AND a.org_id = $%d`, len(args))
	}
	query += ` ORDER BY a.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list scoped vehicle assets: %w", err)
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

func (r *pgAssetRepository) ListVehiclesWorkspace(ctx context.Context, tenantID uuid.UUID, filter AssetListFilter, scope *AccountScope) (*PagedResult[AssetListItem], error) {
	page := filter.Page.Normalize()
	if scope == nil || !scope.HasBusinessScope() {
		return &PagedResult[AssetListItem]{Items: []AssetListItem{}, Pagination: NewPagination(page, 0)}, nil
	}

	sortExpr, err := assetListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	where, args := buildAssetListWhere(tenantID, filter, scope)
	countQuery := `SELECT COUNT(*) ` + assetWorkspaceFrom() + where
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace vehicle assets: %w", err)
	}

	args = append(args, page.PageSize, page.Offset())
	query := assetWorkspaceSelect() + assetWorkspaceFrom() + where + ` ORDER BY ` + sortExpr + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace vehicle assets: %w", err)
	}
	defer rows.Close()

	items := []AssetListItem{}
	for rows.Next() {
		item, err := scanAssetListItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[AssetListItem]{Items: items, Pagination: NewPagination(page, total)}, nil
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

func (r *pgAssetRepository) GetDetail(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*AssetDetail, error) {
	asset, err := r.GetVehicleByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	return r.getDetailForAsset(ctx, tenantID, asset)
}

func (r *pgAssetRepository) getDetailForAsset(ctx context.Context, tenantID uuid.UUID, asset *VehicleAsset) (*AssetDetail, error) {
	detail := &AssetDetail{Asset: *asset, BoundDevices: []BoundDeviceSummary{}, OpenAlerts: []*AlertListItem{}}

	state, err := r.getAssetState(ctx, tenantID, asset.ID)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
	} else {
		detail.CurrentState = state
	}

	boundDevices, err := r.listBoundDevices(ctx, tenantID, asset.ID)
	if err != nil {
		return nil, err
	}
	detail.BoundDevices = boundDevices

	openAlerts, err := r.listAssetOpenAlerts(ctx, tenantID, asset.ID)
	if err != nil {
		return nil, err
	}
	detail.OpenAlerts = openAlerts

	return detail, nil
}

func (r *pgAssetRepository) GetDetailScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetDetail, error) {
	asset, err := r.GetVehicleByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if !scope.CanSeeAsset(&asset.ID, asset.OrgID) {
		return nil, ErrNotFound
	}
	return r.getDetailForAsset(ctx, tenantID, asset)
}

func (r *pgAssetRepository) CreateVehicle(ctx context.Context, vehicle *VehicleAsset) error {
	if vehicle.ID == uuid.Nil {
		vehicle.ID = uuid.New()
	}
	if vehicle.Code == "" {
		vehicle.Code = generatedResourceCode("VEH", vehicle.ID)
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

func uuidInCondition(column string, ids []uuid.UUID, args *[]any) string {
	placeholders := make([]string, 0, len(ids))
	for _, id := range ids {
		*args = append(*args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(*args)))
	}
	if len(placeholders) == 0 {
		return "FALSE"
	}
	return fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", "))
}

func assetWorkspaceSelect() string {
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
			a.updated_at,
			COALESCE(org.name, ''),
			COALESCE(s.online_status, 'unknown'),
			COALESCE(s.motion_status, 'unknown'),
			s.last_telemetry_at,
			ST_Y(s.last_position),
			ST_X(s.last_position),
			COALESCE(s.coord_system, ''),
			ST_Y(s.display_position),
			ST_X(s.display_position),
			COALESCE(s.display_coord_system, ''),
			s.speed,
			s.heading,
			s.altitude,
			s.ignition,
			s.fuel_level,
			s.battery_level,
			s.odometer,
			COALESCE(s.updated_at, a.updated_at),
			COALESCE(bound.bound_device_count, 0),
			COALESCE(open_alerts.open_alert_count, 0),
			COALESCE(open_alerts.highest_alert_severity, '')`
}

func assetWorkspaceFrom() string {
	return `
		FROM assets a
		JOIN asset_types at ON at.id = a.asset_type_id
		LEFT JOIN organizations org ON org.id = a.org_id AND org.tenant_id = a.tenant_id
		LEFT JOIN vehicle_profiles vp ON vp.asset_id = a.id
		LEFT JOIN asset_state_snapshots s ON s.asset_id = a.id AND s.tenant_id = a.tenant_id
		LEFT JOIN (
			SELECT tenant_id, asset_id, COUNT(*) AS bound_device_count
			FROM asset_device_bindings
			WHERE status = 'active' AND effective_to IS NULL
			GROUP BY tenant_id, asset_id
		) bound ON bound.tenant_id = a.tenant_id AND bound.asset_id = a.id
		LEFT JOIN (
			SELECT
				tenant_id,
				asset_id,
				COUNT(*) AS open_alert_count,
				CASE MAX(
					CASE severity
						WHEN 'critical' THEN 3
						WHEN 'warning' THEN 2
						WHEN 'info' THEN 1
						ELSE 1
					END
				)
					WHEN 3 THEN 'critical'
					WHEN 2 THEN 'warning'
					WHEN 1 THEN 'info'
					ELSE ''
				END AS highest_alert_severity
			FROM alerts
			WHERE status <> 'closed'
			GROUP BY tenant_id, asset_id
		) open_alerts ON open_alerts.tenant_id = a.tenant_id AND open_alerts.asset_id = a.id`
}

func buildAssetListWhere(tenantID uuid.UUID, filter AssetListFilter, scope *AccountScope) (string, []any) {
	args := []any{tenantID}
	where := `
		WHERE a.tenant_id = $1
		  AND at.code = 'vehicle'`

	scopeConditions := make([]string, 0, 2)
	if scope != nil && !scope.HasTenantScope {
		if len(scope.OrganizationIDs) > 0 {
			scopeConditions = append(scopeConditions, uuidInCondition("a.org_id", scope.OrganizationIDs, &args))
		}
		if len(scope.AssetIDs) > 0 {
			scopeConditions = append(scopeConditions, uuidInCondition("a.id", scope.AssetIDs, &args))
		}
		if len(scopeConditions) == 0 {
			where += ` AND FALSE`
		} else {
			where += ` AND (` + strings.Join(scopeConditions, ` OR `) + `)`
		}
	}

	if filter.OrganizationID != nil {
		args = append(args, *filter.OrganizationID)
		where += fmt.Sprintf(` AND EXISTS (
			SELECT 1
			FROM organizations selected_org
			JOIN organizations asset_org
			  ON asset_org.tenant_id = selected_org.tenant_id
			 AND (asset_org.path = selected_org.path OR asset_org.path LIKE selected_org.path || '/%%')
			WHERE selected_org.tenant_id = a.tenant_id
			  AND selected_org.id = $%d
			  AND asset_org.id = a.org_id
		)`, len(args))
	}
	if filter.Keyword != "" {
		args = append(args, "%"+filter.Keyword+"%")
		where += fmt.Sprintf(` AND (a.name ILIKE $%d OR a.code ILIKE $%d OR vp.plate_no ILIKE $%d)`, len(args), len(args), len(args))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(` AND a.status = $%d`, len(args))
	} else {
		where += ` AND a.status <> 'archived'`
	}
	if filter.OnlineStatus != "" {
		args = append(args, filter.OnlineStatus)
		where += fmt.Sprintf(` AND COALESCE(s.online_status, 'unknown') = $%d`, len(args))
	}
	if filter.MotionStatus != "" {
		args = append(args, filter.MotionStatus)
		where += fmt.Sprintf(` AND COALESCE(s.motion_status, 'unknown') = $%d`, len(args))
	}
	if filter.HasOpenAlerts != nil {
		if *filter.HasOpenAlerts {
			where += ` AND COALESCE(open_alerts.open_alert_count, 0) > 0`
		} else {
			where += ` AND COALESCE(open_alerts.open_alert_count, 0) = 0`
		}
	}
	return where, args
}

func assetListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "last_seen_at:desc":
		return "s.last_telemetry_at DESC NULLS LAST, a.created_at DESC", nil
	case "last_seen_at:asc":
		return "s.last_telemetry_at ASC NULLS LAST, a.created_at ASC", nil
	case "created_at:desc":
		return "a.created_at DESC", nil
	case "created_at:asc":
		return "a.created_at ASC", nil
	case "name:asc":
		return "a.name ASC", nil
	case "name:desc":
		return "a.name DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func scanAssetListItem(scanner interface {
	Scan(dest ...any) error
}) (AssetListItem, error) {
	var item AssetListItem
	var state AssetStateSnapshot
	if err := scanner.Scan(
		&item.ID,
		&item.TenantID,
		&item.OrgID,
		&item.Code,
		&item.Name,
		&item.Status,
		&item.LifecycleStatus,
		&item.PlateNo,
		&item.VIN,
		&item.Brand,
		&item.Model,
		&item.Color,
		&item.CurrentDeviceID,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.OrgName,
		&item.OnlineStatus,
		&item.MotionStatus,
		&item.LastTelemetryAt,
		&state.Lat,
		&state.Lng,
		&state.CoordSystem,
		&state.DisplayLat,
		&state.DisplayLng,
		&state.DisplayCoordSystem,
		&state.Speed,
		&state.Heading,
		&state.Altitude,
		&state.Ignition,
		&state.FuelLevel,
		&state.BatteryLevel,
		&state.Odometer,
		&state.UpdatedAt,
		&item.BoundDeviceCount,
		&item.OpenAlertCount,
		&item.HighestAlertSeverity,
	); err != nil {
		return AssetListItem{}, err
	}
	if item.LastTelemetryAt != nil {
		state.AssetID = item.ID
		state.TenantID = item.TenantID
		state.LastTelemetryAt = item.LastTelemetryAt
		state.CurrentDeviceID = item.CurrentDeviceID
		state.OnlineStatus = item.OnlineStatus
		state.MotionStatus = item.MotionStatus
		state.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
			LatestTelemetryAt: state.LastTelemetryAt,
			RequiresPosition:  true,
			HasPosition:       state.Lat != nil && state.Lng != nil,
			SourceDeviceID:    state.CurrentDeviceID,
		})
		item.CurrentState = &state
	}
	return item, nil
}

func (r *pgAssetRepository) getAssetState(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) (*AssetStateSnapshot, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT
			asset_id,
			tenant_id,
			last_telemetry_at,
			ST_Y(last_position),
			ST_X(last_position),
			COALESCE(coord_system, ''),
			ST_Y(display_position),
			ST_X(display_position),
			COALESCE(display_coord_system, ''),
			speed,
			heading,
			altitude,
			online_status,
			motion_status,
			ignition,
			fuel_level,
			battery_level,
			odometer,
			current_device_id,
			updated_at
		FROM asset_state_snapshots
		WHERE tenant_id = $1 AND asset_id = $2`, tenantID, assetID)
	var state AssetStateSnapshot
	if err := row.Scan(
		&state.AssetID,
		&state.TenantID,
		&state.LastTelemetryAt,
		&state.Lat,
		&state.Lng,
		&state.CoordSystem,
		&state.DisplayLat,
		&state.DisplayLng,
		&state.DisplayCoordSystem,
		&state.Speed,
		&state.Heading,
		&state.Altitude,
		&state.OnlineStatus,
		&state.MotionStatus,
		&state.Ignition,
		&state.FuelLevel,
		&state.BatteryLevel,
		&state.Odometer,
		&state.CurrentDeviceID,
		&state.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get asset state: %w", err)
	}
	state.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: state.LastTelemetryAt,
		RequiresPosition:  true,
		HasPosition:       state.Lat != nil && state.Lng != nil,
		SourceDeviceID:    state.CurrentDeviceID,
	})
	return &state, nil
}

func (r *pgAssetRepository) listAssetOpenAlerts(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) ([]*AlertListItem, error) {
	rows, err := r.db.QueryContext(ctx, alertListSelect()+`
		WHERE alert.tenant_id = $1
		  AND alert.asset_id = $2
		  AND alert.status <> 'closed'
		ORDER BY alert.last_seen_at DESC, alert.triggered_at DESC
		LIMIT 5`, tenantID, assetID)
	if err != nil {
		return nil, fmt.Errorf("list asset open alerts: %w", err)
	}
	defer rows.Close()

	items := []*AlertListItem{}
	for rows.Next() {
		item, err := scanAlertListItemRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *pgAssetRepository) listBoundDevices(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) ([]BoundDeviceSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			binding.id,
			binding.tenant_id,
			binding.asset_id,
			binding.device_id,
			binding.binding_role,
			binding.status,
			binding.effective_from,
			binding.effective_to,
			binding.installed_at,
			binding.removed_at,
			COALESCE(binding.notes, ''),
			binding.created_at,
			binding.updated_at,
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
			COALESCE(imei_identity.raw_value, ''),
			COALESCE(phone_identity.raw_value, ''),
			device.created_at,
			device.updated_at,
			latest_observation.ts,
			latest_observation.received_at
		FROM asset_device_bindings binding
		JOIN devices device ON device.id = binding.device_id AND device.tenant_id = binding.tenant_id
		LEFT JOIN device_models model ON model.id = device.model_id
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.device_id = device.id
			  AND identity.tenant_id = device.tenant_id
			  AND identity.identity_type = 'imei'
			  AND identity.status NOT IN ('released', 'blocked')
			ORDER BY identity.verified_at DESC NULLS LAST, identity.created_at DESC
			LIMIT 1
		) imei_identity ON TRUE
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.device_id = device.id
			  AND identity.tenant_id = device.tenant_id
			  AND identity.identity_type IN ('phone', 'msisdn', 'terminal_id')
			  AND identity.status NOT IN ('released', 'blocked')
			ORDER BY
				CASE identity.identity_type WHEN 'phone' THEN 0 WHEN 'msisdn' THEN 1 ELSE 2 END,
				identity.verified_at DESC NULLS LAST,
				identity.created_at DESC
			LIMIT 1
		) phone_identity ON TRUE
		LEFT JOIN LATERAL (
			SELECT observation.ts, observation.received_at
			FROM telemetry_observations observation
			WHERE observation.device_id = device.id
			  AND observation.tenant_id = device.tenant_id
			ORDER BY observation.ts DESC, observation.received_at DESC
			LIMIT 1
		) latest_observation ON TRUE
		WHERE binding.tenant_id = $1
		  AND binding.asset_id = $2
		  AND binding.status = 'active'
		  AND binding.effective_to IS NULL
		ORDER BY binding.effective_from DESC`, tenantID, assetID)
	if err != nil {
		return nil, fmt.Errorf("list bound devices: %w", err)
	}
	defer rows.Close()

	out := []BoundDeviceSummary{}
	for rows.Next() {
		var summary BoundDeviceSummary
		var latestTelemetryAt *time.Time
		var lastReceivedAt *time.Time
		if err := rows.Scan(
			&summary.Binding.ID,
			&summary.Binding.TenantID,
			&summary.Binding.AssetID,
			&summary.Binding.DeviceID,
			&summary.Binding.BindingRole,
			&summary.Binding.Status,
			&summary.Binding.EffectiveFrom,
			&summary.Binding.EffectiveTo,
			&summary.Binding.InstalledAt,
			&summary.Binding.RemovedAt,
			&summary.Binding.Notes,
			&summary.Binding.CreatedAt,
			&summary.Binding.UpdatedAt,
			&summary.Device.ID,
			&summary.Device.TenantUUID,
			&summary.Device.OrgID,
			&summary.Device.VendorID,
			&summary.Device.ModelID,
			&summary.Device.ModelCode,
			&summary.Device.DeviceType,
			&summary.Device.Name,
			&summary.Device.SerialNo,
			&summary.Device.ProtocolHint,
			&summary.Device.Status,
			&summary.Device.LifecycleStatus,
			&summary.Device.IMEI,
			&summary.Device.Phone,
			&summary.Device.CreatedAt,
			&summary.Device.UpdatedAt,
			&latestTelemetryAt,
			&lastReceivedAt,
		); err != nil {
			return nil, err
		}
		summary.Device.TenantID = summary.Device.TenantUUID.String()
		summary.Device.Protocol = summary.Device.ProtocolHint
		sourceDeviceID := summary.Device.ID
		summary.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
			LatestTelemetryAt: latestTelemetryAt,
			LastReceivedAt:    lastReceivedAt,
			RequiresPosition:  false,
			HasPosition:       true,
			SourceDeviceID:    &sourceDeviceID,
			SourceDeviceName:  summary.Device.Name,
		})
		out = append(out, summary)
	}
	return out, rows.Err()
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
		    status = COALESCE(NULLIF($3, ''), status),
		    lifecycle_status = COALESCE(NULLIF($4, ''), lifecycle_status),
		    updated_at = $5
		WHERE id = $6
		  AND tenant_id = $7`,
		vehicle.OrgID,
		vehicle.Name,
		vehicle.Status,
		vehicle.LifecycleStatus,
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
