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

func (h *DeviceCatalogHandler) CreateVendor(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := catalogActorContext(w, r)
	if !ok {
		return
	}
	var req deviceVendorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	vendor, err := h.repos.DeviceCatalog.CreateVendor(r.Context(), tenantID, actorID, repository.DeviceVendorInput{
		Code:     req.Code,
		Name:     req.Name,
		Status:   req.Status,
		Metadata: req.Metadata,
	})
	writeCatalogResponse(w, vendor, err, func(vendor *repository.DeviceVendor) deviceVendorResponse {
		return newDeviceVendorResponse(*vendor)
	})
}

func (h *DeviceCatalogHandler) UpdateVendor(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := catalogActorContext(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device vendor ID")
		return
	}
	var req deviceVendorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	vendor, err := h.repos.DeviceCatalog.UpdateVendor(r.Context(), tenantID, actorID, id, repository.DeviceVendorInput{
		Name:     req.Name,
		Status:   req.Status,
		Metadata: req.Metadata,
	})
	writeCatalogResponse(w, vendor, err, func(vendor *repository.DeviceVendor) deviceVendorResponse {
		return newDeviceVendorResponse(*vendor)
	})
}

func (h *DeviceCatalogHandler) CreateModel(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := catalogActorContext(w, r)
	if !ok {
		return
	}
	var req deviceModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	input, ok := req.repositoryInput(w, true)
	if !ok {
		return
	}
	model, err := h.repos.DeviceCatalog.CreateModel(r.Context(), tenantID, actorID, input)
	writeCatalogResponse(w, model, err, func(model *repository.DeviceModel) deviceModelResponse {
		return newDeviceModelResponse(*model)
	})
}

func (h *DeviceCatalogHandler) UpdateModel(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := catalogActorContext(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device model ID")
		return
	}
	var req deviceModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	input, ok := req.repositoryInput(w, false)
	if !ok {
		return
	}
	model, err := h.repos.DeviceCatalog.UpdateModel(r.Context(), tenantID, actorID, id, input)
	writeCatalogResponse(w, model, err, func(model *repository.DeviceModel) deviceModelResponse {
		return newDeviceModelResponse(*model)
	})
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

type deviceVendorRequest struct {
	Code     string         `json:"code"`
	Name     string         `json:"name"`
	Status   string         `json:"status"`
	Metadata map[string]any `json:"metadata"`
}

type deviceModelRequest struct {
	VendorID           string         `json:"vendor_id"`
	ModelCode          string         `json:"model_code"`
	Name               string         `json:"name"`
	DeviceType         string         `json:"device_type"`
	SupportedProtocols []string       `json:"supported_protocols"`
	Capabilities       map[string]any `json:"capabilities"`
	Status             string         `json:"status"`
	Metadata           map[string]any `json:"metadata"`
}

func (req deviceModelRequest) repositoryInput(w http.ResponseWriter, requireCode bool) (repository.DeviceModelInput, bool) {
	vendorID, err := uuid.Parse(req.VendorID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device vendor ID")
		return repository.DeviceModelInput{}, false
	}
	return repository.DeviceModelInput{
		VendorID:           vendorID,
		ModelCode:          req.ModelCode,
		Name:               req.Name,
		DeviceType:         req.DeviceType,
		SupportedProtocols: req.SupportedProtocols,
		Capabilities:       req.Capabilities,
		Status:             req.Status,
		Metadata:           req.Metadata,
	}, true
}

func catalogActorContext(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, uuid.Nil, false
	}
	actorID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return uuid.Nil, uuid.Nil, false
	}
	return tenantID, actorID, true
}

func writeCatalogResponse[T any, R any](w http.ResponseWriter, value *T, err error, mapper func(*T) R) {
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid device catalog request")
			return
		}
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Device catalog record not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Device catalog operation failed")
		return
	}
	middleware.JSON(w, http.StatusOK, mapper(value))
}
