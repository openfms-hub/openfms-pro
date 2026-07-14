package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type DeviceHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewDeviceHandler(repos *repository.Repositories, msgs *auth.MessageStore) *DeviceHandler {
	return &DeviceHandler{repos: repos, msgs: msgs}
}

var deviceListSorts = []string{"created_at:desc", "created_at:asc", "name:asc", "name:desc", "last_seen_at:desc"}

func (h *DeviceHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		IMEI     string `json:"imei"`
		Phone    string `json:"phone"`
		Protocol string `json:"protocol"`
		Name     string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	dev := &repository.Device{
		IMEI:     req.IMEI,
		Phone:    req.Phone,
		Protocol: req.Protocol,
		Name:     req.Name,
		Status:   "offline",
		TenantID: claims.TenantID,
	}
	if dev.Protocol == "" {
		dev.Protocol = "jtt808"
	}

	if err := h.repos.Devices.Create(r.Context(), dev); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create device")
		return
	}
	if err := h.enrichDeviceResponse(r.Context(), dev, nil); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	middleware.JSON(w, http.StatusCreated, newDeviceResponse(dev))
}

func (h *DeviceHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}

	dev, err := h.repos.Devices.GetByIDScoped(r.Context(), tenantID, id, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return
	}
	if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	if err := h.enrichDeviceMediaChannels(r.Context(), dev); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device media channels")
		return
	}
	if err := h.repos.Devices.LoadRuntime(r.Context(), tenantID, dev); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device runtime")
		return
	}
	filterDeviceRuntimeTelemetryScope(dev, scope)
	middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
}

func (h *DeviceHandler) List(w http.ResponseWriter, r *http.Request) {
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
		DefaultSort:  "created_at:desc",
		AllowedSorts: deviceListSorts,
	})
	if !ok {
		return
	}
	filter, ok := parseDeviceListFilter(r, query)
	if !ok {
		return
	}
	if !scope.CanUseOrganizationFilter(filter.OrganizationID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
		return
	}
	result, err := h.repos.Devices.ListDevicesWorkspace(r.Context(), claims.TenantID, filter, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list devices")
		return
	}
	if err := h.enrichDeviceResponses(r.Context(), result.Items, scope); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newDeviceResponses(result.Items), result.Pagination))
}

func (h *DeviceHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}

	dev, err := h.repos.Devices.GetByIDScoped(r.Context(), tenantID, id, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return
	}

	var req struct {
		Phone    *string `json:"phone"`
		Protocol *string `json:"protocol"`
		Name     *string `json:"name"`
		Status   *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	if req.Phone != nil {
		dev.Phone = *req.Phone
	}
	if req.Protocol != nil {
		dev.Protocol = *req.Protocol
	}
	if req.Name != nil {
		dev.Name = *req.Name
	}
	if req.Status != nil {
		dev.Status = *req.Status
	}

	if err := h.repos.Devices.Update(r.Context(), dev); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update device")
		return
	}
	if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
}

func (h *DeviceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}

	_, err = h.repos.Devices.GetByIDScoped(r.Context(), tenantID, id, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return
	}

	if err := h.repos.Devices.Delete(r.Context(), id); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to delete device")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseDeviceListFilter(r *http.Request, query listQuery) (repository.DeviceListFilter, bool) {
	values := r.URL.Query()
	filter := repository.DeviceListFilter{
		OrganizationID: query.OrganizationID,
		Keyword:        query.Keyword,
		Status:         query.Status,
		DeviceType:     values.Get("device_type"),
		Protocol:       values.Get("protocol"),
		BindingState:   values.Get("binding_state"),
		Sort:           query.Sort,
		Page:           query.Page,
	}
	return filter, true
}

func (h *DeviceHandler) GetLocation(w http.ResponseWriter, r *http.Request) {
	dev, ok := h.loadTenantDevice(w, r)
	if !ok {
		return
	}

	loc, err := h.repos.Telemetry.GetLatestWithTenant(r.Context(), dev.IMEI, dev.TenantID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "telemetry.not_found", "No telemetry data for device")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to query telemetry")
		return
	}
	middleware.JSON(w, http.StatusOK, newTelemetryResponse(loc))
}

