package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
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
		IMEI                 string `json:"imei"`
		Phone                string `json:"phone"`
		Protocol             string `json:"protocol"`
		ProtocolHint         string `json:"protocol_hint"`
		Name                 string `json:"name"`
		SerialNo             string `json:"serial_no"`
		ModelID              string `json:"model_id"`
		ModelCode            string `json:"model_code"`
		Status               string `json:"status"`
		LifecycleStatus      string `json:"lifecycle_status"`
		PrimaryIdentityType  string `json:"primary_identity_type"`
		PrimaryIdentityValue string `json:"primary_identity_value"`
		BoundAssetID         string `json:"bound_asset_id"`
		Identities           []struct {
			Protocol        string `json:"protocol"`
			IdentityType    string `json:"identity_type"`
			RawValue        string `json:"raw_value"`
			NormalizedValue string `json:"normalized_value"`
			Status          string `json:"status"`
		} `json:"identities"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}
	if !validDeviceStatus(status) {
		middleware.JSONError(w, http.StatusBadRequest, "device.invalid_status", "Invalid device status")
		return
	}
	lifecycleStatus := strings.TrimSpace(req.LifecycleStatus)
	if lifecycleStatus == "" {
		lifecycleStatus = "installed"
	}
	if !validDeviceLifecycleStatus(lifecycleStatus) {
		middleware.JSONError(w, http.StatusBadRequest, "device.invalid_lifecycle_status", "Invalid device lifecycle status")
		return
	}
	var modelID *uuid.UUID
	if strings.TrimSpace(req.ModelID) != "" {
		parsed, err := uuid.Parse(req.ModelID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid model ID")
			return
		}
		modelID = &parsed
	}
	var boundAssetID *uuid.UUID
	if strings.TrimSpace(req.BoundAssetID) != "" {
		parsed, err := uuid.Parse(req.BoundAssetID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset ID")
			return
		}
		if h.repos.Assets == nil || h.repos.Bindings == nil {
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Asset binding repository is unavailable")
			return
		}
		if _, err := h.repos.Assets.GetDetailScoped(r.Context(), tenantID, parsed, scope); err != nil {
			middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Asset is outside the active scope")
			return
		}
		boundAssetID = &parsed
	}

	protocol := firstNonEmpty(strings.TrimSpace(req.ProtocolHint), strings.TrimSpace(req.Protocol), "jtt808")

	dev := &repository.Device{
		ModelID:         modelID,
		ModelCode:       strings.TrimSpace(req.ModelCode),
		SerialNo:        strings.TrimSpace(req.SerialNo),
		IMEI:            strings.TrimSpace(req.IMEI),
		Phone:           strings.TrimSpace(req.Phone),
		Protocol:        protocol,
		ProtocolHint:    protocol,
		Name:            strings.TrimSpace(req.Name),
		Status:          status,
		LifecycleStatus: lifecycleStatus,
		TenantID:        claims.TenantID,
	}

	if err := h.repos.Devices.Create(r.Context(), dev); err != nil {
		h.writeDeviceMutationError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "device.created", "device", dev.ID, nil, deviceAuditMap(dev), nil)
	if err := h.createRequestedDeviceIdentities(r.Context(), tenantID, dev.ID, protocol, req.PrimaryIdentityType, req.PrimaryIdentityValue, req.Identities); err != nil {
		h.writeDeviceMutationError(w, err)
		return
	}
	if boundAssetID != nil {
		now := time.Now().UTC()
		binding := &repository.AssetDeviceBinding{
			TenantID:      tenantID,
			AssetID:       *boundAssetID,
			DeviceID:      dev.ID,
			BindingRole:   "primary_tracker",
			Status:        "active",
			EffectiveFrom: now,
			InstalledAt:   &now,
			Notes:         "created from device profile",
		}
		if err := h.repos.Bindings.Bind(r.Context(), binding); err != nil {
			h.writeDeviceMutationError(w, err)
			return
		}
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "asset_device_binding.created", "asset_device_binding", binding.ID, nil, map[string]any{
			"asset_id": *boundAssetID, "device_id": dev.ID, "binding_role": "primary_tracker", "status": "active",
		}, map[string]any{"source": "device_create"})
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
	if err := h.repos.Devices.LoadDiagnostics(r.Context(), tenantID, dev); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device diagnostics")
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
	if !validDeviceOnlineStatusFilter(filter.OnlineStatus) {
		middleware.JSONError(w, http.StatusBadRequest, "device.invalid_online_status", "Invalid device online status")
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

	before := deviceAuditMap(dev)
	var req struct {
		Phone           *string `json:"phone"`
		Protocol        *string `json:"protocol"`
		ProtocolHint    *string `json:"protocol_hint"`
		Name            *string `json:"name"`
		SerialNo        *string `json:"serial_no"`
		ModelCode       *string `json:"model_code"`
		Status          *string `json:"status"`
		LifecycleStatus *string `json:"lifecycle_status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	if req.Phone != nil {
		dev.Phone = strings.TrimSpace(*req.Phone)
	}
	if req.Protocol != nil {
		dev.Protocol = strings.TrimSpace(*req.Protocol)
		dev.ProtocolHint = strings.TrimSpace(*req.Protocol)
	}
	if req.ProtocolHint != nil {
		dev.ProtocolHint = strings.TrimSpace(*req.ProtocolHint)
		dev.Protocol = strings.TrimSpace(*req.ProtocolHint)
	}
	if req.Name != nil {
		dev.Name = strings.TrimSpace(*req.Name)
	}
	if req.SerialNo != nil {
		dev.SerialNo = strings.TrimSpace(*req.SerialNo)
	}
	if req.ModelCode != nil {
		dev.ModelCode = strings.TrimSpace(*req.ModelCode)
	}
	if req.Status != nil {
		if !validDeviceStatus(strings.TrimSpace(*req.Status)) {
			middleware.JSONError(w, http.StatusBadRequest, "device.invalid_status", "Invalid device status")
			return
		}
		dev.Status = strings.TrimSpace(*req.Status)
	}
	if req.LifecycleStatus != nil {
		if !validDeviceLifecycleStatus(strings.TrimSpace(*req.LifecycleStatus)) {
			middleware.JSONError(w, http.StatusBadRequest, "device.invalid_lifecycle_status", "Invalid device lifecycle status")
			return
		}
		dev.LifecycleStatus = strings.TrimSpace(*req.LifecycleStatus)
	}

	if err := h.repos.Devices.Update(r.Context(), dev); err != nil {
		h.writeDeviceMutationError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "device.updated", "device", dev.ID, before, deviceAuditMap(dev), nil)
	if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
}

