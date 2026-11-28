package handler

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type deviceResponse struct {
	ID                string                    `json:"id"`
	IMEI              string                    `json:"imei"`
	DeviceID          string                    `json:"device_id"`
	Phone             string                    `json:"phone"`
	Protocol          string                    `json:"protocol"`
	ProtocolHint      string                    `json:"protocol_hint"`
	ModelCode         string                    `json:"model_code"`
	DeviceType        string                    `json:"device_type"`
	SerialNo          string                    `json:"serial_no"`
	Name              string                    `json:"name"`
	Status            string                    `json:"status"`
	LifecycleStatus   string                    `json:"lifecycle_status"`
	VehicleID         *string                   `json:"vehicle_id"`
	TenantID          string                    `json:"tenant_id"`
	Identities        []deviceIdentityResponse  `json:"identities"`
	Components        []deviceComponentResponse `json:"components"`
	MediaChannels     []mediaChannelResponse    `json:"media_channels"`
	BoundAsset        *boundAssetResponse       `json:"bound_asset"`
	Runtime           runtimeSummaryResponse    `json:"runtime"`
	LatestTelemetry   *telemetryResponse        `json:"latest_telemetry"`
	LatestTelemetryAt *time.Time                `json:"latest_telemetry_at"`
	Diagnostics       deviceDiagnosticsResponse `json:"diagnostics"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
}

type deviceDiagnosticsResponse struct {
	PlatformDeviceID     string     `json:"platform_device_id"`
	PreferredProtocol    string     `json:"preferred_protocol"`
	ProtocolIdentity     string     `json:"protocol_identity"`
	ProtocolIdentityType string     `json:"protocol_identity_type"`
	OnlineStatus         string     `json:"online_status"`
	LastSeenAt           *time.Time `json:"last_seen_at"`
	LastTelemetryAt      *time.Time `json:"last_telemetry_at"`
	LastReceivedAt       *time.Time `json:"last_received_at"`
	LastCommandType      string     `json:"last_command_type"`
	LastCommandStatus    string     `json:"last_command_status"`
	LastCommandFailure   string     `json:"last_command_failure"`
	LastCommandAt        *time.Time `json:"last_command_at"`
}

type deviceIdentityResponse struct {
	ID              string `json:"id"`
	Protocol        string `json:"protocol"`
	IdentityType    string `json:"identity_type"`
	RawValue        string `json:"raw_value"`
	NormalizedValue string `json:"normalized_value"`
	Status          string `json:"status"`
}

type deviceComponentResponse struct {
	ID            string `json:"id"`
	ComponentType string `json:"component_type"`
	ChannelNo     string `json:"channel_no"`
	Name          string `json:"name"`
	SemanticType  string `json:"semantic_type"`
	BusType       string `json:"bus_type"`
	Direction     string `json:"direction"`
	Unit          string `json:"unit"`
	Status        string `json:"status"`
}

type boundAssetResponse struct {
	ID        string `json:"id"`
	AssetType string `json:"asset_type"`
	Code      string `json:"code"`
	Name      string `json:"name"`
}

type deviceVendorResponse struct {
	ID        string         `json:"id"`
	Code      string         `json:"code"`
	Name      string         `json:"name"`
	Status    string         `json:"status"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type deviceModelResponse struct {
	ID                 string               `json:"id"`
	Vendor             deviceVendorResponse `json:"vendor"`
	ModelCode          string               `json:"model_code"`
	Name               string               `json:"name"`
	DeviceType         string               `json:"device_type"`
	SupportedProtocols []string             `json:"supported_protocols"`
	Capabilities       map[string]any       `json:"capabilities"`
	Status             string               `json:"status"`
	Metadata           map[string]any       `json:"metadata,omitempty"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`
}

func newDeviceResponse(d *repository.Device) deviceResponse {
	return deviceResponse{
		ID:                d.ID.String(),
		IMEI:              d.IMEI,
		DeviceID:          firstNonEmpty(d.IMEI, d.SerialNo, d.ID.String()),
		Phone:             d.Phone,
		Protocol:          firstNonEmpty(d.Protocol, d.ProtocolHint),
		ProtocolHint:      d.ProtocolHint,
		ModelCode:         d.ModelCode,
		DeviceType:        d.DeviceType,
		SerialNo:          d.SerialNo,
		Name:              d.Name,
		Status:            d.Status,
		LifecycleStatus:   d.LifecycleStatus,
		VehicleID:         nil,
		TenantID:          d.TenantID,
		Identities:        newDeviceIdentityResponses(d.Identities),
		Components:        newDeviceComponentResponses(d.Components),
		MediaChannels:     newMediaChannelResponses(d.MediaChannels),
		BoundAsset:        newBoundAssetResponse(d.BoundAsset),
		Runtime:           newRuntimeSummaryResponse(d.Runtime),
		LatestTelemetry:   newOptionalTelemetryResponse(d.LatestTelemetry),
		LatestTelemetryAt: d.LatestTelemetryAt,
		Diagnostics:       newDeviceDiagnosticsResponse(d.Diagnostics),
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
	}
}

func newDeviceDiagnosticsResponse(d repository.DeviceDiagnostics) deviceDiagnosticsResponse {
	return deviceDiagnosticsResponse{
		PlatformDeviceID:     d.PlatformDeviceID,
		PreferredProtocol:    d.PreferredProtocol,
		ProtocolIdentity:     d.ProtocolIdentity,
		ProtocolIdentityType: d.ProtocolIdentityType,
		OnlineStatus:         d.OnlineStatus,
		LastSeenAt:           d.LastSeenAt,
		LastTelemetryAt:      d.LastTelemetryAt,
		LastReceivedAt:       d.LastReceivedAt,
		LastCommandType:      d.LastCommandType,
		LastCommandStatus:    d.LastCommandStatus,
		LastCommandFailure:   d.LastCommandFailure,
		LastCommandAt:        d.LastCommandAt,
	}
}

func newDeviceResponses(devices []*repository.Device) []deviceResponse {
	out := make([]deviceResponse, 0, len(devices))
	for _, d := range devices {
		out = append(out, newDeviceResponse(d))
	}
	return out
}

func newDeviceVendorResponse(v repository.DeviceVendor) deviceVendorResponse {
	return deviceVendorResponse{
		ID:        v.ID.String(),
		Code:      v.Code,
		Name:      v.Name,
		Status:    v.Status,
		Metadata:  v.Metadata,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
}

func newDeviceVendorResponses(vendors []repository.DeviceVendor) []deviceVendorResponse {
	out := make([]deviceVendorResponse, 0, len(vendors))
	for _, vendor := range vendors {
		out = append(out, newDeviceVendorResponse(vendor))
	}
	return out
}

func newDeviceModelResponse(m repository.DeviceModel) deviceModelResponse {
	return deviceModelResponse{
		ID:                 m.ID.String(),
		Vendor:             newDeviceVendorResponse(m.Vendor),
		ModelCode:          m.ModelCode,
		Name:               m.Name,
		DeviceType:         m.DeviceType,
		SupportedProtocols: m.SupportedProtocols,
		Capabilities:       m.Capabilities,
		Status:             m.Status,
		Metadata:           m.Metadata,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

func newDeviceModelResponses(models []repository.DeviceModel) []deviceModelResponse {
	out := make([]deviceModelResponse, 0, len(models))
	for _, model := range models {
		out = append(out, newDeviceModelResponse(model))
	}
	return out
}

func newDeviceIdentityResponses(identities []*repository.DeviceIdentity) []deviceIdentityResponse {
	out := make([]deviceIdentityResponse, 0, len(identities))
	for _, identity := range identities {
		out = append(out, deviceIdentityResponse{
			ID:              identity.ID.String(),
			Protocol:        identity.Protocol,
			IdentityType:    identity.IdentityType,
			RawValue:        identity.RawValue,
			NormalizedValue: identity.NormalizedValue,
			Status:          identity.Status,
		})
	}
	return out
}

func newDeviceComponentResponses(components []*repository.DeviceComponent) []deviceComponentResponse {
	out := make([]deviceComponentResponse, 0, len(components))
	for _, component := range components {
		out = append(out, deviceComponentResponse{
			ID:            component.ID.String(),
			ComponentType: component.ComponentType,
			ChannelNo:     component.ChannelNo,
			Name:          component.Name,
			SemanticType:  component.SemanticType,
			BusType:       component.BusType,
			Direction:     component.Direction,
			Unit:          component.Unit,
			Status:        component.Status,
		})
	}
	return out
}

func newMediaChannelResponses(channels []*repository.MediaChannel) []mediaChannelResponse {
	out := make([]mediaChannelResponse, 0, len(channels))
	for _, channel := range channels {
		if response := newMediaChannelResponse(channel); response != nil {
			out = append(out, *response)
		}
	}
	return out
}

func newBoundAssetResponse(asset *repository.BoundAssetSummary) *boundAssetResponse {
	if asset == nil {
		return nil
	}
	return &boundAssetResponse{
		ID:        asset.ID.String(),
		AssetType: asset.AssetType,
		Code:      asset.Code,
		Name:      asset.Name,
	}
}

type fleetResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TenantID    string    `json:"tenant_id"`
	Code        string    `json:"code,omitempty"`
	Path        string    `json:"path,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func newFleetResponse(f *repository.Fleet) fleetResponse {
	return fleetResponse{
		ID:          f.ID.String(),
		Name:        f.Name,
		Description: f.Description,
		TenantID:    f.TenantID,
		Code:        f.Code,
		Path:        f.Path,
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
}

func newFleetResponses(fleets []*repository.Fleet) []fleetResponse {
	out := make([]fleetResponse, 0, len(fleets))
	for _, f := range fleets {
		out = append(out, newFleetResponse(f))
	}
	return out
}

type vehicleResponse struct {
	ID              string    `json:"id"`
	DeviceID        *string   `json:"device_id"`
	Plate           string    `json:"plate"`
	PlateNo         string    `json:"plate_no"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Model           string    `json:"model"`
	VIN             string    `json:"vin"`
	Brand           string    `json:"brand"`
	Color           string    `json:"color"`
	Year            int       `json:"year"`
	FleetID         *string   `json:"fleet_id"`
	OrgID           *string   `json:"org_id"`
	TenantID        string    `json:"tenant_id"`
	Status          string    `json:"status"`
	LifecycleStatus string    `json:"lifecycle_status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func newVehicleResponse(v *repository.Vehicle) vehicleResponse {
	var deviceID *string
	if v.DeviceID != nil {
		s := v.DeviceID.String()
		deviceID = &s
	}
	var fleetID *string
	if v.FleetID != nil {
		s := v.FleetID.String()
		fleetID = &s
	}
	return vehicleResponse{
		ID:              v.ID.String(),
		DeviceID:        deviceID,
		Plate:           v.Plate,
		PlateNo:         v.Plate,
		Code:            v.Code,
		Name:            v.Name,
		Model:           v.Model,
		VIN:             v.VIN,
		Brand:           v.Brand,
		Color:           v.Color,
		Year:            0,
		FleetID:         fleetID,
		OrgID:           fleetID,
		TenantID:        v.TenantID,
		Status:          v.Status,
		LifecycleStatus: v.LifecycleStatus,
		CreatedAt:       v.CreatedAt,
		UpdatedAt:       v.UpdatedAt,
	}
}

func newVehicleResponses(vehicles []*repository.Vehicle) []vehicleResponse {
	out := make([]vehicleResponse, 0, len(vehicles))
	for _, v := range vehicles {
		out = append(out, newVehicleResponse(v))
	}
	return out
}

type alertResponse struct {
	ID             string         `json:"id"`
	AssetID        *string        `json:"asset_id,omitempty"`
	EventID        *string        `json:"event_id,omitempty"`
	DeviceID       string         `json:"device_id"`
	Type           string         `json:"type"`
	Severity       string         `json:"severity"`
	Status         string         `json:"status"`
	Title          string         `json:"title"`
	Detail         string         `json:"detail"`
	Ts             time.Time      `json:"ts"`
	Acknowledged   bool           `json:"acknowledged"`
	AcknowledgedBy *string        `json:"acknowledged_by"`
	AcknowledgedAt *time.Time     `json:"acknowledged_at"`
	Metadata       map[string]any `json:"metadata"`
	TenantID       string         `json:"tenant_id"`
	CreatedAt      time.Time      `json:"created_at"`
}

func newAlertResponse(a *repository.Alert) alertResponse {
	var acknowledgedBy *string
	if a.AcknowledgedBy != nil {
		s := a.AcknowledgedBy.String()
		acknowledgedBy = &s
	}
	var assetID *string
	if a.AssetID != nil {
		s := a.AssetID.String()
		assetID = &s
	}
	var eventID *string
	if a.EventID != nil {
		s := a.EventID.String()
		eventID = &s
	}
	return alertResponse{
		ID:             a.ID.String(),
		AssetID:        assetID,
		EventID:        eventID,
		DeviceID:       a.DeviceID,
		Type:           a.Type,
		Severity:       a.Severity,
		Status:         a.Status,
		Title:          a.Title,
		Detail:         a.Detail,
		Ts:             a.Ts,
		Acknowledged:   a.Acknowledged || a.Status == "acknowledged",
		AcknowledgedBy: acknowledgedBy,
		AcknowledgedAt: a.AcknowledgedAt,
		Metadata:       jsonRawMessageMap(a.Metadata),
		TenantID:       a.TenantID,
		CreatedAt:      a.CreatedAt,
	}
}

func jsonRawMessageMap(raw json.RawMessage) map[string]any {
	values := map[string]any{}
	if len(raw) == 0 {
		return values
	}
	_ = json.Unmarshal(raw, &values)
	return values
}

func newAlertResponses(alerts []*repository.Alert) []alertResponse {
	out := make([]alertResponse, 0, len(alerts))
	for _, a := range alerts {
		out = append(out, newAlertResponse(a))
	}
	return out
}

type alertListItemResponse struct {
	alertResponse
	AssetName  string    `json:"asset_name,omitempty"`
	AssetCode  string    `json:"asset_code,omitempty"`
	DeviceName string    `json:"device_name,omitempty"`
	RuleName   string    `json:"rule_name,omitempty"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

func newAlertListItemResponse(item *repository.AlertListItem) alertListItemResponse {
	return alertListItemResponse{
		alertResponse: newAlertResponse(&item.Alert),
		AssetName:     item.AssetName,
		AssetCode:     item.AssetCode,
		DeviceName:    item.DeviceName,
		RuleName:      item.RuleName,
		LastSeenAt:    item.LastSeenAt,
	}
}

func newAlertListItemResponses(items []*repository.AlertListItem) []alertListItemResponse {
	out := make([]alertListItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, newAlertListItemResponse(item))
	}
	return out
}

type alertDetailResponse struct {
	Alert         alertResponse               `json:"alert"`
	Asset         *alertAssetContextResponse  `json:"asset,omitempty"`
	Device        *alertDeviceContextResponse `json:"device,omitempty"`
	Rule          *alertRuleContextResponse   `json:"rule,omitempty"`
	Event         *alertEventContextResponse  `json:"event,omitempty"`
	MediaHints    []alertMediaHintResponse    `json:"media_hints"`
	MediaEvidence []mediaEvidenceResponse     `json:"media_evidence"`
	AssetRuntime  *runtimeSummaryResponse     `json:"asset_runtime,omitempty"`
	DeviceRuntime *runtimeSummaryResponse     `json:"device_runtime,omitempty"`
}

type alertAssetContextResponse struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	AssetType string  `json:"asset_type"`
	OrgID     *string `json:"org_id,omitempty"`
	OrgName   string  `json:"org_name,omitempty"`
}

type alertDeviceContextResponse struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	DeviceType string `json:"device_type"`
	Protocol   string `json:"protocol"`
	ModelCode  string `json:"model_code"`
}

type alertRuleContextResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Severity string `json:"severity"`
}

