# Product Runtime v1.6 Alert Detail And Disposition Workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn alerts into the first disposition-oriented Resource Workspace with paged list, scoped detail, timeline, acknowledge/comment/close actions, and Docker-backed verification.

**Architecture:** Extend the existing PostgreSQL repository and Chi handler patterns instead of introducing new services. Reuse v1.5 Resource Workspace primitives on the Web, with `/alerts` as the first operations workflow page rather than a simple legacy table.

**Tech Stack:** Go, Chi, PostgreSQL/PostGIS/TimescaleDB via Docker, React, TypeScript, Vitest, Playwright, existing Resource Workspace components.

---

## File Structure

Backend repository:

- Modify `internal/service/repository/alert.go`
  - Add alert workspace list filter/types.
  - Add alert detail/timeline DTOs.
  - Add scoped detail, timeline, acknowledge-with-comment, comment, and close repository methods.
  - Keep existing `Acknowledge(ctx, id, userID)` as a compatibility wrapper where practical.
- Modify `internal/service/repository/alert_test.go`
  - Add repository tests for paged list, detail, events, comment, close, and closed idempotency.

Backend handler/API:

- Modify `internal/api/handler/alert_geofence.go`
  - Update list handler to paged Resource Workspace response.
  - Add `Get`, `Events`, `Acknowledge`, `Comment`, and `Close` handlers.
  - Preserve `/alerts/{id}/ack`.
- Modify `internal/api/handler/response.go`
  - Add alert list/detail/timeline response DTOs.
- Modify `internal/api/router/router.go`
  - Register target alert routes.
- Modify `internal/api/handler/alert_geofence_test.go`
  - Update old list expectations.
  - Add handler tests for new routes and scope failures.

Web API/types:

- Modify `web/src/types/index.ts`
  - Add `AlertListItem`, `AlertDetail`, `AlertTimelineEvent`, and action input types.
  - Preserve compatibility with current `Alert` type where useful.
- Modify `web/src/api/client.ts`
  - Add `getAlertsPage`, `getAlertDetail`, `getAlertEvents`, `acknowledgeAlert`, `commentAlert`, and `closeAlert`.
  - Keep existing `acknowledgeAlert(id)` call signature compatible by allowing optional input.
- Modify `web/src/i18n/index.ts`
  - Add alert workspace, detail, timeline, and action labels in English and Chinese.

Web UI:

- Replace `web/src/pages/Alerts.tsx`
  - Move from legacy table to Resource Workspace.
  - Support filters, pagination, URL query state, `alert_id` auto-open, drawer detail, timeline, comments, acknowledge, and close.
- Modify `web/src/App.css`
  - Add small scoped styles for alert detail sections, timeline, and sticky drawer action area if existing styles are insufficient.
- Modify `web/src/test/pages/Alerts.test.tsx`
  - Replace old legacy assertions with Resource Workspace and workflow tests.
- Modify `web/src/test/api/client-2.test.ts`
  - Update alert client expectations.
- Add or modify `web/e2e/14-alert-workflow.spec.ts`
  - Cover alert workspace and disposition workflow.

Docs/status:

- Modify `docs/api-contract-v1.md`
  - Record v1.6 final alert list pagination and disposition endpoint behavior.
- Add `docs/product-runtime-v1.6-status.md`
  - Fill during final verification.
- Modify `docs/testing.md` only if new verification commands need to be documented.

Version:

- Modify `VERSION`
  - Set to `v1.6`.

---

## Task 1: Backend Alert Workspace List Contract

**Files:**
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/alert_test.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/response.go`
- Modify: `internal/api/handler/alert_geofence_test.go`

- [ ] **Step 1: Add failing repository test for paged alert list**

Add a test near `TestAlertRepositoryListScoped` in `internal/service/repository/alert_test.go`:

```go
func TestAlertRepositoryListWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	slug := "alert-workspace-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &orgID, "alert-workspace-asset")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Alert Workspace Device")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)
	seedAlert(t, db, tenantID, uuid.New(), &assetID, &deviceID, "Critical ADAS Alert")
	seedAlert(t, db, tenantID, uuid.New(), &assetID, &deviceID, "Warning Overspeed Alert")

	repo := NewAlertRepository(db)
	result, err := repo.ListWorkspace(ctx, tenantID.String(), AlertListFilter{
		Keyword:        "Alert",
		Status:         "active",
		Severity:       "warning",
		OrganizationID: &orgID,
		Sort:           "last_seen_at:desc",
		Page:           PageRequest{Page: 1, PageSize: 1},
	}, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListWorkspace returned error: %v", err)
	}
	if result.Pagination.Page != 1 || result.Pagination.PageSize != 1 || result.Pagination.Total != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one alert page item, got %d", len(result.Items))
	}
	if result.Items[0].AssetID == nil || *result.Items[0].AssetID != assetID {
		t.Fatalf("expected alert asset context, got %#v", result.Items[0])
	}
}
```

- [ ] **Step 2: Run repository test to verify failure**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestAlertRepositoryListWorkspacePaginatesAndFilters -count=1
```

Expected: FAIL because `AlertListFilter` and `ListWorkspace` do not exist.

- [ ] **Step 3: Add repository list types and interface method**

In `internal/service/repository/alert.go`, add types near `AlertRuleListFilter`:

```go
type AlertListFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Status         string
	Severity       string
	Type           string
	AssetID        *uuid.UUID
	DeviceID       *string
	Sort           string
	Page           PageRequest
}

type AlertListItem struct {
	Alert
	AssetName  string
	AssetCode  string
	DeviceName string
	RuleName   string
	LastSeenAt time.Time
}
```

