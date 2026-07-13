# Product Runtime v1.7 Single-Device Asset Runtime Closure Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close the mainstream one-asset-one-primary-device runtime loop across asset detail, device detail, map, track, and alert context.

**Architecture:** Extend the existing repository and Chi handler contracts with a small shared runtime summary model. Keep runtime freshness simple and explainable: fresh, stale, or missing based on latest telemetry age and position availability; do not introduce multi-device fusion or new infrastructure.

**Tech Stack:** Go, Chi, PostgreSQL/PostGIS/TimescaleDB through Docker, React, TypeScript, Vitest, Playwright, existing Resource Workspace patterns.

---

## File Structure

Backend runtime contract:

- Create `internal/service/repository/runtime.go`
  - Define `RuntimeFreshnessStatus`, `RuntimeSummary`, and deterministic helper functions for fresh/stale/missing calculation.
  - Use a fixed v1.7 freshness threshold of 15 minutes.
- Create `internal/service/repository/runtime_test.go`
  - Cover fresh, stale, missing timestamp, missing position, and data delay behavior.

Backend asset runtime closure:

- Modify `internal/service/repository/asset.go`
  - Add runtime summary to `AssetStateSnapshot`.
  - Add runtime summary to `BoundDeviceSummary`.
  - Add `OpenAlerts []*AlertListItem` to `AssetDetail`.
  - Load recent non-closed alerts for the asset.
  - Load bound device latest telemetry metadata with the existing bound device query.
- Modify `internal/service/repository/asset_test.go`
  - Add repository tests for asset detail runtime summary, bound device runtime summary, and open alerts.
- Modify `internal/api/handler/asset.go`
  - Expose runtime summary in `current_state`.
  - Expose runtime summary in each bound device row.
  - Replace the current empty `open_alerts` placeholder with real alert responses.
- Modify `internal/api/handler/asset_test.go`
  - Add handler tests proving `current_state.runtime`, `bound_devices[].runtime`, and `open_alerts` are serialized.

Backend device runtime closure:

- Modify `internal/service/repository/device.go`
  - Add `Runtime RuntimeSummary` and `LatestTelemetry *TelemetryRecord` to `Device`.
  - Add `LoadRuntime(ctx context.Context, tenantID uuid.UUID, device *Device) error` as a focused detail helper.
  - Keep list responses lightweight; device detail should carry the richer runtime payload.
- Modify `internal/service/repository/device_test.go`
  - Add tests for detail runtime loading and no-telemetry missing state.
- Modify `internal/api/handler/response.go`
  - Add `runtime` and `latest_telemetry` to `deviceResponse`.
- Modify `internal/api/handler/device.go`
  - Enrich `GET /devices/{id}` with runtime and latest telemetry.
  - Keep `/devices/{id}/location` as a compatibility endpoint.
- Modify `internal/api/handler/device_test.go`
  - Add response assertions for `runtime`, `latest_telemetry`, and `bound_asset`.

Backend alert context continuation:

- Modify `internal/service/repository/alert.go`
  - Add current asset runtime context and current device runtime context to `AlertDetail`.
  - Reuse the shared runtime helper and existing alert detail query boundaries.
- Modify `internal/api/handler/response.go`
  - Add `asset_runtime` and `device_runtime` to `alertDetailResponse`.
- Modify `internal/api/handler/alert_geofence_test.go`
  - Add handler assertions that alert detail includes asset/device runtime context.

Web contracts and pages:

- Modify `web/src/types/index.ts`
  - Add `RuntimeFreshnessStatus`, `RuntimeSummary`, and `latest_telemetry` fields.
- Modify `web/src/api/client.ts`
  - Keep existing helper names; type returned detail responses with the new runtime fields.
- Modify `web/src/pages/AssetDetail.tsx`
  - Show freshness, stale reason, data delay, source device, quick links, bound device runtime, and real open alerts.
- Modify `web/src/pages/DeviceDetail.tsx`
  - Prefer `device.latest_telemetry` from `GET /devices/{id}` and fall back to `/location` only when absent.
  - Show runtime freshness and quick links to bound asset, map, and track history.
- Modify `web/src/pages/MapPage.tsx`
  - Improve marker popup content with asset/device names when available.
  - Add links to asset detail and track history when `asset_id` is present.
  - Accept `?asset_id=` as a focus hint without rewriting the whole map module.
- Modify `web/src/pages/Alerts.tsx`
  - Show asset/device runtime context in the alert detail drawer when present.
- Modify `web/src/i18n/index.ts`
  - Add English and Chinese labels for freshness, source device, data delay, stale reason, quick links, and runtime context.
- Modify `web/src/test/pages/AssetDetail.test.tsx`
  - Assert runtime summary, source device, quick links, and open alerts.
- Modify `web/src/test/pages/DeviceDetail.test.tsx`
  - Assert runtime summary and embedded latest telemetry.
- Modify `web/src/test/pages/MapPage.test.tsx`
  - Assert popup links and focus query behavior at the DOM/mock boundary.
- Modify `web/src/test/pages/Alerts.test.tsx`
  - Assert alert drawer runtime context labels.

E2E, docs, status, version:

- Add `web/e2e/15-single-device-runtime.spec.ts`
  - Cover the v1.7 user path from asset detail to device detail, map, track, and alert detail.
- Modify `docs/api-contract-v1.md`
  - Record added runtime fields for asset detail, device detail, and alert detail.
- Modify `docs/testing.md`
  - Add the v1.7 focused verification command set.
- Add `docs/product-runtime-v1.7-status.md`
  - Record automated verification, Docker rebuild, developer self-acceptance, and product-owner manual acceptance.
- Modify `VERSION`
  - Set the product runtime label to `v1.7`.

---

## Runtime Contract

The v1.7 runtime summary shape is intentionally small and reusable:

```json
{
  "freshness_status": "fresh",
  "freshness_reason": "telemetry_recent",
  "latest_telemetry_at": "2026-07-13T08:30:00Z",
  "last_received_at": "2026-07-13T08:30:03Z",
  "data_age_seconds": 120,
  "data_delay_seconds": 3,
  "source_device_id": "uuid",
  "source_device_name": "MDVR-001"
}
```

Allowed status values:

- `fresh`: latest telemetry exists, position exists when required, and age is less than or equal to 15 minutes.
- `stale`: latest telemetry exists but is older than 15 minutes, or position is missing on a position surface.
- `missing`: no latest telemetry exists for the current surface.

Allowed reason values:

- `telemetry_recent`
- `telemetry_stale`
- `telemetry_missing`
- `position_missing`

---

## Task 1: Shared Runtime Freshness Contract

**Files:**
- Create: `internal/service/repository/runtime.go`
- Create: `internal/service/repository/runtime_test.go`

- [ ] **Step 1: Write failing runtime helper tests**

Create `internal/service/repository/runtime_test.go`:

