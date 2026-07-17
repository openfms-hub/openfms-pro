package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UnknownDevice struct {
	ID                  uuid.UUID
	TenantHint          *uuid.UUID
	TenantHintSlug      string
	Protocol            string
	IdentityType        string
	RawValue            string
	NormalizedValue     string
	FirstSeenAt         time.Time
	LastSeenAt          time.Time
	SeenCount           int64
	Status              string
	ClaimedDeviceID     *uuid.UUID
	ClaimedIdentityID   *uuid.UUID
	ClaimedBy           *uuid.UUID
	ClaimedAt           *time.Time
	LatestObservationID *uuid.UUID
	LatestObservationAt *time.Time
	LatestGatewayID     string
	LatestRemoteAddr    string
	Metadata            map[string]any
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type UnknownDeviceSeen struct {
	TenantHint      *uuid.UUID
	Protocol        string
	IdentityType    string
	RawValue        string
	NormalizedValue string
	ReceivedAt      time.Time
	RemoteAddr      string
	GatewayID       string
	SamplePayload   map[string]any
	RawMessageID    *uuid.UUID
	Metadata        map[string]any
}

type UnknownDeviceObservation struct {
	ID            uuid.UUID
	ReceivedAt    time.Time
	RemoteAddr    string
	GatewayID     string
	SamplePayload map[string]any
	Metadata      map[string]any
}

type UnknownDeviceDetail struct {
	UnknownDevice *UnknownDevice
	Observations  []*UnknownDeviceObservation
}

type UnknownDeviceClaimNewDevice struct {
	UnknownDeviceID uuid.UUID
	TenantID        uuid.UUID
	ActorID         uuid.UUID
	DeviceName      string
	ModelID         *uuid.UUID
	ModelCode       string
	SerialNo        string
	ProtocolHint    string
	Status          string
	LifecycleStatus string
	IdentityStatus  string
	AssetID         *uuid.UUID
	BindingRole     string
}

type UnknownDeviceClaimExistingDevice struct {
	UnknownDeviceID uuid.UUID
	TenantID        uuid.UUID
	ActorID         uuid.UUID
	DeviceID        uuid.UUID
	IdentityStatus  string
}

type UnknownDeviceClaimResult struct {
	UnknownDevice *UnknownDevice
	DeviceID      uuid.UUID
	IdentityID    uuid.UUID
}

type UnknownDeviceRepository interface {
	UpsertSeen(ctx context.Context, seen UnknownDeviceSeen) (*UnknownDevice, error)
	List(ctx context.Context, tenantHint *uuid.UUID, status *string) ([]*UnknownDevice, error)
	ListUnknownDevicesWorkspace(ctx context.Context, tenantID uuid.UUID, filter UnknownDeviceListFilter) (*PagedResult[*UnknownDevice], error)
	GetByID(ctx context.Context, id uuid.UUID) (*UnknownDevice, error)
	GetDetail(ctx context.Context, id uuid.UUID, observationLimit int) (*UnknownDeviceDetail, error)
	Ignore(ctx context.Context, id uuid.UUID) error
	Block(ctx context.Context, id uuid.UUID) error
	Claim(ctx context.Context, id uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, actorID uuid.UUID) error
	ClaimNewDevice(ctx context.Context, input UnknownDeviceClaimNewDevice) (*UnknownDeviceClaimResult, error)
	ClaimExistingDevice(ctx context.Context, input UnknownDeviceClaimExistingDevice) (*UnknownDeviceClaimResult, error)
}

type UnknownDeviceListFilter struct {
	Status   string
	Protocol string
	Keyword  string
	Sort     string
	Page     PageRequest
}

type pgUnknownDeviceRepository struct {
	db *sql.DB
}

func NewUnknownDeviceRepository(db *sql.DB) UnknownDeviceRepository {
	return &pgUnknownDeviceRepository{db: db}
}

func (r *pgUnknownDeviceRepository) UpsertSeen(ctx context.Context, seen UnknownDeviceSeen) (*UnknownDevice, error) {
	if seen.Protocol == "" {
		return nil, errors.New("unknown device protocol is required")
	}
	if seen.IdentityType == "" {
		seen.IdentityType = "unknown"
	}
	if seen.RawValue == "" {
		return nil, errors.New("unknown device raw value is required")
	}
	if seen.NormalizedValue == "" {
		seen.NormalizedValue = normalizeDeviceIdentity(seen.IdentityType, seen.RawValue)
	}
	if seen.ReceivedAt.IsZero() {
		seen.ReceivedAt = time.Now().UTC()
	}
	samplePayload, err := json.Marshal(mapOrEmpty(seen.SamplePayload))
	if err != nil {
		return nil, fmt.Errorf("marshal unknown device sample payload: %w", err)
	}
	metadata, err := json.Marshal(mapOrEmpty(seen.Metadata))
	if err != nil {
		return nil, fmt.Errorf("marshal unknown device metadata: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin unknown device upsert: %w", err)
	}
	defer tx.Rollback()

	var id uuid.UUID
	if seen.TenantHint != nil {
		err = tx.QueryRowContext(ctx, `
			INSERT INTO unknown_devices (
				tenant_hint, protocol, identity_type, raw_value, normalized_value,
				first_seen_at, last_seen_at, seen_count, metadata
			)
			VALUES ($1, $2, $3, $4, $5, $6, $6, 1, $7::jsonb)
			ON CONFLICT (tenant_hint, protocol, identity_type, normalized_value)
			WHERE tenant_hint IS NOT NULL
			DO UPDATE
			SET raw_value = EXCLUDED.raw_value,
			    last_seen_at = GREATEST(unknown_devices.last_seen_at, EXCLUDED.last_seen_at),
			    seen_count = unknown_devices.seen_count + 1,
			    metadata = unknown_devices.metadata || EXCLUDED.metadata,
			    updated_at = NOW()
			RETURNING id`,
			seen.TenantHint, seen.Protocol, seen.IdentityType, seen.RawValue,
			seen.NormalizedValue, seen.ReceivedAt, string(metadata),
		).Scan(&id)
	} else {
		err = tx.QueryRowContext(ctx, `
			INSERT INTO unknown_devices (
				tenant_hint, protocol, identity_type, raw_value, normalized_value,
				first_seen_at, last_seen_at, seen_count, metadata
			)
			VALUES (NULL, $1, $2, $3, $4, $5, $5, 1, $6::jsonb)
			ON CONFLICT (protocol, identity_type, normalized_value)
			WHERE tenant_hint IS NULL
			DO UPDATE
			SET raw_value = EXCLUDED.raw_value,
			    last_seen_at = GREATEST(unknown_devices.last_seen_at, EXCLUDED.last_seen_at),
			    seen_count = unknown_devices.seen_count + 1,
			    metadata = unknown_devices.metadata || EXCLUDED.metadata,
			    updated_at = NOW()
			RETURNING id`,
			seen.Protocol, seen.IdentityType, seen.RawValue, seen.NormalizedValue,
			seen.ReceivedAt, string(metadata),
		).Scan(&id)
	}
	if err != nil {
		return nil, fmt.Errorf("upsert unknown device: %w", err)
	}

	var remoteAddr any
	if seen.RemoteAddr != "" {
		if ip := net.ParseIP(seen.RemoteAddr); ip != nil {
			remoteAddr = seen.RemoteAddr
		}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO unknown_device_observations (
			unknown_device_id, received_at, remote_addr, gateway_id,
			sample_payload, raw_message_id, metadata
		)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5::jsonb, $6, $7::jsonb)`,
		id, seen.ReceivedAt, remoteAddr, seen.GatewayID, string(samplePayload), seen.RawMessageID, string(metadata),
	)
	if err != nil {
		return nil, fmt.Errorf("insert unknown device observation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit unknown device upsert: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *pgUnknownDeviceRepository) List(ctx context.Context, tenantHint *uuid.UUID, status *string) ([]*UnknownDevice, error) {
	query := unknownDeviceSelect() + ` WHERE TRUE`
	args := []any{}
	argIdx := 1
	if tenantHint != nil {
		query += fmt.Sprintf(" AND unknown_device.tenant_hint = $%d", argIdx)
		args = append(args, *tenantHint)
		argIdx++
	}
	if status != nil && *status != "" {
		query += fmt.Sprintf(" AND unknown_device.status = $%d", argIdx)
		args = append(args, *status)
		argIdx++
	}
	query += " ORDER BY unknown_device.last_seen_at DESC, unknown_device.created_at DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list unknown devices: %w", err)
	}
	defer rows.Close()

	var devices []*UnknownDevice
	for rows.Next() {
		device, err := scanUnknownDeviceRow(rows)
		if err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

func (r *pgUnknownDeviceRepository) ListUnknownDevicesWorkspace(ctx context.Context, tenantID uuid.UUID, filter UnknownDeviceListFilter) (*PagedResult[*UnknownDevice], error) {
	page := filter.Page.Normalize()
	where, args := buildUnknownDeviceListWhere(tenantID, filter)
	sortExpr, err := unknownDeviceListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM unknown_devices unknown_device `+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace unknown devices: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	rows, err := r.db.QueryContext(ctx, unknownDeviceSelect()+where+` ORDER BY `+sortExpr+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace unknown devices: %w", err)
	}
	defer rows.Close()

	items := []*UnknownDevice{}
	for rows.Next() {
		device, err := scanUnknownDeviceRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, device)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*UnknownDevice]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgUnknownDeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*UnknownDevice, error) {
	row := r.db.QueryRowContext(ctx, unknownDeviceSelect()+` WHERE unknown_device.id = $1`, id)
	return scanUnknownDeviceRow(row)
}

