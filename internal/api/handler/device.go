package handler

import (
	"encoding/json"
	"errors"
	"net/http"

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
	middleware.JSON(w, http.StatusCreated, dev)
}

func (h *DeviceHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}

	dev, err := h.repos.Devices.GetByID(r.Context(), id)
	if err != nil || dev.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return
	}
	middleware.JSON(w, http.StatusOK, dev)
}

func (h *DeviceHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	devices, err := h.repos.Devices.List(r.Context(), claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list devices")
		return
	}
	middleware.JSON(w, http.StatusOK, devices)
}

func (h *DeviceHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}

	dev, err := h.repos.Devices.GetByID(r.Context(), id)
	if err != nil || dev.TenantID != claims.TenantID {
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
	middleware.JSON(w, http.StatusOK, dev)
}

func (h *DeviceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device ID")
		return
	}

	dev, err := h.repos.Devices.GetByID(r.Context(), id)
	if err != nil || dev.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device not found")
		return
	}

	if err := h.repos.Devices.Delete(r.Context(), id); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to delete device")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *DeviceHandler) GetLocation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	loc, err := h.repos.Telemetry.GetLatest(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "telemetry.not_found", "No telemetry data for device")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to query telemetry")
		return
	}
	middleware.JSON(w, http.StatusOK, loc)
}

func (h *DeviceHandler) GetTrack(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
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

	track, err := h.repos.Telemetry.GetTrack(r.Context(), id, from, to)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to query track")
		return
	}
	middleware.JSON(w, http.StatusOK, track)
}

func (h *DeviceHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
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

	stats, err := h.repos.Telemetry.GetStats(r.Context(), id, from, to)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to query stats")
		return
	}
	middleware.JSON(w, http.StatusOK, stats)
}
