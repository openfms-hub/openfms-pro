# Product Runtime v1.7: Single-Device Asset Runtime Closure Design

Date: 2026-07-13

## 1. Background

Product Runtime v1.4 and v1.5 established the Resource Workspace baseline. Product Runtime v1.6 upgraded alerts from a simple list into a disposition-oriented workflow with detail, timeline, comment, acknowledge, and close actions.

The first v1.7 discussion considered a broader **Telemetry Source Policy** direction for assets with multiple devices and multiple telemetry sources. After product review, this is intentionally deferred. In current MVP/demo and near-term real deployments, the dominant case is still:

> One asset is bound to one primary IoT device.

Examples:

- A vehicle with one GPS tracker.
- A vehicle with one MDVR or Dashcam that reports GPS, alarms, and attached sensor states.
- A vessel, pet, drone, or person asset with one active positioning device.

Therefore v1.7 should focus on making this mainstream path reliable, explainable, and operationally useful before introducing complex multi-device source selection.

## 2. Goal

Product Runtime v1.7 should close the runtime loop for the common single-device asset model:

> Operators can reliably understand each asset's current state, bound device state, latest telemetry, recent alerts/events, and navigation paths across map, asset detail, device detail, track history, and alert detail.

v1.7 should make OpenFMS feel less like separate demo pages and more like a coherent asset operations product.

## 3. Non-Goals

v1.7 is intentionally not a multi-source fusion release.

It should not implement:

- Complex one-asset-many-device telemetry fusion.
- Primary/backup tracker selection policies.
- Multi-device conflict resolution.
- Full video live view or playback.
- Full gateway operations console.
- Large reporting or BI dashboards.
- Kafka, NATS, Flink, or other heavy infrastructure.
- Multi-tenant management backend.

The data model can continue to preserve extension points for multiple bindings, but v1.7 implementation should optimize for the common single bound device path.

## 4. Recommended Product Name

English:

> Product Runtime v1.7: Single-Device Asset Runtime Closure

Chinese:

> v1.7 单设备资产运行闭环

## 5. Core Scenario

The v1.7 happy path is:

```mermaid
flowchart LR
  Device["IoT 主设备<br/>GPS / MDVR / Dashcam"] --> Ingest["Telemetry / Event Ingest"]
  Ingest --> Snapshot["Asset State Snapshot"]
  Snapshot --> Map["实时地图"]
  Snapshot --> Asset["资产详情"]
  Snapshot --> Track["历史轨迹"]
  Ingest --> Event["事件 / 告警"]
  Event --> Alert["告警详情与处置"]
  Device --> DeviceDetail["设备详情"]
  Asset <--> DeviceDetail
  Alert --> Asset
  Alert --> DeviceDetail
  Alert --> Track
```

The operator should be able to answer:

- Is the asset online?
- Which device is bound to it?
- When did the device last report?
- When was the last valid position generated?
- Is the displayed asset state fresh or stale?
- What recent alerts/events explain the asset state?
- Can I jump from map to asset, from asset to device, from alert to track, and back?

## 6. Scope

### 6.1 Device Runtime State

v1.7 should make device runtime state more visible and consistent.

Target fields and concepts:

- `online` / `offline` / `unknown`
- heartbeat timeout or no recent report
- last telemetry timestamp
- last received timestamp
- last position timestamp
- data delay
- linked asset summary
- latest protocol or identity hint where available

The same runtime meaning should appear consistently in:

- Device list
- Device detail
- Asset detail
- Map popup or drawer
- Alert detail context

### 6.2 Asset State Snapshot Explainability

Asset state snapshots already support map and list experiences. v1.7 should make them explainable to the operator.

The asset state surface should show:

- Current position, if known.
- Speed, heading, and ignition/status fields when present.
- Bound device that produced the state.
- Last update time.
- Fresh/stale indicator.
- Reason when state is stale or missing.

This does not require complex fusion. For v1.7, the state source is the asset's bound device.

### 6.3 Asset Detail Runtime Panel

Asset detail should become the main operational view for a single asset.

Recommended sections:

- Profile: code, name, type, organization.
- Current state: online/offline, position, speed, heading, last update.
- Bound device: device name, type/model/protocol, status, last report.
- Recent telemetry: compact latest fields.
- Recent alerts/events: active and recent closed/acknowledged alerts.
- Quick links: map, track history, device detail, alert center filtered by asset.

This should stay compact and operational, not become a full dashboard.

### 6.4 Device Detail Runtime Panel

Device detail should explain what the device is doing for the platform.

Recommended sections:

- Device profile.
- Bound asset.
- Runtime status.
- Latest telemetry summary.
- Recent events/alerts produced by this device.
- Identities and protocol hints.
- Lightweight diagnostics:
  - last seen
  - last valid position
  - stale reason
  - telemetry count or latest sample availability

### 6.5 Map and Navigation Closure

