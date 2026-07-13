# Product Runtime v1.6: Alert Detail And Disposition Workflow Design

## 1. Context

Product Runtime v1.5 made the Resource Workspace pattern stable for assets, devices, alert rules, geofences, and unknown devices. The platform now has a consistent list grammar for pagination, filtering, sorting, selection, page states, organization-scope narrowing, and manual acceptance.

The next gap is operational closure. Alerts already exist in the target data model and runtime schema:

- `alerts` stores alert instances with status, severity, related asset/device/rule/event, timestamps, and metadata.
- `alert_events` stores lifecycle events such as `triggered`, `acknowledged`, `closed`, and `commented`.
- Alert rules can already create notification records from rule metadata.
- The API contract already names target endpoints such as `/alerts/{id}`, `/alerts/{id}/acknowledge`, `/alerts/{id}/close`, `/alerts/{id}/comments`, and `/alerts/{id}/events`.

The current Web alert page is still a simple legacy table with an acknowledge button. It does not yet behave like a standard Resource Workspace, and it does not expose alert detail, timeline, comment, or close workflows.

Product Runtime v1.6 turns alerts into the first **disposition-oriented resource**: a resource that is not only viewed and filtered, but also handled by operators.

## 2. Goal

Build the minimal alert operations loop:

```text
detect alert
  -> find it in a standard alert workspace
  -> inspect detail and context
  -> acknowledge / comment / close
  -> preserve lifecycle timeline
```

The v1.6 result should make OpenFMS feel less like a data demo and more like an operations tool. It should remain Docker-first, self-hosted, and simple by default.

## 3. Non-Goals

v1.6 is intentionally not a full incident-management or work-order system.

It does not include:

- Full work orders, assignment, SLA, escalation, or approval flows.
- Alert rule engine expansion beyond existing runtime behavior.
- Video playback, cloud media storage, livestreaming, or MDVR command integration.
- Production notification provider delivery for email/SMS/Web Push.
- Map drawing, geofence editing, or route planning.
- Advanced analytics, dashboards, or reports.
- Kafka, NATS, external workflow engines, or other heavy infrastructure.
- A broad Web visual redesign outside the alert workspace.

## 4. Chosen Approach

Use **Option B: Alert Resource Workspace + Detail Drawer + Disposition Timeline**.

```text
GET /alerts
  -> standard Resource Workspace list
  -> filters, pagination, sorting, scope behavior

GET /alerts/{id}
  -> detail drawer data
  -> related asset, device, rule, event, media hints

GET /alerts/{id}/events
  -> lifecycle timeline

PATCH /alerts/{id}/acknowledge
POST  /alerts/{id}/comments
PATCH /alerts/{id}/close
  -> update status or add event
  -> refresh detail, list row, and timeline
```

This keeps the work close to the current codebase while establishing the product pattern for future events, maintenance issues, video incidents, and work orders.

## 5. Alert Lifecycle

### 5.1 Statuses

The current schema allows:

```text
active
acknowledged
cleared
suppressed
closed
```

v1.6 uses only the statuses needed for the operator loop:

| Status | Meaning | v1.6 UI behavior |
|---|---|---|
| `active` | Newly triggered or still unhandled alert | Show acknowledge and close actions |
| `acknowledged` | Operator has seen and accepted ownership of review | Show close and comment actions |
| `closed` | Operator finished the alert handling | Show read-only detail with comment history |
| `cleared` | System or device condition cleared | Display as historical state; no new runtime automation in v1.6 |
| `suppressed` | Rule or operator suppressed alert | Display as historical state; no new suppression workflow in v1.6 |

### 5.2 Transitions

v1.6 supports these transitions:

```text
active -> acknowledged
active -> closed
acknowledged -> closed
```

Rules:

- Acknowledging a closed alert is rejected with a business error.
- Closing a closed alert is idempotent from the operator perspective: the API returns the current closed detail without creating duplicate close events.
- Commenting is allowed for `active`, `acknowledged`, `cleared`, `suppressed`, and `closed` alerts.
- Closing requires an optional comment field in the request, but the field may be empty in v1.6.

### 5.3 Timeline Events

The existing `alert_events.event_type` values are enough for v1.6:

```text
triggered
acknowledged
closed
commented
```

`cleared`, `suppressed`, `repeated`, and `escalated` remain supported by schema and can be displayed if present, but v1.6 does not create new workflows for them.

Each operator action writes one lifecycle event:

| Action | Alert update | Event |
|---|---|---|
| Acknowledge | `status = acknowledged`, `acknowledged_by`, `acknowledged_at` | `acknowledged` |
| Comment | no status change | `commented` with text payload |
| Close | `status = closed`, `cleared_by`, `cleared_at` for existing schema reuse | `closed` with optional text payload |