Add to `AlertRepository`:

```go
ListWorkspace(ctx context.Context, tenantID string, filter AlertListFilter, scope *AccountScope) (*PagedResult[*AlertListItem], error)
```

- [ ] **Step 4: Implement `ListWorkspace` with safe sort allowlist**

Add helper functions in `internal/service/repository/alert.go`:

```go
func (r *pgAlertRepository) ListWorkspace(ctx context.Context, tenantID string, filter AlertListFilter, scope *AccountScope) (*PagedResult[*AlertListItem], error) {
	if scope == nil || !scope.HasBusinessScope() {
		page := filter.Page.Normalize()
		return &PagedResult[*AlertListItem]{Items: []*AlertListItem{}, Pagination: NewPagination(page, 0)}, nil
	}
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if scope.TenantID != uuid.Nil && scope.TenantID != resolvedTenantID {
		page := filter.Page.Normalize()
		return &PagedResult[*AlertListItem]{Items: []*AlertListItem{}, Pagination: NewPagination(page, 0)}, nil
	}
	page := filter.Page.Normalize()
	where, args, err := buildAlertListWhere(resolvedTenantID, filter, scope)
	if err != nil {
		return nil, err
	}
	sortExpr, err := alertListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM alerts alert `+alertListJoins()+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace alerts: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	rows, err := r.db.QueryContext(ctx, alertListSelect()+where+` ORDER BY `+sortExpr+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace alerts: %w", err)
	}
	defer rows.Close()
	items := []*AlertListItem{}
	for rows.Next() {
		item, err := scanAlertListItemRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*AlertListItem]{Items: items, Pagination: NewPagination(page, total)}, nil
}
```

Use existing `alertScopeCondition(scope, &args)` inside `buildAlertListWhere`. When `filter.OrganizationID` is set, verify it is visible through `scope.CanUseOrganizationFilter(filter.OrganizationID)` at handler level and add an asset org condition in repository.

Add sort helper:

```go
func alertListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "last_seen_at:desc":
		return "alert.last_seen_at DESC, alert.triggered_at DESC", nil
	case "last_seen_at:asc":
		return "alert.last_seen_at ASC, alert.triggered_at ASC", nil
	case "triggered_at:desc":
		return "alert.triggered_at DESC", nil
	case "triggered_at:asc":
		return "alert.triggered_at ASC", nil
	case "severity:desc":
		return "CASE alert.severity WHEN 'critical' THEN 3 WHEN 'warning' THEN 2 ELSE 1 END DESC, alert.last_seen_at DESC", nil
	case "severity:asc":
		return "CASE alert.severity WHEN 'critical' THEN 3 WHEN 'warning' THEN 2 ELSE 1 END ASC, alert.last_seen_at DESC", nil
	case "status:asc":
		return "alert.status ASC, alert.last_seen_at DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}
```

- [ ] **Step 5: Run repository test to verify pass**

Run the same Docker test command from Step 2.

Expected: PASS.

- [ ] **Step 6: Add failing handler test for paged list**

Update `TestAlertHandlerListUsesResolvedScope` in `internal/api/handler/alert_geofence_test.go` so it expects `data.items` and `data.pagination`, not a bare array:

```go
data := body["data"].(map[string]any)
items := data["items"].([]any)
pagination := data["pagination"].(map[string]any)
if len(items) != 1 || items[0].(map[string]any)["id"] != alertID.String() {
	t.Fatalf("unexpected alert list items: %#v", data)
}
if int(pagination["total"].(float64)) != 1 {
	t.Fatalf("unexpected pagination: %#v", pagination)
}
```

- [ ] **Step 7: Implement handler list query parsing**

In `internal/api/handler/alert_geofence.go`, define:

```go
var alertListSorts = []string{
	"last_seen_at:desc", "last_seen_at:asc",
	"triggered_at:desc", "triggered_at:asc",
	"severity:desc", "severity:asc",
	"status:asc",
}
```

Change `List` to use `parseListQuery`, validate `organization_id`, parse `severity`, `type`, `asset_id`, and `device_id`, then call `ListWorkspace`.

Return:

```go
middleware.JSON(w, http.StatusOK, newListResponse(newAlertListItemResponses(result.Items), result.Pagination))
```

- [ ] **Step 8: Add list response DTO**

In `internal/api/handler/response.go`, add:

```go
type alertListItemResponse struct {
	alertResponse
	AssetName  string    `json:"asset_name,omitempty"`
	AssetCode  string    `json:"asset_code,omitempty"`
	DeviceName string    `json:"device_name,omitempty"`
	RuleName   string    `json:"rule_name,omitempty"`
	LastSeenAt time.Time `json:"last_seen_at"`
}
```

Add `newAlertListItemResponse` and `newAlertListItemResponses`.

- [ ] **Step 9: Run handler tests**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'TestAlertHandlerListUsesResolvedScope|TestAlertHandlerAcknowledgeOutOfScopeReturnsForbidden' -count=1
```

Expected: PASS.

- [ ] **Step 10: Commit Task 1**

```bash
git add internal/service/repository/alert.go internal/service/repository/alert_test.go internal/api/handler/alert_geofence.go internal/api/handler/response.go internal/api/handler/alert_geofence_test.go
git commit -m "feat: add alert workspace list contract"
```

---

## Task 2: Backend Alert Detail, Timeline, And Disposition

