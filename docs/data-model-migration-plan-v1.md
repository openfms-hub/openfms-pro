# OpenFMS 数据模型迁移计划 v1

本文档定义从当前单租户 MVP 数据库迁移到目标 OpenFMS 数据模型的实施计划。它承接：

- [OpenFMS 数据模型蓝图 v1](./data-model-blueprint-v1.md)
- [OpenFMS 数据模型 ERD v1](./data-model-erd-v1.md)
- [OpenFMS 数据库 Schema 设计 v1](./data-model-schema-v1.md)

本文档最初作为设计产物产出；截至 DDL Phase A 实施检查点，`000008` 到 `000017`
已按本文档落地为 SQL migration。本文档继续作为迁移批次、边界和后续代码改造的
依据。

---

## 1. 目标

本次迁移的目标不是在旧 `vehicles + fleets + telemetry(device_id string)` 模型上继续修补，而是让数据库、gateway、API 和 web 一步进入目标模型：

- `tenants.id UUID` 成为租户外键，`tenants.slug` 只做可读标识。
- `fleets` 迁移为 `organizations.type = 'fleet'`。
- `vehicles` 迁移为 `assets(asset_type = vehicle) + vehicle_profiles`。
- `devices.imei/phone/protocol` 拆分为 `devices + device_identities`。
- 资产设备关系改为 `asset_device_bindings` 历史绑定。
- telemetry 写入 `telemetry_observations`，使用 TimescaleDB hypertable 和 PostGIS 点位。
- 当前状态写入 `asset_state_snapshots` 和 `device_state_snapshots`。
- 告警从简单 acknowledged 布尔字段升级为 `alerts + alert_events + alert_rules`。
- demo 数据重建为 demo seed v2。

---

## 2. 现状约束

当前项目迁移机制：

- migration 文件位于 `migrations/`。
- 文件命名为 `000001_xxx.up.sql` 和 `000001_xxx.down.sql`。
- `internal/infra/db/migrate.go` 只自动执行 `.up.sql`。
- 已执行版本记录在 `schema_migrations(version, applied_at)`。
- migration 按数字版本递增执行。
- 当前最新版本是 `000007_tenant_query_indexes`。

当前已有表：

```text
devices
fleets
vehicles
users
roles
permissions
role_permissions
user_roles
geofences
alerts
telemetry
schema_migrations
```

当前已有核心问题：

- `tenant_id` 是字符串，例如 `default`。
- `devices.imei` 被当成主要设备身份。
- `vehicles.device_id` 是当前绑定关系，没有绑定历史。
- `fleets` 同时承担组织和运营分组语义。
- `telemetry.device_id` 是字符串设备号，不是 UUID FK。
- `telemetry` 没有资产快照、身份快照、PostGIS 点位和多坐标体系。
- `alerts` 缺少规则、生命周期事件和状态机。

---

## 3. 迁移策略

### 3.1 采用一步切换目标模型

已确认：旧 API 不做长期兼容层。

含义：

- 后端 repository/service 直接切换到目标表。
- API contract 以 `assets`、`organizations`、`devices`、`device-identities`、`asset-device-bindings`、`telemetry-observations`、`alerts` 为核心。
- web 可以继续显示“车辆”“车队”等业务语言，但数据来源应切换到 `assets(vehicle)` 和 `organizations(fleet)`。
- gateway ingest 必须通过 `device_identities` 解析设备，再通过 `asset_device_bindings` 解析资产。

### 3.2 开发环境优先支持重建

当前项目是 Docker 可运行 MVP/demo，尚未承载真实生产数据。P0 推荐优先保证“空库从 migration + seed v2 启动成功”。

建议：

- 本地开发和 demo 环境可以重建数据库。
- 迁移文件仍应尽量提供 down 文件，但 down 主要服务开发回滚，不承诺生产无损回滚。
- 对已有 MVP demo 数据，提供一次性 backfill migration 或 seed v2 重建路径。

### 3.3 旧表退场策略