type alertEventContextResponse struct {
	ID        string    `json:"id"`
	EventType string    `json:"event_type"`
	Ts        time.Time `json:"ts"`
}

type alertMediaHintResponse struct {
	MediaType string `json:"media_type"`
	ChannelNo string `json:"channel_no,omitempty"`
	Status    string `json:"status"`
}

type mediaEvidenceResponse struct {
	ID              string                `json:"id"`
	MediaType       string                `json:"media_type"`
	AssetID         *string               `json:"asset_id,omitempty"`
	DeviceID        *string               `json:"device_id,omitempty"`
	DriverID        *string               `json:"driver_id,omitempty"`
	EventID         *string               `json:"event_id,omitempty"`
	AlertID         *string               `json:"alert_id,omitempty"`
	Channel         *mediaChannelResponse `json:"channel,omitempty"`
	StartedAt       *time.Time            `json:"started_at,omitempty"`
	EndedAt         *time.Time            `json:"ended_at,omitempty"`
	DurationSeconds *float64              `json:"duration_seconds,omitempty"`
	Preview         mediaPreviewResponse  `json:"preview"`
	Metadata        map[string]any        `json:"metadata"`
}

type mediaChannelResponse struct {
	ID            string  `json:"id"`
	ChannelNo     string  `json:"channel_no"`
	Name          string  `json:"name"`
	ChannelType   string  `json:"channel_type"`
	Status        string  `json:"status"`
	ComponentID   *string `json:"component_id,omitempty"`
	ComponentName string  `json:"component_name,omitempty"`
}

