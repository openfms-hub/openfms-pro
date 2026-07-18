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
- Unknown Devices: observe, inspect, ignore, block, and claim unknown reporting identities into managed devices.
- Track History: asset selector, time range, track point count, map track line, playback controls, timeline, current point summary, track table, and asset detail return path.
- Alert Rules: rule list and lightweight alert policy builder for common trigger conditions, notification actions, and deduplication.
- Map Provider Settings: current provider, coordinate system, provider list, default provider selection, and coordinate warning.
- Notifications: unread count, recent alert notifications, mark as read, and alert detail jump.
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
3. User opens a detail or claim drawer to review recent observations and hints.
4. User ignores noise, blocks invalid identities, claims a valid identity as a new device, or attaches it to an existing device.
5. User optionally binds the claimed device to an asset or leaves it staged and unbound.
6. Claimed devices should become manageable through the normal Devices workflow.

### 4.4 Query And Replay Track History

1. User opens Track History from Asset Detail or navigation.
2. User selects an asset and time range.
3. User runs the query.
4. User reviews map track line, start marker, end marker, and point count.
5. User plays, pauses, resets, changes speed, or drags the timeline.
6. User reviews current point time, position, display coordinate system, speed, heading, and source device.
7. User uses the point table for exact values and returns to Asset Detail when investigation is complete.

### 4.5 Configure Alert Policies

1. User opens Alert Rules.
2. User reviews rule type, severity, enabled state, notification summary, dedup window, and scope summary.
3. User edits basic information: name, severity, enabled state, and rule type.
4. User configures a typed trigger condition such as overspeed, offline, geofence enter, or geofence exit.
5. User configures notification actions: Web sound reminder, email intent, and SMS intent.
6. User configures deduplication/suppression window.
7. User saves the policy and sees updated rule state in the table.

### 4.6 Review Notifications

1. User sees unread notification count in the top bar or workbench shell.
2. User opens Notifications.
3. User reviews alert-related notifications with severity, time, channel, and related asset or alert.
4. User opens the related alert detail when investigation is needed.
5. User marks one notification or all visible notifications as read.
6. If an alert policy has Web sound enabled, the Web may play a sound or show a sound-ready prompt, subject to browser autoplay limits.

### 4.7 Configure Map Display

1. Tenant administrator opens Map Provider Settings.
2. User reviews current runtime provider, coordinate system, attribution, and credential/URL status.
3. User selects a configured provider as default.
4. User edits safe provider configuration such as display name, selected layer URL/style metadata, attribution metadata, enabled state, and display coordinate system.
5. The map runtime continues to use `/api/map-settings`.
6. Map, track playback, and asset detail views show coordinate warnings when provider settings and available point coordinates do not match.

### 4.8 Operate Resource Workspaces

Product Runtime v1.5 makes Resource Workspace operations a baseline release requirement for the first-batch resource pages: Assets, Devices, Alert Rules, Geofences, and Unknown Devices.

Asset page expectations:

- Assets is the complete sample page for the shared Resource Workspace grammar.
- It must support keyword, status, organization, online/motion/open-alert filters where available.
- Filter changes reset `page` to `1`.
- URL query state, API query state, table state, pagination, and page size stay aligned.
- Row selection shows a selected count and clear-selection action.
- Inspect drawer opens and closes without losing the current list context.
- Detail, track, and map quick actions remain usable.

Follower page expectations:

- Devices, Alert Rules, Geofences, and Unknown Devices follow the same title, filter, table, pagination, page-size, empty/error/no-scope, selection, and clear-selection behavior.
- Follower pages keep their domain-specific affordances: device status and binding context, Alert Policy Builder behavior, geofence lifecycle fields, and unknown-device governance actions.
- Follower pages should not fork the shared query and list-state rules unless a later design defines a resource-specific exception.

Release gate:

- Product runtime work requires automated verification plus developer manual acceptance in Docker.
- Manual acceptance must explicitly cover the asset sample page, follower pages, Web version display, and practical no-scope/error behavior.
- If a manual no-scope account or path is unavailable, the status document must record the deferral and point to the automated coverage instead of claiming it passed.

## 5. Common UI States

- `loading`: show a compact skeleton or spinner inside the active content region.
- `empty`: explain that no records match the current filter.
- `error`: show request failure and a retry action.
- `no_scope`: show that the account has no visible business scope.
- `unauthorized`: show permission denial without exposing hidden resource details.
- `offline`: show stale or missing telemetry without implying the asset or device record is invalid.
- `partial`: show available data when optional sections, such as open alerts or latest telemetry, are absent.
- `unread`: show notification count and readable state without changing alert status.
- `sound_blocked`: show that browser autoplay rules require user interaction before sound reminders can play.

