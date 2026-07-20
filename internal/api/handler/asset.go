package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type AssetHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewAssetHandler(repos *repository.Repositories, msgs *auth.MessageStore) *AssetHandler {
	return &AssetHandler{repos: repos, msgs: msgs}
}

var assetListSorts = []string{"last_seen_at:desc", "last_seen_at:asc", "created_at:desc", "created_at:asc", "name:asc", "name:desc"}

func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{
		DefaultSort:  "last_seen_at:desc",
		AllowedSorts: assetListSorts,
	})
	if !ok {
		return
	}
	filter, ok := parseAssetListFilter(w, r, query)
	if !ok {
		return
	}
	if !scope.CanUseOrganizationFilter(filter.OrganizationID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
		return
	}
	result, err := h.repos.Assets.ListVehiclesWorkspace(r.Context(), tenantID, filter, scope)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset list parameter")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list assets")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newAssetListItemResponses(result.Items), result.Pagination))
}

func (h *AssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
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
	detail, err := h.repos.Assets.GetDetailScoped(r.Context(), tenantID, assetID, scope)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Asset not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load asset details")
		return
	}
	if err := h.enrichBoundDeviceMediaChannels(r.Context(), tenantID, detail); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load asset device media channels")
		return
	}
	middleware.JSON(w, http.StatusOK, newAssetDetailResponse(detail))
}

func (h *AssetHandler) GetTrack(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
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
	asset, err := h.repos.Assets.GetVehicleByID(r.Context(), tenantID, assetID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Asset not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load asset")
		return
	}
	if !scope.CanSeeAsset(&asset.ID, asset.OrgID) {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Asset not found")
		return
	}
	from, to, err := parseTrackRange(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid track time range")
		return
	}
	track, err := h.repos.Telemetry.ListAssetTrack(r.Context(), tenantID, assetID, from, to)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load asset track")
		return
	}
	middleware.JSON(w, http.StatusOK, newAssetTrackResponses(track))
}

