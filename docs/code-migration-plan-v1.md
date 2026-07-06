# OpenFMS Code Migration Plan v1

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task.
> Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 gateway、repository、API handler 和 web 从旧 MVP 表模型切换到 OpenFMS 目标
DDL Phase A schema。

**Architecture:** 代码不再向旧 `vehicles/fleets/devices/telemetry/alerts/geofences` 表写入。
外部业务语言可以继续保留“车辆”“车队”，但 repository 内部必须映射到
`assets(vehicle)` 与 `organizations(type = fleet)`。gateway ingest 先解析
`device_identities`，正式设备写 `telemetry_observations` 和状态快照，未知设备写治理表。

**Tech Stack:** Go 1.26, PostgreSQL 16, TimescaleDB, PostGIS, Redis, chi, React 18, Vite,
Vitest, Playwright.

---

## 1. 总体边界

### 1.1 已完成前置

- `migrations/000008` 到 `000017` 已定义目标 schema。
- `docs/api-contract-v1.md` 已定义目标 API 契约。
- `docs/ddl-migration-status-v1.md` 已记录 DDL Phase A 状态。
- `000018_mvp_backfill_optional` 已跳过，旧数据回填已吸收到 `000008` 到 `000014`。

### 1.1.1 当前执行状态

截至 2026-07-06，本计划已经在本地分支 `codex-code-migration-v1` 执行到 Task 11，并通过
Docker runtime、Go 测试、Web 单测、Web build 和 Playwright E2E 验证。

| 范围 | 本地提交 | 状态 |
|---|---|---|
| Task 1-2 | `e2a221b` | 已完成，认证租户上下文与 fleet/organization wrapper 已切换 |
| Task 3-5 | `f2c75c5` | 已完成，资产、设备、telemetry 目标模型写入与查询已切换 |
| Task 6 | `01f299f` | 已完成，events/alerts 目标模型已切换 |
| Task 7 | `30e3bc1` | 已完成，geofence 目标模型已切换 |
| Task 8 | `f2aafb8` | 已完成，unknown device governance API 已加入 |
| Task 9 | `fae09b0` | 已完成，Web client types/API helper 已对齐目标模型 |
| Task 10 | `7017ce2` | 已完成，Web 页面已对齐目标模型 |
| Task 11 | `24aacd1` | 已完成，runtime E2E 验证通过 |

计划中的部分 commit 命令示例与实际提交拆分不完全一一对应；本节以本地 git 提交为准。

### 1.2 不做的事

- 不执行 `000019_drop_legacy_mvp_tables`。
- 不做旧表和新表长期双写。
- 不引入 RLS；P0 继续由 repository 显式 `tenant_id` 过滤。
- 不把 `legacy_devices/legacy_alerts/legacy_geofences` 当成新代码依赖。
- 不一次性实现 P1/P2 能力，例如完整路线规划、计费、复杂工单、AI 模型管理。

### 1.3 关键兼容策略

- JWT 中短期继续保留 `tenant_id` 字段名，但值应从旧 slug 迁移为 `tenants.id` UUID 字符串。
- `/vehicles` 可以暂时保留为车辆资产快捷 API，内部读写 `assets + vehicle_profiles`。
- `/fleets` 可以暂时保留为车队快捷 API，内部读写 `organizations(type = 'fleet')`。
- `/devices/{id}/location|track|stats` 可以暂时保留，内部查询目标 telemetry 和状态快照。
- API 响应可暴露 `asset_type`、`device_type`、`tenant_slug` 等展示字段，但 DB 写入使用真实 FK。

---

## 2. 文件结构目标

### 2.1 后端 repository

新增或重写：

- `internal/service/repository/tenant.go`
  - `TenantRepository`
  - slug -> UUID 解析
  - 默认租户查询

- `internal/service/repository/organization.go`
  - `OrganizationRepository`
  - 替代旧 `FleetRepository` 底层实现
  - 支持 `type = 'fleet'` 的快捷方法

- `internal/service/repository/asset.go`
  - `AssetRepository`
  - 车辆资产列表、创建、更新、删除
  - `vehicle_profiles` 联表

- `internal/service/repository/device.go`
  - 改为目标 `devices/device_models/device_identities/device_components`
  - `GetByDeviceID` 改为 identity resolver，不再查 `devices.imei`

- `internal/service/repository/binding.go`
  - `AssetDeviceBindingRepository`
  - 当前绑定、绑定历史、绑定/解绑

