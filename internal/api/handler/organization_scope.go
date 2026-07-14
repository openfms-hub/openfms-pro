package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type OrganizationScopeHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewOrganizationScopeHandler(repos *repository.Repositories, msgs *auth.MessageStore) *OrganizationScopeHandler {
	return &OrganizationScopeHandler{repos: repos, msgs: msgs}
}

func (h *OrganizationScopeHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	accountID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return
	}

	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, accountID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve organization scope")
		return
	}
	middleware.JSON(w, http.StatusOK, newOrganizationScopeResponse(scope))
}

type organizationScopeResponse struct {
	TenantID                 string                          `json:"tenant_id"`
	HasTenantScope           bool                            `json:"has_tenant_scope"`
	DirectScopes             []directScopeResponse           `json:"direct_scopes"`
	RootOrganizationIDs      []string                        `json:"root_organization_ids"`
	OrganizationIDs          []string                        `json:"organization_ids"`
	Organizations            []organizationScopeNodeResponse `json:"organizations"`
	AssetGroupIDs            []string                        `json:"asset_group_ids,omitempty"`
	AssetIDs                 []string                        `json:"asset_ids,omitempty"`
	DeviceIDs                []string                        `json:"device_ids,omitempty"`
	AllowUnassignedResources bool                            `json:"allow_unassigned_resources"`
	AllowUnknownDevices      bool                            `json:"allow_unknown_devices"`
}

type directScopeResponse struct {
	ScopeType string  `json:"scope_type"`
	ScopeID   *string `json:"scope_id"`
}

type organizationScopeNodeResponse struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parent_id"`
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Path     string  `json:"path"`
	Status   string  `json:"status"`
}

func newOrganizationScopeResponse(scope *repository.AccountScope) organizationScopeResponse {
	if scope == nil {
		return organizationScopeResponse{
			DirectScopes:        []directScopeResponse{},
			RootOrganizationIDs: []string{},
			OrganizationIDs:     []string{},
			Organizations:       []organizationScopeNodeResponse{},
		}
	}
	return organizationScopeResponse{
		TenantID:                 scope.TenantID.String(),
		HasTenantScope:           scope.HasTenantScope,
		DirectScopes:             newDirectScopeResponses(scope.DirectScopes),
		RootOrganizationIDs:      uuidStrings(scope.RootOrganizationIDs),
		OrganizationIDs:          uuidStrings(scope.OrganizationIDs),
		Organizations:            newOrganizationScopeNodeResponses(scope.Organizations),
		AssetGroupIDs:            uuidStrings(scope.AssetGroupIDs),
		AssetIDs:                 uuidStrings(scope.AssetIDs),
		DeviceIDs:                uuidStrings(scope.DeviceIDs),
		AllowUnassignedResources: scope.AllowUnassignedResources,
		AllowUnknownDevices:      scope.AllowUnknownDevices,
	}
}

func newDirectScopeResponses(scopes []repository.DirectScope) []directScopeResponse {
	out := make([]directScopeResponse, 0, len(scopes))
	for _, scope := range scopes {
		var scopeID *string
		if scope.ScopeID != nil {
			id := scope.ScopeID.String()
			scopeID = &id
		}
		out = append(out, directScopeResponse{ScopeType: scope.ScopeType, ScopeID: scopeID})
	}
	return out
}

func newOrganizationScopeNodeResponses(orgs []*repository.Organization) []organizationScopeNodeResponse {
	out := make([]organizationScopeNodeResponse, 0, len(orgs))
	for _, org := range orgs {
		var parentID *string
		if org.ParentID != nil {
			id := org.ParentID.String()
			parentID = &id
		}
		out = append(out, organizationScopeNodeResponse{
			ID:       org.ID.String(),
			ParentID: parentID,
			Code:     org.Code,
			Name:     org.Name,
			Type:     org.Type,
			Path:     org.Path,
			Status:   org.Status,
		})
	}
	return out
}

func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}