func (h *DeviceHandler) GetTrack(w http.ResponseWriter, r *http.Request) {
	dev, ok := h.loadTenantDevice(w, r)
	if !ok {
		return
	}

	from, err := parseTime(r.URL.Query().Get("from"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid 'from' parameter")
		return
	}
	to, err := parseTime(r.URL.Query().Get("to"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid 'to' parameter")
		return
	}

	track, err := h.repos.Telemetry.GetTrackWithTenant(r.Context(), dev.IMEI, dev.TenantID, from, to)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to query track")
		return
	}
	middleware.JSON(w, http.StatusOK, newTelemetryResponses(track))
}

func (h *DeviceHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	dev, ok := h.loadTenantDevice(w, r)
	if !ok {
		return
	}

	from, err := parseTime(r.URL.Query().Get("from"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid 'from' parameter")
		return
	}
	to, err := parseTime(r.URL.Query().Get("to"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid 'to' parameter")
		return
	}

	stats, err := h.repos.Telemetry.GetStatsWithTenant(r.Context(), dev.IMEI, dev.TenantID, from, to)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to query stats")
		return
	}
	middleware.JSON(w, http.StatusOK, newTelemetryStatsResponse(stats))
}

func (h *DeviceHandler) loadTenantDevice(w http.ResponseWriter, r *http.Request) (*repository.Device, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return nil, false
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return nil, false
	}

	dev, err := h.repos.Devices.GetByIDScoped(r.Context(), tenantID, id, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return nil, false
	}
	return dev, true
}

func (h *DeviceHandler) resolveAccountScope(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID, rawAccountID string) (*repository.AccountScope, bool) {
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

func (h *DeviceHandler) enrichDeviceResponses(ctx context.Context, devices []*repository.Device, scope *repository.AccountScope) error {
	for _, dev := range devices {
		if err := h.enrichDeviceResponse(ctx, dev, scope); err != nil {
			return err
		}
	}
	return nil
}

func (h *DeviceHandler) enrichDeviceResponse(ctx context.Context, dev *repository.Device, scope *repository.AccountScope) error {
	if dev == nil {
		return nil
	}
	tenantID := dev.TenantUUID
	if tenantID == uuid.Nil {
		parsedTenantID, err := uuid.Parse(dev.TenantID)
		if err != nil {
			return err
		}
		tenantID = parsedTenantID
	}

	identities, err := h.repos.Devices.ListIdentities(ctx, tenantID, dev.ID)
	if err != nil {
		return err
	}
	components, err := h.repos.Devices.ListComponents(ctx, tenantID, dev.ID)
	if err != nil {
		return err
	}
	boundAsset, err := h.repos.Devices.GetBoundAsset(ctx, tenantID, dev.ID, time.Now().UTC())
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	if boundAsset != nil && scope != nil && !scope.CanSeeAsset(&boundAsset.ID, boundAsset.OrgID) {
		boundAsset = nil
	}
	dev.Identities = identities
	dev.Components = components
	dev.BoundAsset = boundAsset
	return nil
}

func (h *DeviceHandler) enrichDeviceMediaChannels(ctx context.Context, dev *repository.Device) error {
	if dev == nil {
		return nil
	}
	dev.MediaChannels = []*repository.MediaChannel{}
	if h.repos.Media == nil {
		return nil
	}
	tenantID := dev.TenantUUID
	if tenantID == uuid.Nil {
		parsedTenantID, err := uuid.Parse(dev.TenantID)
		if err != nil {
			return err
		}
		tenantID = parsedTenantID
	}
	channels, err := h.repos.Media.ListChannelsByDevice(ctx, tenantID, dev.ID)
	if err != nil {
		return err
	}
	dev.MediaChannels = channels
	if dev.MediaChannels == nil {
		dev.MediaChannels = []*repository.MediaChannel{}
	}
	return nil
}

func filterDeviceRuntimeTelemetryScope(dev *repository.Device, scope *repository.AccountScope) {
	if dev == nil || dev.LatestTelemetry == nil || dev.LatestTelemetry.AssetID == nil {
		return
	}
	if scope != nil && scope.HasTenantScope {
		return
	}

	assetID := *dev.LatestTelemetry.AssetID
	if dev.BoundAsset == nil || dev.BoundAsset.ID != assetID || scope == nil || !scope.CanSeeAsset(&assetID, dev.BoundAsset.OrgID) {
		dev.LatestTelemetry.AssetID = nil
	}
}
