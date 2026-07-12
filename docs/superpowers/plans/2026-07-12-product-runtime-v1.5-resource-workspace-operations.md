# Product Runtime v1.5 Resource Workspace Operations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Strengthen OpenFMS Resource Workspace into a stable resource-management baseline with shared API query validation, organization-scope narrowing, Web query/state primitives, asset-page sample behavior, follower-page alignment, tests, Docker verification, and developer manual acceptance.

**Architecture:** Build on v1.4 rather than replacing it. Add focused backend list-query helpers and scope checks, add focused Web query/state helpers, keep assets as the complete sample page, then align devices, alert rules, geofences, and unknown devices to the same operational grammar. Keep the self-hosted MVP simple: no external queues, workflow engines, map SDK rollout, or delivery providers.

**Tech Stack:** Go backend with chi handlers and PostgreSQL repositories, React + TypeScript + Vite frontend, Vitest + React Testing Library unit tests, Playwright E2E tests, Docker Compose demo runtime.

---

## Source Design

Implement against:

- `docs/superpowers/specs/2026-07-11-product-runtime-v1.5-resource-workspace-operations-design.md`
- `docs/api-contract-v1.md`
- `docs/web-platform-blueprint-v1.md`
- `docs/product-workspace-ux-baseline-v1.md`
- `docs/product-runtime-v1.4-status.md`

## Execution Rules

- Work on branch `codex/product-runtime-v1.5-plan` unless the user explicitly chooses another branch.
- Make one local commit after each task.
- Use TDD where code behavior changes: write or update focused tests first, run them to see the expected failure, then implement.
- Do not push remote unless the user explicitly asks.
- Do not introduce Kafka, NATS, SMTP/SMS provider delivery, external workflow engines, map provider SDK rollout, or broad UI redesign.
- Final acceptance must include both automated verification and developer manual experience in Docker.

## File Structure

### Backend shared list contract

- Modify: `internal/api/handler/list_response.go`
  - Add shared list query parsing for page, page_size, sort, keyword, status, and organization_id.
  - Add shared error codes for list validation.
- Modify: `internal/api/handler/list_response_test.go`
  - Cover parsing defaults, invalid page/page_size, invalid sort syntax, allowed sort fields, and organization ID parsing.
- Modify: `internal/service/repository/list.go`
  - Add sort allowlist helpers and shared list validation types if needed.
- Modify: `internal/service/repository/list_test.go`
  - Cover sort allowlist behavior and page normalization.
- Modify: `internal/service/repository/scope.go`
  - Add helper for explicit organization-filter authorization.
- Modify: `internal/service/repository/organization_scope_test.go` or create `internal/service/repository/scope_test.go`
  - Cover tenant scope, visible org scope, out-of-scope org, and no-scope behavior.

### Backend first-batch resources

