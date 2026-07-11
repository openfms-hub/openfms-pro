# Product Runtime v1.4 Resource Workspace Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build Product Runtime v1.4 Resource Workspace end-to-end standardization for the first batch of OpenFMS resource list pages.

**Architecture:** Introduce a shared paginated list contract in backend repository/handler layers and a reusable Resource Workspace shell in Web. Use the current vehicle/asset list page as the sample implementation, then migrate devices, alert rules, geofences, and unknown devices to the same page grammar and API response shape.

**Tech Stack:** Go backend with chi handlers and PostgreSQL repositories, React + TypeScript + Vite frontend, Vitest + React Testing Library unit tests, Playwright E2E, Docker demo stack.

---

## Source Design

Implement this plan against:

- `docs/superpowers/specs/2026-07-10-product-runtime-v1.4-resource-workspace-design.md`
- `docs/api-contract-v1.md`
- `docs/web-platform-blueprint-v1.md`
- `docs/product-runtime-v1.3-status.md`

v1.4 keeps the self-hosted, simple-by-default architecture. Do not add Kafka, NATS, Pulsar, external queues, external map SDKs, SMTP, SMS delivery, or a full visual redesign.

## Current Baseline

Current important facts:

- `web/src/pages/Vehicles.tsx` is the current P0 asset/vehicle list page.
- `GET /api/assets` currently returns a bare array inside the common envelope: `{ data: [] }`.
- `GET /api/devices`, `/api/alert-rules`, `/api/geofences`, and `/api/unknown-devices` also return arrays.
- `docs/api-contract-v1.md` currently documents an older pagination payload shape using nested `data/page/page_size/total`; v1.4 should move first-batch list resources to `items + pagination`.
- Scope enforcement already exists through `/organization-scope` and repository `AccountScope`.
- `.superpowers/` is ignored and should not be committed.

## Target Response Shape

All first-batch list endpoints should return this payload inside the existing middleware envelope:

```json
{
  "data": {
    "items": [],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 128,
      "total_pages": 7
    }
  },
  "request_id": "request-id"
}
```

Do not remove the existing envelope from `internal/api/middleware/response.go`.

## File Structure

Create or modify these files during implementation:

### Backend Shared List Contract

- Create: `internal/service/repository/list.go`
  - Owns `PageRequest`, `Pagination`, and helpers for page size, offset, and total pages.
- Create: `internal/service/repository/list_test.go`
  - Verifies page defaults, caps, offsets, and total page calculation.
- Create: `internal/api/handler/list_response.go`
  - Owns handler-level paged response shape and query parsing.
- Create: `internal/api/handler/list_response_test.go`
  - Verifies query parsing and bad request behavior.

### Backend Resource Lists

- Modify: `internal/service/repository/asset.go`
- Modify: `internal/service/repository/asset_test.go`
- Modify: `internal/api/handler/asset.go`
- Modify: `internal/api/handler/asset_test.go`
- Modify: `internal/service/repository/device.go`
- Modify: `internal/service/repository/device_test.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/device_test.go`
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/alert_test.go`
- Modify: `internal/api/handler/alert_rule.go`
- Modify: `internal/api/handler/alert_rule_test.go`
- Modify: `internal/service/repository/geofence.go`
- Modify: `internal/service/repository/geofence_test.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/geofence_test.go`
- Modify: `internal/service/repository/unknown_device.go`
- Modify: `internal/service/repository/unknown_device_test.go`
- Modify: `internal/api/handler/unknown_device.go`
- Modify: `internal/api/handler/unknown_device_test.go`

### Web Shared Resource Workspace

- Create: `web/src/components/resource/ResourceWorkspace.tsx`
- Create: `web/src/components/resource/ResourcePageHeader.tsx`
- Create: `web/src/components/resource/ResourceFilterBar.tsx`
- Create: `web/src/components/resource/ResourceTable.tsx`
- Create: `web/src/components/resource/ResourcePagination.tsx`
- Create: `web/src/components/resource/ResourceBulkBar.tsx`
- Create: `web/src/components/resource/ResourceDrawer.tsx`
- Create: `web/src/components/resource/ResourceStates.tsx`
- Create: `web/src/components/resource/index.ts`
- Create: `web/src/test/components/resource/ResourceWorkspace.test.tsx`
- Create: `web/src/test/components/resource/ResourceTable.test.tsx`
- Create: `web/src/test/components/resource/ResourcePagination.test.tsx`

### Web Types, Client, Pages, And Styles

- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client.test.ts`
- Modify: `web/src/test/api/client-2.test.ts`
- Modify: `web/src/pages/Vehicles.tsx`
- Modify: `web/src/test/pages/Vehicles.test.tsx`
- Modify: `web/src/pages/Devices.tsx`
- Modify: `web/src/test/pages/Devices.test.tsx`
- Modify: `web/src/pages/AlertRules.tsx`
- Modify: `web/src/test/pages/AlertRules.test.tsx`
- Modify: `web/src/pages/Geofences.tsx`
- Modify: `web/src/test/pages/Geofences.test.tsx`
- Modify: `web/src/pages/UnknownDevices.tsx`
- Modify: `web/src/test/pages/UnknownDevices.test.tsx`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/App.css`

### E2E And Docs

- Modify: `web/e2e/06-asset-device-detail.spec.ts`
- Modify: `web/e2e/07-unknown-device-governance.spec.ts`
- Modify: `web/e2e/08-track-and-alert-rules.spec.ts`
- Modify: `web/e2e/04-geofence-alerts.spec.ts`
- Create: `web/e2e/12-resource-workspace.spec.ts`
- Modify: `docs/api-contract-v1.md`
- Modify: `docs/web-platform-blueprint-v1.md`
- Create: `docs/product-runtime-v1.4-status.md`
- Modify: `docs/README.md`
- Modify: `docs/testing.md`
- Modify: `docs/dev-environment.md`

---

## Task 1: Shared Backend Pagination Contract

**Files:**
- Create: `internal/service/repository/list.go`
- Create: `internal/service/repository/list_test.go`
- Create: `internal/api/handler/list_response.go`
- Create: `internal/api/handler/list_response_test.go`

- [ ] **Step 1: Write repository pagination tests**

Create `internal/service/repository/list_test.go`:

```go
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
```

- [ ] **Step 2: Run repository pagination tests and verify failure**

Run:

```bash
go test ./internal/service/repository -run 'PageRequest|NewPagination' -count=1
```

Expected: FAIL because `PageRequest` and `NewPagination` do not exist.

- [ ] **Step 3: Implement repository pagination types**

Create `internal/service/repository/list.go`:

```go
package repository

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type PageRequest struct {
	Page     int
	PageSize int
}

