package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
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
var organizationCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{2,64}$`)

func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _, scope, ok := h.resolveRequestScope(w, r)
	if !ok {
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
	if !h.validateOrganizationFilter(w, r, tenantID, query.OrganizationID, scope) || !h.validateOrganizationFilter(w, r, tenantID, parentID, scope) {
		return
	}

	result, err := h.repos.Orgs.ListManagement(r.Context(), tenantID, repository.OrganizationListFilter{
		Page:           query.Page,
		Keyword:        query.Keyword,
		Type:           orgType,
		Status:         query.Status,
		ParentID:       parentID,
		OrganizationID: query.OrganizationID,
		Sort:           query.Sort,
	}, scope)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_sort", "Invalid sort")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list organizations")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(newOrganizationListItemResponses(result.Items), result.Pagination))
}

func (h *OrganizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.resolveRequestScope(w, r)
	if !ok || !requireOrganizationTenantScope(w, scope) {
		return
	}
	var req organizationCreateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	name, ok := validateOrganizationName(w, req.Name)
	if !ok {
		return
	}
	code, ok := validateOrganizationCode(w, req.Code)
	if !ok {
		return
	}
	orgType, ok := validateOrganizationType(w, req.Type)
	if !ok {
		return
	}
	parentID, err := uuid.Parse(req.ParentID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid parent organization ID")
		return
	}
	if !h.validateOrganizationFilter(w, r, tenantID, &parentID, scope) {
		return
	}

	org := &repository.Organization{TenantID: tenantID, ParentID: &parentID, Name: name, Code: code, Type: orgType}
	if err := h.repos.Orgs.CreateOrganization(r.Context(), org); err != nil {
		h.writeOrganizationError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, actorID.String(), "organization.created", "organization", org.ID, nil, organizationAuditMap(org), nil)
	middleware.JSON(w, http.StatusCreated, newOrganizationListItemResponse(org))
}

func (h *OrganizationHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _, scope, ok := h.resolveRequestScope(w, r)
	if !ok {
		return
	}
	id, ok := organizationIDParam(w, r)
	if !ok {
		return
	}
	detail, err := h.repos.Orgs.GetDetail(r.Context(), tenantID, id, scope)
	if err != nil {
		h.writeOrganizationError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newOrganizationDetailResponse(detail))
}

func (h *OrganizationHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.resolveRequestScope(w, r)
	if !ok || !requireOrganizationTenantScope(w, scope) {
		return
	}
	id, ok := organizationIDParam(w, r)
	if !ok {
		return
	}
	var before map[string]any
	if detail, err := h.repos.Orgs.GetDetail(r.Context(), tenantID, id, scope); err == nil && detail != nil {
		before = organizationAuditMap(&detail.Organization)
	}
	var req organizationUpdateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	name, ok := validateOrganizationName(w, req.Name)
	if !ok {
		return
	}
	orgType, ok := validateOrganizationType(w, req.Type)
	if !ok {
		return
	}
	status, ok := validateOrganizationUpdateStatus(w, req.Status)
	if !ok {
		return
	}

	org := &repository.Organization{ID: id, TenantID: tenantID, Name: name, Type: orgType, Status: status}
	if err := h.repos.Orgs.UpdateOrganization(r.Context(), org); err != nil {
		h.writeOrganizationError(w, err)
		return
	}
	writeHandlerAudit(r.Context(), h.repos, tenantID, actorID.String(), "organization.updated", "organization", org.ID, before, organizationAuditMap(org), nil)
	middleware.JSON(w, http.StatusOK, newOrganizationListItemResponse(org))
}

func (h *OrganizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.resolveRequestScope(w, r)
	if !ok || !requireOrganizationTenantScope(w, scope) {
		return
	}
	id, ok := organizationIDParam(w, r)
	if !ok {
		return
	}
	var before map[string]any
	if detail, err := h.repos.Orgs.GetDetail(r.Context(), tenantID, id, scope); err == nil && detail != nil {
		before = organizationAuditMap(&detail.Organization)
	}
	if err := h.repos.Orgs.ArchiveOrganization(r.Context(), tenantID, id); err != nil {
		h.writeOrganizationError(w, err)
		return
	}
	after := map[string]any{"id": id.String(), "status": "archived"}
	writeHandlerAudit(r.Context(), h.repos, tenantID, actorID.String(), "organization.archived", "organization", id, before, after, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (h *OrganizationHandler) resolveRequestScope(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, *repository.AccountScope, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return uuid.Nil, uuid.Nil, nil, false
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, uuid.Nil, nil, false
	}
	accountID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return uuid.Nil, uuid.Nil, nil, false
	}
	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, accountID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve organization scope")
		return uuid.Nil, uuid.Nil, nil, false
	}
	return tenantID, accountID, scope, true
}

func (h *OrganizationHandler) validateOrganizationFilter(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID, id *uuid.UUID, scope *repository.AccountScope) bool {
	if id == nil {
		return true
	}
	if _, err := h.repos.Orgs.GetDetail(r.Context(), tenantID, *id, scope); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
			return false
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to validate organization scope")
		return false
	}
	return true
}

func requireOrganizationTenantScope(w http.ResponseWriter, scope *repository.AccountScope) bool {
	if scope == nil || !scope.HasTenantScope {
		middleware.JSONError(w, http.StatusForbidden, "organization.tenant_scope_required", "Tenant scope is required to manage organizations")
		return false
	}
	return true
}

func organizationIDParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid organization ID")
		return uuid.Nil, false
	}
	return id, true
}

func (h *OrganizationHandler) writeOrganizationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "organization.not_found", "Organization not found")
	case errors.Is(err, repository.ErrOrganizationCodeConflict):
		middleware.JSONError(w, http.StatusConflict, "organization.code_conflict", "Organization code already exists")
	case errors.Is(err, repository.ErrOrganizationRootProtected):
		middleware.JSONError(w, http.StatusConflict, "organization.root_protected", "Root organization is protected")
	case errors.Is(err, repository.ErrOrganizationParentInactive):
		middleware.JSONError(w, http.StatusConflict, "organization.parent_inactive", "Parent organization is inactive")
	case errors.Is(err, repository.ErrOrganizationHasActiveChildren):
		middleware.JSONError(w, http.StatusConflict, "organization.has_active_children", "Organization has active children")
	case errors.Is(err, repository.ErrOrganizationHasChildren):
		middleware.JSONError(w, http.StatusConflict, "organization.has_children", "Organization has children")
	case errors.Is(err, repository.ErrOrganizationInUse):
		middleware.JSONError(w, http.StatusConflict, "organization.in_use", "Organization is in use")
	case errors.Is(err, repository.ErrOrganizationArchived):
		middleware.JSONError(w, http.StatusConflict, "organization.archived", "Organization is archived")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Organization operation failed")
	}
}

type organizationCreateRequest struct {
	ParentID string `json:"parent_id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Type     string `json:"type"`
}

