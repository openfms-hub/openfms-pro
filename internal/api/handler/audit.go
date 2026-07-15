package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type AuditHandler struct{ repos *repository.Repositories }

func NewAuditHandler(repos *repository.Repositories) *AuditHandler {
	return &AuditHandler{repos: repos}
}

var auditSorts = []string{
	"occurred_at:desc", "occurred_at:asc",
	"action:asc", "action:desc",
	"resource_type:asc", "resource_type:desc",
}

func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.auditContext(w, r)
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{DefaultSort: "occurred_at:desc", AllowedSorts: auditSorts})
	if !ok {
		return
	}
	actorID, ok := optionalUUIDQuery(w, r, "actor_account_id")
	if !ok {
		return
	}
	resourceID, ok := optionalUUIDQuery(w, r, "resource_id")
	if !ok {
		return
	}
	from, to, ok := parseAuditWindow(w, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if !ok {
		return
	}
	result, err := h.repos.Audits.List(r.Context(), tenantID, repository.AuditLogListFilter{
		Page:           query.Page,
		ActorAccountID: actorID,
		Action:         r.URL.Query().Get("action"),
		ResourceType:   r.URL.Query().Get("resource_type"),
		ResourceID:     resourceID,
		From:           from,
		To:             to,
		Keyword:        query.Keyword,
		Sort:           query.Sort,
	})
	if err != nil {
		h.writeAuditError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newListResponse(result.Items, result.Pagination))
}

func (h *AuditHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.auditContext(w, r)
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "audit")
	if !ok {
		return
	}
	item, err := h.repos.Audits.GetByID(r.Context(), tenantID, id)
	if err != nil {
		h.writeAuditError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, item)
}

func (h *AuditHandler) auditContext(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return uuid.Nil, false
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, false
	}
	accountID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return uuid.Nil, false
	}
	scope, err := h.repos.Orgs.ResolveAccountScope(r.Context(), tenantID, accountID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to resolve account scope")
		return uuid.Nil, false
	}
	if scope == nil || !scope.HasTenantScope {
		middleware.JSONError(w, http.StatusForbidden, "scope.tenant_required", "Tenant scope is required")
		return uuid.Nil, false
	}
	return tenantID, true
}

func parseAuditWindow(w http.ResponseWriter, rawFrom, rawTo string) (*time.Time, *time.Time, bool) {
	if rawFrom == "" && rawTo == "" {
		return nil, nil, true
	}
	if rawFrom == "" || rawTo == "" {
		middleware.JSONError(w, http.StatusBadRequest, "audit.invalid_time", "Both from and to are required")
		return nil, nil, false
	}
	from, fromErr := parseRequiredRFC3339(rawFrom)
	to, toErr := parseRequiredRFC3339(rawTo)
	if fromErr != nil || toErr != nil || !to.After(from) {
		middleware.JSONError(w, http.StatusBadRequest, "audit.invalid_time", "Invalid audit time window")
		return nil, nil, false
	}
	return &from, &to, true
}

func (h *AuditHandler) writeAuditError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "audit.not_found", "Audit log not found")
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "audit.invalid_time", "Invalid audit filter")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Audit operation failed")
	}
}