func buildUnknownDeviceListWhere(tenantID uuid.UUID, filter UnknownDeviceListFilter) (string, []any) {
	args := []any{tenantID}
	conditions := []string{`unknown_device.tenant_hint = $1`}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf(`unknown_device.status = $%d`, len(args)))
	}
	if filter.Protocol != "" {
		args = append(args, filter.Protocol)
		conditions = append(conditions, fmt.Sprintf(`unknown_device.protocol = $%d`, len(args)))
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		conditions = append(conditions, fmt.Sprintf(`(
			LOWER(unknown_device.raw_value) LIKE $%d OR
			LOWER(unknown_device.normalized_value) LIKE $%d
		)`, len(args), len(args)))
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args
}

func unknownDeviceListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "last_seen_at:desc":
		return "unknown_device.last_seen_at DESC, unknown_device.created_at DESC", nil
	case "first_seen_at:desc":
		return "unknown_device.first_seen_at DESC", nil
	case "seen_count:desc", "observation_count:desc":
		return "unknown_device.seen_count DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func (r *pgUnknownDeviceRepository) GetDetail(ctx context.Context, id uuid.UUID, observationLimit int) (*UnknownDeviceDetail, error) {
	if observationLimit <= 0 {
		observationLimit = 10
	}
	device, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id,
		       received_at,
		       COALESCE(remote_addr::TEXT, ''),
		       COALESCE(gateway_id, ''),
		       sample_payload,
		       metadata
		FROM unknown_device_observations
		WHERE unknown_device_id = $1
		ORDER BY received_at DESC, created_at DESC
		LIMIT $2`, id, observationLimit)
	if err != nil {
		return nil, fmt.Errorf("list unknown device observations: %w", err)
	}
	defer rows.Close()

	observations := []*UnknownDeviceObservation{}
	for rows.Next() {
		observation, err := scanUnknownDeviceObservationRow(rows)
		if err != nil {
			return nil, err
		}
		observations = append(observations, observation)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &UnknownDeviceDetail{UnknownDevice: device, Observations: observations}, nil
}

func (r *pgUnknownDeviceRepository) Ignore(ctx context.Context, id uuid.UUID) error {
	return r.updateStatus(ctx, id, "ignored")
}

func (r *pgUnknownDeviceRepository) Block(ctx context.Context, id uuid.UUID) error {
	return r.updateStatus(ctx, id, "blocked")
}

func (r *pgUnknownDeviceRepository) Claim(ctx context.Context, id uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, actorID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE unknown_devices unknown_device
		SET status = 'claimed',
		    claimed_device_id = $1,
		    claimed_identity_id = $2,
		    claimed_by = $3,
		    claimed_at = NOW(),
		    updated_at = NOW()
		FROM devices device
		JOIN device_identities identity
		  ON identity.id = $2
		 AND identity.device_id = device.id
		 AND identity.tenant_id = device.tenant_id
		JOIN accounts actor
		  ON actor.id = $3
		 AND actor.tenant_id = device.tenant_id
		WHERE unknown_device.id = $4
		  AND unknown_device.tenant_hint = device.tenant_id
		  AND device.id = $1`,
		deviceID, identityID, actorID, id,
	)
	if err != nil {
		return fmt.Errorf("claim unknown device: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgUnknownDeviceRepository) ClaimNewDevice(ctx context.Context, input UnknownDeviceClaimNewDevice) (*UnknownDeviceClaimResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin unknown device claim new device: %w", err)
	}
	defer tx.Rollback()

	unknown, err := loadUnknownDeviceForClaim(ctx, tx, input.UnknownDeviceID, input.TenantID)
	if err != nil {
		return nil, err
	}
	if err := verifyUnknownDeviceActor(ctx, tx, input.TenantID, input.ActorID); err != nil {
		return nil, err
	}

	deviceID := uuid.New()
	status := input.Status
	if status == "" {
		status = "active"
	}
	lifecycleStatus := input.LifecycleStatus
	if lifecycleStatus == "" {
		lifecycleStatus = "installed"
	}
	protocolHint := strings.TrimSpace(input.ProtocolHint)
	if protocolHint == "" {
		protocolHint = unknown.Protocol
	}
	deviceName := input.DeviceName
	if strings.TrimSpace(deviceName) == "" {
		deviceName = unknown.NormalizedValue
	}
	modelID := input.ModelID
	if modelID == nil && strings.TrimSpace(input.ModelCode) != "" {
		var resolvedModelID uuid.UUID
		if err := tx.QueryRowContext(ctx, `SELECT id FROM device_models WHERE model_code = $1`, strings.TrimSpace(input.ModelCode)).Scan(&resolvedModelID); err == nil {
			modelID = &resolvedModelID
		}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO devices (id, tenant_id, model_id, name, serial_no, protocol_hint, status, lifecycle_status)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6, $7, $8)`,
		deviceID, input.TenantID, modelID, strings.TrimSpace(deviceName), strings.TrimSpace(input.SerialNo), protocolHint, status, lifecycleStatus,
	)
	if err != nil {
		return nil, fmt.Errorf("insert claimed device: %w", err)
	}

	identityID, err := insertClaimedDeviceIdentity(ctx, tx, input.TenantID, deviceID, unknown, input.IdentityStatus)
	if err != nil {
		return nil, err
	}
	if input.AssetID != nil {
		if err := verifyClaimedAsset(ctx, tx, input.TenantID, *input.AssetID); err != nil {
			return nil, err
		}
		bindingRole := strings.TrimSpace(input.BindingRole)
		if bindingRole == "" {
			bindingRole = "auxiliary_tracker"
		}
		if !isValidAssetDeviceBindingRole(bindingRole) {
			return nil, ErrInvalidArgument
		}
		if bindingRole == "primary_tracker" {
			if _, err := tx.ExecContext(ctx, `
				UPDATE asset_device_bindings
				SET status = 'ended',
				    effective_to = NOW(),
				    removed_at = NOW(),
				    updated_at = NOW()
				WHERE tenant_id = $1
				  AND asset_id = $2
				  AND binding_role = 'primary_tracker'
				  AND status = 'active'
				  AND effective_to IS NULL`,
				input.TenantID, *input.AssetID,
			); err != nil {
				return nil, fmt.Errorf("end existing primary asset binding: %w", err)
			}
		}
		bindingID := uuid.New()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO asset_device_bindings (
				id, tenant_id, asset_id, device_id, binding_role, status, effective_from, installed_at, installed_by, notes
			)
			VALUES ($1, $2, $3, $4, $5, 'active', NOW(), NOW(), $6, 'Created from unknown-device guided claim')`,
			bindingID, input.TenantID, *input.AssetID, deviceID, bindingRole, input.ActorID,
		)
		if err != nil {
			return nil, fmt.Errorf("bind claimed device to asset: %w", err)
		}
		_ = writeAudit(ctx, tx, input.TenantID, input.ActorID, "asset_device_binding.created", "asset_device_binding", bindingID, nil, map[string]any{
			"asset_id": *input.AssetID, "device_id": deviceID, "binding_role": bindingRole, "status": "active",
		}, map[string]any{"source": "unknown_device_claim"})
	}
	if err := updateUnknownDeviceClaim(ctx, tx, input.UnknownDeviceID, deviceID, identityID, input.ActorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit unknown device claim new device: %w", err)
	}
	claimed, err := r.GetByID(ctx, input.UnknownDeviceID)
	if err != nil {
		return nil, err
	}
	return &UnknownDeviceClaimResult{UnknownDevice: claimed, DeviceID: deviceID, IdentityID: identityID}, nil
}