```go
package repository

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildRuntimeSummaryFresh(t *testing.T) {
	now := time.Date(2026, 7, 13, 8, 30, 0, 0, time.UTC)
	latest := now.Add(-2 * time.Minute)
	received := latest.Add(3 * time.Second)
	deviceID := uuid.New()

	got := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latest,
		LastReceivedAt:    &received,
		RequiresPosition:  true,
		HasPosition:       true,
		SourceDeviceID:    &deviceID,
		SourceDeviceName:  "MDVR-001",
	})

	if got.FreshnessStatus != RuntimeFreshnessFresh {
		t.Fatalf("expected fresh, got %s", got.FreshnessStatus)
	}
	if got.FreshnessReason != "telemetry_recent" {
		t.Fatalf("expected telemetry_recent, got %s", got.FreshnessReason)
	}
	if got.DataAgeSeconds == nil || *got.DataAgeSeconds != 120 {
		t.Fatalf("expected age 120, got %#v", got.DataAgeSeconds)
	}
	if got.DataDelaySeconds == nil || *got.DataDelaySeconds != 3 {
		t.Fatalf("expected delay 3, got %#v", got.DataDelaySeconds)
	}
	if got.SourceDeviceID == nil || *got.SourceDeviceID != deviceID {
		t.Fatalf("expected source device %s, got %#v", deviceID, got.SourceDeviceID)
	}
}

func TestBuildRuntimeSummaryStale(t *testing.T) {
	now := time.Date(2026, 7, 13, 8, 30, 0, 0, time.UTC)
	latest := now.Add(-16 * time.Minute)

	got := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latest,
		RequiresPosition:  true,
		HasPosition:       true,
	})

	if got.FreshnessStatus != RuntimeFreshnessStale {
		t.Fatalf("expected stale, got %s", got.FreshnessStatus)
	}
	if got.FreshnessReason != "telemetry_stale" {
		t.Fatalf("expected telemetry_stale, got %s", got.FreshnessReason)
	}
}

func TestBuildRuntimeSummaryMissingTelemetry(t *testing.T) {
	now := time.Date(2026, 7, 13, 8, 30, 0, 0, time.UTC)

	got := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:              now,
		RequiresPosition: true,
		HasPosition:      false,
	})

	if got.FreshnessStatus != RuntimeFreshnessMissing {
		t.Fatalf("expected missing, got %s", got.FreshnessStatus)
	}
	if got.FreshnessReason != "telemetry_missing" {
		t.Fatalf("expected telemetry_missing, got %s", got.FreshnessReason)
	}
}

func TestBuildRuntimeSummaryPositionMissing(t *testing.T) {
	now := time.Date(2026, 7, 13, 8, 30, 0, 0, time.UTC)
	latest := now.Add(-2 * time.Minute)

	got := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latest,
		RequiresPosition:  true,
		HasPosition:       false,
	})

	if got.FreshnessStatus != RuntimeFreshnessStale {
		t.Fatalf("expected stale for missing position, got %s", got.FreshnessStatus)
	}
	if got.FreshnessReason != "position_missing" {
		t.Fatalf("expected position_missing, got %s", got.FreshnessReason)
	}
}
```

- [ ] **Step 2: Run the failing test in Docker**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestBuildRuntimeSummary -count=1
```

Expected: fail with `undefined: BuildRuntimeSummary`.

- [ ] **Step 3: Add the runtime helper implementation**

Create `internal/service/repository/runtime.go`:

```go
package repository

import (
	"time"

	"github.com/google/uuid"
)

const RuntimeFreshnessThreshold = 15 * time.Minute

type RuntimeFreshnessStatus string

const (
	RuntimeFreshnessFresh   RuntimeFreshnessStatus = "fresh"
	RuntimeFreshnessStale   RuntimeFreshnessStatus = "stale"
	RuntimeFreshnessMissing RuntimeFreshnessStatus = "missing"
)

type RuntimeSummary struct {
	FreshnessStatus  RuntimeFreshnessStatus
	FreshnessReason  string
	LatestTelemetryAt *time.Time
	LastReceivedAt    *time.Time
	DataAgeSeconds    *int64
	DataDelaySeconds  *int64
	SourceDeviceID    *uuid.UUID
	SourceDeviceName  string
}

type RuntimeSummaryInput struct {
	Now               time.Time
	LatestTelemetryAt *time.Time
	LastReceivedAt    *time.Time
	RequiresPosition  bool
	HasPosition       bool
	SourceDeviceID    *uuid.UUID
	SourceDeviceName  string
}

func BuildRuntimeSummary(input RuntimeSummaryInput) RuntimeSummary {
	now := input.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	out := RuntimeSummary{
		FreshnessStatus:  RuntimeFreshnessMissing,
		FreshnessReason:  "telemetry_missing",
		LatestTelemetryAt: input.LatestTelemetryAt,
		LastReceivedAt:    input.LastReceivedAt,
		SourceDeviceID:    input.SourceDeviceID,
		SourceDeviceName:  input.SourceDeviceName,
	}
	if input.LatestTelemetryAt == nil {
		return out
	}
	age := int64(now.Sub(*input.LatestTelemetryAt).Seconds())
	if age < 0 {
		age = 0
	}
	out.DataAgeSeconds = &age
	if input.LastReceivedAt != nil {
		delay := int64(input.LastReceivedAt.Sub(*input.LatestTelemetryAt).Seconds())
		if delay < 0 {
			delay = 0
		}
		out.DataDelaySeconds = &delay
	}
	if input.RequiresPosition && !input.HasPosition {
		out.FreshnessStatus = RuntimeFreshnessStale
		out.FreshnessReason = "position_missing"
		return out
	}
	if now.Sub(*input.LatestTelemetryAt) > RuntimeFreshnessThreshold {
		out.FreshnessStatus = RuntimeFreshnessStale
		out.FreshnessReason = "telemetry_stale"
		return out
	}
	out.FreshnessStatus = RuntimeFreshnessFresh
	out.FreshnessReason = "telemetry_recent"
	return out
}
```

- [ ] **Step 4: Run runtime helper tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestBuildRuntimeSummary -count=1
```

Expected: `ok`.

- [ ] **Step 5: Commit Task 1**

Run:

```bash
git add internal/service/repository/runtime.go internal/service/repository/runtime_test.go
git commit -m "feat: add runtime freshness summary contract"
```

---

## Task 2: Asset Detail Runtime And Open Alerts

**Files:**
- Modify: `internal/service/repository/asset.go`
- Modify: `internal/service/repository/asset_test.go`
- Modify: `internal/api/handler/asset.go`
- Modify: `internal/api/handler/asset_test.go`

- [ ] **Step 1: Add failing repository test for asset detail runtime**

Add this test to `internal/service/repository/asset_test.go` near existing asset detail tests:

```go
func TestAssetRepositoryGetDetailIncludesRuntimeAndOpenAlerts(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	alertID := uuid.New()

	seedDeviceScopeTenant(t, db, tenantID, "asset-runtime-"+tenantID.String(), orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &orgID, "asset-runtime-vehicle")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Runtime MDVR")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)

	now := time.Now().UTC()
	_, err := db.ExecContext(ctx, `
		INSERT INTO asset_state_snapshots (
			asset_id, tenant_id, last_telemetry_at, last_position, coord_system,
			speed, heading, online_status, motion_status, current_device_id, updated_at
		)
		VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint(121.4737, 31.2304), 4326), 'wgs84',
			36.5, 88, 'online', 'moving', $4, NOW())
		ON CONFLICT (asset_id) DO UPDATE
		SET last_telemetry_at = EXCLUDED.last_telemetry_at,
		    last_position = EXCLUDED.last_position,
		    current_device_id = EXCLUDED.current_device_id,
		    updated_at = EXCLUDED.updated_at`,
		assetID, tenantID, now.Add(-2*time.Minute), deviceID,
	)
	if err != nil {
		t.Fatalf("seed asset state: %v", err)
	}
	seedAlert(t, db, tenantID, alertID, &assetID, &deviceID, "Runtime Speeding")

	detail, err := NewAssetRepository(db).GetDetail(ctx, tenantID, assetID)
	if err != nil {
		t.Fatalf("GetDetail returned error: %v", err)
	}
	if detail.CurrentState == nil {
		t.Fatalf("expected current state")
	}
	if detail.CurrentState.Runtime.FreshnessStatus != RuntimeFreshnessFresh {
		t.Fatalf("expected fresh current state, got %#v", detail.CurrentState.Runtime)
	}
	if len(detail.BoundDevices) != 1 {
		t.Fatalf("expected one bound device, got %d", len(detail.BoundDevices))
	}
	if len(detail.OpenAlerts) != 1 || detail.OpenAlerts[0].Title != "Runtime Speeding" {
		t.Fatalf("expected runtime open alert, got %#v", detail.OpenAlerts)
	}
}
```

- [ ] **Step 2: Run failing repository test in Docker**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestAssetRepositoryGetDetailIncludesRuntimeAndOpenAlerts -count=1
```

Expected: fail because `AssetDetail.OpenAlerts` or `AssetStateSnapshot.Runtime` is missing.

- [ ] **Step 3: Extend repository asset types**

In `internal/service/repository/asset.go`, update the structs:

```go
type AssetStateSnapshot struct {
	AssetID            uuid.UUID
	TenantID           uuid.UUID
	LastTelemetryAt    *time.Time
	Lat                *float64
	Lng                *float64
	CoordSystem        string
	DisplayLat         *float64
	DisplayLng         *float64
	DisplayCoordSystem string
	Speed              *float64
	Heading            *float64
	Altitude           *float64
	OnlineStatus       string
	MotionStatus       string
	Ignition           *bool
	FuelLevel          *float64
	BatteryLevel       *float64
	Odometer           *float64
	CurrentDeviceID    *uuid.UUID
	Runtime            RuntimeSummary
	UpdatedAt          time.Time
}

type BoundDeviceSummary struct {
	Binding AssetDeviceBinding
	Device  Device
	Runtime RuntimeSummary
}

