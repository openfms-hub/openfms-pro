package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/core/commandbus"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type commandDispatcher interface {
	PublishCommandDispatch(ctx context.Context, msg commandbus.DispatchMessage) error
}

type CommandHandler struct {
	repos      *repository.Repositories
	msgs       *auth.MessageStore
	dispatcher commandDispatcher
}

func NewCommandHandler(repos *repository.Repositories, msgs *auth.MessageStore, dispatcher commandDispatcher) *CommandHandler {
	return &CommandHandler{repos: repos, msgs: msgs, dispatcher: dispatcher}
}

type createAssetCommandRequest struct {
	CommandType     string         `json:"command_type"`
	DeviceID        string         `json:"device_id"`
	Params          map[string]any `json:"params"`
	ClientRequestID string         `json:"client_request_id"`
}

type cancelCommandRequest struct {
	Reason string `json:"reason"`
}

func (h *CommandHandler) AvailableForAsset(w http.ResponseWriter, r *http.Request) {
	tenantID, claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	items, err := h.repos.Commands.AvailableForAsset(r.Context(), tenantID, assetID, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newAvailableCommandResponses(items))
}

func (h *CommandHandler) CreateForAsset(w http.ResponseWriter, r *http.Request) {
	tenantID, claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset ID")
		return
	}
	var req createAssetCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	if req.CommandType == "" {
		req.CommandType = repository.CommandTypeRequestLocationOnce
	}
	var deviceID *uuid.UUID
	if req.DeviceID != "" {
		parsed, err := uuid.Parse(req.DeviceID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
			return
		}
		deviceID = &parsed
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	actorID, _ := uuid.Parse(claims.UserID)
	command, err := h.repos.Commands.Create(r.Context(), repository.CommandCreateInput{
		TenantID:        tenantID,
		AssetID:         assetID,
		DeviceID:        deviceID,
		CommandType:     req.CommandType,
		Params:          req.Params,
		ClientRequestID: req.ClientRequestID,
		CreatedBy:       &actorID,
	}, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	command, err = h.dispatchCommand(r.Context(), tenantID, command, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "command.create", "asset_command", command.ID, nil, commandAuditMap(command), map[string]any{
		"asset_id":     command.AssetID.String(),
		"device_id":    command.DeviceID.String(),
		"command_type": command.CommandType,
		"params":       command.Params,
		"status":       command.Status,
	})
	middleware.JSON(w, http.StatusCreated, newAssetCommandResponse(command))
}

func (h *CommandHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	page, ok := parsePageRequest(w, r)
	if !ok {
		return
	}
	filter, ok := parseCommandListFilter(w, r, page)
	if !ok {
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	result, err := h.repos.Commands.List(r.Context(), tenantID, filter, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newAssetCommandResponses(result.Items), result.Pagination))
}

func (h *CommandHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	commandID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid command ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	command, err := h.repos.Commands.GetByID(r.Context(), tenantID, commandID, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newAssetCommandResponse(command))
}

func (h *CommandHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	tenantID, claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	commandID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid command ID")
		return
	}
	var req cancelCommandRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	before, _ := h.repos.Commands.GetByID(r.Context(), tenantID, commandID, scope)
	command, err := h.repos.Commands.Cancel(r.Context(), tenantID, commandID, req.Reason, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "command.cancel", "asset_command", command.ID, commandAuditMap(before), commandAuditMap(command), map[string]any{
		"asset_id":        command.AssetID.String(),
		"device_id":       command.DeviceID.String(),
		"command_type":    command.CommandType,
		"previous_status": statusOfCommand(before),
		"next_status":     command.Status,
		"reason":          req.Reason,
	})
	middleware.JSON(w, http.StatusOK, newAssetCommandResponse(command))
}

