package handler

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type AccessManagementHandler struct{ repos *repository.Repositories }

func NewAccessManagementHandler(repos *repository.Repositories) *AccessManagementHandler {
	return &AccessManagementHandler{repos: repos}
}

var accountSorts = []string{"username:asc", "username:desc", "display_name:asc", "display_name:desc", "created_at:asc", "created_at:desc", "updated_at:asc", "updated_at:desc", "last_login_at:asc", "last_login_at:desc"}
var roleSorts = []string{"name:asc", "name:desc", "code:asc", "code:desc", "created_at:asc", "created_at:desc", "updated_at:asc", "updated_at:desc"}

func (h *AccessManagementHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{DefaultSort: "created_at:desc", AllowedSorts: accountSorts})
	if !ok {
		return
	}
	if query.Status != "" && !stringInSlice(query.Status, []string{"active", "disabled", "locked"}) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid account status")
		return
	}
	var roleID *uuid.UUID
	if raw := r.URL.Query().Get("role_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid role ID")
			return
		}
		roleID = &id
	}
	scopeType := r.URL.Query().Get("scope_type")
	if scopeType != "" && !stringInSlice(scopeType, []string{"tenant", "organization"}) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid scope type")
		return
	}
	result, err := h.repos.Accounts.ListManagement(r.Context(), tenantID, repository.AccountListFilter{Page: query.Page, Keyword: query.Keyword, Status: query.Status, RoleID: roleID, ScopeType: scopeType, OrganizationID: query.OrganizationID, Sort: query.Sort})
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list accounts")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(result.Items, result.Pagination))
}

type accountCreateRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Locale      string `json:"locale"`
	Timezone    string `json:"timezone"`
}
type accountUpdateRequest struct {
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Locale      string `json:"locale"`
	Timezone    string `json:"timezone"`
}
type passwordResetRequest struct {
	NewPassword string `json:"new_password"`
}
type roleCreateRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
type roleUpdateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
type permissionReplaceRequest struct {
	PermissionIDs []uuid.UUID `json:"permission_ids"`
}
type bindingsReplaceRequest struct {
	Bindings []repository.AccountRoleBinding `json:"bindings"`
}

func (h *AccessManagementHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	var req accountCreateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if len(req.Password) < 8 {
		middleware.JSONError(w, http.StatusBadRequest, "account.invalid_password", "Password must contain at least 8 characters")
		return
	}
	if !validOptionalEmail(req.Email) {
		middleware.JSONError(w, http.StatusBadRequest, "account.invalid_email", "Invalid email address")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to hash password")
		return
	}
	account := &repository.Account{TenantID: tenantID, Username: req.Username, PasswordHash: hash, DisplayName: req.DisplayName, Email: req.Email, Phone: req.Phone, Locale: req.Locale, Timezone: req.Timezone}
	if err = h.repos.Accounts.CreateAccount(r.Context(), actorID, account); err != nil {
		h.writeAccountError(w, err)
		return
	}
	detail, err := h.repos.Accounts.GetDetail(r.Context(), tenantID, account.ID)
	if err != nil {
		h.writeAccountError(w, err)
		return
	}
	middleware.JSON(w, http.StatusCreated, detail)
}
func (h *AccessManagementHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	detail, err := h.repos.Accounts.GetDetail(r.Context(), tenantID, id)
	if err != nil {
		h.writeAccountError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, detail)
}
func (h *AccessManagementHandler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	var req accountUpdateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if !validOptionalEmail(req.Email) {
		middleware.JSONError(w, http.StatusBadRequest, "account.invalid_email", "Invalid email address")
		return
	}
	detail, err := h.repos.Accounts.UpdateProfile(r.Context(), tenantID, actorID, id, repository.AccountProfileUpdate{DisplayName: req.DisplayName, Email: req.Email, Phone: req.Phone, Locale: req.Locale, Timezone: req.Timezone})
	if err != nil {
		h.writeAccountError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, detail)
}
func (h *AccessManagementHandler) DisableAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	if err := h.repos.Accounts.Disable(r.Context(), tenantID, actorID, id); err != nil {
		h.writeAccountError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *AccessManagementHandler) EnableAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	if err := h.repos.Accounts.Enable(r.Context(), tenantID, actorID, id); err != nil {
		h.writeAccountError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *AccessManagementHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	var req passwordResetRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if len(req.NewPassword) < 8 {
		middleware.JSONError(w, http.StatusBadRequest, "account.invalid_password", "Password must contain at least 8 characters")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to hash password")
		return
	}
	if err = h.repos.Accounts.ResetPassword(r.Context(), tenantID, actorID, id, hash); err != nil {
		h.writeAccountError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *AccessManagementHandler) ListBindings(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	items, err := h.repos.Roles.ListAccountRoleBindings(r.Context(), tenantID, id)
	if err != nil {
		h.writeAccountError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, items)
}
func (h *AccessManagementHandler) ReplaceBindings(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "account")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "account")
	if !ok {
		return
	}
	var req bindingsReplaceRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if req.Bindings == nil {
		req.Bindings = []repository.AccountRoleBinding{}
	}
	if err := h.repos.Roles.ReplaceAccountRoleBindings(r.Context(), tenantID, actorID, id, req.Bindings); err != nil {
		h.writeAccountError(w, err)
		return
	}
	items, err := h.repos.Roles.ListAccountRoleBindings(r.Context(), tenantID, id)
	if err != nil {
		h.writeAccountError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, items)
}

