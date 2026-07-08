# OpenFMS Product Runtime v1.2 Plan

**Date:** 2026-07-08
**Branch:** `codex/product-runtime-v1.2-planning`
**Status:** Planning draft for review.

## 1. Purpose

Product Runtime v1 and v1.1 moved OpenFMS from a Docker demo into a target-model workbench with scoped backend APIs and Web states. Product Runtime v1.2 should harden the highest-value operator workflows that remain rough:

1. Unknown device governance from observation to claimed managed device.
2. Alert rule configuration from JSON editing to a lightweight alert policy builder.
3. Map and coordinate strategy for provider selection and China coordinate correction.

v1.2 is still an MVP/demo-friendly phase. It should improve real operational usability without trying to finish every enterprise platform capability at once.

## 2. Current Baseline

Already available:

- Target data model runtime around tenants, organizations, assets, devices, device identities, telemetry, alerts, geofences, alert rules, and unknown devices.
- `/organization-scope` as the shared tenant/organization visibility boundary.
- Scope enforcement across assets, devices, telemetry, alerts, geofences, alert rules, unknown devices, and Web page states.
- Web pages for vehicles/assets, devices, map, alerts, geofences, unknown devices, track history, alert rules, users, and detail pages.
- Demo seed v2 with scoped users:
  - `admin` / `admin123`
  - `east_ops` / `admin123`
  - `west_ops` / `admin123`
  - `noscope` / `admin123`
- Verification baseline:
  - Go `go test ./...`
  - Web unit tests
  - Web production build
  - Playwright E2E suite with 39 tests

Known gaps carried into v1.2:

- Unknown device claiming exists, but the Web flow requires manual `device_id` and `identity_id`.
- Alert rule editing exists, but operators edit raw JSON conditions.
- Map uses a hardcoded OpenStreetMap raster style and does not expose provider or coordinate-system strategy.
- Geofences and alert rules are tenant-level in v1.1; organization-owned configuration is intentionally deferred unless required by a specific v1.2 task.

## 3. v1.2 Product Principles

- Keep the scope model conservative: tenant users configure tenant-wide governance/rules; organization users consume scoped operational views.
- Prefer guided workflows over raw IDs or raw JSON.
- Keep API contracts explicit, envelope-based, and target-model aligned.
- Preserve demo reliability: each task must keep Docker demo and E2E runnable.
- Add abstractions only where they remove real product friction in v1.2.
- Do not redesign the whole UI; improve high-friction workflows within the existing workbench style.

## 4. Recommended v1.2 Workstreams

### 4.1 Unknown Device Governance Closed Loop

Goal: let a tenant operator turn an unknown reporting identity into a managed device and optionally bind it to an asset without leaving the workflow.

Current pain:

- Unknown list shows useful protocol/identity/seen data.
- Ignore and block are usable.
- Claim requires the user to already know internal `device_id` and `identity_id`, which is not realistic for operations users.

Target v1.2 behavior:

- Unknown device detail or claim drawer shows:
  - protocol
  - identity type
  - raw value
  - normalized value
  - first/last seen
  - seen count
  - recent observation samples
  - suggested vendor/model/protocol hints when available
- Claim supports two paths:
  - **Create new managed device from unknown identity.**
  - **Attach unknown identity to an existing device.**
- Optional asset binding can happen in the same flow or as a second step:
  - bind to an existing asset
  - leave unbound for device staging
- Claim writes audit-worthy state:
  - unknown status becomes `claimed`
  - claimed device and identity are recorded
  - actor and timestamp are recorded
  - resulting device is visible in normal Devices workflow

Suggested API direction:

| Method | Path | Purpose |
|---|---|---|
| GET | `/unknown-devices/{id}` | Load detail plus recent observations and claim candidates. |
| POST | `/unknown-devices/{id}/claim-new-device` | Create device, create identity, mark unknown as claimed. |
| POST | `/unknown-devices/{id}/claim-existing-device` | Create or link identity to an existing device, mark unknown as claimed. |
| POST | `/unknown-devices/{id}/bind-asset` | Optionally bind the claimed device to an asset. |

The exact endpoint shape can be refined during implementation, but v1.2 should avoid raw internal IDs as the only user-facing claim input.

Acceptance criteria:

- Tenant admin can claim an unknown identity into a new device from the Web UI.
- Tenant admin can claim an unknown identity into an existing device from the Web UI.
- Claimed unknown row updates status and claim metadata.
- Created or updated device appears in Devices and Device Detail.
- Organization-scoped users still cannot manage unknown devices.
- E2E covers the guided claim path.

### 4.2 Alert Policy Builder

Goal: replace raw JSON condition editing with a lightweight policy builder that lets business users define trigger conditions, notification actions, and basic deduplication/suppression while preserving the existing JSON-backed storage model internally.

Current pain:

- Alert Rules page works for technical users.
- Operators must know the exact JSON condition shape.
- Validation errors are limited to invalid JSON or missing top-level fields.
- Notification behavior is not visible in the rule form, so users cannot tell whether a rule should create only an in-app alert or also notify people through other channels.

Target v1.2 behavior:

- The builder presents each rule as a policy with four sections:
  - Basic information: name, type, severity, enabled state.
  - Trigger condition: typed fields for the selected rule type.
  - Notification actions: Web sound reminder, email notification, SMS notification.
  - Deduplication/suppression: dedup window in seconds or minutes.
- Rule modal uses a rule type selector:
  - overspeed
  - offline
  - geofence_enter
  - geofence_exit
- Each type exposes typed fields:
  - overspeed: threshold speed, duration seconds, optional asset/organization scope summary
  - offline: offline duration seconds
  - geofence: geofence selector, enter/exit mode
- Severity, enabled state, dedup window, and name remain common fields.
- Notification action configuration is stored in `alert_rules.metadata` for v1.2:

```json
{
  "notifications": {
    "web_sound": true,
    "email": true,
    "sms": false
  }
}
```

- Advanced JSON view can remain as a collapsed debug/advanced section for P0 compatibility.
- API still stores `condition JSONB`; Web builder maps typed form state to condition JSON.
- A future notification center can split these settings into `notification_policies`, `notification_channels`, and delivery logs without blocking v1.2.

Suggested condition shapes:

```json
{
  "metric": "speed",
  "operator": ">",
  "threshold": 80,
  "duration_seconds": 30
}
```

```json
{
  "metric": "last_seen_gap",
  "operator": ">",
  "threshold_seconds": 600
}
```

```json
{
  "geofence_id": "uuid",
  "transition": "enter"
}
```

Acceptance criteria:

- Tenant admin can create and edit overspeed rules without editing JSON.
- Tenant admin can create and edit offline rules without editing JSON.
- Tenant admin can create and edit geofence enter/exit rules with a geofence selector.
- Tenant admin can set Web sound, email, and SMS notification flags for a rule.
- Tenant admin can set a deduplication window for a rule.
- Saved rules preserve notification action settings in metadata.
- Existing JSON-backed rules still render in a readable form or fall back to advanced mode.
- Invalid typed inputs show field-level validation before API submission.
- E2E covers at least one create/update flow through the builder.

### 4.3 Map Provider And Coordinate Strategy

Goal: make coordinate handling explicit and prepare the platform for China map usage without breaking the current OSM demo.

Current pain:

- API already has `position`, `display_position`, `coord_system`, and `display_coord_system` concepts.
- Database schema uses PostGIS points and preserves coordinate-system fields.
- Web map currently hardcodes OSM tiles and directly plots received longitude/latitude.

Target v1.2 behavior:

- Define a small map runtime configuration model:
  - provider code
  - tile/style URL
  - display coordinate system
  - attribution
  - whether correction is required
- Web map reads a frontend-safe config rather than hardcoding OSM.
- Position display helper chooses:
  - `display_position` when compatible with configured provider
  - `position` when no display position exists
  - correction hook when local conversion is configured
- Track History and Asset Detail show both raw and display coordinate context where helpful.
- China provider support is designed with GCJ-02/BD-09 expectations, but v1.2 does not need to ship paid provider credentials.

Suggested provider stages:

| Stage | Provider | Coordinate display |
|---|---|---|
| Default demo | OpenStreetMap / MapLibre raster | WGS84 |
| China-ready config | AMap/Tencent provider config shape without credentials | GCJ-02 display position |
| Future optional | Baidu config | BD-09 display position |

Acceptance criteria:

- OSM demo still works without credentials.
- Map provider config is documented and isolated from page logic.
- Web marker rendering uses a single coordinate selection helper.
- Track and state APIs continue to expose `position` and optional `display_position`.
- Tests cover coordinate selection behavior.

