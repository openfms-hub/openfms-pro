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

const (
	CommandTypeRequestLocationOnce       = "request_location_once"
	CommandTypeSetPositionReportInterval = "set_position_report_interval"
	CommandTypeStartLiveVideo            = "start_live_video"
	CommandTypeStopLiveVideo             = "stop_live_video"
)

type AvailableAssetCommand struct {
	CommandType       string
	Label             string
	DeviceID          uuid.UUID
	DeviceName        string
	DeviceProtocol    string
	ProtocolDeviceID  string
	BindingRole       string
	UnavailableReason string
}

type AssetCommand struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	AssetID          uuid.UUID
	AssetCode        string
	AssetName        string
	DeviceID         uuid.UUID
	DeviceName       string
	ProtocolDeviceID string
	CommandType      string
	Status           string
	Params           map[string]any
	Result           map[string]any
	FailureReason    string
	Protocol         string
	ProtocolCommand  string
	CorrelationID    string
	ClientRequestID  string
	CreatedBy        *uuid.UUID
	QueuedAt         time.Time
	SentAt           *time.Time
	AcknowledgedAt   *time.Time
	CompletedAt      *time.Time
	ExpiresAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Attempts         []AssetCommandAttempt
	Responses        []AssetCommandResponse
	LiveStream       *MediaStreamSession
}

type MediaStreamSession struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	AssetID       *uuid.UUID
	DeviceID      uuid.UUID
	ChannelID     *uuid.UUID
	ChannelNo     string
	CommandID     *uuid.UUID
	StopCommandID *uuid.UUID
	RequestedBy   *uuid.UUID
	StreamURL     string
	Status        string
	StartedAt     *time.Time
	EndedAt       *time.Time
	ExpiresAt     *time.Time
	FailureReason string
	Metadata      map[string]any
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AssetCommandAttempt struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	CommandID       uuid.UUID
	AttemptNo       int
	GatewayID       string
	Protocol        string
	ProtocolCommand string
	CorrelationID   string
	Status          string
	RequestPayload  map[string]any
	ErrorMessage    string
	SentAt          time.Time
	CreatedAt       time.Time
}

type AssetCommandResponse struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	CommandID       uuid.UUID
	AttemptID       *uuid.UUID
	ResponseType    string
	Status          string
	Success         bool
	ResponsePayload map[string]any
	FailureReason   string
	ReceivedAt      time.Time
	CreatedAt       time.Time
}

type CommandCreateInput struct {
	TenantID        uuid.UUID
	AssetID         uuid.UUID
	DeviceID        *uuid.UUID
	CommandType     string
	Params          map[string]any
	ClientRequestID string
	CreatedBy       *uuid.UUID
}

type CommandListFilter struct {
	AssetID     *uuid.UUID
	DeviceID    *uuid.UUID
	Status      string
	CommandType string
	Keyword     string
	From        *time.Time
	To          *time.Time
	Page        PageRequest
}

type CommandAttemptInput struct {
	TenantID        uuid.UUID
	CommandID       uuid.UUID
	AttemptNo       int
	GatewayID       string
	Protocol        string
	ProtocolCommand string
	CorrelationID   string
	Status          string
	RequestPayload  map[string]any
	ErrorMessage    string
}

type CommandResponseInput struct {
	TenantID        uuid.UUID
	CommandID       uuid.UUID
	AttemptID       *uuid.UUID
	ResponseType    string
	Status          string
	Success         bool
	ResponsePayload map[string]any
	FailureReason   string
}

type CommandRepository interface {
	AvailableForAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, scope *AccountScope) ([]AvailableAssetCommand, error)
	Create(ctx context.Context, input CommandCreateInput, scope *AccountScope) (*AssetCommand, error)
	List(ctx context.Context, tenantID uuid.UUID, filter CommandListFilter, scope *AccountScope) (*PagedResult[AssetCommand], error)
	ListForAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, scope *AccountScope, limit int) ([]AssetCommand, error)
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetCommand, error)
	Cancel(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, reason string, scope *AccountScope) (*AssetCommand, error)
	PrepareRetry(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetCommand, error)
	RecordAttempt(ctx context.Context, input CommandAttemptInput) (*AssetCommandAttempt, error)
	RecordResponse(ctx context.Context, input CommandResponseInput) (*AssetCommandResponse, error)
	MarkStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, result map[string]any, failureReason string) error
}

type pgCommandRepository struct {
	db *sql.DB
}

func NewCommandRepository(db *sql.DB) CommandRepository {
	return &pgCommandRepository{db: db}
}