- `internal/service/repository/telemetry.go`
  - 改为 `telemetry_observations`
  - 插入时解析 tenant/device/asset context
  - 查询最新位置优先读 `asset_state_snapshots` 或 `device_state_snapshots`

- `internal/service/repository/event.go`
  - `EventRepository`
  - 告警、设备事件、ADAS/DMS 事件写入

- `internal/service/repository/alert.go`
  - 改为目标 `alerts + alert_events`
  - acknowledge 改为状态机事件

- `internal/service/repository/geofence.go`
  - 改为目标 `geofences + geofence_scopes`

- `internal/service/repository/unknown_device.go`
  - 未知设备 upsert
  - 未知设备观测写入
  - claim/ignore/block 的 P0 方法

保留但逐步空心化：

- `internal/service/repository/fleet.go`
  - 可以作为 `OrganizationRepository` 的兼容 wrapper。

- `internal/service/repository/vehicle.go`
  - 可以作为 `AssetRepository` 的车辆 wrapper。

### 2.2 后端服务

修改：

- `internal/service/auth/service.go`
  - 登录从 `accounts` 读取，兼容现有密码 hash。
  - token 中写入 `tenant_id = tenants.id`。

- `internal/service/auth/jwt.go`
  - 字段名可暂时不变，但语义改成 UUID。

- `internal/service/telemetry/ingest.go`
  - 消息处理不再把设备号归一化成 IMEI 后写旧 telemetry。
  - 通过 identity resolver 获取 device/asset context。
  - 未知设备写治理表。

- `internal/service/alert/engine.go`
  - 读取 telemetry 后写 `events + alerts + alert_events`。
  - 不再直接写旧 `alerts` 布尔 acknowledged 模型。

- `internal/service/ws/hub.go`
  - 发布给 web 的位置消息改为 asset/device 双 ID。

### 2.3 API handler/router

修改：

- `internal/api/router/router.go`
  - 增加目标 API 路由。
  - 保留 `/vehicles`、`/fleets` 快捷路由，内部切到新 repository。

- `internal/api/handler/device.go`
  - 设备列表返回模型、身份、能力和绑定资产摘要。
  - `GetLocation/GetTrack/GetStats` 查询目标 telemetry。

- `internal/api/handler/vehicle.go`
  - 车辆 handler 改为车辆资产 handler。
  - fleet handler 改为 organization fleet wrapper。

- `internal/api/handler/alert_geofence.go`
  - 告警状态机和目标围栏表。

- `internal/api/handler/response.go`
  - 新增目标 DTO，保留必要兼容字段。

新增：

- `internal/api/handler/organization.go`
- `internal/api/handler/asset.go`
- `internal/api/handler/unknown_device.go`
- `internal/api/handler/event.go`

### 2.4 Gateway

修改：

- `internal/gateway/server/server.go`
  - Redis telemetry payload 增加 `protocol`、`observed_device_id`、`received_at`、可选 `raw_message_id`。

- `internal/core/protocol/types.go`
  - `NormalizedTelemetry` 增加 `SensorPayload map[string]any`、`Quality map[string]any`。
  - 后续 MDVR 扩展字段、油位、门磁、ADAS/DMS 状态进入 `SensorPayload`。

- `internal/gateway/codec/*`
  - 现阶段只补字段透传，不重写协议解析大逻辑。

### 2.5 Web

修改：

- `web/src/api/client.ts`
  - API client 切到目标响应字段。

- `web/src/types/index.ts`
  - 增加 `Asset`、`VehicleAsset`、`Organization`、`DeviceIdentity`、
    `DeviceComponent`、`TelemetryObservation`、`AlertV1`。

- `web/src/pages/Devices.tsx`
  - 显示设备模型、协议提示、身份、绑定资产、状态。

- `web/src/pages/Vehicles.tsx`
  - 内部使用 vehicle asset。

- `web/src/pages/Fleets.tsx`
  - 内部使用 organizations type fleet。

- `web/src/pages/MapPage.tsx`
  - marker key 改为 `asset_id` 优先，保留 `device_id` fallback。
  - 位置优先显示 `display_position`，没有则显示 `position`。

- `web/src/pages/Alerts.tsx`
  - 状态从 `acknowledged` 布尔切到 `status`。

- `web/src/pages/Geofences.tsx`
  - 支持目标 geofence type/status/scope。

---

## 3. 实施任务

### Task 1: Tenant Context And Auth Target Schema

**Files:**

- Create: `internal/service/repository/tenant.go`
- Modify: `internal/service/repository/repositories.go`
- Modify: `internal/service/auth/service.go`
- Modify: `internal/service/auth/jwt.go`
- Test: `internal/service/repository/tenant_test.go`
- Test: `internal/service/auth/auth_test.go`

