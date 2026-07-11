package repository

import "testing"

func TestPageRequestNormalizeDefaults(t *testing.T) {
	page := PageRequest{}.Normalize()
	if page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("expected defaults page=1 page_size=20, got %#v", page)
	}
	if page.Offset() != 0 {
		t.Fatalf("expected offset 0, got %d", page.Offset())
	}
}

func TestPageRequestNormalizeCapsPageSize(t *testing.T) {
	page := PageRequest{Page: 3, PageSize: 500}.Normalize()
	if page.Page != 3 || page.PageSize != 100 {
		t.Fatalf("expected page=3 page_size=100, got %#v", page)
	}
	if page.Offset() != 200 {
		t.Fatalf("expected offset 200, got %d", page.Offset())
	}
}

func TestNewPaginationComputesTotalPages(t *testing.T) {
	pagination := NewPagination(PageRequest{Page: 2, PageSize: 20}.Normalize(), 41)
	if pagination.Page != 2 || pagination.PageSize != 20 || pagination.Total != 41 || pagination.TotalPages != 3 {
		t.Fatalf("unexpected pagination: %#v", pagination)
	}
}

func TestNewPaginationHandlesZeroTotal(t *testing.T) {
	pagination := NewPagination(PageRequest{Page: 1, PageSize: 20}.Normalize(), 0)
	if pagination.TotalPages != 0 {
		t.Fatalf("expected zero total_pages, got %d", pagination.TotalPages)
	}
}