func (p PageRequest) Normalize() PageRequest {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = DefaultPageSize
	}
	if p.PageSize > MaxPageSize {
		p.PageSize = MaxPageSize
	}
	return p
}

func (p PageRequest) Offset() int {
	p = p.Normalize()
	return (p.Page - 1) * p.PageSize
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewPagination(page PageRequest, total int) Pagination {
	page = page.Normalize()
	totalPages := 0
	if total > 0 {
		totalPages = (total + page.PageSize - 1) / page.PageSize
	}
	return Pagination{
		Page:       page.Page,
		PageSize:   page.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}

type PagedResult[T any] struct {
	Items      []T
	Pagination Pagination
}
```

- [ ] **Step 4: Verify repository pagination tests pass**

Run:

```bash
go test ./internal/service/repository -run 'PageRequest|NewPagination' -count=1
```

Expected: PASS.

- [ ] **Step 5: Write handler query parsing tests**

Create `internal/api/handler/list_response_test.go`:

```go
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
```

- [ ] **Step 6: Run handler parsing tests and verify failure**

Run:

```bash
go test ./internal/api/handler -run 'ParsePageRequest' -count=1
```

Expected: FAIL because `parsePageRequest` does not exist.

- [ ] **Step 7: Implement handler list response helpers**

Create `internal/api/handler/list_response.go`:

```go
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
```

- [ ] **Step 8: Verify handler parsing tests pass**

Run:

```bash
go test ./internal/api/handler -run 'ParsePageRequest' -count=1
```

Expected: PASS.

- [ ] **Step 9: Commit Task 1**

Run:

```bash
git add internal/service/repository/list.go internal/service/repository/list_test.go internal/api/handler/list_response.go internal/api/handler/list_response_test.go
git commit -m "feat: add shared resource pagination contract"
```

---

## Task 2: Asset List Backend Contract

**Files:**
- Modify: `internal/service/repository/asset.go`
- Modify: `internal/service/repository/asset_test.go`
- Modify: `internal/api/handler/asset.go`
- Modify: `internal/api/handler/asset_test.go`

- [ ] **Step 1: Add asset repository list filter test**

Append to `internal/service/repository/asset_test.go`:

```go
func TestAssetRepositoryListVehiclesWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	otherOrgID := uuid.New()
	slug := "asset-workspace-" + tenantID.String()

	if _, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Asset Workspace Tenant', 'active')`, tenantID, slug); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $3, 'East Fleet', 'east', 'fleet', 'active', '/east', 1),
			($2, $3, 'West Fleet', 'west', 'fleet', 'active', '/west', 1)`, orgID, otherOrgID, tenantID); err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
	seedVehicleAsset(t, db, tenantID, uuid.New(), &orgID, "VH-001", "沪A1001")
	seedVehicleAsset(t, db, tenantID, uuid.New(), &orgID, "VH-002", "沪A1002")
	seedVehicleAsset(t, db, tenantID, uuid.New(), &otherOrgID, "VH-003", "沪B1003")

	repo := NewAssetRepository(db)
	result, err := repo.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		OrganizationID: &orgID,
		Keyword:        "沪A",
		Sort:           "name:asc",
		Page:           PageRequest{Page: 1, PageSize: 1},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListVehiclesWorkspace returned error: %v", err)
	}
	if result.Pagination.Total != 2 || result.Pagination.TotalPages != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 || result.Items[0].PlateNo != "沪A1001" {
		t.Fatalf("unexpected first page items: %#v", result.Items)
	}
}
```

- [ ] **Step 2: Run asset repository test and verify failure**

Run:

```bash
go test ./internal/service/repository -run 'AssetRepositoryListVehiclesWorkspace' -count=1
```

Expected: FAIL because `AssetListFilter` and `ListVehiclesWorkspace` do not exist.

- [ ] **Step 3: Add asset workspace repository types**

Modify `internal/service/repository/asset.go`:

```go
type AssetListFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Status         string
	AssetType      string
	OnlineStatus   string
	MotionStatus   string
	HasOpenAlerts  *bool
	Sort           string
	Page           PageRequest
}

type AssetListItem struct {
	VehicleAsset
	OrgName              string
	OnlineStatus         string
	MotionStatus         string
	LastTelemetryAt      *time.Time
	BoundDeviceCount     int
	OpenAlertCount       int
	HighestAlertSeverity string
}
```

Extend `AssetRepository`:

```go
ListVehiclesWorkspace(ctx context.Context, tenantID uuid.UUID, filter AssetListFilter, scope *AccountScope) (*PagedResult[AssetListItem], error)
```

- [ ] **Step 4: Implement asset workspace query**

In `internal/service/repository/asset.go`, implement:

```go
func (r *pgAssetRepository) ListVehiclesWorkspace(ctx context.Context, tenantID uuid.UUID, filter AssetListFilter, scope *AccountScope) (*PagedResult[AssetListItem], error) {
	if scope == nil || !scope.HasBusinessScope() {
		return &PagedResult[AssetListItem]{Items: []AssetListItem{}, Pagination: NewPagination(filter.Page.Normalize(), 0)}, nil
	}

	page := filter.Page.Normalize()
	sortExpr, err := assetListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	where, args := buildAssetListWhere(tenantID, filter, scope)
	countQuery := `SELECT COUNT(*) ` + assetWorkspaceFrom() + where
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace vehicle assets: %w", err)
	}

	args = append(args, page.PageSize, page.Offset())
	query := assetWorkspaceSelect() + where + ` ORDER BY ` + sortExpr + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace vehicle assets: %w", err)
	}
	defer rows.Close()

	items := []AssetListItem{}
	for rows.Next() {
		item, err := scanAssetListItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[AssetListItem]{Items: items, Pagination: NewPagination(page, total)}, nil
}
```

Add helper functions in the same file:

```go
func assetWorkspaceSelect() string {
	return `
		SELECT
			a.id, a.tenant_id, a.org_id, a.code, a.name, a.status, a.lifecycle_status,
			COALESCE(vp.plate_no, ''), COALESCE(vp.vin, ''), COALESCE(vp.brand, ''),
			COALESCE(vp.model, ''), COALESCE(vp.color, ''), s.current_device_id,
			a.created_at, a.updated_at, COALESCE(org.name, ''),
			COALESCE(s.online_status, 'unknown'), COALESCE(s.motion_status, 'unknown'),
			s.last_telemetry_at,
			COALESCE(bound.bound_device_count, 0),
			COALESCE(open_alerts.open_alert_count, 0),
			COALESCE(open_alerts.highest_alert_severity, '')
	`
}

func assetWorkspaceFrom() string {
	return `
		FROM assets a
		JOIN asset_types at ON at.id = a.asset_type_id
		LEFT JOIN organizations org ON org.id = a.org_id AND org.tenant_id = a.tenant_id
		LEFT JOIN vehicle_profiles vp ON vp.asset_id = a.id
		LEFT JOIN asset_state_snapshots s ON s.asset_id = a.id AND s.tenant_id = a.tenant_id
		LEFT JOIN (
			SELECT tenant_id, asset_id, COUNT(*) AS bound_device_count
			FROM asset_device_bindings
			WHERE status = 'active' AND effective_to IS NULL
			GROUP BY tenant_id, asset_id
		) bound ON bound.tenant_id = a.tenant_id AND bound.asset_id = a.id
		LEFT JOIN (
			SELECT tenant_id, asset_id, COUNT(*) AS open_alert_count, MAX(severity) AS highest_alert_severity
			FROM alerts
			WHERE acknowledged = false
			GROUP BY tenant_id, asset_id
		) open_alerts ON open_alerts.tenant_id = a.tenant_id AND open_alerts.asset_id = a.id
	`
}
```

Implement `buildAssetListWhere`, `assetListSortExpression`, and `scanAssetListItem` in the same file. The sort allow-list must accept only:

```go
last_seen_at:desc -> s.last_telemetry_at DESC NULLS LAST, a.created_at DESC
last_seen_at:asc  -> s.last_telemetry_at ASC NULLS LAST, a.created_at ASC
created_at:desc   -> a.created_at DESC
created_at:asc    -> a.created_at ASC
name:asc          -> a.name ASC
name:desc         -> a.name DESC
```

Return `ErrInvalidArgument` for unsupported sort. If `ErrInvalidArgument` does not exist, add it to `internal/service/repository/errors.go`.

- [ ] **Step 5: Verify asset repository test passes**

Run:

```bash
go test ./internal/service/repository -run 'AssetRepositoryListVehiclesWorkspace' -count=1
```

Expected: PASS.

- [ ] **Step 6: Add asset handler paginated response test**

Modify `internal/api/handler/asset_test.go` so `TestAssetHandlerList` expects `items + pagination`:

```go
func TestAssetHandlerList(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	now := time.Now().UTC()
	repo := &fakeAssetRepository{
		workspaceResult: &repository.PagedResult[repository.AssetListItem]{
			Items: []repository.AssetListItem{{
				VehicleAsset: repository.VehicleAsset{
					ID:              assetID,
					TenantID:        tenantID,
					Code:            "vehicle-list",
					Name:            "沪F9002",
					Status:          "active",
					LifecycleStatus: "operating",
					PlateNo:         "沪F9002",
					CreatedAt:       now,
					UpdatedAt:       now,
				},
				OnlineStatus:     "online",
				MotionStatus:     "moving",
				BoundDeviceCount: 1,
				OpenAlertCount:   0,
			}},
			Pagination: repository.Pagination{Page: 1, PageSize: 20, Total: 1, TotalPages: 1},
		},
	}
	rec := serveAssetRequest(t, repo, nil, tenantID, accountID, http.MethodGet, "/api/assets?page=1&page_size=20&keyword=沪F")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	items := data["items"].([]any)
	pagination := data["pagination"].(map[string]any)
	if len(items) != 1 {
		t.Fatalf("expected one asset item, got %#v", items)
	}
	if pagination["total"].(float64) != 1 {
		t.Fatalf("expected total 1, got %#v", pagination)
	}
	if repo.gotWorkspaceFilter.Keyword != "沪F" {
		t.Fatalf("expected keyword filter 沪F, got %#v", repo.gotWorkspaceFilter)
	}
}
```

Extend the fake repository in `asset_test.go`:

```go
workspaceResult     *repository.PagedResult[repository.AssetListItem]
gotWorkspaceFilter  repository.AssetListFilter
gotWorkspaceScope   *repository.AccountScope
```

Implement:

```go
func (r *fakeAssetRepository) ListVehiclesWorkspace(ctx context.Context, tenantID uuid.UUID, filter repository.AssetListFilter, scope *repository.AccountScope) (*repository.PagedResult[repository.AssetListItem], error) {
	r.gotWorkspaceFilter = filter
	r.gotWorkspaceScope = scope
	if r.workspaceResult != nil {
		return r.workspaceResult, nil
	}
	items := make([]repository.AssetListItem, 0, len(r.vehicles))
	for _, vehicle := range r.vehicles {
		items = append(items, repository.AssetListItem{VehicleAsset: *vehicle})
	}
	return &repository.PagedResult[repository.AssetListItem]{
		Items:      items,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(items)),
	}, nil
}
```

- [ ] **Step 7: Run asset handler test and verify failure**

Run:

```bash
go test ./internal/api/handler -run 'AssetHandlerList' -count=1
```

Expected: FAIL until handler uses `ListVehiclesWorkspace`.

- [ ] **Step 8: Implement asset handler list parsing and response**

Modify `internal/api/handler/asset.go`:

```go
type assetListItemResponse struct {
	assetSummaryResponse
	OrgName              string     `json:"org_name"`
	OnlineStatus         string     `json:"online_status"`
	MotionStatus         string     `json:"motion_status"`
	LastTelemetryAt      *time.Time `json:"last_telemetry_at"`
	BoundDeviceCount     int        `json:"bound_device_count"`
	OpenAlertCount       int        `json:"open_alert_count"`
	HighestAlertSeverity string     `json:"highest_alert_severity"`
}
```

Update `List` to:

```go
page, ok := parsePageRequest(w, r)
if !ok {
	return
}
filter, ok := parseAssetListFilter(w, r, page)
if !ok {
	return
}
result, err := h.repos.Assets.ListVehiclesWorkspace(r.Context(), tenantID, filter, scope)
if err != nil {
	middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list assets")
	return
}
middleware.JSON(w, http.StatusOK, newListResponse(newAssetListItemResponses(result.Items), result.Pagination))
```

Add `parseAssetListFilter`, `newAssetListItemResponses`, and `newAssetListItemResponse`. Accept `organization_id` and legacy `org_id`; internally set `OrganizationID`. Accept `keyword`, `status`, `asset_type`, `online_status`, `motion_status`, `has_open_alerts`, and `sort`.

- [ ] **Step 9: Verify asset handler tests pass**

Run:

```bash
go test ./internal/api/handler -run 'AssetHandlerList|ParsePageRequest' -count=1
```

Expected: PASS.

- [ ] **Step 10: Commit Task 2**

Run:

```bash
git add internal/service/repository/asset.go internal/service/repository/asset_test.go internal/api/handler/asset.go internal/api/handler/asset_test.go
git commit -m "feat: add paginated asset workspace API"
```

---

## Task 3: Web Types, API Client, And Resource Components

**Files:**
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client.test.ts`
- Modify: `web/src/test/api/client-2.test.ts`
- Create: `web/src/components/resource/*`
- Create: `web/src/test/components/resource/*`
- Modify: `web/src/App.css`

- [ ] **Step 1: Add Web pagination types**

Modify `web/src/types/index.ts`:

```ts
export interface Pagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

export interface PaginatedResponse<T> {
  items: T[]
  pagination: Pagination
}

export interface ResourceListParams {
  page?: number
  page_size?: number
  keyword?: string
  status?: string
  organization_id?: string
  sort?: string
  [key: string]: string | number | boolean | undefined
}
```

Extend `VehicleAsset`:

```ts
org_id?: string | null
org_name?: string
online_status?: string
motion_status?: string
last_telemetry_at?: string | null
bound_device_count?: number
open_alert_count?: number
highest_alert_severity?: string
```

- [ ] **Step 2: Add API client tests**

Modify `web/src/test/api/client-2.test.ts` so `getAssets` and `getVehicles` can read paginated payloads. Add:

```ts
it('getAssetsPage(params) calls GET /assets and returns paginated items', async () => {
  mock.onGet('/assets').reply(config => {
    expect(config.params).toEqual({ page: 2, page_size: 20, keyword: '沪A' })
    return [200, { data: { items: [{ id: 'asset-1', name: '沪A1002' }], pagination: { page: 2, page_size: 20, total: 21, total_pages: 2 } } }]
  })

  const result = await getAssetsPage({ page: 2, page_size: 20, keyword: '沪A' })

  expect(result.items).toHaveLength(1)
  expect(result.pagination.total).toBe(21)
})
```

- [ ] **Step 3: Run API client test and verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/api/client-2.test.ts
```

Expected: FAIL because `getAssetsPage` does not exist.

- [ ] **Step 4: Implement paginated client helpers**

Modify `web/src/api/client.ts` imports to include `PaginatedResponse` and `ResourceListParams`.

Add:

```ts
function normalizePage<T>(payload: T[] | PaginatedResponse<T>): PaginatedResponse<T> {
  if (Array.isArray(payload)) {
    return {
      items: payload,
      pagination: { page: 1, page_size: payload.length || 20, total: payload.length, total_pages: payload.length ? 1 : 0 },
    }
  }
  return payload
}
```

Add:

```ts
export function getAssetsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: VehicleAsset[] | PaginatedResponse<VehicleAsset> } }>('/assets', { params })
    .then(r => normalizePage(r.data.data))
}
```

Keep existing `getAssets()` temporarily:

```ts
export function getAssets(params?: Record<string, any>) {
  return api.get<any, { data: { data: VehicleAsset[] | PaginatedResponse<VehicleAsset> } }>('/assets', { params })
    .then(r => normalizePage(r.data.data).items)
}
```

- [ ] **Step 5: Verify API client tests pass**

Run:

```bash
cd web && npm run test:unit -- src/test/api/client-2.test.ts
```

Expected: PASS.

- [ ] **Step 6: Write ResourcePagination component test**

Create `web/src/test/components/resource/ResourcePagination.test.tsx`:

```tsx
import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../../utils'
import { ResourcePagination } from '../../../components/resource'

describe('ResourcePagination', () => {
  it('renders current page and calls onPageChange', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    renderWithProviders(
      <ResourcePagination
        pagination={{ page: 1, page_size: 20, total: 41, total_pages: 3 }}
        onPageChange={onPageChange}
      />,
    )

    expect(screen.getByText('1 / 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /next/i }))
    expect(onPageChange).toHaveBeenCalledWith(2)
  })
})
```

- [ ] **Step 7: Write ResourceTable component test**

Create `web/src/test/components/resource/ResourceTable.test.tsx`:

```tsx
import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../../utils'
import { ResourceTable } from '../../../components/resource'

describe('ResourceTable', () => {
  it('renders rows and selection checkboxes', async () => {
    const user = userEvent.setup()
    const onSelectionChange = vi.fn()
    renderWithProviders(
      <ResourceTable
        rowKey={row => row.id}
        rows={[{ id: 'asset-1', name: '沪A1002' }]}
        selectedKeys={[]}
        onSelectionChange={onSelectionChange}
        columns={[{ key: 'name', header: 'Name', render: row => row.name }]}
      />,
    )

    expect(screen.getByText('沪A1002')).toBeInTheDocument()
    await user.click(screen.getByRole('checkbox', { name: /select row/i }))
    expect(onSelectionChange).toHaveBeenCalledWith(['asset-1'])
  })
})
```

- [ ] **Step 8: Run Resource component tests and verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/components/resource/ResourcePagination.test.tsx src/test/components/resource/ResourceTable.test.tsx
```

Expected: FAIL because components do not exist.

- [ ] **Step 9: Implement Resource components**

Create `web/src/components/resource/index.ts`:

```ts
export * from './ResourceWorkspace'
export * from './ResourcePageHeader'
export * from './ResourceFilterBar'
export * from './ResourceTable'
export * from './ResourcePagination'
export * from './ResourceBulkBar'
export * from './ResourceDrawer'
export * from './ResourceStates'
```

Create focused components with these public signatures:

```tsx
export type ResourceColumn<T> = {
  key: string
  header: React.ReactNode
  render: (row: T) => React.ReactNode
  className?: string
}

export function ResourceTable<T>({
  rows,
  rowKey,
  columns,
  selectedKeys = [],
  onSelectionChange,
  empty,
}: {
  rows: T[]
  rowKey: (row: T) => string
  columns: ResourceColumn<T>[]
  selectedKeys?: string[]
  onSelectionChange?: (keys: string[]) => void
  empty?: React.ReactNode
}) {
  // Implement stable table markup with optional selection checkbox column.
}
```

`ResourcePagination` should render previous/next buttons with accessible labels `Previous page` and `Next page`, and display `${page} / ${total_pages || 1}`.

`ResourceWorkspace` should render:

- page header
- filter bar
- bulk bar when selected count is greater than zero
- main table
- optional drawer region

- [ ] **Step 10: Add Resource Workspace CSS**

Modify `web/src/App.css` with classes:

```css
.resource-workspace { display: flex; flex-direction: column; gap: 1rem; max-width: 1280px; }
.resource-workspace-main { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1rem; }
.resource-workspace-main.has-drawer { grid-template-columns: minmax(0, 1fr) 340px; }
.resource-page-header { display: flex; justify-content: space-between; align-items: flex-start; gap: 1rem; flex-wrap: wrap; }
.resource-page-title h2 { margin: 0; font-size: 1.3rem; color: #1a1a2e; }
.resource-page-count { color: #6b7280; font-size: 0.85rem; margin-top: 0.25rem; }
.resource-filter-bar { display: flex; flex-wrap: wrap; gap: 0.75rem; align-items: flex-end; background: #fff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 0.85rem; }
.resource-table-wrap { background: #fff; border-radius: 8px; overflow: auto; box-shadow: 0 1px 3px rgba(0,0,0,0.08); }
.resource-bulk-bar { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; background: #eef6ff; border: 1px solid #bfdbfe; border-radius: 8px; padding: 0.65rem 0.85rem; }
.resource-drawer { background: #fff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 1rem; min-width: 0; }
.resource-drawer h3 { margin: 0 0 0.75rem; font-size: 1rem; }
.resource-pagination { display: flex; justify-content: center; align-items: center; gap: 0.75rem; margin-top: 1rem; }
```

- [ ] **Step 11: Verify Resource component tests pass**

Run:

```bash
cd web && npm run test:unit -- src/test/components/resource/ResourcePagination.test.tsx src/test/components/resource/ResourceTable.test.tsx
```

Expected: PASS.

- [ ] **Step 12: Commit Task 3**

Run:

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/test/api/client-2.test.ts web/src/components/resource web/src/test/components/resource web/src/App.css
git commit -m "feat: add resource workspace web primitives"
```

---

## Task 4: Asset Resource Workspace Sample Page

**Files:**
- Modify: `web/src/pages/Vehicles.tsx`
- Modify: `web/src/test/pages/Vehicles.test.tsx`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/App.css`

The current `Vehicles.tsx` remains the P0 route for vehicle assets. It should become the first Resource Workspace sample while still using existing create/update/delete MVP actions.

- [ ] **Step 1: Update Vehicles page tests for paginated asset workspace**

Modify `web/src/test/pages/Vehicles.test.tsx`:

```tsx
vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAssetsPage: vi.fn(),
  getFleets: vi.fn(),
  createVehicle: vi.fn().mockResolvedValue(undefined),
  updateVehicle: vi.fn().mockResolvedValue(undefined),
  deleteVehicle: vi.fn().mockResolvedValue(undefined),
}))
```

Use a paginated mock:

```ts
vi.mocked(getAssetsPage).mockResolvedValue({
  items: [{
    id: '1',
    code: 'VH-001',
    name: '沪A12345',
    plate_no: '沪A12345',
    model: 'Camry',
    org_id: 'f1',
    org_name: 'Fleet A',
    status: 'active',
    lifecycle_status: 'operating',
    online_status: 'online',
    motion_status: 'moving',
    bound_device_count: 1,
    open_alert_count: 0,
    last_telemetry_at: '2026-07-05T10:00:00Z',
  }],
  pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
})
```

Add tests:

```tsx
it('loads assets with standard workspace query params', async () => {
  renderWithProviders(<Vehicles />)

  await screen.findAllByText('沪A12345')

  expect(getAssetsPage).toHaveBeenCalledWith(expect.objectContaining({
    page: 1,
    page_size: 20,
    sort: 'last_seen_at:desc',
  }))
})

it('opens asset drawer from row action', async () => {
  const user = userEvent.setup()
  renderWithProviders(<Vehicles />)

  await user.click(await screen.findByRole('button', { name: 'asset_workspace.inspect' }))

  expect(screen.getByText('asset_workspace.drawer_title')).toBeInTheDocument()
  expect(screen.getByText('resource.bound_devices')).toBeInTheDocument()
})

it('shows selected count in bulk bar', async () => {
  const user = userEvent.setup()
  renderWithProviders(<Vehicles />)

  await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

  expect(screen.getByText('resource.selected_count')).toBeInTheDocument()
})
```

- [ ] **Step 2: Run Vehicles test and verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Vehicles.test.tsx
```

Expected: FAIL until page uses `getAssetsPage` and Resource Workspace components.

- [ ] **Step 3: Implement Vehicles Resource Workspace**

Modify `web/src/pages/Vehicles.tsx` to:

- import `getAssetsPage`
- import Resource Workspace components
- track `pagination`, `keyword`, `organizationID`, `onlineStatus`, `motionStatus`, `hasOpenAlerts`, `selectedKeys`, and `drawerAsset`
- call `getAssetsPage` with:

```ts
{
  page,
  page_size: pageSize,
  keyword: keyword || undefined,
  organization_id: organizationID || undefined,
  online_status: onlineStatus || undefined,
  motion_status: motionStatus || undefined,
  has_open_alerts: hasOpenAlerts || undefined,
  sort: 'last_seen_at:desc',
}
```

Use columns:

```tsx
const columns = [
  {
    key: 'asset',
    header: t('vehicle.name'),
    render: (asset: VehicleAsset) => (
      <div>
        <strong><Link className="text-link" to={`/assets/${asset.id}`}>{asset.plate_no || asset.name || asset.code || asset.id}</Link></strong>
        <span className="muted-count">{asset.code || '-'}</span>
      </div>
    ),
  },
  { key: 'type', header: t('vehicle.lifecycle'), render: asset => asset.asset_type || 'vehicle' },
  { key: 'org', header: t('vehicle.fleet'), render: asset => asset.org_name || fleets.find(f => f.id === asset.org_id)?.name || '-' },
  { key: 'online', header: t('asset_workspace.online_status'), render: asset => <span className={`badge badge-${asset.online_status || 'unknown'}`}>{asset.online_status || 'unknown'}</span> },
  { key: 'motion', header: t('asset_workspace.motion_status'), render: asset => asset.motion_status || 'unknown' },
  { key: 'last_seen', header: t('asset_workspace.last_seen'), render: asset => asset.last_telemetry_at ? new Date(asset.last_telemetry_at).toLocaleString() : '-' },
  { key: 'devices', header: t('resource.bound_devices'), render: asset => asset.bound_device_count ?? 0 },
  { key: 'alerts', header: t('resource.open_alerts'), render: asset => asset.open_alert_count ?? 0 },
  {
    key: 'actions',
    header: t('common.action'),
    render: asset => (
      <div className="table-actions">
        <button className="btn-secondary" onClick={() => setDrawerAsset(asset)}>{t('asset_workspace.inspect')}</button>
        <Link className="text-link" to={`/assets/${asset.id}`}>{t('asset_detail.profile')}</Link>
        <Link className="text-link" to={`/tracks?asset_id=${asset.id}`}>{t('asset_detail.view_track')}</Link>
      </div>
    ),
  },
]
```

Render `ResourceDrawer` for `drawerAsset` with summary fields. Keep create/edit modal logic from the existing page.

- [ ] **Step 4: Add i18n keys**

Modify `web/src/i18n/index.ts` in both English and Chinese:

```ts
resource: {
  selected_count: 'Selected',
  refresh: 'Refresh',
  export: 'Export',
  reset_filters: 'Reset Filters',
  bound_devices: 'Bound Devices',
  open_alerts: 'Open Alerts',
  previous: 'Previous',
  next: 'Next'
},
asset_workspace: {
  inspect: 'Inspect',
  drawer_title: 'Asset Summary',
  online_status: 'Online',
  motion_status: 'Motion',
  last_seen: 'Last Seen',
  has_open_alerts: 'Has Open Alerts',
  all_alert_states: 'All Alert States',
  alerting_only: 'With Open Alerts',
  no_open_alerts: 'No Open Alerts'
}
```

Use corresponding Chinese labels:

```ts
resource: {
  selected_count: '已选择',
  refresh: '刷新',
  export: '导出',
  reset_filters: '重置筛选',
  bound_devices: '绑定设备',
  open_alerts: '未关闭告警',
  previous: '上一页',
  next: '下一页'
},
asset_workspace: {
  inspect: '查看摘要',
  drawer_title: '资产摘要',
  online_status: '在线状态',
  motion_status: '运动状态',
  last_seen: '最后上报',
  has_open_alerts: '告警状态',
  all_alert_states: '全部告警状态',
  alerting_only: '有未关闭告警',
  no_open_alerts: '无未关闭告警'
}
```

- [ ] **Step 5: Verify Vehicles unit tests pass**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Vehicles.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/components/resource/ResourceTable.test.tsx
```

Expected: PASS.

- [ ] **Step 6: Commit Task 4**

Run:

```bash
git add web/src/pages/Vehicles.tsx web/src/test/pages/Vehicles.test.tsx web/src/i18n/index.ts web/src/App.css
git commit -m "feat: standardize asset resource workspace"
```

---

## Task 5: Follower Backend List Contracts

**Files:**
- Modify device, alert rule, geofence, and unknown-device repository/handler/test files listed in File Structure.

- [ ] **Step 1: Add paginated repository methods**

Add filter structs and methods:

```go
type DeviceListFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Status         string
	DeviceType     string
	Protocol       string
	BindingState   string
	Sort           string
	Page           PageRequest
}

type AlertRuleListFilter struct {
	Keyword  string
	Type     string
	Severity string
	Enabled  *bool
	Sort     string
	Page     PageRequest
}

type GeofenceListFilter struct {
	Keyword string
	Status  string
	Type    string
	Sort    string
	Page    PageRequest
}

type UnknownDeviceListFilter struct {
	Status   string
	Protocol string
	Keyword  string
	Sort     string
	Page     PageRequest
}
```

Extend repository interfaces with:

```go
ListDevicesWorkspace(ctx context.Context, tenantID string, filter DeviceListFilter, scope *AccountScope) (*PagedResult[Device], error)
ListRulesWorkspace(ctx context.Context, tenantID string, filter AlertRuleListFilter) (*PagedResult[AlertRule], error)
ListGeofencesWorkspace(ctx context.Context, tenantID string, filter GeofenceListFilter) (*PagedResult[Geofence], error)
ListUnknownDevicesWorkspace(ctx context.Context, tenantID uuid.UUID, filter UnknownDeviceListFilter) (*PagedResult[UnknownDevice], error)
```

Use exactly these method names to avoid Go interface conflicts with existing `List` methods.

- [ ] **Step 2: Add focused repository tests**

Add one focused test per resource:

```bash
go test ./internal/service/repository -run 'DeviceRepositoryListWorkspace|AlertRepositoryListRulesWorkspace|GeofenceRepositoryListWorkspace|UnknownDeviceRepositoryListWorkspace' -count=1
```

Expected before implementation: FAIL.

Each test must verify:

- default page returns `Pagination.Page = 1`
- `PageSize` is honored
- `Total` is count under current filter
- keyword or status filter changes result set

- [ ] **Step 3: Implement follower repository queries**

Implement allow-listed sort only:

Devices:

```text
created_at:desc
created_at:asc
name:asc
name:desc
last_seen_at:desc
```

Alert rules:

```text
created_at:desc
name:asc
name:desc
severity:asc
```

Geofences:

```text
created_at:desc
name:asc
name:desc
```

Unknown devices:

```text
last_seen_at:desc
first_seen_at:desc
seen_count:desc
```

Tenant-scope unknown-device and geofence pages should return tenant-wide resources. Organization-scope users should receive empty paginated results for tenant-governed first-batch pages that require tenant management scope.

- [ ] **Step 4: Add handler tests for paginated payloads**

Update handler tests so each list endpoint expects:

```go
data := body["data"].(map[string]any)
items := data["items"].([]any)
pagination := data["pagination"].(map[string]any)
```

Verify `items` length and `pagination.total`.

- [ ] **Step 5: Implement handler list responses**

For each handler list method:

- call `parsePageRequest`
- parse resource filters
- call workspace repository method
- return `newListResponse(items, pagination)`
- preserve scope behavior:
  - no business scope: empty page
  - no tenant management scope for alert rules, geofences, unknown devices: empty page
  - organization-scoped devices: only scoped bound devices and direct device scopes

- [ ] **Step 6: Verify backend follower tests pass**

Run:

```bash
go test ./internal/service/repository -run 'ListWorkspace|ListRulesWorkspace' -count=1
go test ./internal/api/handler -run 'DeviceHandlerList|AlertRuleHandlerList|GeofenceHandlerList|UnknownDeviceHandlerList' -count=1
```

Expected: PASS.

- [ ] **Step 7: Commit Task 5**

Run:

```bash
git add internal/service/repository internal/api/handler
git commit -m "feat: add paginated resource list APIs"
```

---

## Task 6: Follower Web Resource Workspace Pages

**Files:**
- Modify client helpers for devices, alert rules, geofences, unknown devices.
- Modify corresponding pages and tests.

- [ ] **Step 1: Add paginated client helpers**

Modify `web/src/api/client.ts`:

```ts
export function getDevicesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: Device[] | PaginatedResponse<Device> } }>('/devices', { params })
    .then(r => normalizePage(r.data.data))
}

export function getAlertRulesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: AlertRule[] | PaginatedResponse<AlertRule> } }>('/alert-rules', { params })
    .then(r => normalizePage(r.data.data))
}

export function getGeofencesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: Geofence[] | PaginatedResponse<Geofence> } }>('/geofences', { params })
    .then(r => normalizePage(r.data.data))
}

export function getUnknownDevicesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: UnknownDevice[] | PaginatedResponse<UnknownDevice> } }>('/unknown-devices', { params })
    .then(r => normalizePage(r.data.data))
}
```

Keep existing array-returning helpers as adapters until all legacy consumers are migrated.

- [ ] **Step 2: Update page tests to expect workspace shell**

For each page test file, add checks for:

- standard title
- filter bar field
- paginated helper called with `page`, `page_size`, and page-specific filters
- table row rendered
- pagination rendered
- permission/no-scope state preserved

Run:

```bash
cd web && npm run test:unit -- \
  src/test/pages/Devices.test.tsx \
  src/test/pages/AlertRules.test.tsx \
  src/test/pages/Geofences.test.tsx \
  src/test/pages/UnknownDevices.test.tsx
```

Expected before implementation: FAIL.

- [ ] **Step 3: Migrate `Devices.tsx`**

Use `ResourceWorkspace`, `ResourceFilterBar`, `ResourceTable`, and `ResourcePagination`.

Filters:

- keyword
- status
- device_type
- protocol
- binding_state

Actions:

- details link
- delete button remains only where existing behavior already allowed it

- [ ] **Step 4: Migrate `AlertRules.tsx`**

Keep Alert Policy Builder modal and toggle behavior. Standardize only:

- page header
- keyword/type/severity/enabled filters
- table shell
- pagination

- [ ] **Step 5: Migrate `Geofences.tsx`**

Keep existing create modal. Standardize:

- keyword/status/type filters
- table shell
- pagination
- tenant permission denied state

- [ ] **Step 6: Migrate `UnknownDevices.tsx`**

Keep guided claim modal. Standardize:

- status/protocol/keyword filters
- table shell
- pagination
- tenant permission denied state

- [ ] **Step 7: Verify follower page tests pass**

Run:

```bash
cd web && npm run test:unit -- \
  src/test/pages/Devices.test.tsx \
  src/test/pages/AlertRules.test.tsx \
  src/test/pages/Geofences.test.tsx \
  src/test/pages/UnknownDevices.test.tsx
```

Expected: PASS.

- [ ] **Step 8: Commit Task 6**

Run:

```bash
git add web/src/api/client.ts web/src/types/index.ts web/src/pages/Devices.tsx web/src/pages/AlertRules.tsx web/src/pages/Geofences.tsx web/src/pages/UnknownDevices.tsx web/src/test/pages/Devices.test.tsx web/src/test/pages/AlertRules.test.tsx web/src/test/pages/Geofences.test.tsx web/src/test/pages/UnknownDevices.test.tsx web/src/i18n/index.ts web/src/App.css
git commit -m "feat: standardize first-batch resource pages"
```

---

## Task 7: E2E Coverage And Documentation

**Files:**
- Create: `web/e2e/12-resource-workspace.spec.ts`
- Modify: `web/e2e/04-geofence-alerts.spec.ts`
- Modify: `web/e2e/06-asset-device-detail.spec.ts`
- Modify: `web/e2e/07-unknown-device-governance.spec.ts`
- Modify: `web/e2e/08-track-and-alert-rules.spec.ts`
- Modify docs listed in File Structure.

- [ ] **Step 1: Add Resource Workspace E2E**

Create `web/e2e/12-resource-workspace.spec.ts`:

```ts
import { expect, test } from '@playwright/test'
import { login } from './helpers'

test.describe('Resource Workspace', () => {
  test('asset workspace supports filters, drawer, selection, and pagination shell', async ({ page }) => {
    await login(page)
    await page.goto('/vehicles')

    await expect(page.getByRole('heading', { name: /Vehicles|车辆|资产/ })).toBeVisible()
    await expect(page.getByRole('table')).toBeVisible()
    await expect(page.getByText(/Selected|已选择/)).toBeHidden()

    const rowSelector = page.getByRole('checkbox', { name: /select row/i }).first()
    await rowSelector.check()
    await expect(page.getByText(/Selected|已选择/)).toBeVisible()

    await page.getByRole('button', { name: /Inspect|查看摘要/ }).first().click()
    await expect(page.getByText(/Asset Summary|资产摘要/)).toBeVisible()
  })

  test('first-batch follower pages expose a standard table and pagination shell', async ({ page }) => {
    await login(page)
    for (const path of ['/devices', '/alert-rules', '/geofences', '/unknown-devices']) {
      await page.goto(path)
      await expect(page.getByRole('table')).toBeVisible()
      await expect(page.getByText(/1 \//)).toBeVisible()
    }
  })
})
```

- [ ] **Step 2: Run E2E and verify failure before implementation is complete**

Run after pages are migrated:

```bash
cd web && npm run test:e2e -- 12-resource-workspace.spec.ts
```

Expected after implementation: PASS.

- [ ] **Step 3: Update API contract**

Modify `docs/api-contract-v1.md`:

- Replace section `2.5 分页` payload with `items + pagination`.
- Add Product Runtime v1.4 note for first-batch resources.
- Explicitly say telemetry/event streams may use cursor pagination later.

Use this payload:

```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

- [ ] **Step 4: Update Web blueprint**

Modify `docs/web-platform-blueprint-v1.md`:

- update v1.4 section to prioritize Resource Workspace standardization
- move AMap/geofence map/track enhancements to later v1.4 follow-up or v1.5
- mention asset page as sample Resource Workspace page

- [ ] **Step 5: Update testing guide**

Modify `docs/testing.md`:

- E2E file count becomes 12
- Add `12-resource-workspace.spec.ts` to the E2E list

- [ ] **Step 6: Run verification**

Run:

```bash
go test ./internal/service/repository -count=1
go test ./internal/api/handler -count=1
cd web && npm run test:unit -- src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx
cd web && npm run build
cd web && npm run test:e2e -- 12-resource-workspace.spec.ts
```

Expected:

- Go tests pass.
- Web unit tests pass.
- Web build passes with only existing Vite chunk-size warning if still present.
- E2E passes.

- [ ] **Step 7: Add v1.4 status document**

Create `docs/product-runtime-v1.4-status.md` with:

- summary
- completed commits
- verification matrix
- runtime notes
- known deferred items
- recommended v1.5 or next-phase focus

- [ ] **Step 8: Commit Task 7**

Run:

```bash
git add web/e2e/12-resource-workspace.spec.ts docs/api-contract-v1.md docs/web-platform-blueprint-v1.md docs/testing.md docs/dev-environment.md docs/product-runtime-v1.4-status.md docs/README.md
git commit -m "docs: record product runtime v1.4 resource workspace"
```

---

## Final Verification Before Merge

Run:

```bash
git status --short --branch
go test ./internal/service/repository -count=1
go test ./internal/api/handler -count=1
cd web && npm run test:unit -- src/test/api/client-2.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx
cd web && npm run build
cd web && npm run test:e2e -- 12-resource-workspace.spec.ts
git diff --check
```

Expected:

- Worktree clean except intentional unpushed commits.
- Go tests pass.
- Web tests pass.
- Build passes.
- E2E resource workspace spec passes.
- `git diff --check` has no output.

## Commit Rhythm

Commit after each task:

1. `feat: add shared resource pagination contract`
2. `feat: add paginated asset workspace API`
3. `feat: add resource workspace web primitives`
4. `feat: standardize asset resource workspace`
5. `feat: add paginated resource list APIs`
6. `feat: standardize first-batch resource pages`
7. `docs: record product runtime v1.4 resource workspace`

Do not push to remote until the user explicitly asks.