The current schema has no dedicated `closed_by` or `closed_at` fields. v1.6 should reuse `cleared_by` and `cleared_at` for closed status to avoid schema churn. A later migration can rename or add explicit close fields if work-order semantics require it.

## 6. API Contract

### 6.1 List Alerts

`GET /alerts`

v1.6 changes the response shape from a bare array to the standard Resource Workspace list shape:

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

The payload remains wrapped in the global envelope.

Supported query parameters:

| Parameter | Purpose |
|---|---|
| `page` | Standard positive page number |
| `page_size` | Standard page size, max 100 |
| `sort` | Allowlisted sort |
| `keyword` | Search title, description, type, related asset code/name, device identity when practical |
| `status` | `active`, `acknowledged`, `cleared`, `suppressed`, `closed` |
| `severity` | `info`, `warning`, `critical` |
| `type` | Alert type such as `overspeed`, `offline`, `adas_warning` |
| `asset_id` | Specific asset |
| `device_id` | Specific device or observed device identity |
| `organization_id` / `org_id` | Narrow within current organization scope |

Sort allowlist:

| Sort | Meaning |
|---|---|
| `last_seen_at:desc` | Default, most recently observed first |
| `last_seen_at:asc` | Oldest recently observed first |
| `triggered_at:desc` | Newest triggered first |
| `triggered_at:asc` | Oldest triggered first |
| `severity:desc` | Critical before warning before info |
| `severity:asc` | Info before warning before critical |
| `status:asc` | Stable status grouping |

List items should include enough information to scan and route:

```json
{
  "id": "alert-uuid",
  "asset_id": "asset-uuid",
  "asset_name": "沪A1002",
  "asset_code": "A1002",
  "device_id": "device-uuid",
  "device_name": "MDVR-1002",
  "rule_id": "rule-uuid",
  "event_id": "event-uuid",
  "type": "adas_warning",
  "severity": "warning",
  "status": "active",
  "title": "ADAS forward collision warning",
  "detail": "MDVR reported an ADAS forward collision warning with event clip evidence.",
  "triggered_at": "2026-07-05T10:20:00+08:00",
  "last_seen_at": "2026-07-05T10:20:00+08:00",
  "acknowledged": false,
  "created_at": "2026-07-05T10:20:00+08:00"
}
```

For compatibility, Web helper code can continue to normalize a legacy array into a paged result during the v1.6 transition, but the backend should return `items + pagination` after v1.6 is complete.

### 6.2 Get Alert Detail

`GET /alerts/{id}`

Returns one alert detail object:

```json
{
  "alert": {
    "id": "alert-uuid",
    "asset_id": "asset-uuid",
    "device_id": "device-uuid",
    "rule_id": "rule-uuid",
    "event_id": "event-uuid",
    "type": "adas_warning",
    "severity": "warning",
    "status": "active",
    "title": "ADAS forward collision warning",
    "detail": "MDVR reported an ADAS forward collision warning with event clip evidence.",
    "triggered_at": "2026-07-05T10:20:00+08:00",
    "last_seen_at": "2026-07-05T10:20:00+08:00",
    "acknowledged": false,
    "acknowledged_by": null,
    "acknowledged_at": null,
    "metadata": {}
  },
  "asset": {
    "id": "asset-uuid",
    "code": "A1002",
    "name": "沪A1002",
    "asset_type": "vehicle",
    "org_id": "org-uuid",
    "org_name": "上海车队"
  },
  "device": {
    "id": "device-uuid",
    "name": "MDVR-1002",
    "device_type": "mdvr",
    "protocol": "jtt808"
  },
  "rule": {
    "id": "rule-uuid",
    "name": "ADAS Forward Collision Demo",
    "type": "adas_warning",
    "severity": "warning"
  },
  "event": {
    "id": "event-uuid",
    "event_type": "adas_warning",
    "ts": "2026-07-05T10:20:00+08:00"
  },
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
  "media_hints": [
    {
      "media_type": "video",
      "channel_no": "1",
      "status": "placeholder"
    }
  ]
}
```

Implementation can populate related objects opportunistically from existing tables. Missing related records should produce `null` nested objects rather than failing the whole detail response, as long as the alert itself exists and is in scope.

### 6.3 Acknowledge

`PATCH /alerts/{id}/acknowledge`

Request:

```json
{
  "comment": "Operator contacted the driver."
}
```

Response: refreshed alert detail.

Rules:

- Requires `alert:write`.
- Requires alert to be visible in the current account scope.
- Writes `alert_events(event_type = acknowledged)`.
- If `comment` is non-empty, include it in the single `acknowledged` event as `payload.comment`; do not create an adjacent `commented` event for the same acknowledge action.
- Keep `/alerts/{id}/ack` as a compatibility endpoint calling the same handler.