func (h *CommandHandler) Retry(w http.ResponseWriter, r *http.Request) {
	tenantID, claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	commandID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid command ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	before, _ := h.repos.Commands.GetByID(r.Context(), tenantID, commandID, scope)
	command, err := h.repos.Commands.PrepareRetry(r.Context(), tenantID, commandID, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	command, err = h.dispatchCommand(r.Context(), tenantID, command, scope)
	if err != nil {
		h.writeCommandError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "command.retry", "asset_command", command.ID, commandAuditMap(before), commandAuditMap(command), map[string]any{
		"asset_id":        command.AssetID.String(),
		"device_id":       command.DeviceID.String(),
		"command_type":    command.CommandType,
		"previous_status": statusOfCommand(before),
		"next_status":     command.Status,
	})
	middleware.JSON(w, http.StatusOK, newAssetCommandResponse(command))
}

func (h *CommandHandler) dispatchCommand(ctx context.Context, tenantID uuid.UUID, command *repository.AssetCommand, scope *repository.AccountScope) (*repository.AssetCommand, error) {
	if h.dispatcher == nil {
		return nil, fmt.Errorf("command dispatcher is unavailable")
	}
	if command.ProtocolDeviceID == "" {
		return nil, repository.ErrCommandUnavailable
	}
	attempt, err := h.repos.Commands.RecordAttempt(ctx, repository.CommandAttemptInput{
		TenantID:        tenantID,
		CommandID:       command.ID,
		AttemptNo:       0,
		GatewayID:       "gateway",
		Protocol:        command.Protocol,
		ProtocolCommand: command.ProtocolCommand,
		CorrelationID:   command.CorrelationID,
		Status:          "dispatching",
		RequestPayload: map[string]any{
			"command_type":       command.CommandType,
			"asset_id":           command.AssetID.String(),
			"device_id":          command.DeviceID.String(),
			"protocol_device_id": command.ProtocolDeviceID,
			"params":             command.Params,
		},
	})
	if err != nil {
		return nil, err
	}
	if err := h.repos.Commands.MarkStatus(ctx, tenantID, command.ID, "dispatching", map[string]any{"dispatch": "published"}, ""); err != nil {
		return nil, err
	}
	msg := commandbus.DispatchMessage{
		TenantID:         tenantID.String(),
		CommandID:        command.ID.String(),
		AttemptID:        attempt.ID.String(),
		AssetID:          command.AssetID.String(),
		DeviceID:         command.DeviceID.String(),
		Protocol:         command.Protocol,
		ProtocolDeviceID: command.ProtocolDeviceID,
		CommandType:      command.CommandType,
		ProtocolCommand:  command.ProtocolCommand,
		CorrelationID:    command.CorrelationID,
		Params:           command.Params,
		CreatedAt:        time.Now().UTC(),
	}
	if err := h.dispatcher.PublishCommandDispatch(ctx, msg); err != nil {
		_ = h.repos.Commands.MarkStatus(ctx, tenantID, command.ID, "failed", map[string]any{"dispatch": "publish_failed"}, err.Error())
		return nil, err
	}
	return h.repos.Commands.GetByID(ctx, tenantID, command.ID, scope)
}

func (h *CommandHandler) claims(w http.ResponseWriter, r *http.Request) (uuid.UUID, *auth.Claims, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return uuid.Nil, nil, false
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, nil, false
	}
	return tenantID, claims, true
}

func (h *CommandHandler) resolveAccountScope(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID, rawAccountID string) (*repository.AccountScope, bool) {
	accountID, err := uuid.Parse(rawAccountID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return nil, false
	}
	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, accountID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve account scope")
		return nil, false
	}
	return scope, true
}

func (h *CommandHandler) writeCommandError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Command resource not found")
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "command.invalid_request", "Invalid command request")
	case errors.Is(err, repository.ErrCommandUnavailable):
		middleware.JSONError(w, http.StatusBadRequest, "command.unavailable", "No available device can execute this command")
	case errors.Is(err, repository.ErrInvalidCommandStatus):
		middleware.JSONError(w, http.StatusConflict, "command.invalid_status", "The command cannot transition from its current status")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Command operation failed")
	}
}

func parseCommandListFilter(w http.ResponseWriter, r *http.Request, page repository.PageRequest) (repository.CommandListFilter, bool) {
	values := r.URL.Query()
	filter := repository.CommandListFilter{
		Status:      values.Get("status"),
		CommandType: values.Get("command_type"),
		Keyword:     values.Get("keyword"),
		Page:        page,
	}
	if raw := values.Get("from"); raw != "" {
		from, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid from time")
			return repository.CommandListFilter{}, false
		}
		filter.From = &from
	}
	if raw := values.Get("to"); raw != "" {
		to, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid to time")
			return repository.CommandListFilter{}, false
		}
		filter.To = &to
	}
	if raw := values.Get("asset_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid asset ID")
			return repository.CommandListFilter{}, false
		}
		filter.AssetID = &id
	}
	if raw := values.Get("device_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid device ID")
			return repository.CommandListFilter{}, false
		}
		filter.DeviceID = &id
	}
	return filter, true
}

type availableCommandResponse struct {
	CommandType       string `json:"command_type"`
	Label             string `json:"label"`
	DeviceID          string `json:"device_id"`
	DeviceName        string `json:"device_name"`
	DeviceProtocol    string `json:"device_protocol"`
	ProtocolDeviceID  string `json:"protocol_device_id,omitempty"`
	BindingRole       string `json:"binding_role"`
	UnavailableReason string `json:"unavailable_reason,omitempty"`
}