func (h *DeviceHandler) ListIdentities(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	identities, err := h.repos.Devices.ListIdentities(r.Context(), tenantID, dev.ID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list device identities")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceIdentityResponses(identities))
}

func (h *DeviceHandler) CreateIdentity(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	var req struct {
		Protocol     string `json:"protocol"`
		IdentityType string `json:"identity_type"`
		RawValue     string `json:"raw_value"`
		Status       string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	identity := &repository.DeviceIdentity{
		TenantID:     tenantID,
		DeviceID:     dev.ID,
		Protocol:     firstNonEmpty(strings.TrimSpace(req.Protocol), dev.ProtocolHint, dev.Protocol),
		IdentityType: strings.TrimSpace(req.IdentityType),
		RawValue:     strings.TrimSpace(req.RawValue),
		Status:       strings.TrimSpace(req.Status),
	}
	if err := h.repos.Devices.CreateIdentity(r.Context(), identity); err != nil {
		h.writeDeviceMutationError(w, err)
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "device_identity.created", "device_identity", identity.ID, nil, deviceIdentityAuditMap(identity), nil)
	middleware.JSON(w, http.StatusCreated, newDeviceIdentityResponses([]*repository.DeviceIdentity{identity})[0])
}

func (h *DeviceHandler) ListComponents(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	components, err := h.repos.Devices.ListComponents(r.Context(), tenantID, dev.ID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list device components")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceComponentResponses(components))
}

func (h *DeviceHandler) CreateComponent(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	var req struct {
		ComponentType string `json:"component_type"`
		ChannelNo     string `json:"channel_no"`
		Name          string `json:"name"`
		SemanticType  string `json:"semantic_type"`
		BusType       string `json:"bus_type"`
		Direction     string `json:"direction"`
		Unit          string `json:"unit"`
		Status        string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	component := &repository.DeviceComponent{
		TenantID:      tenantID,
		DeviceID:      dev.ID,
		ComponentType: strings.TrimSpace(req.ComponentType),
		ChannelNo:     strings.TrimSpace(req.ChannelNo),
		Name:          strings.TrimSpace(req.Name),
		SemanticType:  strings.TrimSpace(req.SemanticType),
		BusType:       strings.TrimSpace(req.BusType),
		Direction:     strings.TrimSpace(req.Direction),
		Unit:          strings.TrimSpace(req.Unit),
		Status:        strings.TrimSpace(req.Status),
	}
	if err := h.repos.Devices.CreateComponent(r.Context(), component); err != nil {
		h.writeDeviceMutationError(w, err)
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "device_component.created", "device_component", component.ID, nil, deviceComponentAuditMap(component), nil)
	middleware.JSON(w, http.StatusCreated, newDeviceComponentResponses([]*repository.DeviceComponent{component})[0])
}

func (h *DeviceHandler) CreateMediaChannel(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	if h.repos.Media == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Media repository is unavailable")
		return
	}
	var req struct {
		ComponentID string `json:"component_id"`
		ChannelNo   string `json:"channel_no"`
		Name        string `json:"name"`
		ChannelType string `json:"channel_type"`
		Status      string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	var componentID *uuid.UUID
	var linkedComponent *repository.DeviceComponent
	if strings.TrimSpace(req.ComponentID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(req.ComponentID))
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid component ID")
			return
		}
		componentID = &parsed
		components, err := h.repos.Devices.ListComponents(r.Context(), tenantID, dev.ID)
		if err != nil {
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to validate media channel component")
			return
		}
		for _, component := range components {
			if component.ID == parsed {
				linkedComponent = component
				break
			}
		}
		if linkedComponent == nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Component does not belong to this device")
			return
		}
	}
	channel := &repository.MediaChannel{
		TenantID:    tenantID,
		DeviceID:    dev.ID,
		ComponentID: componentID,
		ChannelNo:   strings.TrimSpace(req.ChannelNo),
		Name:        strings.TrimSpace(req.Name),
		ChannelType: strings.TrimSpace(req.ChannelType),
		Status:      strings.TrimSpace(req.Status),
	}
	if err := h.repos.Media.CreateChannel(r.Context(), channel); err != nil {
		h.writeDeviceMutationError(w, err)
		return
	}
	if linkedComponent != nil {
		channel.ComponentName = linkedComponent.Name
		channel.ComponentType = linkedComponent.ComponentType
	}
	if response := newMediaChannelResponse(channel); response != nil {
		middleware.JSON(w, http.StatusCreated, response)
		return
	}
	middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create media channel")
}

func (h *DeviceHandler) BindAsset(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	if h.repos.Assets == nil || h.repos.Bindings == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Asset binding repository is unavailable")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	var req struct {
		AssetID     string `json:"asset_id"`
		BindingRole string `json:"binding_role"`
		Notes       string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	assetID, err := uuid.Parse(strings.TrimSpace(req.AssetID))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset ID")
		return
	}
	if _, err := h.repos.Assets.GetDetailScoped(r.Context(), tenantID, assetID, scope); err != nil {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Asset is outside the active scope")
		return
	}
	bindingRole := strings.TrimSpace(req.BindingRole)
	if bindingRole == "" {
		bindingRole = "primary_tracker"
	}
	now := time.Now().UTC()
	active, err := h.repos.Bindings.GetActiveByDevice(r.Context(), tenantID, dev.ID, now)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load active binding")
		return
	}
	if active != nil {
		if active.AssetID == assetID {
			if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
				middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
				return
			}
			middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
			return
		}
		if err := h.repos.Bindings.End(r.Context(), tenantID, active.ID, now); err != nil {
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to end active binding")
			return
		}
		h.auditAssetDeviceBinding(r.Context(), tenantID, claims.UserID, "asset_device_binding.ended", active.ID, bindingAuditMap(active), map[string]any{
			"asset_id": active.AssetID.String(), "device_id": active.DeviceID.String(), "binding_role": active.BindingRole, "status": "ended",
		}, map[string]any{"reason": "device_rebound"})
	}
	targetBindings, err := h.repos.Bindings.GetActiveByAsset(r.Context(), tenantID, assetID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load asset bindings")
		return
	}
	for _, targetBinding := range targetBindings {
		if targetBinding.DeviceID == dev.ID || bindingRole != "primary_tracker" || targetBinding.BindingRole != "primary_tracker" {
			continue
		}
		if err := h.repos.Bindings.End(r.Context(), tenantID, targetBinding.ID, now); err != nil {
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to end asset binding")
			return
		}
		h.auditAssetDeviceBinding(r.Context(), tenantID, claims.UserID, "asset_device_binding.ended", targetBinding.ID, bindingAuditMap(targetBinding), map[string]any{
			"asset_id": targetBinding.AssetID.String(), "device_id": targetBinding.DeviceID.String(), "binding_role": targetBinding.BindingRole, "status": "ended",
		}, map[string]any{"reason": "primary_tracker_replaced"})
	}
	binding := &repository.AssetDeviceBinding{
		TenantID:      tenantID,
		AssetID:       assetID,
		DeviceID:      dev.ID,
		BindingRole:   bindingRole,
		Status:        "active",
		EffectiveFrom: now,
		InstalledAt:   &now,
		Notes:         firstNonEmpty(strings.TrimSpace(req.Notes), "updated from device profile"),
	}
	if err := h.repos.Bindings.Bind(r.Context(), binding); err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset binding role")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to bind device asset")
		return
	}
	h.auditAssetDeviceBinding(r.Context(), tenantID, claims.UserID, "asset_device_binding.created", binding.ID, nil, bindingAuditMap(binding), map[string]any{"source": "device_asset_binding_api"})
	if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
}