## 5. Recommended Task Order

### Task 1: v1.2 Spec And API Contract Update

Deliverables:

- Add `docs/superpowers/specs/YYYY-MM-DD-product-runtime-v1.2-design.md`.
- Update `docs/api-contract-v1.md` with v1.2 target endpoint shapes for unknown claim, rule builder payload expectations, and map config contract.
- Update `docs/product-workspace-ux-baseline-v1.md` with v1.2 workflow changes.

Commit:

```bash
git add docs/superpowers/specs docs/api-contract-v1.md docs/product-workspace-ux-baseline-v1.md
git commit -m "docs: define product runtime v1.2 design"
```

### Task 2: Unknown Device Claim Workflow

Deliverables:

- Backend claim endpoints or refined claim request contract.
- Repository methods for claim-new-device and claim-existing-device.
- Web claim drawer/wizard on Unknown Devices page.
- Demo seed data suitable for repeatable claim E2E.
- Unit and E2E tests.

Commit:

```bash
git commit -m "feat: add guided unknown device claiming"
```

### Task 3: Alert Policy Builder

Deliverables:

- Shared Web condition builder types/helpers.
- Typed form controls for overspeed, offline, and geofence rules.
- Notification action controls for Web sound, email, and SMS flags.
- Deduplication window controls mapped to `dedup_window_seconds`.
- Metadata mapping for v1.2 notification action settings.
- Validation messages and advanced JSON fallback.
- Unit tests for condition mapping and page interactions.
- E2E create/update flow.

Commit:

```bash
git commit -m "feat: add alert rule builder"
```

### Task 4: Map Provider And Coordinate Runtime

Deliverables:

- Map provider config model for Web runtime.
- Coordinate selection helper.
- MapPage, AssetDetail, and TrackHistory aligned to display/raw coordinate semantics.
- Unit tests for coordinate selection.
- E2E smoke that map still renders with demo config.

Commit:

```bash
git commit -m "feat: add map provider coordinate strategy"
```

### Task 5: v1.2 Verification And Status

Deliverables:

- Docker demo rebuild.
- Full verification matrix.
- `docs/product-runtime-v1.2-status.md`.
- Updates to `docs/testing.md` and `docs/dev-environment.md` if new demo users, commands, or E2E flows are added.

Commit:

```bash
git commit -m "docs: record product runtime v1.2 status"
```

## 6. Verification Matrix

Each implementation task should run the smallest useful focused tests before commit. Before merging v1.2:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...
cd web
npm run test:unit
npm run build
npm run test:e2e
git diff --check
git status --short --branch
```

Expected final state:

- Go tests pass.
- Web unit tests pass.
- Web production build passes.
- Playwright E2E includes new v1.2 workflow coverage.
- Docker demo remains runnable from a fresh checkout.

## 7. Non-Goals For v1.2

- Full multimedia live video UX.
- Full organization-owned geofence and organization-scoped alert-rule administration, unless one is required to complete the rule builder ergonomically.
- Route planning and dispatch optimization.
- Driver behavior scoring.
- Fuel/energy analytics and fuel anomaly rule authoring.
- Full multi-tenant SaaS administration UI.
- Paid map provider credential management.
- Replacing the current workbench layout or design system.

## 8. Risks And Decisions To Confirm

| Topic | Recommended decision | Reason |
|---|---|---|
| Unknown claim creates device automatically? | Yes, for tenant admins. | Removes raw internal ID friction and closes the governance loop. |
| Claim flow binds asset immediately? | Optional. | Some devices should stay staged/unbound until installation is confirmed. |
| Alert rule scopes in v1.2? | Keep tenant-level unless explicitly needed. | v1.1 intentionally deferred organization-scoped rules; builder UX can improve first. |
| Notification settings storage? | Store Web sound, email, and SMS flags in `alert_rules.metadata` for v1.2. | Avoids prematurely building a full notification center while preserving product intent. |
| Advanced JSON editor? | Keep as fallback. | Preserves compatibility with existing condition shapes. |
| China coordinate correction? | Define config and helper now; provider credentials are out of scope for v1.2. | Makes architecture explicit without blocking on commercial map setup. |

## 9. Suggested Next Step

Create a detailed implementation plan for Task 1 first. Task 1 should produce the formal v1.2 design/spec and API/UX documentation updates. After that is reviewed, execute Tasks 2-5 one at a time with local commits after each task.
