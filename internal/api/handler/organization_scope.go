package handler

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type OrganizationHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewOrganizationHandler(repos *repository.Repositories, msgs *auth.MessageStore) *OrganizationHandler {
	return &OrganizationHandler{repos: repos, msgs: msgs}
}

var organizationListSorts = []string{
	"updated_at:desc", "updated_at:asc",
	"created_at:desc", "created_at:asc",
	"name:asc", "name:desc",
	"code:asc", "code:desc",
}

var organizationTypes = []string{"company", "department", "fleet", "project", "region"}
var organizationStatuses = []string{"active", "inactive", "archived"}

func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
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
	query, ok := parseListQuery(w, r, listQueryOptions{
		DefaultSort:  "updated_at:desc",
		AllowedSorts: organizationListSorts,
	})
	if !ok {
		return
	}
	if query.Keyword == "" {
		query.Keyword = r.URL.Query().Get("search")
	}
	if query.OrganizationID == nil {
		if raw := r.URL.Query().Get("ancestor_id"); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid ancestor organization ID")
				return
			}
			query.OrganizationID = &parsed
		}
	}
	orgType := r.URL.Query().Get("type")
	if orgType != "" && !stringInSlice(orgType, organizationTypes) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid organization type")
		return
	}
	if query.Status != "" && !stringInSlice(query.Status, organizationStatuses) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid organization status")
		return
	}
	var parentID *uuid.UUID
	if raw := r.URL.Query().Get("parent_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid parent organization ID")
			return
		}
		parentID = &parsed
	}

	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, accountID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve organization scope")
		return
	}
	if !organizationFilterVisible(scope, query.OrganizationID) || !organizationFilterVisible(scope, parentID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
		return
	}

	organizations := filterOrganizations(scope.Organizations, query, orgType, parentID)
	sortOrganizations(organizations, query.Sort)
	total := len(organizations)
	start := query.Page.Offset()
	if start > total {
		start = total
	}
	end := start + query.Page.Normalize().PageSize
	if end > total {
		end = total
	}
	items := newOrganizationListItemResponses(organizations[start:end])
	middleware.JSON(w, http.StatusOK, newListResponse(items, repository.NewPagination(query.Page, total)))
}

func organizationFilterVisible(scope *repository.AccountScope, organizationID *uuid.UUID) bool {
	if organizationID == nil {
		return true
	}
	for _, org := range scope.Organizations {
		if org.ID == *organizationID {
			return true
		}
	}
	return false
}

func filterOrganizations(orgs []*repository.Organization, query listQuery, orgType string, parentID *uuid.UUID) []*repository.Organization {
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	var rootPath string
	if query.OrganizationID != nil {
		for _, org := range orgs {
			if org.ID == *query.OrganizationID {
				rootPath = strings.TrimRight(org.Path, "/")
				break
			}
		}
	}
	filtered := make([]*repository.Organization, 0, len(orgs))
	for _, org := range orgs {
		if rootPath != "" && org.Path != rootPath && !strings.HasPrefix(org.Path, rootPath+"/") {
			continue
		}
		if orgType != "" && org.Type != orgType {
			continue
		}
		if query.Status != "" && org.Status != query.Status {
			continue
		}
		if parentID != nil && (org.ParentID == nil || *org.ParentID != *parentID) {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(org.Name), keyword) && !strings.Contains(strings.ToLower(org.Code), keyword) {
			continue
		}
		filtered = append(filtered, org)
	}
	return filtered
}

func sortOrganizations(orgs []*repository.Organization, sortValue string) {
	sort.SliceStable(orgs, func(i, j int) bool {
		left, right := orgs[i], orgs[j]
		switch sortValue {
		case "updated_at:asc":
			return left.UpdatedAt.Before(right.UpdatedAt)
		case "created_at:desc":
			return left.CreatedAt.After(right.CreatedAt)
		case "created_at:asc":
			return left.CreatedAt.Before(right.CreatedAt)
		case "name:asc":
			return strings.ToLower(left.Name) < strings.ToLower(right.Name)
		case "name:desc":
			return strings.ToLower(left.Name) > strings.ToLower(right.Name)
		case "code:asc":
			return strings.ToLower(left.Code) < strings.ToLower(right.Code)
		case "code:desc":
			return strings.ToLower(left.Code) > strings.ToLower(right.Code)
		default:
			return left.UpdatedAt.After(right.UpdatedAt)
		}
	})
}

type organizationListItemResponse struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	ParentID  *string   `json:"parent_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	Path      string    `json:"path"`
	Depth     int       `json:"depth"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newOrganizationListItemResponses(orgs []*repository.Organization) []organizationListItemResponse {
	items := make([]organizationListItemResponse, 0, len(orgs))
	for _, org := range orgs {
		var parentID *string
		if org.ParentID != nil {
			value := org.ParentID.String()
			parentID = &value
		}
		items = append(items, organizationListItemResponse{
			ID: org.ID.String(), TenantID: org.TenantID.String(), ParentID: parentID,
			Code: org.Code, Name: org.Name, Type: org.Type, Status: org.Status,
			Path: org.Path, Depth: org.Depth, CreatedAt: org.CreatedAt, UpdatedAt: org.UpdatedAt,
		})
	}
	return items
}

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