func (h *DeviceHandler) UnbindAsset(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}
	if h.repos.Bindings == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Asset binding repository is unavailable")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return
	}
	now := time.Now().UTC()
	active, err := h.repos.Bindings.GetActiveByDevice(r.Context(), tenantID, dev.ID, now)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
				middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
				return
			}
			middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load active binding")
		return
	}
	if h.repos.Assets != nil {
		if _, err := h.repos.Assets.GetDetailScoped(r.Context(), tenantID, active.AssetID, scope); err != nil {
			middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Asset is outside the active scope")
			return
		}
	}
	if err := h.repos.Bindings.End(r.Context(), tenantID, active.ID, now); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to end active binding")
		return
	}
	h.auditAssetDeviceBinding(r.Context(), tenantID, claims.UserID, "asset_device_binding.ended", active.ID, bindingAuditMap(active), map[string]any{
		"asset_id": active.AssetID.String(), "device_id": active.DeviceID.String(), "binding_role": active.BindingRole, "status": "ended",
	}, map[string]any{"source": "device_asset_unbinding_api"})
	dev.BoundAsset = nil
	if err := h.enrichDeviceResponse(r.Context(), dev, scope); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device details")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceResponse(dev))
}

func (h *DeviceHandler) auditAssetDeviceBinding(ctx context.Context, tenantID uuid.UUID, rawActorID string, action string, bindingID uuid.UUID, before map[string]any, after map[string]any, metadata map[string]any) {
	if h.repos == nil || h.repos.Audits == nil {
		return
	}
	actorID, _ := uuid.Parse(rawActorID)
	_ = h.repos.Audits.Write(ctx, tenantID, actorID, action, "asset_device_binding", bindingID, before, after, metadata)
}

