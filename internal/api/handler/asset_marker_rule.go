package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type AssetMarkerRuleHandler struct {
	repos *repository.Repositories
}

func NewAssetMarkerRuleHandler(repos *repository.Repositories) *AssetMarkerRuleHandler {
	return &AssetMarkerRuleHandler{repos: repos}
}

func (h *AssetMarkerRuleHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(w, r)
	if !ok {
		return
	}
	items, err := h.repos.MarkerRules.List(r.Context(), tenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list asset marker rules")
		return
	}
	middleware.JSON(w, http.StatusOK, items)
}

func (h *AssetMarkerRuleHandler) Replace(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "auth.unauthorized", "Unauthorized")
		return
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	actorID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return
	}
	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, actorID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve account scope")
		return
	}
	if scope == nil || !scope.HasTenantScope {
		middleware.JSONError(w, http.StatusForbidden, "marker_rule.tenant_scope_required", "Tenant scope is required to manage marker rules")
		return
	}

	var req struct {
		Rules []assetMarkerRuleInput `json:"rules"`
	}
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	inputs := make([]repository.AssetMarkerRuleInput, 0, len(req.Rules))
	for _, rule := range req.Rules {
		inputs = append(inputs, repository.AssetMarkerRuleInput{
			ID:          parseOptionalUUID(rule.ID),
			AssetType:   rule.AssetType,
			StateKey:    rule.StateKey,
			IconKey:     rule.IconKey,
			Color:       rule.Color,
			Priority:    rule.Priority,
			Label:       rule.Label,
			Description: rule.Description,
			Enabled:     rule.Enabled,
		})
	}
	items, err := h.repos.MarkerRules.Replace(r.Context(), tenantID, actorID, inputs)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "marker_rule.invalid", "Invalid asset marker rule")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to save asset marker rules")
		return
	}
	middleware.JSON(w, http.StatusOK, items)
}

type assetMarkerRuleInput struct {
	ID          string `json:"id"`
	AssetType   string `json:"asset_type"`
	StateKey    string `json:"state_key"`
	IconKey     string `json:"icon_key"`
	Color       string `json:"color"`
	Priority    int    `json:"priority"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

func tenantIDFromClaims(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "auth.unauthorized", "Unauthorized")
		return uuid.Nil, false
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, false
	}
	return tenantID, true
}

func parseOptionalUUID(raw string) uuid.UUID {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil
	}
	return id
}
