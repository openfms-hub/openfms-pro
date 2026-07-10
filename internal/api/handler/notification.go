package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type NotificationHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewNotificationHandler(repos *repository.Repositories, msgs *auth.MessageStore) *NotificationHandler {
	return &NotificationHandler{repos: repos, msgs: msgs}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}

	filter := repository.NotificationListFilter{Limit: 50}
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid limit")
			return
		}
		filter.Limit = limit
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = &status
	}

	records, err := h.repos.Notifications.ListVisible(r.Context(), tenantID, accountID, scope, filter)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list notifications")
		return
	}
	middleware.JSON(w, http.StatusOK, newNotificationResponses(records))
}

func (h *NotificationHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}

	count, err := h.repos.Notifications.UnreadCountVisible(r.Context(), tenantID, accountID, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to count notifications")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]int{"unread_count": count})
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid notification ID")
		return
	}
	record, err := h.repos.Notifications.MarkReadVisible(r.Context(), tenantID, accountID, scope, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Notification not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to mark notification read")
		return
	}
	middleware.JSON(w, http.StatusOK, newNotificationResponse(record))
}

func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}

	count, err := h.repos.Notifications.MarkAllReadVisible(r.Context(), tenantID, accountID, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to mark notifications read")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]int{"updated_count": count})
}

func (h *NotificationHandler) resolveScope(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, *repository.AccountScope, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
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
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	return tenantID, accountID, scope, ok
}
