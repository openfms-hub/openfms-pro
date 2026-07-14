# OpenFMS Product Runtime v1.3 Plan

**Date:** 2026-07-09  
**Branch:** `codex/product-runtime-v1.3` recommended for implementation  
**Status:** Planning draft for review.

## 1. Purpose

Product Runtime v1.2 closed three high-friction operator workflows: guided unknown-device claiming, Alert Policy Builder, and map runtime settings. Product Runtime v1.3 should build on that foundation and make OpenFMS feel more like a real daily operations tool:

1. Track playback MVP on top of existing track history query results.
2. Map provider management foundation, including provider configuration screens and safer runtime selection.
3. Notification runtime MVP for alert policy notification intent.

v1.3 must keep the new architecture principle intact: **self-hosted first, simple by default, scalable by extension**. It should not introduce Kafka, NATS, Pulsar, external email/SMS gateways, complex stream processors, or a large UI redesign.

## 2. Current Baseline

Already available:

- Target data model runtime around tenants, organizations, assets, devices, device identities, telemetry, alerts, geofences, alert rules, map settings, and unknown devices.
- `/organization-scope` as the shared tenant/organization visibility boundary.
- Web pages for real-time map, assets/vehicles, asset detail, devices, device detail, unknown devices, track history, alerts, alert rules, geofences, users, and map settings runtime.
- Track history query by asset with raw/display coordinate selection.
- `/api/map-settings` returning frontend-safe provider and coordinate runtime.
- Alert Policy Builder storing notification intent in `alert_rules.metadata.notifications`.
- Web application version label in the sidebar for demo/test verification.
- Demo seed v2 with scoped users and repeatable track points for `沪A1002`.

Known gaps carried into v1.3:

- Track History lists points but does not support playback controls, animated marker movement, progress timeline, or event markers.
- Map provider settings are readable at runtime, but tenant admins do not yet have a practical management UI for provider/layer/default selection.
- Alert rules can store notification intent, but there is no notification runtime that turns alert state changes into in-app notification records or sound reminders.
- Map and track pages share coordinate helper behavior, but provider switching is still mostly backend/config driven.
- E2E coverage verifies track query, map render, and alert rule creation, but not playback or notification behavior.

## 3. v1.3 Product Principles

- Keep v1.3 centered on asset/vehicle operations.
- Track playback is the main user-facing feature.
- Map provider management and notification runtime should be foundation-level, not full enterprise suites.
- Preserve organization scope and tenant boundaries.
- Keep alert policies tenant-level unless a specific task requires organization ownership.
- Use existing PostgreSQL/TimescaleDB/PostGIS and Redis. Do not add heavy infrastructure.
- Improve the existing workbench. Do not do a navigation or visual redesign.
- Prefer explicit runtime configuration over hidden assumptions, especially for map provider and coordinate display behavior.

## 4. Recommended v1.3 Workstreams

### 4.1 Track Playback MVP

Goal: turn the existing Track History page from a table-only query into a usable track playback workspace for operators.

Current pain:

- Operators can query historical track points for an asset.
- The Web page shows a point table but does not replay movement on a map.
- There is no playback timeline, current point card, start/end marker, speed control, or simple event/alert context.

Target v1.3 behavior:

- Track History becomes a track map workspace:
  - asset selector
  - time range picker
  - query action
  - map with track line
  - start and end markers
  - movable playback marker
  - playback controls: play, pause, reset
  - speed selector: `1x`, `2x`, `4x`, `8x`
  - timeline slider
  - current point summary: time, speed, heading, coordinate system, source device
  - point table remains available below or beside the map
- Playback uses already returned track points from `GET /api/assets/{id}/track`.
- Coordinate display uses the existing `selectDisplayPoint` helper and `/api/map-settings`.
- Empty, loading, no-scope, and no-track states remain clear.
- The first implementation can use line + marker rendering; it does not need trip segmentation, stop detection, export, video linkage, or speed charts.

Suggested API direction:

The existing endpoint can remain sufficient for v1.3:

| Method | Path | Purpose |
|---|---|---|
| GET | `/assets/{id}/track?from=&to=` | Returns ordered track points for drawing and playback. |

If needed, the response can be extended without breaking compatibility:

```json
{
  "ts": "2026-07-05T10:30:00+08:00",
  "device_id": "device-uuid-or-legacy-id",
  "position": {
    "type": "Point",
    "coordinates": [121.4737, 31.2304],
    "coord_system": "wgs84"
  },
  "display_position": {
    "type": "Point",
    "coordinates": [121.4782, 31.2289],
    "coord_system": "gcj02"
  },
  "speed": 48.5,
  "heading": 180,
  "quality": {}
}
```

Acceptance criteria:

- User can query `沪A1002` and see its historical track line on a map.
- User can play, pause, reset, and change playback speed.
- Timeline slider moves the playback marker and current point summary.
- Map uses display coordinates when compatible with the active map settings.
- No-scope user still sees no business data.
- E2E covers one successful playback query and basic play/pause interaction.

### 4.2 Map Provider Management Foundation

Goal: make provider configuration visible and manageable enough for self-hosted deployments, while keeping the default OSM demo simple.

Current pain:

- `/api/map-settings` exists and map pages consume it.
- Providers/layers/settings exist in the database model.
- Operators cannot easily see or change the active provider from Web.
- China map support needs clear provider and coordinate semantics, but v1.3 should not require paid credentials.

Target v1.3 behavior:

- Add a tenant admin map settings page under System Management or Geospatial settings.
- Show current runtime provider:
  - provider code
  - display coordinate system
  - tile/style URL availability
  - attribution
  - whether coordinate correction is required
- Allow selecting active provider from existing configured providers.
- Allow editing safe provider settings for self-hosted use:
  - name
  - provider code
  - tile URL template or style URL
  - attribution
  - display coordinate system
  - enabled/default state
- Keep OSM/WGS84 as the default no-credential provider.
- Define AMap/Tencent/Baidu provider shapes as configuration-ready entries, but do not require real credentials or SDK integration in v1.3.
- Show a clear warning when a provider requires corrected display coordinates but assets only have raw WGS84.

Suggested API direction:

Reuse and expand existing map settings area:

| Method | Path | Purpose |
|---|---|---|
| GET | `/map-settings` | Current tenant runtime map settings. |
| GET | `/map-providers` | List configured providers. |
| POST | `/map-providers` | Create provider config. |
| PUT | `/map-providers/{id}` | Update provider config. |
| POST | `/map-providers/{id}/set-default` | Set tenant default provider. |

If implementation cost is high, v1.3 may start with `GET /map-providers` and `PUT /map-settings` only, as long as the UI can show and change the active provider.

Acceptance criteria:

- Tenant admin can view the active map provider and coordinate display system.
- Tenant admin can switch between configured providers without code changes.
- OSM/WGS84 remains the default and works without credentials.
- A disabled or credential-less China provider does not break the demo map.
- Realtime map and track playback read the same `/map-settings` runtime.
- Unit tests cover provider form validation and coordinate warning behavior.

### 4.3 Notification Runtime MVP

Goal: make Alert Policy Builder notification intent visible in runtime behavior without building a full external notification platform.

Current pain:

- v1.2 stores notification intent:

```json
{
  "notifications": {
    "web_sound": true,
    "email": true,
    "sms": false
  }
}
```

- Alert rules can express whether Web sound, email, or SMS should happen.
- No runtime service records notification candidates, shows notification history, or produces Web sound reminders.

Target v1.3 behavior:

- Add lightweight notification runtime around alert lifecycle events.
- Start with in-app notification records and Web sound reminder intent.
- Email and SMS remain stored as intent and can produce queued candidate records, but v1.3 does not need real SMTP/SMS delivery.
- Add a Notification Center entry in Web:
  - unread count
  - recent alert notifications
  - mark as read
  - link to alert detail
- When an alert is triggered or repeated and the rule has `metadata.notifications.web_sound = true`, Web can play a short sound or show a sound-enabled notification indicator.
- Notification runtime should be database-backed and simple; no Kafka/NATS/Pulsar, no external delivery queue.

Suggested data direction:

Prefer a lightweight table only if existing schema lacks a suitable place:

```text
notification_records
  id
  tenant_id
  account_id nullable
  alert_id nullable
  rule_id nullable
  channel web | email | sms
  status pending | delivered | read | skipped | failed
  title
  body
  payload jsonb
  created_at
  delivered_at nullable
  read_at nullable
```

For v1.3, records may be tenant-level and visible to users who have `alert:read` in the relevant organization scope. Per-user subscription preferences can be deferred.

Suggested API direction:

| Method | Path | Purpose |
|---|---|---|
| GET | `/notifications` | List current user's visible notification records. |
| GET | `/notifications/unread-count` | Unread count for top bar. |
| PATCH | `/notifications/{id}/read` | Mark one notification as read. |
| PATCH | `/notifications/read-all` | Mark visible notifications as read. |

Acceptance criteria:

- Alert rule notification flags continue to save in `alert_rules.metadata`.
- Triggered demo alerts create in-app notification records for Web-visible users or tenant context.
- Web shows unread notification count.
- User can open notification list and jump to related alert.
- User can mark notifications as read.
- Web sound reminder is controlled by the rule metadata flag and can be disabled.
- Email/SMS are visible as configured intent but not delivered externally in v1.3.

### 4.4 Web Runtime Version And Demo Verification Polish

Goal: keep manual testing clear and improve demo verification confidence.

Current pain:

- Version labeling exists in the sidebar, but v1.3 should keep it current.
- Demo verification depends on knowing which runtime is loaded in Docker.

