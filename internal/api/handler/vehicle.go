package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type VehicleHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewVehicleHandler(repos *repository.Repositories, msgs *auth.MessageStore) *VehicleHandler {
	return &VehicleHandler{repos: repos, msgs: msgs}
}

func (h *VehicleHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		DeviceID        string `json:"device_id"`
		Plate           string `json:"plate"`
		PlateNo         string `json:"plate_no"`
		Code            string `json:"code"`
		Name            string `json:"name"`
		Model           string `json:"model"`
		VIN             string `json:"vin"`
		Brand           string `json:"brand"`
		Color           string `json:"color"`
		Status          string `json:"status"`
		LifecycleStatus string `json:"lifecycle_status"`
		FleetID         string `json:"fleet_id"`
		OrgID           string `json:"org_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	veh := &repository.Vehicle{
		Plate:           firstNonEmpty(req.PlateNo, req.Plate),
		Code:            req.Code,
		Name:            req.Name,
		Model:           req.Model,
		VIN:             req.VIN,
		Brand:           req.Brand,
		Color:           req.Color,
		Status:          req.Status,
		LifecycleStatus: req.LifecycleStatus,
		TenantID:        claims.TenantID,
	}
	if req.DeviceID != "" {
		devID, err := uuid.Parse(req.DeviceID)
		if err == nil {
			veh.DeviceID = &devID
		}
	}
	orgRaw := firstNonEmpty(req.OrgID, req.FleetID)
	if orgRaw != "" {
		fleetID, err := uuid.Parse(orgRaw)
		if err == nil {
			veh.FleetID = &fleetID
		}
	}

	if err := h.repos.Vehicles.Create(r.Context(), veh); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create vehicle")
		return
	}
	if tenantID, err := uuid.Parse(claims.TenantID); err == nil {
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "asset.created", "asset", veh.ID, nil, vehicleAuditMap(veh), map[string]any{"source": "vehicles_api"})
	}
	middleware.JSON(w, http.StatusCreated, newVehicleResponse(veh))
}

func (h *VehicleHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid vehicle ID")
		return
	}

	veh, err := h.repos.Vehicles.GetByID(r.Context(), id)
	if err != nil || veh.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Vehicle not found")
		return
	}
	middleware.JSON(w, http.StatusOK, newVehicleResponse(veh))
}

func (h *VehicleHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	var fleetID *uuid.UUID
	if fid := r.URL.Query().Get("fleet_id"); fid != "" {
		if parsed, err := uuid.Parse(fid); err == nil {
			fleetID = &parsed
		}
	}

	vehs, err := h.repos.Vehicles.List(r.Context(), claims.TenantID, fleetID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list vehicles")
		return
	}
	middleware.JSON(w, http.StatusOK, newVehicleResponses(vehs))
}

func (h *VehicleHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid vehicle ID")
		return
	}

	veh, err := h.repos.Vehicles.GetByID(r.Context(), id)
	if err != nil || veh.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Vehicle not found")
		return
	}

	before := vehicleAuditMap(veh)
	var req struct {
		DeviceID        *string `json:"device_id"`
		Plate           *string `json:"plate"`
		PlateNo         *string `json:"plate_no"`
		Code            *string `json:"code"`
		Name            *string `json:"name"`
		Model           *string `json:"model"`
		VIN             *string `json:"vin"`
		Brand           *string `json:"brand"`
		Color           *string `json:"color"`
		Status          *string `json:"status"`
		LifecycleStatus *string `json:"lifecycle_status"`
		FleetID         *string `json:"fleet_id"`
		OrgID           *string `json:"org_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	if req.DeviceID != nil {
		if *req.DeviceID == "" {
			veh.DeviceID = nil
		} else if devID, err := uuid.Parse(*req.DeviceID); err == nil {
			veh.DeviceID = &devID
		}
	}
	if req.Plate != nil {
		veh.Plate = *req.Plate
	}
	if req.PlateNo != nil {
		veh.Plate = *req.PlateNo
	}
	if req.Code != nil {
		veh.Code = *req.Code
	}
	if req.Name != nil {
		veh.Name = *req.Name
	}
	if req.Model != nil {
		veh.Model = *req.Model
	}
	if req.VIN != nil {
		veh.VIN = *req.VIN
	}
	if req.Brand != nil {
		veh.Brand = *req.Brand
	}
	if req.Color != nil {
		veh.Color = *req.Color
	}
	if req.Status != nil {
		veh.Status = *req.Status
	}
	if req.LifecycleStatus != nil {
		veh.LifecycleStatus = *req.LifecycleStatus
	}
	orgRaw := req.FleetID
	if req.OrgID != nil {
		orgRaw = req.OrgID
	}
	if orgRaw != nil {
		if *orgRaw == "" {
			veh.FleetID = nil
		} else if fid, err := uuid.Parse(*orgRaw); err == nil {
			veh.FleetID = &fid
		}
	}

	if err := h.repos.Vehicles.Update(r.Context(), veh); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update vehicle")
		return
	}
	if tenantID, err := uuid.Parse(claims.TenantID); err == nil {
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "asset.updated", "asset", veh.ID, before, vehicleAuditMap(veh), map[string]any{"source": "vehicles_api"})
	}
	middleware.JSON(w, http.StatusOK, newVehicleResponse(veh))
}

