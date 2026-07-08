# Product Runtime v1.2 Design

## 1. Context

OpenFMS Product Runtime v1 made the target data model usable in the Docker demo: assets, devices, detail pages, unknown-device governance, track history, alert rules, and Web E2E coverage now run on the target schema.

Product Runtime v1.1 added tenant and organization scope enforcement across backend resource APIs and Web states. Tenant scope can manage tenant-wide operational configuration; organization scope can consume authorized business resources; no-scope accounts can log in but see no business resources.

Product Runtime v1.2 focuses on the remaining high-friction workflows that block realistic operator use:

- Unknown devices can be observed, ignored, blocked, and technically claimed, but the claim flow still requires raw internal IDs.
- Alert rules can be created, but operators must edit JSON and cannot configure notification intent.
- Map rendering works, but provider and coordinate-system handling are hardcoded.

## 2. Goals

- Convert unknown-device governance into a guided claim workflow.
- Convert alert rule JSON editing into a lightweight alert policy builder.
- Make map provider and coordinate selection explicit and testable.
- Keep v1.2 compatible with the current P0 schema and Docker demo.
- Preserve v1.1 scope semantics.

## 3. Non-Goals

- Full notification center with delivery logs, retry queues, user subscriptions, or external integrations.
- Organization-owned geofence and organization-scoped alert rule administration.
- Paid map provider credential management.
- Full multimedia live video UX.
- Route planning, dispatch optimization, driver scoring, or fuel analytics.
- Large visual redesign of the existing workbench.

## 4. Scope Semantics

v1.2 keeps the v1.1 scope boundary:

- Tenant scope can manage unknown-device governance, tenant-level alert policies, and tenant-level map settings.
- Organization scope can consume scoped assets, devices, telemetry, alerts, and map views.
- Organization scope cannot manage unknown-device governance or tenant-level alert policies in v1.2.
- No effective scope remains a valid login state with no visible business resources.

If organization-level alert policies or geofences become necessary, they should be planned as a later phase with explicit policy inheritance and conflict rules.

## 5. Unknown Device Claim Workflow

### 5.1 Problem

Current Unknown Devices UI exposes protocol, raw identity, normalized identity, status, first/last seen time, and observation count. Ignore and block work as operator actions. Claiming, however, requires the user to provide internal `device_id` and `identity_id`, which is not a realistic business workflow.

### 5.2 Target Workflow

Tenant admin opens Unknown Devices and selects a row. A detail drawer or claim wizard shows:

- protocol
- identity type
- raw value
- normalized value
- first seen time
- last seen time
- seen count
- recent observation samples
- vendor/model/protocol hints when available

The user can choose:

1. Create a new managed device from the unknown identity.
2. Attach the unknown identity to an existing device.
3. Optionally bind the resulting device to an existing asset.
4. Leave the device staged/unbound when installation is not yet confirmed.

### 5.3 API Shape

Recommended target endpoints:

| Method | Path | Purpose |
|---|---|---|
| GET | `/unknown-devices/{id}` | Detail with recent observations and claim metadata. |
| POST | `/unknown-devices/{id}/claim-new-device` | Create device, create identity, mark unknown as claimed. |
| POST | `/unknown-devices/{id}/claim-existing-device` | Link unknown identity to an existing device, mark unknown as claimed. |
| POST | `/unknown-devices/{id}/bind-asset` | Bind the claimed device to an asset as an optional follow-up. |

The existing `POST /unknown-devices/{id}/claim` can remain as a compatibility endpoint until the Web flow no longer depends on raw IDs.

### 5.4 Data Rules

- Claiming requires tenant scope.
- Claiming must verify the unknown row belongs to the current tenant.
- Claiming must preserve `claimed_device_id`, `claimed_identity_id`, `claimed_by`, and `claimed_at`.
- New identities should use the unknown row's protocol, identity type, raw value, and normalized value.
- A claimed identity should route future telemetry into the formal device path.
- Optional asset binding should use existing binding semantics and history.

## 6. Alert Policy Builder

### 6.1 Problem

Alert Rules are currently powerful enough for a technical demo but too raw for business use. Operators must edit JSON condition payloads, cannot clearly set notification actions, and have limited validation before saving.

### 6.2 Target Workflow