- [x] **Step 1: 写 tenant repository 单元测试**

测试目标：

```go
func TestTenantRepositoryGetBySlug(t *testing.T) {
	// Arrange: seed tenants(id, slug='default')
	// Act: repo.GetBySlug(ctx, "default")
	// Assert: returns UUID id and slug default
}
```

Run:

```bash
go test ./internal/service/repository -run TestTenantRepository -count=1
```

Expected: FAIL，因为 `TenantRepository` 尚不存在。

- [x] **Step 2: 实现 `TenantRepository`**

最低方法：

```go
type Tenant struct {
	ID              uuid.UUID
	Slug            string
	Name            string
	Status          string
	DefaultLocale   string
	DefaultTimezone string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TenantRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*Tenant, error)
	Default(ctx context.Context) (*Tenant, error)
}
```

查询必须只读 `tenants`。

- [x] **Step 3: 将 `Repositories` 增加 `Tenants`**

`NewRepositories(db)` 初始化 `NewTenantRepository(db)`。

- [x] **Step 4: 登录从 `accounts` 读取**

`auth.Service` 登录查询应改为：

```sql
SELECT
  account.id,
  account.username,
  account.password_hash,
  account.email,
  account.display_name,
  account.tenant_id,
  tenant.slug
FROM accounts account
JOIN tenants tenant ON tenant.id = account.tenant_id
WHERE account.username = $1
  AND account.status = 'active'
```

token 里 `Claims.TenantID` 存 UUID 字符串，必要时新增 `Claims.TenantSlug`。

- [x] **Step 5: 跑 auth 和 repository 测试**

Run:

```bash
go test ./internal/service/auth ./internal/service/repository -count=1
```

Expected: PASS。

- [x] **Step 6: Commit**

```bash
git add internal/service/repository/tenant.go internal/service/repository/repositories.go internal/service/auth/service.go internal/service/auth/jwt.go internal/service/repository/tenant_test.go internal/service/auth/auth_test.go
git commit -m "feat: switch auth tenant context to target schema"
```

### Task 2: Organizations And Fleet Wrapper

**Files:**

- Create: `internal/service/repository/organization.go`
- Modify: `internal/service/repository/fleet.go`
- Modify: `internal/service/repository/repositories.go`
- Modify: `internal/api/handler/vehicle.go`
- Modify: `internal/api/handler/response.go`
- Test: `internal/service/repository/organization_test.go`
- Test: `internal/api/handler/fleet_test.go`

- [x] **Step 1: 写 organization/fleet repository 测试**

测试目标：

```go
func TestOrganizationRepositoryListFleets(t *testing.T) {
	// Arrange: tenants + organizations(root + fleet)
	// Act: repo.ListFleets(ctx, tenantUUID)
	// Assert: only type='fleet' organizations returned
}
```

Run:

```bash
go test ./internal/service/repository -run 'TestOrganization|TestFleet' -count=1
```

Expected: FAIL。

- [x] **Step 2: 实现目标 `OrganizationRepository`**

最低方法：

```go
type Organization struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	ParentID  *uuid.UUID
	Name      string
	Code      string
	Type      string
	Status    string
	Path      string
	Depth     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OrganizationRepository interface {
	List(ctx context.Context, tenantID uuid.UUID, orgType *string) ([]*Organization, error)
	ListFleets(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error)
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*Organization, error)
	CreateFleet(ctx context.Context, org *Organization) error
	UpdateFleet(ctx context.Context, org *Organization) error
	DeleteFleet(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error
}
```

`CreateFleet` 默认 parent 为 root org，`path = parent.path || '/' || code`。

- [x] **Step 3: 让旧 `FleetRepository` 变成 wrapper**

保留 handler 当前类型时，`FleetRepository` 可内部调用 `OrganizationRepository`，但 SQL 不得访问
旧 `fleets` 表。

- [x] **Step 4: 更新 fleet handler 响应**

`/fleets` 响应可继续返回：

```json
{
  "id": "...",
  "name": "上海城市配送车队",
  "description": "",
  "tenant_id": "...",
  "code": "fleet-...",
  "path": "/root/fleet-..."
}
```