- Modify: `internal/api/handler/asset.go`
- Modify: `internal/api/handler/asset_test.go`
- Modify: `internal/service/repository/asset.go`
- Modify: `internal/service/repository/asset_test.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/device_test.go`
- Modify: `internal/service/repository/device.go`
- Modify: `internal/service/repository/device_test.go`
- Modify: `internal/api/handler/alert_rule.go`
- Modify: `internal/api/handler/alert_rule_test.go`
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/alert_test.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/geofence_test.go`
- Modify: `internal/service/repository/geofence.go`
- Modify: `internal/service/repository/geofence_test.go`
- Modify: `internal/api/handler/unknown_device.go`
- Modify: `internal/api/handler/unknown_device_test.go`
- Modify: `internal/service/repository/unknown_device.go`
- Modify: `internal/service/repository/unknown_device_test.go`

### Web shared resource contract

- Modify: `web/src/types/index.ts`
  - Add explicit `ResourceQuery`, `ResourceSort`, and list-state types if useful.
- Create: `web/src/components/resource/query.ts`
  - Own resource query defaults, URL param parsing, URL param serialization, and filter-change page reset helpers.
- Create: `web/src/test/components/resource/query.test.ts`
  - Cover query parsing, serialization, page reset behavior, and empty-value omission.
- Modify: `web/src/components/resource/ResourceWorkspace.tsx`
  - Add standard state rendering support.
- Modify: `web/src/components/resource/ResourceStates.tsx`
  - Add consistent loading, empty, error, no-scope, and unauthorized state components or props.
- Modify: `web/src/components/resource/ResourcePagination.tsx`
  - Add page-size control if not already present.
- Modify: `web/src/components/resource/ResourceBulkBar.tsx`
  - Add clear-selection affordance.
- Modify: `web/src/components/resource/ResourceDrawer.tsx`
  - Add close action support.
- Modify: `web/src/components/resource/index.ts`
  - Export new helpers and components.

### Web first-batch pages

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
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client-2.test.ts`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/App.css`

### E2E, docs, version, manual acceptance

- Create: `web/e2e/13-resource-workspace-operations.spec.ts`
- Modify: `web/e2e/helpers.ts`
- Modify: `VERSION`
- Modify: `docs/api-contract-v1.md`
- Modify: `docs/web-platform-blueprint-v1.md`
- Modify: `docs/product-workspace-ux-baseline-v1.md`
- Create: `docs/product-runtime-v1.5-status.md`
- Modify: `docs/testing.md`

---

## Task 1: Backend Shared List Query Contract

**Files:**
- Modify: `internal/api/handler/list_response.go`
- Modify: `internal/api/handler/list_response_test.go`
- Modify: `internal/service/repository/list.go`
- Modify: `internal/service/repository/list_test.go`

- [ ] **Step 1: Add failing handler tests for shared list query parsing**

Add tests to `internal/api/handler/list_response_test.go`:

```go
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
```

- [ ] **Step 2: Run handler tests and verify failure**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'ParseListQuery' -count=1
```

Expected: FAIL because `parseListQuery` and `listQueryOptions` do not exist.

- [ ] **Step 3: Implement shared handler query parser**

Add to `internal/api/handler/list_response.go`:

```go
type listQueryOptions struct {
	DefaultSort  string
	AllowedSorts []string
}

type listQuery struct {
	Page           repository.PageRequest
	Sort           string
	Keyword        string
	Status         string
	OrganizationID *uuid.UUID
}

func parseListQuery(w http.ResponseWriter, r *http.Request, opts listQueryOptions) (listQuery, bool) {
	page, ok := parsePageRequest(w, r)
	if !ok {
		return listQuery{}, false
	}
	query := r.URL.Query()
	sortValue := query.Get("sort")
	if sortValue == "" {
		sortValue = opts.DefaultSort
	}
	if !stringInSlice(sortValue, opts.AllowedSorts) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_sort", "Invalid sort")
		return listQuery{}, false
	}
	var orgID *uuid.UUID
	rawOrgID := query.Get("organization_id")
	if rawOrgID == "" {
		rawOrgID = query.Get("org_id")
	}
	if rawOrgID != "" {
		parsed, err := uuid.Parse(rawOrgID)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid organization ID")
			return listQuery{}, false
		}
		orgID = &parsed
	}
	return listQuery{
		Page:           page,
		Sort:           sortValue,
		Keyword:        query.Get("keyword"),
		Status:         query.Get("status"),
		OrganizationID: orgID,
	}, true
}

func stringInSlice(value string, allowed []string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}
```

Also add the `github.com/google/uuid` import.

- [ ] **Step 4: Update page-size error codes**

In `parsePageRequest`, change invalid page errors from `common.bad_request` to `list.invalid_page` and invalid page size errors to `list.invalid_page_size`, preserving status `400`.