### 6.4 Comment

`POST /alerts/{id}/comments`

Request:

```json
{
  "comment": "Reviewed event video placeholder and track context."
}
```

Rules:

- Requires `alert:write`.
- Empty or whitespace-only comments return `400 alert.comment_required`.
- Writes `alert_events(event_type = commented, payload.comment)`.
- Does not change alert status.

Response: created timeline event.

### 6.5 Close

`PATCH /alerts/{id}/close`

Request:

```json
{
  "comment": "False positive after driver confirmation."
}
```

Rules:

- Requires `alert:write`.
- Requires alert to be visible in the current account scope.
- `active` and `acknowledged` can be closed.
- Already `closed` returns current detail without duplicate timeline events.
- Writes `alert_events(event_type = closed, payload.comment)`.
- Sets `status = closed`.
- Sets `cleared_by` and `cleared_at` to record operator and time in the current schema.

Response: refreshed alert detail.

### 6.6 Timeline

`GET /alerts/{id}/events`

Response:

```json
[
  {
    "id": "event-uuid",
    "alert_id": "alert-uuid",
    "event_type": "triggered",
    "actor_account_id": null,
    "actor_display_name": null,
    "occurred_at": "2026-07-05T10:20:00+08:00",
    "payload": {
      "source": "demo_seed_v2"
    }
  }
]
```

Events are ordered by `occurred_at ASC`.

## 7. Scope And Authorization

v1.6 must preserve the organization-scope model already agreed in v1.1 through v1.5:

- Tenant scope sees all alerts in the tenant, including alerts without an asset.
- Organization scope sees alerts for assets in the allowed organization subtree.
- Device scope sees alerts for explicitly scoped devices.
- Asset scope sees alerts for explicitly scoped assets.
- No valid business scope returns no business resources.
- Explicit `organization_id` filter can only narrow the current top scope.
- Out-of-scope explicit filters return `403 scope.out_of_scope`.

Disposition actions must use the same scope check as detail reads. Operators cannot acknowledge, comment, or close an alert they cannot read.

## 8. Web Experience

### 8.1 Alert Workspace

The `/alerts` page should adopt the shared Resource Workspace pattern:

- Header: title, result count, active filters.
- Filters: keyword, status, severity, type, organization scope.
- Table: severity, status, title, asset, device, type, triggered time, last seen, actions.
- Pagination: shared page size options including `10`.
- States: loading, empty, error, no scope.
- Selection: optional in v1.6. If added, it should use the existing Resource Workspace selection grammar but no bulk close action is required.

### 8.2 Detail Drawer

Clicking a row opens a right-side drawer. The drawer is the v1.6 detail surface.

Sections:

1. Summary
   - Type, severity, status, title, description.
   - Triggered time and last seen time.

2. Context
   - Asset link.
   - Device link.
   - Alert rule link.
   - Track link using `asset_id` and a time window around `triggered_at`.
   - Map link using asset context.

3. Evidence placeholders
   - Event video placeholder.
   - Media object hint if available.
   - MDVR/channel placeholder when metadata or media rows exist.

4. Disposition
   - Acknowledge button when status is `active`.
   - Close button when status is `active` or `acknowledged`.
   - Comment form for all statuses.

5. Timeline
   - Triggered, acknowledged, commented, closed.
   - Actor display name when available.
   - Comment text when present.

The drawer must be scrollable and action controls must remain reachable, carrying forward the v1.5 manual acceptance lesson from the Alert Rule Builder modal.

### 8.3 Navigation From Other Pages

Existing notification links use `/alerts?alert_id={id}`. v1.6 should preserve this by opening the alert workspace and auto-opening the matching detail drawer after the list/detail data loads.

Asset detail open-alert rows should link to `/alerts?alert_id={id}` once asset detail exposes alert summaries.

Track and map quick links should be present in the drawer even if the target page only has basic behavior.

## 9. Data Access Design

### 9.1 Repository Additions

The alert repository should gain:

```text
ListWorkspace(ctx, tenantID, filter, scope) -> PagedResult[AlertListItem]
GetDetailScoped(ctx, id, scope) -> AlertDetail
ListEventsScoped(ctx, id, scope) -> []AlertEvent
AcknowledgeScoped(ctx, id, userID, comment, scope) -> Alert
CommentScoped(ctx, id, userID, comment, scope) -> AlertEvent
CloseScoped(ctx, id, userID, comment, scope) -> Alert
```

The exact Go type names can follow existing repository conventions, but the responsibilities should stay separate:

- Listing should not fetch full timeline.
- Detail should not mutate state.
- Mutations should always write lifecycle events in the same transaction as status updates.