func bindingAuditMap(binding *repository.AssetDeviceBinding) map[string]any {
	if binding == nil {
		return nil
	}
	out := map[string]any{
		"asset_id":     binding.AssetID.String(),
		"device_id":    binding.DeviceID.String(),
		"binding_role": binding.BindingRole,
		"status":       binding.Status,
	}
	if !binding.EffectiveFrom.IsZero() {
		out["effective_from"] = binding.EffectiveFrom
	}
	if binding.EffectiveTo != nil {
		out["effective_to"] = *binding.EffectiveTo
	}
	if binding.Notes != "" {
		out["notes"] = binding.Notes
	}
	return out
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

func validDeviceOnlineStatusFilter(value string) bool {
	switch value {
	case "", "online", "offline", "unknown":
		return true
	}
	return false
}

func parseDeviceListFilter(r *http.Request, query listQuery) (repository.DeviceListFilter, bool) {
	values := r.URL.Query()
	filter := repository.DeviceListFilter{
		OrganizationID: query.OrganizationID,
		Keyword:        query.Keyword,
		Status:         query.Status,
		OnlineStatus:   strings.TrimSpace(values.Get("online_status")),
		DeviceType:     values.Get("device_type"),
		Protocol:       values.Get("protocol"),
		BindingState:   values.Get("binding_state"),
		Sort:           query.Sort,
		Page:           query.Page,
	}
	return filter, true
}

func (h *DeviceHandler) GetLocation(w http.ResponseWriter, r *http.Request) {
	dev, tenantID, ok := h.loadScopedDevice(w, r)
	if !ok {
		return
	}

	// Resolve by device id, not IMEI: the device list derives latest_telemetry_at by device id too,
	// and a device without identity rows has telemetry but no IMEI.
	loc, err := h.repos.Telemetry.GetLatestByDeviceID(r.Context(), tenantID, dev.ID)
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
	dev, _, ok := h.loadScopedDevice(w, r)
	return dev, ok
}

func (h *DeviceHandler) loadScopedDevice(w http.ResponseWriter, r *http.Request) (*repository.Device, uuid.UUID, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return nil, uuid.Nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return nil, uuid.Nil, false
	}
	scope, ok := h.resolveAccountScope(w, r, tenantID, claims.UserID)
	if !ok {
		return nil, uuid.Nil, false
	}

	dev, err := h.repos.Devices.GetByIDScoped(r.Context(), tenantID, id, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return nil, uuid.Nil, false
	}
	return dev, tenantID, true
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

func (h *DeviceHandler) createRequestedDeviceIdentities(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID, fallbackProtocol string, primaryType string, primaryValue string, identities []struct {
	Protocol        string `json:"protocol"`
	IdentityType    string `json:"identity_type"`
	RawValue        string `json:"raw_value"`
	NormalizedValue string `json:"normalized_value"`
	Status          string `json:"status"`
}) error {
	if strings.TrimSpace(primaryType) != "" || strings.TrimSpace(primaryValue) != "" {
		if strings.TrimSpace(primaryType) == "" || strings.TrimSpace(primaryValue) == "" {
			return repository.ErrInvalidArgument
		}
		if err := h.repos.Devices.CreateIdentity(ctx, &repository.DeviceIdentity{
			TenantID:     tenantID,
			DeviceID:     deviceID,
			Protocol:     fallbackProtocol,
			IdentityType: strings.TrimSpace(primaryType),
			RawValue:     strings.TrimSpace(primaryValue),
			Status:       "verified",
		}); err != nil {
			return err
		}
	}
	for _, item := range identities {
		if strings.TrimSpace(item.IdentityType) == "" && strings.TrimSpace(item.RawValue) == "" {
			continue
		}
		if err := h.repos.Devices.CreateIdentity(ctx, &repository.DeviceIdentity{
			TenantID:     tenantID,
			DeviceID:     deviceID,
			Protocol:     firstNonEmpty(strings.TrimSpace(item.Protocol), fallbackProtocol),
			IdentityType: strings.TrimSpace(item.IdentityType),
			RawValue:     strings.TrimSpace(item.RawValue),
			Status:       strings.TrimSpace(item.Status),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (h *DeviceHandler) writeDeviceMutationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "device.invalid_request", "Invalid device request")
	case errors.Is(err, repository.ErrDeviceSerialConflict):
		middleware.JSONError(w, http.StatusConflict, "device.serial_conflict", "Device serial number already exists")
	case errors.Is(err, repository.ErrDeviceIdentityConflict):
		middleware.JSONError(w, http.StatusConflict, "device.identity_conflict", "Device identity already exists")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to save device")
	}
}

func validDeviceStatus(status string) bool {
	switch status {
	case "active", "inactive", "suspended", "retired":
		return true
	default:
		return false
	}
}

func validDeviceLifecycleStatus(status string) bool {
	switch status {
	case "inventory", "installed", "repair", "lost", "retired":
		return true
	default:
		return false
	}
}