type organizationUpdateRequest struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

func decodeStrictJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Request body must contain one JSON object")
		return false
	}
	return true
}

func validateOrganizationName(w http.ResponseWriter, raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > 128 {
		middleware.JSONError(w, http.StatusBadRequest, "organization.invalid_name", "Organization name must be between 1 and 128 characters")
		return "", false
	}
	return name, true
}

func validateOrganizationCode(w http.ResponseWriter, raw string) (string, bool) {
	code := strings.TrimSpace(raw)
	if !organizationCodePattern.MatchString(code) {
		middleware.JSONError(w, http.StatusBadRequest, "organization.invalid_code", "Organization code is invalid")
		return "", false
	}
	return code, true
}

func validateOrganizationType(w http.ResponseWriter, raw string) (string, bool) {
	if !stringInSlice(raw, organizationTypes) {
		middleware.JSONError(w, http.StatusBadRequest, "organization.invalid_type", "Organization type is invalid")
		return "", false
	}
	return raw, true
}

func validateOrganizationUpdateStatus(w http.ResponseWriter, raw string) (string, bool) {
	if raw != "active" && raw != "inactive" {
		middleware.JSONError(w, http.StatusBadRequest, "organization.invalid_status", "Organization status is invalid")
		return "", false
	}
	return raw, true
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

type organizationDetailResponse struct {
	organizationListItemResponse
	ParentName        string `json:"parent_name"`
	DirectChildCount  int    `json:"direct_child_count"`
	DescendantCount   int    `json:"descendant_count"`
	DirectAssetCount  int    `json:"direct_asset_count"`
	AccountScopeCount int    `json:"account_scope_count"`
}

func newOrganizationListItemResponse(org *repository.Organization) organizationListItemResponse {
	var parentID *string
	if org.ParentID != nil {
		value := org.ParentID.String()
		parentID = &value
	}
	return organizationListItemResponse{
		ID: org.ID.String(), TenantID: org.TenantID.String(), ParentID: parentID,
		Code: org.Code, Name: org.Name, Type: org.Type, Status: org.Status,
		Path: org.Path, Depth: org.Depth, CreatedAt: org.CreatedAt, UpdatedAt: org.UpdatedAt,
	}
}

func newOrganizationListItemResponses(orgs []repository.Organization) []organizationListItemResponse {
	items := make([]organizationListItemResponse, 0, len(orgs))
	for i := range orgs {
		items = append(items, newOrganizationListItemResponse(&orgs[i]))
	}
	return items
}

func newOrganizationDetailResponse(detail *repository.OrganizationDetail) organizationDetailResponse {
	return organizationDetailResponse{
		organizationListItemResponse: newOrganizationListItemResponse(&detail.Organization),
		ParentName:                   detail.ParentName,
		DirectChildCount:             detail.DirectChildCount,
		DescendantCount:              detail.DescendantCount,
		DirectAssetCount:             detail.DirectAssetCount,
		AccountScopeCount:            detail.AccountScopeCount,
	}
}