- [ ] **Step 5: Run handler query tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'ParseListQuery|ParsePageRequest' -count=1
```

Expected: PASS.

- [ ] **Step 6: Commit Task 1**

Run:

```bash
git add internal/api/handler/list_response.go internal/api/handler/list_response_test.go internal/service/repository/list.go internal/service/repository/list_test.go
git commit -m "feat: add shared resource list query parsing"
```

---

## Task 2: Organization-Scope Narrowing Enforcement

**Files:**
- Modify: `internal/service/repository/scope.go`
- Create or modify: `internal/service/repository/scope_test.go`
- Modify: `internal/api/handler/asset.go`
- Modify: `internal/api/handler/asset_test.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/device_test.go`

- [ ] **Step 1: Add failing scope helper tests**

Create or update `internal/service/repository/scope_test.go`:

```go
func TestAccountScopeCanUseOrganizationFilter(t *testing.T) {
	visibleOrg := uuid.New()
	hiddenOrg := uuid.New()

	tenantScope := &AccountScope{HasTenantScope: true}
	if !tenantScope.CanUseOrganizationFilter(&hiddenOrg) {
		t.Fatal("tenant scope should allow explicit organization filter")
	}

	orgScope := &AccountScope{OrganizationIDs: []uuid.UUID{visibleOrg}}
	if !orgScope.CanUseOrganizationFilter(&visibleOrg) {
		t.Fatal("visible organization should be allowed")
	}
	if orgScope.CanUseOrganizationFilter(&hiddenOrg) {
		t.Fatal("hidden organization should be rejected")
	}
	if !orgScope.CanUseOrganizationFilter(nil) {
		t.Fatal("empty organization filter should be allowed")
	}
}

func TestAccountScopeCanUseOrganizationFilterRejectsNoScope(t *testing.T) {
	visibleOrg := uuid.New()
	noScope := &AccountScope{}
	if noScope.CanUseOrganizationFilter(&visibleOrg) {
		t.Fatal("no-scope account should reject explicit organization filter")
	}
}
```

- [ ] **Step 2: Run scope tests and verify failure**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'CanUseOrganizationFilter' -count=1
```

Expected: FAIL because `CanUseOrganizationFilter` does not exist.

- [ ] **Step 3: Implement scope helper**

Add to `internal/service/repository/scope.go`:

```go
func (scope *AccountScope) CanUseOrganizationFilter(orgID *uuid.UUID) bool {
	if orgID == nil {
		return true
	}
	if scope == nil {
		return false
	}
	if scope.HasTenantScope {
		return true
	}
	return uuidSliceContains(scope.OrganizationIDs, *orgID)
}
```

- [ ] **Step 4: Run scope tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'CanUseOrganizationFilter' -count=1
```

Expected: PASS.

- [ ] **Step 5: Add handler tests for explicit out-of-scope organization filter**

Add focused tests to `internal/api/handler/asset_test.go` and `internal/api/handler/device_test.go` that:

```go
func TestAssetHandlerListRejectsOutOfScopeOrganizationFilter(t *testing.T) {
	visibleOrgID := uuid.New()
	hiddenOrgID := uuid.New()
	// Build the existing handler test fixture with account scope containing visibleOrgID.
	// Request /api/assets?organization_id=hiddenOrgID.String().
	// Assert HTTP 403 and error.code == "scope.out_of_scope".
}
```

Use existing test fixture helpers in each file rather than creating a new server stack.

- [ ] **Step 6: Implement handler checks**

In `internal/api/handler/asset.go`, after parsing the asset filter and before calling the repository:

```go
if !scope.CanUseOrganizationFilter(filter.OrganizationID) {
	middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
	return
}
```

In `internal/api/handler/device.go`, apply the same check to `filter.OrganizationID`.

- [ ] **Step 7: Run focused handler tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'OutOfScopeOrganizationFilter|AssetHandlerList|DeviceHandler' -count=1
```

Expected: PASS.

- [ ] **Step 8: Commit Task 2**

Run:

```bash
git add internal/service/repository/scope.go internal/service/repository/scope_test.go internal/api/handler/asset.go internal/api/handler/asset_test.go internal/api/handler/device.go internal/api/handler/device_test.go
git commit -m "feat: enforce resource organization scope narrowing"
```

---

## Task 3: Backend Resource Sort And Filter Validation Alignment

**Files:**
- Modify: `internal/api/handler/asset.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/alert_rule.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/unknown_device.go`
- Modify tests for the five corresponding handler files.
- Modify repositories only where sort allowlists differ from the v1.5 spec.

