# OpenFMS Product Workspace UX Baseline v1

## 1. Purpose

Product Runtime v1 uses a workbench-style UI for fleet and IoT asset operations. This document defines the P0 page map, workflows, state handling, layout rules, and API field needs before implementation of new pages.

The goal is to keep backend API work and Web implementation aligned. OpenFMS should feel like an operational product for asset, device, telemetry, alert, and governance work, not a landing page or a loose demo dashboard.

## 2. Primary Users

- Fleet operations user: monitors assets, tracks, alerts, and current status.
- Device operations user: checks devices, identities, components, and unknown-device governance.
- Tenant administrator: manages organization scope, rules, accounts, and operational configuration.

## 3. Page Map

- Dashboard: operational summary, active alerts, online/offline counts, and shortcuts into common workflows.
- Map: live asset position, organization filter, alert context, and entry points to asset detail.
- Assets: asset list, organization filter, status filter, search, and links to asset detail.
- Asset Detail: profile, current state, bound devices, open alerts, and track entry.
- Devices: device list, status filter, protocol/model filter, search, and links to device detail.
- Device Detail: model, identities, components, bound asset, and latest telemetry.
- Unknown Devices: observe, ignore, block, and claim unknown reporting identities.
- Track History: asset selector, time range, track point count, track table, and map entry.
- Alert Rules: rule list, enabled state, severity, condition JSON editor for P0.
- Accounts And Roles: existing account, role, permission, and scope management.

## 4. Core Workflows

### 4.1 Monitor Assets

1. User opens Dashboard or Map.
2. User filters by organization scope.
3. User selects an asset from map or list.
4. User reviews current state, bound device, open alerts, and last telemetry time.
5. User opens Track History or Alert context when investigation is needed.

### 4.2 Investigate Device Status

1. User opens Devices.
2. User filters by status, protocol, model, or search keyword.
3. User opens Device Detail.
4. User checks identities, components, bound asset, and latest telemetry.
5. User uses identity/component information to decide whether a device configuration issue exists.

### 4.3 Govern Unknown Devices

1. User opens Unknown Devices.
2. User reviews protocol, raw identity, normalized identity, observation count, and last seen time.
3. User ignores noise, blocks invalid identities, or claims a valid identity as a formal device.
4. Claimed devices should become manageable through the normal Devices workflow.

### 4.4 Query Track History

1. User opens Track History from Asset Detail or navigation.
2. User selects an asset and time range.
3. User runs the query.
4. User reviews point count, timestamp, position, speed, heading, and display coordinate fields.
5. User returns to Asset Detail when investigation is complete.

### 4.5 Configure Alert Rules

1. User opens Alert Rules.
2. User reviews rule type, severity, enabled state, and scope summary.
3. User edits name, severity, enabled state, and condition JSON.
4. User saves the rule and sees updated rule state in the table.

## 5. Common UI States

- `loading`: show a compact skeleton or spinner inside the active content region.
- `empty`: explain that no records match the current filter.
- `error`: show request failure and a retry action.
- `no_scope`: show that the account has no visible business scope.
- `unauthorized`: show permission denial without exposing hidden resource details.
- `offline`: show stale or missing telemetry without implying the asset or device record is invalid.
- `partial`: show available data when optional sections, such as open alerts or latest telemetry, are absent.

## 6. Layout Rules

- Keep the application as an operational workbench, not a landing page.
- Use dense but readable tables for lists.
- Use detail pages with clear sections or tabs instead of oversized cards.
- Keep map/list and asset/alert context close together.
- Prefer target model names: asset, device, organization, telemetry, event, alert.
- Keep organization scope visible in filters where it affects the data shown.
- Treat `no_scope` as a first-class state, not as a generic empty list.
- Use existing visual patterns before introducing new layout systems.

## 7. API Field Needs

### 7.1 Organization Scope

Source endpoint: `/api/organization-scope`.

- `tenant_id`
- `has_tenant_scope`
- `direct_scopes`
- `root_organization_ids`
- `organization_ids`
- `organizations`

### 7.2 Asset Detail

- Asset id, code, name, type, status, lifecycle status.
- Vehicle profile fields when the asset is a vehicle.
- Current state, including last seen time, position, display position, speed, heading, ignition, odometer, and fuel level when available.
- Bound devices, including device id, name, status, model, identities, and binding status.
- Open alerts, including severity, type, status, raised time, and related device or asset context.
- Track link context, including asset id and default time range hints.

### 7.3 Device Detail

- Device id, name, status, lifecycle status, vendor, model, and protocol hint.
- Identities, including identity type, raw value, normalized value, protocol, and status.
- Components, including component type, label, channel number, status, and metadata.
- Bound asset summary, including asset id, name, code, and binding status.
- Latest telemetry summary, including last observed time, position, speed, ignition, and sensor payload summary when available.

### 7.4 Unknown Devices

- Unknown device id.
- Protocol.
- Identity type.
- Raw value.
- Normalized value.
- Status.
- First seen time.
- Last seen time.
- Observation count.
- Suggested model or protocol hints when available.

### 7.5 Track History

- Asset id.
- Observed time.
- Position.
- Display position.
- Speed.
- Heading.
- Ignition.
- Quality.
- Source device id.

### 7.6 Alert Rules

- Rule id.
- Name.
- Type.
- Severity.
- Enabled state.
- Condition JSON.
- Scope summary.
- Created and updated time.

## 8. Product Runtime v1 Non-Goals

- High-fidelity visual redesign.
- Marketing-style landing pages.
- Complex drag-and-drop dashboards.
- Full policy administration UI.
- Full multimedia live video UX.
- Advanced route planning or dispatch optimization.

These can be designed after the core workbench and product data flows are stable.
