# Product Runtime v1.3 Task 1 Contract Calibration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Align Product Runtime v1.3 API, UX, and lightweight schema contracts before implementing track playback, map provider management, and notification runtime.

**Architecture:** This task is documentation-only. It updates existing product contracts so later implementation tasks have stable boundaries: track playback continues to use existing track APIs, map provider management extends existing map settings contracts, and notification runtime adds a simple database-backed record model without external delivery systems.

**Tech Stack:** Markdown documentation, existing OpenFMS API contract, existing UX baseline, PostgreSQL schema documentation conventions.

---

## 1. Source Documents

- `docs/product-runtime-v1.3-plan.md`
- `docs/api-contract-v1.md`
- `docs/product-workspace-ux-baseline-v1.md`
- `docs/data-model-schema-v1.md`
- `docs/telemetry-event-pipeline-blueprint-v1.md`
- `docs/web-platform-blueprint-v1.md`

## 2. File Map

- Modify: `docs/api-contract-v1.md`
  - Add Product Runtime v1.3 track playback contract notes.
  - Expand map settings contract with map provider management endpoint shapes.
  - Add notification runtime MVP endpoints and response shapes.
- Modify: `docs/product-workspace-ux-baseline-v1.md`
  - Update Track History workflow to include playback.
  - Add map provider management workflow.
  - Add notification center workflow and UI states.
  - Update API field needs for v1.3.
- Modify: `docs/data-model-schema-v1.md`
  - Add a focused v1.3 addendum for `notification_records`, explicitly marked as Product Runtime v1.3 lightweight runtime support.
- Modify: `docs/product-runtime-v1.3-plan.md`
  - Change Task 1 deliverables from "if implementation will add `notification_records`" to "document `notification_records` addendum".

No code, migrations, or runtime behavior should be changed in Task 1.

## 3. Implementation Tasks

### Task 1.1: Update API Contract For Track Playback

**Files:**
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Open the current track contract**

Read the existing sections:

```bash
sed -n '629,670p' docs/api-contract-v1.md
sed -n '1076,1118p' docs/api-contract-v1.md
```

Expected: existing `GET /assets/{id}/track` contract and `Track Response` section are visible.

- [ ] **Step 2: Update `GET /assets/{id}/track` response example**

In `docs/api-contract-v1.md`, update the P0 runtime response item under `### 7.4 GET /assets/{id}/track` so it includes optional v1.3 playback fields.

Use this complete JSON example:

```json
{
  "ts": "2026-07-05T10:30:00+08:00",
  "device_id": "013800001001",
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
  "ignition": true,
  "quality": {
    "source": "telemetry_observations",
    "late": false
  }
}
```

- [ ] **Step 3: Add v1.3 playback rules under `Track Response`**

Under `### 15.3 Track Response`, after the existing JSON block, add:

```markdown
Product Runtime v1.3 playback rules:

- Track playback consumes the same ordered `points` array; no separate playback endpoint is required for v1.3.
- Points must be sorted by `ts ASC` before the Web starts playback.
- Web should use `display_position` only when its coordinate system matches `/map-settings.display_coord_system`; otherwise it falls back to `position`.
- `speed`, `heading`, `ignition`, `device_id`, and `quality` are optional but should be preserved when available for the current point summary.
- v1.3 does not require stop detection, trip segmentation, event markers, media linkage, or export fields.
```

- [ ] **Step 4: Verify track contract text**

Run:

```bash
rg -n "Product Runtime v1.3 playback rules|display_position|quality|stop detection" docs/api-contract-v1.md
```

Expected: the new playback rules and fields are present.

### Task 1.2: Add Map Provider Management Contract

**Files:**
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Open current map settings contract**

Run:

```bash
sed -n '1568,1628p' docs/api-contract-v1.md
```

Expected: `### 23.2 GET /map-settings` is visible.

- [ ] **Step 2: Add map provider management endpoints**

In `docs/api-contract-v1.md`, update the dictionary/config endpoint table to include:

```markdown
| GET | `/map-providers` | `dictionary:read` | 地图供应商配置列表 |
| POST | `/map-providers` | `dictionary:write` | 创建地图供应商配置 |
| PUT | `/map-providers/{id}` | `dictionary:write` | 更新地图供应商配置 |
| POST | `/map-providers/{id}/set-default` | `dictionary:write` | 设置默认地图供应商 |
```

- [ ] **Step 3: Add `GET /map-providers` section**

After `### 23.2 GET /map-settings`, add:

