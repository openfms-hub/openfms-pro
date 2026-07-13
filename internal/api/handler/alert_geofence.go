package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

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

var alertListSorts = []string{
	"last_seen_at:desc",
	"last_seen_at:asc",
	"triggered_at:desc",
	"triggered_at:asc",
	"severity:desc",
	"severity:asc",
	"status:asc",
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
	query, ok := parseListQuery(w, r, listQueryOptions{
		DefaultSort:  "last_seen_at:desc",
		AllowedSorts: alertListSorts,
	})
	if !ok {
		return
	}
	filter, ok := parseAlertListFilter(w, r, query)
	if !ok {
		return
	}
	if !scope.CanUseOrganizationFilter(filter.OrganizationID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
		return
	}
	result, err := h.repos.Alerts.ListWorkspace(r.Context(), claims.TenantID, filter, scope)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid alert list filter")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list alerts")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newAlertListItemResponses(result.Items), result.Pagination))
}

func (h *AlertHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	detail, err := h.repos.Alerts.GetDetailScoped(r.Context(), id, scope)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Alert not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load alert")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertDetailResponse(detail))
}

func (h *AlertHandler) Events(w http.ResponseWriter, r *http.Request) {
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
	events, err := h.repos.Alerts.ListEventsScoped(r.Context(), id, scope)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Alert not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load alert events")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertTimelineEventResponses(events))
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

type alertCommentRequest struct {
	Comment string `json:"comment"`
}

func (h *AlertHandler) Comment(w http.ResponseWriter, r *http.Request) {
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
	if _, err := h.repos.Alerts.GetByIDScoped(r.Context(), id, scope); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Alert is outside account scope")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to authorize alert")
		return
	}
	var req alertCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	if strings.TrimSpace(req.Comment) == "" {
		middleware.JSONError(w, http.StatusBadRequest, "alert.comment_required", "Comment is required")
		return
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}
	event, err := h.repos.Alerts.Comment(r.Context(), id, userID, req.Comment)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "alert.comment_required", "Comment is required")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to comment alert")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertTimelineEventResponse(event))
}

func (h *AlertHandler) Close(w http.ResponseWriter, r *http.Request) {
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
	if _, err := h.repos.Alerts.GetByIDScoped(r.Context(), id, scope); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Alert is outside account scope")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to authorize alert")
		return
	}
	var req alertCommentRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}
	if _, err := h.repos.Alerts.Close(r.Context(), id, userID, req.Comment); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Alert not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to close alert")
		return
	}
	detail, err := h.repos.Alerts.GetDetailScoped(r.Context(), id, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to reload alert")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertDetailResponse(detail))
}

func parseAlertListFilter(w http.ResponseWriter, r *http.Request, query listQuery) (repository.AlertListFilter, bool) {
	values := r.URL.Query()
	var assetID *uuid.UUID
	if raw := values.Get("asset_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid asset ID")
			return repository.AlertListFilter{}, false
		}
		assetID = &parsed
	}
	var deviceID *string
	if raw := values.Get("device_id"); raw != "" {
		deviceID = &raw
	}
	status := query.Status
	if status == "pending" || status == "unacknowledged" {
		status = "active"
	}
	return repository.AlertListFilter{
		OrganizationID: query.OrganizationID,
		Keyword:        query.Keyword,
		Status:         status,
		Severity:       values.Get("severity"),
		Type:           values.Get("type"),
		AssetID:        assetID,
		DeviceID:       deviceID,
		Sort:           query.Sort,
		Page:           query.Page,
	}, true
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