为了降低一次 DDL 过大的风险，旧表不在第一批目标 schema migration 中立即删除。推荐分三步：

1. 新建目标表。
2. backfill 或 seed v2 写入目标表。
3. gateway/API/web 完成切换并通过验证后，再新增 cleanup migration 删除旧表。

旧表退场前，代码不得再写旧表。

---

## 4. Migration 批次设计

目标 migration 从当前最新版本之后开始，建议从 `000008` 起。

| 版本 | 名称 | 内容 | 风险 |
|---|---|---|---|
| `000008` | `tenant_org_core` | `pgcrypto`、`tenants`、`organizations`、`accounts`、权限 scope、`audit_logs` | 中 |
| `000009` | `asset_core` | `asset_types`、`assets`、`vehicle_profiles`、`asset_groups`、`asset_group_memberships` | 中 |
| `000010` | `device_core` | `device_vendors`、`device_models`、`devices` 目标字段、`device_identities`、`device_capabilities`、`device_components`、SIM | 高 |
| `000011` | `binding_state` | `asset_device_bindings`、`asset_state_snapshots`、`device_state_snapshots` | 中 |
| `000012` | `telemetry_observations` | `telemetry_observations` hypertable、`telemetry_raw_messages`、PostGIS/GiST/Timescale 索引 | 高 |
| `000013` | `events_alerts` | `event_types`、`events`、`alert_rules`、`alert_rule_scopes`、新 `alerts`、`alert_events` | 高 |
| `000014` | `geospatial_people_media_commands` | 围栏 scope、places、persons/drivers、media、commands | 中 |
| `000015` | `dictionaries_settings` | 字典、翻译、单位、地图配置 | 低 |
| `000016` | `unknown_device_governance` | `unknown_devices`、`unknown_device_observations` | 中 |
| `000017` | `demo_seed_v2` | 目标 schema 的 demo 种子数据 | 中 |
| `000018` | `mvp_backfill_optional` | 已跳过：旧 MVP 回填已吸收到 `000008` 到 `000014` | 中 |
| `000019` | `drop_legacy_mvp_tables` | 删除旧表或改名归档 | 高 |

说明：

- `000018_mvp_backfill_optional` 已跳过，不再新增重复 migration。旧 MVP 数据回填已随
  `000008` 到 `000014` 分批完成；目标 schema demo 数据由 `000017_demo_seed_v2` 重建。
- `000019_drop_legacy_mvp_tables` 必须等代码全部切新模型并通过 smoke/e2e 后执行。
- 如果需要保留旧表排障，可以先将旧表改名为 `legacy_*`，再在后续版本删除。

---

## 5. 各批次详细内容

### 5.1 000008 tenant_org_core

目标：

- 建立 UUID 租户体系。
- 建立组织树和 RBAC scope。
- 为后续所有业务表提供 FK 依赖。

新增/调整：

```text
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

tenants
organizations
accounts
roles_v2 或 roles 目标化
permissions 扩展
role_permissions 目标化
account_roles
audit_logs
```

建议：

- 因当前已有 `users`、`roles`、`permissions`、`role_permissions`，避免直接原地破坏。
- 可以新建 `accounts` 和 `account_roles`。
- `permissions` 如果字段兼容，可原地扩展；如果风险大，可先新建目标字段并 backfill。
- `roles` 可原地扩展为目标形态，或新建后迁移。P0 为了简单，可原地加 `code/name/tenant_uuid` 等字段后再清理旧字段。

默认数据：

```text
tenants:
  slug = default
  name = OpenFMS Demo

organizations:
  code = root
  path = /root
  type = company
```

验证：

```sql
SELECT id, slug FROM tenants WHERE slug = 'default';
SELECT id, path FROM organizations WHERE path = '/root';
```

### 5.2 000009 asset_core

目标：

- 创建资产中心，车辆只是资产类型之一。
- 当前车队语义进入组织树。

新增：

