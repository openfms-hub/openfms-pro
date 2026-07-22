package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
)

const ingestionStaleThreshold = 15 * time.Minute

type IngestionDiagnosticFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Protocol       string
	Status         string
	Sort           string
	Page           PageRequest
}

type IngestionDiagnosticItem struct {
	Kind               string
	DeviceID           *uuid.UUID
	UnknownDeviceID    *uuid.UUID
	DeviceName         string
	ModelCode          string
	DeviceType         string
	CapabilitySummary  []string
	AssetID            *uuid.UUID
	AssetName          string
	AssetCode          string
	Protocol           string
	ProtocolIdentity   string
	IdentityType       string
	ConnectionStatus   string
	DiagnosticStatus   string
	DiagnosticStatuses []string
	LastSeenAt         *time.Time
	LastConnectedAt    *time.Time
	LastDisconnectedAt *time.Time
	LastProtocolAt     *time.Time
	LastGatewayAt      *time.Time
	LastTelemetryWrite *time.Time
	LastRemoteAddr     string
	LastErrorAt        *time.Time
	LastErrorStage     string
	LastErrorSummary   string
	LastTelemetryAt    *time.Time
	LastReceivedAt     *time.Time
	LastCommandType    string
	LastCommandStatus  string
	LastCommandFailure string
	LastCommandAt      *time.Time
	LastAlertType      string
	LastAlertStatus    string
	OpenAlertCount     int
	MediaChannelCount  int
	LiveStreamStatus   string
	FirstSeenAt        *time.Time
	SeenCount          int64
	SamplePayload      json.RawMessage
}

type IngestionDiagnosticRepository interface {
	List(ctx context.Context, tenantID uuid.UUID, filter IngestionDiagnosticFilter, scope *AccountScope) (*PagedResult[*IngestionDiagnosticItem], error)
	RecordEvent(ctx context.Context, event ingestiondiag.Event) error
}

type pgIngestionDiagnosticRepository struct {
	db *sql.DB
}

func NewIngestionDiagnosticRepository(db *sql.DB) IngestionDiagnosticRepository {
	return &pgIngestionDiagnosticRepository{db: db}
}

