# Product Runtime v1.1 Scope Enforcement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Apply tenant and organization scope enforcement to OpenFMS Product Runtime resource APIs and the Web workbench.

**Architecture:** Promote the current organization scope calculation into a reusable effective scope boundary, then pass that scope into repository queries instead of scattering authorization logic across handlers. Keep v1.1 conservative: tenant-level alert rules, tenant-level geofences, tenant-visible unbound devices and unknown devices, organization users limited to scoped resources.

**Tech Stack:** Go 1.26, PostgreSQL/TimescaleDB, Chi HTTP router, React + TypeScript + Vite, Vitest, Playwright, Docker Compose.

---

## 1. Source Documents

- `docs/superpowers/specs/2026-07-07-product-runtime-v1.1-scope-enforcement-design.md`
- `docs/superpowers/specs/2026-07-07-organization-scope-design.md`
- `docs/product-runtime-v1-status.md`
- `docs/api-contract-v1.md`
- `docs/product-workspace-ux-baseline-v1.md`

## 2. File Map

### Backend Scope Boundary

- Modify: `internal/service/repository/organization.go`
  - Extend `AccountScope` with v1.1 effective-scope helper methods.
  - Preserve current `/organization-scope` response compatibility.
- Create: `internal/service/repository/scope.go`
  - Add focused scope helpers such as `HasBusinessScope`, `CanSeeOrganization`, `CanSeeAssetOrg`, `CanSeeTenantWideConfiguration`, and `CanSeeUnknownDevices`.
- Create: `internal/service/repository/scope_test.go`
  - Unit tests for helper behavior without requiring a database.

### Backend Resource Enforcement

- Modify: `internal/api/handler/asset.go`
- Modify: `internal/service/repository/asset.go`
- Modify: `internal/api/handler/asset_test.go`
- Modify: `internal/service/repository/asset_test.go`

- Modify: `internal/api/handler/device.go`
- Modify: `internal/service/repository/device.go`
- Modify: `internal/api/handler/device_test.go`
- Modify: `internal/service/repository/device_test.go`

- Modify: `internal/service/repository/telemetry.go`
- Modify: `internal/service/repository/telemetry_test.go`

- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/geofence.go`
- Modify: `internal/api/handler/alert_rule.go`
- Modify: `internal/api/handler/unknown_device.go`
- Modify tests beside those files.

### Demo And E2E Data

- Modify: `migrations/000017_demo_seed_v2.up.sql`
- Modify: `migrations/000017_demo_seed_v2.down.sql`
- Create: `web/e2e/09-scope-enforcement.spec.ts`
- Modify: `web/e2e/helpers.ts`

### Web Scope UX

- Modify: `web/src/api/client.ts`
- Modify: `web/src/types/index.ts`
- Create: `web/src/hooks/useOrganizationScope.ts`
- Create: `web/src/components/ScopeState.tsx`
- Modify list/detail pages that need no-scope or permission display:
  - `web/src/pages/Vehicles.tsx`
  - `web/src/pages/Devices.tsx`
  - `web/src/pages/MapPage.tsx`
  - `web/src/pages/Alerts.tsx`
  - `web/src/pages/TrackHistory.tsx`
  - `web/src/pages/UnknownDevices.tsx`
  - `web/src/pages/AlertRules.tsx`
  - `web/src/pages/Geofences.tsx`

### Documentation

- Modify: `docs/api-contract-v1.md`
- Modify: `docs/product-workspace-ux-baseline-v1.md`
- Create: `docs/product-runtime-v1.1-status.md`

---

## 3. Implementation Tasks

### Task 1: Effective Scope Helpers And Scoped Demo Accounts

**Files:**

- Modify: `internal/service/repository/organization.go`
- Create: `internal/service/repository/scope.go`
- Create: `internal/service/repository/scope_test.go`
- Modify: `migrations/000017_demo_seed_v2.up.sql`
- Modify: `migrations/000017_demo_seed_v2.down.sql`
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Add focused scope helper tests**

Create `internal/service/repository/scope_test.go` with tests for these behaviors:

```go
package repository

import (
	"testing"

	"github.com/google/uuid"
)