type AssetDetail struct {
	Asset        VehicleAsset
	CurrentState *AssetStateSnapshot
	BoundDevices []BoundDeviceSummary
	OpenAlerts   []*AlertListItem
}
```

- [ ] **Step 4: Build runtime summary for asset state**

At the end of `getAssetState`, before `return &state, nil`, add:

```go
state.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
	LatestTelemetryAt: state.LastTelemetryAt,
	RequiresPosition:  true,
	HasPosition:       state.Lat != nil && state.Lng != nil,
	SourceDeviceID:    state.CurrentDeviceID,
})
```

- [ ] **Step 5: Load recent open alerts in asset detail**

In `GetDetail`, after bound devices are loaded, add:

```go
openAlerts, err := r.listOpenAlertsForAsset(ctx, tenantID, id, 5)
if err != nil {
	return nil, err
}
detail.OpenAlerts = openAlerts
```

Add this helper to `internal/service/repository/asset.go`:

```go
func (r *pgAssetRepository) listOpenAlertsForAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID, limit int) ([]*AlertListItem, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			alert.id,
			alert.tenant_id,
			alert.asset_id,
			alert.device_id,
			alert.rule_id,
			alert.event_id,
			alert.type,
			alert.severity,
			COALESCE(alert.description, ''),
			alert.triggered_at,
			alert.status,
			alert.fingerprint,
			alert.title,
			alert.acknowledged_at IS NOT NULL,
			alert.acknowledged_by,
			alert.acknowledged_at,
			alert.tenant_id::TEXT,
			alert.created_at,
			alert.updated_at,
			COALESCE(asset.name, ''),
			COALESCE(asset.code, ''),
			COALESCE(device.name, ''),
			COALESCE(rule.name, ''),
			alert.last_seen_at
		FROM alerts alert
		LEFT JOIN assets asset ON asset.id = alert.asset_id AND asset.tenant_id = alert.tenant_id
		LEFT JOIN devices device ON device.id = alert.device_id AND device.tenant_id = alert.tenant_id
		LEFT JOIN alert_rules rule ON rule.id = alert.rule_id AND rule.tenant_id = alert.tenant_id
		WHERE alert.tenant_id = $1
		  AND alert.asset_id = $2
		  AND alert.status <> 'closed'
		ORDER BY alert.last_seen_at DESC, alert.created_at DESC
		LIMIT $3`, tenantID, assetID, limit)
	if err != nil {
		return nil, fmt.Errorf("list asset open alerts: %w", err)
	}
	defer rows.Close()

	items := []*AlertListItem{}
	for rows.Next() {
		item := &AlertListItem{}
		if err := scanAlertListItemRow(rows, item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
```

If `scanAlertListItemRow` is not exported as a helper yet, extract the row scan logic already used by `ListWorkspace` into a package-private function with this signature:

```go
func scanAlertListItemRow(scanner interface{ Scan(dest ...any) error }, item *AlertListItem) error
```

- [ ] **Step 6: Add runtime to bound devices**

In `listBoundDevices`, add a lateral latest telemetry subquery to the SELECT:

```sql
LEFT JOIN LATERAL (
	SELECT observation.ts, observation.received_at
	FROM telemetry_observations observation
	WHERE observation.tenant_id = device.tenant_id
	  AND observation.device_id = device.id
	ORDER BY observation.ts DESC, observation.ingest_seq DESC
	LIMIT 1
) latest_observation ON TRUE
```

Scan `latest_observation.ts` and `latest_observation.received_at` into local `*time.Time` values, then set:

```go
item.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
	LatestTelemetryAt: latestTelemetryAt,
	LastReceivedAt:    lastReceivedAt,
	RequiresPosition:  false,
	HasPosition:       true,
	SourceDeviceID:    &item.Device.ID,
	SourceDeviceName:  item.Device.Name,
})
```

- [ ] **Step 7: Add handler response fields**

In `internal/api/handler/asset.go`, change `assetDetailResponse`, `assetStateResponse`, and `boundDeviceDetailResponse`:

```go
type assetDetailResponse struct {
	Asset        assetSummaryResponse        `json:"asset"`
	CurrentState *assetStateResponse         `json:"current_state"`
	BoundDevices []boundDeviceDetailResponse `json:"bound_devices"`
	OpenAlerts   []alertListItemResponse     `json:"open_alerts"`
}

type assetStateResponse struct {
	AssetID         string                  `json:"asset_id"`
	LastTelemetryAt *time.Time              `json:"last_telemetry_at"`
	Position        *geoPoint               `json:"position"`
	DisplayPosition *geoPoint               `json:"display_position"`
	Speed           *float64                `json:"speed"`
	Heading         *float64                `json:"heading"`
	Altitude        *float64                `json:"altitude"`
	OnlineStatus    string                  `json:"online_status"`
	MotionStatus    string                  `json:"motion_status"`
	Ignition        *bool                   `json:"ignition"`
	FuelLevel       *float64                `json:"fuel_level"`
	BatteryLevel    *float64                `json:"battery_level"`
	Odometer        *float64                `json:"odometer"`
	CurrentDeviceID *string                 `json:"current_device_id"`
	Runtime         runtimeSummaryResponse  `json:"runtime"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

type boundDeviceDetailResponse struct {
	BindingRole string                 `json:"binding_role"`
	Status      string                 `json:"status"`
	Device      deviceResponse         `json:"device"`
	Runtime     runtimeSummaryResponse `json:"runtime"`
}
```

Add:

```go
type runtimeSummaryResponse struct {
	FreshnessStatus  string     `json:"freshness_status"`
	FreshnessReason  string     `json:"freshness_reason"`
	LatestTelemetryAt *time.Time `json:"latest_telemetry_at"`
	LastReceivedAt    *time.Time `json:"last_received_at"`
	DataAgeSeconds    *int64     `json:"data_age_seconds"`
	DataDelaySeconds  *int64     `json:"data_delay_seconds"`
	SourceDeviceID    *string    `json:"source_device_id"`
	SourceDeviceName  string     `json:"source_device_name"`
}

func newRuntimeSummaryResponse(runtime repository.RuntimeSummary) runtimeSummaryResponse {
	var sourceDeviceID *string
	if runtime.SourceDeviceID != nil {
		id := runtime.SourceDeviceID.String()
		sourceDeviceID = &id
	}
	return runtimeSummaryResponse{
		FreshnessStatus:  string(runtime.FreshnessStatus),
		FreshnessReason:  runtime.FreshnessReason,
		LatestTelemetryAt: runtime.LatestTelemetryAt,
		LastReceivedAt:    runtime.LastReceivedAt,
		DataAgeSeconds:    runtime.DataAgeSeconds,
		DataDelaySeconds:  runtime.DataDelaySeconds,
		SourceDeviceID:    sourceDeviceID,
		SourceDeviceName:  runtime.SourceDeviceName,
	}
}
```

Update builders:

```go
func newAssetDetailResponse(detail *repository.AssetDetail) assetDetailResponse {
	return assetDetailResponse{
		Asset:        newAssetSummaryResponse(&detail.Asset),
		CurrentState: newAssetStateResponse(detail.CurrentState),
		BoundDevices: newBoundDeviceDetailResponses(detail.BoundDevices),
		OpenAlerts:   newAlertListItemResponses(detail.OpenAlerts),
	}
}
```

- [ ] **Step 8: Run focused backend tests**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'TestAsset.*Runtime|TestAssetHandlerGetDetail' -count=1
```

Expected: `ok`.

- [ ] **Step 9: Commit Task 2**

Run:

```bash
git add internal/service/repository/asset.go internal/service/repository/asset_test.go internal/api/handler/asset.go internal/api/handler/asset_test.go
git commit -m "feat: expose asset runtime detail"
```

---

## Task 3: Device Detail Runtime Summary

**Files:**
- Modify: `internal/service/repository/device.go`
- Modify: `internal/service/repository/device_test.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/response.go`
- Modify: `internal/api/handler/device_test.go`

- [ ] **Step 1: Add failing repository test**

Add to `internal/service/repository/device_test.go`:

```go
func TestDeviceRepositoryLoadRuntimeFresh(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	deviceID := uuid.New()

	seedDeviceScopeTenant(t, db, tenantID, "device-runtime-"+tenantID.String(), orgID, siblingOrgID)
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Runtime Device")
	now := time.Now().UTC()
	_, err := db.ExecContext(ctx, `
		INSERT INTO telemetry_observations (
			tenant_id, device_id, protocol, observed_device_id, ts, received_at, ingest_seq,
			position, coord_system, lat, lng, altitude, speed, heading, accuracy,
			satellites, ignition, odometer, sensor_payload, quality
		)
		VALUES (
			$1, $2, 'jtt808', $2::TEXT, $3, $4, 0,
			ST_SetSRID(ST_MakePoint(121.4737, 31.2304), 4326), 'wgs84',
			31.2304, 121.4737, 0, 36.5, 88, 5,
			10, true, 1000, '{}'::jsonb, '{}'::jsonb
		)`,
		tenantID, deviceID, now.Add(-2*time.Minute), now.Add(-119*time.Second),
	)
	if err != nil {
		t.Fatalf("seed telemetry observation: %v", err)
	}

	repo := NewDeviceRepository(db)
	device, err := repo.GetByIDScoped(ctx, tenantID, deviceID, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("GetByIDScoped returned error: %v", err)
	}
	if err := repo.LoadRuntime(ctx, tenantID, device); err != nil {
		t.Fatalf("LoadRuntime returned error: %v", err)
	}
	if device.Runtime.FreshnessStatus != RuntimeFreshnessFresh {
		t.Fatalf("expected fresh runtime, got %#v", device.Runtime)
	}
	if device.LatestTelemetry == nil || device.LatestTelemetry.Speed != 36.5 {
		t.Fatalf("expected latest telemetry speed 36.5, got %#v", device.LatestTelemetry)
	}
}
```

- [ ] **Step 2: Run failing repository test in Docker**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestDeviceRepositoryLoadRuntimeFresh -count=1
```

Expected: fail with `repo.LoadRuntime undefined`.

- [ ] **Step 3: Add device runtime fields and interface method**

In `internal/service/repository/device.go`, extend `Device`:

```go
Runtime        RuntimeSummary
LatestTelemetry *TelemetryRecord
```

Add to `DeviceRepository`:

```go
LoadRuntime(ctx context.Context, tenantID uuid.UUID, device *Device) error
```

- [ ] **Step 4: Implement `LoadRuntime`**

Add to `internal/service/repository/device.go`:

```go
func (r *pgDeviceRepository) LoadRuntime(ctx context.Context, tenantID uuid.UUID, device *Device) error {
	if device == nil {
		return errors.New("device is nil")
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT
			observation.ts,
			observation.received_at,
			ST_Y(observation.position),
			ST_X(observation.position),
			COALESCE(observation.speed, 0),
			COALESCE(observation.heading, 0),
			COALESCE(observation.altitude, 0),
			COALESCE(observation.ignition, false),
			COALESCE(observation.odometer, 0),
			observation.fuel_level,
			COALESCE(observation.protocol, ''),
			COALESCE(observation.asset_id, NULL)
		FROM telemetry_observations observation
		WHERE observation.tenant_id = $1
		  AND observation.device_id = $2
		ORDER BY observation.ts DESC, observation.ingest_seq DESC
		LIMIT 1`, tenantID, device.ID)

	var tel TelemetryRecord
	var receivedAt time.Time
	err := row.Scan(
		&tel.Ts,
		&receivedAt,
		&tel.Lat,
		&tel.Lng,
		&tel.Speed,
		&tel.Heading,
		&tel.Altitude,
		&tel.Ignition,
		&tel.Odometer,
		&tel.FuelLevel,
		&tel.RawProtocol,
		&tel.AssetID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			device.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
				SourceDeviceID:   &device.ID,
				SourceDeviceName: device.Name,
			})
			return nil
		}
		return fmt.Errorf("load device runtime: %w", err)
	}
	deviceID := device.ID
	tel.DeviceUUID = &deviceID
	tel.DeviceID = firstNonEmpty(device.IMEI, device.SerialNo, device.ID.String())
	tel.TenantID = tenantID.String()
	device.LatestTelemetry = &tel
	device.Runtime = BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: &tel.Ts,
		LastReceivedAt:    &receivedAt,
		RequiresPosition:  true,
		HasPosition:       true,
		SourceDeviceID:    &device.ID,
		SourceDeviceName:  device.Name,
	})
	return nil
}
```

- [ ] **Step 5: Enrich device detail handler**

In `internal/api/handler/device.go`, after `enrichDeviceResponse` succeeds in `Get`, add:

```go
if err := h.repos.Devices.LoadRuntime(r.Context(), tenantID, dev); err != nil {
	middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load device runtime")
	return
}
```

Do not call `LoadRuntime` from `List`; list rows should remain paged and lightweight.

- [ ] **Step 6: Expose runtime and latest telemetry**

In `internal/api/handler/response.go`, extend `deviceResponse`:

```go
Runtime        runtimeSummaryResponse `json:"runtime"`
LatestTelemetry *telemetryResponse    `json:"latest_telemetry"`
```

In `newDeviceResponse`, set:

```go
Runtime:        newRuntimeSummaryResponse(d.Runtime),
LatestTelemetry: newOptionalTelemetryResponse(d.LatestTelemetry),
```

Add:

```go
func newOptionalTelemetryResponse(record *repository.TelemetryRecord) *telemetryResponse {
	if record == nil {
		return nil
	}
	resp := newTelemetryResponse(record)
	return &resp
}
```

- [ ] **Step 7: Run focused backend tests**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'TestDevice.*Runtime|TestDeviceHandler' -count=1
```

Expected: `ok`.

- [ ] **Step 8: Commit Task 3**

Run:

```bash
git add internal/service/repository/device.go internal/service/repository/device_test.go internal/api/handler/device.go internal/api/handler/response.go internal/api/handler/device_test.go
git commit -m "feat: expose device runtime detail"
```

---

## Task 4: Alert Detail Runtime Context

**Files:**
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/api/handler/response.go`
- Modify: `internal/api/handler/alert_geofence_test.go`
- Modify: `web/src/types/index.ts`
- Modify: `web/src/pages/Alerts.tsx`
- Modify: `web/src/test/pages/Alerts.test.tsx`

- [ ] **Step 1: Add failing handler test for alert runtime context**

In `internal/api/handler/alert_geofence_test.go`, add a test next to existing alert detail tests:

```go
func TestAlertHandlerGetDetailIncludesRuntimeContext(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	now := time.Now().UTC()

	repo := &fakeAlertRepository{
		detail: &repository.AlertDetail{
			Alert: &repository.Alert{
				ID:         alertID,
				TenantUUID: tenantID,
				AssetID:    &assetID,
				DeviceUUID: &deviceID,
				DeviceID:   deviceID.String(),
				Type:       "speeding",
				Severity:   "warning",
				Status:     "active",
				Title:      "Speeding",
				Ts:         now,
				TenantID:   tenantID.String(),
				CreatedAt:  now,
			},
			AssetRuntime: &repository.RuntimeSummary{
				FreshnessStatus: repository.RuntimeFreshnessFresh,
				FreshnessReason: "telemetry_recent",
				SourceDeviceID:  &deviceID,
				SourceDeviceName: "MDVR-001",
			},
			DeviceRuntime: &repository.RuntimeSummary{
				FreshnessStatus: repository.RuntimeFreshnessFresh,
				FreshnessReason: "telemetry_recent",
				SourceDeviceID:  &deviceID,
				SourceDeviceName: "MDVR-001",
			},
		},
	}

	rec := serveAlertRequest(t, repo, tenantID, accountID, http.MethodGet, "/api/alerts/"+alertID.String(), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["asset_runtime"] == nil || data["device_runtime"] == nil {
		t.Fatalf("expected runtime context, got %#v", data)
	}
}
```

- [ ] **Step 2: Run failing handler test**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run TestAlertHandlerGetDetailIncludesRuntimeContext -count=1
```

Expected: fail because alert detail has no runtime context fields.

- [ ] **Step 3: Extend alert detail repository type**

In `internal/service/repository/alert.go`, extend `AlertDetail`:

```go
AssetRuntime  *RuntimeSummary
DeviceRuntime *RuntimeSummary
```

At the end of `GetDetailScoped`, after loading existing contexts, load current state by asset and latest telemetry by device. Use these helper shapes:

```go
func (r *pgAlertRepository) loadAlertAssetRuntime(ctx context.Context, tenantID uuid.UUID, assetID *uuid.UUID) (*RuntimeSummary, error)
func (r *pgAlertRepository) loadAlertDeviceRuntime(ctx context.Context, tenantID uuid.UUID, deviceID *uuid.UUID) (*RuntimeSummary, error)
```

Implement the asset helper with this query shape:

```go
func (r *pgAlertRepository) loadAlertAssetRuntime(ctx context.Context, tenantID uuid.UUID, assetID *uuid.UUID) (*RuntimeSummary, error) {
	if assetID == nil {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT last_telemetry_at, ST_Y(last_position), ST_X(last_position), current_device_id
		FROM asset_state_snapshots
		WHERE tenant_id = $1 AND asset_id = $2`, tenantID, *assetID)
	var latest *time.Time
	var lat *float64
	var lng *float64
	var sourceDeviceID *uuid.UUID
	if err := row.Scan(&latest, &lat, &lng, &sourceDeviceID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert asset runtime: %w", err)
	}
	runtime := BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: latest,
		RequiresPosition:  true,
		HasPosition:       lat != nil && lng != nil,
		SourceDeviceID:    sourceDeviceID,
	})
	return &runtime, nil
}
```

Implement the device helper with this query shape:

```go
func (r *pgAlertRepository) loadAlertDeviceRuntime(ctx context.Context, tenantID uuid.UUID, deviceID *uuid.UUID) (*RuntimeSummary, error) {
	if deviceID == nil {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT observation.ts, observation.received_at, COALESCE(device.name, '')
		FROM telemetry_observations observation
		LEFT JOIN devices device ON device.id = observation.device_id AND device.tenant_id = observation.tenant_id
		WHERE observation.tenant_id = $1 AND observation.device_id = $2
		ORDER BY observation.ts DESC, observation.ingest_seq DESC
		LIMIT 1`, tenantID, *deviceID)
	var latest time.Time
	var received time.Time
	var sourceDeviceName string
	if err := row.Scan(&latest, &received, &sourceDeviceName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			runtime := BuildRuntimeSummary(RuntimeSummaryInput{SourceDeviceID: deviceID})
			return &runtime, nil
		}
		return nil, fmt.Errorf("load alert device runtime: %w", err)
	}
	runtime := BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: &latest,
		LastReceivedAt:    &received,
		RequiresPosition:  true,
		HasPosition:       true,
		SourceDeviceID:    deviceID,
		SourceDeviceName:  sourceDeviceName,
	})
	return &runtime, nil
}
```

- [ ] **Step 4: Serialize alert runtime context**

In `internal/api/handler/response.go`, extend `alertDetailResponse`:

```go
AssetRuntime  *runtimeSummaryResponse `json:"asset_runtime,omitempty"`
DeviceRuntime *runtimeSummaryResponse `json:"device_runtime,omitempty"`
```

Add a pointer helper:

```go
func newRuntimeSummaryResponsePtr(runtime *repository.RuntimeSummary) *runtimeSummaryResponse {
	if runtime == nil {
		return nil
	}
	resp := newRuntimeSummaryResponse(*runtime)
	return &resp
}
```

In `newAlertDetailResponse`, set:

```go
AssetRuntime:  newRuntimeSummaryResponsePtr(detail.AssetRuntime),
DeviceRuntime: newRuntimeSummaryResponsePtr(detail.DeviceRuntime),
```

- [ ] **Step 5: Add Web type and drawer rendering**

In `web/src/types/index.ts`, add to `AlertDetail`:

```ts
asset_runtime?: RuntimeSummary | null
device_runtime?: RuntimeSummary | null
```

In `web/src/pages/Alerts.tsx`, inside the alert detail drawer, render a compact runtime context block:

```tsx
{detail?.asset_runtime ? (
  <div className="detail-grid">
    <div><span>{t('runtime.asset_freshness')}</span><strong>{detail.asset_runtime.freshness_status}</strong></div>
    <div><span>{t('runtime.source_device')}</span><strong>{detail.asset_runtime.source_device_name || '-'}</strong></div>
    <div><span>{t('runtime.stale_reason')}</span><strong>{detail.asset_runtime.freshness_reason || '-'}</strong></div>
  </div>
) : null}
```

- [ ] **Step 6: Run focused tests**

Run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'TestAlert.*Detail|TestAlertHandlerGetDetail' -count=1
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx
```