- [x] **Step 5: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run 'TestOrganization|TestFleet' -count=1
```

Expected: PASS。

- [x] **Step 6: Commit**

```bash
git add internal/service/repository/organization.go internal/service/repository/fleet.go internal/service/repository/repositories.go internal/api/handler/vehicle.go internal/api/handler/response.go internal/service/repository/organization_test.go internal/api/handler/fleet_test.go
git commit -m "feat: map fleets to organizations"
```

### Task 3: Assets And Vehicle Wrapper

**Files:**

- Create: `internal/service/repository/asset.go`
- Modify: `internal/service/repository/vehicle.go`
- Modify: `internal/service/repository/repositories.go`
- Modify: `internal/api/handler/vehicle.go`
- Modify: `internal/api/handler/response.go`
- Test: `internal/service/repository/asset_test.go`
- Test: `internal/api/handler/vehicle_test.go`

- [x] **Step 1: 写 vehicle asset repository 测试**

测试目标：

```go
func TestAssetRepositoryListVehicles(t *testing.T) {
	// Arrange: tenants, asset_types(vehicle), organizations(fleet), assets, vehicle_profiles
	// Act: repo.ListVehicles(ctx, tenantUUID, fleetID)
	// Assert: returns plate_no/model from vehicle_profiles and fleet org id from assets.org_id
}
```

Run:

```bash
go test ./internal/service/repository -run 'TestAsset|TestVehicle' -count=1
```

Expected: FAIL。

- [x] **Step 2: 实现 `AssetRepository`**

最低车辆视图：

```go
type VehicleAsset struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	OrgID           *uuid.UUID
	Code            string
	Name            string
	Status          string
	LifecycleStatus string
	PlateNo         string
	VIN             string
	Brand           string
	Model           string
	Color           string
	CurrentDeviceID *uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
```

列表 SQL 必须 join：

```sql
assets a
JOIN asset_types at ON at.id = a.asset_type_id AND at.code = 'vehicle'
LEFT JOIN vehicle_profiles vp ON vp.asset_id = a.id
LEFT JOIN asset_state_snapshots s ON s.asset_id = a.id
```

- [x] **Step 3: 让旧 `VehicleRepository` 变成 wrapper**

旧 handler 可继续传 `repository.Vehicle`，但 SQL 不得访问旧 `vehicles` 表。`device_id` 映射为
`asset_state_snapshots.current_device_id` 或当前 `asset_device_bindings`。

- [x] **Step 4: 更新 create/update/delete**

创建车辆：

- 插入 `assets(asset_type_id = vehicle, org_id = fleet_id, code, name)`。
- 插入 `vehicle_profiles(asset_id, plate_no, model, ...)`。
- 如果请求带 `device_id`，插入 `asset_device_bindings(binding_role='primary_tracker')`。

删除车辆：

- P0 使用软删除：`assets.status = 'archived'`、`assets.lifecycle_status = 'retired'`。
- 不删除历史 telemetry。

- [x] **Step 5: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run 'TestAsset|TestVehicle' -count=1
```

Expected: PASS。

- [x] **Step 6: Commit**

```bash
git add internal/service/repository/asset.go internal/service/repository/vehicle.go internal/service/repository/repositories.go internal/api/handler/vehicle.go internal/api/handler/response.go internal/service/repository/asset_test.go internal/api/handler/vehicle_test.go
git commit -m "feat: map vehicles to assets"
```

### Task 4: Devices, Identities, Components, And Bindings

**Files:**

- Create: `internal/service/repository/binding.go`
- Modify: `internal/service/repository/device.go`
- Modify: `internal/service/repository/repositories.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/response.go`
- Test: `internal/service/repository/device_test.go`
- Test: `internal/service/repository/binding_test.go`
- Test: `internal/api/handler/device_test.go`

- [x] **Step 1: 写 identity resolver 测试**

测试目标：

```go
func TestDeviceRepositoryResolveIdentity(t *testing.T) {
	// Arrange: tenant, device, device_identity(protocol='jtt808', identity_type='terminal_id')
	// Act: repo.ResolveIdentity(ctx, tenantID, "jtt808", "terminal_id", "013800001001")
	// Assert: returns device id and identity id
}
```

Run:

```bash
go test ./internal/service/repository -run 'TestDevice|TestBinding' -count=1
```

Expected: FAIL。

- [x] **Step 2: 重写 `DeviceRepository` 到目标表**

新核心类型：

```go
type Device struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	OrgID           *uuid.UUID
	VendorID        *uuid.UUID
	ModelID         *uuid.UUID
	ModelCode       string
	DeviceType      string
	Name            string
	SerialNo        string
	ProtocolHint    string
	Status          string
	LifecycleStatus string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type DeviceIdentity struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	DeviceID        uuid.UUID
	Protocol        string
	IdentityType    string
	RawValue        string
	NormalizedValue string
	Status          string
}
```