type mediaPreviewResponse struct {
	Status string `json:"status"`
	Kind   string `json:"kind"`
	URL    string `json:"url,omitempty"`
}

type alertTimelineEventResponse struct {
	ID               string          `json:"id"`
	AlertID          string          `json:"alert_id"`
	EventType        string          `json:"event_type"`
	ActorAccountID   *string         `json:"actor_account_id"`
	ActorDisplayName string          `json:"actor_display_name"`
	OccurredAt       time.Time       `json:"occurred_at"`
	Payload          json.RawMessage `json:"payload"`
}

func newAlertDetailResponse(detail *repository.AlertDetail) alertDetailResponse {
	response := alertDetailResponse{
		Alert:         newAlertResponse(detail.Alert),
		MediaHints:    newAlertMediaHintResponses(detail.MediaHints),
		MediaEvidence: newMediaEvidenceResponses(detail.MediaEvidence),
		AssetRuntime:  newRuntimeSummaryResponsePtr(detail.AssetRuntime),
		DeviceRuntime: newRuntimeSummaryResponsePtr(detail.DeviceRuntime),
	}
	if detail.Asset != nil {
		var orgID *string
		if detail.Asset.OrgID != nil {
			value := detail.Asset.OrgID.String()
			orgID = &value
		}
		response.Asset = &alertAssetContextResponse{
			ID:        detail.Asset.ID.String(),
			Code:      detail.Asset.Code,
			Name:      detail.Asset.Name,
			AssetType: detail.Asset.AssetType,
			OrgID:     orgID,
			OrgName:   detail.Asset.OrgName,
		}
	}
	if detail.Device != nil {
		response.Device = &alertDeviceContextResponse{
			ID:         detail.Device.ID.String(),
			Name:       detail.Device.Name,
			DeviceType: detail.Device.DeviceType,
			Protocol:   detail.Device.Protocol,
			ModelCode:  detail.Device.ModelCode,
		}
	}
	if detail.Rule != nil {
		response.Rule = &alertRuleContextResponse{
			ID:       detail.Rule.ID.String(),
			Name:     detail.Rule.Name,
			Type:     detail.Rule.Type,
			Severity: detail.Rule.Severity,
		}
	}
	if detail.Event != nil {
		response.Event = &alertEventContextResponse{
			ID:        detail.Event.ID.String(),
			EventType: detail.Event.EventType,
			Ts:        detail.Event.Ts,
		}
	}
	return response
}

