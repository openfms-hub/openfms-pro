package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type DeviceCatalogHandler struct {
	repos *repository.Repositories
}

func NewDeviceCatalogHandler(repos *repository.Repositories) *DeviceCatalogHandler {
	return &DeviceCatalogHandler{repos: repos}
}

func (h *DeviceCatalogHandler) ListVendors(w http.ResponseWriter, r *http.Request) {
	vendors, err := h.repos.DeviceCatalog.ListVendors(r.Context(), parseDeviceCatalogFilter(r))
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list device vendors")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceVendorResponses(vendors))
}

func (h *DeviceCatalogHandler) ListModels(w http.ResponseWriter, r *http.Request) {
	models, err := h.repos.DeviceCatalog.ListModels(r.Context(), parseDeviceCatalogFilter(r))
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list device models")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceModelResponses(models))
}

func (h *DeviceCatalogHandler) GetModel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device model ID")
		return
	}
	model, err := h.repos.DeviceCatalog.GetModel(r.Context(), id)
	if err != nil {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device model not found")
		return
	}
	middleware.JSON(w, http.StatusOK, newDeviceModelResponse(*model))
}

func parseDeviceCatalogFilter(r *http.Request) repository.DeviceCatalogFilter {
	q := r.URL.Query()
	return repository.DeviceCatalogFilter{
		Status:     q.Get("status"),
		DeviceType: q.Get("device_type"),
		Protocol:   q.Get("protocol"),
		Keyword:    q.Get("keyword"),
	}
}