```markdown
### 23.3 Map Provider Management

Product Runtime v1.3 adds a management contract for self-hosted deployments to view and switch provider configuration without code changes. OSM/WGS84 remains the default no-credential provider.

`GET /map-providers` response:

```json
{
  "data": [
    {
      "id": "provider-uuid",
      "code": "osm",
      "name": "OpenStreetMap",
      "provider_type": "raster",
      "enabled": true,
      "is_default": true,
      "style_url": null,
      "tile_url_template": "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
      "display_coord_system": "wgs84",
      "attribution": "OpenStreetMap contributors",
      "requires_coordinate_correction": false,
      "metadata": {}
    }
  ]
}
```
```

Then add:

```markdown
`POST /map-providers` and `PUT /map-providers/{id}` request:

```json
{
  "code": "amap",
  "name": "AMap",
  "provider_type": "raster",
  "enabled": false,
  "style_url": null,
  "tile_url_template": "",
  "display_coord_system": "gcj02",
  "attribution": "AMap",
  "requires_coordinate_correction": true,
  "metadata": {
    "credential_required": true
  }
}
```
```

Then add:

```markdown
Rules:

- `osm` with `wgs84` must remain available as the default Docker demo provider.
- China-oriented providers such as AMap and Tencent use `gcj02`; Baidu uses `bd09`.
- Credential fields should not be exposed back to the Web in plain text.
- A disabled provider cannot be selected as default.
- If a provider requires corrected display coordinates and the selected asset only has raw WGS84, the Web should show a coordinate warning rather than silently drawing incorrect points.
- v1.3 does not require SDK-backed AMap/Tencent/Baidu integration.
```

- [ ] **Step 4: Verify map provider contract text**

Run:

```bash
rg -n "map-providers|Map Provider Management|credential_required|disabled provider|SDK-backed" docs/api-contract-v1.md
```

Expected: endpoint table rows and new section are present.

### Task 1.3: Add Notification Runtime API Contract

**Files:**
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Open alert rules and WebSocket areas**

Run:

```bash
sed -n '1220,1340p' docs/api-contract-v1.md
sed -n '1628,1688p' docs/api-contract-v1.md
```

Expected: alert rule notification metadata and WebSocket message sections are visible.

- [ ] **Step 2: Add notification endpoints to top-level resource list**

Find the resource overview table near the top of `docs/api-contract-v1.md`. Add a row:

```markdown
| 通知 | `/notifications`、`/notifications/unread-count` |
```

- [ ] **Step 3: Add notification runtime section**

Insert a new section before `## 24. WebSocket`. Because the current `## 24. WebSocket` follows map settings, add:

```markdown
## 24. Notifications

Product Runtime v1.3 adds a lightweight in-app notification runtime. It consumes alert lifecycle changes and `alert_rules.metadata.notifications`, records notification candidates in the database, and exposes them to Web users. It does not send real email or SMS in v1.3.

### 24.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/notifications` | `alert:read` | 当前用户可见通知列表 |
| GET | `/notifications/unread-count` | `alert:read` | 当前用户未读通知数 |
| PATCH | `/notifications/{id}/read` | `alert:read` | 标记单条通知已读 |
| PATCH | `/notifications/read-all` | `alert:read` | 标记当前可见通知已读 |

### 24.2 Notification Record Response

```json
{
  "id": "notification-uuid",
  "tenant_id": "tenant-uuid",
  "alert_id": "alert-uuid",
  "rule_id": "rule-uuid",
  "channel": "web",
  "status": "pending",
  "title": "Overspeed alert",
  "body": "沪A1002 triggered overspeed",
  "payload": {
    "alert_type": "overspeed",
    "severity": "warning",
    "web_sound": true
  },
  "created_at": "2026-07-09T10:00:00Z",
  "delivered_at": null,
  "read_at": null
}
```

Rules:

- v1.3 supports in-app `web` records and Web sound intent.
- `email` and `sms` flags in `alert_rules.metadata.notifications` may create candidate records or remain visible intent, but v1.3 does not deliver through external providers.
- Notification visibility must follow tenant and organization scope rules for the related alert.
- Marking notifications as read must not change alert lifecycle state.
- No Kafka/NATS/Pulsar, external queue, SMTP, or SMS gateway is required.
```

- [ ] **Step 4: Renumber WebSocket heading**

Change the existing `## 24. WebSocket` to:

```markdown
## 25. WebSocket
```

Change its child headings from `### 24.1` and `### 24.2` to:

```markdown
### 25.1 GET /ws
### 25.2 Message Types
```

- [ ] **Step 5: Add optional WebSocket notification message**

Under the WebSocket message examples, add:

```markdown
Notification message:

```json
{
  "type": "notification",
  "payload": {
    "id": "notification-uuid",
    "channel": "web",
    "status": "pending",
    "title": "Overspeed alert",
    "alert_id": "alert-uuid",
    "web_sound": true
  }
}
```

WebSocket notification delivery is optional for v1.3; polling `/notifications/unread-count` and `/notifications` is sufficient for the MVP.
```