func newMediaEvidenceResponses(items []*repository.MediaObject) []mediaEvidenceResponse {
	out := make([]mediaEvidenceResponse, 0, len(items))
	for _, item := range items {
		if item != nil {
			out = append(out, newMediaEvidenceResponse(item))
		}
	}
	return out
}

func newMediaEvidenceResponse(media *repository.MediaObject) mediaEvidenceResponse {
	preview := mediaPreviewResponse{
		Status: string(media.Preview.Status),
		Kind:   string(media.Preview.Kind),
	}
	if media.Preview.Status == repository.MediaPreviewAvailable {
		preview.URL = "/api/media/" + media.ID.String() + "/preview"
	}
	return mediaEvidenceResponse{
		ID:              media.ID.String(),
		MediaType:       media.MediaType,
		AssetID:         optionalUUIDString(media.AssetID),
		DeviceID:        optionalUUIDString(media.DeviceID),
		DriverID:        optionalUUIDString(media.DriverID),
		EventID:         optionalUUIDString(media.EventID),
		AlertID:         optionalUUIDString(media.AlertID),
		Channel:         newMediaChannelResponse(media.Channel),
		StartedAt:       media.StartedAt,
		EndedAt:         media.EndedAt,
		DurationSeconds: media.DurationSeconds,
		Preview:         preview,
		Metadata:        safeMediaMetadata(media.Metadata),
	}
}