Expected: both commands pass.

- [ ] **Step 7: Commit Task 4**

Run:

```bash
git add internal/service/repository/alert.go internal/api/handler/response.go internal/api/handler/alert_geofence_test.go web/src/types/index.ts web/src/pages/Alerts.tsx web/src/test/pages/Alerts.test.tsx
git commit -m "feat: add alert runtime context"
```

---

## Task 5: Web Runtime Detail Panels And Navigation Closure

**Files:**
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/pages/AssetDetail.tsx`
- Modify: `web/src/pages/DeviceDetail.tsx`
- Modify: `web/src/pages/MapPage.tsx`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/test/pages/AssetDetail.test.tsx`
- Modify: `web/src/test/pages/DeviceDetail.test.tsx`
- Modify: `web/src/test/pages/MapPage.test.tsx`

- [ ] **Step 1: Add runtime TypeScript contracts**

In `web/src/types/index.ts`, add:

```ts
export type RuntimeFreshnessStatus = 'fresh' | 'stale' | 'missing'

export interface RuntimeSummary {
  freshness_status: RuntimeFreshnessStatus
  freshness_reason?: string
  latest_telemetry_at?: string | null
  last_received_at?: string | null
  data_age_seconds?: number | null
  data_delay_seconds?: number | null
  source_device_id?: string | null
  source_device_name?: string
}
```

