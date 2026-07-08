# Product Runtime v1.2 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build Product Runtime v1.2 operator hardening: guided unknown-device claiming, alert policy builder, and map provider/coordinate runtime.

**Architecture:** Keep the existing target-model runtime and v1.1 scope boundary. Add narrow backend APIs where current contracts are too raw, then upgrade Web workflows through small typed helpers and focused page changes. Preserve existing JSONB storage for alert conditions and metadata so v1.2 avoids premature schema expansion.

**Tech Stack:** Go 1.26, PostgreSQL/TimescaleDB/PostGIS, Chi router, React + TypeScript + Vite, Vitest, Playwright, Docker Compose.

---

## 1. Source Documents

- `docs/superpowers/specs/2026-07-08-product-runtime-v1.2-design.md`
- `docs/product-runtime-v1.2-plan.md`
- `docs/api-contract-v1.md`
- `docs/product-workspace-ux-baseline-v1.md`
- `docs/product-runtime-v1.1-status.md`

## 2. File Map

### Unknown Device Guided Claim

- Modify: `internal/service/repository/unknown_device.go`
  - Add request/response structs and repository methods for detail, recent observations, claim-new-device, claim-existing-device.
  - Keep existing `Claim` method as compatibility.
- Modify: `internal/service/repository/unknown_device_test.go`
  - Add integration tests for new-device and existing-device claim paths.
- Modify: `internal/service/repository/device.go`
  - Add a focused exported identity creation helper for guided claim flows.
- Modify: `internal/service/repository/binding.go`
  - Reuse existing `Bind` behavior for optional asset binding from claim-new-device.
- Modify: `internal/api/handler/unknown_device.go`
  - Add `Get`, `ClaimNewDevice`, `ClaimExistingDevice`, and optional `BindAsset` handlers.
- Modify: `internal/api/handler/unknown_device_test.go`
  - Add handler tests for tenant-scope allowed and organization/no-scope forbidden behavior.
- Modify: `internal/api/handler/response.go`
  - Add detail response fields for recent observations and claim metadata.
- Modify: `internal/api/router/router.go`
  - Wire new endpoints.
- Modify: `web/src/api/client.ts`
  - Add `getUnknownDevice`, `claimUnknownDeviceAsNewDevice`, `claimUnknownDeviceAsExistingDevice`, and `bindClaimedUnknownDeviceAsset`.
- Modify: `web/src/types/index.ts`
  - Add unknown-device detail, observation, claim request, and claim result types.
- Modify: `web/src/pages/UnknownDevices.tsx`
  - Replace raw ID claim modal with guided drawer/wizard.
- Modify: `web/src/test/pages/UnknownDevices.test.tsx`
- Modify: `web/e2e/07-unknown-device-governance.spec.ts`
- Modify: `migrations/000017_demo_seed_v2.up.sql`
- Modify: `migrations/000017_demo_seed_v2.down.sql`

### Alert Policy Builder

- Create: `web/src/utils/alertPolicyBuilder.ts`
  - Convert between `AlertRule` and typed builder draft.
  - Validate typed fields.
  - Build `AlertRuleInput` with `condition`, `dedup_window_seconds`, and `metadata.notifications`.
- Create: `web/src/test/utils/alertPolicyBuilder.test.ts`
- Modify: `web/src/types/index.ts`
  - Expand `AlertRuleInput` to include `schedule`, `dedup_window_seconds`, and `metadata`.
  - Add alert policy builder draft/notification types.
- Modify: `web/src/api/client.ts`
  - Keep existing `/alert-rules` endpoint path and expand request type to accept metadata and dedup window.
- Modify: `web/src/pages/AlertRules.tsx`
  - Replace raw JSON-first modal with typed policy builder and advanced JSON fallback.
- Modify: `web/src/test/pages/AlertRules.test.tsx`
- Modify: `web/e2e/08-track-and-alert-rules.spec.ts`
- Modify: `web/src/i18n/index.ts`
  - Add labels for policy sections, notification actions, dedup window, and validation messages.

### Map Provider And Coordinate Runtime

- Create: `internal/service/repository/map_settings.go`
  - Read tenant map provider/settings from existing `map_providers`, `map_layers`, and `tenant_map_settings`.