## 6. Layout Rules

- Keep the application as an operational workbench, not a landing page.
- Use dense but readable tables for lists.
- Use detail pages with clear sections or tabs instead of oversized cards.
- Keep map/list and asset/alert context close together.
- Prefer target model names: asset, device, organization, telemetry, event, alert.
- Keep organization scope visible in filters where it affects the data shown.
- Treat `no_scope` as a first-class state, not as a generic empty list.
- Use existing visual patterns before introducing new layout systems.

## 6.1 Form And Modal Help Rules

OpenFMS forms use help hints only where they reduce real input ambiguity. Help hints should not become decoration or compensate for unclear labels.

- Add help hints to editable fields only when the user must understand a business rule, industry term, allowed value, or example before entering or selecting data.
- Do not add help hints to modal titles, top summaries, read-only context blocks, system-derived values, or simple display fields.
- In Unknown Device Claim, `Raw Value`, normalized value, protocol, identity type, and observation count are review context. They should be displayed directly; help hints belong to editable claim fields such as model, type, serial number, protocol, and optional asset binding.
- Avoid floating hints in modal header or summary areas because they can obscure the title, context, or primary flow.
- Help hints must support click-to-open, click-to-close, outside-click close, and `Esc` close. Pure hover-only behavior is not acceptable for production forms.
- Before accepting a new form or modal, manually check that help hints do not cover required labels, inputs, sticky action buttons, or key read-only context.

## 6.2 Timeline And Log Ordering Rules

OpenFMS 中所有时间线、日志、事件流和处置记录都应遵循统一排序语义，避免不同模块给用户造成相反的阅读习惯。

- 默认按时间倒序展示，即最新记录在最前。
- 当页面存在调查、复盘、审计或流程阅读需求时，应提供正序 / 倒序切换。
- 切换文案应表达为“最新优先 / 最早优先”或同等清晰语义，不使用只面向技术人员的裸 `asc` / `desc`。
- P0 阶段如果接口一次返回完整时间线，可先在前端本地排序。
- 当数据量进入分页或长列表场景时，API 应显式支持排序参数，例如 `sort=occurred_at:desc|asc` 或领域化的 `timeline_sort=desc|asc`。
- 此规则适用于告警详情时间线、审计日志、通知、设备事件、遥测事件、资产 / 司机 / 设备操作历史，以及未来工单流转记录。
- 例外情况必须在对应版本设计文档中说明原因，例如自然播放时间轴、轨迹回放进度条等需要按时间正序驱动的交互。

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
- Recent observation samples for claim review.
- Claim metadata: claimed device, claimed identity, claimed by, and claimed time.
- Candidate existing devices when attaching an identity to an existing device.
- Optional asset binding target when claiming a new device.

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
- Playback index.
- Selected display coordinate system.

### 7.6 Alert Rules / Alert Policies

- Rule id.
- Name.
- Type.
- Severity.
- Enabled state.
- Condition JSON.
- Typed condition summary for overspeed, offline, and geofence policies.
- Notification settings: Web sound, email, SMS.
- Deduplication window.
- Metadata notifications payload.
- Scope summary.
- Created and updated time.

### 7.7 Map Settings

- Provider code.
- Style URL or tile URL template.
- Display coordinate system.
- Attribution.
- Whether coordinate correction is required.
- Raw position and display position selection behavior.

### 7.8 Map Providers

- Provider id.
- Provider code.
- Provider name.
- Provider type.
- Enabled state.
- Default state.
- Style URL.
- Tile URL template.
- Display coordinate system.
- Attribution.
- Whether coordinate correction is required.
- Metadata summary, without exposing secrets.

### 7.9 Notifications

- Notification id.
- Channel.
- Status.
- Title.
- Body.
- Related alert id.
- Related rule id.
- Payload summary.
- Created time.
- Delivered time.
- Read time.
- Web sound intent.

## 8. Product Runtime v1 Non-Goals

- High-fidelity visual redesign.
- Marketing-style landing pages.
- Complex drag-and-drop dashboards.
- Full policy administration UI.
- Full multimedia live video UX.
- Advanced route planning or dispatch optimization.

These can be designed after the core workbench and product data flows are stable.