### 9.2 Related Context

Detail can join these tables when available:

- `assets` for asset code, name, type, organization.
- `organizations` for organization name.
- `devices` for device name, type, protocol/model.
- `alert_rules` for rule name and configuration summary.
- `events` for event type, time, position, payload.
- `media_objects` for event video placeholders.

If a related row has been deleted or is outside scope, the alert remains visible only if the base alert is in scope. Missing related context is displayed as unavailable.

### 9.3 Demo Data

Existing demo seed already includes an ADAS alert and media object. v1.6 should verify that the seed supports:

- At least one `active` alert.
- At least one `triggered` timeline event.
- Media/event-video placeholder data for the ADAS alert.

If needed, a small migration can add comments or additional alerts for manual acceptance, but v1.6 should avoid unnecessary seed churn.

## 10. Testing Strategy

### 10.1 Backend

Repository tests:

- List alerts workspace returns `items + pagination`.
- Filters by status, severity, type, asset, device, and organization scope.
- Out-of-scope organization filter returns the expected authorization behavior at handler level.
- Detail includes alert and available related context.
- Timeline is ordered by occurrence time.
- Acknowledge writes status and timeline event in one transaction.
- Comment writes a `commented` event and does not change status.
- Close writes status and timeline event in one transaction.
- Closed alert close action does not duplicate close events.

Handler tests:

- `GET /alerts` returns paged response.
- `GET /alerts/{id}` returns detail.
- `PATCH /alerts/{id}/acknowledge` works.
- `PATCH /alerts/{id}/ack` remains compatible.
- `POST /alerts/{id}/comments` validates non-empty comment.
- `PATCH /alerts/{id}/close` works.
- Out-of-scope action returns `403`.

All Go tests should run inside Docker because the local host does not require a Go toolchain.

### 10.2 Web Unit

Tests should cover:

- Alert workspace renders standard filters, table, pagination, and empty/no-scope states.
- Status/severity/type filters reset page to `1`.
- Query state is serialized into the URL using Resource Workspace helpers.
- Row click opens detail drawer.
- `alert_id` query opens the matching detail drawer.
- Acknowledge, comment, and close call the correct API helpers and refresh detail/timeline.
- Drawer remains operable when timeline/content is long.

### 10.3 E2E

Add or extend a Resource Workspace E2E path:

- Navigate to `/alerts`.
- Confirm standard workspace shell renders.
- Filter by active status.
- Open the ADAS demo alert detail.
- Confirm context links and timeline appear.
- Add a comment.
- Acknowledge or close the alert.
- Confirm status/timeline updates.

### 10.4 Docker Manual Acceptance

Manual acceptance should include:

- Web version shows `v1.6`.
- Alert list loads with standard Resource Workspace layout.
- Page size includes `10`.
- Filters have correct Chinese labels.
- Detail drawer opens from a row.
- Drawer remains usable when scrolled.
- Acknowledge action updates status and timeline.
- Comment action adds timeline item.
- Close action updates status and timeline.
- Notification link `/alerts?alert_id=...` opens the target alert.
- Asset, track, map, and rule links are visible when context exists.
- No-scope account cannot see or mutate alerts.

## 11. Documentation Updates

v1.6 should update:

- `docs/api-contract-v1.md` for final alert list pagination and mutation response details.
- `docs/product-runtime-v1.6-status.md` after implementation and verification.
- `docs/testing.md` with alert workflow verification commands if new commands are introduced.

The Web platform blueprint does not need a large rewrite. At most, add a short note that alerts are the first disposition-oriented Resource Workspace.

## 12. Acceptance Criteria

v1.6 is complete when:

- Alerts page follows the Resource Workspace pattern.
- Alert list API returns standard paginated response.
- Alert detail API returns alert context and available related objects.
- Alert timeline API returns ordered lifecycle events.
- Operators can acknowledge, comment, and close in Web.
- Each operator action writes an `alert_events` row.
- Scope rules prevent unauthorized reads and mutations.
- Compatibility endpoint `/alerts/{id}/ack` still works.
- Focused backend tests pass in Docker.
- Focused Web unit tests pass.
- Web build passes.
- E2E alert workflow passes.
- Docker demo manual acceptance passes.

## 13. Recommended Implementation Tasks

The implementation plan should split v1.6 into these tasks:

1. Backend alert workspace list contract.
2. Backend detail, timeline, and disposition repository operations.
3. Backend handler routes and response DTOs.
4. Web API/types/i18n for alert detail and actions.
5. Alert Resource Workspace list migration.
6. Alert detail drawer, timeline, and disposition actions.
7. E2E, Docker rebuild, manual acceptance, and status documentation.

Each task should end with a local commit before moving to the next task.