func (h *AssetHandler) resolveAccountScope(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID, rawAccountID string) (*repository.AccountScope, bool) {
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

func parseTrackRange(r *http.Request) (time.Time, time.Time, error) {
	now := time.Now().UTC()
	from := now.Add(-24 * time.Hour)
	to := now
	var err error
	if raw := r.URL.Query().Get("from"); raw != "" {
		from, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		to, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	return from, to, nil
}

type assetSummaryResponse struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	OrgID           *string   `json:"org_id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	AssetType       string    `json:"asset_type"`
	Status          string    `json:"status"`
	LifecycleStatus string    `json:"lifecycle_status"`
	PlateNo         string    `json:"plate_no"`
	VIN             string    `json:"vin"`
	Brand           string    `json:"brand"`
	Model           string    `json:"model"`
	Color           string    `json:"color"`
	CurrentDeviceID *string   `json:"current_device_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type assetListItemResponse struct {
	assetSummaryResponse
	OrgName              string              `json:"org_name"`
	OnlineStatus         string              `json:"online_status"`
	MotionStatus         string              `json:"motion_status"`
	LastTelemetryAt      *time.Time          `json:"last_telemetry_at"`
	CurrentState         *assetStateResponse `json:"current_state"`
	BoundDeviceCount     int                 `json:"bound_device_count"`
	OpenAlertCount       int                 `json:"open_alert_count"`
	HighestAlertSeverity string              `json:"highest_alert_severity"`
}

type assetDetailResponse struct {
	Asset        assetSummaryResponse        `json:"asset"`
	CurrentState *assetStateResponse         `json:"current_state"`
	BoundDevices []boundDeviceDetailResponse `json:"bound_devices"`
	OpenAlerts   []alertListItemResponse     `json:"open_alerts"`
}

type assetStateResponse struct {
	AssetID         string                 `json:"asset_id"`
	LastTelemetryAt *time.Time             `json:"last_telemetry_at"`
	Position        *geoPoint              `json:"position"`
	DisplayPosition *geoPoint              `json:"display_position"`
	Speed           *float64               `json:"speed"`
	Heading         *float64               `json:"heading"`
	Altitude        *float64               `json:"altitude"`
	OnlineStatus    string                 `json:"online_status"`
	MotionStatus    string                 `json:"motion_status"`
	Ignition        *bool                  `json:"ignition"`
	FuelLevel       *float64               `json:"fuel_level"`
	BatteryLevel    *float64               `json:"battery_level"`
	Odometer        *float64               `json:"odometer"`
	CurrentDeviceID *string                `json:"current_device_id"`
	Runtime         runtimeSummaryResponse `json:"runtime"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

type runtimeSummaryResponse struct {
	FreshnessStatus   repository.RuntimeFreshnessStatus `json:"freshness_status"`
	FreshnessReason   string                            `json:"freshness_reason"`
	LatestTelemetryAt *time.Time                        `json:"latest_telemetry_at"`
	LastReceivedAt    *time.Time                        `json:"last_received_at"`
	DataAgeSeconds    *int64                            `json:"data_age_seconds"`
	DataDelaySeconds  *int64                            `json:"data_delay_seconds"`
	SourceDeviceID    *string                           `json:"source_device_id"`
	SourceDeviceName  string                            `json:"source_device_name"`
}

type geoPoint struct {
	Type        string     `json:"type"`
	Coordinates [2]float64 `json:"coordinates"`
	CoordSystem string     `json:"coord_system"`
}

type boundDeviceDetailResponse struct {
	BindingRole string                 `json:"binding_role"`
	Status      string                 `json:"status"`
	Device      deviceResponse         `json:"device"`
	Runtime     runtimeSummaryResponse `json:"runtime"`
}

type assetTrackPointResponse struct {
	Ts       time.Time `json:"ts"`
	DeviceID string    `json:"device_id"`
	Position geoPoint  `json:"position"`
	Speed    float64   `json:"speed"`
	Heading  float64   `json:"heading"`
}

func parseAssetListFilter(w http.ResponseWriter, r *http.Request, query listQuery) (repository.AssetListFilter, bool) {
	values := r.URL.Query()
	var hasOpenAlerts *bool
	if raw := values.Get("has_open_alerts"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid alert state filter")
			return repository.AssetListFilter{}, false
		}
		hasOpenAlerts = &parsed
	}
	return repository.AssetListFilter{
		OrganizationID: query.OrganizationID,
		Keyword:        query.Keyword,
		Status:         query.Status,
		AssetType:      values.Get("asset_type"),
		OnlineStatus:   values.Get("online_status"),
		MotionStatus:   values.Get("motion_status"),
		HasOpenAlerts:  hasOpenAlerts,
		Sort:           query.Sort,
		Page:           query.Page,
	}, true
}

func newAssetSummaryResponses(assets []*repository.VehicleAsset) []assetSummaryResponse {
	out := make([]assetSummaryResponse, 0, len(assets))
	for _, asset := range assets {
		out = append(out, newAssetSummaryResponse(asset))
	}
	return out
}

func newAssetSummaryResponse(asset *repository.VehicleAsset) assetSummaryResponse {
	var orgID *string
	if asset.OrgID != nil {
		id := asset.OrgID.String()
		orgID = &id
	}
	var currentDeviceID *string
	if asset.CurrentDeviceID != nil {
		id := asset.CurrentDeviceID.String()
		currentDeviceID = &id
	}
	return assetSummaryResponse{
		ID:              asset.ID.String(),
		TenantID:        asset.TenantID.String(),
		OrgID:           orgID,
		Code:            asset.Code,
		Name:            asset.Name,
		AssetType:       "vehicle",
		Status:          asset.Status,
		LifecycleStatus: asset.LifecycleStatus,
		PlateNo:         asset.PlateNo,
		VIN:             asset.VIN,
		Brand:           asset.Brand,
		Model:           asset.Model,
		Color:           asset.Color,
		CurrentDeviceID: currentDeviceID,
		CreatedAt:       asset.CreatedAt,
		UpdatedAt:       asset.UpdatedAt,
	}
}

func newAssetListItemResponses(assets []repository.AssetListItem) []assetListItemResponse {
	out := make([]assetListItemResponse, 0, len(assets))
	for _, asset := range assets {
		out = append(out, newAssetListItemResponse(asset))
	}
	return out
}

func newAssetListItemResponse(asset repository.AssetListItem) assetListItemResponse {
	return assetListItemResponse{
		assetSummaryResponse: newAssetSummaryResponse(&asset.VehicleAsset),
		OrgName:              asset.OrgName,
		OnlineStatus:         asset.OnlineStatus,
		MotionStatus:         asset.MotionStatus,
		LastTelemetryAt:      asset.LastTelemetryAt,
		CurrentState:         newAssetStateResponse(asset.CurrentState),
		BoundDeviceCount:     asset.BoundDeviceCount,
		OpenAlertCount:       asset.OpenAlertCount,
		HighestAlertSeverity: asset.HighestAlertSeverity,
	}
}

func newAssetDetailResponse(detail *repository.AssetDetail) assetDetailResponse {
	return assetDetailResponse{
		Asset:        newAssetSummaryResponse(&detail.Asset),
		CurrentState: newAssetStateResponse(detail.CurrentState),
		BoundDevices: newBoundDeviceDetailResponses(detail.BoundDevices),
		OpenAlerts:   newAlertListItemResponses(detail.OpenAlerts),
	}
}

func newAssetStateResponse(state *repository.AssetStateSnapshot) *assetStateResponse {
	if state == nil {
		return nil
	}
	var currentDeviceID *string
	if state.CurrentDeviceID != nil {
		id := state.CurrentDeviceID.String()
		currentDeviceID = &id
	}
	return &assetStateResponse{
		AssetID:         state.AssetID.String(),
		LastTelemetryAt: state.LastTelemetryAt,
		Position:        newGeoPoint(state.Lng, state.Lat, state.CoordSystem),
		DisplayPosition: newGeoPoint(state.DisplayLng, state.DisplayLat, state.DisplayCoordSystem),
		Speed:           state.Speed,
		Heading:         state.Heading,
		Altitude:        state.Altitude,
		OnlineStatus:    state.OnlineStatus,
		MotionStatus:    state.MotionStatus,
		Ignition:        state.Ignition,
		FuelLevel:       state.FuelLevel,
		BatteryLevel:    state.BatteryLevel,
		Odometer:        state.Odometer,
		CurrentDeviceID: currentDeviceID,
		Runtime:         newRuntimeSummaryResponse(state.Runtime),
		UpdatedAt:       state.UpdatedAt,
	}
}

func newRuntimeSummaryResponse(runtime repository.RuntimeSummary) runtimeSummaryResponse {
	var sourceDeviceID *string
	if runtime.SourceDeviceID != nil {
		id := runtime.SourceDeviceID.String()
		sourceDeviceID = &id
	}
	return runtimeSummaryResponse{
		FreshnessStatus:   runtime.FreshnessStatus,
		FreshnessReason:   runtime.FreshnessReason,
		LatestTelemetryAt: runtime.LatestTelemetryAt,
		LastReceivedAt:    runtime.LastReceivedAt,
		DataAgeSeconds:    runtime.DataAgeSeconds,
		DataDelaySeconds:  runtime.DataDelaySeconds,
		SourceDeviceID:    sourceDeviceID,
		SourceDeviceName:  runtime.SourceDeviceName,
	}
}

func newGeoPoint(lng *float64, lat *float64, coordSystem string) *geoPoint {
	if lng == nil || lat == nil {
		return nil
	}
	return &geoPoint{
		Type:        "Point",
		Coordinates: [2]float64{*lng, *lat},
		CoordSystem: coordSystem,
	}
}

func newBoundDeviceDetailResponses(devices []repository.BoundDeviceSummary) []boundDeviceDetailResponse {
	out := make([]boundDeviceDetailResponse, 0, len(devices))
	for _, item := range devices {
		out = append(out, boundDeviceDetailResponse{
			BindingRole: item.Binding.BindingRole,
			Status:      item.Binding.Status,
			Device:      newDeviceResponse(&item.Device),
			Runtime:     newRuntimeSummaryResponse(item.Runtime),
		})
	}
	return out
}

func (h *AssetHandler) enrichBoundDeviceMediaChannels(ctx context.Context, tenantID uuid.UUID, detail *repository.AssetDetail) error {
	if detail == nil || h.repos == nil || h.repos.Media == nil {
		return nil
	}
	for i := range detail.BoundDevices {
		deviceID := detail.BoundDevices[i].Device.ID
		if deviceID == uuid.Nil {
			continue
		}
		channels, err := h.repos.Media.ListChannelsByDevice(ctx, tenantID, deviceID)
		if err != nil {
			return err
		}
		if channels == nil {
			channels = []*repository.MediaChannel{}
		}
		detail.BoundDevices[i].Device.MediaChannels = channels
	}
	return nil
}

func newAssetTrackResponses(track []repository.TelemetryRecord) []assetTrackPointResponse {
	out := make([]assetTrackPointResponse, 0, len(track))
	for _, point := range track {
		lng := point.Lng
		lat := point.Lat
		out = append(out, assetTrackPointResponse{
			Ts:       point.Ts,
			DeviceID: point.DeviceID,
			Position: *newGeoPoint(&lng, &lat, "wgs84"),
			Speed:    point.Speed,
			Heading:  point.Heading,
		})
	}
	return out
}