func newMediaChannelResponse(channel *repository.MediaChannel) *mediaChannelResponse {
	if channel == nil {
		return nil
	}
	return &mediaChannelResponse{
		ID:            channel.ID.String(),
		ChannelNo:     channel.ChannelNo,
		Name:          channel.Name,
		ChannelType:   channel.ChannelType,
		Status:        channel.Status,
		ComponentID:   optionalUUIDString(channel.ComponentID),
		ComponentName: channel.ComponentName,
	}
}

func optionalUUIDString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	value := id.String()
	return &value
}

func safeMediaMetadata(metadata map[string]any) map[string]any {
	allowed := []string{"codec", "resolution", "width", "height", "bitrate", "quality"}
	out := make(map[string]any)
	for _, key := range allowed {
		if value, ok := metadata[key]; ok {
			out[key] = value
		}
	}
	return out
}

func newRuntimeSummaryResponsePtr(runtime *repository.RuntimeSummary) *runtimeSummaryResponse {
	if runtime == nil {
		return nil
	}
	response := newRuntimeSummaryResponse(*runtime)
	return &response
}

func newAlertMediaHintResponses(hints []repository.AlertMediaHint) []alertMediaHintResponse {
	out := make([]alertMediaHintResponse, 0, len(hints))
	for _, hint := range hints {
		out = append(out, alertMediaHintResponse{
			MediaType: hint.MediaType,
			ChannelNo: hint.ChannelNo,
			Status:    hint.Status,
		})
	}
	return out
}