func isValidAssetDeviceBindingRole(role string) bool {
	switch role {
	case "primary_tracker", "video_device", "fuel_sensor", "temperature_sensor", "driver_terminal", "auxiliary_tracker":
		return true
	default:
		return false
	}
}

func (r *pgUnknownDeviceRepository) ClaimExistingDevice(ctx context.Context, input UnknownDeviceClaimExistingDevice) (*UnknownDeviceClaimResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin unknown device claim existing device: %w", err)
	}
	defer tx.Rollback()

	unknown, err := loadUnknownDeviceForClaim(ctx, tx, input.UnknownDeviceID, input.TenantID)
	if err != nil {
		return nil, err
	}
	if err := verifyUnknownDeviceActor(ctx, tx, input.TenantID, input.ActorID); err != nil {
		return nil, err
	}
	if err := verifyClaimedDevice(ctx, tx, input.TenantID, input.DeviceID); err != nil {
		return nil, err
	}
	identityID, err := insertClaimedDeviceIdentity(ctx, tx, input.TenantID, input.DeviceID, unknown, input.IdentityStatus)
	if err != nil {
		return nil, err
	}
	if err := updateUnknownDeviceClaim(ctx, tx, input.UnknownDeviceID, input.DeviceID, identityID, input.ActorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit unknown device claim existing device: %w", err)
	}
	claimed, err := r.GetByID(ctx, input.UnknownDeviceID)
	if err != nil {
		return nil, err
	}
	return &UnknownDeviceClaimResult{UnknownDevice: claimed, DeviceID: input.DeviceID, IdentityID: identityID}, nil
}