func (r *pgCommandRepository) AvailableForAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, scope *AccountScope) ([]AvailableAssetCommand, error) {
	asset, err := r.loadCommandAsset(ctx, tenantID, assetID)
	if err != nil {
		return nil, err
	}
	if !scope.CanSeeAsset(&asset.ID, asset.OrgID) {
		return nil, ErrNotFound
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT d.id, COALESCE(d.name, ''), COALESCE(d.protocol_hint, ''), COALESCE(model.device_type, ''), binding.binding_role,
		       COALESCE(identity.raw_value, ''), COALESCE(video_identity.raw_value, ''),
		       EXISTS (
		           SELECT 1
		           FROM device_capabilities capability
		           WHERE capability.tenant_id = d.tenant_id
		             AND capability.device_id = d.id
		             AND capability.capability_code = 'video_live'
		             AND capability.enabled = TRUE
		       ) AS has_video_live,
		       EXISTS (
		           SELECT 1
		           FROM media_streams stream
		           WHERE stream.tenant_id = d.tenant_id
		             AND stream.asset_id = binding.asset_id
		             AND stream.device_id = d.id
		             AND stream.status = 'active'
		       ) AS has_active_live_stream
		FROM asset_device_bindings binding
		JOIN devices d ON d.id = binding.device_id AND d.tenant_id = binding.tenant_id
		LEFT JOIN device_models model ON model.id = d.model_id
		LEFT JOIN device_state_snapshots state ON state.device_id = d.id AND state.tenant_id = d.tenant_id
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id
			  AND identity.device_id = d.id
			  AND identity.status NOT IN ('released', 'blocked')
			  AND (
				  (COALESCE(d.protocol_hint, '') IN ('jtt808', 'jtt1078') AND identity.protocol = COALESCE(d.protocol_hint, '') AND identity.identity_type IN ('terminal_id', 'phone', 'msisdn'))
				  OR identity.identity_type IN ('imei', 'vendor_device_id')
			  )
			ORDER BY
			  CASE identity.identity_type
			    WHEN 'terminal_id' THEN 0
			    WHEN 'phone' THEN 1
			    WHEN 'msisdn' THEN 2
			    WHEN 'imei' THEN 3
			    ELSE 4
			  END,
			  identity.created_at DESC
			LIMIT 1
		) identity ON TRUE
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id
			  AND identity.device_id = d.id
			  AND identity.protocol = 'jtt1078'
			  AND identity.identity_type IN ('terminal_id', 'phone', 'msisdn', 'imei', 'vendor_device_id')
			  AND identity.status NOT IN ('released', 'blocked')
			ORDER BY
			  CASE identity.identity_type
			    WHEN 'terminal_id' THEN 0
			    WHEN 'phone' THEN 1
			    WHEN 'msisdn' THEN 2
			    WHEN 'imei' THEN 3
			    ELSE 4
			  END,
			  identity.created_at DESC
			LIMIT 1
		) video_identity ON TRUE
		WHERE binding.tenant_id = $1
		  AND binding.asset_id = $2
		  AND binding.status = 'active'
		  AND binding.effective_from <= NOW()
		  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
		  AND d.status = 'active'
		  AND d.lifecycle_status NOT IN ('retired', 'decommissioned')
		  AND COALESCE(state.online_status, 'unknown') = 'online'
		ORDER BY
		  CASE binding.binding_role WHEN 'primary_tracker' THEN 0 WHEN 'video_device' THEN 1 ELSE 2 END,
		  binding.effective_from DESC`, tenantID, assetID)
	if err != nil {
		return nil, fmt.Errorf("list available asset commands: %w", err)
	}
	defer rows.Close()

	items := []AvailableAssetCommand{}
	for rows.Next() {
		var deviceID uuid.UUID
		var deviceName, protocol, deviceType, role, protocolDeviceID, videoProtocolDeviceID string
		var hasVideoLive, hasActiveLiveStream bool
		if err := rows.Scan(&deviceID, &deviceName, &protocol, &deviceType, &role, &protocolDeviceID, &videoProtocolDeviceID, &hasVideoLive, &hasActiveLiveStream); err != nil {
			return nil, err
		}
		if role != "video_device" && supportsRequestLocationOnce(protocol, deviceType) && strings.TrimSpace(protocolDeviceID) != "" {
			base := AvailableAssetCommand{
				CommandType:      CommandTypeRequestLocationOnce,
				Label:            "Request location once",
				DeviceID:         deviceID,
				DeviceName:       deviceName,
				DeviceProtocol:   protocol,
				ProtocolDeviceID: protocolDeviceID,
				BindingRole:      role,
			}
			items = append(items, base)
			items = append(items, AvailableAssetCommand{
				CommandType:      CommandTypeSetPositionReportInterval,
				Label:            "Set position report interval",
				DeviceID:         deviceID,
				DeviceName:       deviceName,
				DeviceProtocol:   protocol,
				ProtocolDeviceID: protocolDeviceID,
				BindingRole:      role,
			})
		}
		if hasVideoLive && strings.TrimSpace(videoProtocolDeviceID) != "" {
			items = append(items, AvailableAssetCommand{
				CommandType:      CommandTypeStartLiveVideo,
				Label:            "Start live video",
				DeviceID:         deviceID,
				DeviceName:       deviceName,
				DeviceProtocol:   "jtt1078",
				ProtocolDeviceID: videoProtocolDeviceID,
				BindingRole:      role,
			})
			if hasActiveLiveStream {
				items = append(items, AvailableAssetCommand{
					CommandType:      CommandTypeStopLiveVideo,
					Label:            "Stop live video",
					DeviceID:         deviceID,
					DeviceName:       deviceName,
					DeviceProtocol:   "jtt1078",
					ProtocolDeviceID: videoProtocolDeviceID,
					BindingRole:      role,
				})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *pgCommandRepository) Create(ctx context.Context, input CommandCreateInput, scope *AccountScope) (*AssetCommand, error) {
	if !isSupportedAssetCommand(input.CommandType) {
		return nil, ErrInvalidArgument
	}
	available, err := r.AvailableForAsset(ctx, input.TenantID, input.AssetID, scope)
	if err != nil {
		return nil, err
	}
	if len(available) == 0 {
		return nil, ErrCommandUnavailable
	}
	matching := make([]AvailableAssetCommand, 0, len(available))
	for _, item := range available {
		if item.CommandType == input.CommandType {
			matching = append(matching, item)
		}
	}
	if len(matching) == 0 {
		return nil, ErrCommandUnavailable
	}
	selected := matching[0]
	if input.DeviceID != nil {
		found := false
		for _, item := range matching {
			if item.DeviceID == *input.DeviceID {
				selected = item
				found = true
				break
			}
		}
		if !found {
			return nil, ErrCommandUnavailable
		}
	}

	id := uuid.New()
	params := input.Params
	if params == nil {
		params = map[string]any{}
	}
	if input.CommandType == CommandTypeStopLiveVideo {
		params, err = r.paramsForStopLiveVideo(ctx, input.TenantID, input.AssetID, selected.DeviceID, params)
		if err != nil {
			return nil, err
		}
	}
	normalizedParams, err := normalizeCommandParams(input.CommandType, params)
	if err != nil {
		return nil, err
	}
	paramsJSON, err := json.Marshal(normalizedParams)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	correlationID := uuid.NewString()
	now := time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO asset_commands (
			id, tenant_id, asset_id, device_id, command_type, status, params, result,
			protocol, protocol_command, correlation_id, client_request_id, created_by,
			queued_at, expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, 'queued', $6, '{}'::jsonb,
			$7, $8, $9, NULLIF($10, ''), $11, $12, $13, $12, $12)`,
		id, input.TenantID, input.AssetID, selected.DeviceID, input.CommandType, paramsJSON,
		selected.DeviceProtocol, protocolCommandName(input.CommandType, selected.DeviceProtocol), correlationID, input.ClientRequestID, input.CreatedBy,
		now, now.Add(2*time.Minute),
	)
	if err != nil {
		return nil, fmt.Errorf("create asset command: %w", err)
	}
	if input.CommandType == CommandTypeStartLiveVideo {
		if err := r.createLiveStreamForCommand(ctx, input.TenantID, input.AssetID, selected.DeviceID, id, input.CreatedBy, normalizedParams); err != nil {
			return nil, err
		}
	}
	if input.CommandType == CommandTypeStopLiveVideo {
		if err := r.markLiveStreamStopping(ctx, input.TenantID, input.AssetID, selected.DeviceID, id, normalizedParams); err != nil {
			return nil, err
		}
	}
	return r.GetByID(ctx, input.TenantID, id, scope)
}