**Files:**
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/alert_test.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/response.go`
- Modify: `internal/api/router/router.go`
- Modify: `internal/api/handler/alert_geofence_test.go`

- [ ] **Step 1: Write failing repository test for detail and timeline**

Add:

```go
func TestAlertRepositoryDetailAndEvents(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	alertID := uuid.New()
	eventID := uuid.New()
	slug := "alert-detail-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &orgID, "alert-detail-asset")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Alert Detail Device")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)
	_, err := db.ExecContext(ctx, `
		INSERT INTO events (id, tenant_id, asset_id, device_id, event_type, severity, ts, source, payload)
		VALUES ($1, $2, $3, $4, 'adas_warning', 'warning', NOW(), 'device', '{}'::jsonb)`,
		eventID, tenantID, assetID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed event: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alerts (id, tenant_id, asset_id, device_id, event_id, type, severity, status, fingerprint, title, description, triggered_at, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, 'adas_warning', 'warning', 'active', $6, 'ADAS Alert', 'Forward collision', NOW(), NOW())`,
		alertID, tenantID, assetID, deviceID, eventID, "fp-"+alertID.String(),
	)
	if err != nil {
		t.Fatalf("seed alert: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alert_events (tenant_id, alert_id, event_type, occurred_at, payload)
		VALUES ($1, $2, 'triggered', NOW(), '{"source":"test"}'::jsonb)`,
		tenantID, alertID,
	)
	if err != nil {
		t.Fatalf("seed alert event: %v", err)
	}

	repo := NewAlertRepository(db)
	detail, err := repo.GetDetailScoped(ctx, alertID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("GetDetailScoped returned error: %v", err)
	}
	if detail.Alert.ID != alertID || detail.Asset == nil || detail.Device == nil || detail.Event == nil {
		t.Fatalf("unexpected detail: %#v", detail)
	}
	events, err := repo.ListEventsScoped(ctx, alertID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListEventsScoped returned error: %v", err)
	}
	if len(events) != 1 || events[0].EventType != "triggered" {
		t.Fatalf("unexpected events: %#v", events)
	}
}
```

- [ ] **Step 2: Write failing repository test for comment and close**

Add:

```go
func TestAlertRepositoryCommentAndClose(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	alertID := uuid.New()
	accountID := uuid.New()
	slug := "alert-disposition-test-" + tenantID.String()
	seedTenant(t, db, tenantID, slug)
	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'Operator', 'active')`,
		accountID, tenantID, "operator-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
	seedAlert(t, db, tenantID, alertID, nil, nil, "Disposition Alert")
	repo := NewAlertRepository(db)

	if _, err := repo.Comment(ctx, alertID, accountID, "checked camera placeholder"); err != nil {
		t.Fatalf("Comment returned error: %v", err)
	}
	closed, err := repo.Close(ctx, alertID, accountID, "handled")
	if err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed status, got %#v", closed)
	}
	if _, err := repo.Close(ctx, alertID, accountID, "duplicate close"); err != nil {
		t.Fatalf("Close idempotent returned error: %v", err)
	}
	var closedEvents int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM alert_events WHERE tenant_id = $1 AND alert_id = $2 AND event_type = 'closed'`,
		tenantID, alertID,
	).Scan(&closedEvents); err != nil {
		t.Fatalf("count close events: %v", err)
	}
	if closedEvents != 1 {
		t.Fatalf("expected exactly one closed event, got %d", closedEvents)
	}
}
```

- [ ] **Step 3: Run repository tests to verify failure**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestAlertRepositoryDetailAndEvents|TestAlertRepositoryCommentAndClose' -count=1
```

Expected: FAIL because repository methods and types are missing.

- [ ] **Step 4: Add repository detail and event types**

In `internal/service/repository/alert.go`, add:

```go
type AlertDetail struct {
	Alert           *Alert
	Asset           *AlertAssetContext
	Device          *AlertDeviceContext
	Rule            *AlertRuleContext
	Event           *AlertEventContext
	MediaHints      []AlertMediaHint
}

type AlertAssetContext struct {
	ID        uuid.UUID
	Code      string
	Name      string
	AssetType string
	OrgID     *uuid.UUID
	OrgName   string
}

type AlertDeviceContext struct {
	ID         uuid.UUID
	Name       string
	DeviceType string
	Protocol   string
	ModelCode  string
}

type AlertRuleContext struct {
	ID       uuid.UUID
	Name     string
	Type     string
	Severity string
}

type AlertEventContext struct {
	ID        uuid.UUID
	EventType string
	Ts        time.Time
}

type AlertMediaHint struct {
	MediaType string
	ChannelNo string
	Status    string
}

type AlertTimelineEvent struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	AlertID          uuid.UUID
	EventType        string
	ActorAccountID   *uuid.UUID
	ActorDisplayName string
	OccurredAt       time.Time
	Payload          json.RawMessage
}
```

Add interface methods:

```go
GetDetailScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*AlertDetail, error)
ListEventsScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) ([]*AlertTimelineEvent, error)
Comment(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*AlertTimelineEvent, error)
Close(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*Alert, error)
```

- [ ] **Step 5: Implement repository methods**

Implementation rules:

- `GetDetailScoped` first calls `GetByIDScoped`.
- It loads related asset/device/rule/event/media context with separate simple queries.
- `ListEventsScoped` first calls `GetByIDScoped`, then queries `alert_events` joined to `accounts`.
- `Comment` rejects blank comments with `ErrInvalidArgument`.
- `Close` uses a transaction, locks the alert row with `FOR UPDATE`, returns current alert when already closed, updates `status = 'closed'`, sets `cleared_by`, `cleared_at`, and inserts one `closed` event.
- Preserve existing `Acknowledge`; then add an overload-style new method through a separate `AcknowledgeWithComment(ctx, id, userID, comment)` if needed by handler.

Use this payload helper:

```go
func alertEventPayload(comment string) string {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return `{}`
	}
	encoded, _ := json.Marshal(map[string]string{"comment": comment})
	return string(encoded)
}
```

- [ ] **Step 6: Run repository tests to verify pass**

Run the command from Step 3.

Expected: PASS.

- [ ] **Step 7: Add handler tests for new routes**

In `internal/api/handler/alert_geofence_test.go`, add tests:

```go
func TestAlertHandlerGetDetailAndEvents(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{
		detail: &repository.AlertDetail{
			Alert: &repository.Alert{
				ID: alertID, TenantUUID: tenantID, TenantID: tenantID.String(),
				Type: "adas_warning", Severity: "warning", Status: "active",
				Title: "ADAS Alert", Detail: "Forward collision",
				Ts: time.Now().UTC(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			},
		},
		events: []*repository.AlertTimelineEvent{
			{ID: uuid.New(), TenantID: tenantID, AlertID: alertID, EventType: "triggered", OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{}`)},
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

	rec = serveAlertRequest(t, alerts, scope, tenantID, accountID, http.MethodGet, "/api/alerts/"+alertID.String()+"/events")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected events 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAlertHandlerCommentRejectsEmptyBody(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	alerts := &fakeScopedAlertRepository{byID: &repository.Alert{ID: alertID, TenantUUID: tenantID, TenantID: tenantID.String()}}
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
		byID: &repository.Alert{ID: alertID, TenantUUID: tenantID, TenantID: tenantID.String(), Status: "active", Type: "overspeed", Severity: "warning", Title: "Alert"},
		closed: &repository.Alert{ID: alertID, TenantUUID: tenantID, TenantID: tenantID.String(), Status: "closed", Type: "overspeed", Severity: "warning", Title: "Alert"},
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
		byID: &repository.Alert{ID: alertID, TenantUUID: tenantID, TenantID: tenantID.String(), Status: "active", Type: "overspeed", Severity: "warning", Title: "Alert"},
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
```

Update `serveAlertRequest` to register:

```go
router.Get("/api/alerts/{id}", h.Get)
router.Get("/api/alerts/{id}/events", h.Events)
router.Patch("/api/alerts/{id}/ack", h.Acknowledge)
router.Patch("/api/alerts/{id}/acknowledge", h.Acknowledge)
router.Post("/api/alerts/{id}/comments", h.Comment)
router.Patch("/api/alerts/{id}/close", h.Close)
```

Add a JSON request helper:

```go
func serveAlertJSONRequest(t *testing.T, alerts repository.AlertRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAlertRequestWithBody(t, alerts, scope, tenantID, accountID, method, path, body)
}
```

Replace the body of `serveAlertRequest` with a call to the body-aware helper:

```go
func serveAlertRequest(t *testing.T, alerts repository.AlertRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAlertRequestWithBody(t, alerts, scope, tenantID, accountID, method, path, "")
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
	router.Post("/api/alerts/{id}/acknowledge", h.Acknowledge)
	router.Patch("/api/alerts/{id}/ack", h.Acknowledge)
	router.Patch("/api/alerts/{id}/acknowledge", h.Acknowledge)
	router.Post("/api/alerts/{id}/comments", h.Comment)
	router.Patch("/api/alerts/{id}/close", h.Close)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}
```

Extend `fakeScopedAlertRepository` with concrete fields and methods:

```go
detail   *repository.AlertDetail
events   []*repository.AlertTimelineEvent
closed   *repository.Alert
closedID uuid.UUID

func (r *fakeScopedAlertRepository) GetDetailScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) (*repository.AlertDetail, error) {
	if r.detail == nil {
		return nil, repository.ErrNotFound
	}
	return r.detail, nil
}

func (r *fakeScopedAlertRepository) ListEventsScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) ([]*repository.AlertTimelineEvent, error) {
	return r.events, nil
}