旧 `GetByDeviceID` 改为调用：

```go
ResolveIdentity(ctx, tenantID, protocol, identityType, rawValue)
```

P0 normalization：

- `phone/msisdn` 去左侧 `0`。
- `imei/terminal_id/client_id/vendor_device_id` trim 后原样。

- [x] **Step 3: 实现 `DeviceComponent` 查询**

用于 MDVR：

```go
ListComponents(ctx, tenantID, deviceID)
```

返回 camera/channel/sensor/algorithm。

- [x] **Step 4: 实现 `AssetDeviceBindingRepository`**

最低方法：

```go
GetActiveByDevice(ctx context.Context, tenantID, deviceID uuid.UUID, ts time.Time) (*AssetDeviceBinding, error)
GetActiveByAsset(ctx context.Context, tenantID, assetID uuid.UUID) ([]*AssetDeviceBinding, error)
Bind(ctx context.Context, binding *AssetDeviceBinding) error
End(ctx context.Context, tenantID, bindingID uuid.UUID, endedAt time.Time) error
```

- [x] **Step 5: 更新 `/devices` 响应**

设备列表至少返回：

```json
{
  "id": "...",
  "name": "沪A1002 MDVR 主机",
  "model_code": "demo-mdvr",
  "device_type": "mdvr",
  "protocol_hint": "jtt808",
  "status": "active",
  "lifecycle_status": "installed",
  "identities": [],
  "components": [],
  "bound_asset": { "id": "...", "name": "沪A1002" }
}
```

- [x] **Step 6: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run 'TestDevice|TestBinding' -count=1
```

Expected: PASS。

- [x] **Step 7: Commit**

```bash
git add internal/service/repository/device.go internal/service/repository/binding.go internal/service/repository/repositories.go internal/api/handler/device.go internal/api/handler/response.go internal/service/repository/device_test.go internal/service/repository/binding_test.go internal/api/handler/device_test.go
git commit -m "feat: use target device identities and bindings"
```

### Task 5: Telemetry Observations And State Snapshots

**Files:**

- Modify: `internal/core/protocol/types.go`
- Modify: `internal/service/repository/telemetry.go`
- Modify: `internal/service/telemetry/ingest.go`
- Modify: `internal/infra/redis/client.go`
- Modify: `internal/api/handler/device.go`
- Modify: `internal/api/handler/response.go`
- Test: `internal/service/repository/telemetry_test.go`
- Test: `internal/service/telemetry/ingest_test.go`
- Test: `internal/api/handler/device_telemetry_test.go`

- [x] **Step 1: 写 telemetry repository 插入测试**

测试目标：

```go
func TestTelemetryRepositoryInsertObservationUpdatesSnapshots(t *testing.T) {
	// Arrange: tenant, device identity, active asset binding
	// Act: repo.InsertObservation(ctx, observation)
	// Assert:
	//   telemetry_observations has geometry Point(lng lat)
	//   asset_state_snapshots.last_position updated
	//   device_state_snapshots.last_seen_at updated
}
```

Run:

```bash
go test ./internal/service/repository -run TestTelemetry -count=1
```

Expected: FAIL。

- [x] **Step 2: 扩展 `NormalizedTelemetry`**

新增字段：

```go
Protocol       string
ObservedDeviceID string
SensorPayload map[string]any
Quality       map[string]any
```

保持旧字段不删除。

- [x] **Step 3: 实现目标 telemetry 写入**

插入顺序：

1. 解析 `tenant_id` UUID。
2. 通过 `device_identities` 找 `device_id` 和 `identity_id`。
3. 找事件时间有效的 `asset_device_bindings`。
4. 插入 `telemetry_observations`。
5. upsert `asset_state_snapshots`。
6. upsert `device_state_snapshots`。

未知设备不得插入 `telemetry_observations`。

- [x] **Step 4: 查询改为目标表**

`GetLatestWithTenant`：

- 优先按 device 读 `telemetry_observations` 最新点。
- 或按 asset 读 `asset_state_snapshots`。

`GetTrackWithTenant`：

- 查询 `telemetry_observations`。
- 返回 `lat/lng` 可以来自列，也可以 `ST_Y(position)/ST_X(position)`。

`GetStatsWithTenant`：

- 里程优先 `MAX(odometer)-MIN(odometer)`。
- 告警数量查询目标 `alerts`。

- [x] **Step 5: ingest 处理未知设备**

如果 identity resolver 找不到：

- upsert `unknown_devices`。
- insert `unknown_device_observations`。
- 不写正式 telemetry。
- log 使用 `protocol/identity_type/raw_value/tenant_hint`。

- [x] **Step 6: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/service/telemetry ./internal/api/handler -run 'TestTelemetry|TestDeviceTelemetry' -count=1
```

