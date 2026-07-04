package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openfms-hub/open-fms/internal/api/middleware"
)

type fakeDBPing struct {
	err error
}

func (f fakeDBPing) PingContext(context.Context) error {
	return f.err
}

type fakeRedisPing struct {
	err error
}

func (f fakeRedisPing) Ping(context.Context) error {
	return f.err
}

func TestHealthLive(t *testing.T) {
	handler := middleware.RequestID(http.HandlerFunc(NewHealthHandler(nil, nil).Live))
	req := httptest.NewRequest(http.MethodGet, "/live", nil)
	req.Header.Set("X-Request-ID", "health-live-test")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("expected status ok, got %q", body.Status)
	}
	if body.RequestID != "health-live-test" {
		t.Fatalf("expected request_id health-live-test, got %q", body.RequestID)
	}
}

func TestHealthReadyOK(t *testing.T) {
	h := NewHealthHandler(fakeDBPing{}, fakeRedisPing{})
	handler := middleware.RequestID(http.HandlerFunc(h.Ready))
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("expected status ok, got %q", body.Status)
	}
	if body.Checks["database"].Status != "ok" {
		t.Fatalf("expected database ok, got %#v", body.Checks["database"])
	}
	if body.Checks["redis"].Status != "ok" {
		t.Fatalf("expected redis ok, got %#v", body.Checks["redis"])
	}
}

func TestHealthReadyUnavailable(t *testing.T) {
	h := NewHealthHandler(fakeDBPing{err: errors.New("db down")}, fakeRedisPing{})
	handler := middleware.RequestID(http.HandlerFunc(h.Ready))
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	var body HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "degraded" {
		t.Fatalf("expected status degraded, got %q", body.Status)
	}
	if body.Checks["database"].Status != "unavailable" {
		t.Fatalf("expected database unavailable, got %#v", body.Checks["database"])
	}
	if body.Checks["database"].Error == "" {
		t.Fatal("expected database error message")
	}
}