- [ ] **Step 1: Define per-resource handler sort allowlists**

Use these allowlists:

```go
var assetListSorts = []string{"last_seen_at:desc", "last_seen_at:asc", "created_at:desc", "created_at:asc", "name:asc", "name:desc"}
var deviceListSorts = []string{"created_at:desc", "created_at:asc", "name:asc", "name:desc", "last_seen_at:desc"}
var alertRuleListSorts = []string{"created_at:desc", "created_at:asc", "name:asc", "name:desc", "severity:asc", "updated_at:desc"}
var geofenceListSorts = []string{"created_at:desc", "created_at:asc", "updated_at:desc", "name:asc", "name:desc"}
var unknownDeviceListSorts = []string{"last_seen_at:desc", "first_seen_at:desc", "seen_count:desc", "observation_count:desc"}
```

If the database does not have `updated_at` or `observation_count` names for a resource, map them in repository sort expressions to the closest actual column already used by v1.4.

- [ ] **Step 2: Add handler tests for invalid sort on each first-batch resource**

For each handler test file, add a test equivalent to:

```go
func TestAssetHandlerListRejectsInvalidSort(t *testing.T) {
	// Use the existing fixture.
	// Request the list endpoint with ?sort=raw_sql:desc.
	// Assert HTTP 400.
	// Assert error.code == "list.invalid_sort".
	// Assert the fake repository was not called.
}
```

- [ ] **Step 3: Run invalid-sort tests and verify failure**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'RejectsInvalidSort' -count=1
```

Expected: FAIL for resources not yet using `parseListQuery`.

- [ ] **Step 4: Wire handlers to `parseListQuery`**

For each first-batch list handler:

- Call `parseListQuery` with the resource allowlist and default sort.
- Pass `query.Page`, `query.Sort`, `query.Keyword`, `query.Status`, and `query.OrganizationID` into the existing resource-specific filter.
- Keep resource-specific parsing for booleans and enum-like filters.
- Return `list.invalid_filter` for invalid resource-specific filters.

- [ ] **Step 5: Align repository sort expressions**

Update repository sort expression functions so every allowlisted sort either works or is removed from the handler allowlist before tests pass. Required mappings:

```go
// alert rules
case "updated_at:desc":
	return "rule.updated_at DESC, rule.created_at DESC", nil
case "created_at:asc":
	return "rule.created_at ASC", nil

// geofences
case "updated_at:desc":
	return "geofence.updated_at DESC, geofence.created_at DESC", nil
case "created_at:asc":
	return "geofence.created_at ASC", nil

// unknown devices
case "observation_count:desc":
	return "unknown_device.seen_count DESC", nil
```

- [ ] **Step 6: Run focused backend tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler ./internal/service/repository -run 'List|Sort|Workspace|RejectsInvalidSort' -count=1
```

Expected: PASS.

- [ ] **Step 7: Commit Task 3**

Run:

```bash
git add internal/api/handler internal/service/repository
git commit -m "feat: align resource list sort validation"
```

---

## Task 4: Web Resource Query And State Primitives

**Files:**
- Create: `web/src/components/resource/query.ts`
- Create: `web/src/test/components/resource/query.test.ts`
- Modify: `web/src/types/index.ts`
- Modify: `web/src/components/resource/ResourceWorkspace.tsx`
- Modify: `web/src/components/resource/ResourceStates.tsx`
- Modify: `web/src/components/resource/ResourcePagination.tsx`
- Modify: `web/src/components/resource/ResourceBulkBar.tsx`
- Modify: `web/src/components/resource/ResourceDrawer.tsx`
- Modify: `web/src/components/resource/index.ts`
- Modify: `web/src/App.css`

- [ ] **Step 1: Write failing query helper tests**

Create `web/src/test/components/resource/query.test.ts`:

```ts
import { describe, expect, it } from 'vitest'
import { buildResourceSearchParams, parseResourceQuery, resetResourcePage } from '../../../components/resource/query'

describe('resource query helpers', () => {
  it('parses defaults from empty search params', () => {
    expect(parseResourceQuery(new URLSearchParams(), { defaultSort: 'last_seen_at:desc' })).toEqual({
      page: 1,
      page_size: 20,
      sort: 'last_seen_at:desc',
    })
  })

  it('serializes non-empty values and omits empty filters', () => {
    const params = buildResourceSearchParams({
      page: 2,
      page_size: 50,
      sort: 'name:asc',
      keyword: '沪A',
      organization_id: '',
      status: undefined,
      online_status: 'online',
    })
    expect(params.toString()).toContain('page=2')
    expect(params.toString()).toContain('page_size=50')
    expect(params.toString()).toContain('keyword=%E6%B2%AAA')
    expect(params.toString()).toContain('online_status=online')
    expect(params.has('organization_id')).toBe(false)
    expect(params.has('status')).toBe(false)
  })

  it('resets page when filters change', () => {
    expect(resetResourcePage({ page: 5, page_size: 20, sort: 'name:asc' })).toMatchObject({ page: 1 })
  })
})
```

- [ ] **Step 2: Run query helper tests and verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/components/resource/query.test.ts
```

Expected: FAIL because `components/resource/query` does not exist.

- [ ] **Step 3: Implement query helpers**

Create `web/src/components/resource/query.ts`:

```ts
import type { ResourceListParams } from '../../types'

export type ResourceQueryDefaults = {
  defaultSort?: string
  defaultPageSize?: number
}

export function parseResourceQuery(searchParams: URLSearchParams, defaults: ResourceQueryDefaults = {}): ResourceListParams {
  const page = Number(searchParams.get('page') || '1')
  const pageSize = Number(searchParams.get('page_size') || String(defaults.defaultPageSize || 20))
  const query: ResourceListParams = {
    page: Number.isFinite(page) && page > 0 ? page : 1,
    page_size: Number.isFinite(pageSize) && pageSize > 0 ? pageSize : defaults.defaultPageSize || 20,
  }
  const sort = searchParams.get('sort') || defaults.defaultSort
  if (sort) query.sort = sort
  for (const [key, value] of searchParams.entries()) {
    if (['page', 'page_size', 'sort'].includes(key)) continue
    if (value !== '') query[key] = value
  }
  return query
}

export function buildResourceSearchParams(query: ResourceListParams): URLSearchParams {
  const params = new URLSearchParams()
  Object.entries(query).forEach(([key, value]) => {
    if (value === undefined || value === null || value === '') return
    params.set(key, String(value))
  })
  return params
}

export function resetResourcePage(query: ResourceListParams): ResourceListParams {
  return { ...query, page: 1 }
}
```

- [ ] **Step 4: Enhance state, bulk, drawer, and pagination primitives**

Make these component-level changes:

- `ResourceWorkspace` accepts optional `state?: ReactNode` and renders it instead of table/pagination when provided.
- `ResourceBulkBar` accepts `selectedCount` and `onClear`.
- `ResourceDrawer` accepts `onClose` and renders a close button.
- `ResourcePagination` accepts optional `pageSizeOptions` and `onPageSizeChange`.
- `ResourceStates.tsx` exports `ResourceLoadingState`, `ResourceEmptyState`, `ResourceErrorState`, `ResourceNoScopeState`, and `ResourceUnauthorizedState`.

- [ ] **Step 5: Add or update component tests**

Update resource component tests to assert:

- workspace renders provided state instead of table
- bulk bar clear button calls `onClear`
- drawer close button calls `onClose`
- pagination page size change calls `onPageSizeChange`

- [ ] **Step 6: Run Web component tests**

Run:

```bash
cd web && npm run test:unit -- src/test/components/resource/query.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx
```

Expected: PASS.

- [ ] **Step 7: Commit Task 4**

Run:

```bash
git add web/src/components/resource web/src/test/components/resource web/src/types/index.ts web/src/App.css
git commit -m "feat: add resource workspace query primitives"
```

---

## Task 5: Asset Workspace Sample Page

**Files:**
- Modify: `web/src/pages/Vehicles.tsx`
- Modify: `web/src/test/pages/Vehicles.test.tsx`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client-2.test.ts`
- Modify: `web/src/i18n/index.ts`