func (r *pgIngestionDiagnosticRepository) List(ctx context.Context, tenantID uuid.UUID, filter IngestionDiagnosticFilter, scope *AccountScope) (*PagedResult[*IngestionDiagnosticItem], error) {
	page := filter.Page.Normalize()
	if scope != nil {
		if !scope.HasBusinessScope() || (scope.TenantID != uuid.Nil && scope.TenantID != tenantID) {
			return &PagedResult[*IngestionDiagnosticItem]{Items: []*IngestionDiagnosticItem{}, Pagination: NewPagination(page, 0)}, nil
		}
	}

	formalWhere, formalArgs, formalVisible := buildIngestionFormalWhere(tenantID, filter, scope)
	unknownWhere, unknownArgs, unknownVisible := buildIngestionUnknownWhere(tenantID, filter, scope)
	if !formalVisible && !unknownVisible {
		return &PagedResult[*IngestionDiagnosticItem]{Items: []*IngestionDiagnosticItem{}, Pagination: NewPagination(page, 0)}, nil
	}

	countQuery, countArgs := buildIngestionCountQuery(formalWhere, formalArgs, formalVisible, unknownWhere, unknownArgs, unknownVisible)
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count ingestion diagnostics: %w", err)
	}

	query, args, err := buildIngestionListQuery(formalWhere, formalArgs, formalVisible, unknownWhere, unknownArgs, unknownVisible, filter.Sort, page)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list ingestion diagnostics: %w", err)
	}
	defer rows.Close()

	items := []*IngestionDiagnosticItem{}
	for rows.Next() {
		item, err := scanIngestionDiagnosticRow(rows)
		if err != nil {
			return nil, err
		}
		item.DiagnosticStatuses = ingestionDiagnosticStatuses(item, time.Now().UTC())
		if len(item.DiagnosticStatuses) > 0 {
			item.DiagnosticStatus = item.DiagnosticStatuses[0]
		}
		if filter.Status == "" || item.DiagnosticStatus == filter.Status || stringSliceContains(item.DiagnosticStatuses, filter.Status) {
			items = append(items, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*IngestionDiagnosticItem]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func buildIngestionCountQuery(formalWhere string, formalArgs []any, formalVisible bool, unknownWhere string, unknownArgs []any, unknownVisible bool) (string, []any) {
	args := []any{}
	parts := []string{}
	if formalVisible {
		formalWhere = rebasePlaceholders(formalWhere, len(args))
		args = append(args, formalArgs...)
		parts = append(parts, `SELECT d.id FROM devices d LEFT JOIN device_models m ON m.id = d.model_id `+formalWhere)
	}
	if unknownVisible {
		unknownWhere = rebasePlaceholders(unknownWhere, len(args))
		args = append(args, unknownArgs...)
		parts = append(parts, `SELECT unknown_device.id FROM unknown_devices unknown_device `+unknownWhere)
	}
	return `SELECT COUNT(*) FROM (` + strings.Join(parts, ` UNION ALL `) + `) diagnostic_count`, args
}

func buildIngestionListQuery(formalWhere string, formalArgs []any, formalVisible bool, unknownWhere string, unknownArgs []any, unknownVisible bool, sort string, page PageRequest) (string, []any, error) {
	args := []any{}
	parts := []string{}
	if formalVisible {
		formalWhere = rebasePlaceholders(formalWhere, len(args))
		args = append(args, formalArgs...)
		parts = append(parts, ingestionFormalSelect()+formalWhere)
	}
	if unknownVisible {
		unknownWhere = rebasePlaceholders(unknownWhere, len(args))
		args = append(args, unknownArgs...)
		parts = append(parts, ingestionUnknownSelect()+unknownWhere)
	}
	sortExpr, err := ingestionDiagnosticSortExpression(sort)
	if err != nil {
		return "", nil, err
	}
	args = append(args, page.PageSize, page.Offset())
	query := `SELECT * FROM (` + strings.Join(parts, ` UNION ALL `) + `) diagnostic ORDER BY ` + sortExpr + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	return query, args, nil
}

func buildIngestionFormalWhere(tenantID uuid.UUID, filter IngestionDiagnosticFilter, scope *AccountScope) (string, []any, bool) {
	args := []any{tenantID}
	conditions := []string{`d.tenant_id = $1`, `d.status <> 'retired'`}
	scopeConditions := []string{}
	if scope != nil && !scope.HasTenantScope {
		boundAssetConditions := []string{}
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
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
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
		)`, len(args)))
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		conditions = append(conditions, fmt.Sprintf(`(
			LOWER(COALESCE(d.name, '')) LIKE $%d OR
			LOWER(COALESCE(d.serial_no, '')) LIKE $%d OR
			EXISTS (
				SELECT 1 FROM device_identities identity
				WHERE identity.tenant_id = d.tenant_id
				  AND identity.device_id = d.id
				  AND (LOWER(identity.raw_value) LIKE $%d OR LOWER(identity.normalized_value) LIKE $%d)
			)
		)`, len(args), len(args), len(args), len(args)))
	}
	if filter.Protocol != "" {
		args = append(args, filter.Protocol)
		conditions = append(conditions, fmt.Sprintf(`(d.protocol_hint = $%d OR EXISTS (
			SELECT 1 FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id AND identity.device_id = d.id AND identity.protocol = $%d
		))`, len(args), len(args)))
	}
	if statusCondition := ingestionFormalStatusCondition(filter.Status); statusCondition != "" {
		conditions = append(conditions, statusCondition)
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args, true
}

func buildIngestionUnknownWhere(tenantID uuid.UUID, filter IngestionDiagnosticFilter, scope *AccountScope) (string, []any, bool) {
	if scope != nil && !scope.CanSeeUnknownDevices() {
		return "", nil, false
	}
	if filter.OrganizationID != nil {
		return "", nil, false
	}
	args := []any{tenantID}
	conditions := []string{`unknown_device.tenant_hint = $1`, `unknown_device.status IN ('new', 'ignored', 'blocked')`}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		conditions = append(conditions, fmt.Sprintf(`(
			LOWER(unknown_device.raw_value) LIKE $%d OR
			LOWER(unknown_device.normalized_value) LIKE $%d
		)`, len(args), len(args)))
	}
	if filter.Protocol != "" {
		args = append(args, filter.Protocol)
		conditions = append(conditions, fmt.Sprintf(`unknown_device.protocol = $%d`, len(args)))
	}
	if filter.Status != "" && filter.Status != "unknown" {
		return "", nil, false
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args, true
}

func ingestionFormalStatusCondition(status string) string {
	switch status {
	case "":
		return ""
	case "command_failed":
		return `EXISTS (
			SELECT 1 FROM asset_commands command
			WHERE command.tenant_id = d.tenant_id AND command.device_id = d.id
			  AND command.status IN ('failed', 'timeout')
			  AND command.created_at = (
			  	SELECT MAX(latest_command.created_at)
			  	FROM asset_commands latest_command
			  	WHERE latest_command.tenant_id = d.tenant_id AND latest_command.device_id = d.id
			  )
		)`
	case "alerting":
		return `EXISTS (
			SELECT 1 FROM alerts alert
			WHERE alert.tenant_id = d.tenant_id
			  AND alert.device_id = d.id
			  AND alert.status IN ('active', 'acknowledged')
		)`
	case "no_telemetry":
		return `NOT EXISTS (
			SELECT 1 FROM telemetry_observations telemetry
			WHERE telemetry.tenant_id = d.tenant_id AND telemetry.device_id = d.id
		)`
	case "stale":
		return `EXISTS (
			SELECT 1 FROM telemetry_observations telemetry
			WHERE telemetry.tenant_id = d.tenant_id
			  AND telemetry.device_id = d.id
			  AND telemetry.ts < NOW() - INTERVAL '15 minutes'
			  AND telemetry.ts = (
			  	SELECT MAX(latest_telemetry.ts)
			  	FROM telemetry_observations latest_telemetry
			  	WHERE latest_telemetry.tenant_id = d.tenant_id AND latest_telemetry.device_id = d.id
			  )
		)`
	case "connected":
		return `EXISTS (
			SELECT 1 FROM device_state_snapshots state
			WHERE state.tenant_id = d.tenant_id
			  AND state.device_id = d.id
			  AND state.online_status = 'online'
		) AND EXISTS (
			SELECT 1 FROM telemetry_observations telemetry
			WHERE telemetry.tenant_id = d.tenant_id
			  AND telemetry.device_id = d.id
			  AND telemetry.ts >= NOW() - INTERVAL '15 minutes'
		) AND NOT EXISTS (
			SELECT 1 FROM asset_commands command
			WHERE command.tenant_id = d.tenant_id
			  AND command.device_id = d.id
			  AND command.status IN ('failed', 'timeout')
			  AND command.created_at = (
			  	SELECT MAX(latest_command.created_at)
			  	FROM asset_commands latest_command
			  	WHERE latest_command.tenant_id = d.tenant_id AND latest_command.device_id = d.id
			  )
		) AND NOT EXISTS (
			SELECT 1 FROM alerts alert
			WHERE alert.tenant_id = d.tenant_id
			  AND alert.device_id = d.id
			  AND alert.status IN ('active', 'acknowledged')
		)`
	case "identified":
		return `NOT EXISTS (
			SELECT 1 FROM asset_commands command
			WHERE command.tenant_id = d.tenant_id
			  AND command.device_id = d.id
			  AND command.status IN ('failed', 'timeout')
			  AND command.created_at = (
			  	SELECT MAX(latest_command.created_at)
			  	FROM asset_commands latest_command
			  	WHERE latest_command.tenant_id = d.tenant_id AND latest_command.device_id = d.id
			  )
		) AND NOT EXISTS (
			SELECT 1 FROM alerts alert
			WHERE alert.tenant_id = d.tenant_id
			  AND alert.device_id = d.id
			  AND alert.status IN ('active', 'acknowledged')
		) AND EXISTS (
			SELECT 1 FROM telemetry_observations telemetry
			WHERE telemetry.tenant_id = d.tenant_id
			  AND telemetry.device_id = d.id
			  AND telemetry.ts >= NOW() - INTERVAL '15 minutes'
		) AND NOT EXISTS (
			SELECT 1 FROM device_state_snapshots state
			WHERE state.tenant_id = d.tenant_id
			  AND state.device_id = d.id
			  AND state.online_status = 'online'
		)`
	default:
		return `FALSE`
	}
}

func ingestionFormalSelect() string {
	return `
		SELECT
			'device'::text AS kind,
			d.id AS device_id,
			NULL::uuid AS unknown_device_id,
			COALESCE(d.name, '') AS device_name,
			COALESCE(m.model_code, '') AS model_code,
			COALESCE(m.device_type, '') AS device_type,
			COALESCE(m.capabilities, '{}'::jsonb) AS capabilities,
			bound_asset.asset_id,
			COALESCE(bound_asset.asset_name, '') AS asset_name,
			COALESCE(bound_asset.asset_code, '') AS asset_code,
			COALESCE(identity.protocol, d.protocol_hint, '') AS protocol,
			COALESCE(identity.raw_value, '') AS protocol_identity,
			COALESCE(identity.identity_type, '') AS identity_type,
			CASE
			  WHEN ingress.connection_event_at IS NULL THEN COALESCE(state.online_status, 'unknown')
			  WHEN state.updated_at IS NULL OR ingress.connection_event_at >= state.updated_at THEN ingress.connection_status
			  ELSE state.online_status
			END AS connection_status,
			state.last_seen_at,
			ingress.last_connected_at,
			ingress.last_disconnected_at,
			ingress.last_protocol_message_at,
			ingress.last_gateway_publish_at,
			ingress.last_telemetry_written_at,
			COALESCE(ingress.remote_addr, '') AS last_remote_addr,
			ingress.last_error_at,
			COALESCE(ingress.last_error_stage, '') AS last_error_stage,
			COALESCE(ingress.last_error_summary, '') AS last_error_summary,
			telemetry.ts AS last_telemetry_at,
			telemetry.received_at AS last_received_at,
			command.command_type AS last_command_type,
			command.status AS last_command_status,
			command.failure_reason AS last_command_failure,
			command.created_at AS last_command_at,
			alert.type AS last_alert_type,
			alert.status AS last_alert_status,
			COALESCE(alerts.open_alert_count, 0) AS open_alert_count,
			COALESCE(media.media_channel_count, 0) AS media_channel_count,
			COALESCE(stream.status, '') AS live_stream_status,
			NULL::timestamptz AS first_seen_at,
			0::bigint AS seen_count,
			'{}'::jsonb AS sample_payload
		FROM devices d
		LEFT JOIN device_models m ON m.id = d.model_id
		LEFT JOIN device_state_snapshots state ON state.tenant_id = d.tenant_id AND state.device_id = d.id
		LEFT JOIN LATERAL (
			SELECT asset.id AS asset_id, asset.name AS asset_name, asset.code AS asset_code
			FROM asset_device_bindings binding
			JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
			WHERE binding.tenant_id = d.tenant_id
			  AND binding.device_id = d.id
			  AND binding.status = 'active'
			  AND binding.effective_from <= NOW()
			  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
			  AND asset.status <> 'archived'
			ORDER BY CASE WHEN binding.binding_role = 'primary_tracker' THEN 0 ELSE 1 END, binding.effective_from DESC
			LIMIT 1
		) bound_asset ON TRUE
		LEFT JOIN LATERAL (
			SELECT identity.protocol, identity.identity_type, identity.raw_value, identity.normalized_value
			FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id
			  AND identity.device_id = d.id
			  AND identity.status NOT IN ('released', 'blocked')
			ORDER BY
			  CASE WHEN identity.protocol = d.protocol_hint THEN 0 ELSE 1 END,
			  CASE identity.identity_type WHEN 'terminal_id' THEN 0 WHEN 'phone' THEN 1 WHEN 'msisdn' THEN 2 WHEN 'imei' THEN 3 ELSE 4 END,
			  identity.last_seen_at DESC NULLS LAST,
			  identity.created_at DESC
			LIMIT 1
		) identity ON TRUE
		LEFT JOIN LATERAL (
			SELECT snapshot.*
			FROM ingestion_link_snapshots snapshot
			WHERE snapshot.tenant_id = d.tenant_id
			  AND snapshot.protocol = COALESCE(identity.protocol, d.protocol_hint)
			  AND (
				snapshot.observed_device_id = identity.raw_value OR
				snapshot.observed_device_id = identity.normalized_value OR
				LTRIM(snapshot.observed_device_id, '0') = identity.normalized_value
			  )
			ORDER BY snapshot.updated_at DESC
			LIMIT 1
		) ingress ON TRUE
		LEFT JOIN LATERAL (
			SELECT ts, received_at
			FROM telemetry_observations telemetry
			WHERE telemetry.tenant_id = d.tenant_id AND telemetry.device_id = d.id
			ORDER BY telemetry.ts DESC, telemetry.ingest_seq DESC
			LIMIT 1
		) telemetry ON TRUE
		LEFT JOIN LATERAL (
			SELECT command_type, status, COALESCE(failure_reason, '') AS failure_reason, created_at
			FROM asset_commands command
			WHERE command.tenant_id = d.tenant_id AND command.device_id = d.id
			ORDER BY command.created_at DESC
			LIMIT 1
		) command ON TRUE
		LEFT JOIN LATERAL (
			SELECT COUNT(*)::int AS open_alert_count
			FROM alerts alert
			WHERE alert.tenant_id = d.tenant_id
			  AND alert.device_id = d.id
			  AND alert.status IN ('active', 'acknowledged')
		) alerts ON TRUE
		LEFT JOIN LATERAL (
			SELECT type, status
			FROM alerts alert
			WHERE alert.tenant_id = d.tenant_id
			  AND alert.device_id = d.id
			ORDER BY alert.last_seen_at DESC
			LIMIT 1
		) alert ON TRUE
		LEFT JOIN LATERAL (
			SELECT COUNT(*)::int AS media_channel_count
			FROM media_channels channel
			WHERE channel.tenant_id = d.tenant_id
			  AND channel.device_id = d.id
			  AND channel.status = 'active'
		) media ON TRUE
		LEFT JOIN LATERAL (
			SELECT status
			FROM media_streams stream
			WHERE stream.tenant_id = d.tenant_id
			  AND stream.device_id = d.id
			ORDER BY stream.created_at DESC
			LIMIT 1
		) stream ON TRUE`
}

func ingestionUnknownSelect() string {
	return `
		SELECT
			'unknown_device'::text AS kind,
			NULL::uuid AS device_id,
			unknown_device.id AS unknown_device_id,
			''::text AS device_name,
			''::text AS model_code,
			''::text AS device_type,
			'{}'::jsonb AS capabilities,
			NULL::uuid AS asset_id,
			''::text AS asset_name,
			''::text AS asset_code,
			unknown_device.protocol,
			unknown_device.raw_value AS protocol_identity,
			unknown_device.identity_type,
			COALESCE(ingress.connection_status, 'unknown') AS connection_status,
			unknown_device.last_seen_at,
			ingress.last_connected_at,
			ingress.last_disconnected_at,
			ingress.last_protocol_message_at,
			ingress.last_gateway_publish_at,
			ingress.last_telemetry_written_at,
			COALESCE(ingress.remote_addr, '') AS last_remote_addr,
			ingress.last_error_at,
			COALESCE(ingress.last_error_stage, '') AS last_error_stage,
			COALESCE(ingress.last_error_summary, '') AS last_error_summary,
			NULL::timestamptz AS last_telemetry_at,
			latest.received_at AS last_received_at,
			''::text AS last_command_type,
			''::text AS last_command_status,
			''::text AS last_command_failure,
			NULL::timestamptz AS last_command_at,
			''::text AS last_alert_type,
			''::text AS last_alert_status,
			0::int AS open_alert_count,
			0::int AS media_channel_count,
			''::text AS live_stream_status,
			unknown_device.first_seen_at,
			unknown_device.seen_count,
			COALESCE(latest.sample_payload, '{}'::jsonb) AS sample_payload
		FROM unknown_devices unknown_device
		LEFT JOIN LATERAL (
			SELECT snapshot.*
			FROM ingestion_link_snapshots snapshot
			WHERE snapshot.tenant_id = unknown_device.tenant_hint
			  AND snapshot.protocol = unknown_device.protocol
			  AND (
				snapshot.observed_device_id = unknown_device.raw_value OR
				snapshot.observed_device_id = unknown_device.normalized_value OR
				LTRIM(snapshot.observed_device_id, '0') = unknown_device.normalized_value
			  )
			ORDER BY snapshot.updated_at DESC
			LIMIT 1
		) ingress ON TRUE
		LEFT JOIN LATERAL (
			SELECT observation.received_at, observation.sample_payload
			FROM unknown_device_observations observation
			WHERE observation.unknown_device_id = unknown_device.id
			ORDER BY observation.received_at DESC, observation.created_at DESC
			LIMIT 1
		) latest ON TRUE`
}

func scanIngestionDiagnosticRow(scanner interface {
	Scan(dest ...any) error
}) (*IngestionDiagnosticItem, error) {
	var item IngestionDiagnosticItem
	var deviceID, unknownDeviceID, assetID uuid.NullUUID
	var lastSeenAt, lastConnectedAt, lastDisconnectedAt, lastProtocolAt, lastGatewayAt, lastTelemetryWrite, lastErrorAt sql.NullTime
	var lastTelemetryAt, lastReceivedAt, lastCommandAt, firstSeenAt sql.NullTime
	var lastCommandType, lastCommandStatus, lastCommandFailure, lastAlertType, lastAlertStatus sql.NullString
	var samplePayload, capabilities []byte
	if err := scanner.Scan(
		&item.Kind,
		&deviceID,
		&unknownDeviceID,
		&item.DeviceName,
		&item.ModelCode,
		&item.DeviceType,
		&capabilities,
		&assetID,
		&item.AssetName,
		&item.AssetCode,
		&item.Protocol,
		&item.ProtocolIdentity,
		&item.IdentityType,
		&item.ConnectionStatus,
		&lastSeenAt,
		&lastConnectedAt,
		&lastDisconnectedAt,
		&lastProtocolAt,
		&lastGatewayAt,
		&lastTelemetryWrite,
		&item.LastRemoteAddr,
		&lastErrorAt,
		&item.LastErrorStage,
		&item.LastErrorSummary,
		&lastTelemetryAt,
		&lastReceivedAt,
		&lastCommandType,
		&lastCommandStatus,
		&lastCommandFailure,
		&lastCommandAt,
		&lastAlertType,
		&lastAlertStatus,
		&item.OpenAlertCount,
		&item.MediaChannelCount,
		&item.LiveStreamStatus,
		&firstSeenAt,
		&item.SeenCount,
		&samplePayload,
	); err != nil {
		return nil, err
	}
	if deviceID.Valid {
		item.DeviceID = &deviceID.UUID
	}
	if unknownDeviceID.Valid {
		item.UnknownDeviceID = &unknownDeviceID.UUID
	}
	if assetID.Valid {
		item.AssetID = &assetID.UUID
	}
	if lastSeenAt.Valid {
		item.LastSeenAt = &lastSeenAt.Time
	}
	if lastConnectedAt.Valid {
		item.LastConnectedAt = &lastConnectedAt.Time
	}
	if lastDisconnectedAt.Valid {
		item.LastDisconnectedAt = &lastDisconnectedAt.Time
	}
	if lastProtocolAt.Valid {
		item.LastProtocolAt = &lastProtocolAt.Time
	}
	if lastGatewayAt.Valid {
		item.LastGatewayAt = &lastGatewayAt.Time
	}
	if lastTelemetryWrite.Valid {
		item.LastTelemetryWrite = &lastTelemetryWrite.Time
	}
	if lastErrorAt.Valid {
		item.LastErrorAt = &lastErrorAt.Time
	}
	if lastTelemetryAt.Valid {
		item.LastTelemetryAt = &lastTelemetryAt.Time
	}
	if lastReceivedAt.Valid {
		item.LastReceivedAt = &lastReceivedAt.Time
	}
	if lastCommandType.Valid {
		item.LastCommandType = lastCommandType.String
	}
	if lastCommandStatus.Valid {
		item.LastCommandStatus = lastCommandStatus.String
	}
	if lastCommandFailure.Valid {
		item.LastCommandFailure = lastCommandFailure.String
	}
	if lastCommandAt.Valid {
		item.LastCommandAt = &lastCommandAt.Time
	}
	if lastAlertType.Valid {
		item.LastAlertType = lastAlertType.String
	}
	if lastAlertStatus.Valid {
		item.LastAlertStatus = lastAlertStatus.String
	}
	if firstSeenAt.Valid {
		item.FirstSeenAt = &firstSeenAt.Time
	}
	if len(samplePayload) > 0 {
		item.SamplePayload = json.RawMessage(samplePayload)
	} else {
		item.SamplePayload = json.RawMessage(`{}`)
	}
	item.CapabilitySummary = ingestionCapabilitySummary(capabilities)
	return &item, nil
}

func ingestionCapabilitySummary(raw []byte) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var caps map[string]any
	if err := json.Unmarshal(raw, &caps); err != nil {
		return []string{}
	}
	commands := []string{}
	if values, ok := caps["commands"].([]any); ok {
		for _, value := range values {
			if text, ok := value.(string); ok {
				commands = append(commands, text)
			}
		}
	}
	media := map[string]any{}
	if value, ok := caps["media"].(map[string]any); ok {
		media = value
	}
	items := []string{}
	if _, ok := caps["positioning"].([]any); ok || caps["position"] == true || stringSliceContains(commands, "position_query") {
		items = append(items, "position")
	}
	if media["video"] == true || caps["video_live"] == true || stringSliceContains(commands, "start_video_stream") {
		items = append(items, "video_live")
	}
	if media["channels"] != nil || caps["media_channels"] == true {
		items = append(items, "media_channels")
	}
	if len(commands) > 0 || caps["remote_command"] == true {
		items = append(items, "remote_command")
	}
	if _, ok := caps["sensors"].([]any); ok || caps["io"] == true {
		items = append(items, "sensor_io")
	}
	return uniqueStrings(items)
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func ingestionDiagnosticStatuses(item *IngestionDiagnosticItem, now time.Time) []string {
	statuses := []string{}
	if item.LastCommandStatus == "failed" || item.LastCommandStatus == "timeout" {
		statuses = append(statuses, "command_failed")
	}
	if item.Kind == "unknown_device" {
		statuses = append(statuses, "unknown")
	}
	if item.OpenAlertCount > 0 {
		statuses = append(statuses, "alerting")
	}
	if item.Kind == "device" && item.LastTelemetryAt == nil {
		statuses = append(statuses, "no_telemetry")
	}
	if item.Kind == "device" && item.LastTelemetryAt != nil && now.Sub(*item.LastTelemetryAt) > ingestionStaleThreshold {
		statuses = append(statuses, "stale")
	}
	if item.Kind == "device" && item.ConnectionStatus == "online" && item.LastTelemetryAt != nil && len(statuses) == 0 {
		statuses = append(statuses, "connected")
	}
	if item.Kind == "device" && len(statuses) == 0 {
		statuses = append(statuses, "identified")
	}
	return statuses
}

func ingestionDiagnosticSortExpression(sort string) (string, error) {
	switch sort {
	case "", "last_seen_at:desc":
		return "last_seen_at DESC NULLS LAST, last_received_at DESC NULLS LAST", nil
	case "last_seen_at:asc":
		return "last_seen_at ASC NULLS LAST", nil
	case "protocol:asc":
		return "protocol ASC, last_seen_at DESC NULLS LAST", nil
	case "status:asc":
		return "connection_status ASC, last_seen_at DESC NULLS LAST", nil
	default:
		return "", ErrInvalidArgument
	}
}

func rebasePlaceholders(query string, offset int) string {
	if offset == 0 {
		return query
	}
	placeholder := regexp.MustCompile(`\$(\d+)`)
	return placeholder.ReplaceAllStringFunc(query, func(match string) string {
		value, err := strconv.Atoi(strings.TrimPrefix(match, "$"))
		if err != nil {
			return match
		}
		return fmt.Sprintf("$%d", value+offset)
	})
}

func stringSliceContains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