```text
asset_types
assets
vehicle_profiles
asset_groups
asset_group_memberships
```

默认数据：

```text
asset_types:
  vehicle
  vessel
  person
  pet
  drone
  equipment
```

从旧表映射：

| 旧表 | 新表 |
|---|---|
| `fleets` | `organizations(type = fleet)` |
| `vehicles` | `assets + vehicle_profiles` |

关键约束：

- `assets(tenant_id, code)` 唯一。
- `vehicle_profiles(asset_id)` 一对一。
- `vehicle_profiles(tenant_id, plate_no)` partial unique。

### 5.3 000010 device_core

目标：

- 设备主数据和设备身份分离。
- 为多协议、多身份、未知设备治理建立基础。
- 引入复合设备组件。

新增/目标化：

```text
device_vendors
device_models
devices
device_identities
device_capabilities
device_components
device_sessions
sims
device_sim_bindings
```

重要设计：

- 新目标 `devices.id` 为 UUID，`devices` 不再以 `imei` 为核心。
- `device_models.device_type` 是设备类型权威来源。
- `devices.protocol_hint` 表示当前预期协议。
- `device_identities(protocol, identity_type, normalized_value)` 用于接入匹配。
- `device_components` 表达 MDVR 下的摄像头、IO、串口传感器和算法模块。

从旧表映射：

| 旧字段 | 新表 |
|---|---|
| `devices.imei` | `device_identities(identity_type = imei)` |
| `devices.phone` | `device_identities(identity_type = phone/msisdn)` |
| `devices.protocol` | `devices.protocol_hint` + `device_identities.protocol` |

默认型号：

```text
vendor: demo
models:
  demo-jtt808-tracker      gps_tracker, protocols [jtt808]
  demo-teltonika-tracker   gps_tracker, protocols [teltonika_fmb]
  demo-mdvr                mdvr, protocols [jtt808, jtt1078]
```

### 5.4 000011 binding_state

目标：

- 资产设备绑定具备历史。
- 地图和列表读取状态快照，不扫 telemetry。

新增：

```text
asset_device_bindings
asset_state_snapshots
device_state_snapshots
```

从旧表映射：

| 旧字段 | 新表 |
|---|---|
| `vehicles.device_id` | `asset_device_bindings(binding_role = primary_tracker)` |
| `devices.status` | `device_state_snapshots.online_status` 或 `devices.status/lifecycle_status` |

关键约束：

- 同一资产同一时间只有一个 active `primary_tracker`。
- P0 默认同一设备同一时间只绑定一个主资产。

### 5.5 000012 telemetry_observations

目标：

- 替代旧 `telemetry`。
- 使用 TimescaleDB hypertable。
- 使用 PostGIS 点位。
- 支持中国地图坐标纠偏展示。

新增：

```text
telemetry_observations
telemetry_raw_messages
```

关键参数：

| 项 | 决策 |
|---|---|
| Hypertable time column | `ts` |
| Chunk interval | 1 天 |
| 去重基础 | `tenant_id + device_id + ts + ingest_seq` |
| 外部引用 | `observation_id UUID` |
| 原始坐标 | `position geometry(Point, 4326)` |
| 展示坐标 | `display_position geometry(Point, 4326)` |
| 坐标系 | `coord_system`、`display_coord_system` |
| 大原始报文 | 对象存储，DB 存 URI/hash/size |

Timescale 注意事项：

- hypertable 上 unique index 必须包含分区时间列 `ts`。
- `UNIQUE (tenant_id, device_id, ts, ingest_seq)` 可用于去重。
- `UNIQUE (tenant_id, observation_id, ts)` 可用于外部引用约束。

旧 telemetry 处理：

- 代码切换后不再写旧 `telemetry`。
- demo seed v2 直接写新表。
- 如需要保留旧 demo 轨迹，可在 `000018_mvp_backfill_optional` 中回填。

### 5.6 000013 events_alerts

目标：

- 事件和告警分离。
- 告警支持规则、生命周期和去重。

