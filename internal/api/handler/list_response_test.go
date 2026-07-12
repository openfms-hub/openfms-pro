package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type errorResponse struct {
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

func TestParsePageRequestDefaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/assets", nil)
	page, ok := parsePageRequest(httptest.NewRecorder(), req)
	if !ok {
		t.Fatal("expected parse ok")
	}
	if page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("unexpected page request: %#v", page)
	}
}

func TestParsePageRequestRejectsInvalidPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/assets?page=abc", nil)
	rec := httptest.NewRecorder()
	_, ok := parsePageRequest(rec, req)
	if ok {
		t.Fatal("expected parse failure")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "list.invalid_page" {
		t.Fatalf("expected list.invalid_page, got %q", body.Error.Code)
	}
}

func TestParsePageRequestRejectsInvalidPageSize(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/assets?page_size=abc", nil)
	rec := httptest.NewRecorder()
	_, ok := parsePageRequest(rec, req)
	if ok {
		t.Fatal("expected parse failure")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "list.invalid_page_size" {
		t.Fatalf("expected list.invalid_page_size, got %q", body.Error.Code)
	}
}

func TestParsePageRequestCapsPageSize(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/assets?page=2&page_size=500", nil)
	page, ok := parsePageRequest(httptest.NewRecorder(), req)
	if !ok {
		t.Fatal("expected parse ok")
	}
	if page.Page != 2 || page.PageSize != 100 {
		t.Fatalf("unexpected page request: %#v", page)
	}
}

func TestParseListQueryDefaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/assets", nil)
	query, ok := parseListQuery(httptest.NewRecorder(), req, listQueryOptions{
		DefaultSort:  "last_seen_at:desc",
		AllowedSorts: []string{"last_seen_at:desc", "last_seen_at:asc", "name:asc", "name:desc"},
	})
	if !ok {
		t.Fatal("expected query parsing to succeed")
	}
	if query.Page.Page != 1 || query.Page.PageSize != repository.DefaultPageSize {
		t.Fatalf("unexpected page defaults: %#v", query.Page)
	}
	if query.Sort != "last_seen_at:desc" {
		t.Fatalf("expected default sort, got %q", query.Sort)
	}
}

func TestParseListQueryRejectsInvalidSort(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/assets?sort=raw_sql:desc", nil)
	rec := httptest.NewRecorder()
	_, ok := parseListQuery(rec, req, listQueryOptions{
		DefaultSort:  "last_seen_at:desc",
		AllowedSorts: []string{"last_seen_at:desc", "last_seen_at:asc"},
	})
	if ok {
		t.Fatal("expected invalid sort to be rejected")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "list.invalid_sort" {
		t.Fatalf("expected list.invalid_sort, got %q", body.Error.Code)
	}
}

func TestParseListQueryParsesOrganizationID(t *testing.T) {
	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/assets?organization_id="+orgID.String(), nil)
	query, ok := parseListQuery(httptest.NewRecorder(), req, listQueryOptions{
		DefaultSort:  "last_seen_at:desc",
		AllowedSorts: []string{"last_seen_at:desc"},
	})
	if !ok {
		t.Fatal("expected query parsing to succeed")
	}
	if query.OrganizationID == nil || *query.OrganizationID != orgID {
		t.Fatalf("expected parsed organization ID %s, got %#v", orgID, query.OrganizationID)
	}
}