- Create: `internal/service/repository/map_settings_test.go`
- Modify: `internal/service/repository/repositories.go`
  - Add map settings repository.
- Create: `internal/api/handler/map_settings.go`
- Create: `internal/api/handler/map_settings_test.go`
- Modify: `internal/api/router/router.go`
  - Wire `GET /api/map-settings`.
- Modify: `web/src/types/index.ts`
  - Add `MapSettings` and coordinate selection types.
- Modify: `web/src/api/client.ts`
  - Add `getMapSettings`.
- Create: `web/src/utils/coordinates.ts`
  - Centralize raw/display coordinate selection.
- Create: `web/src/test/utils/coordinates.test.ts`
- Modify: `web/src/pages/MapPage.tsx`
  - Load map settings and use coordinate helper.
- Modify: `web/src/pages/AssetDetail.tsx`
  - Use coordinate helper or display raw/display context consistently.
- Modify: `web/src/pages/TrackHistory.tsx`
  - Use coordinate helper or display raw/display context consistently.
- Modify: `web/src/test/pages/MapPage.test.tsx`
- Modify: `web/e2e/03-realtime-map.spec.ts`

### Status And Verification

- Create: `docs/product-runtime-v1.2-status.md`
- Modify: `docs/testing.md`
- Modify: `docs/dev-environment.md`

---

## 3. Implementation Tasks

### Task 1: Unknown Device Guided Claim Backend

**Files:**

- Modify: `internal/service/repository/unknown_device.go`
- Modify: `internal/service/repository/unknown_device_test.go`
- Modify: `internal/service/repository/device.go`
- Modify: `internal/api/handler/unknown_device.go`
- Modify: `internal/api/handler/unknown_device_test.go`
- Modify: `internal/api/handler/response.go`
- Modify: `internal/api/router/router.go`
- Modify: `migrations/000017_demo_seed_v2.up.sql`
- Modify: `migrations/000017_demo_seed_v2.down.sql`

- [ ] **Step 1: Add repository tests for claim-new-device**

Add a test in `internal/service/repository/unknown_device_test.go` that:

```go
func TestUnknownDeviceRepositoryClaimNewDevice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()

	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Claim Tenant', 'active')`, tenantID, "claim-new-"+tenantID.String())
	mustExec(t, db, `INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status) VALUES ($1, $2, 'claim-admin', 'hash', 'Claim Admin', 'active')`, accountID, tenantID)
	mustExec(t, db, `
		INSERT INTO unknown_devices (id, tenant_hint, protocol, identity_type, raw_value, normalized_value, first_seen_at, last_seen_at, seen_count, status)
		VALUES ($1, $2, 'jtt808', 'terminal_id', '013800009999', '013800009999', NOW(), NOW(), 3, 'new')`, unknownID, tenantID)

	repo := NewUnknownDeviceRepository(db)
	result, err := repo.ClaimNewDevice(ctx, UnknownDeviceClaimNewDevice{
		UnknownDeviceID: unknownID,
		TenantID:        tenantID,
		ActorID:         accountID,
		DeviceName:      "Claimed MDVR",
		IdentityStatus:  "verified",
	})
	if err != nil {
		t.Fatalf("ClaimNewDevice() error = %v", err)
	}
	if result.DeviceID == uuid.Nil || result.IdentityID == uuid.Nil {
		t.Fatalf("expected claimed device and identity ids, got %+v", result)
	}

	var status string
	var claimedDeviceID uuid.UUID
	var claimedIdentityID uuid.UUID
	err = db.QueryRow(`
		SELECT status, claimed_device_id, claimed_identity_id
		FROM unknown_devices
		WHERE id = $1`, unknownID).Scan(&status, &claimedDeviceID, &claimedIdentityID)
	if err != nil {
		t.Fatalf("query claimed unknown: %v", err)
	}
	if status != "claimed" || claimedDeviceID != result.DeviceID || claimedIdentityID != result.IdentityID {
		t.Fatalf("unexpected claim state status=%s device=%s identity=%s result=%+v", status, claimedDeviceID, claimedIdentityID, result)
	}
}
```

- [ ] **Step 2: Add repository tests for claim-existing-device**

Add a second test in `internal/service/repository/unknown_device_test.go` that inserts an existing `devices` row, claims an unknown identity onto that device, and asserts:

```go
if result.DeviceID != existingDeviceID {
	t.Fatalf("expected existing device %s, got %s", existingDeviceID, result.DeviceID)
}
```

Also query `device_identities` to assert a `terminal_id` identity was created with `status = 'verified'`.

- [ ] **Step 3: Run repository tests and verify they fail**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestUnknownDeviceRepositoryClaim'
```