新增/目标化：

```text
event_types
events
alert_rules
alert_rule_scopes
alerts
alert_events
```

旧表冲突：

- 当前已有 `alerts` 表。
- 建议不要原地大改旧 `alerts`，因为字段语义差异较大。
- 推荐迁移时先将旧表改名为 `legacy_alerts`，再创建目标 `alerts`。

迁移策略：

1. 创建 `event_types` 和 `events`。
2. 将旧 `alerts` 改名为 `legacy_alerts`。
3. 创建目标 `alert_rules`、`alert_rule_scopes`、`alerts`、`alert_events`。
4. demo seed v2 直接写新告警模型。
5. 可选 backfill 将旧 alert 转为新 alert 和 alert_event。

### 5.7 000014 geospatial_people_media_commands

目标：

- 扩展当前 geofences。
- 建立司机、媒体和设备指令基础。

新增/目标化：

```text
geofence_scopes
places
persons
drivers
driver_asset_assignments
media_channels
media_objects
media_streams
commands
command_attempts
command_responses
```

旧 geofences：

- 当前 `geofences.geometry` 可保留。
- 需要把 `tenant_id VARCHAR` 迁移为 UUID。
- 如果原地修改风险较高，可新建目标 geofences 后回填，旧表改名 `legacy_geofences`。

### 5.8 000015 dictionaries_settings

目标：

- 支持系统字典 + 租户覆盖。
- 支持多语言、多单位、多地图。

新增：

```text
dictionaries
dictionary_items
translations
unit_preferences
map_providers
map_layers
tenant_map_settings
```

默认数据：

```text
dictionary:
  asset_status
  device_status
  alert_severity
  vehicle_fuel_type
  driver_license_class

map_providers:
  osm
  amap
  baidu
```

### 5.9 000016 unknown_device_governance

目标：

- 未知设备接入不污染正式 telemetry。
- 为设备认领、阻断和排障建立闭环。

新增：

```text
unknown_devices
unknown_device_observations
```

gateway 行为：

- 身份匹配失败时写 `unknown_devices`。
- 可保存短保留样本到 `unknown_device_observations`。
- 默认不写入正式 `telemetry_observations`。

### 5.10 000017 demo_seed_v2

目标：

- 直接基于目标 schema 生成可演示数据。
- 不依赖旧 `vehicles/fleets/telemetry`。

建议 seed 内容：

```text
tenant:
  default

organizations:
  OpenFMS Demo
  Shanghai Fleet
  Beijing Fleet

asset_types:
  vehicle
  drone
  equipment

device_vendors:
  demo
  teltonika

device_models:
  demo-jtt808-tracker
  demo-teltonika-fmb
  demo-mdvr

assets:
  DEMO-SH-001 vehicle
  DEMO-SH-002 vehicle
  DEMO-BJ-001 vehicle

devices:
  GPS tracker devices
  one MDVR example

device_identities:
  jtt808 terminal_id/phone
  teltonika imei

asset_device_bindings:
  primary_tracker
  video_device

device_components:
  MDVR CH1 front_camera
  MDVR CH2 cabin_camera
  MDVR DI1 door_open
  MDVR RS232-1 fuel_level
  MDVR ADAS
  MDVR DMS

telemetry_observations:
  recent positions with position/display_position
  sensor_payload examples

alerts:
  offline
  overspeed
  geofence

geofences:
  Shanghai demo area
```

### 5.11 000018 mvp_backfill_optional

状态：跳过。

目标：

- 如果本地已有旧 MVP 数据且不希望重建，可回填到目标 schema。
- 对 demo 环境不是必需。

实施结论：