func (r *pgCommandRepository) List(ctx context.Context, tenantID uuid.UUID, filter CommandListFilter, scope *AccountScope) (*PagedResult[AssetCommand], error) {
	page := filter.Page.Normalize()
	where, args := buildCommandWhere(tenantID, filter, scope)
	countQuery := `SELECT COUNT(*) ` + commandFrom() + where
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count asset commands: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	rows, err := r.db.QueryContext(ctx, commandSelect()+where+fmt.Sprintf(` ORDER BY c.created_at DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list asset commands: %w", err)
	}
	defer rows.Close()
	items, err := scanCommandRows(rows)
	if err != nil {
		return nil, err
	}
	return &PagedResult[AssetCommand]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgCommandRepository) ListForAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, scope *AccountScope, limit int) ([]AssetCommand, error) {
	if limit < 1 {
		limit = 10
	}
	filter := CommandListFilter{AssetID: &assetID, Page: PageRequest{Page: 1, PageSize: limit}}
	result, err := r.List(ctx, tenantID, filter, scope)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (r *pgCommandRepository) GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetCommand, error) {
	filter := CommandListFilter{Page: PageRequest{Page: 1, PageSize: 1}}
	where, args := buildCommandWhere(tenantID, filter, scope)
	args = append(args, id)
	command, err := scanCommandRow(r.db.QueryRowContext(ctx, commandSelect()+where+fmt.Sprintf(` AND c.id = $%d`, len(args)), args...))
	if err != nil {
		return nil, fmt.Errorf("get asset command: %w", err)
	}
	attempts, err := r.listAttempts(ctx, tenantID, command.ID)
	if err != nil {
		return nil, err
	}
	responses, err := r.listResponses(ctx, tenantID, command.ID)
	if err != nil {
		return nil, err
	}
	stream, err := r.getLiveStreamByCommand(ctx, tenantID, command.ID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	command.Attempts = attempts
	command.Responses = responses
	command.LiveStream = stream
	return command, nil
}

func (r *pgCommandRepository) Cancel(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, reason string, scope *AccountScope) (*AssetCommand, error) {
	command, err := r.GetByID(ctx, tenantID, id, scope)
	if err != nil {
		return nil, err
	}
	if !canCancelCommand(command.Status) {
		return nil, ErrInvalidCommandStatus
	}
	if strings.TrimSpace(reason) == "" {
		reason = "cancelled by user"
	}
	result := map[string]any{
		"cancelled":        true,
		"cancelled_reason": reason,
		"previous_status":  command.Status,
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE asset_commands
		SET status = 'cancelled',
		    result = $1,
		    failure_reason = $2,
		    completed_at = COALESCE(completed_at, NOW()),
		    updated_at = NOW()
		WHERE tenant_id = $3
		  AND id = $4
		  AND status IN ('queued', 'dispatching', 'sent', 'acknowledged')`,
		resultJSON, reason, tenantID, id,
	)
	if err != nil {
		return nil, fmt.Errorf("cancel asset command: %w", err)
	}
	if err := checkRowsAffected(res); err != nil {
		return nil, ErrInvalidCommandStatus
	}
	if err := r.updateLiveStreamForCommandStatus(ctx, tenantID, id, "cancelled", reason); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, tenantID, id, scope)
}