Expected: compile failure because `ClaimNewDevice`, `ClaimExistingDevice`, and related structs do not exist yet.

- [ ] **Step 4: Implement repository claim structs and methods**

In `internal/service/repository/unknown_device.go`, add:

```go
type UnknownDeviceClaimNewDevice struct {
	UnknownDeviceID uuid.UUID
	TenantID        uuid.UUID
	ActorID         uuid.UUID
	DeviceName      string
	ModelID         *uuid.UUID
	Status          string
	IdentityStatus  string
	AssetID         *uuid.UUID
}

type UnknownDeviceClaimExistingDevice struct {
	UnknownDeviceID uuid.UUID
	TenantID        uuid.UUID
	ActorID         uuid.UUID
	DeviceID        uuid.UUID
	IdentityStatus  string
}

type UnknownDeviceClaimResult struct {
	UnknownDevice *UnknownDevice
	DeviceID      uuid.UUID
	IdentityID    uuid.UUID
}
```

Extend `UnknownDeviceRepository`:

```go
ClaimNewDevice(ctx context.Context, input UnknownDeviceClaimNewDevice) (*UnknownDeviceClaimResult, error)
ClaimExistingDevice(ctx context.Context, input UnknownDeviceClaimExistingDevice) (*UnknownDeviceClaimResult, error)
```

Implement both methods in one DB transaction:

- Load and lock unknown row with `FOR UPDATE`.
- Validate `tenant_hint = input.TenantID`.
- Create or reuse `devices` row for `ClaimNewDevice`.
- Insert identity using unknown protocol/type/raw/normalized values.
- Update `unknown_devices` claim metadata.
- If `AssetID` is present, insert an active asset-device binding through the existing binding table semantics.

- [ ] **Step 5: Add handler tests for guided claim endpoints**

In `internal/api/handler/unknown_device_test.go`, add tests that call:

```http
POST /api/unknown-devices/{id}/claim-new-device
POST /api/unknown-devices/{id}/claim-existing-device
```

Assert tenant-scope account receives 200/201 and organization-scoped or no-scope account receives 403.

- [ ] **Step 6: Implement handler endpoints**

In `internal/api/handler/unknown_device.go`, add methods:

```go
func (h *UnknownDeviceHandler) Get(w http.ResponseWriter, r *http.Request)
func (h *UnknownDeviceHandler) ClaimNewDevice(w http.ResponseWriter, r *http.Request)
func (h *UnknownDeviceHandler) ClaimExistingDevice(w http.ResponseWriter, r *http.Request)
func (h *UnknownDeviceHandler) BindAsset(w http.ResponseWriter, r *http.Request)
```

Use existing `requireUnknownDeviceMutationScope` and `authorizeUnknownDevice` helpers.

- [ ] **Step 7: Wire routes**

In `internal/api/router/router.go`, add:

```go
r.With(auth.RequirePermission("unknown_device:read")).
	Get("/", unknownDeviceH.Get)
r.With(auth.RequirePermission("unknown_device:write")).
	Post("/claim-new-device", unknownDeviceH.ClaimNewDevice)
r.With(auth.RequirePermission("unknown_device:write")).
	Post("/claim-existing-device", unknownDeviceH.ClaimExistingDevice)
r.With(auth.RequirePermission("unknown_device:write")).
	Post("/bind-asset", unknownDeviceH.BindAsset)
```

inside the existing `/unknown-devices/{id}` route.

- [ ] **Step 8: Add repeatable demo seed data**

In `migrations/000017_demo_seed_v2.up.sql`, add at least one unknown row intended for guided claim E2E, with a stable raw value such as `UNKNOWN-CLAIM-001`.

In `migrations/000017_demo_seed_v2.down.sql`, remove that row by raw value.

