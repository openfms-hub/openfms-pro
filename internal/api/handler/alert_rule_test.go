package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestAlertRuleHandlerTenantScopeListCreateUpdate(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	ruleID := uuid.New()
	now := time.Now().UTC()
	repo := &fakeAlertRuleRepository{
		rules: []*repository.AlertRule{
			{
				ID:         ruleID,
				TenantUUID: tenantID,
				TenantID:   tenantID.String(),
				Code:       "overspeed_default",
				Name:       "Default Overspeed",
				Type:       "overspeed",
				Severity:   "warning",
				Enabled:    true,
				Condition:  json.RawMessage(`{"speed_kph_gt": 120}`),
				CreatedAt:  now,
				UpdatedAt:  now,
			},
		},
	}

	tenantScope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	listRec := serveAlertRuleRequest(t, repo, tenantScope, tenantID, accountID, http.MethodGet, "/api/alert-rules", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	listData := listBody["data"].(map[string]any)
	list := listData["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["name"] != "Default Overspeed" || listData["pagination"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("unexpected list payload: %#v", listBody)
	}

	createRec := serveAlertRuleRequest(t, repo, tenantScope, tenantID, accountID, http.MethodPost, "/api/alert-rules", []byte(`{
		"name":"Door Open Rule",
		"type":"door_open",
		"severity":"warning",
		"condition":{"door_open":true}
	}`))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create 201, got %d: %s", createRec.Code, createRec.Body.String())
	}
	if repo.created == nil || repo.created.Name != "Door Open Rule" || repo.created.Enabled != nil {
		t.Fatalf("unexpected create input: %#v", repo.created)
	}

	updateRec := serveAlertRuleRequest(t, repo, tenantScope, tenantID, accountID, http.MethodPut, "/api/alert-rules/"+ruleID.String(), []byte(`{
		"name":"Updated Rule",
		"type":"overspeed",
		"severity":"critical",
		"enabled":true,
		"condition":{"speed_kph_gt":100}
	}`))
	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected update 200, got %d: %s", updateRec.Code, updateRec.Body.String())
	}
	if repo.updatedID != ruleID.String() || repo.updated == nil || !*repo.updated.Enabled {
		t.Fatalf("unexpected update input id=%s input=%#v", repo.updatedID, repo.updated)
	}
}

func TestAlertRuleHandlerOrganizationScopeListEmptyAndWritesForbidden(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	ruleID := uuid.New()
	repo := &fakeAlertRuleRepository{
		rules: []*repository.AlertRule{
			{
				ID:         ruleID,
				TenantUUID: tenantID,
				TenantID:   tenantID.String(),
				Name:       "Hidden Rule",
				Type:       "overspeed",
				Severity:   "warning",
				Condition:  json.RawMessage(`{}`),
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			},
		},
	}
	orgScope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}

	listRec := serveAlertRuleRequest(t, repo, orgScope, tenantID, accountID, http.MethodGet, "/api/alert-rules", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	listData := listBody["data"].(map[string]any)
	if got := listData["items"].([]any); len(got) != 0 {
		t.Fatalf("expected empty organization-scope rule list, got %#v", got)
	}

	createRec := serveAlertRuleRequest(t, repo, orgScope, tenantID, accountID, http.MethodPost, "/api/alert-rules", []byte(`{
		"name":"Forbidden Rule",
		"type":"overspeed",
		"severity":"warning"
	}`))
	if createRec.Code != http.StatusForbidden {
		t.Fatalf("expected create 403, got %d: %s", createRec.Code, createRec.Body.String())
	}

	updateRec := serveAlertRuleRequest(t, repo, orgScope, tenantID, accountID, http.MethodPut, "/api/alert-rules/"+ruleID.String(), []byte(`{
		"name":"Forbidden Rule",
		"type":"overspeed",
		"severity":"warning"
	}`))
	if updateRec.Code != http.StatusForbidden {
		t.Fatalf("expected update 403, got %d: %s", updateRec.Code, updateRec.Body.String())
	}
}

