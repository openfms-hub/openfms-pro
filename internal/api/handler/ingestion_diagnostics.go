package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type IngestionDiagnosticsHandler struct {
	repos *repository.Repositories
}

func NewIngestionDiagnosticsHandler(repos *repository.Repositories) *IngestionDiagnosticsHandler {
	return &IngestionDiagnosticsHandler{repos: repos}
}

var ingestionDiagnosticListSorts = []string{"last_seen_at:desc", "last_seen_at:asc", "protocol:asc", "status:asc"}

type ingestionDiagnosticResponse struct {
	Kind               string         `json:"kind"`
	DeviceID           *uuid.UUID     `json:"device_id,omitempty"`
	UnknownDeviceID    *uuid.UUID     `json:"unknown_device_id,omitempty"`
	DeviceName         string         `json:"device_name"`
	ModelCode          string         `json:"model_code,omitempty"`
	DeviceType         string         `json:"device_type,omitempty"`
	CapabilitySummary  []string       `json:"capability_summary,omitempty"`
	AssetID            *uuid.UUID     `json:"asset_id,omitempty"`
	AssetName          string         `json:"asset_name"`
	AssetCode          string         `json:"asset_code"`
	Protocol           string         `json:"protocol"`
	ProtocolIdentity   string         `json:"protocol_identity"`
	IdentityType       string         `json:"identity_type"`
	ConnectionStatus   string         `json:"connection_status"`
	DiagnosticStatus   string         `json:"diagnostic_status"`
	DiagnosticStatuses []string       `json:"diagnostic_statuses"`
	LastSeenAt         any            `json:"last_seen_at,omitempty"`
	LastTelemetryAt    any            `json:"last_telemetry_at,omitempty"`
	LastReceivedAt     any            `json:"last_received_at,omitempty"`
	LastCommandType    string         `json:"last_command_type"`
	LastCommandStatus  string         `json:"last_command_status"`
	LastCommandFailure string         `json:"last_command_failure"`
	LastCommandAt      any            `json:"last_command_at,omitempty"`
	LastAlertType      string         `json:"last_alert_type"`
	LastAlertStatus    string         `json:"last_alert_status"`
	OpenAlertCount     int            `json:"open_alert_count"`
	MediaChannelCount  int            `json:"media_channel_count"`
	LiveStreamStatus   string         `json:"live_stream_status"`
	FirstSeenAt        any            `json:"first_seen_at,omitempty"`
	SeenCount          int64          `json:"seen_count"`
	SamplePayload      map[string]any `json:"sample_payload,omitempty"`
}

func (h *IngestionDiagnosticsHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{
		DefaultSort:  "last_seen_at:desc",
		AllowedSorts: ingestionDiagnosticListSorts,
	})
	if !ok {
		return
	}
	if !scope.CanUseOrganizationFilter(query.OrganizationID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
		return
	}
	filter := repository.IngestionDiagnosticFilter{
		OrganizationID: query.OrganizationID,
		Keyword:        query.Keyword,
		Protocol:       r.URL.Query().Get("protocol"),
		Status:         query.Status,
		Sort:           query.Sort,
		Page:           query.Page,
	}
	result, err := h.repos.Ingestion.List(r.Context(), tenantID, filter, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list ingestion diagnostics")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newIngestionDiagnosticResponses(result.Items), result.Pagination))
}

func newIngestionDiagnosticResponses(items []*repository.IngestionDiagnosticItem) []ingestionDiagnosticResponse {
	out := make([]ingestionDiagnosticResponse, 0, len(items))
	for _, item := range items {
		payload := map[string]any{}
		if len(item.SamplePayload) > 0 {
			_ = json.Unmarshal(item.SamplePayload, &payload)
		}
		out = append(out, ingestionDiagnosticResponse{
			Kind:               item.Kind,
			DeviceID:           item.DeviceID,
			UnknownDeviceID:    item.UnknownDeviceID,
			DeviceName:         item.DeviceName,
			ModelCode:          item.ModelCode,
			DeviceType:         item.DeviceType,
			CapabilitySummary:  item.CapabilitySummary,
			AssetID:            item.AssetID,
			AssetName:          item.AssetName,
			AssetCode:          item.AssetCode,
			Protocol:           item.Protocol,
			ProtocolIdentity:   item.ProtocolIdentity,
			IdentityType:       item.IdentityType,
			ConnectionStatus:   item.ConnectionStatus,
			DiagnosticStatus:   item.DiagnosticStatus,
			DiagnosticStatuses: item.DiagnosticStatuses,
			LastSeenAt:         item.LastSeenAt,
			LastTelemetryAt:    item.LastTelemetryAt,
			LastReceivedAt:     item.LastReceivedAt,
			LastCommandType:    item.LastCommandType,
			LastCommandStatus:  item.LastCommandStatus,
			LastCommandFailure: item.LastCommandFailure,
			LastCommandAt:      item.LastCommandAt,
			LastAlertType:      item.LastAlertType,
			LastAlertStatus:    item.LastAlertStatus,
			OpenAlertCount:     item.OpenAlertCount,
			MediaChannelCount:  item.MediaChannelCount,
			LiveStreamStatus:   item.LiveStreamStatus,
			FirstSeenAt:        item.FirstSeenAt,
			SeenCount:          item.SeenCount,
			SamplePayload:      payload,
		})
	}
	return out
}
