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

type UserHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewUserHandler(repos *repository.Repositories, msgs *auth.MessageStore) *UserHandler {
	return &UserHandler{repos: repos, msgs: msgs}
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	hashed, err := auth.HashPassword(req.Password)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to hash password")
		return
	}

	user := &repository.User{
		Username:     req.Username,
		PasswordHash: hashed,
		Email:        req.Email,
		DisplayName:  req.DisplayName,
		TenantID:     claims.TenantID,
	}

	if err := h.repos.Users.Create(r.Context(), user); err != nil {
		middleware.JSONError(w, http.StatusConflict, "user.exists", "Username already exists")
		return
	}
	user.PasswordHash = ""
	middleware.JSON(w, http.StatusCreated, user)
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}

	user, err := h.repos.Users.GetByID(r.Context(), id)
	if err != nil || !userBelongsToTenant(user, claims.TenantID) {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "User not found")
		return
	}
	user.PasswordHash = ""
	middleware.JSON(w, http.StatusOK, user)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	users, err := h.repos.Users.List(r.Context(), claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list users")
		return
	}
	for i := range users {
		users[i].PasswordHash = ""
	}
	middleware.JSON(w, http.StatusOK, users)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}

	user, err := h.repos.Users.GetByID(r.Context(), id)
	if err != nil || !userBelongsToTenant(user, claims.TenantID) {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "User not found")
		return
	}

	var req struct {
		Email       *string `json:"email"`
		DisplayName *string `json:"display_name"`
		Password    *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.DisplayName != nil {
		user.DisplayName = *req.DisplayName
	}
	if req.Password != nil {
		hashed, err := auth.HashPassword(*req.Password)
		if err != nil {
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to hash password")
			return
		}
		user.PasswordHash = hashed
	}

	if err := h.repos.Users.Update(r.Context(), user); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update user")
		return
	}
	user.PasswordHash = ""
	middleware.JSON(w, http.StatusOK, user)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid user ID")
		return
	}

	user, err := h.repos.Users.GetByID(r.Context(), id)
	if err != nil || !userBelongsToTenant(user, claims.TenantID) {
		middleware.JSONError(w, http.StatusNotFound, "common.not_found", "User not found")
		return
	}

	if err := h.repos.Users.Delete(r.Context(), id); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to delete user")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func userBelongsToTenant(user *repository.User, claimTenantID string) bool {
	if user == nil {
		return false
	}
	if user.TenantUUID != uuid.Nil && user.TenantUUID.String() == claimTenantID {
		return true
	}
	return user.TenantID == claimTenantID
}

type RoleHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewRoleHandler(repos *repository.Repositories, msgs *auth.MessageStore) *RoleHandler {
	return &RoleHandler{repos: repos, msgs: msgs}
}

func (h *RoleHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	roles, err := h.repos.Roles.List(r.Context(), claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list roles")
		return
	}
	middleware.JSON(w, http.StatusOK, roles)
}

func (h *RoleHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	role := &repository.Role{
		Name:     req.Name,
		TenantID: claims.TenantID,
	}

	if err := h.repos.Roles.Create(r.Context(), role); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to create role")
		return
	}
	middleware.JSON(w, http.StatusCreated, role)
}

func (h *RoleHandler) AssignPermissions(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid role ID")
		return
	}

	var req struct {
		PermissionIDs []string `json:"permission_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}

	permIDs := make([]uuid.UUID, 0, len(req.PermissionIDs))
	for _, pid := range req.PermissionIDs {
		if parsed, err := uuid.Parse(pid); err == nil {
			permIDs = append(permIDs, parsed)
		}
	}

	if err := h.repos.Roles.AssignPermissions(r.Context(), id, permIDs); err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to assign permissions")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
