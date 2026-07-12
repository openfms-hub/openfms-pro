package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type listResponse[T any] struct {
	Items      []T                   `json:"items"`
	Pagination repository.Pagination `json:"pagination"`
}

func newListResponse[T any](items []T, pagination repository.Pagination) listResponse[T] {
	if items == nil {
		items = []T{}
	}
	return listResponse[T]{Items: items, Pagination: pagination}
}

func parsePageRequest(w http.ResponseWriter, r *http.Request) (repository.PageRequest, bool) {
	query := r.URL.Query()
	page := 1
	pageSize := repository.DefaultPageSize

	if raw := query.Get("page"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_page", "Invalid page")
			return repository.PageRequest{}, false
		}
		page = parsed
	}
	if raw := query.Get("page_size"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_page_size", "Invalid page size")
			return repository.PageRequest{}, false
		}
		pageSize = parsed
	}
	return repository.PageRequest{Page: page, PageSize: pageSize}.Normalize(), true
}

type listQueryOptions struct {
	DefaultSort  string
	AllowedSorts []string
}

type listQuery struct {
	Page           repository.PageRequest
	Sort           string
	Keyword        string
	Status         string
	OrganizationID *uuid.UUID
}

func parseListQuery(w http.ResponseWriter, r *http.Request, opts listQueryOptions) (listQuery, bool) {
	page, ok := parsePageRequest(w, r)
	if !ok {
		return listQuery{}, false
	}
	query := r.URL.Query()
	sortValue := query.Get("sort")
	if sortValue == "" {
		sortValue = opts.DefaultSort
	}
	if !stringInSlice(sortValue, opts.AllowedSorts) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_sort", "Invalid sort")
		return listQuery{}, false
	}
	var orgID *uuid.UUID
	rawOrgID := query.Get("organization_id")
	if rawOrgID == "" {
		rawOrgID = query.Get("org_id")
	}
	if rawOrgID != "" {
		parsed, err := uuid.Parse(rawOrgID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid organization ID")
			return listQuery{}, false
		}
		orgID = &parsed
	}
	return listQuery{
		Page:           page,
		Sort:           sortValue,
		Keyword:        query.Get("keyword"),
		Status:         query.Get("status"),
		OrganizationID: orgID,
	}, true
}

func stringInSlice(value string, allowed []string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}