func (h *VehicleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid vehicle ID")
		return
	}

	veh, err := h.repos.Vehicles.GetByID(r.Context(), id)
	if err != nil || veh.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Vehicle not found")
		return
	}

	if err := h.repos.Vehicles.Delete(r.Context(), id); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to delete vehicle")
		return
	}
	if tenantID, err := uuid.Parse(claims.TenantID); err == nil {
		after := vehicleAuditMap(veh)
		if after != nil {
			after["status"] = "archived"
		}
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "asset.archived", "asset", veh.ID, vehicleAuditMap(veh), after, map[string]any{"source": "vehicles_api"})
	}
	w.WriteHeader(http.StatusNoContent)
}

type FleetHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewFleetHandler(repos *repository.Repositories, msgs *auth.MessageStore) *FleetHandler {
	return &FleetHandler{repos: repos, msgs: msgs}
}

func (h *FleetHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	fleet := &repository.Fleet{
		Name:        req.Name,
		Description: req.Description,
		TenantID:    claims.TenantID,
	}

	if err := h.repos.Fleets.Create(r.Context(), fleet); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create fleet")
		return
	}
	if tenantID, err := uuid.Parse(claims.TenantID); err == nil {
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "fleet.created", "fleet", fleet.ID, nil, fleetAuditMap(fleet), map[string]any{"source": "fleets_api"})
	}
	middleware.JSON(w, http.StatusCreated, newFleetResponse(fleet))
}

func (h *FleetHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid fleet ID")
		return
	}

	fleet, err := h.repos.Fleets.GetByID(r.Context(), id)
	if err != nil || fleet.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Fleet not found")
		return
	}
	middleware.JSON(w, http.StatusOK, newFleetResponse(fleet))
}

func (h *FleetHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	fleets, err := h.repos.Fleets.List(r.Context(), claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list fleets")
		return
	}
	middleware.JSON(w, http.StatusOK, newFleetResponses(fleets))
}

func (h *FleetHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid fleet ID")
		return
	}

	fleet, err := h.repos.Fleets.GetByID(r.Context(), id)
	if err != nil || fleet.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Fleet not found")
		return
	}

	before := fleetAuditMap(fleet)
	var req struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	if req.Name != nil {
		fleet.Name = *req.Name
	}
	if req.Description != nil {
		fleet.Description = *req.Description
	}

	if err := h.repos.Fleets.Update(r.Context(), fleet); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update fleet")
		return
	}
	if tenantID, err := uuid.Parse(claims.TenantID); err == nil {
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "fleet.updated", "fleet", fleet.ID, before, fleetAuditMap(fleet), map[string]any{"source": "fleets_api"})
	}
	middleware.JSON(w, http.StatusOK, newFleetResponse(fleet))
}

func (h *FleetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid fleet ID")
		return
	}

	fleet, err := h.repos.Fleets.GetByID(r.Context(), id)
	if err != nil || fleet.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Fleet not found")
		return
	}

	if err := h.repos.Fleets.Delete(r.Context(), id); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to delete fleet")
		return
	}
	if tenantID, err := uuid.Parse(claims.TenantID); err == nil {
		after := fleetAuditMap(fleet)
		if after != nil {
			after["status"] = "archived"
		}
		writeHandlerAudit(r.Context(), h.repos, tenantID, claims.UserID, "fleet.archived", "fleet", fleet.ID, fleetAuditMap(fleet), after, map[string]any{"source": "fleets_api"})
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Now().Add(-24 * time.Hour), nil
	}
	layouts := []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, &time.ParseError{Layout: time.RFC3339, Value: s}
}