func TestAccountScopeHasBusinessScope(t *testing.T) {
	tenantID := uuid.New()
	orgID := uuid.New()

	cases := []struct {
		name  string
		scope *AccountScope
		want  bool
	}{
		{name: "nil scope", scope: nil, want: false},
		{name: "empty scope", scope: &AccountScope{TenantID: tenantID}, want: false},
		{name: "tenant scope", scope: &AccountScope{TenantID: tenantID, HasTenantScope: true}, want: true},
		{name: "organization scope", scope: &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}}, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.scope.HasBusinessScope(); got != tc.want {
				t.Fatalf("HasBusinessScope() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAccountScopeVisibilityHelpers(t *testing.T) {
	tenantID := uuid.New()
	orgID := uuid.New()
	otherOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()

	tenantScope := &AccountScope{TenantID: tenantID, HasTenantScope: true}
	if !tenantScope.CanSeeAssetOrg(nil) {
		t.Fatalf("tenant scope should see unassigned assets")
	}
	if !tenantScope.CanSeeDevice(nil, nil) {
		t.Fatalf("tenant scope should see unbound devices")
	}
	if !tenantScope.CanSeeUnknownDevices() {
		t.Fatalf("tenant scope should see unknown devices")
	}
	if !tenantScope.CanManageTenantConfiguration() {
		t.Fatalf("tenant scope should manage tenant configuration")
	}

	orgScope := &AccountScope{
		TenantID:         tenantID,
		OrganizationIDs:  []uuid.UUID{orgID},
		AssetIDs:         []uuid.UUID{assetID},
		DeviceIDs:        []uuid.UUID{deviceID},
	}
	if !orgScope.CanSeeAssetOrg(&orgID) {
		t.Fatalf("organization scope should see matching org")
	}
	if orgScope.CanSeeAssetOrg(&otherOrgID) {
		t.Fatalf("organization scope should not see sibling org")
	}
	if orgScope.CanSeeAssetOrg(nil) {
		t.Fatalf("organization scope should not see unassigned asset")
	}
	if !orgScope.CanSeeAsset(&assetID, nil) {
		t.Fatalf("direct asset scope should see asset")
	}
	if !orgScope.CanSeeDevice(&deviceID, nil) {
		t.Fatalf("direct device scope should see device")
	}
	if orgScope.CanSeeDevice(nil, nil) {
		t.Fatalf("organization scope should not see unbound device by default")
	}
	if orgScope.CanSeeUnknownDevices() {
		t.Fatalf("organization scope should not see unknown devices")
	}
	if orgScope.CanManageTenantConfiguration() {
		t.Fatalf("organization scope should not manage tenant configuration")
	}
}
```

- [ ] **Step 2: Run helper tests and verify they fail**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestAccountScope'
```

Expected: compile failure because helper methods are not implemented.

- [ ] **Step 3: Implement scope helpers**

Create `internal/service/repository/scope.go`:

```go
package repository

import "github.com/google/uuid"

func (s *AccountScope) HasBusinessScope() bool {
	if s == nil {
		return false
	}
	return s.HasTenantScope || len(s.OrganizationIDs) > 0 || len(s.AssetIDs) > 0 || len(s.DeviceIDs) > 0
}

func (s *AccountScope) CanSeeAsset(assetID *uuid.UUID, orgID *uuid.UUID) bool {
	if s == nil {
		return false
	}
	if s.HasTenantScope {
		return true
	}
	if assetID != nil && uuidSliceContains(s.AssetIDs, *assetID) {
		return true
	}
	return s.CanSeeAssetOrg(orgID)
}

func (s *AccountScope) CanSeeAssetOrg(orgID *uuid.UUID) bool {
	if s == nil {
		return false
	}
	if s.HasTenantScope {
		return true
	}
	if orgID == nil {
		return false
	}
	return uuidSliceContains(s.OrganizationIDs, *orgID)
}

func (s *AccountScope) CanSeeDevice(deviceID *uuid.UUID, boundAssetOrgID *uuid.UUID) bool {
	if s == nil {
		return false
	}
	if s.HasTenantScope {
		return true
	}
	if deviceID != nil && uuidSliceContains(s.DeviceIDs, *deviceID) {
		return true
	}
	return s.CanSeeAssetOrg(boundAssetOrgID)
}

func (s *AccountScope) CanSeeUnknownDevices() bool {
	return s != nil && s.HasTenantScope
}

func (s *AccountScope) CanManageTenantConfiguration() bool {
	return s != nil && s.HasTenantScope
}

func uuidSliceContains(ids []uuid.UUID, target uuid.UUID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
```

- [ ] **Step 4: Run helper tests and verify they pass**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestAccountScope'
```

Expected: PASS.

- [ ] **Step 5: Extend `AccountScope` response fields**

Modify `internal/service/repository/organization.go` `AccountScope` to include:

```go
AllowUnassignedResources bool `json:"allow_unassigned_resources"`
AllowUnknownDevices      bool `json:"allow_unknown_devices"`
```

In `ResolveAccountScope`, set these after scope resolution:

```go
scope.AllowUnassignedResources = scope.HasTenantScope
scope.AllowUnknownDevices = scope.HasTenantScope
```

Modify `internal/api/handler/organization_scope.go` response to include the same JSON fields.

- [ ] **Step 6: Add scoped demo accounts**

Modify `migrations/000017_demo_seed_v2.up.sql` to add stable demo users/accounts and role scope assignments:

- `east_ops` / password compatible with existing auth seed pattern
- `west_ops` / password compatible with existing auth seed pattern
- `noscope` / password compatible with existing auth seed pattern

Use existing tables `accounts`, `roles`, and `account_roles`. Reuse an existing read-capable role where possible. Assign:

- `east_ops`: organization scope for East fleet/org.
- `west_ops`: organization scope for West fleet/org.
- `noscope`: active account with no `account_roles`.

Add stable East/West asset labels if seed data does not already contain clear organization split labels.

- [ ] **Step 7: Update down migration**

Modify `migrations/000017_demo_seed_v2.down.sql` to delete the added `account_roles` and accounts by username.

- [ ] **Step 8: Document scope response fields**

Modify `docs/api-contract-v1.md` `/organization-scope` response to include:

```json
"allow_unassigned_resources": true,
"allow_unknown_devices": true
```

- [ ] **Step 9: Run focused tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler
```

Expected: PASS.

- [ ] **Step 10: Commit**

```bash
git add internal/service/repository/organization.go internal/service/repository/scope.go internal/service/repository/scope_test.go internal/api/handler/organization_scope.go internal/api/handler/organization_scope_test.go migrations/000017_demo_seed_v2.up.sql migrations/000017_demo_seed_v2.down.sql docs/api-contract-v1.md
git commit -m "feat: add effective scope helpers"
```

### Task 2: Asset, Device, And Telemetry Enforcement

**Files:**

- Modify: `internal/api/handler/asset.go`
- Modify: `internal/service/repository/asset.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/service/repository/device.go`
- Modify: `internal/service/repository/telemetry.go`
- Modify tests beside those files.

- [ ] **Step 1: Write asset repository scope tests**

In `internal/service/repository/asset_test.go`, add tests proving:

- tenant scope lists assigned and unassigned assets
- organization scope lists assets in that organization only
- no-scope list returns empty
- out-of-scope detail returns `ErrNotFound`

Use existing DB test patterns and `OPENFMS_TEST_DATABASE_URL`. Keep test data generated inside the test transaction or inserted with unique UUIDs.

- [ ] **Step 2: Add scoped asset repository methods**

Modify `AssetRepository` in `internal/service/repository/asset.go`:

```go
ListVehiclesScoped(ctx context.Context, tenantID uuid.UUID, orgID *uuid.UUID, scope *AccountScope) ([]*VehicleAsset, error)
GetDetailScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*AssetDetail, error)
```

Implement list behavior:

- nil or empty scope returns `[]*VehicleAsset{}`.
- tenant scope uses current `ListVehicles`.
- organization scope adds `a.org_id = ANY($n)`.
- direct asset IDs are included by `a.id = ANY($n)`.
- unassigned assets are only included for tenant scope.

Implement detail behavior by loading the asset and checking `scope.CanSeeAsset(&asset.ID, asset.OrgID)`.

- [ ] **Step 3: Resolve scope in asset handler**

In `internal/api/handler/asset.go`, resolve account scope in `List`, `Get`, and `GetTrack` using claims tenant and user IDs. Use scoped repository methods.

For `GetTrack`, call scoped asset detail first. If the asset is out of scope, return `404`. Then call telemetry.

- [ ] **Step 4: Apply telemetry track scope**

Keep `TelemetryRepository.ListAssetTrack` unchanged if asset visibility is checked before call. Add handler tests proving `/assets/{id}/track` returns `404` for out-of-scope assets.

- [ ] **Step 5: Add device scoped repository behavior**

Modify `DeviceRepository`:

```go
ListScoped(ctx context.Context, tenantID string, scope *AccountScope) ([]*Device, error)
GetByIDScoped(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*Device, error)
```

Rules:

- tenant scope sees all tenant devices, including devices not bound to assets.
- organization scope sees devices bound to visible assets and direct device scopes.
- no-scope returns empty list.
- out-of-scope detail returns `ErrNotFound`.

- [ ] **Step 6: Resolve scope in device handler**

Modify `internal/api/handler/device.go` list/detail/location/track/stats reads to use scoped methods or scoped pre-checks.

Write handler tests for:

- organization user cannot read sibling device by ID.
- tenant user can read unbound device.
- no-scope list returns empty.

- [ ] **Step 7: Run focused backend tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'Asset|Device|Telemetry'
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/api/handler/asset.go internal/service/repository/asset.go internal/api/handler/asset_test.go internal/service/repository/asset_test.go internal/api/handler/device.go internal/service/repository/device.go internal/api/handler/device_test.go internal/service/repository/device_test.go internal/service/repository/telemetry.go internal/service/repository/telemetry_test.go
git commit -m "feat: enforce scope for assets and devices"
```

### Task 3: Alert, Geofence, Alert Rule, And Unknown Device Enforcement

**Files:**

- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/geofence.go`
- Modify: `internal/api/handler/alert_rule.go`
- Modify: `internal/api/handler/unknown_device.go`
- Modify matching tests.

- [ ] **Step 1: Add alert scoped tests**

Add tests proving:

- tenant scope sees all tenant alerts.
- organization scope sees alerts linked to visible assets/devices.
- sibling organization alerts are hidden.
- acknowledging an out-of-scope alert returns `403` from handler.

- [ ] **Step 2: Add scoped alert repository methods**

Modify `AlertRepository`:

```go
ListScoped(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool, scope *AccountScope) ([]*Alert, error)
GetByIDScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*Alert, error)
```

Use joins to `assets` and/or `devices` where needed. For v1.1, if an alert has no asset/device context, only tenant scope sees it.

- [ ] **Step 3: Enforce alert handler scope**

Modify `AlertHandler.List` and `AlertHandler.Acknowledge` to resolve scope and use scoped methods. Out-of-scope acknowledge should return `403`; missing alert should return `404`.

- [ ] **Step 4: Keep geofence tenant-level**

Modify `GeofenceHandler` to require `scope.CanManageTenantConfiguration()` for list/create/update/delete/get in v1.1.

Expected behavior:

- tenant scope can manage geofences.
- organization scope gets empty list or `403` for writes.
- no-scope gets empty list.

- [ ] **Step 5: Keep alert rules tenant-level**

Modify `AlertRuleHandler` to require `scope.CanManageTenantConfiguration()`.

Expected behavior:

- tenant scope can list/create/update rules.
- organization scope gets empty list for list and `403` for create/update.
- no-scope gets empty list.

- [ ] **Step 6: Enforce unknown device tenant scope**

Modify `UnknownDeviceHandler`:

- list returns empty unless `scope.CanSeeUnknownDevices()`.
- ignore/block/claim return `403` unless tenant scope.
- tenant check by `TenantHint` remains in place.

- [ ] **Step 7: Run focused backend tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler ./internal/service/repository -run 'Alert|Geofence|Unknown|Rule'
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/api/handler/alert_geofence.go internal/service/repository/alert.go internal/service/repository/geofence.go internal/api/handler/alert_rule.go internal/api/handler/unknown_device.go internal/api/handler/*test.go internal/service/repository/*test.go
git commit -m "feat: enforce scope for operations resources"
```

### Task 4: Web Scope UX And Scoped E2E Coverage

**Files:**

- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Create: `web/src/hooks/useOrganizationScope.ts`
- Create: `web/src/components/ScopeState.tsx`
- Modify: affected Web pages.
- Create: `web/e2e/09-scope-enforcement.spec.ts`
- Modify: `web/e2e/helpers.ts`

- [ ] **Step 1: Add organization scope types and API helper**

In `web/src/types/index.ts`, add:

```ts
export interface OrganizationScopeNode {
  id: string
  parent_id?: string | null
  code: string
  name: string
  type: string
  path: string
  status: string
}

export interface DirectScope {
  scope_type: string
  scope_id?: string | null
}

export interface OrganizationScope {
  tenant_id: string
  has_tenant_scope: boolean
  allow_unassigned_resources?: boolean
  allow_unknown_devices?: boolean
  direct_scopes: DirectScope[]
  root_organization_ids: string[]
  organization_ids: string[]
  organizations: OrganizationScopeNode[]
  asset_group_ids?: string[]
  asset_ids?: string[]
  device_ids?: string[]
}
```

In `web/src/api/client.ts`, add:

```ts
export function getOrganizationScope() {
  return api.get<any, { data: { data: OrganizationScope } }>('/organization-scope').then(r => r.data.data)
}
```

- [ ] **Step 2: Add scope hook**

Create `web/src/hooks/useOrganizationScope.ts`:

```ts
import { useEffect, useState } from 'react'
import { getOrganizationScope } from '../api/client'
import type { OrganizationScope } from '../types'

export function useOrganizationScope() {
  const [scope, setScope] = useState<OrganizationScope | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(false)
    getOrganizationScope()
      .then(data => {
        if (!cancelled) setScope(data)
      })
      .catch(() => {
        if (!cancelled) setError(true)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [])

  return {
    scope,
    loading,
    error,
    hasBusinessScope: !!scope && (scope.has_tenant_scope || scope.organization_ids.length > 0 || !!scope.asset_ids?.length || !!scope.device_ids?.length),
  }
}
```

- [ ] **Step 3: Add reusable scope state component**

Create `web/src/components/ScopeState.tsx`:

```tsx
import { useTranslation } from 'react-i18next'

export function NoScopeState() {
  const { t } = useTranslation()
  return <p className="empty">{t('scope.no_scope')}</p>
}

export function PermissionDeniedState() {
  const { t } = useTranslation()
  return <p className="error-banner">{t('scope.permission_denied')}</p>
}
```

Add i18n keys in `web/src/i18n/index.ts`:

```ts
scope: {
  no_scope: 'No visible business scope',
  permission_denied: 'Permission denied or resource not found',
}
```

and zh equivalents.

- [ ] **Step 4: Apply no-scope state to key pages**

Modify pages to call `useOrganizationScope` and render `NoScopeState` when `!loading && !hasBusinessScope`:

- `Vehicles.tsx`
- `Devices.tsx`
- `MapPage.tsx`
- `Alerts.tsx`
- `TrackHistory.tsx`
- `UnknownDevices.tsx`

For tenant-level pages (`UnknownDevices`, `AlertRules`, `Geofences`), use `scope.has_tenant_scope` instead of generic business scope.

- [ ] **Step 5: Add organization filter where already supported**

For `Vehicles.tsx` and `Devices.tsx`, add an organization select using `scope.organizations`. Pass selected org as `org_id` only when API supports it.

If a page does not yet support org filter API, show no select and rely on backend-enforced default list.

- [ ] **Step 6: Add scoped E2E helper login**

Modify `web/e2e/helpers.ts`:

```ts
export async function loginAs(page: Page, username: string, password = 'admin123') {
  await page.goto('/login')
  await page.fill('input[type="text"]', username)
  await page.fill('input[type="password"]', password)
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
}
```

Use the actual seeded password from Task 1.

- [ ] **Step 7: Add scope enforcement E2E**

Create `web/e2e/09-scope-enforcement.spec.ts` with tests:

```ts
import { expect, test } from '@playwright/test'
import { apiGet, loginAs } from './helpers'

test.describe('Scope Enforcement Flow', () => {
  test('tenant admin can see unknown devices', async ({ page }) => {
    await loginAs(page, 'admin')
    const res = await apiGet(page, '/api/unknown-devices')
    expect(res.status()).toBe(200)
    const body = await res.json()
    expect(Array.isArray(body.data)).toBe(true)
    expect(body.data.length).toBeGreaterThan(0)
  })

  test('organization user cannot see unknown devices', async ({ page }) => {
    await loginAs(page, 'east_ops')
    const res = await apiGet(page, '/api/unknown-devices')
    expect(res.status()).toBe(200)
    const body = await res.json()
    expect(body.data).toEqual([])
  })

  test('no-scope user can login but sees no business assets', async ({ page }) => {
    await loginAs(page, 'noscope')
    const res = await apiGet(page, '/api/assets')
    expect(res.status()).toBe(200)
    const body = await res.json()
    expect(body.data).toEqual([])
  })
})
```

Add East/West asset assertions once stable seed labels are confirmed during implementation.

- [ ] **Step 8: Run Web checks**

Run:

```bash
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e -- 09-scope-enforcement.spec.ts
```

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/hooks/useOrganizationScope.ts web/src/components/ScopeState.tsx web/src/i18n/index.ts web/src/pages web/src/test web/e2e/helpers.ts web/e2e/09-scope-enforcement.spec.ts
git commit -m "feat: add scope-aware web states"
```

### Task 5: Full Verification And Status

**Files:**

- Create: `docs/product-runtime-v1.1-status.md`
- Modify: `docs/testing.md`
- Modify: `docs/dev-environment.md`

- [ ] **Step 1: Rebuild Docker demo**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
```

Expected: frontend, backend, gateway, database, redis, and simulators are healthy.

- [ ] **Step 2: Verify scoped demo accounts**

Run API checks with real login tokens or E2E helper:

```bash
cd web && npm run test:e2e -- 09-scope-enforcement.spec.ts
```

Expected: scoped E2E suite passes.

- [ ] **Step 3: Run full verification matrix**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git diff --check
git status --short --branch
```

Expected:

- Go tests pass.
- Web unit tests pass.
- Web build passes.
- All Playwright E2E tests pass.
- `git diff --check` has no output.

- [ ] **Step 4: Write status document**

Create `docs/product-runtime-v1.1-status.md` with:

- completed tasks and commit ids
- verification commands and results
- remaining risks
- recommended next phase

Remaining risks should include:

- organization-owned geofences deferred
- organization-scoped alert rules deferred
- map coordinate/provider strategy still pending
- gateway protocol expansion still pending

- [ ] **Step 5: Update testing docs**

Modify `docs/testing.md` and `docs/dev-environment.md` to mention the scoped E2E suite and demo users:

- `admin`
- `east_ops`
- `west_ops`
- `noscope`

- [ ] **Step 6: Commit**

```bash
git add docs/product-runtime-v1.1-status.md docs/testing.md docs/dev-environment.md
git commit -m "docs: record product runtime v1.1 status"
```

---

## 4. Execution Notes

- Use TDD for each task: write or update the failing test first, run it, implement, rerun.
- Keep each task as one local commit.
- Do not push until the user confirms.
- Do not introduce PostgreSQL RLS in v1.1.
- Do not broaden gateway or simulator scope except for deterministic test support.
- Treat tenant scope as the only scope that can see unassigned resources, unbound devices, unknown devices, tenant-level geofences, and tenant-level alert rules.

## 5. Plan Self-Review

- Spec coverage: Tasks cover effective scope model, asset/device/telemetry enforcement, operational resources, Web UX, E2E, and status documentation.
- Deferred items remain explicit: organization geofences, organization alert rules, map coordinate strategy, gateway expansion.
- Type consistency: Plan uses current `repository.AccountScope`, `OrganizationRepository.ResolveAccountScope`, and existing handler/repository naming.
- Red-flag scan: no unfinished instruction markers are intentionally left in the implementation steps.