func (r *pgCommandRepository) PrepareRetry(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetCommand, error) {
	command, err := r.GetByID(ctx, tenantID, id, scope)
	if err != nil {
		return nil, err
	}
	if !canRetryCommand(command.Status) {
		return nil, ErrInvalidCommandStatus
	}
	result := map[string]any{
		"retry":           "requested",
		"previous_status": command.Status,
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE asset_commands
		SET status = 'retrying',
		    result = $1,
		    failure_reason = NULL,
		    completed_at = NULL,
		    expires_at = NOW() + INTERVAL '2 minutes',
		    updated_at = NOW()
		WHERE tenant_id = $2
		  AND id = $3
		  AND status IN ('failed', 'timeout')`,
		resultJSON, tenantID, id,
	)
	if err != nil {
		return nil, fmt.Errorf("prepare asset command retry: %w", err)
	}
	if err := checkRowsAffected(res); err != nil {
		return nil, ErrInvalidCommandStatus
	}
	if err := r.updateLiveStreamForCommandStatus(ctx, tenantID, id, "retrying", ""); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, tenantID, id, scope)
}

func (r *pgCommandRepository) RecordAttempt(ctx context.Context, input CommandAttemptInput) (*AssetCommandAttempt, error) {
	id := uuid.New()
	payload := input.RequestPayload
	if payload == nil {
		payload = map[string]any{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	status := input.Status
	if status == "" {
		status = "sent"
	}
	attemptNo := input.AttemptNo
	if attemptNo < 1 {
		next, err := r.nextAttemptNo(ctx, input.TenantID, input.CommandID)
		if err != nil {
			return nil, err
		}
		attemptNo = next
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO asset_command_attempts (
			id, tenant_id, command_id, attempt_no, gateway_id, protocol, protocol_command,
			correlation_id, status, request_payload, error_message, sent_at, created_at
		)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''),
			NULLIF($8, ''), $9, $10, NULLIF($11, ''), NOW(), NOW())`,
		id, input.TenantID, input.CommandID, attemptNo, input.GatewayID, input.Protocol, input.ProtocolCommand,
		input.CorrelationID, status, payloadJSON, input.ErrorMessage,
	)
	if err != nil {
		return nil, fmt.Errorf("record asset command attempt: %w", err)
	}
	attempts, err := r.listAttempts(ctx, input.TenantID, input.CommandID)
	if err != nil {
		return nil, err
	}
	for i := range attempts {
		if attempts[i].ID == id {
			return &attempts[i], nil
		}
	}
	return nil, ErrNotFound
}

