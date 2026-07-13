package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestAlertHandlerAcknowledgeOutOfScopeReturnsForbidden(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{
		byID: &repository.Alert{
			ID:         alertID,
			TenantUUID: tenantID,
			TenantID:   tenantID.String(),
			Type:       "overspeed",
			Severity:   "warning",
			Status:     "active",
			Title:      "Sibling Alert",
			Ts:         time.Now().UTC(),
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		},
		scopedGetErr: repository.ErrNotFound,
	}
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}

	rec := serveAlertRequest(t, alerts, scope, tenantID, accountID, http.MethodPatch, "/api/alerts/"+alertID.String()+"/acknowledge")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected acknowledge 403, got %d: %s", rec.Code, rec.Body.String())
	}
	if alerts.acknowledgedID != uuid.Nil {
		t.Fatalf("expected out-of-scope alert not to be acknowledged, got %s", alerts.acknowledgedID)
	}
	if alerts.gotScopedGetScope == nil {
		t.Fatalf("expected scoped get to receive account scope")
	}
}

func TestAlertHandlerListUsesResolvedScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{
		scopedList: []*repository.Alert{
			{
				ID:         alertID,
				TenantUUID: tenantID,
				TenantID:   tenantID.String(),
				Type:       "overspeed",
				Severity:   "warning",
				Status:     "active",
				Title:      "Visible Alert",
				Ts:         time.Now().UTC(),
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveAlertRequest(t, alerts, scope, tenantID, accountID, http.MethodGet, "/api/alerts")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	items := data["items"].([]any)
	pagination := data["pagination"].(map[string]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != alertID.String() {
		t.Fatalf("unexpected alert list items: %#v", data)
	}
	if int(pagination["total"].(float64)) != 1 {
		t.Fatalf("unexpected pagination: %#v", pagination)
	}
	if alerts.gotListScope == nil {
		t.Fatalf("expected scoped list to receive account scope")
	}
}

func TestAlertHandlerGetDetailAndEvents(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	assetDeviceID := uuid.New()
	deviceID := uuid.New()
	assetTelemetryAt := time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC)
	deviceTelemetryAt := time.Date(2026, 1, 1, 0, 2, 0, 0, time.UTC)
	alerts := &fakeScopedAlertRepository{
		detail: &repository.AlertDetail{
			Alert: &repository.Alert{
				ID:         alertID,
				TenantUUID: tenantID,
				TenantID:   tenantID.String(),
				Type:       "adas_warning",
				Severity:   "warning",
				Status:     "active",
				Title:      "ADAS Alert",
				Detail:     "Forward collision",
				Ts:         time.Now().UTC(),
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			},
			AssetRuntime: &repository.RuntimeSummary{
				FreshnessStatus:   repository.RuntimeFreshnessFresh,
				FreshnessReason:   "telemetry_recent",
				LatestTelemetryAt: &assetTelemetryAt,
				SourceDeviceID:    &assetDeviceID,
				SourceDeviceName:  "Asset GPS",
			},
			DeviceRuntime: &repository.RuntimeSummary{
				FreshnessStatus:   repository.RuntimeFreshnessStale,
				FreshnessReason:   "position_missing",
				LatestTelemetryAt: &deviceTelemetryAt,
				SourceDeviceID:    &deviceID,
				SourceDeviceName:  "Device GPS",
			},
		},
		events: []*repository.AlertTimelineEvent{
			{
				ID:         uuid.New(),
				TenantID:   tenantID,
				AlertID:    alertID,
				EventType:  "triggered",
				OccurredAt: time.Now().UTC(),
				Payload:    json.RawMessage(`{}`),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveAlertRequest(t, alerts, scope, tenantID, accountID, http.MethodGet, "/api/alerts/"+alertID.String())
	if rec.Code != http.StatusOK {
		t.Fatalf("expected detail 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal detail response: %v", err)
	}
	data := body["data"].(map[string]any)
	alert := data["alert"].(map[string]any)
	if alert["id"] != alertID.String() {
		t.Fatalf("unexpected detail payload: %#v", body)
	}
	assetRuntime := data["asset_runtime"].(map[string]any)
	if assetRuntime["freshness_status"] != string(repository.RuntimeFreshnessFresh) ||
		assetRuntime["freshness_reason"] != "telemetry_recent" ||
		assetRuntime["source_device_id"] != assetDeviceID.String() ||
		assetRuntime["source_device_name"] != "Asset GPS" {
		t.Fatalf("unexpected asset runtime payload: %#v", assetRuntime)
	}
	deviceRuntime := data["device_runtime"].(map[string]any)
	if deviceRuntime["freshness_status"] != string(repository.RuntimeFreshnessStale) ||
		deviceRuntime["freshness_reason"] != "position_missing" ||
		deviceRuntime["source_device_id"] != deviceID.String() ||
		deviceRuntime["source_device_name"] != "Device GPS" {
		t.Fatalf("unexpected device runtime payload: %#v", deviceRuntime)
	}

	rec = serveAlertRequest(t, alerts, scope, tenantID, accountID, http.MethodGet, "/api/alerts/"+alertID.String()+"/events")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected events 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAlertHandlerCommentRejectsEmptyBody(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{
		byID: &repository.Alert{ID: alertID, TenantUUID: tenantID, TenantID: tenantID.String()},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveAlertJSONRequest(t, alerts, scope, tenantID, accountID, http.MethodPost, "/api/alerts/"+alertID.String()+"/comments", `{"comment":"   "}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected empty comment 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAlertHandlerCloseUsesScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{
		byID: &repository.Alert{
			ID:         alertID,
			TenantUUID: tenantID,
			TenantID:   tenantID.String(),
			Status:     "active",
			Type:       "overspeed",
			Severity:   "warning",
			Title:      "Alert",
			Ts:         time.Now().UTC(),
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		},
		closed: &repository.Alert{
			ID:         alertID,
			TenantUUID: tenantID,
			TenantID:   tenantID.String(),
			Status:     "closed",
			Type:       "overspeed",
			Severity:   "warning",
			Title:      "Alert",
			Ts:         time.Now().UTC(),
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveAlertJSONRequest(t, alerts, scope, tenantID, accountID, http.MethodPatch, "/api/alerts/"+alertID.String()+"/close", `{"comment":"handled"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected close 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if alerts.closedID != alertID {
		t.Fatalf("expected close to call repository with %s, got %s", alertID, alerts.closedID)
	}
}

func TestAlertHandlerAcknowledgeCompatibilityRoute(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{
		byID: &repository.Alert{
			ID:         alertID,
			TenantUUID: tenantID,
			TenantID:   tenantID.String(),
			Status:     "active",
			Type:       "overspeed",
			Severity:   "warning",
			Title:      "Alert",
			Ts:         time.Now().UTC(),
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveAlertJSONRequest(t, alerts, scope, tenantID, accountID, http.MethodPatch, "/api/alerts/"+alertID.String()+"/ack", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected compatibility ack 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if alerts.acknowledgedID != alertID {
		t.Fatalf("expected compatibility ack to call repository with %s, got %s", alertID, alerts.acknowledgedID)
	}
}

func serveAlertRequest(t *testing.T, alerts repository.AlertRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAlertRequestWithBody(t, alerts, scope, tenantID, accountID, method, path, "")
}

func serveAlertJSONRequest(t *testing.T, alerts repository.AlertRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAlertRequestWithBody(t, alerts, scope, tenantID, accountID, method, path, body)
}

func serveAlertRequestWithBody(t *testing.T, alerts repository.AlertRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "alert-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewAlertHandler(&repository.Repositories{Alerts: alerts, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "alert-test-request-id")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/alerts", h.List)
	router.Get("/api/alerts/{id}", h.Get)
	router.Get("/api/alerts/{id}/events", h.Events)
	router.Patch("/api/alerts/{id}/ack", h.Acknowledge)
	router.Patch("/api/alerts/{id}/acknowledge", h.Acknowledge)
	router.Post("/api/alerts/{id}/comments", h.Comment)
	router.Patch("/api/alerts/{id}/close", h.Close)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeScopedAlertRepository struct {
	byID              *repository.Alert
	scopedGetErr      error
	scopedList        []*repository.Alert
	acknowledgedID    uuid.UUID
	closed            *repository.Alert
	closedID          uuid.UUID
	detail            *repository.AlertDetail
	events            []*repository.AlertTimelineEvent
	gotScopedGetScope *repository.AccountScope
	gotListScope      *repository.AccountScope
}

func (r *fakeScopedAlertRepository) Create(ctx context.Context, a *repository.Alert) error {
	return nil
}

func (r *fakeScopedAlertRepository) GetByID(ctx context.Context, id uuid.UUID) (*repository.Alert, error) {
	if r.byID == nil {
		return nil, repository.ErrNotFound
	}
	return r.byID, nil
}

func (r *fakeScopedAlertRepository) GetByIDScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) (*repository.Alert, error) {
	r.gotScopedGetScope = scope
	if r.scopedGetErr != nil {
		return nil, r.scopedGetErr
	}
	if r.byID == nil {
		return nil, repository.ErrNotFound
	}
	return r.byID, nil
}

func (r *fakeScopedAlertRepository) List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*repository.Alert, error) {
	return r.scopedList, nil
}

func (r *fakeScopedAlertRepository) ListScoped(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool, scope *repository.AccountScope) ([]*repository.Alert, error) {
	r.gotListScope = scope
	return r.scopedList, nil
}

func (r *fakeScopedAlertRepository) ListWorkspace(ctx context.Context, tenantID string, filter repository.AlertListFilter, scope *repository.AccountScope) (*repository.PagedResult[*repository.AlertListItem], error) {
	r.gotListScope = scope
	items := make([]*repository.AlertListItem, 0, len(r.scopedList))
	for _, alert := range r.scopedList {
		items = append(items, &repository.AlertListItem{Alert: *alert, LastSeenAt: alert.Ts})
	}
	return &repository.PagedResult[*repository.AlertListItem]{
		Items:      items,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(items)),
	}, nil
}

func (r *fakeScopedAlertRepository) GetDetailScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) (*repository.AlertDetail, error) {
	if r.detail == nil {
		if r.byID == nil {
			return nil, repository.ErrNotFound
		}
		return &repository.AlertDetail{Alert: r.byID, MediaHints: []repository.AlertMediaHint{}}, nil
	}
	return r.detail, nil
}

func (r *fakeScopedAlertRepository) ListEventsScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) ([]*repository.AlertTimelineEvent, error) {
	return r.events, nil
}

func (r *fakeScopedAlertRepository) Acknowledge(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	r.acknowledgedID = id
	return nil
}

func (r *fakeScopedAlertRepository) Comment(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*repository.AlertTimelineEvent, error) {
	return &repository.AlertTimelineEvent{
		ID:         uuid.New(),
		AlertID:    id,
		EventType:  "commented",
		OccurredAt: time.Now().UTC(),
		Payload:    json.RawMessage(`{}`),
	}, nil
}

func (r *fakeScopedAlertRepository) Close(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*repository.Alert, error) {
	r.closedID = id
	if r.closed != nil {
		return r.closed, nil
	}
	return r.byID, nil
}

func (r *fakeScopedAlertRepository) ListRules(ctx context.Context, tenantID string) ([]*repository.AlertRule, error) {
	return nil, nil
}

func (r *fakeScopedAlertRepository) ListRulesWorkspace(ctx context.Context, tenantID string, filter repository.AlertRuleListFilter) (*repository.PagedResult[*repository.AlertRule], error) {
	return &repository.PagedResult[*repository.AlertRule]{
		Items:      []*repository.AlertRule{},
		Pagination: repository.NewPagination(filter.Page.Normalize(), 0),
	}, nil
}

func (r *fakeScopedAlertRepository) CreateRule(ctx context.Context, tenantID string, input repository.AlertRuleInput) (*repository.AlertRule, error) {
	return nil, nil
}

func (r *fakeScopedAlertRepository) UpdateRule(ctx context.Context, tenantID string, id string, input repository.AlertRuleInput) (*repository.AlertRule, error) {
	return nil, nil
}