- [ ] **Step 1: Add failing asset-page tests**

Update `web/src/test/pages/Vehicles.test.tsx` to cover:

```ts
it('resets to page 1 when a filter changes', async () => {
  renderWithProviders(<Vehicles />)
  await screen.findByText('沪A1002')
  await userEvent.click(screen.getByRole('button', { name: /next/i }))
  await userEvent.type(screen.getByLabelText(/search|搜索/i), '沪A')
  await waitFor(() => {
    expect(api.getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, keyword: '沪A' }))
  })
})

it('clears selected assets from the bulk bar', async () => {
  renderWithProviders(<Vehicles />)
  await screen.findByText('沪A1002')
  await userEvent.click(screen.getAllByRole('checkbox')[1])
  expect(screen.getByText(/selected|已选择/i)).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: /clear|清除/i }))
  expect(screen.queryByText(/selected|已选择/i)).not.toBeInTheDocument()
})
```

Use existing test language and mocks in the file; adjust text matchers to the current i18n strings.

- [ ] **Step 2: Run asset-page tests and verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Vehicles.test.tsx
```

Expected: FAIL until the page uses the new shared primitives.

- [ ] **Step 3: Update asset page query handling**

In `web/src/pages/Vehicles.tsx`:

- Use `useSearchParams`.
- Initialize query with `parseResourceQuery(searchParams, { defaultSort: 'last_seen_at:desc' })`.
- Replace separate `page`, `keyword`, `organizationID`, `onlineStatus`, `motionStatus`, and `hasOpenAlerts` state where practical with one `query` object.
- On filter changes, call `resetResourcePage`.
- Serialize query through `buildResourceSearchParams`.
- Keep asset drawer as the complete sample and pass `onClose`.
- Use `ResourceBulkBar` with clear selection.
- Pass `onPageSizeChange` to pagination.

- [ ] **Step 4: Preserve existing asset create/edit/delete behavior**

Keep the existing modal create/edit/delete workflows working. Do not move those workflows to a new module in v1.5.

- [ ] **Step 5: Run asset tests**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Vehicles.test.tsx src/test/api/client-2.test.ts
```

Expected: PASS.

- [ ] **Step 6: Commit Task 5**

Run:

```bash
git add web/src/pages/Vehicles.tsx web/src/test/pages/Vehicles.test.tsx web/src/api/client.ts web/src/test/api/client-2.test.ts web/src/i18n/index.ts
git commit -m "feat: standardize asset workspace operations"
```

---

## Task 6: Follower Page Alignment

**Files:**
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

- [ ] **Step 1: Add follower-page tests**

For each follower page, add tests that assert:

- The page calls its `getXPage` helper with `page`, `page_size`, and default `sort`.
- Changing keyword or status filter resets `page` to `1`.
- Empty data renders `ResourceEmptyState`.
- Selecting a row shows `ResourceBulkBar`, and clear selection removes it.

- [ ] **Step 2: Run follower-page tests and verify failure**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx
```

Expected: FAIL where pages have not yet adopted the shared query and bulk primitives.

- [ ] **Step 3: Update follower pages**

For each page:

- Use the shared query helpers.
- Keep page-specific filters and columns.
- Keep existing create/edit behaviors.
- Use standard Resource Workspace state surfaces.
- Use standard ResourceBulkBar and ResourcePagination props.
- Do not implement full drawer content unless a page already has enough data available.

- [ ] **Step 4: Run follower-page tests**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx
```

Expected: PASS.

- [ ] **Step 5: Commit Task 6**

Run:

```bash
git add web/src/pages/Devices.tsx web/src/pages/AlertRules.tsx web/src/pages/Geofences.tsx web/src/pages/UnknownDevices.tsx web/src/test/pages/Devices.test.tsx web/src/test/pages/AlertRules.test.tsx web/src/test/pages/Geofences.test.tsx web/src/test/pages/UnknownDevices.test.tsx web/src/i18n/index.ts web/src/App.css
git commit -m "feat: align follower resource workspaces"
```