Target v1.3 behavior:

- Sidebar displays `开源商用车队管理系统 v1.3` or equivalent product runtime label.
- Optionally expose a lightweight `/health` or `/version` response with backend build/runtime version if already easy.
- E2E or smoke check can assert the Web label to avoid browser cache confusion.

Acceptance criteria:

- Web sidebar shows v1.3.
- Docker demo rebuild displays v1.3 after refresh.
- E2E or smoke test covers the label if practical.

## 5. Recommended Task Order

### Task 1: v1.3 Design And Contract Calibration

Deliverables:

- Update `docs/api-contract-v1.md` with track playback expectations, map provider management endpoints, and notification runtime MVP contract.
- Update `docs/product-workspace-ux-baseline-v1.md` with playback workspace, map provider management, and notification center workflow notes.
- Document the lightweight `notification_records` table in `docs/data-model-schema-v1.md` as a Product Runtime v1.3 schema addendum before coding.

Commit:

```bash
git add docs/api-contract-v1.md docs/product-workspace-ux-baseline-v1.md docs/data-model-schema-v1.md docs/product-runtime-v1.3-plan.md
git commit -m "docs: calibrate product runtime v1.3 contracts"
```

### Task 2: Track Playback MVP

Deliverables:

- Track playback state helper for play/pause/reset/speed/slider.
- Track map rendering in `TrackHistory`.
- Start/end markers, route line, moving marker, current point summary.
- Unit tests for playback state helper.
- Page tests for query and playback controls.
- E2E test for `沪A1002` track playback.

Commit:

```bash
git commit -m "feat: add track playback MVP"
```

### Task 3: Map Provider Management Foundation

Deliverables:

- Backend map provider listing/update/default endpoints, if not already sufficient.
- Web map provider settings page or section.
- Provider validation and coordinate warning.
- Realtime map and track playback continue to consume `/map-settings`.
- Unit/page tests.

Commit:

```bash
git commit -m "feat: add map provider management foundation"
```

### Task 4: Notification Runtime MVP

Deliverables:

- Lightweight notification records migration, repository, handlers, and API contract.
- Alert lifecycle integration that creates notification records from alert rule metadata.
- Web notification center or top-bar dropdown.
- Web sound reminder behavior for enabled alert policies.
- Unit and page tests.

Commit:

```bash
git commit -m "feat: add notification runtime MVP"
```

### Task 5: v1.3 Verification And Status

Deliverables:

- Docker demo rebuild.
- Full verification matrix.
- `docs/product-runtime-v1.3-status.md`.
- Update `docs/testing.md` and `docs/dev-environment.md` if new commands, demo data, or E2E flows are added.

Commit:

```bash
git commit -m "docs: record product runtime v1.3 status"
```

## 6. Verification Matrix

Each implementation task should run focused tests before commit. Before merging v1.3:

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
- Playwright E2E includes track playback, map provider management, and notification runtime coverage.
- Docker demo remains runnable from a fresh checkout.
- No new heavy infrastructure is required.

## 7. Non-Goals For v1.3

- Full trip segmentation and trip reports.
- Stop detection, parking analytics, speed charts, or track export.
- Event video linkage in playback.
- Full route planning or dispatch.
- Full external email/SMS delivery.
- Per-user notification subscription center.
- Kafka/NATS/Pulsar or distributed stream processing.
- Complete China SDK map integration with commercial credentials.
- Full plugin/module system or low-code platform.
- Large navigation redesign or visual design-system rewrite.

## 8. Risks And Decisions To Confirm

| Topic | Recommended decision | Reason |
|---|---|---|
| Track playback data source | Use existing `/assets/{id}/track`. | Avoids new backend work unless point shape is missing fields. |
| Track page layout | Enhance `TrackHistory` into map workspace. | Reuses current route and tests; avoids navigation churn. |
| Playback events | Defer event/alert markers unless cheap. | Keeps v1.3 focused on movement playback. |
| Map provider credentials | Defer real paid credentials. | Keeps self-hosted demo simple. |
| AMap first China provider? | Yes for future paid provider path; v1.3 can define config only. | Best fit for China vehicle map use, but not required for Docker demo. |
| Notification storage | Add lightweight `notification_records` if no existing table fits. | Makes behavior testable without external delivery services. |
| Email/SMS in v1.3 | Store and show intent only; no external delivery. | Honors Alert Policy Builder intent without adding operational burden. |
| Web sound | Implement as user-visible in-app behavior, with browser limitations documented. | Provides immediate value while remaining simple. |

## 9. Suggested Next Step

Review this plan, then create a dedicated implementation branch:

```bash
git checkout -b codex/product-runtime-v1.3
```

After branch creation, generate a detailed task-by-task implementation plan for Task 1 first. Execute v1.3 in small commits, one task at a time, with focused tests before each commit and full verification before merging.
