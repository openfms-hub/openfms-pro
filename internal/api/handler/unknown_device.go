package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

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
	if !scope.CanSeeUnknownDevices() {
		middleware.JSON(w, http.StatusOK, newUnknownDeviceResponses(nil))
		return
	}
	var status *string
	if value := r.URL.Query().Get("status"); value != "" {
		status = &value
	}

	devices, err := h.repos.Unknowns.List(r.Context(), &tenantID, status)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list unknown devices")
		return
	}
	middleware.JSON(w, http.StatusOK, newUnknownDeviceResponses(devices))
}

func (h *UnknownDeviceHandler) Ignore(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, h.repos.Unknowns.Ignore)
}

func (h *UnknownDeviceHandler) Block(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, h.repos.Unknowns.Block)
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
	if _, ok := h.authorizeUnknownDevice(w, r, id); !ok {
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
	h.writeUnknownDevice(w, r, id)
}

func (h *UnknownDeviceHandler) updateStatus(w http.ResponseWriter, r *http.Request, update func(context.Context, uuid.UUID) error) {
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
	if err := update(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Unknown device not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update unknown device")
		return
	}
	h.writeUnknownDevice(w, r, id)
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