---

## Task 7: E2E Coverage For Resource Operations

**Files:**
- Create: `web/e2e/13-resource-workspace-operations.spec.ts`
- Modify: `web/e2e/helpers.ts`

- [ ] **Step 1: Add E2E test for asset workspace operations**

Create `web/e2e/13-resource-workspace-operations.spec.ts` with coverage for:

```ts
test('asset workspace supports query, selection, drawer close, and pagination operations', async ({ page }) => {
  await login(page)
  await page.getByRole('link', { name: /资产|Assets/i }).click()
  await expect(page.getByRole('heading', { name: /资产|Assets/i })).toBeVisible()
  await page.getByLabel(/搜索|Search/i).fill('沪A1002')
  await expect(page.getByText('沪A1002')).toBeVisible()
  await page.getByRole('checkbox').nth(1).check()
  await expect(page.getByText(/已选择|selected/i)).toBeVisible()
  await page.getByRole('button', { name: /清除|clear/i }).click()
  await expect(page.getByText(/已选择|selected/i)).toHaveCount(0)
  await page.getByRole('button', { name: /查看|Inspect/i }).first().click()
  await expect(page.getByText(/快速查看|Inspect/i)).toBeVisible()
  await page.getByRole('button', { name: /关闭|Close/i }).click()
})
```

Use the actual labels from the running UI after implementation. Prefer resilient regexes for Chinese and English.

- [ ] **Step 2: Add E2E smoke for follower pages**

In the same spec, add a test that visits Devices, Alert Rules, Geofences, and Unknown Devices and verifies each page has:

- Resource heading.
- Search or status filter.
- Table.
- Pagination shell.

- [ ] **Step 3: Run E2E test**

Run:

```bash
cd web && npm run test:e2e -- 13-resource-workspace-operations.spec.ts
```

Expected: PASS.

- [ ] **Step 4: Commit Task 7**

Run:

```bash
git add web/e2e/13-resource-workspace-operations.spec.ts web/e2e/helpers.ts
git commit -m "test: cover resource workspace operations e2e"
```

---

## Task 8: Documentation, Version, And Runtime Status

**Files:**
- Modify: `VERSION`
- Modify: `docs/api-contract-v1.md`
- Modify: `docs/web-platform-blueprint-v1.md`
- Modify: `docs/product-workspace-ux-baseline-v1.md`
- Create: `docs/product-runtime-v1.5-status.md`
- Modify: `docs/testing.md`

- [ ] **Step 1: Update version**

Set `VERSION` to:

```text
v1.5
```

- [ ] **Step 2: Update API contract**

In `docs/api-contract-v1.md`, document:

- common first-batch query params
- sort allowlists
- invalid page/page_size/sort/filter error codes
- explicit out-of-scope organization filters return `403`
- first-batch resource pages keep `items + pagination`

- [ ] **Step 3: Update Web blueprints**

In `docs/web-platform-blueprint-v1.md` and `docs/product-workspace-ux-baseline-v1.md`, document:

- Resource Workspace operations baseline
- asset page as complete sample
- follower page expectations
- developer manual acceptance as a release gate for product runtime work

- [ ] **Step 4: Create runtime status doc**

Create `docs/product-runtime-v1.5-status.md` with:

- Summary
- Completed commits
- Completed scope
- Verification matrix
- Docker manual acceptance checklist
- Deferred items
- Recommended next focus

- [ ] **Step 5: Update testing docs**

In `docs/testing.md`, add the v1.5 focused commands listed in Task 9.

- [ ] **Step 6: Commit Task 8**

Run:

```bash
git add VERSION docs/api-contract-v1.md docs/web-platform-blueprint-v1.md docs/product-workspace-ux-baseline-v1.md docs/product-runtime-v1.5-status.md docs/testing.md
git commit -m "docs: record product runtime v1.5 operations baseline"
```

---

## Task 9: Full Automated Verification

**Files:**
- No code edits expected.