- 不再创建独立 `000018_mvp_backfill_optional` migration。
- 旧 MVP 表到目标 schema 的回填已在前序 migration 中分批完成：
  - `fleets` -> `organizations(type = 'fleet')`：`000008_tenant_org_core`
  - `vehicles` -> `assets + vehicle_profiles`：`000009_asset_core`
  - `devices` -> `devices + device_identities`：`000010_device_core`
  - `vehicles.device_id` -> `asset_device_bindings`：`000011_binding_state`
  - `telemetry` -> `telemetry_observations`：`000012_telemetry_observations`
  - `alerts` 或 `legacy_alerts` -> `events + alerts + alert_events`：`000013_events_alerts`
  - `geofences` -> `geofences + geofence_scopes`：`000014_geospatial_people_media_commands`
- 如未来需要导入生产历史数据，应单独设计离线导入任务或 ETL，而不是复用
  `000018` 作为长期回填入口。

以下内容保留为历史设计记录：

回填原则：

- 只作为一次性迁移，不作为长期双写。
- 无法精确恢复的历史关系，使用保守默认值。
- 旧 telemetry 的 `lat/lng` 转为 `position = ST_SetSRID(ST_MakePoint(lng, lat), 4326)`。
- 旧 `tenant_id = 'default'` 映射到 `tenants.slug = 'default'` 的 UUID。

回填范围：

| 旧表 | 回填目标 |
|---|---|
| `fleets` | `organizations(type = fleet)` |
| `vehicles` | `assets + vehicle_profiles` |
| `devices` | `devices + device_identities` |
| `vehicles.device_id` | `asset_device_bindings` |
| `telemetry` | `telemetry_observations` |
| `alerts` 或 `legacy_alerts` | `alerts + alert_events` |
| `geofences` | `geofences + geofence_scopes` |

### 5.12 000019 drop_legacy_mvp_tables

目标：

- 完成旧模型退场。
- 防止后续开发误用旧表。

执行前置条件：

- 后端 repository 已不查询旧表。
- gateway 已不写旧 telemetry。
- web 已不请求旧 `vehicles/fleets` API。
- demo seed v2 可从空库启动。
- smoke/e2e 通过。

实际操作：

```text
DROP TABLE user_roles;
DROP TABLE vehicles;
DROP TABLE legacy_alerts;
DROP TABLE fleets;
DROP TABLE telemetry;
DROP TABLE users;
DROP TABLE legacy_geofences;
DROP TABLE legacy_devices;
ALTER TABLE roles DROP COLUMN tenant_id;
```

`000010` 已采用“旧 `devices` 改名为 `legacy_devices`，新建目标 `devices`”策略，因此 `000019` 删除 `legacy_devices`。当前项目仍处于 MVP/demo 阶段，旧数据不作为正式迁移资产保留；down migration 只恢复空兼容表结构，不恢复旧数据。

---

## 6. 旧表命名和冲突处理

### 6.1 推荐命名策略

有语义冲突的表，不建议原地大改：

| 当前表 | 策略 |
|---|---|
| `alerts` | 改名 `legacy_alerts`，新建目标 `alerts` |
| `telemetry` | 保留到 cleanup，目标表名为 `telemetry_observations` |
| `vehicles` | 保留到 cleanup，目标表名为 `assets + vehicle_profiles` |
| `fleets` | 保留到 cleanup，目标表名为 `organizations` |
| `users` | 保留到 cleanup，目标表名为 `accounts` |
| `geofences` | 可原地目标化，也可改名 `legacy_geofences` 后新建 |
| `devices` | 建议原地目标化或改名 `legacy_devices` 后新建，二选一 |

### 6.2 devices 表策略建议

`devices` 是最敏感的冲突点，因为当前代码和旧数据都依赖它，但目标模型仍使用同名 `devices`。

推荐方案：改名后新建。

步骤：

1. `ALTER TABLE devices RENAME TO legacy_devices;`
2. 新建目标 `devices`。
3. 从 `legacy_devices` 回填目标 `devices`。
4. 从 `legacy_devices.imei/phone/protocol` 创建 `device_identities`。

优点：

- 目标 `devices` 结构更干净。
- 不需要保留旧字段。
- 代码切换时更明确。

代价：

- backfill SQL 稍复杂。
- 短期不能让旧代码继续运行，因此必须配合后端一步切换。