func TestAlertRuleHandlerListRejectsInvalidSort(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeAlertRuleRepository{}

	rec := serveAlertRuleRequest(t, repo, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/alert-rules?sort=raw_sql:desc", nil)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "list.invalid_sort" {
		t.Fatalf("expected list.invalid_sort, got %#v", errBody)
	}
	if repo.listRulesWorkspaceCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", repo.listRulesWorkspaceCalls)
	}
}

func serveAlertRuleRequest(t *testing.T, alerts repository.AlertRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "alert-rule-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewAlertRuleHandler(&repository.Repositories{Alerts: alerts, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "alert-rule-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/alert-rules", h.List)
	router.Post("/api/alert-rules", h.Create)
	router.Put("/api/alert-rules/{id}", h.Update)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeAlertRuleRepository struct {
	rules                   []*repository.AlertRule
	created                 *repository.AlertRuleInput
	updated                 *repository.AlertRuleInput
	updatedID               string
	listRulesWorkspaceCalls int
}

func (r *fakeAlertRuleRepository) Create(ctx context.Context, a *repository.Alert) error {
	return nil
}

func (r *fakeAlertRuleRepository) GetByID(ctx context.Context, id uuid.UUID) (*repository.Alert, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeAlertRuleRepository) GetByIDScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) (*repository.Alert, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeAlertRuleRepository) List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*repository.Alert, error) {
	return nil, nil
}

func (r *fakeAlertRuleRepository) ListScoped(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool, scope *repository.AccountScope) ([]*repository.Alert, error) {
	return nil, nil
}

func (r *fakeAlertRuleRepository) ListWorkspace(ctx context.Context, tenantID string, filter repository.AlertListFilter, scope *repository.AccountScope) (*repository.PagedResult[*repository.AlertListItem], error) {
	return &repository.PagedResult[*repository.AlertListItem]{
		Items:      []*repository.AlertListItem{},
		Pagination: repository.NewPagination(filter.Page.Normalize(), 0),
	}, nil
}

func (r *fakeAlertRuleRepository) GetDetailScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) (*repository.AlertDetail, error) {
	return nil, repository.ErrNotFound
}

func (r *fakeAlertRuleRepository) ListEventsScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) ([]*repository.AlertTimelineEvent, error) {
	return nil, nil
}

func (r *fakeAlertRuleRepository) Acknowledge(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return nil
}

func (r *fakeAlertRuleRepository) Comment(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*repository.AlertTimelineEvent, error) {
	return nil, nil
}

func (r *fakeAlertRuleRepository) Close(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*repository.Alert, error) {
	return nil, nil
}

func (r *fakeAlertRuleRepository) ListRules(ctx context.Context, tenantID string) ([]*repository.AlertRule, error) {
	return r.rules, nil
}

func (r *fakeAlertRuleRepository) ListRulesWorkspace(ctx context.Context, tenantID string, filter repository.AlertRuleListFilter) (*repository.PagedResult[*repository.AlertRule], error) {
	r.listRulesWorkspaceCalls++
	return &repository.PagedResult[*repository.AlertRule]{
		Items:      r.rules,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(r.rules)),
	}, nil
}

func (r *fakeAlertRuleRepository) CreateRule(ctx context.Context, tenantID string, input repository.AlertRuleInput) (*repository.AlertRule, error) {
	r.created = &input
	enabled := false
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	return &repository.AlertRule{
		ID:        uuid.New(),
		TenantID:  tenantID,
		Name:      input.Name,
		Type:      input.Type,
		Severity:  input.Severity,
		Enabled:   enabled,
		Condition: input.Condition,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (r *fakeAlertRuleRepository) UpdateRule(ctx context.Context, tenantID string, id string, input repository.AlertRuleInput) (*repository.AlertRule, error) {
	r.updatedID = id
	r.updated = &input
	enabled := false
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	return &repository.AlertRule{
		ID:        uuid.MustParse(id),
		TenantID:  tenantID,
		Name:      input.Name,
		Type:      input.Type,
		Severity:  input.Severity,
		Enabled:   enabled,
		Condition: input.Condition,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}