- [ ] **Step 1: Run backend repository tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -count=1
```

Expected: PASS.

- [ ] **Step 2: Run backend handler tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -count=1
```

Expected: PASS.

- [ ] **Step 3: Run focused Web unit tests**

Run:

```bash
cd web && npm run test:unit -- src/test/api/client-2.test.ts src/test/version.test.ts src/test/components/resource/query.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx
```

Expected: PASS.

- [ ] **Step 4: Run Web build**

Run:

```bash
cd web && npm run build
```

Expected: PASS. Existing Vite chunk-size warning is acceptable unless a new build error appears.

- [ ] **Step 5: Run Resource Workspace E2E**

Run:

```bash
cd web && npm run test:e2e -- 12-resource-workspace.spec.ts 13-resource-workspace-operations.spec.ts
```

Expected: PASS.

- [ ] **Step 6: Run whitespace check**

Run:

```bash
git diff --check
```

Expected: PASS with no output.

- [ ] **Step 7: Commit verification status if docs changed**

If verification results were added to `docs/product-runtime-v1.5-status.md`, commit:

```bash
git add docs/product-runtime-v1.5-status.md docs/testing.md
git commit -m "docs: update v1.5 verification results"
```

---

## Task 10: Docker Runtime And Developer Manual Acceptance

**Files:**
- Modify docs only if acceptance results need to be recorded.

- [ ] **Step 1: Rebuild Docker demo runtime**

Run:

```bash
docker compose up -d --build
```

Expected: API, Web, database, and simulator services start successfully.

- [ ] **Step 2: Confirm version in Web**

Developer opens the Web app and verifies:

- Logo subtitle shows `v1.5`.
- The app is not showing stale `v1.4` assets.

- [ ] **Step 3: Manually experience asset workspace**

Developer verifies in browser:

- Asset list loads.
- Search for `沪A1002` filters the list.
- Organization filter options are within the current top scope.
- Online/motion/open-alert filters reset page to `1`.
- Pagination works.
- Page size works if implemented.
- Row selection shows selected count.
- Clear selection works.
- Inspect drawer opens and closes.
- Detail, track, and map quick actions still navigate correctly.

- [ ] **Step 4: Manually experience follower pages**

Developer verifies:

- Devices page has standard filters, table, pagination, empty state, and selection behavior.
- Alert Rules page keeps the alert policy builder and has standard list behavior.
- Geofences page has standard filters, table, pagination, and no old table-format issues.
- Unknown Devices page keeps governance actions and has standard list behavior.

- [ ] **Step 5: Manually experience no-scope and error behavior where practical**

Developer verifies with an available no-scope or mocked account if practical:

- Login still succeeds.
- Business resource pages do not show tenant data.
- Resource pages show no-scope state rather than generic empty data.

If no-scope manual account is not available in seed data, record that automated tests cover it and manual no-scope acceptance is deferred until a seed account exists.

- [ ] **Step 6: Record manual acceptance**

Update `docs/product-runtime-v1.5-status.md` with:

```markdown
## Manual Acceptance

- Docker rebuild: Passed
- Web version shows v1.5: Passed
- Asset workspace manual flow: Passed
- Follower page manual flow: Passed
- No-scope manual flow: Passed / Deferred with reason
- Notes: Developer confirmed asset search, pagination, selection, drawer close, follower-page tables, and version display in the browser.
```

- [ ] **Step 7: Commit manual acceptance notes**

Run:

```bash
git add docs/product-runtime-v1.5-status.md
git commit -m "docs: record v1.5 manual acceptance"
```

---

## Final Completion Criteria

v1.5 is complete only when all of these are true:

- Backend repository tests pass.
- Backend handler tests pass.
- Focused Web unit tests pass.
- Web build passes.
- Resource Workspace E2E tests pass.
- Docker demo rebuild succeeds.
- Developer manually experiences the v1.5 Web runtime and records acceptance.
- `docs/product-runtime-v1.5-status.md` reflects automated and manual verification.
- The branch has one local commit per completed task.
- No remote push has been performed unless the user explicitly requested it.