func (r *pgCommandRepository) RecordResponse(ctx context.Context, input CommandResponseInput) (*AssetCommandResponse, error) {
	id := uuid.New()
	payload := input.ResponsePayload
	if payload == nil {
		payload = map[string]any{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	responseType := input.ResponseType
	if responseType == "" {
		responseType = "demo"
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO asset_command_responses (
			id, tenant_id, command_id, attempt_id, response_type, status, success,
			response_payload, failure_reason, received_at, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), NOW(), NOW())`,
		id, input.TenantID, input.CommandID, input.AttemptID, responseType, input.Status, input.Success, payloadJSON, input.FailureReason,
	)
	if err != nil {
		return nil, fmt.Errorf("record asset command response: %w", err)
	}
	responses, err := r.listResponses(ctx, input.TenantID, input.CommandID)
	if err != nil {
		return nil, err
	}
	for i := range responses {
		if responses[i].ID == id {
			return &responses[i], nil
		}
	}
	return nil, ErrNotFound
}

func (r *pgCommandRepository) MarkStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, result map[string]any, failureReason string) error {
	if result == nil {
		result = map[string]any{}
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return ErrInvalidArgument
	}
	timestampColumn := ""
	switch status {
	case "sent":
		timestampColumn = ", sent_at = COALESCE(sent_at, NOW())"
	case "acknowledged":
		timestampColumn = ", acknowledged_at = COALESCE(acknowledged_at, NOW())"
	case "succeeded", "failed", "timeout", "cancelled":
		timestampColumn = ", completed_at = COALESCE(completed_at, NOW())"
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE asset_commands
		SET status = $1,
		    result = $2,
		    failure_reason = NULLIF($3, ''),
		    updated_at = NOW()`+timestampColumn+`
		WHERE tenant_id = $4
		  AND id = $5
		  AND (status <> 'cancelled' OR $1 = 'cancelled')`,
		status, resultJSON, failureReason, tenantID, id,
	)
	if err != nil {
		return fmt.Errorf("mark asset command status: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 && status != "cancelled" {
		var current string
		if scanErr := r.db.QueryRowContext(ctx, `SELECT status FROM asset_commands WHERE tenant_id = $1 AND id = $2`, tenantID, id).Scan(&current); scanErr == nil && current == "cancelled" {
			return nil
		}
	}
	if err := r.updateLiveStreamForCommandStatus(ctx, tenantID, id, status, failureReason); err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (r *pgCommandRepository) createLiveStreamForCommand(ctx context.Context, tenantID, assetID, deviceID, commandID uuid.UUID, requestedBy *uuid.UUID, params map[string]any) error {
	channelNo := strings.TrimSpace(stringParam(params, "channel_no"))
	if channelNo == "" {
		channelNo = fmt.Sprintf("CH%d", intParamDefault(params, "channel_id", 1))
	}
	var channelID *uuid.UUID
	var found uuid.UUID
	channelName := ""
	channelType := ""
	if err := r.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(name, ''), COALESCE(channel_type, '')
		FROM media_channels
		WHERE tenant_id = $1
		  AND device_id = $2
		  AND channel_no = $3
		  AND status = 'active'
		LIMIT 1`, tenantID, deviceID, channelNo).Scan(&found, &channelName, &channelType); err == nil {
		channelID = &found
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("resolve live stream channel: %w", err)
	}
	metadata := map[string]any{
		"source":          "asset_command",
		"command_type":    CommandTypeStartLiveVideo,
		"protocol":        "jtt1078",
		"protocol_params": params,
		"channel_no":      channelNo,
		"channel_name":    channelName,
		"channel_type":    channelType,
		"channel_bound":   channelID != nil,
		"placeholder":     true,
		"interop_level":   "control_signal",
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return ErrInvalidArgument
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO media_streams (
			tenant_id, asset_id, device_id, channel_id, command_id, requested_by,
			stream_url, status, expires_at, metadata, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, '', 'requested', NOW() + INTERVAL '5 minutes', $7, NOW(), NOW())`,
		tenantID, assetID, deviceID, channelID, commandID, requestedBy, metadataJSON,
	)
	if err != nil {
		return fmt.Errorf("create live stream session: %w", err)
	}
	return nil
}

func (r *pgCommandRepository) paramsForStopLiveVideo(ctx context.Context, tenantID, assetID, deviceID uuid.UUID, params map[string]any) (map[string]any, error) {
	next := map[string]any{}
	for key, value := range params {
		next[key] = value
	}
	var streamID uuid.UUID
	var channelNo string
	var metadataRaw []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT stream.id, COALESCE(channel.channel_no, ''), stream.metadata
		FROM media_streams stream
		LEFT JOIN media_channels channel
		  ON channel.id = stream.channel_id AND channel.tenant_id = stream.tenant_id
		WHERE stream.tenant_id = $1
		  AND stream.asset_id = $2
		  AND stream.device_id = $3
		  AND stream.status = 'active'
		ORDER BY stream.started_at DESC NULLS LAST, stream.created_at DESC
		LIMIT 1`, tenantID, assetID, deviceID).Scan(&streamID, &channelNo, &metadataRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCommandUnavailable
		}
		return nil, fmt.Errorf("load active live stream: %w", err)
	}
	metadata := decodeJSONMap(metadataRaw)
	protocolParams, _ := metadata["protocol_params"].(map[string]any)
	if _, ok := next["channel_id"]; !ok {
		if channelID, ok := numericParamAsInt(protocolParams["channel_id"]); ok {
			next["channel_id"] = channelID
		}
	}
	if _, ok := next["channel_no"]; !ok && channelNo != "" {
		next["channel_no"] = channelNo
	}
	if _, ok := next["stream_type"]; !ok {
		if streamType, ok := numericParamAsInt(protocolParams["stream_type"]); ok {
			next["stream_type"] = streamType
		}
	}
	next["source_stream_id"] = streamID.String()
	return next, nil
}

func (r *pgCommandRepository) markLiveStreamStopping(ctx context.Context, tenantID, assetID, deviceID, commandID uuid.UUID, params map[string]any) error {
	sourceStreamID, err := uuid.Parse(strings.TrimSpace(stringParam(params, "source_stream_id")))
	if err != nil {
		return ErrInvalidArgument
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE media_streams
		SET status = 'stopping',
		    stop_command_id = $1,
		    updated_at = NOW()
		WHERE tenant_id = $2
		  AND id = $3
		  AND asset_id = $4
		  AND device_id = $5
		  AND status = 'active'`,
		commandID, tenantID, sourceStreamID, assetID, deviceID,
	)
	if err != nil {
		return fmt.Errorf("mark live stream stopping: %w", err)
	}
	if err := checkRowsAffected(res); err != nil {
		return ErrCommandUnavailable
	}
	return nil
}

func (r *pgCommandRepository) updateLiveStreamForCommandStatus(ctx context.Context, tenantID, commandID uuid.UUID, commandStatus string, failureReason string) error {
	commandType, err := r.commandTypeForID(ctx, tenantID, commandID)
	if err != nil {
		return err
	}
	streamStatus := ""
	switch commandStatus {
	case "dispatching", "retrying", "sent", "acknowledged":
		if commandType == CommandTypeStopLiveVideo {
			streamStatus = "stopping"
		} else {
			streamStatus = "starting"
		}
	case "succeeded":
		if commandType == CommandTypeStopLiveVideo {
			streamStatus = "stopped"
		} else {
			streamStatus = "active"
		}
	case "failed", "timeout":
		streamStatus = "failed"
	case "cancelled":
		streamStatus = "stopped"
	default:
		return nil
	}
	setStarted := ""
	setEnded := ""
	if streamStatus == "active" {
		setStarted = ", started_at = COALESCE(started_at, NOW())"
	}
	if streamStatus == "failed" || streamStatus == "stopped" {
		setEnded = ", ended_at = COALESCE(ended_at, NOW())"
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE media_streams
		SET status = $1,
		    failure_reason = NULLIF($2, ''),
		    updated_at = NOW()`+setStarted+setEnded+`
		WHERE tenant_id = $3 AND (command_id = $4 OR stop_command_id = $4)`,
		streamStatus, failureReason, tenantID, commandID,
	)
	if err != nil {
		return fmt.Errorf("update live stream session status: %w", err)
	}
	return nil
}

func (r *pgCommandRepository) commandTypeForID(ctx context.Context, tenantID, commandID uuid.UUID) (string, error) {
	var commandType string
	if err := r.db.QueryRowContext(ctx, `SELECT command_type FROM asset_commands WHERE tenant_id = $1 AND id = $2`, tenantID, commandID).Scan(&commandType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("load command type: %w", err)
	}
	return commandType, nil
}

func (r *pgCommandRepository) getLiveStreamByCommand(ctx context.Context, tenantID, commandID uuid.UUID) (*MediaStreamSession, error) {
	var stream MediaStreamSession
	var assetID, channelID, streamCommandID, stopCommandID, requestedBy uuid.NullUUID
	var startedAt, endedAt, expiresAt sql.NullTime
	var metadata []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT stream.id, stream.tenant_id, stream.asset_id, stream.device_id, stream.channel_id,
		       COALESCE(channel.channel_no, ''),
		       stream.command_id, stream.stop_command_id, stream.requested_by, COALESCE(stream.stream_url, ''),
		       stream.status, stream.started_at, stream.ended_at, stream.expires_at,
		       COALESCE(stream.failure_reason, ''), stream.metadata, stream.created_at, stream.updated_at
		FROM media_streams stream
		LEFT JOIN media_channels channel
		  ON channel.id = stream.channel_id AND channel.tenant_id = stream.tenant_id
		WHERE stream.tenant_id = $1 AND (stream.command_id = $2 OR stream.stop_command_id = $2)
		ORDER BY stream.created_at DESC
		LIMIT 1`, tenantID, commandID).Scan(
		&stream.ID, &stream.TenantID, &assetID, &stream.DeviceID, &channelID,
		&stream.ChannelNo, &streamCommandID, &stopCommandID, &requestedBy, &stream.StreamURL,
		&stream.Status, &startedAt, &endedAt, &expiresAt,
		&stream.FailureReason, &metadata, &stream.CreatedAt, &stream.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get live stream session: %w", err)
	}
	if assetID.Valid {
		value := assetID.UUID
		stream.AssetID = &value
	}
	if channelID.Valid {
		value := channelID.UUID
		stream.ChannelID = &value
	}
	if streamCommandID.Valid {
		value := streamCommandID.UUID
		stream.CommandID = &value
	}
	if stopCommandID.Valid {
		value := stopCommandID.UUID
		stream.StopCommandID = &value
	}
	if requestedBy.Valid {
		value := requestedBy.UUID
		stream.RequestedBy = &value
	}
	if startedAt.Valid {
		stream.StartedAt = &startedAt.Time
	}
	if endedAt.Valid {
		stream.EndedAt = &endedAt.Time
	}
	if expiresAt.Valid {
		stream.ExpiresAt = &expiresAt.Time
	}
	stream.Metadata = decodeJSONMap(metadata)
	return &stream, nil
}

func (r *pgCommandRepository) nextAttemptNo(ctx context.Context, tenantID uuid.UUID, commandID uuid.UUID) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(attempt_no), 0) + 1
		FROM asset_command_attempts
		WHERE tenant_id = $1 AND command_id = $2`, tenantID, commandID).Scan(&next); err != nil {
		return 0, fmt.Errorf("get next asset command attempt no: %w", err)
	}
	return next, nil
}

func (r *pgCommandRepository) loadCommandAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) (*VehicleAsset, error) {
	var asset VehicleAsset
	err := r.db.QueryRowContext(ctx, `
		SELECT a.id, a.tenant_id, a.org_id, a.code, a.name, a.status, a.lifecycle_status, COALESCE(vp.plate_no, '')
		FROM assets a
		JOIN asset_types at ON at.id = a.asset_type_id
		LEFT JOIN vehicle_profiles vp ON vp.asset_id = a.id
		WHERE a.tenant_id = $1 AND a.id = $2 AND at.code = 'vehicle' AND a.status <> 'archived'`,
		tenantID, assetID,
	).Scan(&asset.ID, &asset.TenantID, &asset.OrgID, &asset.Code, &asset.Name, &asset.Status, &asset.LifecycleStatus, &asset.PlateNo)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load command asset: %w", err)
	}
	return &asset, nil
}

func (r *pgCommandRepository) listAttempts(ctx context.Context, tenantID uuid.UUID, commandID uuid.UUID) ([]AssetCommandAttempt, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, command_id, attempt_no, COALESCE(gateway_id, ''), COALESCE(protocol, ''),
		       COALESCE(protocol_command, ''), COALESCE(correlation_id, ''), status, request_payload,
		       COALESCE(error_message, ''), sent_at, created_at
		FROM asset_command_attempts
		WHERE tenant_id = $1 AND command_id = $2
		ORDER BY attempt_no DESC`, tenantID, commandID)
	if err != nil {
		return nil, fmt.Errorf("list asset command attempts: %w", err)
	}
	defer rows.Close()
	items := []AssetCommandAttempt{}
	for rows.Next() {
		var item AssetCommandAttempt
		var payload []byte
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CommandID, &item.AttemptNo, &item.GatewayID, &item.Protocol, &item.ProtocolCommand, &item.CorrelationID, &item.Status, &payload, &item.ErrorMessage, &item.SentAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.RequestPayload = decodeJSONMap(payload)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *pgCommandRepository) listResponses(ctx context.Context, tenantID uuid.UUID, commandID uuid.UUID) ([]AssetCommandResponse, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, command_id, attempt_id, response_type, status, success, response_payload,
		       COALESCE(failure_reason, ''), received_at, created_at
		FROM asset_command_responses
		WHERE tenant_id = $1 AND command_id = $2
		ORDER BY received_at DESC`, tenantID, commandID)
	if err != nil {
		return nil, fmt.Errorf("list asset command responses: %w", err)
	}
	defer rows.Close()
	items := []AssetCommandResponse{}
	for rows.Next() {
		var item AssetCommandResponse
		var payload []byte
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CommandID, &item.AttemptID, &item.ResponseType, &item.Status, &item.Success, &payload, &item.FailureReason, &item.ReceivedAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.ResponsePayload = decodeJSONMap(payload)
		items = append(items, item)
	}
	return items, rows.Err()
}

func buildCommandWhere(tenantID uuid.UUID, filter CommandListFilter, scope *AccountScope) (string, []any) {
	args := []any{tenantID}
	where := ` WHERE c.tenant_id = $1`
	if scope == nil || !scope.HasBusinessScope() {
		where += ` AND FALSE`
		return where, args
	}
	if !scope.HasTenantScope {
		scopeConditions := []string{}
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
	if filter.AssetID != nil {
		args = append(args, *filter.AssetID)
		where += fmt.Sprintf(` AND c.asset_id = $%d`, len(args))
	}
	if filter.DeviceID != nil {
		args = append(args, *filter.DeviceID)
		where += fmt.Sprintf(` AND c.device_id = $%d`, len(args))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(` AND c.status = $%d`, len(args))
	}
	if filter.CommandType != "" {
		args = append(args, filter.CommandType)
		where += fmt.Sprintf(` AND c.command_type = $%d`, len(args))
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		where += fmt.Sprintf(` AND (
			LOWER(COALESCE(a.name, '')) LIKE $%d
			OR LOWER(COALESCE(a.code, '')) LIKE $%d
			OR LOWER(COALESCE(d.name, '')) LIKE $%d
			OR LOWER(COALESCE(identity.raw_value, '')) LIKE $%d
			OR LOWER(c.command_type) LIKE $%d
			OR c.id::text LIKE $%d
			OR c.asset_id::text LIKE $%d
			OR c.device_id::text LIKE $%d
		)`, len(args), len(args), len(args), len(args), len(args), len(args), len(args), len(args))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		where += fmt.Sprintf(` AND c.created_at >= $%d`, len(args))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		where += fmt.Sprintf(` AND c.created_at <= $%d`, len(args))
	}
	return where, args
}

func commandSelect() string {
	return `
		SELECT c.id, c.tenant_id, c.asset_id, COALESCE(a.code, ''), COALESCE(a.name, ''),
		       c.device_id, COALESCE(d.name, ''), COALESCE(identity.raw_value, ''), c.command_type, c.status, c.params, c.result,
		       COALESCE(c.failure_reason, ''), COALESCE(c.protocol, ''), COALESCE(c.protocol_command, ''),
		       COALESCE(c.correlation_id, ''), COALESCE(c.client_request_id, ''), c.created_by,
		       c.queued_at, c.sent_at, c.acknowledged_at, c.completed_at, c.expires_at, c.created_at, c.updated_at` + commandFrom()
}

func commandFrom() string {
	return `
		FROM asset_commands c
		JOIN assets a ON a.id = c.asset_id AND a.tenant_id = c.tenant_id
		JOIN devices d ON d.id = c.device_id AND d.tenant_id = c.tenant_id
		LEFT JOIN LATERAL (
			SELECT raw_value
			FROM device_identities identity
			WHERE identity.tenant_id = d.tenant_id
			  AND identity.device_id = d.id
			  AND identity.status NOT IN ('released', 'blocked')
			  AND (
				  (COALESCE(c.protocol, d.protocol_hint, '') IN ('jtt808', 'jtt1078') AND identity.protocol = COALESCE(c.protocol, d.protocol_hint, '') AND identity.identity_type IN ('terminal_id', 'phone', 'msisdn'))
				  OR identity.identity_type IN ('imei', 'vendor_device_id')
			  )
			ORDER BY
			  CASE identity.identity_type
			    WHEN 'terminal_id' THEN 0
			    WHEN 'phone' THEN 1
			    WHEN 'msisdn' THEN 2
			    WHEN 'imei' THEN 3
			    ELSE 4
			  END,
			  identity.created_at DESC
			LIMIT 1
		) identity ON TRUE`
}

func scanCommandRows(rows *sql.Rows) ([]AssetCommand, error) {
	items := []AssetCommand{}
	for rows.Next() {
		item, err := scanCommandRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func scanCommandRow(scanner interface{ Scan(dest ...any) error }) (*AssetCommand, error) {
	var item AssetCommand
	var params, result []byte
	err := scanner.Scan(
		&item.ID, &item.TenantID, &item.AssetID, &item.AssetCode, &item.AssetName,
		&item.DeviceID, &item.DeviceName, &item.ProtocolDeviceID, &item.CommandType, &item.Status, &params, &result,
		&item.FailureReason, &item.Protocol, &item.ProtocolCommand, &item.CorrelationID, &item.ClientRequestID, &item.CreatedBy,
		&item.QueuedAt, &item.SentAt, &item.AcknowledgedAt, &item.CompletedAt, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	item.Params = decodeJSONMap(params)
	item.Result = decodeJSONMap(result)
	return &item, nil
}

func decodeJSONMap(raw []byte) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func supportsRequestLocationOnce(protocol, deviceType string) bool {
	switch protocol {
	case "jtt808":
		return true
	}
	_ = deviceType
	return false
}

func isSupportedAssetCommand(commandType string) bool {
	switch commandType {
	case CommandTypeRequestLocationOnce, CommandTypeSetPositionReportInterval, CommandTypeStartLiveVideo, CommandTypeStopLiveVideo:
		return true
	default:
		return false
	}
}

func protocolCommandName(commandType, protocol string) string {
	if protocol == "jtt808" {
		switch commandType {
		case CommandTypeRequestLocationOnce:
			return "jtt808.position_query"
		case CommandTypeSetPositionReportInterval:
			return "jtt808.set_position_report_interval"
		}
	}
	if protocol == "jtt1078" && commandType == CommandTypeStartLiveVideo {
		return "jtt1078.realtime_av_request"
	}
	if protocol == "jtt1078" && commandType == CommandTypeStopLiveVideo {
		return "jtt1078.realtime_av_control"
	}
	return protocol + "." + commandType
}

func normalizeCommandParams(commandType string, params map[string]any) (map[string]any, error) {
	switch commandType {
	case CommandTypeRequestLocationOnce:
		return map[string]any{}, nil
	case CommandTypeSetPositionReportInterval:
		seconds, ok := numericParamAsInt(params["interval_seconds"])
		if !ok || seconds < 5 || seconds > 3600 {
			return nil, ErrInvalidArgument
		}
		return map[string]any{"interval_seconds": seconds}, nil
	case CommandTypeStartLiveVideo:
		channelID, ok := numericParamAsInt(params["channel_id"])
		if !ok || channelID < 1 || channelID > 255 {
			channelID = 1
		}
		avType, ok := numericParamAsInt(params["av_type"])
		if !ok || avType < 0 || avType > 255 {
			avType = 2
		}
		streamType, ok := numericParamAsInt(params["stream_type"])
		if !ok || streamType < 0 || streamType > 255 {
			streamType = 0
		}
		channelNo := strings.TrimSpace(stringParam(params, "channel_no"))
		if channelNo == "" {
			channelNo = fmt.Sprintf("CH%d", channelID)
		}
		start := time.Now().UTC()
		end := start.Add(5 * time.Minute)
		return map[string]any{
			"channel_id":  channelID,
			"channel_no":  channelNo,
			"av_type":     avType,
			"stream_type": streamType,
			"start_time":  start.Format("2006-01-02 15:04:05"),
			"end_time":    end.Format("2006-01-02 15:04:05"),
		}, nil
	case CommandTypeStopLiveVideo:
		channelID, ok := numericParamAsInt(params["channel_id"])
		if !ok || channelID < 1 || channelID > 255 {
			channelID = 1
		}
		streamType, ok := numericParamAsInt(params["stream_type"])
		if !ok || streamType < 0 || streamType > 255 {
			streamType = 0
		}
		channelNo := strings.TrimSpace(stringParam(params, "channel_no"))
		if channelNo == "" {
			channelNo = fmt.Sprintf("CH%d", channelID)
		}
		sourceStreamID := strings.TrimSpace(stringParam(params, "source_stream_id"))
		if _, err := uuid.Parse(sourceStreamID); err != nil {
			return nil, ErrInvalidArgument
		}
		return map[string]any{
			"channel_id":       channelID,
			"channel_no":       channelNo,
			"control_type":     0,
			"stream_type":      streamType,
			"source_stream_id": sourceStreamID,
		}, nil
	default:
		return nil, ErrInvalidArgument
	}
}

func numericParamAsInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		if v != float64(int(v)) {
			return 0, false
		}
		return int(v), true
	case json.Number:
		i, err := v.Int64()
		return int(i), err == nil
	default:
		return 0, false
	}
}

func stringParam(params map[string]any, key string) string {
	value, ok := params[key]
	if !ok || value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

func intParamDefault(params map[string]any, key string, fallback int) int {
	value, ok := numericParamAsInt(params[key])
	if !ok {
		return fallback
	}
	return value
}

func canCancelCommand(status string) bool {
	switch status {
	case "queued", "dispatching", "sent", "acknowledged":
		return true
	default:
		return false
	}
}

func canRetryCommand(status string) bool {
	switch status {
	case "failed", "timeout":
		return true
	default:
		return false
	}
}