- [ ] **Step 6: Verify notification contract text**

Run:

```bash
rg -n "## 24. Notifications|/notifications|Notification Record Response|## 25. WebSocket|web_sound|SMTP|SMS gateway" docs/api-contract-v1.md
```

Expected: notification section, renumbered WebSocket section, and no-external-delivery rule are present.

### Task 1.4: Update UX Baseline

**Files:**
- Modify: `docs/product-workspace-ux-baseline-v1.md`

- [ ] **Step 1: Update Page Map**

In `## 3. Page Map`, replace the Track History line with:

```markdown
- Track History: asset selector, time range, track point count, map track line, playback controls, timeline, current point summary, track table, and asset detail return path.
```

Add these lines near Alert Rules and Accounts And Roles:

```markdown
- Map Provider Settings: current provider, coordinate system, provider list, default provider selection, and coordinate warning.
- Notifications: unread count, recent alert notifications, mark as read, and alert detail jump.
```

- [ ] **Step 2: Replace Query Track History workflow**

Replace `### 4.4 Query Track History` with:

```markdown
### 4.4 Query And Replay Track History

1. User opens Track History from Asset Detail or navigation.
2. User selects an asset and time range.
3. User runs the query.
4. User reviews map track line, start marker, end marker, and point count.
5. User plays, pauses, resets, changes speed, or drags the timeline.
6. User reviews current point time, position, display coordinate system, speed, heading, and source device.
7. User uses the point table for exact values and returns to Asset Detail when investigation is complete.
```

- [ ] **Step 3: Add notification workflow**

After `### 4.5 Configure Alert Policies`, add:

```markdown
### 4.6 Review Notifications

1. User sees unread notification count in the top bar or workbench shell.
2. User opens Notifications.
3. User reviews alert-related notifications with severity, time, channel, and related asset or alert.
4. User opens the related alert detail when investigation is needed.
5. User marks one notification or all visible notifications as read.
6. If an alert policy has Web sound enabled, the Web may play a sound or show a sound-ready prompt, subject to browser autoplay limits.
```

- [ ] **Step 4: Renumber Configure Map Display**

Change `### 4.6 Configure Map Display` to:

```markdown
### 4.7 Configure Map Display
```

Then replace its workflow with:

```markdown
1. Tenant administrator opens Map Provider Settings.
2. User reviews current runtime provider, coordinate system, attribution, and credential/URL status.
3. User selects a configured provider as default.
4. User edits safe provider fields such as name, tile URL template, style URL, attribution, enabled state, and display coordinate system.
5. The map runtime continues to use `/api/map-settings`.
6. Map, track playback, and asset detail views show coordinate warnings when provider settings and available point coordinates do not match.
```

- [ ] **Step 5: Add notification UI states**

In `## 5. Common UI States`, add:

```markdown
- `unread`: show notification count and readable state without changing alert status.
- `sound_blocked`: show that browser autoplay rules require user interaction before sound reminders can play.
```

- [ ] **Step 6: Update API Field Needs**

Replace `### 7.5 Track History` contents with:

```markdown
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
```

After `### 7.7 Map Settings`, add:

```markdown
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
```

- [ ] **Step 7: Verify UX baseline text**

Run:

```bash
rg -n "Query And Replay Track History|Review Notifications|Map Provider Settings|sound_blocked|Map Providers|Notifications" docs/product-workspace-ux-baseline-v1.md
```

Expected: all v1.3 UX sections are present.

### Task 1.5: Add Notification Records Schema Addendum

**Files:**
- Modify: `docs/data-model-schema-v1.md`

- [ ] **Step 1: Find current alert schema section**

Run:

```bash
sed -n '1001,1060p' docs/data-model-schema-v1.md
```

Expected: `alerts / alert_events` schema is visible.

- [ ] **Step 2: Insert notification_records addendum**

After the `alerts / alert_events` indexes block, add:

```markdown
### 9.5 notification_records

Product Runtime v1.3 adds a lightweight notification runtime for in-app alert notifications and Web sound intent. It is intentionally simple and database-backed; it does not require Kafka/NATS/Pulsar, SMTP, SMS gateways, or external delivery queues.

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 通知 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `account_id` | UUID | FK `accounts(id)` | 目标账号；P0 可为空表示租户级候选 |
| `alert_id` | UUID | FK `alerts(id)` | 关联告警 |
| `rule_id` | UUID | FK `alert_rules(id)` | 关联规则 |
| `channel` | VARCHAR(32) | NOT NULL, CHECK | `web` / `email` / `sms` |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `pending` / `delivered` / `read` / `skipped` / `failed` |
| `title` | VARCHAR(255) | NOT NULL | 标题 |
| `body` | TEXT |  | 内容 |
| `payload` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展载荷 |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 创建时间 |
| `delivered_at` | TIMESTAMPTZ |  | 应用内展示或候选投递时间 |
| `read_at` | TIMESTAMPTZ |  | 已读时间 |

索引：

```text
INDEX (tenant_id, account_id, status, created_at DESC) ON notification_records
INDEX (tenant_id, alert_id, created_at DESC) ON notification_records
INDEX (tenant_id, channel, status, created_at DESC) ON notification_records
```

设计说明：

- v1.3 只要求 `web` 应用内通知和 Web sound intent 可用。
- `email` 和 `sms` 可记录为候选或意图，不要求真实外部投递。
- 通知可见性仍由关联告警的 tenant 和 organization scope 控制。
- 标记通知已读不改变 `alerts.status` 或 `alert_events` 生命周期。
```