- [ ] **Step 9: Run focused backend tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'UnknownDevice|Claim'
```

Expected: all focused tests pass.

- [ ] **Step 10: Commit Task 1**

```bash
git add internal/service/repository/unknown_device.go internal/service/repository/unknown_device_test.go internal/service/repository/device.go internal/api/handler/unknown_device.go internal/api/handler/unknown_device_test.go internal/api/handler/response.go internal/api/router/router.go migrations/000017_demo_seed_v2.up.sql migrations/000017_demo_seed_v2.down.sql
git commit -m "feat: add guided unknown device claim backend"
```

### Task 2: Unknown Device Guided Claim Web

**Files:**

- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/pages/UnknownDevices.tsx`
- Modify: `web/src/test/pages/UnknownDevices.test.tsx`
- Modify: `web/e2e/07-unknown-device-governance.spec.ts`
- Modify: `web/src/i18n/index.ts`

- [ ] **Step 1: Add Web API/types tests or update page mocks**

Update `web/src/test/pages/UnknownDevices.test.tsx` mocks to include:

```ts
getUnknownDevice: vi.fn()
claimUnknownDeviceAsNewDevice: vi.fn()
claimUnknownDeviceAsExistingDevice: vi.fn()
```

Add a test named:

```ts
it('can claim an unknown device as a new managed device', async () => {
  // opens claim drawer, fills device name, submits, expects claimUnknownDeviceAsNewDevice call
})
```

- [ ] **Step 2: Run Web unknown-device test and verify it fails**

Run:

```bash
cd web && npm run test:unit -- UnknownDevices.test.tsx
```

Expected: fail because API helpers and UI controls do not exist.

- [ ] **Step 3: Extend Web types**

In `web/src/types/index.ts`, add:

```ts
export interface UnknownDeviceObservation {
  id: string
  received_at: string
  gateway_id?: string
  remote_addr?: string
  sample_payload?: Record<string, any>
}

export interface UnknownDeviceDetail extends UnknownDevice {
  observations?: UnknownDeviceObservation[]
}

export interface ClaimUnknownAsNewDeviceInput {
  device: {
    name: string
    model_id?: string
    status?: string
    metadata?: Record<string, any>
  }
  identity?: {
    status?: string
  }
  asset_binding?: {
    asset_id: string
    status?: string
  }
}

export interface ClaimUnknownAsExistingDeviceInput {
  device_id: string
  identity?: {
    status?: string
  }
}
```

- [ ] **Step 4: Extend Web API client**

In `web/src/api/client.ts`, add:

```ts
export function getUnknownDevice(id: string) {
  return api.get<any, { data: { data: UnknownDeviceDetail } }>(`/unknown-devices/${id}`).then(r => r.data.data)
}

export function claimUnknownDeviceAsNewDevice(id: string, data: ClaimUnknownAsNewDeviceInput) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/claim-new-device`, data).then(r => r.data.data)
}

export function claimUnknownDeviceAsExistingDevice(id: string, data: ClaimUnknownAsExistingDeviceInput) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/claim-existing-device`, data).then(r => r.data.data)
}
```

- [ ] **Step 5: Replace raw claim modal with guided drawer**

In `web/src/pages/UnknownDevices.tsx`, replace `ClaimDraft` with a draft that supports:

```ts
type ClaimMode = 'new_device' | 'existing_device'
type ClaimDraft = {
  unknown: UnknownDevice
  mode: ClaimMode
  deviceName: string
  existingDeviceId: string
  assetId: string
}
```

The drawer should:

- Display unknown protocol/value context.
- Let user choose new device or existing device.
- For new device, require device name.
- For existing device, require existing device id for v1.2 P0.
- Include optional asset id field for same-request binding through `claim-new-device`.

- [ ] **Step 6: Add i18n labels**

In `web/src/i18n/index.ts`, add keys for:

```ts
claim_as_new_device
claim_existing_device
device_name
existing_device_id
optional_asset_id
recent_observations
```

Add both English and Chinese labels.

- [ ] **Step 7: Update E2E guided claim test**

In `web/e2e/07-unknown-device-governance.spec.ts`, add a test that:

- Logs in as `admin`.
- Opens `/unknown-devices`.
- Finds `UNKNOWN-CLAIM-001`.
- Opens claim flow.
- Claims as new device with name `Claimed Unknown Device`.
- Verifies row status becomes `claimed` or API response has `claimed_device_id`.

