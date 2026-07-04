package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/openfms-hub/open-fms/internal/api/middleware"
)

type HealthHandler struct {
	db interface {
		PingContext(context.Context) error
	}
	redis interface {
		Ping(context.Context) error
	}
	timeout time.Duration
}

type HealthResponse struct {
	Status    string                     `json:"status"`
	Checks    map[string]DependencyCheck `json:"checks,omitempty"`
	CheckedAt time.Time                  `json:"checked_at"`
	RequestID string                     `json:"request_id,omitempty"`
}

type DependencyCheck struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func NewHealthHandler(db interface {
	PingContext(context.Context) error
}, redis interface {
	Ping(context.Context) error
}) *HealthHandler {
	return &HealthHandler{
		db:      db,
		redis:   redis,
		timeout: 2 * time.Second,
	}
}

func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	writeHealth(w, r, http.StatusOK, HealthResponse{
		Status:    "ok",
		CheckedAt: time.Now().UTC(),
	})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	checks := map[string]DependencyCheck{
		"database": h.checkDatabase(r.Context()),
		"redis":    h.checkRedis(r.Context()),
	}

	status := "ok"
	code := http.StatusOK
	for _, check := range checks {
		if check.Status != "ok" {
			status = "degraded"
			code = http.StatusServiceUnavailable
			break
		}
	}

	writeHealth(w, r, code, HealthResponse{
		Status:    status,
		Checks:    checks,
		CheckedAt: time.Now().UTC(),
	})
}

func writeHealth(w http.ResponseWriter, r *http.Request, status int, resp HealthResponse) {
	resp.RequestID = middleware.RequestIDFromContext(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func (h *HealthHandler) checkDatabase(parent context.Context) DependencyCheck {
	if h.db == nil {
		return DependencyCheck{Status: "unavailable", Error: "database not configured"}
	}

	ctx, cancel := context.WithTimeout(parent, h.timeout)
	defer cancel()
	if err := h.db.PingContext(ctx); err != nil {
		return DependencyCheck{Status: "unavailable", Error: err.Error()}
	}
	return DependencyCheck{Status: "ok"}
}

func (h *HealthHandler) checkRedis(parent context.Context) DependencyCheck {
	if h.redis == nil {
		return DependencyCheck{Status: "unavailable", Error: "redis not configured"}
	}

	ctx, cancel := context.WithTimeout(parent, h.timeout)
	defer cancel()
	if err := h.redis.Ping(ctx); err != nil {
		return DependencyCheck{Status: "unavailable", Error: err.Error()}
	}
	return DependencyCheck{Status: "ok"}
}