func (h *AccessManagementHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{DefaultSort: "name:asc", AllowedSorts: roleSorts})
	if !ok {
		return
	}
	if query.Status != "" && !stringInSlice(query.Status, []string{"active", "archived"}) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid role status")
		return
	}
	result, err := h.repos.Roles.ListManagement(r.Context(), tenantID, repository.RoleListFilter{Page: query.Page, Keyword: query.Keyword, Status: query.Status, Sort: query.Sort})
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list roles")
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(result.Items, result.Pagination))
}
func (h *AccessManagementHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	var req roleCreateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	role := &repository.Role{Code: req.Code, Name: req.Name, Description: req.Description}
	if err := h.repos.Roles.CreateManagement(r.Context(), tenantID, actorID, role); err != nil {
		h.writeRoleError(w, err)
		return
	}
	middleware.JSON(w, http.StatusCreated, role)
}
func (h *AccessManagementHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "role")
	if !ok {
		return
	}
	role, err := h.repos.Roles.GetManagementDetail(r.Context(), tenantID, id)
	if err != nil {
		h.writeRoleError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, role)
}
func (h *AccessManagementHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "role")
	if !ok {
		return
	}
	var req roleUpdateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	role, err := h.repos.Roles.UpdateManagement(r.Context(), tenantID, actorID, id, req.Name, req.Description)
	if err != nil {
		h.writeRoleError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, role)
}
func (h *AccessManagementHandler) ArchiveRole(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "role")
	if !ok {
		return
	}
	if err := h.repos.Roles.Archive(r.Context(), tenantID, actorID, id); err != nil {
		h.writeRoleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *AccessManagementHandler) ReplacePermissions(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "role")
	if !ok {
		return
	}
	var req permissionReplaceRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if req.PermissionIDs == nil {
		req.PermissionIDs = []uuid.UUID{}
	}
	if err := h.repos.Roles.ReplacePermissions(r.Context(), tenantID, actorID, id, req.PermissionIDs); err != nil {
		h.writeRoleError(w, err)
		return
	}
	role, err := h.repos.Roles.GetManagementDetail(r.Context(), tenantID, id)
	if err != nil {
		h.writeRoleError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, role)
}
func (h *AccessManagementHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	_, _, ok := h.managementContext(w, r, "role")
	if !ok {
		return
	}
	items, err := h.repos.Roles.ListPermissions(r.Context(), repository.PermissionListFilter{Module: r.URL.Query().Get("module"), Keyword: r.URL.Query().Get("keyword")})
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list permissions")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *AccessManagementHandler) managementContext(w http.ResponseWriter, r *http.Request, domain string) (uuid.UUID, uuid.UUID, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return uuid.Nil, uuid.Nil, false
	}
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
	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, actorID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve account scope")
		return uuid.Nil, uuid.Nil, false
	}
	if scope == nil || !scope.HasTenantScope {
		middleware.JSONError(w, http.StatusForbidden, domain+".tenant_scope_required", "Tenant scope is required")
		return uuid.Nil, uuid.Nil, false
	}
	return tenantID, actorID, true
}
func resourceID(w http.ResponseWriter, r *http.Request, domain string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid "+domain+" ID")
		return uuid.Nil, false
	}
	return id, true
}
func validOptionalEmail(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	address, err := mail.ParseAddress(value)
	return err == nil && strings.EqualFold(address.Address, value)
}

func (h *AccessManagementHandler) writeAccountError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "account.not_found", "Account not found")
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "account.invalid_username", "Invalid account data")
	case errors.Is(err, repository.ErrInvalidRoleBinding):
		middleware.JSONError(w, http.StatusBadRequest, "account.invalid_role_binding", "Invalid role binding")
	case errors.Is(err, repository.ErrAccountSelfProtected):
		middleware.JSONError(w, http.StatusForbidden, "account.self_protected", "Current account is protected")
	case errors.Is(err, repository.ErrAccountUsernameConflict):
		middleware.JSONError(w, http.StatusConflict, "account.username_conflict", "Username already exists")
	case errors.Is(err, repository.ErrAccountEmailConflict):
		middleware.JSONError(w, http.StatusConflict, "account.email_conflict", "Email already exists")
	case errors.Is(err, repository.ErrLastTenantAdministrator):
		middleware.JSONError(w, http.StatusConflict, "account.last_tenant_admin", "At least one active tenant administrator is required")
	case errors.Is(err, repository.ErrAccountLocked), errors.Is(err, repository.ErrInvalidAccountStatus):
		middleware.JSONError(w, http.StatusConflict, "account.invalid_status", "Invalid account status transition")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Account operation failed")
	}
}
func (h *AccessManagementHandler) writeRoleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "role.not_found", "Role not found")
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "role.invalid_code", "Invalid role or permission")
	case errors.Is(err, repository.ErrSystemRoleProtected):
		middleware.JSONError(w, http.StatusForbidden, "role.system_protected", "System role is protected")
	case errors.Is(err, repository.ErrRoleCodeConflict):
		middleware.JSONError(w, http.StatusConflict, "role.code_conflict", "Role code already exists")
	case errors.Is(err, repository.ErrRoleInUse):
		middleware.JSONError(w, http.StatusConflict, "role.in_use", "Role is assigned to accounts")
	case errors.Is(err, repository.ErrRoleArchived):
		middleware.JSONError(w, http.StatusConflict, "role.archived", "Role is archived")
	case errors.Is(err, repository.ErrLastTenantAdministrator):
		middleware.JSONError(w, http.StatusConflict, "role.last_tenant_admin", "At least one active tenant administrator is required")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Role operation failed")
	}
}
