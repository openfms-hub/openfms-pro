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

type AlertHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewAlertHandler(repos *repository.Repositories, msgs *auth.MessageStore) *AlertHandler {
	return &AlertHandler{repos: repos, msgs: msgs}
}

func (h *AlertHandler) List(w http.ResponseWriter, r *http.Request) {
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
	var deviceID *string
	var acknowledged *bool

	if d := r.URL.Query().Get("device_id"); d != "" {
		deviceID = &d
	}
	if s := r.URL.Query().Get("status"); s == "acknowledged" {
		b := true
		acknowledged = &b
	} else if s == "pending" {
		b := false
		acknowledged = &b
	}

	alerts, err := h.repos.Alerts.ListScoped(r.Context(), claims.TenantID, deviceID, acknowledged, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list alerts")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertResponses(alerts))
}

func (h *AlertHandler) Acknowledge(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid alert ID")
		return
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}

	alert, err := h.repos.Alerts.GetByID(r.Context(), id)
	if err != nil || alert.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Alert not found")
		return
	}
	if _, err := h.repos.Alerts.GetByIDScoped(r.Context(), id, scope); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Alert is outside account scope")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to authorize alert")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}

	if err := h.repos.Alerts.Acknowledge(r.Context(), id, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Alert not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to acknowledge alert")
		return
	}
	alert, err = h.repos.Alerts.GetByID(r.Context(), id)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to reload alert")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertResponse(alert))
}

type GeofenceHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewGeofenceHandler(repos *repository.Repositories, msgs *auth.MessageStore) *GeofenceHandler {
	return &GeofenceHandler{repos: repos, msgs: msgs}
}

var geofenceListSorts = []string{"created_at:desc", "created_at:asc", "updated_at:desc", "name:asc", "name:desc"}

func (h *GeofenceHandler) Create(w http.ResponseWriter, r *http.Request) {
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
	if !scope.CanManageTenantConfiguration() {
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Geofence management requires tenant scope")
		return
	}

	var req struct {
		Name     string `json:"name"`
		Geometry string `json:"geometry"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	gf := &repository.Geofence{
		Name:     req.Name,
		Geometry: req.Geometry,
		TenantID: claims.TenantID,
	}

	if err := h.repos.Geofences.Create(r.Context(), gf); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create geofence")
		return
	}
	middleware.JSON(w, http.StatusCreated, newGeofenceResponse(gf))
}

func (h *GeofenceHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid geofence ID")
		return
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}
	if !scope.CanManageTenantConfiguration() {
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Geofence management requires tenant scope")
		return
	}

	gf, err := h.repos.Geofences.GetByID(r.Context(), id)
	if err != nil || gf.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Geofence not found")
		return
	}
	middleware.JSON(w, http.StatusOK, newGeofenceResponse(gf))
}

func (h *GeofenceHandler) List(w http.ResponseWriter, r *http.Request) {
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
		DefaultSort:  "created_at:desc",
		AllowedSorts: geofenceListSorts,
	})
	if !ok {
		return
	}
	if !scope.CanManageTenantConfiguration() {
		middleware.JSON(w, http.StatusOK, newListResponse(newGeofenceResponses(nil), repository.NewPagination(query.Page, 0)))
		return
	}

	filter := parseGeofenceListFilter(r, query)
	result, err := h.repos.Geofences.ListGeofencesWorkspace(r.Context(), claims.TenantID, filter)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list geofences")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newGeofenceResponses(result.Items), result.Pagination))
}

func parseGeofenceListFilter(r *http.Request, query listQuery) repository.GeofenceListFilter {
	values := r.URL.Query()
	return repository.GeofenceListFilter{
		Keyword: query.Keyword,
		Status:  query.Status,
		Type:    values.Get("type"),
		Sort:    query.Sort,
		Page:    query.Page,
	}
}

func (h *GeofenceHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid geofence ID")
		return
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}
	if !scope.CanManageTenantConfiguration() {
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Geofence management requires tenant scope")
		return
	}

	gf, err := h.repos.Geofences.GetByID(r.Context(), id)
	if err != nil || gf.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Geofence not found")
		return
	}

	var req struct {
		Name     *string `json:"name"`
		Geometry *string `json:"geometry"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	if req.Name != nil {
		gf.Name = *req.Name
	}
	if req.Geometry != nil {
		gf.Geometry = *req.Geometry
	}

	if err := h.repos.Geofences.Update(r.Context(), gf); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update geofence")
		return
	}
	middleware.JSON(w, http.StatusOK, newGeofenceResponse(gf))
}

func (h *GeofenceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid geofence ID")
		return
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}
	if !scope.CanManageTenantConfiguration() {
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Geofence management requires tenant scope")
		return
	}

	gf, err := h.repos.Geofences.GetByID(r.Context(), id)
	if err != nil || gf.TenantID != claims.TenantID {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Geofence not found")
		return
	}

	if err := h.repos.Geofences.Delete(r.Context(), id); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to delete geofence")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func resolveHandlerAccountScope(w http.ResponseWriter, r *http.Request, repos *repository.Repositories, tenantID uuid.UUID, rawAccountID string) (*repository.AccountScope, bool) {
	accountID, err := uuid.Parse(rawAccountID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return nil, false
	}
	scope, err := repos.Orgs.ResolveAccountScope(r.Context(), tenantID, accountID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve account scope")
		return nil, false
	}
	return scope, true
}
