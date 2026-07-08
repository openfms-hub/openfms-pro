package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type AlertRuleHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewAlertRuleHandler(repos *repository.Repositories, msgs *auth.MessageStore) *AlertRuleHandler {
	return &AlertRuleHandler{repos: repos, msgs: msgs}
}

func (h *AlertRuleHandler) List(w http.ResponseWriter, r *http.Request) {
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
		middleware.JSON(w, http.StatusOK, newAlertRuleResponses(nil))
		return
	}
	rules, err := h.repos.Alerts.ListRules(r.Context(), claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list alert rules")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertRuleResponses(rules))
}

func (h *AlertRuleHandler) Create(w http.ResponseWriter, r *http.Request) {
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
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Alert rule management requires tenant scope")
		return
	}
	input, ok := decodeAlertRuleInput(w, r)
	if !ok {
		return
	}
	rule, err := h.repos.Alerts.CreateRule(r.Context(), claims.TenantID, input)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create alert rule")
		return
	}
	middleware.JSON(w, http.StatusCreated, newAlertRuleResponse(rule))
}

func (h *AlertRuleHandler) Update(w http.ResponseWriter, r *http.Request) {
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
		middleware.JSONError(w, http.StatusForbidden, "common.forbidden", "Alert rule management requires tenant scope")
		return
	}
	id := chi.URLParam(r, "id")
	input, ok := decodeAlertRuleInput(w, r)
	if !ok {
		return
	}
	rule, err := h.repos.Alerts.UpdateRule(r.Context(), claims.TenantID, id, input)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update alert rule")
		return
	}
	middleware.JSON(w, http.StatusOK, newAlertRuleResponse(rule))
}

func decodeAlertRuleInput(w http.ResponseWriter, r *http.Request) (repository.AlertRuleInput, bool) {
	var req struct {
		Code               *string         `json:"code"`
		Name               string          `json:"name"`
		Type               string          `json:"type"`
		Severity           string          `json:"severity"`
		Enabled            *bool           `json:"enabled"`
		Condition          json.RawMessage `json:"condition"`
		Schedule           json.RawMessage `json:"schedule"`
		DedupWindowSeconds *int            `json:"dedup_window_seconds"`
		Metadata           json.RawMessage `json:"metadata"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return repository.AlertRuleInput{}, false
	}
	if req.Name == "" || req.Type == "" || req.Severity == "" {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Missing required alert rule fields")
		return repository.AlertRuleInput{}, false
	}
	return repository.AlertRuleInput{
		Code:               req.Code,
		Name:               req.Name,
		Type:               req.Type,
		Severity:           req.Severity,
		Enabled:            req.Enabled,
		Condition:          req.Condition,
		Schedule:           req.Schedule,
		DedupWindowSeconds: req.DedupWindowSeconds,
		Metadata:           req.Metadata,
	}, true
}