Extend `AssetState`, `BoundDeviceDetail`, and `Device`:

```ts
runtime?: RuntimeSummary
```

Extend `Device` with:

```ts
latest_telemetry?: TelemetryObservation | null
```

- [ ] **Step 2: Add failing AssetDetail unit assertions**

Update `web/src/test/pages/AssetDetail.test.tsx` fixture:

```ts
current_state: {
  asset_id: 'asset-1',
  online_status: 'online',
  motion_status: 'moving',
  last_telemetry_at: '2026-07-07T08:30:00Z',
  position: { type: 'Point', coordinates: [121.4737, 31.2304], coord_system: 'wgs84' },
  display_position: { type: 'Point', coordinates: [121.478, 31.229], coord_system: 'gcj02' },
  speed: 48.5,
  heading: 180,
  ignition: true,
  fuel_level: 72,
  odometer: 12880,
  runtime: {
    freshness_status: 'fresh',
    freshness_reason: 'telemetry_recent',
    source_device_id: 'device-1',
    source_device_name: 'MDVR-001',
    data_age_seconds: 120,
  },
}
```

Add assertions:

```ts
expect(screen.getByText('asset_detail.runtime_freshness')).toBeInTheDocument()
expect(screen.getByText('fresh')).toBeInTheDocument()
expect(screen.getByText('MDVR-001')).toBeInTheDocument()
expect(screen.getByRole('link', { name: 'asset_detail.view_map' })).toHaveAttribute('href', '/?asset_id=asset-1')
expect(screen.getByRole('link', { name: 'asset_detail.view_alerts' })).toHaveAttribute('href', '/alerts?asset_id=asset-1')
```

- [ ] **Step 3: Update AssetDetail UI**

In `web/src/pages/AssetDetail.tsx`, add helper:

```tsx
function RuntimeSummaryGrid({ runtime, t }: { runtime?: RuntimeSummary | null; t: (key: string) => string }) {
  if (!runtime) return <p className="empty-block">{t('runtime.no_runtime')}</p>
  return (
    <div className="detail-grid">
      <div><span>{t('asset_detail.runtime_freshness')}</span><strong>{runtime.freshness_status}</strong></div>
      <div><span>{t('runtime.stale_reason')}</span><strong>{runtime.freshness_reason || '-'}</strong></div>
      <div><span>{t('runtime.source_device')}</span><strong>{runtime.source_device_name || runtime.source_device_id || '-'}</strong></div>
      <div><span>{t('runtime.data_age')}</span><strong>{runtime.data_age_seconds ?? '-'}</strong></div>
      <div><span>{t('runtime.data_delay')}</span><strong>{runtime.data_delay_seconds ?? '-'}</strong></div>
    </div>
  )
}
```

Render it under current state:

```tsx
<RuntimeSummaryGrid runtime={detail.current_state?.runtime} t={t} />
```

