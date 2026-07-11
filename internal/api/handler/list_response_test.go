package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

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
