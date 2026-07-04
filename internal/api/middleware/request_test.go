package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDGeneratesAndExposesID(t *testing.T) {
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RequestIDFromContext(r.Context()) == "" {
			t.Fatal("expected request id in context")
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	headerID := rec.Header().Get(requestIDHeader)
	if headerID == "" {
		t.Fatal("expected X-Request-ID response header")
	}

	var body Response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.RequestID != headerID {
		t.Fatalf("expected body request_id %q, got %q", headerID, body.RequestID)
	}
}

func TestRequestIDTrustsValidInboundID(t *testing.T) {
	const inboundID = "client-request-123"
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := RequestIDFromContext(r.Context()); got != inboundID {
			t.Fatalf("expected context request id %q, got %q", inboundID, got)
		}
		JSONError(w, http.StatusBadRequest, "common.bad_request", "bad")
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	req.Header.Set(requestIDHeader, inboundID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get(requestIDHeader); got != inboundID {
		t.Fatalf("expected response header request id %q, got %q", inboundID, got)
	}

	var body Response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.RequestID != inboundID {
		t.Fatalf("expected body request_id %q, got %q", inboundID, body.RequestID)
	}
	if body.Error == nil || body.Error.Code != "common.bad_request" {
		t.Fatalf("expected structured error, got %#v", body.Error)
	}
}

func TestRecovererReturnsStructuredError(t *testing.T) {
	handler := RequestID(Recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})))

	req := httptest.NewRequest(http.MethodGet, "/api/panic", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
	headerID := rec.Header().Get(requestIDHeader)
	if headerID == "" {
		t.Fatal("expected X-Request-ID response header")
	}

	var body Response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.RequestID != headerID {
		t.Fatalf("expected body request_id %q, got %q", headerID, body.RequestID)
	}
	if body.Error == nil || body.Error.Code != "common.internal_error" {
		t.Fatalf("expected internal error body, got %#v", body.Error)
	}
}
