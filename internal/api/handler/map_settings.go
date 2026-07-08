package handler

import (
	"net/http"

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
