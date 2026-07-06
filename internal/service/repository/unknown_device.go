package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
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

type UnknownDeviceRepository interface {
	UpsertSeen(ctx context.Context, seen UnknownDeviceSeen) (*UnknownDevice, error)
	List(ctx context.Context, tenantHint *uuid.UUID, status *string) ([]*UnknownDevice, error)
	GetByID(ctx context.Context, id uuid.UUID) (*UnknownDevice, error)
	Ignore(ctx context.Context, id uuid.UUID) error
	Block(ctx context.Context, id uuid.UUID) error
	Claim(ctx context.Context, id uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, actorID uuid.UUID) error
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

func (r *pgUnknownDeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*UnknownDevice, error) {
	row := r.db.QueryRowContext(ctx, unknownDeviceSelect()+` WHERE unknown_device.id = $1`, id)
	return scanUnknownDeviceRow(row)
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