Expected: PASS。

- [x] **Step 7: Commit**

```bash
git add internal/core/protocol/types.go internal/service/repository/telemetry.go internal/service/telemetry/ingest.go internal/infra/redis/client.go internal/api/handler/device.go internal/api/handler/response.go internal/service/repository/telemetry_test.go internal/service/telemetry/ingest_test.go internal/api/handler/device_telemetry_test.go
git commit -m "feat: write telemetry observations and snapshots"
```

### Task 6: Events And Alerts

**Files:**

- Create: `internal/service/repository/event.go`
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/alert/engine.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/response.go`
- Test: `internal/service/repository/event_test.go`
- Test: `internal/service/repository/alert_test.go`
- Test: `internal/service/alert/engine_test.go`
- Test: `internal/api/handler/alert_test.go`

- [x] **Step 1: 写目标告警状态机测试**

测试目标：

```go
func TestAlertRepositoryAcknowledgeCreatesAlertEvent(t *testing.T) {
	// Arrange: active alert in target alerts
	// Act: repo.Acknowledge(ctx, tenantID, alertID, accountID)
	// Assert:
	//   alerts.status = 'acknowledged'
	//   alerts.acknowledged_at is not null
	//   alert_events has event_type='acknowledged'
}
```

Run:

```bash
go test ./internal/service/repository ./internal/service/alert -run 'TestAlert|TestEvent' -count=1
```

Expected: FAIL。

- [x] **Step 2: 实现 `EventRepository`**

最低方法：

```go
Create(ctx context.Context, event *Event) error
List(ctx context.Context, tenantID uuid.UUID, filter EventFilter) ([]*Event, error)
```

- [x] **Step 3: 重写 `AlertRepository` 到目标表**

`List` 过滤：

- `tenant_id`
- `status`
- `device_id`
- `asset_id`
- `severity`

`Acknowledge`：

- `status = 'acknowledged'`
- 写 `alert_events(event_type='acknowledged')`

- [x] **Step 4: alert engine 写 target**

telemetry alarms 映射：

- `AlarmOverspeed` -> `event_type='overspeed'`
- `AlarmGeofenceEnter` -> `geofence_enter`
- `AlarmGeofenceExit` -> `geofence_exit`
- 其他 -> `device_fault` 或 `payload.alarm_type`

每次触发：

- insert `events`
- upsert/insert `alerts`
- insert `alert_events(triggered|repeated)`

- [x] **Step 5: handler 响应切换**

`acknowledged` 布尔兼容字段可由 `status == 'acknowledged'` 派生。

- [x] **Step 6: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/service/alert ./internal/api/handler -run 'TestAlert|TestEvent' -count=1
```

Expected: PASS。

- [x] **Step 7: Commit**

```bash
git add internal/service/repository/event.go internal/service/repository/alert.go internal/service/alert/engine.go internal/api/handler/alert_geofence.go internal/api/handler/response.go internal/service/repository/event_test.go internal/service/repository/alert_test.go internal/service/alert/engine_test.go internal/api/handler/alert_test.go
git commit -m "feat: use target events and alerts"
```

### Task 7: Geofences, Places, And Map Coordinates

**Files:**

- Modify: `internal/service/repository/geofence.go`
- Modify: `internal/api/handler/alert_geofence.go`
- Modify: `internal/api/handler/response.go`
- Test: `internal/service/repository/geofence_test.go`
- Test: `internal/api/handler/geofence_test.go`

- [x] **Step 1: 写目标 geofence repository 测试**

测试目标：

```go
func TestGeofenceRepositoryListTargetGeofences(t *testing.T) {
	// Arrange: tenants, geofences, geofence_scopes
	// Act: repo.List(ctx, tenantID)
	// Assert: returns geometry WKT/GeoJSON, type, status, scopes
}
```

Run:

```bash
go test ./internal/service/repository -run TestGeofence -count=1
```

Expected: FAIL。

- [x] **Step 2: 重写 geofence SQL**

必须访问目标：

```sql
geofences
geofence_scopes
```

不得访问 `legacy_geofences`。

- [x] **Step 3: 输出 display coordinate 约定**

API 返回：

```json
{
  "geometry": "...",
  "coord_system": "wgs84",
  "display_geometry": null,
  "display_coord_system": "gcj02"
}
```