Map should continue to be a high-frequency operational entry.

v1.7 should improve linkage rather than redesign the whole map:

- Asset popup/drawer shows asset state and bound device status.
- Asset popup links to asset detail.
- Asset detail links back to map focused on asset.
- Asset detail links to track history with `asset_id`.
- Alert detail links to map and track history with enough context.

### 6.6 Alert Context Continuation

v1.6 completed alert disposition workflow. v1.7 should strengthen context around alert source and asset runtime state.

Alert detail should make clearer:

- Triggering asset.
- Triggering device.
- Alert position or nearest known asset position.
- Asset state at or near alert time, if available.
- Current asset/device state for comparison.
- Links to asset, device, track history, and map.

No new workflow state is required for v1.7.

## 7. Deferred Multi-Device Policy

The system should not forget that multi-device assets exist. It should simply avoid implementing full policy now.

Recommended v1.7 stance:

- Keep existing asset-device binding model.
- Allow multiple bindings in the schema and APIs if already supported.
- Prefer the first/current active bound device in runtime surfaces.
- Do not implement configurable primary/backup/fusion policies.
- Document that multi-device source policy is a later runtime milestone.

Possible future milestone:

```mermaid
flowchart TD
  V17["v1.7 单设备资产运行闭环"] --> V18["v1.8 视频 / 多媒体证据 MVP 或网关运营"]
  V17 --> V19["后续：Telemetry Source Policy"]
  V19 --> Multi["一资产多设备<br/>主备定位 / 冲突检测 / 数据质量评分"]
```

## 8. Data And API Direction

v1.7 should prefer extending existing repository and handler patterns over creating new services.

Likely API improvements:

- Asset detail response includes runtime state and bound device runtime summary.
- Device detail response includes bound asset and latest telemetry/runtime summary.
- Map asset response includes bound device status and last update metadata.
- Alert detail response includes clearer source device and asset runtime context.

List APIs should continue to use v1.5 Resource Workspace contract where applicable:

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

No new infrastructure is required.

## 9. Web Direction

v1.7 should refine existing pages rather than add a new large module.

Primary pages:

- Assets
- Asset detail
- Devices
- Device detail
- Map
- Track history
- Alerts / alert detail

Recommended UX principle:

> Every runtime surface should answer "what is this asset/device doing now, how fresh is the data, and where can I go next?"

## 10. Demo Seed Direction

Demo data should support manual acceptance without needing a reset.

Recommended demo baseline:

- `沪A1002` remains the main demo asset.
- It has one primary MDVR or GPS-like device for v1.7 runtime closure.
- It has recent telemetry enough to show fresh/stale behavior.
- It has recent alerts/events to show alert context.
- Existing multi-component MDVR demo remains useful, but multi-device source fusion is not required.

If additional seed data is needed, keep it small and explainable.

## 11. Testing And Verification

v1.7 should follow the same release discipline as v1.5 and v1.6:

- Docker-first backend verification.
- Focused Web unit tests.
- Web build.
- E2E for the main runtime path.
- Docker rebuild.
- Developer manual acceptance.
- Product owner manual acceptance.

Suggested E2E scenarios:

1. Open asset detail for `沪A1002`.
2. Confirm current runtime state and bound device summary are visible.
3. Jump to device detail and confirm bound asset and latest telemetry summary.
4. Jump to map focused on the asset.
5. Jump to track history with the asset selected.
6. Open an alert detail and confirm asset/device/runtime context links.

## 12. Acceptance Criteria

v1.7 is complete when:

- Asset detail clearly shows current state and bound device runtime summary.
- Device detail clearly shows bound asset, latest telemetry, and runtime status.
- Map popup/drawer shows asset state and bound device status.
- Alert detail includes stronger asset/device/source context.
- Navigation across asset, device, map, track, and alert pages is smooth.
- Fresh/stale state is visible where relevant.
- No complex multi-device source policy is implemented.
- Docker demo can be manually verified without local Go.
- Status document records automated and manual verification.

## 13. Risks

### 13.1 Page Scope Creep

Asset and device detail pages can easily become mini dashboards. Keep v1.7 focused on runtime closure and navigation.

### 13.2 Ambiguous Fresh/Stale Semantics

Fresh/stale must be simple and explainable. A practical first version can use recent telemetry age thresholds and missing position checks.

### 13.3 Demo Database Statefulness

As seen in v1.6, local demo data can change during manual tests. E2E should avoid depending on one exact mutable state unless the test seeds or resets that state.

## 14. Conclusion

v1.7 should not chase the rarer one-asset-many-device policy too early. The better next step is to make the mainstream one-asset-one-device path operationally complete.

This keeps OpenFMS grounded in real usage:

- Most assets have one primary device.
- Operators need reliable current state before advanced fusion.
- Existing map, asset, device, track, and alert pages become a coherent product loop.
- Future multi-device, video, and gateway operations work will have a stronger runtime foundation.