func newAlertTimelineEventResponse(event *repository.AlertTimelineEvent) alertTimelineEventResponse {
	var actorID *string
	if event.ActorAccountID != nil {
		value := event.ActorAccountID.String()
		actorID = &value
	}
	return alertTimelineEventResponse{
		ID:               event.ID.String(),
		AlertID:          event.AlertID.String(),
		EventType:        event.EventType,
		ActorAccountID:   actorID,
		ActorDisplayName: event.ActorDisplayName,
		OccurredAt:       event.OccurredAt,
		Payload:          event.Payload,
	}
}

func newAlertTimelineEventResponses(events []*repository.AlertTimelineEvent) []alertTimelineEventResponse {
	out := make([]alertTimelineEventResponse, 0, len(events))
	for _, event := range events {
		out = append(out, newAlertTimelineEventResponse(event))
	}
	return out
}

type alertRuleResponse struct {
	ID                 string          `json:"id"`
	Code               string          `json:"code"`
	Name               string          `json:"name"`
	Type               string          `json:"type"`
	Severity           string          `json:"severity"`
	Enabled            bool            `json:"enabled"`
	Condition          json.RawMessage `json:"condition"`
	Schedule           json.RawMessage `json:"schedule"`
	DedupWindowSeconds int             `json:"dedup_window_seconds"`
	Metadata           json.RawMessage `json:"metadata"`
	TenantID           string          `json:"tenant_id"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

func newAlertRuleResponse(rule *repository.AlertRule) alertRuleResponse {
	return alertRuleResponse{
		ID:                 rule.ID.String(),
		Code:               rule.Code,
		Name:               rule.Name,
		Type:               rule.Type,
		Severity:           rule.Severity,
		Enabled:            rule.Enabled,
		Condition:          rule.Condition,
		Schedule:           rule.Schedule,
		DedupWindowSeconds: rule.DedupWindowSeconds,
		Metadata:           rule.Metadata,
		TenantID:           rule.TenantID,
		CreatedAt:          rule.CreatedAt,
		UpdatedAt:          rule.UpdatedAt,
	}
}

func newAlertRuleResponses(rules []*repository.AlertRule) []alertRuleResponse {
	out := make([]alertRuleResponse, 0, len(rules))
	for _, rule := range rules {
		out = append(out, newAlertRuleResponse(rule))
	}
	return out
}

type notificationResponse struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	AccountID   *string        `json:"account_id"`
	AlertID     *string        `json:"alert_id"`
	RuleID      *string        `json:"rule_id"`
	Channel     string         `json:"channel"`
	Status      string         `json:"status"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Payload     map[string]any `json:"payload"`
	CreatedAt   time.Time      `json:"created_at"`
	DeliveredAt *time.Time     `json:"delivered_at"`
	ReadAt      *time.Time     `json:"read_at"`
}

func newNotificationResponse(record *repository.NotificationRecord) notificationResponse {
	return notificationResponse{
		ID:          record.ID.String(),
		TenantID:    record.TenantID.String(),
		AccountID:   uuidStringPtr(record.AccountID),
		AlertID:     uuidStringPtr(record.AlertID),
		RuleID:      uuidStringPtr(record.RuleID),
		Channel:     record.Channel,
		Status:      record.Status,
		Title:       record.Title,
		Body:        record.Body,
		Payload:     record.Payload,
		CreatedAt:   record.CreatedAt,
		DeliveredAt: record.DeliveredAt,
		ReadAt:      record.ReadAt,
	}
}

func newNotificationResponses(records []*repository.NotificationRecord) []notificationResponse {
	out := make([]notificationResponse, 0, len(records))
	for _, record := range records {
		out = append(out, newNotificationResponse(record))
	}
	return out
}