P0 可以暂不做纠偏计算，但响应字段要稳定。

- [x] **Step 4: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run TestGeofence -count=1
```

Expected: PASS。

- [x] **Step 5: Commit**

```bash
git add internal/service/repository/geofence.go internal/api/handler/alert_geofence.go internal/api/handler/response.go internal/service/repository/geofence_test.go internal/api/handler/geofence_test.go
git commit -m "feat: use target geofence model"
```

### Task 8: Unknown Device Governance API

**Files:**

- Create: `internal/service/repository/unknown_device.go`
- Create: `internal/api/handler/unknown_device.go`
- Modify: `internal/service/repository/repositories.go`
- Modify: `internal/api/router/router.go`
- Test: `internal/service/repository/unknown_device_test.go`
- Test: `internal/api/handler/unknown_device_test.go`

- [x] **Step 1: 写 unknown device upsert 测试**

测试目标：

```go
func TestUnknownDeviceRepositoryUpsertIncrementsSeenCount(t *testing.T) {
	// Arrange: one unknown identity
	// Act: UpsertSeen twice
	// Assert: same unknown_devices row, seen_count = 2, two observations
}
```

Run:

```bash
go test ./internal/service/repository -run TestUnknownDevice -count=1
```

Expected: FAIL。

- [x] **Step 2: 实现 repository**

方法：

```go
UpsertSeen(ctx context.Context, seen UnknownDeviceSeen) (*UnknownDevice, error)
List(ctx context.Context, tenantHint *uuid.UUID, status *string) ([]*UnknownDevice, error)
Ignore(ctx context.Context, id uuid.UUID) error
Block(ctx context.Context, id uuid.UUID) error
Claim(ctx context.Context, id uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, actorID uuid.UUID) error
```

- [x] **Step 3: 实现 API**

路由：

- `GET /api/unknown-devices`
- `POST /api/unknown-devices/{id}/ignore`
- `POST /api/unknown-devices/{id}/block`
- `POST /api/unknown-devices/{id}/claim`

- [x] **Step 4: 跑测试**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run TestUnknownDevice -count=1
```

Expected: PASS。

- [x] **Step 5: Commit**

```bash
git add internal/service/repository/unknown_device.go internal/api/handler/unknown_device.go internal/service/repository/repositories.go internal/api/router/router.go internal/service/repository/unknown_device_test.go internal/api/handler/unknown_device_test.go
git commit -m "feat: add unknown device governance API"
```

### Task 9: Web Types And API Client

**Files:**

- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client.test.ts`
- Modify: `web/src/test/api/client-2.test.ts`

- [x] **Step 1: 更新类型测试**

当前 API client 测试会锁定旧路径和旧字段。先调整测试期望：

- `/vehicles` 仍可保留，但响应类型改为 `VehicleAsset`。
- `/fleets` 仍可保留，但响应类型改为 `OrganizationFleet`。
- `/devices` 返回 identities/components/bound_asset。
- telemetry 响应增加 `asset_id`、`position`、`display_position` 可选字段。

Run:

```bash
cd web
npm run test:unit -- src/test/api/client.test.ts src/test/api/client-2.test.ts
```

Expected: FAIL。

- [x] **Step 2: 更新 `types/index.ts`**

新增核心类型：

```ts
export interface OrganizationFleet { id: string; code: string; name: string; path: string; type: 'fleet' }
export interface VehicleAsset { id: string; code: string; name: string; plate_no?: string; fleet_id?: string | null }
export interface DeviceIdentity { id: string; protocol: string; identity_type: string; raw_value: string; status: string }
export interface DeviceComponent { id: string; component_type: string; channel_no?: string; name?: string; status: string }
export interface TelemetryObservation { device_id: string; asset_id?: string; ts: string; latitude: number; longitude: number }
```

- [x] **Step 3: 更新 API client**

保持现有函数名时，函数内部类型改为目标类型：

- `getVehicles(): VehicleAsset[]`
- `getFleets(): OrganizationFleet[]`
- `getDevices(): Device[]` 但 `Device` 类型升级
- `acknowledgeAlert()` 继续 `PATCH /alerts/:id/ack`

- [x] **Step 4: 跑 web API client 测试**

Run:

```bash
cd web
npm run test:unit -- src/test/api/client.test.ts src/test/api/client-2.test.ts
```

Expected: PASS。

- [x] **Step 5: Commit**

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/test/api/client.test.ts web/src/test/api/client-2.test.ts
git commit -m "feat: align web client types with target model"
```

### Task 10: Web Pages

**Files:**