type assetCommandResponse struct {
	ID               string                   `json:"id"`
	TenantID         string                   `json:"tenant_id"`
	AssetID          string                   `json:"asset_id"`
	AssetCode        string                   `json:"asset_code"`
	AssetName        string                   `json:"asset_name"`
	DeviceID         string                   `json:"device_id"`
	DeviceName       string                   `json:"device_name"`
	ProtocolDeviceID string                   `json:"protocol_device_id,omitempty"`
	CommandType      string                   `json:"command_type"`
	Status           string                   `json:"status"`
	Params           map[string]any           `json:"params"`
	Result           map[string]any           `json:"result"`
	FailureReason    string                   `json:"failure_reason,omitempty"`
	Protocol         string                   `json:"protocol"`
	ProtocolCommand  string                   `json:"protocol_command"`
	CorrelationID    string                   `json:"correlation_id"`
	ClientRequestID  string                   `json:"client_request_id,omitempty"`
	CreatedBy        *string                  `json:"created_by,omitempty"`
	QueuedAt         time.Time                `json:"queued_at"`
	SentAt           *time.Time               `json:"sent_at,omitempty"`
	AcknowledgedAt   *time.Time               `json:"acknowledged_at,omitempty"`
	CompletedAt      *time.Time               `json:"completed_at,omitempty"`
	ExpiresAt        *time.Time               `json:"expires_at,omitempty"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
	Attempts         []commandAttemptResponse `json:"attempts,omitempty"`
	Responses        []commandReplyResponse   `json:"responses,omitempty"`
	LiveStream       *mediaStreamResponse     `json:"live_stream,omitempty"`
}

type mediaStreamResponse struct {
	ID            string         `json:"id"`
	AssetID       *string        `json:"asset_id,omitempty"`
	DeviceID      string         `json:"device_id"`
	ChannelID     *string        `json:"channel_id,omitempty"`
	ChannelNo     string         `json:"channel_no"`
	CommandID     *string        `json:"command_id,omitempty"`
	StopCommandID *string        `json:"stop_command_id,omitempty"`
	RequestedBy   *string        `json:"requested_by,omitempty"`
	StreamURL     string         `json:"stream_url,omitempty"`
	Status        string         `json:"status"`
	StartedAt     *time.Time     `json:"started_at,omitempty"`
	EndedAt       *time.Time     `json:"ended_at,omitempty"`
	ExpiresAt     *time.Time     `json:"expires_at,omitempty"`
	FailureReason string         `json:"failure_reason,omitempty"`
	Metadata      map[string]any `json:"metadata"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type commandAttemptResponse struct {
	ID              string         `json:"id"`
	AttemptNo       int            `json:"attempt_no"`
	GatewayID       string         `json:"gateway_id"`
	Protocol        string         `json:"protocol"`
	ProtocolCommand string         `json:"protocol_command"`
	CorrelationID   string         `json:"correlation_id"`
	Status          string         `json:"status"`
	RequestPayload  map[string]any `json:"request_payload"`
	ErrorMessage    string         `json:"error_message,omitempty"`
	SentAt          time.Time      `json:"sent_at"`
}

type commandReplyResponse struct {
	ID              string         `json:"id"`
	AttemptID       *string        `json:"attempt_id,omitempty"`
	ResponseType    string         `json:"response_type"`
	Status          string         `json:"status"`
	Success         bool           `json:"success"`
	ResponsePayload map[string]any `json:"response_payload"`
	FailureReason   string         `json:"failure_reason,omitempty"`
	ReceivedAt      time.Time      `json:"received_at"`
}

func newAvailableCommandResponses(items []repository.AvailableAssetCommand) []availableCommandResponse {
	out := make([]availableCommandResponse, 0, len(items))
	for _, item := range items {
		out = append(out, availableCommandResponse{
			CommandType:       item.CommandType,
			Label:             item.Label,
			DeviceID:          item.DeviceID.String(),
			DeviceName:        item.DeviceName,
			DeviceProtocol:    item.DeviceProtocol,
			ProtocolDeviceID:  item.ProtocolDeviceID,
			BindingRole:       item.BindingRole,
			UnavailableReason: item.UnavailableReason,
		})
	}
	return out
}

func newAssetCommandResponses(items []repository.AssetCommand) []assetCommandResponse {
	out := make([]assetCommandResponse, 0, len(items))
	for i := range items {
		out = append(out, newAssetCommandResponse(&items[i]))
	}
	return out
}

func newAssetCommandResponse(command *repository.AssetCommand) assetCommandResponse {
	var createdBy *string
	if command.CreatedBy != nil {
		id := command.CreatedBy.String()
		createdBy = &id
	}
	return assetCommandResponse{
		ID:               command.ID.String(),
		TenantID:         command.TenantID.String(),
		AssetID:          command.AssetID.String(),
		AssetCode:        command.AssetCode,
		AssetName:        command.AssetName,
		DeviceID:         command.DeviceID.String(),
		DeviceName:       command.DeviceName,
		ProtocolDeviceID: command.ProtocolDeviceID,
		CommandType:      command.CommandType,
		Status:           command.Status,
		Params:           command.Params,
		Result:           command.Result,
		FailureReason:    command.FailureReason,
		Protocol:         command.Protocol,
		ProtocolCommand:  command.ProtocolCommand,
		CorrelationID:    command.CorrelationID,
		ClientRequestID:  command.ClientRequestID,
		CreatedBy:        createdBy,
		QueuedAt:         command.QueuedAt,
		SentAt:           command.SentAt,
		AcknowledgedAt:   command.AcknowledgedAt,
		CompletedAt:      command.CompletedAt,
		ExpiresAt:        command.ExpiresAt,
		CreatedAt:        command.CreatedAt,
		UpdatedAt:        command.UpdatedAt,
		Attempts:         newCommandAttemptResponses(command.Attempts),
		Responses:        newCommandReplyResponses(command.Responses),
		LiveStream:       newMediaStreamResponse(command.LiveStream),
	}
}

func newMediaStreamResponse(stream *repository.MediaStreamSession) *mediaStreamResponse {
	if stream == nil {
		return nil
	}
	var assetID, channelID, commandID, stopCommandID, requestedBy *string
	if stream.AssetID != nil {
		id := stream.AssetID.String()
		assetID = &id
	}
	if stream.ChannelID != nil {
		id := stream.ChannelID.String()
		channelID = &id
	}
	if stream.CommandID != nil {
		id := stream.CommandID.String()
		commandID = &id
	}
	if stream.StopCommandID != nil {
		id := stream.StopCommandID.String()
		stopCommandID = &id
	}
	if stream.RequestedBy != nil {
		id := stream.RequestedBy.String()
		requestedBy = &id
	}
	return &mediaStreamResponse{
		ID:            stream.ID.String(),
		AssetID:       assetID,
		DeviceID:      stream.DeviceID.String(),
		ChannelID:     channelID,
		ChannelNo:     stream.ChannelNo,
		CommandID:     commandID,
		StopCommandID: stopCommandID,
		RequestedBy:   requestedBy,
		StreamURL:     stream.StreamURL,
		Status:        stream.Status,
		StartedAt:     stream.StartedAt,
		EndedAt:       stream.EndedAt,
		ExpiresAt:     stream.ExpiresAt,
		FailureReason: stream.FailureReason,
		Metadata:      stream.Metadata,
		CreatedAt:     stream.CreatedAt,
		UpdatedAt:     stream.UpdatedAt,
	}
}

func newCommandAttemptResponses(items []repository.AssetCommandAttempt) []commandAttemptResponse {
	out := make([]commandAttemptResponse, 0, len(items))
	for _, item := range items {
		out = append(out, commandAttemptResponse{
			ID:              item.ID.String(),
			AttemptNo:       item.AttemptNo,
			GatewayID:       item.GatewayID,
			Protocol:        item.Protocol,
			ProtocolCommand: item.ProtocolCommand,
			CorrelationID:   item.CorrelationID,
			Status:          item.Status,
			RequestPayload:  item.RequestPayload,
			ErrorMessage:    item.ErrorMessage,
			SentAt:          item.SentAt,
		})
	}
	return out
}

func newCommandReplyResponses(items []repository.AssetCommandResponse) []commandReplyResponse {
	out := make([]commandReplyResponse, 0, len(items))
	for _, item := range items {
		var attemptID *string
		if item.AttemptID != nil {
			id := item.AttemptID.String()
			attemptID = &id
		}
		out = append(out, commandReplyResponse{
			ID:              item.ID.String(),
			AttemptID:       attemptID,
			ResponseType:    item.ResponseType,
			Status:          item.Status,
			Success:         item.Success,
			ResponsePayload: item.ResponsePayload,
			FailureReason:   item.FailureReason,
			ReceivedAt:      item.ReceivedAt,
		})
	}
	return out
}

func commandAuditMap(command *repository.AssetCommand) map[string]any {
	if command == nil {
		return nil
	}
	return map[string]any{
		"id":               command.ID.String(),
		"asset_id":         command.AssetID.String(),
		"device_id":        command.DeviceID.String(),
		"command_type":     command.CommandType,
		"status":           command.Status,
		"protocol":         command.Protocol,
		"protocol_command": command.ProtocolCommand,
	}
}

func statusOfCommand(command *repository.AssetCommand) string {
	if command == nil {
		return ""
	}
	return command.Status
}