---

## 7. 代码切换计划

DDL 和代码应按以下顺序推进。

### 7.1 阶段 A：目标 DDL 与 seed v2

目标：

- 空库可启动。
- demo seed v2 可插入目标模型。
- 旧代码暂时可能无法完整工作，这是可接受的中间状态，但不应长期停留。

完成标准：

- 所有 migration `000008` 到 `000017` 可执行。
- `SELECT COUNT(*)` 验证核心表有 seed 数据。
- `telemetry_observations` hypertable 创建成功。
- `asset_state_snapshots` 和 `device_state_snapshots` 有当前状态。

### 7.2 阶段 B：repository/domain service 切换

目标：

- 后端内部不再使用旧 repository 作为核心。

替换：

| 旧 repository | 新 repository/service |
|---|---|
| FleetRepository | OrganizationRepository |
| VehicleRepository | AssetRepository + VehicleProfileRepository |
| DeviceRepository | DeviceRepository + DeviceIdentityRepository |
| TelemetryRepository | TelemetryObservationRepository |
| AlertRepository | AlertRuleRepository + AlertRepository + AlertEventRepository |

### 7.3 阶段 C：gateway ingest 切换

目标数据流：

```text
protocol frame
  -> normalized telemetry
  -> device identity lookup
  -> active device lookup
  -> asset binding lookup at ts
  -> telemetry_observations insert
  -> state snapshots upsert
  -> events/alerts evaluation
  -> Redis/WebSocket publish
```

关键变化：

- Redis channel 可以短期继续用 `telemetry:{observed_device_id}`，但后端内部 payload 应包含 `tenant_id`、`device_id UUID`、`asset_id UUID`。
- 未匹配身份进入未知设备治理。
- 已匹配但未绑定资产的设备，可以写设备 telemetry，但 `asset_id` 为空。

### 7.4 阶段 D：API contract 切换

新 API 资源建议：

```text
/api/assets
/api/assets/{id}
/api/assets/{id}/state
/api/vehicles
/api/organizations
/api/devices
/api/devices/{id}/identities
/api/device-identities
/api/asset-device-bindings
/api/telemetry-observations
/api/events
/api/alerts
/api/alert-rules
/api/geofences
/api/unknown-devices
```

说明：

- `/api/vehicles` 可以作为车辆资产视图保留，但内部查询 `assets WHERE asset_type = vehicle`。
- `/api/fleets` 不建议作为长期根资源；可以在前端业务语言中展示“车队”，API 层以 `/api/organizations?type=fleet` 为主。

### 7.5 阶段 E：web 切换

页面概念与数据模型关系：

| 页面 | 新数据来源 |
|---|---|
| 地图 | `asset_state_snapshots + assets + vehicle_profiles` |
| 车辆 | `assets(asset_type=vehicle) + vehicle_profiles` |
| 车队 | `organizations(type=fleet)` |
| 设备 | `devices + device_models + device_identities` |
| 告警 | `alerts + alert_events` |
| 围栏 | `geofences + geofence_scopes` |
| 轨迹 | `telemetry_observations` |

### 7.6 阶段 F：cleanup

执行 `000019_drop_legacy_mvp_tables` 前，必须确认：

- `rg` 不再发现旧表写入 SQL。
- API 测试不再依赖旧 `/fleets` 根语义。
- smoke gateway 写入新 telemetry。
- demo UI 可以显示目标 seed 数据和实时模拟数据。

---

## 8. 验证计划

### 8.1 DDL 验证

核心 SQL 检查：

```sql
SELECT slug FROM tenants WHERE slug = 'default';
SELECT code FROM asset_types WHERE code = 'vehicle';
SELECT COUNT(*) FROM organizations WHERE type = 'fleet';
SELECT COUNT(*) FROM assets;
SELECT COUNT(*) FROM device_identities;
SELECT COUNT(*) FROM asset_device_bindings WHERE status = 'active';
SELECT COUNT(*) FROM telemetry_observations;
SELECT COUNT(*) FROM alerts;
```