- Modify: `web/src/pages/Devices.tsx`
- Modify: `web/src/pages/Vehicles.tsx`
- Modify: `web/src/pages/Fleets.tsx`
- Modify: `web/src/pages/MapPage.tsx`
- Modify: `web/src/pages/Alerts.tsx`
- Modify: `web/src/pages/Geofences.tsx`
- Modify: `web/src/test/pages/*.test.tsx`

- [x] **Step 1: 更新页面测试期望**

Run:

```bash
cd web
npm run test:unit -- src/test/pages
```

Expected: FAIL。

- [x] **Step 2: 更新页面字段**

页面映射：

- `Vehicles`：`plate_no/name/model/fleet_id/status/lifecycle_status`
- `Fleets`：`name/code/path/status`
- `Devices`：`name/model_code/device_type/protocol_hint/status/bound_asset`
- `MapPage`：marker key 使用 `asset_id ?? device_id`
- `Alerts`：`status/severity/type/title/triggered_at`
- `Geofences`：`type/status/scope`

- [x] **Step 3: 跑页面测试和 build**

Run:

```bash
cd web
npm run test:unit -- src/test/pages
npm run build
```

Expected: PASS。

- [x] **Step 4: Commit**

```bash
git add web/src/pages web/src/test/pages
git commit -m "feat: update web pages for target data model"
```

### Task 11: End-To-End Runtime Verification

**Files:**

- Modify: `web/e2e/*.spec.ts`
- Modify: `docs/testing.md`
- Modify: `docs/dev-environment.md`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/test/api/client.test.ts`
- Modify: `internal/service/repository/role.go`
- Add: `internal/service/repository/role_test.go`

- [x] **Step 1: 启动 Docker stack**

Run:

```bash
docker compose up -d --build
```

Expected:

- Postgres ready
- Redis ready
- Backend ready
- Web ready

- [x] **Step 2: 验证 migrations 到 `000017`**

Run:

```bash
docker compose exec postgres psql -U postgres -d openfms -c "SELECT COUNT(*) FROM telemetry_observations;"
```

Expected: query succeeds and count is greater than `0` for demo seed v2.

- [x] **Step 3: 更新 E2E 断言**

核心断言：

- 登录成功。
- 车辆页面显示 demo seed v2 的车辆资产。
- 设备页面显示 MDVR 及组件摘要。
- 地图页面显示 telemetry 点位。
- 告警页面可 acknowledge。
- 围栏页面显示目标 geofence。

- [x] **Step 4: 跑完整验证**

Run:

```bash
go test ./...
cd web
npm run test:unit
npm run build
npm run test:e2e
```

Expected: PASS。

- [x] **Step 5: Commit**

```bash
git add web/e2e docs/testing.md docs/dev-environment.md web/src/api/client.ts web/src/test/api/client.test.ts internal/service/repository/role.go internal/service/repository/role_test.go docs/code-migration-plan-v1.md
git commit -m "test: verify target data model runtime"
```

---

## 4. 验证矩阵

| Area | Command | Must Pass Before |
|---|---|---|
| Repository | `go test ./internal/service/repository -count=1` | handler 切换 |
| Auth | `go test ./internal/service/auth -count=1` | API smoke |
| Telemetry ingest | `go test ./internal/service/telemetry -count=1` | gateway smoke |
| Alert engine | `go test ./internal/service/alert -count=1` | alert API smoke |
| API handlers | `go test ./internal/api/handler -count=1` | web 切换 |
| Full Go | `go test ./...` | PR |
| Web unit | `cd web && npm run test:unit` | E2E |
| Web build | `cd web && npm run build` | E2E |
| E2E | `cd web && npm run test:e2e` | `000019` 评估 |

---

## 5. 迁移完成判定

满足以下条件后，才可以讨论 `000019_drop_legacy_mvp_tables`：

- `rg "FROM vehicles|INTO vehicles|UPDATE vehicles|DELETE FROM vehicles" internal` 无业务代码命中。
- `rg "FROM fleets|INTO fleets|UPDATE fleets|DELETE FROM fleets" internal` 无业务代码命中。
- `rg "FROM telemetry|INTO telemetry" internal` 无业务代码命中，除 migration 外。
- `rg "legacy_devices|legacy_alerts|legacy_geofences" internal` 无业务代码命中。
- gateway 对未知身份写 `unknown_devices`，不写正式 telemetry。
- demo seed v2 可驱动 web 主要页面。
- `go test ./...`、`npm run test:unit`、`npm run build`、`npm run test:e2e` 全部通过。
