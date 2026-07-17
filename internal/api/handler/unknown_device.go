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

type UnknownDeviceHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewUnknownDeviceHandler(repos *repository.Repositories, msgs *auth.MessageStore) *UnknownDeviceHandler {
	return &UnknownDeviceHandler{repos: repos, msgs: msgs}
}

var unknownDeviceListSorts = []string{"last_seen_at:desc", "first_seen_at:desc", "seen_count:desc", "observation_count:desc"}

func (h *UnknownDeviceHandler) List(w http.ResponseWriter, r *http.Request) {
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
		AllowedSorts: unknownDeviceListSorts,
	})
	if !ok {
		return
	}
	if !scope.CanSeeUnknownDevices() {
		middleware.JSON(w, http.StatusOK, newListResponse(newUnknownDeviceResponses(nil), repository.NewPagination(query.Page, 0)))
		return
	}
	filter := parseUnknownDeviceListFilter(r, query)

	result, err := h.repos.Unknowns.ListUnknownDevicesWorkspace(r.Context(), tenantID, filter)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list unknown devices")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newUnknownDeviceResponses(result.Items), result.Pagination))
}

func parseUnknownDeviceListFilter(r *http.Request, query listQuery) repository.UnknownDeviceListFilter {
	values := r.URL.Query()
	return repository.UnknownDeviceListFilter{
		Status:   query.Status,
		Protocol: values.Get("protocol"),
		Keyword:  query.Keyword,
		Sort:     query.Sort,
		Page:     query.Page,
	}
}

func (h *UnknownDeviceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUnknownDeviceID(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device ID")
		return
	}
	if !h.requireUnknownDeviceMutationScope(w, r) {
		return
	}
	if _, ok := h.authorizeUnknownDevice(w, r, id); !ok {
		return
	}
	detail, err := h.repos.Unknowns.GetDetail(r.Context(), id, 10)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load unknown device")
		return
	}
	middleware.JSON(w, http.StatusOK, newUnknownDeviceDetailResponse(detail))
}

func (h *UnknownDeviceHandler) Ignore(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, "unknown_device.ignored", h.repos.Unknowns.Ignore)
}

func (h *UnknownDeviceHandler) Block(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, "unknown_device.blocked", h.repos.Unknowns.Block)
}