Timescale 检查：

```sql
SELECT hypertable_name
FROM timescaledb_information.hypertables
WHERE hypertable_name = 'telemetry_observations';
```

PostGIS 检查：

```sql
SELECT COUNT(*)
FROM telemetry_observations
WHERE position IS NOT NULL;
```

### 8.2 应用验证

后续代码切换后，应恢复并升级以下验证：

```text
docker compose -f deploy/docker-compose.yml up -d --build
./scripts/smoke-gateway.sh
frontend unit tests
backend repository/service tests
web e2e smoke
```

当前本地 shell 没有原生 Go 环境时，可继续使用 Docker 运行 Go 测试。

### 8.3 数据完整性验证

必须检查：

- 每个 `assets.tenant_id` 指向存在的 tenant。
- 每个车辆资产有 `vehicle_profiles`。
- 每个 demo 设备至少有一个 verified identity。
- 每个 active primary tracker 绑定有唯一资产。
- 最新 telemetry 能更新 asset/device snapshot。
- 未知设备不会进入正式 telemetry。

---

## 9. 回滚与风险控制

### 9.1 回滚现实

当前迁移器只自动执行 `.up.sql`，不会自动执行 down migration。因此 down 文件更多用于开发环境手动回滚和审查。

P0 推荐：

- 开发/demo 环境以重建数据库作为主要回滚方式。
- 每个 migration 仍提供 down 文件，至少能删除本 migration 新增对象。
- 涉及 `ALTER TABLE ... RENAME`、旧表删除、旧数据回填的 migration 要在文档和 SQL 注释里标注风险。

### 9.2 高风险点

| 风险 | 缓解 |
|---|---|
| 同名 `devices`、`alerts` 与旧表冲突 | 使用 `legacy_*` 改名策略 |
| Timescale unique index 不包含 `ts` 导致失败 | 所有 unique 约束包含 `ts` |
| PostGIS geometry 与 lat/lng 不一致 | seed/backfill 使用 `ST_MakePoint(lng, lat)` |
| tenant UUID 回填遗漏 | 所有 backfill 通过 `tenants.slug = old.tenant_id` 映射 |
| 旧 API 一步切换导致前端断裂 | API Contract v1 先行，web 同批调整 |
| RLS 暂不启用导致跨租户风险 | repository 强制 tenant_id，测试覆盖跨租户隔离 |
| 原始报文入库过大 | 大报文对象存储，DB 只存 URI/hash/size |

---

## 10. 下一步产物

DDL Phase A 后建议下一份产物：

```text
repository/service/gateway/web 切换计划
```

原因：

- `docs/api-contract-v1.md` 已产出。
- `000008` 到 `000017` 已覆盖目标 schema、旧 MVP 分批回填、字典配置、未知设备治理和
  demo seed v2。
- 下一阶段应围绕目标 schema 改造 gateway ingest、repository、service、handler 和 web，
  而不是继续扩展旧 `vehicles/fleets/devices/telemetry/alerts` 表模型。

建议代码切换计划覆盖：

```text
认证与租户上下文
repository 查询 tenant_id 约束
gateway identity 解析与 unknown device 治理
telemetry_observations 写入与 asset/device snapshots 更新
events/alerts 状态机
organizations/assets/devices API handlers
web 页面从车辆/车队旧 API 切到 assets/organizations
demo seed v2 驱动的 smoke/e2e 验证
```

---

## 11. 结论

OpenFMS 当前阶段最合理的实施路径是：先完成目标 schema migration 和 demo seed v2，再让 gateway、API、web 一次性切到目标模型。旧表可以短期保留用于 backfill 和排障，但不应继续作为业务写入目标。

这条路径比长期兼容旧 `vehicles/fleets/telemetry` 更干净，也更符合 OpenFMS 未来作为多资产、多设备、多租户 IoT 资产管理平台的方向。