- [ ] **Step 3: Verify schema addendum text**

Run:

```bash
rg -n "notification_records|Product Runtime v1.3 adds a lightweight notification runtime|SMTP|标记通知已读" docs/data-model-schema-v1.md
```

Expected: schema addendum and simplicity constraints are present.

### Task 1.6: Update v1.3 Plan Task 1 Deliverables

**Files:**
- Modify: `docs/product-runtime-v1.3-plan.md`

- [ ] **Step 1: Replace Task 1 deliverable wording**

In `docs/product-runtime-v1.3-plan.md`, under `### Task 1: v1.3 Design And Contract Calibration`, replace:

```markdown
- If implementation will add `notification_records`, document the table in a focused migration note or schema addendum before coding.
```

with:

```markdown
- Document the lightweight `notification_records` table in `docs/data-model-schema-v1.md` as a Product Runtime v1.3 schema addendum before coding.
```

- [ ] **Step 2: Update Task 1 commit command**

Replace the command block with:

```bash
git add docs/api-contract-v1.md docs/product-workspace-ux-baseline-v1.md docs/data-model-schema-v1.md docs/product-runtime-v1.3-plan.md
git commit -m "docs: calibrate product runtime v1.3 contracts"
```

- [ ] **Step 3: Verify v1.3 plan update**

Run:

```bash
rg -n "notification_records|calibrate product runtime v1.3 contracts|schema addendum" docs/product-runtime-v1.3-plan.md
```

Expected: Task 1 deliverables and commit command reflect schema addendum work.

### Task 1.7: Final Documentation Verification And Commit

**Files:**
- Verify: `docs/api-contract-v1.md`
- Verify: `docs/product-workspace-ux-baseline-v1.md`
- Verify: `docs/data-model-schema-v1.md`
- Verify: `docs/product-runtime-v1.3-plan.md`

- [ ] **Step 1: Run markdown/content scans**

Run:

```bash
rg -n "TODO|TBD|待定|Kafka|NATS|Pulsar|SMTP|SMS gateway|notification_records|map-providers|Track playback|Query And Replay" docs/api-contract-v1.md docs/product-workspace-ux-baseline-v1.md docs/data-model-schema-v1.md docs/product-runtime-v1.3-plan.md
```

Expected:

- No TODO/TBD/待定 matches.
- Kafka/NATS/Pulsar, SMTP, and SMS gateway only appear in "not required" or "no external delivery" contexts.
- v1.3 contract terms are present.

- [ ] **Step 2: Run whitespace check**

Run:

```bash
git diff --check
```

Expected: no output.

- [ ] **Step 3: Review diff**

Run:

```bash
git diff -- docs/api-contract-v1.md docs/product-workspace-ux-baseline-v1.md docs/data-model-schema-v1.md docs/product-runtime-v1.3-plan.md
```

Expected:

- Only documentation contract changes are present.
- No code, migration, or web runtime files are modified.

- [ ] **Step 4: Commit Task 1**

Run:

```bash
git add docs/api-contract-v1.md docs/product-workspace-ux-baseline-v1.md docs/data-model-schema-v1.md docs/product-runtime-v1.3-plan.md
git commit -m "docs: calibrate product runtime v1.3 contracts"
```

Expected: one documentation commit on `codex/product-runtime-v1.3`.

## 4. Execution Notes

- This plan intentionally does not implement runtime behavior.
- If an implementer discovers that an endpoint already exists under a different path, update the contract to match the existing simpler path rather than adding a duplicate.
- If `notification_records` conflicts with an existing future schema, keep v1.3 naming lightweight and document any rename before writing migration code.
- Do not push the branch unless explicitly instructed.

## 5. Handoff

Plan complete and saved to `docs/superpowers/plans/2026-07-09-product-runtime-v1.3-task1-contracts.md`.

Two execution options:

1. **Subagent-Driven (recommended)** - dispatch a fresh subagent for Task 1, then review and commit.
2. **Inline Execution** - execute Task 1 in this session using the checklist above.