func (r *fakeScopedAlertRepository) Comment(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*repository.AlertTimelineEvent, error) {
	return &repository.AlertTimelineEvent{ID: uuid.New(), AlertID: id, EventType: "commented", OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{}`)}, nil
}

func (r *fakeScopedAlertRepository) Close(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*repository.Alert, error) {
	r.closedID = id
	if r.closed != nil {
		return r.closed, nil
	}
	return r.byID, nil
}
```

- [ ] **Step 8: Implement handler routes and responses**

In `internal/api/handler/alert_geofence.go`, add methods:

```go
func (h *AlertHandler) Get(w http.ResponseWriter, r *http.Request)
func (h *AlertHandler) Events(w http.ResponseWriter, r *http.Request)
func (h *AlertHandler) Comment(w http.ResponseWriter, r *http.Request)
func (h *AlertHandler) Close(w http.ResponseWriter, r *http.Request)
```

Add request parser:

```go
type alertCommentRequest struct {
	Comment string `json:"comment"`
}
```

Return `400 alert.comment_required` for blank comment in `Comment`.

In `internal/api/router/router.go`, register target routes under `/alerts`.

In `internal/api/handler/response.go`, add:

```go
func newAlertDetailResponse(detail *repository.AlertDetail) alertDetailResponse
func newAlertTimelineEventResponses(events []*repository.AlertTimelineEvent) []alertTimelineEventResponse
```

- [ ] **Step 9: Run handler tests**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'TestAlertHandler' -count=1
```

Expected: PASS.

- [ ] **Step 10: Commit Task 2**

```bash
git add internal/service/repository/alert.go internal/service/repository/alert_test.go internal/api/handler/alert_geofence.go internal/api/handler/response.go internal/api/router/router.go internal/api/handler/alert_geofence_test.go
git commit -m "feat: add alert detail and disposition APIs"
```

---

## Task 3: Web API, Types, And i18n

**Files:**
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client-2.test.ts`
- Modify: `web/src/i18n/index.ts`

- [ ] **Step 1: Write failing API client tests**

In `web/src/test/api/client-2.test.ts`, update alert tests:

```ts
it('getAlertsPage() calls GET /alerts with resource params', async () => {
  vi.mocked(api.get).mockResolvedValue({ data: { data: { items: [], pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 } } } })
  await getAlertsPage({ page: 2, page_size: 10, status: 'active' })
  expect(api.get).toHaveBeenCalledWith('/alerts', { params: { page: 2, page_size: 10, status: 'active' } })
})

it('getAlertDetail(id) calls GET /alerts/:id', async () => {
  vi.mocked(api.get).mockResolvedValue({ data: { data: { alert: { id: 'a1' } } } })
  await getAlertDetail('a1')
  expect(api.get).toHaveBeenCalledWith('/alerts/a1')
})

it('commentAlert(id, input) calls POST /alerts/:id/comments', async () => {
  vi.mocked(api.post).mockResolvedValue({ data: { data: { id: 'event-1' } } })
  await commentAlert('a1', { comment: 'checked' })
  expect(api.post).toHaveBeenCalledWith('/alerts/a1/comments', { comment: 'checked' })
})

it('closeAlert(id, input) calls PATCH /alerts/:id/close', async () => {
  vi.mocked(api.patch).mockResolvedValue({ data: { data: { alert: { id: 'a1', status: 'closed' } } } })
  await closeAlert('a1', { comment: 'handled' })
  expect(api.patch).toHaveBeenCalledWith('/alerts/a1/close', { comment: 'handled' })
})
```

- [ ] **Step 2: Run API tests to verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/api/client-2.test.ts
```

Expected: FAIL because helpers do not exist or still use `/ack`.

- [ ] **Step 3: Add Web types**

In `web/src/types/index.ts`, add:

```ts
export interface AlertListItem extends Alert {
  asset_name?: string
  asset_code?: string
  device_name?: string
  rule_name?: string
  triggered_at?: string
  last_seen_at?: string
}

export interface AlertTimelineEvent {
  id: string
  alert_id: string
  event_type: string
  actor_account_id?: string | null
  actor_display_name?: string | null
  occurred_at: string
  payload: Record<string, any>
}

export interface AlertDetail {
  alert: AlertListItem
  asset?: {
    id: string
    code?: string
    name?: string
    asset_type?: string
    org_id?: string | null
    org_name?: string
  } | null
  device?: {
    id: string
    name?: string
    device_type?: string
    protocol?: string
    model_code?: string
  } | null
  rule?: {
    id: string
    name?: string
    type?: string
    severity?: string
  } | null
  event?: {
    id: string
    event_type?: string
    ts?: string
  } | null
  media_hints?: Array<{
    media_type: string
    channel_no?: string
    status?: string
  }>
}

export interface AlertActionInput {
  comment?: string
}
```

- [ ] **Step 4: Add Web API helpers**

In `web/src/api/client.ts`, import new types and add:

```ts
export function getAlertsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: AlertListItem[] | PaginatedResponse<AlertListItem> } }>('/alerts', { params })
    .then(r => normalizePage(r.data.data))
}

export function getAlertDetail(id: string) {
  return api.get<any, { data: { data: AlertDetail } }>(`/alerts/${id}`).then(r => r.data.data)
}

export function getAlertEvents(id: string) {
  return api.get<any, { data: { data: AlertTimelineEvent[] } }>(`/alerts/${id}/events`).then(r => r.data.data)
}

export function acknowledgeAlert(id: string, input: AlertActionInput = {}) {
  return api.patch<any, { data: { data: AlertDetail } }>(`/alerts/${id}/acknowledge`, input).then(r => r.data.data)
}

export function commentAlert(id: string, input: Required<Pick<AlertActionInput, 'comment'>>) {
  return api.post<any, { data: { data: AlertTimelineEvent } }>(`/alerts/${id}/comments`, input).then(r => r.data.data)
}