Add quick links in the page header action area:

```tsx
<div className="button-row">
  <Link className="btn-secondary" to={`/?asset_id=${asset.id}`}>{t('asset_detail.view_map')}</Link>
  <Link className="btn-secondary" to={`/alerts?asset_id=${asset.id}`}>{t('asset_detail.view_alerts')}</Link>
  <Link className="btn-primary" to={`/tracks?asset_id=${asset.id}`}>{t('asset_detail.view_track')}</Link>
</div>
```

- [ ] **Step 4: Add failing DeviceDetail unit assertions**

Update the `device` fixture in `web/src/test/pages/DeviceDetail.test.tsx`:

```ts
runtime: {
  freshness_status: 'fresh',
  freshness_reason: 'telemetry_recent',
  source_device_id: 'device-1',
  source_device_name: 'MDVR-001',
  data_age_seconds: 90,
},
latest_telemetry: latestTelemetry,
```

Change the mocked location endpoint to prove fallback is not required:

```ts
vi.mocked(getDeviceLocation).mockResolvedValue(null)
```

Add assertions:

```ts
expect(screen.getByText('device_detail.runtime_status')).toBeInTheDocument()
expect(screen.getByText('fresh')).toBeInTheDocument()
expect(screen.getByRole('link', { name: 'device_detail.view_bound_asset' })).toHaveAttribute('href', '/assets/asset-1')
expect(screen.getByRole('link', { name: 'device_detail.view_track' })).toHaveAttribute('href', '/tracks?asset_id=asset-1')
```

- [ ] **Step 5: Update DeviceDetail UI**

In `web/src/pages/DeviceDetail.tsx`, change the load logic:

```tsx
getDevice(id)
  .then(async deviceData => {
    setDevice(deviceData)
    if (deviceData.latest_telemetry) {
      setLatest(deviceData.latest_telemetry)
      return
    }
    const latestData = await getDeviceLocation(id).catch(() => null)
    setLatest(latestData)
  })
  .catch(() => setError(true))
  .finally(() => setLoading(false))
```

Add a runtime section:

```tsx
<section className="detail-section">
  <h3>{t('device_detail.runtime_status')}</h3>
  <RuntimeSummaryGrid runtime={device.runtime} t={t} />
</section>
```

Add bound asset quick links:

```tsx
{device.bound_asset ? (
  <div className="button-row">
    <Link className="btn-secondary" to={`/assets/${device.bound_asset.id}`}>{t('device_detail.view_bound_asset')}</Link>
    <Link className="btn-secondary" to={`/?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_map')}</Link>
    <Link className="btn-primary" to={`/tracks?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_track')}</Link>
  </div>
) : null}
```

- [ ] **Step 6: Improve map popup and focus query**

In `web/src/pages/MapPage.tsx`, read focus asset:

```tsx
const focusAssetID = new URLSearchParams(window.location.search).get('asset_id')
```

When creating popup HTML, use asset link if available:

```tsx
const assetLink = pos.asset_id ? `<a href="/assets/${pos.asset_id}">${t('map.asset_detail')}</a>` : ''
const trackLink = pos.asset_id ? `<a href="/tracks?asset_id=${pos.asset_id}">${t('map.track_history')}</a>` : ''
popupRef.current = new maplibregl.Popup({ offset: 25 })
  .setLngLat([longitude, latitude])
  .setHTML(`<strong>${markerKey}</strong><br/>${t('map.speed')}: ${pos.speed.toFixed(1)} km/h<br/>${t('map.status')}: ${pos.status}<br/>${assetLink} ${trackLink}`)
  .addTo(map)
```

When fitting bounds, prefer the focused asset if present:

```tsx
const fitPositions = focusAssetID ? positions.filter(pos => pos.asset_id === focusAssetID) : positions
```

- [ ] **Step 7: Add i18n keys**

In `web/src/i18n/index.ts`, add English keys:

```ts
runtime: {
  no_runtime: 'No runtime data',
  stale_reason: 'Reason',
  source_device: 'Source Device',
  data_age: 'Data Age (s)',
  data_delay: 'Data Delay (s)',
  asset_freshness: 'Asset Freshness',
},
asset_detail: {
  runtime_freshness: 'Freshness',
  view_map: 'Map',
  view_alerts: 'Alerts',
}
```

Add Chinese keys:

```ts
runtime: {
  no_runtime: '暂无运行态数据',
  stale_reason: '原因',
  source_device: '来源设备',
  data_age: '数据年龄(秒)',
  data_delay: '上报延迟(秒)',
  asset_freshness: '资产新鲜度',
},
asset_detail: {
  runtime_freshness: '数据新鲜度',
  view_map: '地图',
  view_alerts: '告警',
}
```

Add device and map keys:

```ts
device_detail: {
  runtime_status: 'Runtime Status',
  view_bound_asset: 'Asset',
  view_map: 'Map',
  view_track: 'Track',
},
map: {
  asset_detail: 'Asset Detail',
  track_history: 'Track',
  speed: 'Speed',
  status: 'Status',
}
```

Use equivalent Chinese labels under `zh`.

- [ ] **Step 8: Run Web focused tests**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts src/test/version.test.ts
```

Expected: all selected tests pass.

- [ ] **Step 9: Commit Task 5**

Run:

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/pages/AssetDetail.tsx web/src/pages/DeviceDetail.tsx web/src/pages/MapPage.tsx web/src/pages/Alerts.tsx web/src/i18n/index.ts web/src/test/pages/AssetDetail.test.tsx web/src/test/pages/DeviceDetail.test.tsx web/src/test/pages/MapPage.test.tsx web/src/test/pages/Alerts.test.tsx
git commit -m "feat: close runtime navigation loop in web"
```

---

## Task 6: v1.7 E2E, Docs, Version, And Docker Acceptance

**Files:**
- Add: `web/e2e/15-single-device-runtime.spec.ts`
- Modify: `docs/api-contract-v1.md`
- Modify: `docs/testing.md`
- Add: `docs/product-runtime-v1.7-status.md`
- Modify: `VERSION`

- [ ] **Step 1: Add E2E runtime closure spec**

Create `web/e2e/15-single-device-runtime.spec.ts`:

```ts
import { test, expect } from '@playwright/test'
import { apiGet, listItems } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Single-device asset runtime closure', () => {
  test('asset detail exposes runtime, device, map, track, and alert paths', async ({ page }) => {
    const assetsResponse = await apiGet(page, '/api/assets?keyword=A1002&page=1&page_size=10')
    expect(assetsResponse.ok()).toBeTruthy()
    const assetsBody = await assetsResponse.json()
    const assets = listItems(assetsBody.data)
    const asset = assets.find((item: any) => `${item.code} ${item.name} ${item.plate_no}`.includes('A1002')) ?? assets[0]
    expect(asset).toBeTruthy()

    await page.goto(`/assets/${asset.id}`)
    await expect(page.locator('.detail-page')).toBeVisible()
    await expect(page.locator('text=/数据新鲜度|Freshness/')).toBeVisible()
    await expect(page.locator('text=/绑定设备|Bound Devices/')).toBeVisible()

    const deviceLink = page.locator('a[href^="/devices/"]').first()
    await expect(deviceLink).toBeVisible()
    await deviceLink.click()
    await expect(page).toHaveURL(/\/devices\/[0-9a-f-]+/)
    await expect(page.locator('text=/运行状态|Runtime Status/')).toBeVisible()
    await expect(page.locator('text=/最新遥测|Latest Telemetry/')).toBeVisible()

    await page.goto(`/?asset_id=${asset.id}`)
    await expect(page.locator('.map-container')).toBeVisible()

    await page.goto(`/tracks?asset_id=${asset.id}`)
    await expect(page.locator('text=/轨迹|Track/')).toBeVisible()
  })

  test('alert detail contains asset and device runtime context when alert exists', async ({ page }) => {
    const alertsResponse = await apiGet(page, '/api/alerts?page=1&page_size=10')
    expect(alertsResponse.ok()).toBeTruthy()
    const alertsBody = await alertsResponse.json()
    const alerts = listItems(alertsBody.data)
    test.skip(alerts.length === 0, 'demo has no alerts to inspect')

    await page.goto(`/alerts?alert_id=${alerts[0].id}`)
    await expect(page.locator('text=/资产新鲜度|Asset Freshness/')).toBeVisible()
    await expect(page.locator('text=/来源设备|Source Device/')).toBeVisible()
  })
})
```

- [ ] **Step 2: Update `VERSION`**

Set `VERSION` to:

```text
v1.7
```

- [ ] **Step 3: Update API contract**

In `docs/api-contract-v1.md`, update asset detail, device detail, and alert detail examples with:

```json
"runtime": {
  "freshness_status": "fresh",
  "freshness_reason": "telemetry_recent",
  "latest_telemetry_at": "2026-07-13T08:30:00Z",
  "last_received_at": "2026-07-13T08:30:03Z",
  "data_age_seconds": 120,
  "data_delay_seconds": 3,
  "source_device_id": "device-uuid",
  "source_device_name": "MDVR-001"
}
```

Also document:

- `fresh`: latest telemetry at or below 15 minutes old.
- `stale`: latest telemetry older than 15 minutes or required position missing.
- `missing`: no latest telemetry exists.

- [ ] **Step 4: Add status document**

Create `docs/product-runtime-v1.7-status.md`:

```markdown
# Product Runtime v1.7 Status

Date: 2026-07-13

## Scope

- Single-device asset runtime closure.
- Asset detail runtime freshness and bound device runtime.
- Device detail runtime and embedded latest telemetry.
- Alert detail runtime context.
- Map, track, asset, device, and alert navigation closure.

## Automated Verification

| Area | Command | Result |
| --- | --- | --- |
| Runtime repository tests | `docker run --rm ... go test ./internal/service/repository -run 'TestBuildRuntimeSummary|TestAsset.*Runtime|TestDevice.*Runtime|TestAlert.*Detail' -count=1` | Pending |
| Handler tests | `docker run --rm ... go test ./internal/api/handler -run 'TestAssetHandler|TestDeviceHandler|TestAlertHandler' -count=1` | Pending |
| Web unit tests | `cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts src/test/version.test.ts` | Pending |
| Web build | `cd web && npm run build` | Pending |
| E2E | `cd web && npm run test:e2e -- 06-asset-device-detail.spec.ts 14-alert-workflow.spec.ts 15-single-device-runtime.spec.ts` | Pending |

## Docker Acceptance

- Docker compose rebuild: Pending
- Developer self-acceptance: Pending
- Product owner manual acceptance: Pending

## Manual Acceptance Notes

- Web version shows `v1.7`.
- `沪A1002` asset detail shows runtime freshness and one primary bound device.
- Device detail shows bound asset and latest telemetry without a separate visible error.
- Map accepts `?asset_id=` and can navigate back to asset and track.
- Alert detail shows source asset/device runtime context when an alert exists.
```

- [ ] **Step 5: Update testing docs**

In `docs/testing.md`, add a v1.7 focused verification section:

````markdown
### Product Runtime v1.7 Focused Verification

Backend tests must run in Docker because local Go is not required by the project workflow:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'TestBuildRuntimeSummary|TestAsset.*Runtime|TestDevice.*Runtime|TestAlert.*Detail|TestAssetHandler|TestDeviceHandler|TestAlertHandler' -count=1
cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts src/test/version.test.ts
cd web && npm run build
cd web && npm run test:e2e -- 06-asset-device-detail.spec.ts 14-alert-workflow.spec.ts 15-single-device-runtime.spec.ts
```
````

- [ ] **Step 6: Run final automated verification**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'TestBuildRuntimeSummary|TestAsset.*Runtime|TestDevice.*Runtime|TestAlert.*Detail|TestAssetHandler|TestDeviceHandler|TestAlertHandler' -count=1
cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts src/test/version.test.ts
cd web && npm run build
cd web && npm run test:e2e -- 06-asset-device-detail.spec.ts 14-alert-workflow.spec.ts 15-single-device-runtime.spec.ts
git diff --check
```

Expected:

- Docker compose finishes with API/Web/TimescaleDB services healthy enough for browser use.
- Go focused tests pass.
- Web focused unit tests pass.
- Web build passes.
- E2E runtime path passes or records a clear environment failure before manual acceptance.
- `git diff --check` prints no whitespace errors.

- [ ] **Step 7: Developer self-acceptance**

Open the Docker Web app and verify:

- Sidebar version reads `v1.7`.
- Asset `沪A1002` detail shows current state, runtime freshness, one primary bound device, latest open alerts if present, and quick links.
- Device detail shows runtime status, bound asset, latest telemetry, identities, and components.
- Map loads with `?asset_id=<asset-id>` and popup links go to asset and track.
- Alert detail drawer shows runtime context when alert data exists.
- Page controls remain usable on a laptop viewport.

Record the result in `docs/product-runtime-v1.7-status.md`.

- [ ] **Step 8: Commit Task 6**

Run:

```bash
git add web/e2e/15-single-device-runtime.spec.ts docs/api-contract-v1.md docs/testing.md docs/product-runtime-v1.7-status.md VERSION
git commit -m "docs: record product runtime v1.7 verification"
```

---

## Execution Notes

- Do not implement one-asset-many-device source policy in v1.7.
- Do not add Kafka, NATS, Flink, or another broker.
- Do not require local Go; all Go tests run in Docker.
- Keep `/devices/{id}/location` compatible for existing callers.
- Prefer enhancing existing detail pages over adding a new dashboard.
- Keep demo seed changes small; if seed data changes are needed, make `沪A1002` the primary acceptance asset.

## Final Handoff Checklist

- [ ] All six tasks have local commits.
- [ ] `VERSION` is `v1.7`.
- [ ] Docker demo has been rebuilt.
- [ ] Developer self-acceptance is recorded.
- [ ] Product owner manual acceptance is requested before remote push.
- [ ] Work remains local until the user explicitly asks to push.