func (h *UnknownDeviceHandler) Claim(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := parseUnknownDeviceID(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device ID")
		return
	}
	if !h.requireUnknownDeviceMutationScope(w, r) {
		return
	}
	before, ok := h.authorizeUnknownDevice(w, r, id)
	if !ok {
		return
	}

	var req struct {
		DeviceID   string `json:"device_id"`
		IdentityID string `json:"identity_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	deviceID, err := uuid.Parse(req.DeviceID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}
	identityID, err := uuid.Parse(req.IdentityID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid identity ID")
		return
	}
	actorID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}

	if err := h.repos.Unknowns.Claim(r.Context(), id, deviceID, identityID, actorID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to claim unknown device")
		return
	}
	tenantID, _, _ := h.parseTenantAndActor(w, claims)
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "unknown_device.claimed", "unknown_device", id, unknownDeviceAuditMap(before), map[string]any{
		"status": "claimed", "device_id": deviceID.String(), "identity_id": identityID.String(),
	}, map[string]any{"source": "legacy_claim"})
	h.writeUnknownDevice(w, r, id)
}

func (h *UnknownDeviceHandler) ClaimNewDevice(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := parseUnknownDeviceID(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device ID")
		return
	}
	if !h.requireUnknownDeviceMutationScope(w, r) {
		return
	}
	if _, ok := h.authorizeUnknownDevice(w, r, id); !ok {
		return
	}

	var req struct {
		Device struct {
			Name            string `json:"name"`
			ModelID         string `json:"model_id"`
			ModelCode       string `json:"model_code"`
			SerialNo        string `json:"serial_no"`
			ProtocolHint    string `json:"protocol_hint"`
			Status          string `json:"status"`
			LifecycleStatus string `json:"lifecycle_status"`
		} `json:"device"`
		Identity struct {
			Status string `json:"status"`
		} `json:"identity"`
		AssetBinding struct {
			AssetID     string `json:"asset_id"`
			BindingRole string `json:"binding_role"`
		} `json:"asset_binding"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	tenantID, actorID, ok := h.parseTenantAndActor(w, claims)
	if !ok {
		return
	}
	var modelID *uuid.UUID
	if req.Device.ModelID != "" {
		parsed, err := uuid.Parse(req.Device.ModelID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid model ID")
			return
		}
		modelID = &parsed
	}
	var assetID *uuid.UUID
	if req.AssetBinding.AssetID != "" {
		parsed, err := uuid.Parse(req.AssetBinding.AssetID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset ID")
			return
		}
		assetID = &parsed
	}
	if req.Device.Status != "" && !validDeviceStatus(req.Device.Status) {
		middleware.JSONError(w, http.StatusBadRequest, "device.invalid_status", "Invalid device status")
		return
	}
	if req.Device.LifecycleStatus != "" && !validDeviceLifecycleStatus(req.Device.LifecycleStatus) {
		middleware.JSONError(w, http.StatusBadRequest, "device.invalid_lifecycle_status", "Invalid device lifecycle status")
		return
	}

	result, err := h.repos.Unknowns.ClaimNewDevice(r.Context(), repository.UnknownDeviceClaimNewDevice{
		UnknownDeviceID: id,
		TenantID:        tenantID,
		ActorID:         actorID,
		DeviceName:      req.Device.Name,
		ModelID:         modelID,
		ModelCode:       req.Device.ModelCode,
		SerialNo:        req.Device.SerialNo,
		ProtocolHint:    req.Device.ProtocolHint,
		Status:          req.Device.Status,
		LifecycleStatus: req.Device.LifecycleStatus,
		IdentityStatus:  req.Identity.Status,
		AssetID:         assetID,
		BindingRole:     req.AssetBinding.BindingRole,
	})
	if err != nil {
		h.writeUnknownDeviceClaimError(w, err)
		return
	}
	if claimed := result.UnknownDevice; claimed != nil {
		writeHandlerAudit(r.Context(), h.repos, tenantID, actorID.String(), "unknown_device.claimed", "unknown_device", id, nil, unknownDeviceAuditMap(claimed), map[string]any{
			"mode": "new_device", "device_id": result.DeviceID.String(), "identity_id": result.IdentityID.String(),
		})
	}
	middleware.JSON(w, http.StatusOK, newUnknownDeviceResponse(result.UnknownDevice))
}

func (h *UnknownDeviceHandler) ClaimExistingDevice(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := parseUnknownDeviceID(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device ID")
		return
	}
	if !h.requireUnknownDeviceMutationScope(w, r) {
		return
	}
	if _, ok := h.authorizeUnknownDevice(w, r, id); !ok {
		return
	}

	var req struct {
		DeviceID string `json:"device_id"`
		Identity struct {
			Status string `json:"status"`
		} `json:"identity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	deviceID, err := uuid.Parse(req.DeviceID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}
	tenantID, actorID, ok := h.parseTenantAndActor(w, claims)
	if !ok {
		return
	}

	result, err := h.repos.Unknowns.ClaimExistingDevice(r.Context(), repository.UnknownDeviceClaimExistingDevice{
		UnknownDeviceID: id,
		TenantID:        tenantID,
		ActorID:         actorID,
		DeviceID:        deviceID,
		IdentityStatus:  req.Identity.Status,
	})
	if err != nil {
		h.writeUnknownDeviceClaimError(w, err)
		return
	}
	if claimed := result.UnknownDevice; claimed != nil {
		writeHandlerAudit(r.Context(), h.repos, tenantID, actorID.String(), "unknown_device.claimed", "unknown_device", id, nil, unknownDeviceAuditMap(claimed), map[string]any{
			"mode": "existing_device", "device_id": result.DeviceID.String(), "identity_id": result.IdentityID.String(),
		})
	}
	middleware.JSON(w, http.StatusOK, newUnknownDeviceResponse(result.UnknownDevice))
}

func (h *UnknownDeviceHandler) BindAsset(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := parseUnknownDeviceID(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device ID")
		return
	}
	if !h.requireUnknownDeviceMutationScope(w, r) {
		return
	}
	device, ok := h.authorizeUnknownDevice(w, r, id)
	if !ok {
		return
	}
	if device.Status != "claimed" || device.ClaimedDeviceID == nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Unknown device must be claimed before binding an asset")
		return
	}

	var req struct {
		AssetID string `json:"asset_id"`
		Status  string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	assetID, err := uuid.Parse(req.AssetID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid asset ID")
		return
	}
	tenantID, actorID, ok := h.parseTenantAndActor(w, claims)
	if !ok {
		return
	}
	status := req.Status
	if status == "" {
		status = "active"
	}
	if h.repos.Bindings == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Asset-device binding repository is unavailable")
		return
	}
	binding := &repository.AssetDeviceBinding{
		TenantID:    tenantID,
		AssetID:     assetID,
		DeviceID:    *device.ClaimedDeviceID,
		Status:      status,
		InstalledAt: ptrTime(time.Now().UTC()),
		Notes:       "Created from unknown-device guided claim",
	}
	if err := h.repos.Bindings.Bind(r.Context(), binding); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to bind claimed unknown device to asset")
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, actorID.String(), "asset_device_binding.created", "asset_device_binding", binding.ID, nil, map[string]any{
		"asset_id": assetID.String(), "device_id": device.ClaimedDeviceID.String(), "status": status,
	}, map[string]any{"source": "unknown_device_bind_asset"})
	h.writeUnknownDevice(w, r, id)
}

func (h *UnknownDeviceHandler) updateStatus(w http.ResponseWriter, r *http.Request, action string, update func(context.Context, uuid.UUID) error) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := parseUnknownDeviceID(r)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device ID")
		return
	}
	if !h.requireUnknownDeviceMutationScope(w, r) {
		return
	}
	before, ok := h.authorizeUnknownDevice(w, r, id)
	if !ok {
		return
	}
	if err := update(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update unknown device")
		return
	}
	tenantID, _, _ := h.parseTenantAndActor(w, claims)
	after := unknownDeviceAuditMap(before)
	if after != nil {
		if action == "unknown_device.ignored" {
			after["status"] = "ignored"
		} else if action == "unknown_device.blocked" {
			after["status"] = "blocked"
		}
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, action, "unknown_device", id, unknownDeviceAuditMap(before), after, nil)
	h.writeUnknownDevice(w, r, id)
}

func (h *UnknownDeviceHandler) parseTenantAndActor(w http.ResponseWriter, claims *auth.Claims) (uuid.UUID, uuid.UUID, bool) {
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, uuid.Nil, false
	}
	actorID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return uuid.Nil, uuid.Nil, false
	}
	return tenantID, actorID, true
}

func (h *UnknownDeviceHandler) writeUnknownDeviceClaimError(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
		return
	}
	if errors.Is(err, repository.ErrInvalidArgument) {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid unknown device claim request")
		return
	}
	middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to claim unknown device")
}

func (h *UnknownDeviceHandler) writeUnknownDevice(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	device, err := h.repos.Unknowns.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load unknown device")
		return
	}
	middleware.JSON(w, http.StatusOK, newUnknownDeviceResponse(device))
}

func (h *UnknownDeviceHandler) authorizeUnknownDevice(w http.ResponseWriter, r *http.Request, id uuid.UUID) (*repository.UnknownDevice, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return nil, false
	}
	device, err := h.repos.Unknowns.GetByID(r.Context(), id)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
		return nil, false
	}
	if device.TenantHint == nil || *device.TenantHint != tenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
		return nil, false
	}
	return device, true
}

func (h *UnknownDeviceHandler) requireUnknownDeviceMutationScope(w http.ResponseWriter, r *http.Request) bool {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return false
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return false
	}
	if !scope.CanSeeUnknownDevices() {
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Unknown device management requires tenant scope")
		return false
	}
	return true
}

func parseUnknownDeviceID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "id"))
}

func ptrTime(value time.Time) *time.Time {
	return &value
}