func (r *pgUnknownDeviceRepository) updateStatus(ctx context.Context, id uuid.UUID, status string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE unknown_devices
		SET status = $1,
		    updated_at = NOW()
		WHERE id = $2`,
		status, id,
	)
	if err != nil {
		return fmt.Errorf("update unknown device status: %w", err)
	}
	return checkRowsAffected(res)
}

func loadUnknownDeviceForClaim(ctx context.Context, tx *sql.Tx, unknownDeviceID uuid.UUID, tenantID uuid.UUID) (*UnknownDevice, error) {
	row := tx.QueryRowContext(ctx, unknownDeviceSelect()+`
		WHERE unknown_device.id = $1
		  AND unknown_device.tenant_hint = $2
		FOR UPDATE OF unknown_device`, unknownDeviceID, tenantID)
	unknown, err := scanUnknownDeviceRow(row)
	if err != nil {
		return nil, err
	}
	return unknown, nil
}

func verifyUnknownDeviceActor(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID, actorID uuid.UUID) error {
	var exists bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM accounts
			WHERE id = $1
			  AND tenant_id = $2
			  AND status = 'active'
		)`, actorID, tenantID,
	).Scan(&exists)
	if err != nil {
		return fmt.Errorf("verify unknown device claim actor: %w", err)
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

func verifyClaimedDevice(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID, deviceID uuid.UUID) error {
	var exists bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM devices
			WHERE id = $1
			  AND tenant_id = $2
		)`, deviceID, tenantID,
	).Scan(&exists)
	if err != nil {
		return fmt.Errorf("verify claimed device: %w", err)
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

func verifyClaimedAsset(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID, assetID uuid.UUID) error {
	var exists bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM assets
			WHERE id = $1
			  AND tenant_id = $2
			  AND status <> 'archived'
		)`, assetID, tenantID,
	).Scan(&exists)
	if err != nil {
		return fmt.Errorf("verify claimed asset: %w", err)
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

func insertClaimedDeviceIdentity(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID, deviceID uuid.UUID, unknown *UnknownDevice, status string) (uuid.UUID, error) {
	if unknown.IdentityType == "unknown" {
		return uuid.Nil, errors.New("unknown identity type cannot be claimed as device identity")
	}
	if status == "" {
		status = "verified"
	}
	rawValue := strings.TrimSpace(unknown.RawValue)
	normalizedValue := unknown.NormalizedValue
	if normalizedValue == "" {
		normalizedValue = normalizeDeviceIdentity(unknown.IdentityType, rawValue)
	}
	var identityID uuid.UUID
	err := tx.QueryRowContext(ctx, `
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
		VALUES ($1, $2, $3, $4, $5, $6, $7::varchar, $8, $9, CASE WHEN $7::varchar = 'verified' THEN NOW() ELSE NULL END)
		ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
		WHERE tenant_id IS NOT NULL
		DO UPDATE
		SET device_id = EXCLUDED.device_id,
		    raw_value = EXCLUDED.raw_value,
		    status = EXCLUDED.status,
		    first_seen_at = COALESCE(device_identities.first_seen_at, EXCLUDED.first_seen_at),
		    last_seen_at = GREATEST(COALESCE(device_identities.last_seen_at, EXCLUDED.last_seen_at), EXCLUDED.last_seen_at),
		    verified_at = CASE
		        WHEN EXCLUDED.status = 'verified' THEN COALESCE(device_identities.verified_at, NOW())
		        ELSE device_identities.verified_at
		    END,
		    updated_at = NOW()
		RETURNING id`,
		tenantID,
		deviceID,
		unknown.Protocol,
		unknown.IdentityType,
		rawValue,
		normalizedValue,
		status,
		unknown.FirstSeenAt,
		unknown.LastSeenAt,
	).Scan(&identityID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert claimed device identity: %w", err)
	}
	return identityID, nil
}

func updateUnknownDeviceClaim(ctx context.Context, tx *sql.Tx, unknownDeviceID uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, actorID uuid.UUID) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE unknown_devices
		SET status = 'claimed',
		    claimed_device_id = $1,
		    claimed_identity_id = $2,
		    claimed_by = $3,
		    claimed_at = NOW(),
		    updated_at = NOW()
		WHERE id = $4`,
		deviceID, identityID, actorID, unknownDeviceID,
	)
	if err != nil {
		return fmt.Errorf("update unknown device claim: %w", err)
	}
	return checkRowsAffected(res)
}

func unknownDeviceSelect() string {
	return `
		SELECT
			unknown_device.id,
			unknown_device.tenant_hint,
			COALESCE(tenant.slug, ''),
			unknown_device.protocol,
			unknown_device.identity_type,
			unknown_device.raw_value,
			unknown_device.normalized_value,
			unknown_device.first_seen_at,
			unknown_device.last_seen_at,
			unknown_device.seen_count,
			unknown_device.status,
			unknown_device.claimed_device_id,
			unknown_device.claimed_identity_id,
			unknown_device.claimed_by,
			unknown_device.claimed_at,
			latest_observation.id,
			latest_observation.received_at,
			COALESCE(latest_observation.gateway_id, ''),
			COALESCE(latest_observation.remote_addr::TEXT, ''),
			unknown_device.metadata,
			unknown_device.created_at,
			unknown_device.updated_at
		FROM unknown_devices unknown_device
		LEFT JOIN tenants tenant ON tenant.id = unknown_device.tenant_hint
		LEFT JOIN LATERAL (
			SELECT id, received_at, gateway_id, remote_addr
			FROM unknown_device_observations observation
			WHERE observation.unknown_device_id = unknown_device.id
			ORDER BY observation.received_at DESC
			LIMIT 1
		) latest_observation ON TRUE`
}

func scanUnknownDeviceRow(scanner interface {
	Scan(dest ...any) error
}) (*UnknownDevice, error) {
	var device UnknownDevice
	var metadata []byte
	if err := scanner.Scan(
		&device.ID,
		&device.TenantHint,
		&device.TenantHintSlug,
		&device.Protocol,
		&device.IdentityType,
		&device.RawValue,
		&device.NormalizedValue,
		&device.FirstSeenAt,
		&device.LastSeenAt,
		&device.SeenCount,
		&device.Status,
		&device.ClaimedDeviceID,
		&device.ClaimedIdentityID,
		&device.ClaimedBy,
		&device.ClaimedAt,
		&device.LatestObservationID,
		&device.LatestObservationAt,
		&device.LatestGatewayID,
		&device.LatestRemoteAddr,
		&metadata,
		&device.CreatedAt,
		&device.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	device.Metadata = map[string]any{}
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &device.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal unknown device metadata: %w", err)
		}
	}
	return &device, nil
}

func scanUnknownDeviceObservationRow(scanner interface {
	Scan(dest ...any) error
}) (*UnknownDeviceObservation, error) {
	var observation UnknownDeviceObservation
	var samplePayload []byte
	var metadata []byte
	if err := scanner.Scan(
		&observation.ID,
		&observation.ReceivedAt,
		&observation.RemoteAddr,
		&observation.GatewayID,
		&samplePayload,
		&metadata,
	); err != nil {
		return nil, err
	}
	observation.SamplePayload = map[string]any{}
	if len(samplePayload) > 0 {
		if err := json.Unmarshal(samplePayload, &observation.SamplePayload); err != nil {
			return nil, fmt.Errorf("unmarshal unknown device observation sample payload: %w", err)
		}
	}
	observation.Metadata = map[string]any{}
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &observation.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal unknown device observation metadata: %w", err)
		}
	}
	return &observation, nil
}
