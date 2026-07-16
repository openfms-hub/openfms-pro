package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type SearchHandler struct {
	repos *repository.Repositories
}

func NewSearchHandler(repos *repository.Repositories) *SearchHandler {
	return &SearchHandler{repos: repos}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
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
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}
	filter, ok := parseSearchFilter(w, r)
	if !ok {
		return
	}
	if !scope.CanUseOrganizationFilter(filter.OrganizationID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside current scope")
		return
	}
	permissions, _ := auth.PermissionsFromContext(r.Context())
	filter.Types = allowedSearchTypes(filter.Types, permissions)
	if len(filter.Types) == 0 {
		middleware.JSON(w, http.StatusOK, searchResponse{Query: filter.Query, Items: []searchItemResponse{}})
		return
	}
	if h.repos == nil || h.repos.Search == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Search repository is unavailable")
		return
	}
	result, err := h.repos.Search.Search(r.Context(), tenantID, filter, scope)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid search parameter")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to search resources")
		return
	}
	middleware.JSON(w, http.StatusOK, newSearchResponse(result))
}

func parseSearchFilter(w http.ResponseWriter, r *http.Request) (repository.SearchFilter, bool) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(query)) < 2 {
		middleware.JSONError(w, http.StatusBadRequest, "search.query_too_short", "Search query must be at least 2 characters")
		return repository.SearchFilter{}, false
	}
	limit := 8
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 20 {
			middleware.JSONError(w, http.StatusBadRequest, "search.invalid_limit", "Search limit must be between 1 and 20")
			return repository.SearchFilter{}, false
		}
		limit = parsed
	}
	types, ok := parseSearchTypes(w, r.URL.Query().Get("types"))
	if !ok {
		return repository.SearchFilter{}, false
	}
	var orgID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("organization_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid organization ID")
			return repository.SearchFilter{}, false
		}
		orgID = &parsed
	}
	return repository.SearchFilter{
		Query:          query,
		Limit:          limit,
		Types:          types,
		OrganizationID: orgID,
	}, true
}

func parseSearchTypes(w http.ResponseWriter, raw string) ([]string, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, true
	}
	allowed := map[string]bool{
		repository.SearchTypeAsset:  true,
		repository.SearchTypeDevice: true,
		repository.SearchTypeDriver: true,
		repository.SearchTypeAlert:  true,
	}
	parts := strings.Split(raw, ",")
	types := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		typ := strings.TrimSpace(part)
		if typ == "" {
			continue
		}
		if !allowed[typ] {
			middleware.JSONError(w, http.StatusBadRequest, "search.invalid_type", "Unknown search type")
			return nil, false
		}
		if !seen[typ] {
			seen[typ] = true
			types = append(types, typ)
		}
	}
	return types, true
}

func allowedSearchTypes(requested []string, permissions []string) []string {
	permSet := permissionSet(permissions)
	candidates := requested
	if len(candidates) == 0 {
		candidates = []string{repository.SearchTypeAsset, repository.SearchTypeDevice, repository.SearchTypeDriver, repository.SearchTypeAlert}
	}
	allowed := make([]string, 0, len(candidates))
	for _, typ := range candidates {
		switch typ {
		case repository.SearchTypeAsset:
			if permSet["vehicle:read"] || permSet["asset:read"] {
				allowed = append(allowed, typ)
			}
		case repository.SearchTypeDevice:
			if permSet["device:read"] {
				allowed = append(allowed, typ)
			}
		case repository.SearchTypeDriver:
			if permSet["person:read"] {
				allowed = append(allowed, typ)
			}
		case repository.SearchTypeAlert:
			if permSet["alert:read"] {
				allowed = append(allowed, typ)
			}
		}
	}
	return allowed
}

type searchResponse struct {
	Query string               `json:"query"`
	Items []searchItemResponse `json:"items"`
}

type searchItemResponse struct {
	Type         string `json:"type"`
	ID           string `json:"id"`
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle,omitempty"`
	Status       string `json:"status,omitempty"`
	MatchedField string `json:"matched_field,omitempty"`
	Href         string `json:"href"`
}

func newSearchResponse(result *repository.SearchResult) searchResponse {
	if result == nil {
		return searchResponse{Items: []searchItemResponse{}}
	}
	items := make([]searchItemResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, searchItemResponse{
			Type:         item.Type,
			ID:           item.ID.String(),
			Title:        item.Title,
			Subtitle:     item.Subtitle,
			Status:       item.Status,
			MatchedField: item.MatchedField,
			Href:         item.Href,
		})
	}
	return searchResponse{Query: result.Query, Items: items}
}