export function closeAlert(id: string, input: AlertActionInput = {}) {
  return api.patch<any, { data: { data: AlertDetail } }>(`/alerts/${id}/close`, input).then(r => r.data.data)
}
```

Keep `getAlerts(params)` as a compatibility helper implemented via `getAlertsPage(params).then(page => page.items)`.

- [ ] **Step 5: Add i18n labels**

In `web/src/i18n/index.ts`, add English and Chinese keys under `alert`:

```ts
workspace_title: 'Alert Center',
status_filter: 'Alert Status',
severity_filter: 'Severity',
type_filter: 'Alert Type',
all_statuses: 'All Statuses',
all_severities: 'All Severities',
all_types: 'All Types',
drawer_title: 'Alert Detail',
summary: 'Summary',
context: 'Context',
evidence: 'Evidence',
timeline: 'Timeline',
comment: 'Comment',
add_comment: 'Add Comment',
close: 'Close',
closed: 'Closed',
last_seen: 'Last Seen',
triggered_at: 'Triggered At',
asset: 'Asset',
device: 'Device',
rule: 'Rule',
view_asset: 'View Asset',
view_track: 'View Track',
view_map: 'View Map',
view_rule: 'View Rule',
event_video_placeholder: 'Event video placeholder',
comment_placeholder: 'Add handling note',
comment_required: 'Comment is required',
```

Add matching Chinese strings.

- [ ] **Step 6: Run API unit tests**

Run:

```bash
cd web && npm run test:unit -- src/test/api/client-2.test.ts
```

Expected: PASS.

- [ ] **Step 7: Commit Task 3**

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/test/api/client-2.test.ts web/src/i18n/index.ts
git commit -m "feat: add alert workflow web contracts"
```

---

## Task 4: Alert Resource Workspace Page

**Files:**
- Modify: `web/src/pages/Alerts.tsx`
- Modify: `web/src/test/pages/Alerts.test.tsx`
- Modify: `web/src/App.css` if layout needs small styles

- [ ] **Step 1: Replace old tests with Resource Workspace expectations**

In `web/src/test/pages/Alerts.test.tsx`, mock:

```ts
getAlertsPage: vi.fn(),
getAlertDetail: vi.fn(),
getAlertEvents: vi.fn(),
acknowledgeAlert: vi.fn(),
commentAlert: vi.fn(),
closeAlert: vi.fn(),
getOrganizationScope: vi.fn(),
```

Add tests:

```ts
it('renders alert resource workspace filters and pagination', async () => {
  vi.mocked(getAlertsPage).mockResolvedValue({
    items: alertRows,
    pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
  })
  renderWithProviders(<Alerts />)
  expect(await screen.findByText('alert.workspace_title')).toBeInTheDocument()
  expect(screen.getByLabelText('common.search')).toBeInTheDocument()
  expect(screen.getByLabelText('alert.status_filter')).toBeInTheDocument()
  expect(screen.getByLabelText('alert.severity_filter')).toBeInTheDocument()
  expect(screen.getByLabelText('alert.type_filter')).toBeInTheDocument()
  expect(screen.getByRole('navigation', { name: 'resource.pagination' })).toBeInTheDocument()
})

it('resets page when status filter changes', async () => {
  renderWithProviders(<Alerts />, { initialEntries: ['/?page=2&page_size=20'] })
  await userEvent.selectOptions(await screen.findByLabelText('alert.status_filter'), 'active')
  await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, status: 'active' })))
})
```

- [ ] **Step 2: Run tests to verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx
```

Expected: FAIL because page is still legacy.

- [ ] **Step 3: Rewrite `Alerts.tsx` using Resource Workspace**

Use the same shape as `Vehicles.tsx`:

- `useSearchParams`
- `parseResourceQuery`
- `buildResourceSearchParams`
- `resetResourcePage`
- `ResourceWorkspace`
- `ResourceTable`
- `ResourcePagination`
- `ResourceEmptyState`
- `ResourceDrawer`
- `NoScopeState`

Use defaults:

```ts
const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'
```

List call:

```ts
const page = await getAlertsPage({
  page: currentPage,
  page_size: currentPageSize,
  keyword: stringParam('keyword'),
  status: stringParam('status'),
  severity: stringParam('severity'),
  type: stringParam('type'),
  organization_id: stringParam('organization_id'),
  sort: stringParam('sort') || defaultSort,
})
```

Columns:

- Severity badge
- Status badge
- Title/detail
- Asset
- Device
- Type
- Triggered time
- Last seen time
- Action: inspect button

Filters:

- Search
- Organization scope select
- Status select
- Severity select
- Type select
- Reset
- Refresh

- [ ] **Step 4: Keep no-scope behavior**

When `!hasBusinessScope`:

- rows = `[]`
- pagination uses current page size
- state renders `<NoScopeState />`
- no API list call should be made.

- [ ] **Step 5: Run Alert page tests**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx
```

Expected: PASS.

- [ ] **Step 6: Commit Task 4**

```bash
git add web/src/pages/Alerts.tsx web/src/test/pages/Alerts.test.tsx web/src/App.css
git commit -m "feat: migrate alerts to resource workspace"
```

---

## Task 5: Alert Detail Drawer And Disposition Actions

**Files:**
- Modify: `web/src/pages/Alerts.tsx`
- Modify: `web/src/test/pages/Alerts.test.tsx`
- Modify: `web/src/App.css`

- [ ] **Step 1: Add failing tests for drawer and actions**

Add tests:

```ts
it('opens alert detail drawer from row action', async () => {
  vi.mocked(getAlertDetail).mockResolvedValue(alertDetail)
  vi.mocked(getAlertEvents).mockResolvedValue([{ id: 'event-1', alert_id: '1', event_type: 'triggered', occurred_at: '2026-01-01T00:00:00Z', payload: {} }])
  renderWithProviders(<Alerts />)
  await userEvent.click(await screen.findByRole('button', { name: 'alert.detail' }))
  expect(await screen.findByText('alert.drawer_title')).toBeInTheDocument()
  expect(screen.getByText('alert.timeline')).toBeInTheDocument()
})

it('opens alert detail from alert_id query', async () => {
  vi.mocked(getAlertDetail).mockResolvedValue(alertDetail)
  vi.mocked(getAlertEvents).mockResolvedValue([])
  renderWithProviders(<Alerts />, { initialEntries: ['/?alert_id=1'] })
  expect(await screen.findByText('alert.drawer_title')).toBeInTheDocument()
  expect(getAlertDetail).toHaveBeenCalledWith('1')
})

it('can comment acknowledge and close from drawer', async () => {
  vi.mocked(getAlertDetail).mockResolvedValue(alertDetail)
  vi.mocked(getAlertEvents).mockResolvedValue([])
  renderWithProviders(<Alerts />)
  await userEvent.click(await screen.findByRole('button', { name: 'alert.detail' }))
  await userEvent.type(await screen.findByLabelText('alert.comment'), 'checked')
  await userEvent.click(screen.getByRole('button', { name: 'alert.add_comment' }))
  expect(commentAlert).toHaveBeenCalledWith('1', { comment: 'checked' })
  await userEvent.click(screen.getByRole('button', { name: 'alert.acknowledge' }))
  expect(acknowledgeAlert).toHaveBeenCalledWith('1', expect.any(Object))
  await userEvent.click(screen.getByRole('button', { name: 'alert.close' }))
  expect(closeAlert).toHaveBeenCalledWith('1', expect.any(Object))
})
```

- [ ] **Step 2: Run tests to verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx
```

Expected: FAIL because drawer actions are not implemented.

- [ ] **Step 3: Implement detail loading**

In `Alerts.tsx` add state:

```ts
const [drawerAlertID, setDrawerAlertID] = useState<string | null>(null)
const [detail, setDetail] = useState<AlertDetail | null>(null)
const [timeline, setTimeline] = useState<AlertTimelineEvent[]>([])
const [detailLoading, setDetailLoading] = useState(false)
const [comment, setComment] = useState('')
const [actionError, setActionError] = useState('')
```

Add `loadDetail(id)`:

```ts
const loadDetail = useCallback(async (id: string) => {
  setDetailLoading(true)
  setActionError('')
  try {
    const [nextDetail, nextEvents] = await Promise.all([
      getAlertDetail(id),
      getAlertEvents(id),
    ])
    setDetail(nextDetail)
    setTimeline(nextEvents)
  } finally {
    setDetailLoading(false)
  }
}, [])
```

Use `alert_id` query param to auto-open:

```ts
useEffect(() => {
  const alertID = stringParam('alert_id')
  if (alertID && alertID !== drawerAlertID) {
    setDrawerAlertID(alertID)
    loadDetail(alertID)
  }
}, [query, drawerAlertID, loadDetail])
```

- [ ] **Step 4: Implement drawer sections**

Render inside `ResourceDrawer`:

- Summary section
- Context links
- Evidence placeholder
- Comment textarea
- Acknowledge and Close buttons
- Timeline list

Use links:

```tsx
{detail.asset?.id && <Link to={`/assets/${detail.asset.id}`}>{t('alert.view_asset')}</Link>}
{detail.asset?.id && <Link to={`/tracks?asset_id=${detail.asset.id}`}>{t('alert.view_track')}</Link>}
{detail.asset?.id && <Link to={`/map?asset_id=${detail.asset.id}`}>{t('alert.view_map')}</Link>}
{detail.rule?.id && <Link to={`/alert-rules?rule_id=${detail.rule.id}`}>{t('alert.view_rule')}</Link>}
```

- [ ] **Step 5: Implement action handlers**

Add:

```ts
const refreshAfterAction = async (id: string) => {
  await Promise.all([load(), loadDetail(id)])
}

const handleAcknowledge = async () => {
  if (!drawerAlertID) return
  await acknowledgeAlert(drawerAlertID, { comment: comment.trim() || undefined })
  setComment('')
  await refreshAfterAction(drawerAlertID)
}

const handleComment = async () => {
  if (!drawerAlertID) return
  const text = comment.trim()
  if (!text) {
    setActionError(t('alert.comment_required'))
    return
  }
  await commentAlert(drawerAlertID, { comment: text })
  setComment('')
  await loadDetail(drawerAlertID)
}

const handleClose = async () => {
  if (!drawerAlertID) return
  await closeAlert(drawerAlertID, { comment: comment.trim() || undefined })
  setComment('')
  await refreshAfterAction(drawerAlertID)
}
```

- [ ] **Step 6: Add drawer usability styles**

In `web/src/App.css`, add narrowly scoped styles:

```css
.alert-detail-section {
  border-bottom: 1px solid #e5e7eb;
  padding: 12px 0;
}

.alert-disposition-actions {
  position: sticky;
  bottom: 0;
  background: #fff;
  border-top: 1px solid #e5e7eb;
  display: flex;
  gap: 8px;
  padding: 12px 0;
}

.alert-timeline {
  display: grid;
  gap: 10px;
}
```

- [ ] **Step 7: Run Alert page tests**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx
```

Expected: PASS.

- [ ] **Step 8: Commit Task 5**

```bash
git add web/src/pages/Alerts.tsx web/src/test/pages/Alerts.test.tsx web/src/App.css
git commit -m "feat: add alert detail drawer workflow"
```

---

## Task 6: E2E, Docs, Version, And Verification

**Files:**
- Add: `web/e2e/14-alert-workflow.spec.ts`
- Modify: `docs/api-contract-v1.md`
- Add: `docs/product-runtime-v1.6-status.md`
- Modify: `docs/testing.md` if needed
- Modify: `VERSION`

- [ ] **Step 1: Add failing E2E test**

Create `web/e2e/14-alert-workflow.spec.ts`:

```ts
import { expect, test } from '@playwright/test'
import { loginAs } from './helpers'

test.describe('Alert workflow', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin')
  })

  test('operator can inspect and handle an alert', async ({ page }) => {
    await page.goto('/alerts')
    await expect(page.getByRole('heading', { name: /Alerts|告警中心/i })).toBeVisible()
    await expect(page.getByRole('table')).toBeVisible()
    await page.getByLabel(/Alert Status|告警状态/i).selectOption('active')
    const row = page.getByRole('row', { name: /ADAS|告警|warning|预警/i }).first()
    await expect(row).toBeVisible()
    await row.getByRole('button', { name: /Detail|详情|查看/i }).click()
    await expect(page.getByRole('heading', { name: /Alert Detail|告警详情/i })).toBeVisible()
    await expect(page.getByText(/Timeline|时间线/i)).toBeVisible()
    await page.getByLabel(/Comment|备注/i).fill('E2E checked alert context')
    await page.getByRole('button', { name: /Add Comment|添加备注/i }).click()
    await expect(page.getByText(/E2E checked alert context/)).toBeVisible()
  })
})
```

- [ ] **Step 2: Run E2E to verify failure or current gap**

Run:

```bash
cd web && npm run test:e2e -- 14-alert-workflow.spec.ts
```

Expected before full runtime support: FAIL if backend/Web pieces are incomplete; PASS after Tasks 1-5 and Docker runtime are rebuilt.

- [ ] **Step 3: Update API contract**

In `docs/api-contract-v1.md`, update section `17. Alerts`:

- `GET /alerts` returns `items + pagination`.
- `/alerts/{id}/ack` is compatibility.
- Mutations write `alert_events`.
- `POST /alerts/{id}/comments` returns created timeline event.
- `PATCH /alerts/{id}/close` returns refreshed detail and avoids duplicate close events.

- [ ] **Step 4: Add v1.6 status document**

Create `docs/product-runtime-v1.6-status.md` with:

```md
# Product Runtime v1.6 Status

Date: 2026-07-13

## Summary

Product Runtime v1.6 upgrades alerts into a disposition-oriented Resource Workspace.

## Completed Scope

- Alert list uses Resource Workspace pagination, filters, sorting, and scope behavior.
- Alert detail exposes available asset, device, rule, event, media hint, and timeline context.
- Operators can acknowledge, comment, and close alerts.
- Operator actions write `alert_events`.
- `/alerts/{id}/ack` remains compatible.

## Verification Matrix

| Area | Command | Status |
|---|---|---|
| Backend repository tests | `docker run ... go test ./internal/service/repository -run 'TestAlert' -count=1` | Pending |
| Backend handler tests | `docker run ... go test ./internal/api/handler -run 'TestAlertHandler' -count=1` | Pending |
| Web unit tests | `cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts` | Pending |
| Web build | `cd web && npm run build` | Pending |
| Alert workflow E2E | `cd web && npm run test:e2e -- 14-alert-workflow.spec.ts` | Pending |
| Docker manual acceptance | `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` | Pending |

## Manual Acceptance Checklist

- Web version shows `v1.6`.
- Alert list loads with standard Resource Workspace layout.
- Page size includes `10`.
- Filters have correct Chinese labels.
- Detail drawer opens from a row.
- Drawer remains usable when scrolled.
- Comment action adds timeline item.
- Acknowledge action updates status and timeline.
- Close action updates status and timeline.
- Notification link `/alerts?alert_id=...` opens the target alert.
- No-scope account cannot see or mutate alerts.
```

- [ ] **Step 5: Update version**

Set `VERSION` to:

```text
v1.6
```

- [ ] **Step 6: Run focused backend verification**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestAlert' -count=1
```

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'TestAlertHandler' -count=1
```

Expected: PASS.

- [ ] **Step 7: Run focused Web verification**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts
```

Expected: PASS.

Run:

```bash
cd web && npm run build
```

Expected: PASS with only known Vite chunk-size warning.

Run:

```bash
cd web && npm run test:e2e -- 14-alert-workflow.spec.ts
```

Expected: PASS.

- [ ] **Step 8: Rebuild Docker demo**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
```

Expected: containers rebuild and start successfully.

- [ ] **Step 9: Perform manual acceptance**

Use the checklist in `docs/product-runtime-v1.6-status.md`. Pay special attention to lessons from v1.5:

- Version display must show `v1.6`.
- Page size `10` must exist.
- Chinese filter labels must be resource-specific.
- Drawer controls must remain reachable after scrolling.
- Demo alert data must be rich enough for inspection.

- [ ] **Step 10: Update status verification matrix**

Replace all `Pending` statuses in `docs/product-runtime-v1.6-status.md` with the actual result and command evidence.

- [ ] **Step 11: Run whitespace check**

Run:

```bash
git diff --check
```

Expected: no output.

- [ ] **Step 12: Commit Task 6**

```bash
git add web/e2e/14-alert-workflow.spec.ts docs/api-contract-v1.md docs/product-runtime-v1.6-status.md docs/testing.md VERSION
git commit -m "docs: record product runtime v1.6 alert workflow"
```

---

## Final Branch Completion

After Task 6:

- Run a final `git status --short --branch`.
- Confirm all planned commits are on `codex/product-runtime-v1.6-alert-workflow`.
- Ask the user to manually review the Docker UI.
- After user acceptance, merge the branch back to local `main`.
- Do not push remote unless the user explicitly requests it.
