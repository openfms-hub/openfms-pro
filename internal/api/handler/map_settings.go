package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type MapSettingsHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewMapSettingsHandler(repos *repository.Repositories, msgs *auth.MessageStore) *MapSettingsHandler {
	return &MapSettingsHandler{repos: repos, msgs: msgs}
}

func (h *MapSettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}

	settings, err := h.repos.MapSettings.Get(r.Context(), tenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to get map settings")
		return
	}
	middleware.JSON(w, http.StatusOK, settings)
}

func (h *MapSettingsHandler) ListProviders(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}

	providers, err := h.repos.MapSettings.ListProviders(r.Context(), tenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list map providers")
		return
	}
	middleware.JSON(w, http.StatusOK, providers)
}

func (h *MapSettingsHandler) SetDefaultProvider(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	providerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid map provider ID")
		return
	}

	settings, err := h.repos.MapSettings.SetDefaultProvider(r.Context(), tenantID, providerID)
	if err != nil {
		if errors.Is(err, repository.ErrMapProviderNotRenderable) {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Map provider is not renderable")
			return
		}
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Map provider not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to set default map provider")
		return
	}
	middleware.JSON(w, http.StatusOK, settings)
}