type geofenceResponse struct {
	ID                 string                  `json:"id"`
	Name               string                  `json:"name"`
	Description        string                  `json:"description"`
	Type               string                  `json:"type"`
	Status             string                  `json:"status"`
	Geometry           string                  `json:"geometry"`
	CoordSystem        string                  `json:"coord_system"`
	DisplayGeometry    *string                 `json:"display_geometry"`
	DisplayCoordSystem string                  `json:"display_coord_system"`
	TenantID           string                  `json:"tenant_id"`
	Scopes             []geofenceScopeResponse `json:"scopes"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

type geofenceScopeResponse struct {
	ID                 string `json:"id"`
	ScopeType          string `json:"scope_type"`
	ScopeID            string `json:"scope_id"`
	IncludeDescendants bool   `json:"include_descendants"`
}

func newGeofenceResponse(g *repository.Geofence) geofenceResponse {
	return geofenceResponse{
		ID:                 g.ID.String(),
		Name:               g.Name,
		Description:        "",
		Type:               g.Type,
		Status:             g.Status,
		Geometry:           g.Geometry,
		CoordSystem:        firstNonEmpty(g.CoordSystem, "wgs84"),
		DisplayGeometry:    g.DisplayGeometry,
		DisplayCoordSystem: firstNonEmpty(g.DisplayCoordSystem, "gcj02"),
		TenantID:           g.TenantID,
		Scopes:             newGeofenceScopeResponses(g.Scopes),
		CreatedAt:          g.CreatedAt,
		UpdatedAt:          g.UpdatedAt,
	}
}

func newGeofenceResponses(geofences []*repository.Geofence) []geofenceResponse {
	out := make([]geofenceResponse, 0, len(geofences))
	for _, g := range geofences {
		out = append(out, newGeofenceResponse(g))
	}
	return out
}

func newGeofenceScopeResponses(scopes []*repository.GeofenceScope) []geofenceScopeResponse {
	out := make([]geofenceScopeResponse, 0, len(scopes))
	for _, scope := range scopes {
		out = append(out, geofenceScopeResponse{
			ID:                 scope.ID.String(),
			ScopeType:          scope.ScopeType,
			ScopeID:            scope.ScopeID.String(),
			IncludeDescendants: scope.IncludeDescendants,
		})
	}
	return out
}

type unknownDeviceResponse struct {
	ID                  string                             `json:"id"`
	TenantHint          *string                            `json:"tenant_hint"`
	TenantHintSlug      string                             `json:"tenant_hint_slug"`
	Protocol            string                             `json:"protocol"`
	IdentityType        string                             `json:"identity_type"`
	RawValue            string                             `json:"raw_value"`
	NormalizedValue     string                             `json:"normalized_value"`
	FirstSeenAt         time.Time                          `json:"first_seen_at"`
	LastSeenAt          time.Time                          `json:"last_seen_at"`
	SeenCount           int64                              `json:"seen_count"`
	Status              string                             `json:"status"`
	ClaimedDeviceID     *string                            `json:"claimed_device_id"`
	ClaimedIdentityID   *string                            `json:"claimed_identity_id"`
	ClaimedBy           *string                            `json:"claimed_by"`
	ClaimedAt           *time.Time                         `json:"claimed_at"`
	LatestObservationID *string                            `json:"latest_observation_id"`
	LatestObservationAt *time.Time                         `json:"latest_observation_at"`
	LatestGatewayID     string                             `json:"latest_gateway_id"`
	LatestRemoteAddr    string                             `json:"latest_remote_addr"`
	CreatedAt           time.Time                          `json:"created_at"`
	UpdatedAt           time.Time                          `json:"updated_at"`
	Observations        []unknownDeviceObservationResponse `json:"observations,omitempty"`
}

type unknownDeviceObservationResponse struct {
	ID            string         `json:"id"`
	ReceivedAt    time.Time      `json:"received_at"`
	RemoteAddr    string         `json:"remote_addr"`
	GatewayID     string         `json:"gateway_id"`
	SamplePayload map[string]any `json:"sample_payload"`
}

func newUnknownDeviceResponse(device *repository.UnknownDevice) unknownDeviceResponse {
	return unknownDeviceResponse{
		ID:                  device.ID.String(),
		TenantHint:          uuidStringPtr(device.TenantHint),
		TenantHintSlug:      device.TenantHintSlug,
		Protocol:            device.Protocol,
		IdentityType:        device.IdentityType,
		RawValue:            device.RawValue,
		NormalizedValue:     device.NormalizedValue,
		FirstSeenAt:         device.FirstSeenAt,
		LastSeenAt:          device.LastSeenAt,
		SeenCount:           device.SeenCount,
		Status:              device.Status,
		ClaimedDeviceID:     uuidStringPtr(device.ClaimedDeviceID),
		ClaimedIdentityID:   uuidStringPtr(device.ClaimedIdentityID),
		ClaimedBy:           uuidStringPtr(device.ClaimedBy),
		ClaimedAt:           device.ClaimedAt,
		LatestObservationID: uuidStringPtr(device.LatestObservationID),
		LatestObservationAt: device.LatestObservationAt,
		LatestGatewayID:     device.LatestGatewayID,
		LatestRemoteAddr:    device.LatestRemoteAddr,
		CreatedAt:           device.CreatedAt,
		UpdatedAt:           device.UpdatedAt,
	}
}

func newUnknownDeviceDetailResponse(detail *repository.UnknownDeviceDetail) unknownDeviceResponse {
	resp := newUnknownDeviceResponse(detail.UnknownDevice)
	resp.Observations = newUnknownDeviceObservationResponses(detail.Observations)
	return resp
}

func newUnknownDeviceObservationResponses(observations []*repository.UnknownDeviceObservation) []unknownDeviceObservationResponse {
	out := make([]unknownDeviceObservationResponse, 0, len(observations))
	for _, observation := range observations {
		out = append(out, unknownDeviceObservationResponse{
			ID:            observation.ID.String(),
			ReceivedAt:    observation.ReceivedAt,
			RemoteAddr:    observation.RemoteAddr,
			GatewayID:     observation.GatewayID,
			SamplePayload: observation.SamplePayload,
		})
	}
	return out
}

func newUnknownDeviceResponses(devices []*repository.UnknownDevice) []unknownDeviceResponse {
	out := make([]unknownDeviceResponse, 0, len(devices))
	for _, device := range devices {
		out = append(out, newUnknownDeviceResponse(device))
	}
	return out
}

type telemetryResponse struct {
	DeviceID    string          `json:"device_id"`
	AssetID     *string         `json:"asset_id,omitempty"`
	Ts          time.Time       `json:"ts"`
	Latitude    float64         `json:"latitude"`
	Longitude   float64         `json:"longitude"`
	Altitude    float64         `json:"altitude"`
	Speed       float64         `json:"speed"`
	Heading     float64         `json:"heading"`
	Ignition    bool            `json:"ignition"`
	Odometer    float64         `json:"odometer"`
	FuelLevel   *float64        `json:"fuel_level"`
	Temperature *float64        `json:"temperature"`
	Satellites  int             `json:"satellites"`
	Alarms      json.RawMessage `json:"alarms,omitempty"`
	RawProtocol string          `json:"raw_protocol"`
	TenantID    string          `json:"tenant_id"`
}

func newTelemetryResponse(t *repository.TelemetryRecord) telemetryResponse {
	var assetID *string
	if t.AssetID != nil {
		value := t.AssetID.String()
		assetID = &value
	}
	return telemetryResponse{
		DeviceID:    t.DeviceID,
		AssetID:     assetID,
		Ts:          t.Ts,
		Latitude:    t.Lat,
		Longitude:   t.Lng,
		Altitude:    t.Altitude,
		Speed:       t.Speed,
		Heading:     t.Heading,
		Ignition:    t.Ignition,
		Odometer:    t.Odometer,
		FuelLevel:   t.FuelLevel,
		Temperature: t.Temperature,
		Satellites:  t.Satellites,
		Alarms:      t.Alarms,
		RawProtocol: t.RawProtocol,
		TenantID:    t.TenantID,
	}
}

func newOptionalTelemetryResponse(t *repository.TelemetryRecord) *telemetryResponse {
	if t == nil {
		return nil
	}
	resp := newTelemetryResponse(t)
	return &resp
}

func newTelemetryResponses(records []repository.TelemetryRecord) []telemetryResponse {
	out := make([]telemetryResponse, 0, len(records))
	for i := range records {
		out = append(out, newTelemetryResponse(&records[i]))
	}
	return out
}

type telemetryStatsResponse struct {
	DeviceID      string    `json:"device_id"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	Mileage       float64   `json:"mileage"`
	OnlineSeconds int64     `json:"online_seconds"`
	AlertCount    int       `json:"alert_count"`
}

func newTelemetryStatsResponse(s *repository.TelemetryStats) telemetryStatsResponse {
	return telemetryStatsResponse{
		DeviceID:      s.DeviceID,
		StartTime:     s.StartTime,
		EndTime:       s.EndTime,
		Mileage:       s.Mileage,
		OnlineSeconds: int64(s.OnlineTime.Seconds()),
		AlertCount:    s.AlertCount,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func uuidStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	value := id.String()
	return &value
}