- [ ] **Step 8: Run focused Web tests**

Run:

```bash
cd web && npm run test:unit -- UnknownDevices.test.tsx
cd web && npm run test:e2e -- 07-unknown-device-governance.spec.ts
```

Expected: both pass.

- [ ] **Step 9: Commit Task 2**

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/pages/UnknownDevices.tsx web/src/test/pages/UnknownDevices.test.tsx web/e2e/07-unknown-device-governance.spec.ts web/src/i18n/index.ts
git commit -m "feat: add guided unknown device claim web flow"
```

### Task 3: Alert Policy Builder

**Files:**

- Create: `web/src/utils/alertPolicyBuilder.ts`
- Create: `web/src/test/utils/alertPolicyBuilder.test.ts`
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/pages/AlertRules.tsx`
- Modify: `web/src/test/pages/AlertRules.test.tsx`
- Modify: `web/e2e/08-track-and-alert-rules.spec.ts`
- Modify: `web/src/i18n/index.ts`

- [ ] **Step 1: Write utility tests**

Create `web/src/test/utils/alertPolicyBuilder.test.ts` with tests for:

```ts
import { describe, expect, it } from 'vitest'
import {
  buildAlertRuleInput,
  draftFromAlertRule,
  validateAlertPolicyDraft,
} from '../../utils/alertPolicyBuilder'

describe('alertPolicyBuilder', () => {
  it('builds overspeed condition and notification metadata', () => {
    const input = buildAlertRuleInput({
      name: 'Overspeed',
      type: 'overspeed',
      severity: 'warning',
      enabled: true,
      threshold: 80,
      durationSeconds: 30,
      dedupWindowSeconds: 300,
      notifications: { web_sound: true, email: true, sms: false },
      advancedConditionText: '',
      useAdvancedCondition: false,
    })
    expect(input.condition).toEqual({ metric: 'speed', operator: '>', threshold: 80, duration_seconds: 30 })
    expect(input.dedup_window_seconds).toBe(300)
    expect(input.metadata).toEqual({ notifications: { web_sound: true, email: true, sms: false } })
  })

  it('validates missing geofence id', () => {
    const errors = validateAlertPolicyDraft({
      name: 'Geofence',
      type: 'geofence_enter',
      severity: 'warning',
      enabled: true,
      geofenceId: '',
      dedupWindowSeconds: 0,
      notifications: { web_sound: false, email: false, sms: false },
      advancedConditionText: '',
      useAdvancedCondition: false,
    })
    expect(errors.geofenceId).toBeTruthy()
  })
})
```

- [ ] **Step 2: Run utility tests and verify they fail**

Run:

```bash
cd web && npm run test:unit -- alertPolicyBuilder.test.ts
```

Expected: fail because utility does not exist.

- [ ] **Step 3: Implement alert policy builder utility**

Create `web/src/utils/alertPolicyBuilder.ts` with:

- `AlertPolicyDraft`
- `AlertPolicyNotifications`
- `draftFromAlertRule(rule?: AlertRule)`
- `validateAlertPolicyDraft(draft)`
- `buildAlertRuleInput(draft)`

Ensure builder emits:

```ts
metadata: { notifications: draft.notifications }
dedup_window_seconds: draft.dedupWindowSeconds
```

- [ ] **Step 4: Expand Web types**

In `web/src/types/index.ts`, update `AlertRuleInput`:

```ts
export interface AlertRuleInput {
  code?: string
  name: string
  type: string
  severity: string
  enabled?: boolean
  condition: Record<string, any>
  schedule?: Record<string, any>
  dedup_window_seconds?: number
  metadata?: Record<string, any>
}
```

- [ ] **Step 5: Update AlertRules page tests**

In `web/src/test/pages/AlertRules.test.tsx`, update create/edit tests to use typed form controls:

- select type `overspeed`
- set threshold `80`
- set duration `30`
- check Web sound and Email
- set dedup `300`
- assert `createAlertRule` includes `condition`, `dedup_window_seconds`, and `metadata.notifications`.

- [ ] **Step 6: Implement AlertRules typed modal**

In `web/src/pages/AlertRules.tsx`:

- Import builder helpers.
- Replace `conditionText`-only draft with `AlertPolicyDraft`.
- Render four sections:
  - basic info
  - trigger condition
  - notification actions
  - deduplication
- Keep advanced JSON fallback behind a checkbox/toggle.

- [ ] **Step 7: Add i18n labels**

In `web/src/i18n/index.ts`, add labels for:

```ts
policy_builder
basic_info
trigger_condition
notifications
web_sound
email
sms
dedup_window
threshold
duration_seconds
offline_seconds
geofence_id
advanced_json
```

- [ ] **Step 8: Update E2E alert policy flow**

In `web/e2e/08-track-and-alert-rules.spec.ts`, update rule create/update to use the typed builder fields and verify API response:

```ts
expect(body.data.metadata.notifications.email).toBe(true)
expect(body.data.dedup_window_seconds).toBe(300)
```

- [ ] **Step 9: Run focused Web tests**

Run:

```bash
cd web && npm run test:unit -- alertPolicyBuilder.test.ts AlertRules.test.tsx
cd web && npm run test:e2e -- 08-track-and-alert-rules.spec.ts
```

Expected: all pass.

- [ ] **Step 10: Commit Task 3**

```bash
git add web/src/utils/alertPolicyBuilder.ts web/src/test/utils/alertPolicyBuilder.test.ts web/src/types/index.ts web/src/api/client.ts web/src/pages/AlertRules.tsx web/src/test/pages/AlertRules.test.tsx web/e2e/08-track-and-alert-rules.spec.ts web/src/i18n/index.ts
git commit -m "feat: add alert policy builder"
```

### Task 4: Map Settings And Coordinate Runtime

**Files:**

- Create: `internal/service/repository/map_settings.go`
- Create: `internal/service/repository/map_settings_test.go`
- Modify: `internal/service/repository/repositories.go`
- Create: `internal/api/handler/map_settings.go`
- Create: `internal/api/handler/map_settings_test.go`
- Modify: `internal/api/router/router.go`
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Create: `web/src/utils/coordinates.ts`
- Create: `web/src/test/utils/coordinates.test.ts`
- Modify: `web/src/pages/MapPage.tsx`
- Modify: `web/src/pages/AssetDetail.tsx`
- Modify: `web/src/pages/TrackHistory.tsx`
- Modify: `web/src/test/pages/MapPage.test.tsx`
- Modify: `web/e2e/03-realtime-map.spec.ts`

- [ ] **Step 1: Add backend repository tests**

Create `internal/service/repository/map_settings_test.go` with a test that uses existing migration seed data and asserts default tenant returns:

```go
if settings.Provider != "osm" {
	t.Fatalf("expected osm provider, got %s", settings.Provider)
}
if settings.DisplayCoordSystem != "wgs84" {
	t.Fatalf("expected wgs84 display coord system, got %s", settings.DisplayCoordSystem)
}
```

- [ ] **Step 2: Implement map settings repository**

Create `internal/service/repository/map_settings.go`:

```go
type MapSettings struct {
	Provider                     string `json:"provider"`
	StyleURL                     *string `json:"style_url"`
	TileURLTemplate              string `json:"tile_url_template"`
	DisplayCoordSystem           string `json:"display_coord_system"`
	Attribution                  string `json:"attribution"`
	RequiresCoordinateCorrection bool `json:"requires_coordinate_correction"`
}

type MapSettingsRepository interface {
	Get(ctx context.Context, tenantID uuid.UUID) (*MapSettings, error)
}
```

Read from `tenant_map_settings`, `map_providers`, and `map_layers`; fall back to OSM constants when no row exists.

- [ ] **Step 3: Wire repository**

Modify `internal/service/repository/repositories.go` to include:

```go
MapSettings MapSettingsRepository
```

- [ ] **Step 4: Add handler tests and handler**

Create `internal/api/handler/map_settings_test.go` and `internal/api/handler/map_settings.go`.

Handler must:

- read tenant id from claims
- require authentication and `dictionary:read` route permission
- return the current tenant map settings even when the user has no business-resource scope
- return map settings envelope

- [ ] **Step 5: Wire route**

In `internal/api/router/router.go`, wire:

```go
mapSettingsH := handler.NewMapSettingsHandler(deps.Repos, deps.Msgs)
r.With(auth.RequirePermission("dictionary:read")).
	Get("/map-settings", mapSettingsH.Get)
```

- [ ] **Step 6: Add coordinate utility tests**

Create `web/src/test/utils/coordinates.test.ts` with tests for:

- matching `display_position` preferred
- raw `position` used for OSM WGS84
- mismatch returns null or a flagged fallback

- [ ] **Step 7: Implement coordinate utility**

Create `web/src/utils/coordinates.ts` with:

```ts
export function selectDisplayPoint(input: {
  position?: GeoJSONPoint | null
  display_position?: GeoJSONPoint | null
  displayCoordSystem: string
}): { point: GeoJSONPoint; source: 'display' | 'raw' } | null
```

- [ ] **Step 8: Update Web API/types**

Add `MapSettings` in `web/src/types/index.ts` and `getMapSettings` in `web/src/api/client.ts`.

- [ ] **Step 9: Update MapPage**

Modify `web/src/pages/MapPage.tsx`:

- load map settings
- build MapLibre style from config
- use coordinate helper for marker positions
- keep OSM fallback when settings request fails

- [ ] **Step 10: Update detail/history pages**

Modify `AssetDetail.tsx` and `TrackHistory.tsx` to use the coordinate helper for display coordinates and keep raw coordinate labels visible where both values exist.

- [ ] **Step 11: Run focused tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'MapSettings'
cd web && npm run test:unit -- coordinates.test.ts MapPage.test.tsx
cd web && npm run test:e2e -- 03-realtime-map.spec.ts
```

Expected: all pass.

- [ ] **Step 12: Commit Task 4**

```bash
git add internal/service/repository/map_settings.go internal/service/repository/map_settings_test.go internal/service/repository/repositories.go internal/api/handler/map_settings.go internal/api/handler/map_settings_test.go internal/api/router/router.go web/src/types/index.ts web/src/api/client.ts web/src/utils/coordinates.ts web/src/test/utils/coordinates.test.ts web/src/pages/MapPage.tsx web/src/pages/AssetDetail.tsx web/src/pages/TrackHistory.tsx web/src/test/pages/MapPage.test.tsx web/e2e/03-realtime-map.spec.ts
git commit -m "feat: add map settings coordinate runtime"
```

### Task 5: v1.2 Verification And Status

**Files:**

- Create: `docs/product-runtime-v1.2-status.md`
- Modify: `docs/testing.md`
- Modify: `docs/dev-environment.md`

- [ ] **Step 1: Rebuild Docker demo**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
```

Expected: backend, gateway, frontend, and simulators build and start.

- [ ] **Step 2: Run full verification matrix**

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
- Web build passes with only known Vite chunk-size warning.
- E2E passes.
- Diff check is clean.

- [ ] **Step 3: Create status document**

Create `docs/product-runtime-v1.2-status.md` with:

- completed task list and commit IDs
- verification commands and results
- remaining risks
- recommended next phase

Remaining risks should include:

- full notification center deferred
- provider credentials deferred
- organization-scoped alert policies deferred
- richer unknown-device vendor/model suggestions deferred if not implemented

- [ ] **Step 4: Update testing and dev environment docs**

Update `docs/testing.md` and `docs/dev-environment.md` with:

- new E2E suite count
- v1.2 demo claim data if added
- map settings note
- alert policy builder test note

- [ ] **Step 5: Commit Task 5**

```bash
git add docs/product-runtime-v1.2-status.md docs/testing.md docs/dev-environment.md
git commit -m "docs: record product runtime v1.2 status"
```

---

## 4. Execution Notes

- Commit after each task.
- Do not push remote unless explicitly requested.
- Keep organization-scoped alert policies out of v1.2 implementation unless the user changes scope.
- Keep advanced JSON fallback in Alert Rules so existing rules remain editable.
- Keep the existing `POST /unknown-devices/{id}/claim` compatibility endpoint.
- Do not require paid map provider credentials for any test.

## 5. Final Verification Before Merge

After Task 5, run or confirm these exact commands on the final branch:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git diff --check
git status --short --branch
```

Then use `superpowers:finishing-a-development-branch` to decide whether to merge locally, push/open PR, keep the branch, or discard.
