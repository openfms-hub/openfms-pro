package handler

import (
	"net/http"
	"strconv"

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
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid page")
			return repository.PageRequest{}, false
		}
		page = parsed
	}
	if raw := query.Get("page_size"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid page size")
			return repository.PageRequest{}, false
		}
		pageSize = parsed
	}
	return repository.PageRequest{Page: page, PageSize: pageSize}.Normalize(), true
}