The Alert Rules page becomes an Alert Policy Builder while retaining the existing route and table entry point.

The builder presents four sections:

1. Basic information:
   - name
   - type
   - severity
   - enabled state
2. Trigger condition:
   - overspeed
   - offline
   - geofence enter
   - geofence exit
3. Notification actions:
   - Web sound reminder
   - email notification
   - SMS notification
4. Deduplication and suppression:
   - dedup window in seconds or minutes

### 6.3 Storage Strategy

v1.2 keeps existing alert rule storage:

- `alert_rules.condition` stores trigger-condition JSON.
- `alert_rules.schedule` remains available for future time-window behavior.
- `alert_rules.dedup_window_seconds` stores deduplication window.
- `alert_rules.metadata` stores v1.2 notification flags.

Notification metadata shape:

```json
{
  "notifications": {
    "web_sound": true,
    "email": true,
    "sms": false
  }
}
```

This avoids prematurely introducing a full notification center. Later phases can migrate this into `notification_policies`, `notification_channels`, delivery attempts, and recipient routing.

### 6.4 Condition Shapes

Overspeed:

```json
{
  "metric": "speed",
  "operator": ">",
  "threshold": 80,
  "duration_seconds": 30
}
```

Offline:

```json
{
  "metric": "last_seen_gap",
  "operator": ">",
  "threshold_seconds": 600
}
```

Geofence:

```json
{
  "geofence_id": "uuid",
  "transition": "enter"
}
```

### 6.5 Validation

Web validation should run before API submission:

- rule name is required
- rule type is required
- severity is one of `info`, `warning`, `critical`
- speed threshold is greater than zero
- duration or threshold seconds are greater than zero
- geofence rules require a selected geofence
- dedup window is zero or a positive integer

API validation should still reject missing core fields and malformed JSON.

## 7. Map Provider And Coordinate Strategy

### 7.1 Problem

The data model already supports raw and display coordinates, but Web Map currently hardcodes an OpenStreetMap raster style and plots incoming coordinates directly. China deployments need explicit handling for GCJ-02 or BD-09 display coordinates.

### 7.2 Runtime Configuration

Introduce a frontend-safe map configuration contract:

```json
{
  "provider": "osm",
  "style_url": null,
  "tile_url_template": "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
  "display_coord_system": "wgs84",
  "attribution": "OpenStreetMap contributors",
  "requires_coordinate_correction": false
}
```

Suggested provider stages:

| Provider | Display coordinate system | Credential requirement |
|---|---|---|
| `osm` | `wgs84` | none |
| `amap` | `gcj02` | configured outside v1.2 |
| `tencent` | `gcj02` | configured outside v1.2 |
| `baidu` | `bd09` | future |

### 7.3 Coordinate Selection

Web marker rendering should use one helper:

1. Prefer `display_position` when its coordinate system matches configured provider display system.
2. Use `position` when no display position exists and it matches the provider display system.
3. Use a correction hook only when configured and available.
4. Otherwise show a safe fallback and avoid silently plotting the wrong coordinate system.

Asset Detail and Track History should expose enough raw/display context for operators to understand what they are seeing.

## 8. Testing Strategy

v1.2 implementation should add focused tests per task:

- Unknown claim repository and handler tests for new-device and existing-device paths.
- Unknown Devices Web unit tests for claim wizard states.
- E2E for guided unknown-device claim.
- Alert policy builder unit tests for condition and metadata mapping.
- Alert Rules page tests for typed validation and save behavior.
- E2E for creating or updating a policy through the builder.
- Coordinate helper tests for raw/display/provider selection.
- Map E2E smoke that current OSM demo still renders.

Final verification before merge:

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

## 9. Acceptance Criteria

- Tenant admin can claim an unknown identity into a new device from Web.
- Tenant admin can claim an unknown identity into an existing device from Web.
- Claimed devices appear in normal Devices and Device Detail workflows.
- Organization users still cannot manage unknown devices.
- Tenant admin can configure overspeed, offline, and geofence policies without editing JSON.
- Tenant admin can set Web sound, email, SMS, and dedup window on an alert policy.
- Alert policy notification flags persist in `alert_rules.metadata`.
- Map provider settings are isolated from MapPage implementation details.
- Marker coordinate selection is centralized and tested.
- Existing Docker demo and E2E flows remain green.
