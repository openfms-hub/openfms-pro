# OpenFMS 数据库 Schema 设计 v1

本文档是《OpenFMS 数据模型蓝图 v1》和《OpenFMS 数据模型 ERD v1》的落库规格草案，用于指导后续 PostgreSQL/TimescaleDB/PostGIS migration 设计。

本文档只定义目标 schema，不修改当前代码和数据库。

---

## 1. 目标与边界

### 1.1 目标

- 将蓝图中的核心实体收敛为可落地的 PostgreSQL 表、字段、约束和索引。
- 支持当前单租户 Docker MVP 平滑演进到多租户、多组织、多资产类型平台。
- 将车辆、设备、设备身份、telemetry、告警、未知设备治理作为 P0 核心闭环。
- 为 MDVR、摄像头、IO、串口油感、ADAS/DMS 等复合设备场景预留清晰建模方式。
- 保留 TimescaleDB 与 PostGIS 作为时序和地理空间能力基础。

### 1.2 非目标

- 本文档不直接生成 SQL migration。
- 本文档不覆盖全部 P1/P2 高级能力的完整字段，例如完整工单、计费、复杂路线优化和 AI 视频分析模型。
- 本文档不设计 API request/response；API 契约应单独产出。

### 1.3 数据库基线

| 能力 | 建议 |
|---|---|
| PostgreSQL | 16 |
| TimescaleDB | 用于 `telemetry_observations` hypertable |
| PostGIS | 用于点位、围栏、路线和空间索引 |
| UUID | 新 DDL 使用 `pgcrypto` 的 `gen_random_uuid()` |
| JSON | 使用 `JSONB` |
| 时间 | 使用 `TIMESTAMPTZ` |

当前项目已经启用：

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";
CREATE EXTENSION IF NOT EXISTS "timescaledb";
```

目标 schema 建议新增：

```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
```

后续新表默认使用 `gen_random_uuid()`。`uuid-ossp` 可继续保留，用于兼容当前 MVP 已有 migration 和旧表；当旧表完全退场后，再评估是否移除该扩展依赖。

---

## 2. Schema 约定

### 2.1 命名约定

| 类型 | 约定 |
|---|---|
| 表名 | 小写复数，例如 `assets`、`device_identities` |
| 主键 | 普通业务表使用 `id UUID PRIMARY KEY` |
| 外键 | 使用 `{entity}_id` |
| 租户字段 | 所有租户隔离业务表使用 `tenant_id UUID NOT NULL` |
| 时间字段 | `created_at`、`updated_at`、`deleted_at`、`ts`、`received_at` |
| JSON 扩展 | 低频或厂商差异字段使用 `metadata JSONB` / `payload JSONB` |

### 2.2 状态字段与字典边界

核心状态机字段使用 `VARCHAR` + `CHECK` 约束，不建议使用 PostgreSQL ENUM。

原因：

- PostgreSQL ENUM 后续新增/重命名状态不够灵活。
- `VARCHAR + CHECK` 既能约束非法值，又方便 migration 演进。
- 字典表负责显示名称、颜色、排序、多语言和租户覆盖，不负责放开核心状态机。

示例：

```sql
status VARCHAR(32) NOT NULL DEFAULT 'active'
CHECK (status IN ('active', 'inactive', 'archived'))
```

### 2.3 多租户唯一性

租户内业务编码必须使用组合唯一约束：

```text
UNIQUE (tenant_id, code)
UNIQUE (tenant_id, normalized_value, protocol, identity_type)
```

除非是平台级系统表，例如系统权限、系统字典、资产类型 canonical code，否则不使用全局唯一业务编码。

### 2.4 软删除

P0 不强制所有表都引入软删除。建议：

| 表类型 | 删除策略 |
|---|---|
| 主数据，例如资产、设备、组织、账号 | 使用 `status` / `lifecycle_status`，必要时加 `deleted_at` |
| 历史关系，例如绑定、司机分配、SIM 绑定 | 使用 `status + effective_to` |
| telemetry、events、alert_events、audit_logs | 不更新语义，不软删除，依赖保留策略 |
| demo 或配置表 | 可物理删除，但需审计关键操作 |

### 2.5 坐标字段

所有点位字段使用 PostGIS：

```text
geometry(Point, 4326)
```

约定：

- 原始设备定位优先存 `position geometry(Point, 4326)`。
- `coord_system` 表示 `position` 坐标系，通常为 `wgs84`。
- 国内地图展示可保存 `display_position geometry(Point, 4326)`。
- `display_coord_system` 表示纠偏后坐标系，例如 `gcj02` 或 `bd09`。

这样查询资产当前位置时可直接读取 `asset_state_snapshots.last_position` 或 `display_position`；轨迹和围栏判断可对 `telemetry_observations.position` 建空间索引。中国地图展示层可优先取 `display_position`，没有时按地图提供商实时纠偏。

### 2.6 JSONB 使用原则

JSONB 只承载多厂商、多资产类型、低频或非稳定字段。高频查询、排序、过滤、聚合字段必须列化。

应列化：

```text
tenant_id
asset_id
device_id
ts
position
speed
heading
ignition
fuel_level
odometer
status
severity
```

可 JSONB：

```text
sensor_payload
quality
metadata
raw_payload
rule condition
device capabilities
```

---

## 3. P0 表清单

P0 应优先建立能支撑真实 IoT/FMS 使用的骨架。

| 领域 | P0 表 |
|---|---|
| 租户组织 | `tenants`、`organizations`、`accounts`、`roles`、`permissions`、`account_roles`、`role_permissions`、`audit_logs` |
| 资产 | `asset_types`、`assets`、`vehicle_profiles`、`asset_groups`、`asset_group_memberships` |
| 设备 | `device_vendors`、`device_models`、`devices`、`device_identities`、`device_capabilities`、`device_components`、`device_sessions`、`sims`、`device_sim_bindings` |
| 绑定与状态 | `asset_device_bindings`、`asset_state_snapshots`、`device_state_snapshots` |
| 时序与事件 | `telemetry_observations`、`telemetry_raw_messages`、`event_types`、`events` |
| 告警 | `alert_rules`、`alert_rule_scopes`、`alerts`、`alert_events` |
| 空间 | `geofences`、`geofence_scopes`、`places` |
| 人员 | `persons`、`drivers`、`driver_asset_assignments` |
| 多媒体 | `media_channels`、`media_objects`、`media_streams` |
| 指令 | `commands`、`command_attempts`、`command_responses` |
| 字典配置 | `dictionaries`、`dictionary_items`、`translations`、`unit_preferences`、`map_providers`、`map_layers`、`tenant_map_settings` |
| 未知设备 | `unknown_devices`、`unknown_device_observations` |

---

## 4. 租户、组织与权限

### 4.1 tenants

平台租户表。单租户 MVP 也必须保留一条 `default` 租户。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK, default `gen_random_uuid()` | 租户内部主键 |
| `slug` | VARCHAR(64) | NOT NULL, UNIQUE | 可读标识，例如 `default` |
| `name` | VARCHAR(128) | NOT NULL | 租户名称 |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `active` / `suspended` / `archived` |
| `default_locale` | VARCHAR(16) | NOT NULL DEFAULT `'zh-CN'` | 默认语言 |
| `default_timezone` | VARCHAR(64) | NOT NULL DEFAULT `'Asia/Shanghai'` | 默认时区 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展配置 |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 更新时间 |

索引：

```text
UNIQUE (slug)
INDEX (status)
```

迁移提示：

- 当前 MVP 中业务表的 `tenant_id VARCHAR(64) DEFAULT 'default'` 应迁移为 UUID FK。
- `tenants.slug = 'default'` 只用于人类识别和兼容配置，不作为外键。

### 4.2 organizations

租户内组织树。当前 `fleets` 优先迁移为 `organizations.type = 'fleet'`。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 组织 ID |
| `tenant_id` | UUID | FK `tenants(id)`, NOT NULL | 租户 |
| `parent_id` | UUID | FK `organizations(id)` | 父组织 |
| `name` | VARCHAR(128) | NOT NULL | 组织名称 |
| `code` | VARCHAR(64) | NOT NULL | 租户内组织编码 |
| `type` | VARCHAR(32) | NOT NULL, CHECK | `company` / `department` / `fleet` / `project` / `region` |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `active` / `inactive` / `archived` |
| `path` | TEXT | NOT NULL | materialized path，例如 `/root/east/shanghai` |
| `depth` | INTEGER | NOT NULL | 层级深度 |
| `sort_order` | INTEGER | NOT NULL DEFAULT 0 | 同级排序 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (tenant_id, code)
INDEX (tenant_id, parent_id)
INDEX (tenant_id, path)
INDEX (tenant_id, type)
CHECK (depth >= 0)
```

P0 使用普通文本 `path`。查询子树时使用 `path = prefix OR path LIKE prefix || '/%'`。后续如组织树权限查询显著复杂，再考虑升级 `ltree`。

### 4.3 accounts

系统登录账号。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 账号 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `username` | VARCHAR(64) | NOT NULL | 登录名 |
| `password_hash` | VARCHAR(255) | NOT NULL | 密码哈希 |
| `email` | VARCHAR(255) |  | 邮箱 |
| `phone` | VARCHAR(32) |  | 手机号 |
| `display_name` | VARCHAR(128) |  | 展示名 |
| `locale` | VARCHAR(16) |  | 用户语言 |
| `timezone` | VARCHAR(64) |  | 用户时区 |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `active` / `disabled` / `locked` |
| `last_login_at` | TIMESTAMPTZ |  | 最近登录 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (tenant_id, username)
UNIQUE (tenant_id, email) WHERE email IS NOT NULL
INDEX (tenant_id, status)
```

### 4.4 roles / permissions / role_permissions / account_roles

`permissions` 是平台级权限点；`roles` 是租户内角色。

`roles`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 角色 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `code` | VARCHAR(64) | NOT NULL | 角色编码 |
| `name` | VARCHAR(128) | NOT NULL | 角色名称 |
| `description` | TEXT |  | 描述 |
| `is_system` | BOOLEAN | NOT NULL DEFAULT FALSE | 是否系统内置 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`permissions`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 权限 ID |
| `code` | VARCHAR(128) | NOT NULL, UNIQUE | 例如 `asset:read` |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `description` | TEXT |  | 描述 |
| `module` | VARCHAR(64) |  | 模块 |

`account_roles`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `tenant_id` | UUID | FK, NOT NULL | 租户，便于隔离查询和约束 |
| `account_id` | UUID | FK, NOT NULL | 账号 |
| `role_id` | UUID | FK, NOT NULL | 角色 |
| `scope_type` | VARCHAR(32) | NOT NULL | `tenant` / `organization` / `asset_group` / `asset` / `device` |
| `scope_id` | UUID |  | 范围 ID，tenant 范围可为空 |
| `created_at` | TIMESTAMPTZ | NOT NULL | 授权时间 |

约束：

```text
UNIQUE (tenant_id, code) ON roles
PRIMARY KEY (role_id, permission_id) ON role_permissions
UNIQUE (tenant_id, account_id, role_id, scope_type, scope_id) ON account_roles WHERE scope_id IS NOT NULL
UNIQUE (tenant_id, account_id, role_id, scope_type) ON account_roles WHERE scope_id IS NULL
```

### 4.5 audit_logs

关键操作审计表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 审计 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `actor_account_id` | UUID | FK `accounts(id)` | 操作账号 |
| `action` | VARCHAR(128) | NOT NULL | 操作，例如 `device.claim` |
| `resource_type` | VARCHAR(64) | NOT NULL | 资源类型 |
| `resource_id` | UUID |  | 资源 ID |
| `occurred_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 操作时间 |
| `ip_address` | INET |  | IP |
| `user_agent` | TEXT |  | UA |
| `before_data` | JSONB |  | 变更前 |
| `after_data` | JSONB |  | 变更后 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
INDEX (tenant_id, occurred_at DESC)
INDEX (tenant_id, resource_type, resource_id)
INDEX (tenant_id, actor_account_id, occurred_at DESC)
```

---

## 5. 资产中心

### 5.1 asset_types

平台资产类型。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 类型 ID |
| `code` | VARCHAR(64) | NOT NULL, UNIQUE | `vehicle` / `vessel` / `pet` / `person` / `drone` |
| `name` | VARCHAR(128) | NOT NULL | 默认名称 |
| `category` | VARCHAR(64) | NOT NULL | `mobile` / `fixed` / `wearable` / `vehicle` / `aircraft` |
| `icon` | VARCHAR(64) |  | UI 图标 |
| `schema` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展属性 schema |
| `is_system` | BOOLEAN | NOT NULL DEFAULT TRUE | 是否系统内置 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

### 5.2 assets

平台核心资产表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 资产 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 主所属组织 |
| `asset_type_id` | UUID | FK `asset_types(id)`, NOT NULL | 资产类型 |
| `name` | VARCHAR(128) | NOT NULL | 资产名称 |
| `code` | VARCHAR(64) | NOT NULL | 租户内资产编码 |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `active` / `inactive` / `archived` |
| `lifecycle_status` | VARCHAR(32) | NOT NULL, CHECK | `pending` / `operating` / `maintenance` / `retired` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 低频扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (tenant_id, code)
INDEX (tenant_id, org_id)
INDEX (tenant_id, asset_type_id)
INDEX (tenant_id, status, lifecycle_status)
```

`code` 是客户资产台账中的稳定编号，不等同于车牌、IMEI 或设备号。

### 5.3 vehicle_profiles

车辆档案扩展表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `asset_id` | UUID | PK, FK `assets(id)` | 对应车辆资产 |
| `tenant_id` | UUID | FK, NOT NULL | 租户，便于隔离查询 |
| `plate_no` | VARCHAR(32) |  | 车牌号 |
| `vin` | VARCHAR(64) |  | VIN |
| `brand` | VARCHAR(64) |  | 品牌 |
| `model` | VARCHAR(128) |  | 型号 |
| `color` | VARCHAR(32) |  | 颜色 |
| `fuel_type` | VARCHAR(32) |  | `gasoline` / `diesel` / `electric` / `hybrid` / `lng` |
| `engine_no` | VARCHAR(64) |  | 发动机号 |
| `gross_weight_kg` | NUMERIC(12,2) |  | 总质量 |
| `rated_load_kg` | NUMERIC(12,2) |  | 额定载重 |
| `seat_count` | INTEGER |  | 座位数 |
| `registration_date` | DATE |  | 注册日期 |
| `inspection_expiry` | DATE |  | 年检到期 |
| `insurance_expiry` | DATE |  | 保险到期 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
UNIQUE (tenant_id, plate_no) WHERE plate_no IS NOT NULL
UNIQUE (tenant_id, vin) WHERE vin IS NOT NULL
INDEX (tenant_id, inspection_expiry)
INDEX (tenant_id, insurance_expiry)
```

### 5.4 asset_groups / asset_group_memberships

临时运营分组、项目分组、权限集合。组织型车队优先使用 `organizations.type = 'fleet'`。

`asset_groups`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 分组 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 所属组织 |
| `code` | VARCHAR(64) | NOT NULL | 分组编码 |
| `name` | VARCHAR(128) | NOT NULL | 分组名称 |
| `group_type` | VARCHAR(32) | NOT NULL | `operational` / `project` / `temporary` / `permission` |
| `status` | VARCHAR(32) | NOT NULL | `active` / `inactive` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`asset_group_memberships`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `group_id` | UUID | FK, NOT NULL | 分组 |
| `asset_id` | UUID | FK, NOT NULL | 资产 |
| `effective_from` | TIMESTAMPTZ | NOT NULL | 生效时间 |
| `effective_to` | TIMESTAMPTZ |  | 失效时间 |
| `created_at` | TIMESTAMPTZ | NOT NULL | 创建时间 |

约束与索引：

```text
UNIQUE (tenant_id, code) ON asset_groups
INDEX (tenant_id, group_id, effective_to)
INDEX (tenant_id, asset_id, effective_to)
CHECK (effective_to IS NULL OR effective_to > effective_from)
```

---

## 6. IoT 设备中心

### 6.1 device_vendors

设备厂商。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 厂商 ID |
| `code` | VARCHAR(64) | NOT NULL, UNIQUE | `teltonika` / `concox` / `hikvision` |
| `name` | VARCHAR(128) | NOT NULL | 厂商名称 |
| `website` | TEXT |  | 官网 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

### 6.2 device_models

设备型号与能力模板。设备类型和协议能力的权威来源。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 型号 ID |
| `vendor_id` | UUID | FK `device_vendors(id)`, NOT NULL | 厂商 |
| `model_code` | VARCHAR(64) | NOT NULL | 型号编码 |
| `name` | VARCHAR(128) | NOT NULL | 型号名称 |
| `device_type` | VARCHAR(32) | NOT NULL, CHECK | `gps_tracker` / `mdvr` / `dashcam` / `obd` / `sensor` / `mobile_app` |
| `supported_protocols` | JSONB | NOT NULL DEFAULT `'[]'` | 支持协议列表 |
| `capabilities` | JSONB | NOT NULL DEFAULT `'{}'` | 能力模板 |
| `status` | VARCHAR(32) | NOT NULL DEFAULT `'active'` | `active` / `inactive` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (vendor_id, model_code)
INDEX (device_type)
```

`devices` 不重复存储 `device_type`。需要设备类型时从 `device_models.device_type` 获取；高频 telemetry 可保留写入时快照 `device_type`。

### 6.3 devices

具体 IoT 终端主设备。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 设备 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 所属组织 |
| `vendor_id` | UUID | FK `device_vendors(id)` | 厂商 |
| `model_id` | UUID | FK `device_models(id)` | 型号 |
| `name` | VARCHAR(128) |  | 设备名称 |
| `serial_no` | VARCHAR(128) |  | 硬件序列号 |
| `protocol_hint` | VARCHAR(32) |  | 当前预期接入协议 |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `active` / `inactive` / `suspended` / `retired` |
| `lifecycle_status` | VARCHAR(32) | NOT NULL, CHECK | `inventory` / `installed` / `repair` / `lost` / `retired` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 实例扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (tenant_id, serial_no) WHERE serial_no IS NOT NULL
INDEX (tenant_id, org_id)
INDEX (tenant_id, model_id)
INDEX (tenant_id, status, lifecycle_status)
INDEX (tenant_id, protocol_hint)
```

### 6.4 device_identities

设备接入身份。协议接入、未知设备治理和设备认领都围绕该表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 身份 ID |
| `tenant_id` | UUID | FK `tenants(id)` | 租户；未知阶段可为空 |
| `device_id` | UUID | FK `devices(id)` | 已认领设备；未知阶段可为空 |
| `protocol` | VARCHAR(32) | NOT NULL | `jtt808` / `jtt1078` / `teltonika_fmb` / `mqtt` |
| `identity_type` | VARCHAR(32) | NOT NULL | `imei` / `terminal_id` / `phone` / `iccid` / `msisdn` / `client_id` |
| `raw_value` | VARCHAR(255) | NOT NULL | 原始上报或原始录入值 |
| `normalized_value` | VARCHAR(255) | NOT NULL | 标准化匹配值 |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `unknown` / `pending` / `verified` / `released` / `blocked` |
| `first_seen_at` | TIMESTAMPTZ |  | 首次出现 |
| `last_seen_at` | TIMESTAMPTZ |  | 最近出现 |
| `verified_at` | TIMESTAMPTZ |  | 验证时间 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (tenant_id, protocol, identity_type, normalized_value) WHERE tenant_id IS NOT NULL
INDEX (protocol, identity_type, normalized_value)
INDEX (tenant_id, device_id)
INDEX (tenant_id, status, last_seen_at DESC)
```

匹配规则必须使用：

```text
protocol + identity_type + normalized_value
```

不要只用裸设备字符串匹配。

### 6.5 device_capabilities

具体设备能力覆盖。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 能力记录 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `device_id` | UUID | FK, NOT NULL | 设备 |
| `capability_code` | VARCHAR(64) | NOT NULL | `gps` / `video` / `fuel` / `remote_command` |
| `enabled` | BOOLEAN | NOT NULL DEFAULT TRUE | 是否启用 |
| `source` | VARCHAR(32) | NOT NULL | `model` / `manual` / `detected` / `license` |
| `config` | JSONB | NOT NULL DEFAULT `'{}'` | 能力配置 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束：

```text
UNIQUE (tenant_id, device_id, capability_code)
```

### 6.6 device_components

复合设备子组件。适用于 MDVR 摄像头通道、IO、RS232/RS485/CAN 外设、算法模块。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 组件 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `device_id` | UUID | FK `devices(id)`, NOT NULL | 主设备 |
| `component_type` | VARCHAR(32) | NOT NULL, CHECK | `media_channel` / `io_channel` / `sensor_channel` / `can_channel` / `algorithm` |
| `channel_no` | VARCHAR(32) | NOT NULL | 通道号或端口号，例如 `CH1`、`DI1`、`RS232-1` |
| `name` | VARCHAR(128) |  | 名称 |
| `semantic_type` | VARCHAR(64) | NOT NULL | `front_camera` / `door_open` / `fuel_level` / `adas` / `dms` |
| `bus_type` | VARCHAR(32) |  | `video` / `io` / `rs232` / `rs485` / `can` / `analog` / `algorithm` |
| `direction` | VARCHAR(16) |  | `input` / `output` |
| `unit` | VARCHAR(32) |  | 单位 |
| `calibration` | JSONB | NOT NULL DEFAULT `'{}'` | 标定参数 |
| `status` | VARCHAR(32) | NOT NULL, CHECK | `active` / `inactive` / `faulty` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
UNIQUE (tenant_id, device_id, component_type, channel_no)
INDEX (tenant_id, device_id, semantic_type)
INDEX (tenant_id, status)
```

建模原则：

- MDVR 主机是一条 `devices`。
- 摄像头、DI 门磁、RS232 油感、ADAS/DMS 算法模块是 `device_components`。
- 如果外设有独立通信身份、独立 SIM、独立接入协议，则应登记为独立 `devices`。

### 6.7 device_sessions

设备连接会话。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 会话 ID |
| `tenant_id` | UUID | FK | 租户，可由身份解析得到 |
| `device_id` | UUID | FK `devices(id)` | 设备 |
| `identity_id` | UUID | FK `device_identities(id)` | 身份 |
| `protocol` | VARCHAR(32) | NOT NULL | 协议 |
| `gateway_id` | VARCHAR(64) |  | 网关实例 |
| `remote_addr` | INET |  | 来源地址 |
| `connected_at` | TIMESTAMPTZ | NOT NULL | 连接时间 |
| `disconnected_at` | TIMESTAMPTZ |  | 断开时间 |
| `disconnect_reason` | TEXT |  | 断开原因 |
| `last_heartbeat_at` | TIMESTAMPTZ |  | 最近心跳 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
INDEX (tenant_id, device_id, connected_at DESC)
INDEX (protocol, connected_at DESC)
INDEX (identity_id, connected_at DESC)
```

### 6.8 sims / device_sim_bindings

SIM 卡服务通信终端，因此主关系绑定到设备。

`sims`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | SIM ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `iccid` | VARCHAR(32) | NOT NULL | ICCID |
| `msisdn` | VARCHAR(32) |  | 手机号 |
| `operator` | VARCHAR(64) |  | 运营商 |
| `status` | VARCHAR(32) | NOT NULL | `active` / `suspended` / `cancelled` |
| `data_plan` | JSONB | NOT NULL DEFAULT `'{}'` | 套餐 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`device_sim_bindings`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 绑定 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `sim_id` | UUID | FK, NOT NULL | SIM |
| `device_id` | UUID | FK, NOT NULL | 设备 |
| `status` | VARCHAR(32) | NOT NULL | `active` / `ended` / `cancelled` |
| `effective_from` | TIMESTAMPTZ | NOT NULL | 生效时间 |
| `effective_to` | TIMESTAMPTZ |  | 失效时间 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
UNIQUE (tenant_id, iccid) ON sims
UNIQUE (tenant_id, msisdn) WHERE msisdn IS NOT NULL
INDEX (tenant_id, device_id, effective_to) ON device_sim_bindings
INDEX (tenant_id, sim_id, effective_to) ON device_sim_bindings
```

---

## 7. 绑定与状态快照

### 7.1 asset_device_bindings

资产与设备历史绑定。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 绑定 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `asset_id` | UUID | FK `assets(id)`, NOT NULL | 资产 |
| `device_id` | UUID | FK `devices(id)`, NOT NULL | 设备 |
| `binding_role` | VARCHAR(32) | NOT NULL | `primary_tracker` / `video_device` / `fuel_sensor` / `auxiliary_tracker` |
| `status` | VARCHAR(32) | NOT NULL | `active` / `ended` / `cancelled` |
| `effective_from` | TIMESTAMPTZ | NOT NULL | 生效时间 |
| `effective_to` | TIMESTAMPTZ |  | 失效时间 |
| `installed_at` | TIMESTAMPTZ |  | 安装时间 |
| `removed_at` | TIMESTAMPTZ |  | 拆除时间 |
| `installed_by` | UUID | FK `accounts(id)` | 安装人 |
| `removed_by` | UUID | FK `accounts(id)` | 拆除人 |
| `notes` | TEXT |  | 备注 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

约束与索引：

```text
INDEX (tenant_id, asset_id, effective_from DESC)
INDEX (tenant_id, device_id, effective_from DESC)
INDEX (tenant_id, status)
CHECK (effective_to IS NULL OR effective_to > effective_from)
```

部分唯一约束建议：

```text
UNIQUE (tenant_id, asset_id, binding_role)
WHERE status = 'active' AND binding_role = 'primary_tracker'
```

同一设备是否允许同时绑定多个资产，应由设备型号或业务规则控制。P0 可默认不允许同一设备存在多个 active 主绑定。

### 7.2 asset_state_snapshots

资产当前状态快照，用于地图、列表和看板。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `asset_id` | UUID | PK, FK `assets(id)` | 资产 |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `last_telemetry_at` | TIMESTAMPTZ |  | 最近遥测时间 |
| `last_position` | geometry(Point,4326) |  | 原始或业务坐标 |
| `coord_system` | VARCHAR(16) |  | `wgs84` / `gcj02` / `bd09` |
| `display_position` | geometry(Point,4326) |  | 展示坐标 |
| `display_coord_system` | VARCHAR(16) |  | 展示坐标系 |
| `speed` | DOUBLE PRECISION |  | 速度 |
| `heading` | DOUBLE PRECISION |  | 方向 |
| `altitude` | DOUBLE PRECISION |  | 高度 |
| `online_status` | VARCHAR(16) | NOT NULL DEFAULT `'unknown'` | `online` / `offline` / `unknown` |
| `motion_status` | VARCHAR(16) | NOT NULL DEFAULT `'unknown'` | `moving` / `stopped` / `idle` / `unknown` |
| `ignition` | BOOLEAN |  | 点火 |
| `fuel_level` | DOUBLE PRECISION |  | 油量 |
| `battery_level` | DOUBLE PRECISION |  | 电量 |
| `odometer` | DOUBLE PRECISION |  | 里程 |
| `current_driver_id` | UUID | FK `drivers(id)` | 当前司机 |
| `current_device_id` | UUID | FK `devices(id)` | 当前主设备 |
| `sensor_state` | JSONB | NOT NULL DEFAULT `'{}'` | 当前传感器状态 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | 更新时间 |

索引：

```text
INDEX (tenant_id, online_status)
INDEX (tenant_id, updated_at DESC)
GIST (last_position)
GIST (display_position)
```

### 7.3 device_state_snapshots

设备当前状态快照。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `device_id` | UUID | PK, FK `devices(id)` | 设备 |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `online_status` | VARCHAR(16) | NOT NULL DEFAULT `'unknown'` | `online` / `offline` / `unknown` |
| `last_seen_at` | TIMESTAMPTZ |  | 最近出现 |
| `last_session_id` | UUID | FK `device_sessions(id)` | 最近会话 |
| `signal_strength` | INTEGER |  | 信号 |
| `battery_level` | DOUBLE PRECISION |  | 电量 |
| `firmware_version` | VARCHAR(64) |  | 固件版本 |
| `network_type` | VARCHAR(32) |  | `2g` / `4g` / `5g` / `wifi` |
| `ip_address` | INET |  | 最近 IP |
| `state_payload` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展状态 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | 更新时间 |

索引：

```text
INDEX (tenant_id, online_status)
INDEX (tenant_id, last_seen_at DESC)
```

---

## 8. Telemetry 与原始报文

### 8.1 telemetry_observations

时序遥测事实表，建议创建为 TimescaleDB hypertable，时间维度为 `ts`。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 写入时组织快照 |
| `asset_id` | UUID | FK `assets(id)` | 写入时资产快照，可为空 |
| `device_id` | UUID | FK `devices(id)`, NOT NULL | 设备 |
| `identity_id` | UUID | FK `device_identities(id)` | 使用的身份 |
| `asset_type` | VARCHAR(64) |  | 写入时资产类型快照 |
| `device_type` | VARCHAR(32) |  | 写入时设备类型快照 |
| `protocol` | VARCHAR(32) | NOT NULL | 协议 |
| `observed_device_id` | VARCHAR(255) | NOT NULL | 原始或归一化上报身份 |
| `ts` | TIMESTAMPTZ | NOT NULL | 设备事件时间 |
| `received_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 平台接收时间 |
| `ingest_seq` | INTEGER | NOT NULL DEFAULT 0 | 同设备同时间内序号 |
| `observation_id` | UUID | NOT NULL DEFAULT `gen_random_uuid()` | 外部引用 ID，不作为主键依赖 |
| `position` | geometry(Point,4326) |  | 原始定位点 |
| `coord_system` | VARCHAR(16) | NOT NULL DEFAULT `'wgs84'` | `position` 坐标系 |
| `display_position` | geometry(Point,4326) |  | 展示坐标 |
| `display_coord_system` | VARCHAR(16) |  | 展示坐标系 |
| `lat` | DOUBLE PRECISION |  | 兼容和快速输出纬度 |
| `lng` | DOUBLE PRECISION |  | 兼容和快速输出经度 |
| `altitude` | DOUBLE PRECISION |  | 高度 |
| `speed` | DOUBLE PRECISION |  | 速度 |
| `heading` | DOUBLE PRECISION |  | 方向 |
| `accuracy` | DOUBLE PRECISION |  | 精度 |
| `satellites` | INTEGER |  | 卫星数 |
| `ignition` | BOOLEAN |  | 点火 |
| `odometer` | DOUBLE PRECISION |  | 里程 |
| `fuel_level` | DOUBLE PRECISION |  | 油量 |
| `battery_level` | DOUBLE PRECISION |  | 电量 |
| `sensor_payload` | JSONB | NOT NULL DEFAULT `'{}'` | 传感器和组件数据 |
| `quality` | JSONB | NOT NULL DEFAULT `'{}'` | 质量、定位类型、漂移判断 |
| `raw_message_id` | UUID |  | 原始报文引用 |

TimescaleDB 约束：

```text
UNIQUE (tenant_id, device_id, ts, ingest_seq)
UNIQUE (tenant_id, observation_id, ts)
```

索引：

```text
INDEX (tenant_id, asset_id, ts DESC)
INDEX (tenant_id, device_id, ts DESC)
INDEX (tenant_id, org_id, ts DESC)
INDEX (tenant_id, asset_type, ts DESC)
INDEX (tenant_id, device_type, ts DESC)
GIST (position)
GIST (display_position)
```

Hypertable 建议：

```text
create_hypertable('telemetry_observations', 'ts')
```

分区与压缩策略建议：

| 项 | 建议 |
|---|---|
| 时间分区 | 1 天或 7 天，取决于写入量 |
| 压缩 | 7-30 天后压缩 |
| segmentby | `tenant_id, device_id` |
| orderby | `ts DESC` |
| 保留 | P0 可不自动删除；生产按套餐设 90/180/365 天 |

设计说明：

- 不使用普通自增 ID 作为主键。
- `tenant_id + device_id + ts + ingest_seq` 是写入去重和排序基础。
- `observation_id` 用于外部引用，例如事件、媒体或排障界面引用某条遥测。
- `asset_id`、`asset_type`、`device_type` 是写入时快照，保证历史语义稳定。
- `lat/lng` 可作为兼容字段保留，但空间查询应使用 `position`。

### 8.2 telemetry_raw_messages

原始报文表，用于排错、审计和回放。P0 使用普通 PostgreSQL 表。大报文采用对象存储优先策略，数据库保存元数据和定位信息；小报文或解析失败样本可按配置短期 inline 入库。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 原始报文 ID |
| `tenant_id` | UUID | FK | 租户，可为空 |
| `device_id` | UUID | FK `devices(id)` | 设备 |
| `identity_id` | UUID | FK `device_identities(id)` | 身份 |
| `protocol` | VARCHAR(32) | NOT NULL | 协议 |
| `observed_device_id` | VARCHAR(255) |  | 上报身份 |
| `received_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 接收时间 |
| `payload_uri` | TEXT |  | 对象存储地址 |
| `payload_hash` | VARCHAR(128) |  | 原始报文 hash |
| `payload_size_bytes` | BIGINT |  | 原始报文大小 |
| `payload_content_type` | VARCHAR(128) |  | 内容类型 |
| `payload_inline_bytes` | BYTEA |  | 小报文或失败样本的短期 inline 内容 |
| `payload_json` | JSONB |  | 解析摘要或原始 JSON |
| `parse_status` | VARCHAR(32) | NOT NULL | `parsed` / `failed` / `ignored` |
| `error_message` | TEXT |  | 解析错误 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
INDEX (tenant_id, device_id, received_at DESC)
INDEX (protocol, observed_device_id, received_at DESC)
INDEX (parse_status, received_at DESC)
INDEX (payload_hash)
```

---

## 9. 事件与告警

### 9.1 event_types

事件类型配置。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 类型 ID |
| `code` | VARCHAR(64) | NOT NULL, UNIQUE | `geofence_enter` / `harsh_brake` |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `category` | VARCHAR(64) | NOT NULL | `device` / `driving` / `geofence` / `media` |
| `default_severity` | VARCHAR(16) | NOT NULL | `info` / `warning` / `critical` |
| `is_system` | BOOLEAN | NOT NULL DEFAULT TRUE | 是否系统内置 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

### 9.2 events

事实事件流。P0 使用普通 PostgreSQL 表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 事件 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `asset_id` | UUID | FK `assets(id)` | 资产 |
| `device_id` | UUID | FK `devices(id)` | 设备 |
| `driver_id` | UUID | FK `drivers(id)` | 司机 |
| `event_type` | VARCHAR(64) | NOT NULL | 事件类型编码 |
| `severity` | VARCHAR(16) | NOT NULL | `info` / `warning` / `critical` |
| `ts` | TIMESTAMPTZ | NOT NULL | 事件时间 |
| `source` | VARCHAR(32) | NOT NULL | `telemetry` / `device` / `rule` / `user` / `system` |
| `position` | geometry(Point,4326) |  | 事件位置 |
| `coord_system` | VARCHAR(16) |  | 坐标系 |
| `payload` | JSONB | NOT NULL DEFAULT `'{}'` | 事件详情 |
| `correlation_id` | UUID |  | 关联 ID |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 创建时间 |

索引：

```text
INDEX (tenant_id, ts DESC)
INDEX (tenant_id, asset_id, ts DESC)
INDEX (tenant_id, device_id, ts DESC)
INDEX (tenant_id, event_type, ts DESC)
INDEX (tenant_id, correlation_id)
GIST (position)
```

### 9.3 alert_rules / alert_rule_scopes

告警规则和作用范围。

`alert_rules`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 规则 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `code` | VARCHAR(64) |  | 规则编码 |
| `name` | VARCHAR(128) | NOT NULL | 规则名称 |
| `type` | VARCHAR(64) | NOT NULL | `overspeed` / `geofence` / `offline` / `fuel` |
| `severity` | VARCHAR(16) | NOT NULL | 默认等级 |
| `enabled` | BOOLEAN | NOT NULL DEFAULT TRUE | 是否启用 |
| `condition` | JSONB | NOT NULL DEFAULT `'{}'` | 条件 |
| `schedule` | JSONB | NOT NULL DEFAULT `'{}'` | 生效时间 |
| `dedup_window_seconds` | INTEGER | NOT NULL DEFAULT 300 | 去重窗口 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`alert_rule_scopes`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 规则范围 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `rule_id` | UUID | FK `alert_rules(id)`, NOT NULL | 规则 |
| `scope_type` | VARCHAR(32) | NOT NULL | `tenant` / `organization` / `asset_group` / `asset` / `asset_type` / `device` / `route` / `geofence` |
| `scope_id` | UUID |  | 范围 ID |
| `include_descendants` | BOOLEAN | NOT NULL DEFAULT TRUE | 组织范围是否含下级 |

索引：

```text
UNIQUE (tenant_id, code) WHERE code IS NOT NULL
INDEX (tenant_id, enabled, type)
INDEX (tenant_id, rule_id) ON alert_rule_scopes
INDEX (tenant_id, scope_type, scope_id) ON alert_rule_scopes
```

### 9.4 alerts / alert_events

告警实例和生命周期事件。

`alerts`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 告警 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `asset_id` | UUID | FK `assets(id)` | 资产 |
| `device_id` | UUID | FK `devices(id)` | 设备 |
| `driver_id` | UUID | FK `drivers(id)` | 司机 |
| `rule_id` | UUID | FK `alert_rules(id)` | 规则 |
| `event_id` | UUID | FK `events(id)` | 触发事件 |
| `type` | VARCHAR(64) | NOT NULL | 告警类型 |
| `severity` | VARCHAR(16) | NOT NULL | `info` / `warning` / `critical` |
| `status` | VARCHAR(32) | NOT NULL | `active` / `acknowledged` / `cleared` / `suppressed` / `closed` |
| `fingerprint` | VARCHAR(255) | NOT NULL | 去重指纹 |
| `title` | VARCHAR(255) | NOT NULL | 标题 |
| `description` | TEXT |  | 描述 |
| `triggered_at` | TIMESTAMPTZ | NOT NULL | 触发时间 |
| `last_seen_at` | TIMESTAMPTZ | NOT NULL | 最近出现 |
| `acknowledged_at` | TIMESTAMPTZ |  | 确认时间 |
| `acknowledged_by` | UUID | FK `accounts(id)` | 确认人 |
| `cleared_at` | TIMESTAMPTZ |  | 清除时间 |
| `cleared_by` | UUID | FK `accounts(id)` | 清除人 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`alert_events`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 生命周期事件 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `alert_id` | UUID | FK `alerts(id)`, NOT NULL | 告警 |
| `event_type` | VARCHAR(32) | NOT NULL | `triggered` / `repeated` / `acknowledged` / `cleared` / `closed` |
| `actor_account_id` | UUID | FK `accounts(id)` | 操作人 |
| `occurred_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 发生时间 |
| `payload` | JSONB | NOT NULL DEFAULT `'{}'` | 详情 |

索引：

```text
INDEX (tenant_id, status, severity, last_seen_at DESC) ON alerts
INDEX (tenant_id, asset_id, triggered_at DESC) ON alerts
INDEX (tenant_id, device_id, triggered_at DESC) ON alerts
INDEX (tenant_id, fingerprint, status) ON alerts
INDEX (tenant_id, alert_id, occurred_at ASC) ON alert_events
```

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

---

## 10. 地理空间

### 10.1 geofences / geofence_scopes

电子围栏和作用范围。

`geofences`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 围栏 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 所属组织 |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `type` | VARCHAR(32) | NOT NULL | `circle` / `polygon` / `polyline` / `corridor` |
| `geometry` | geometry(Geometry,4326) | NOT NULL | 空间形状 |
| `radius_meters` | DOUBLE PRECISION |  | 圆形半径 |
| `status` | VARCHAR(32) | NOT NULL | `active` / `inactive` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`geofence_scopes`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 范围 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `geofence_id` | UUID | FK, NOT NULL | 围栏 |
| `scope_type` | VARCHAR(32) | NOT NULL | `organization` / `asset_group` / `asset` / `asset_type` / `route` |
| `scope_id` | UUID | NOT NULL | 范围 ID |
| `include_descendants` | BOOLEAN | NOT NULL DEFAULT TRUE | 是否含下级 |

索引：

```text
INDEX (tenant_id, status) ON geofences
GIST (geometry) ON geofences
INDEX (tenant_id, scope_type, scope_id) ON geofence_scopes
```

### 10.2 places

业务地点、兴趣点、仓库、停车场、站点。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 地点 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 所属组织 |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `place_type` | VARCHAR(64) |  | `warehouse` / `customer` / `parking` / `port` |
| `position` | geometry(Point,4326) | NOT NULL | 点位 |
| `coord_system` | VARCHAR(16) | NOT NULL DEFAULT `'wgs84'` | 坐标系 |
| `address` | TEXT |  | 地址 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
INDEX (tenant_id, place_type)
GIST (position)
```

---

## 11. 人员与司机

### 11.1 persons / drivers

人员档案与司机身份分离。

`persons`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 人员 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `org_id` | UUID | FK `organizations(id)` | 所属组织 |
| `name` | VARCHAR(128) | NOT NULL | 姓名 |
| `phone` | VARCHAR(32) |  | 手机 |
| `email` | VARCHAR(255) |  | 邮箱 |
| `employee_no` | VARCHAR(64) |  | 工号 |
| `status` | VARCHAR(32) | NOT NULL | `active` / `inactive` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

`drivers`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 司机 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `person_id` | UUID | FK `persons(id)`, NOT NULL | 人员 |
| `license_no` | VARCHAR(64) |  | 驾驶证号 |
| `license_class` | VARCHAR(32) |  | 准驾类型 |
| `license_expiry` | DATE |  | 到期日期 |
| `status` | VARCHAR(32) | NOT NULL | `active` / `suspended` / `inactive` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

约束：

```text
UNIQUE (tenant_id, employee_no) WHERE employee_no IS NOT NULL
UNIQUE (tenant_id, person_id) ON drivers
UNIQUE (tenant_id, license_no) WHERE license_no IS NOT NULL
```

### 11.2 driver_asset_assignments

司机与资产历史分配。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 分配 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `driver_id` | UUID | FK `drivers(id)`, NOT NULL | 司机 |
| `asset_id` | UUID | FK `assets(id)`, NOT NULL | 资产 |
| `assignment_type` | VARCHAR(32) | NOT NULL | `primary` / `temporary` / `shift` |
| `effective_from` | TIMESTAMPTZ | NOT NULL | 生效时间 |
| `effective_to` | TIMESTAMPTZ |  | 失效时间 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
INDEX (tenant_id, asset_id, effective_from DESC)
INDEX (tenant_id, driver_id, effective_from DESC)
CHECK (effective_to IS NULL OR effective_to > effective_from)
```

---

## 12. 多媒体与通道

### 12.1 media_channels

媒体通道。可与 `device_components.component_type = 'media_channel'` 对应。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 通道 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `device_id` | UUID | FK `devices(id)`, NOT NULL | 设备 |
| `component_id` | UUID | FK `device_components(id)` | 对应组件 |
| `channel_no` | VARCHAR(32) | NOT NULL | 通道号 |
| `name` | VARCHAR(128) |  | 名称 |
| `channel_type` | VARCHAR(64) | NOT NULL | `front_camera` / `cabin_camera` / `rear_camera` / `audio` |
| `status` | VARCHAR(32) | NOT NULL | `active` / `inactive` / `faulty` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 分辨率、编码等 |

约束：

```text
UNIQUE (tenant_id, device_id, channel_no)
INDEX (tenant_id, device_id, status)
```

### 12.2 media_objects / media_streams

媒体对象和直播流会话。

`media_objects`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 媒体 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `asset_id` | UUID | FK `assets(id)` | 资产 |
| `device_id` | UUID | FK `devices(id)` | 设备 |
| `driver_id` | UUID | FK `drivers(id)` | 司机 |
| `event_id` | UUID | FK `events(id)` | 事件 |
| `alert_id` | UUID | FK `alerts(id)` | 告警 |
| `channel_id` | UUID | FK `media_channels(id)` | 通道 |
| `media_type` | VARCHAR(32) | NOT NULL | `image` / `video` / `audio` / `snapshot` / `clip` / `evidence` |
| `storage_uri` | TEXT | NOT NULL | 存储地址 |
| `started_at` | TIMESTAMPTZ |  | 媒体开始时间 |
| `ended_at` | TIMESTAMPTZ |  | 媒体结束时间 |
| `duration_seconds` | DOUBLE PRECISION |  | 时长 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 编码、大小、缩略图等 |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 创建时间 |

`media_streams`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 流会话 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `device_id` | UUID | FK `devices(id)`, NOT NULL | 设备 |
| `channel_id` | UUID | FK `media_channels(id)` | 通道 |
| `stream_url` | TEXT |  | 播放地址 |
| `status` | VARCHAR(32) | NOT NULL | `starting` / `active` / `stopped` / `failed` |
| `started_at` | TIMESTAMPTZ |  | 开始 |
| `ended_at` | TIMESTAMPTZ |  | 结束 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

索引：

```text
INDEX (tenant_id, asset_id, started_at DESC) ON media_objects
INDEX (tenant_id, event_id) ON media_objects
INDEX (tenant_id, alert_id) ON media_objects
INDEX (tenant_id, device_id, status) ON media_streams
```

---

## 13. 指令与控制

### 13.1 commands

平台向设备下发的命令。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 命令 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `device_id` | UUID | FK `devices(id)`, NOT NULL | 设备 |
| `asset_id` | UUID | FK `assets(id)` | 资产快照 |
| `command_type` | VARCHAR(64) | NOT NULL | `position_query` / `reboot` / `take_photo` |
| `payload` | JSONB | NOT NULL DEFAULT `'{}'` | 命令参数 |
| `status` | VARCHAR(32) | NOT NULL | `created` / `queued` / `sent` / `acknowledged` / `failed` / `expired` / `cancelled` |
| `requested_by` | UUID | FK `accounts(id)` | 请求人 |
| `requested_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 请求时间 |
| `expires_at` | TIMESTAMPTZ |  | 过期时间 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |
| `created_at` / `updated_at` | TIMESTAMPTZ | NOT NULL | 时间戳 |

索引：

```text
INDEX (tenant_id, device_id, requested_at DESC)
INDEX (tenant_id, status, requested_at DESC)
INDEX (tenant_id, requested_by, requested_at DESC)
```

### 13.2 command_attempts / command_responses

命令可能多次发送，设备也可能多次响应。

`command_attempts`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 尝试 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `command_id` | UUID | FK `commands(id)`, NOT NULL | 命令 |
| `attempt_no` | INTEGER | NOT NULL | 第几次 |
| `protocol` | VARCHAR(32) | NOT NULL | 协议 |
| `payload` | JSONB | NOT NULL DEFAULT `'{}'` | 实际发送内容 |
| `status` | VARCHAR(32) | NOT NULL | `sent` / `failed` / `timeout` |
| `sent_at` | TIMESTAMPTZ |  | 发送时间 |
| `error_message` | TEXT |  | 错误 |

`command_responses`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 响应 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `command_id` | UUID | FK `commands(id)`, NOT NULL | 命令 |
| `attempt_id` | UUID | FK `command_attempts(id)` | 尝试 |
| `response_type` | VARCHAR(32) | NOT NULL | `ack` / `result` / `error` |
| `payload` | JSONB | NOT NULL DEFAULT `'{}'` | 响应内容 |
| `received_at` | TIMESTAMPTZ | NOT NULL DEFAULT `NOW()` | 接收时间 |

约束：

```text
UNIQUE (tenant_id, command_id, attempt_no) ON command_attempts
INDEX (tenant_id, command_id, received_at) ON command_responses
```

---

## 14. 字典、翻译、单位和地图

### 14.1 dictionaries / dictionary_items

系统字典 + 租户覆盖。

`dictionaries`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 字典 ID |
| `tenant_id` | UUID | FK `tenants(id)` | 为空表示系统字典 |
| `code` | VARCHAR(64) | NOT NULL | 字典编码 |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `description` | TEXT |  | 描述 |
| `is_system` | BOOLEAN | NOT NULL DEFAULT FALSE | 是否系统项 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

`dictionary_items`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 字典项 ID |
| `tenant_id` | UUID | FK `tenants(id)` | 为空表示系统项 |
| `dictionary_code` | VARCHAR(64) | NOT NULL | 字典编码 |
| `code` | VARCHAR(64) | NOT NULL | 项编码 |
| `canonical_code` | VARCHAR(64) |  | 映射到平台 canonical 类型 |
| `label` | VARCHAR(128) | NOT NULL | 显示名称 |
| `color` | VARCHAR(32) |  | 显示颜色 |
| `icon` | VARCHAR(64) |  | 图标 |
| `sort_order` | INTEGER | NOT NULL DEFAULT 0 | 排序 |
| `enabled` | BOOLEAN | NOT NULL DEFAULT TRUE | 是否启用 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

约束：

```text
UNIQUE (tenant_id, code) ON dictionaries WHERE tenant_id IS NOT NULL
UNIQUE (code) ON dictionaries WHERE tenant_id IS NULL
UNIQUE (tenant_id, dictionary_code, code) ON dictionary_items WHERE tenant_id IS NOT NULL
UNIQUE (dictionary_code, code) ON dictionary_items WHERE tenant_id IS NULL
INDEX (dictionary_code, canonical_code)
```

系统项 `tenant_id IS NULL`。租户项可覆盖显示属性，也可新增业务分类；核心状态机仍由平台约束控制。

### 14.2 translations

可配置多语言文本。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 翻译 ID |
| `tenant_id` | UUID | FK `tenants(id)` | 可为空 |
| `locale` | VARCHAR(16) | NOT NULL | `zh-CN` / `en-US` |
| `resource_type` | VARCHAR(64) | NOT NULL | `dictionary_item` / `permission` / `asset_type` |
| `resource_id` | UUID |  | 资源 ID |
| `resource_code` | VARCHAR(128) |  | 资源编码 |
| `field` | VARCHAR(64) | NOT NULL | `name` / `label` / `description` |
| `text` | TEXT | NOT NULL | 翻译文本 |

约束：

```text
UNIQUE (tenant_id, locale, resource_type, resource_id, field) WHERE tenant_id IS NOT NULL AND resource_id IS NOT NULL
UNIQUE (locale, resource_type, resource_id, field) WHERE tenant_id IS NULL AND resource_id IS NOT NULL
UNIQUE (tenant_id, locale, resource_type, resource_code, field) WHERE tenant_id IS NOT NULL AND resource_code IS NOT NULL
UNIQUE (locale, resource_type, resource_code, field) WHERE tenant_id IS NULL AND resource_code IS NOT NULL
```

### 14.3 unit_preferences

租户或用户单位偏好。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 偏好 ID |
| `tenant_id` | UUID | FK, NOT NULL | 租户 |
| `account_id` | UUID | FK `accounts(id)` | 用户级覆盖 |
| `distance_unit` | VARCHAR(32) | NOT NULL DEFAULT `'km'` | `km` / `mile` / `nautical_mile` |
| `speed_unit` | VARCHAR(32) | NOT NULL DEFAULT `'km_h'` | `km_h` / `mph` / `knot` |
| `volume_unit` | VARCHAR(32) | NOT NULL DEFAULT `'liter'` | `liter` / `gallon` |
| `temperature_unit` | VARCHAR(32) | NOT NULL DEFAULT `'celsius'` | `celsius` / `fahrenheit` |
| `length_unit` | VARCHAR(32) | NOT NULL DEFAULT `'meter'` | `meter` / `feet` |
| `updated_at` | TIMESTAMPTZ | NOT NULL | 更新时间 |

约束：

```text
UNIQUE (tenant_id, account_id) WHERE account_id IS NOT NULL
UNIQUE (tenant_id) WHERE account_id IS NULL
```

### 14.4 map_providers / map_layers / tenant_map_settings

地图提供商和租户地图配置。

`map_providers`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 地图提供商 ID |
| `code` | VARCHAR(64) | NOT NULL, UNIQUE | `osm` / `mapbox` / `google` / `amap` / `baidu` |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `default_coord_system` | VARCHAR(16) | NOT NULL | `wgs84` / `gcj02` / `bd09` |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

`map_layers`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 图层 ID |
| `provider_id` | UUID | FK `map_providers(id)`, NOT NULL | 提供商 |
| `code` | VARCHAR(64) | NOT NULL | 图层编码 |
| `name` | VARCHAR(128) | NOT NULL | 名称 |
| `layer_type` | VARCHAR(32) | NOT NULL | `tile` / `wms` / `wmts` / `vector` |
| `url_template` | TEXT |  | 地址模板 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

`tenant_map_settings`：

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `tenant_id` | UUID | PK, FK `tenants(id)` | 租户 |
| `default_provider_id` | UUID | FK `map_providers(id)` | 默认地图 |
| `default_layer_id` | UUID | FK `map_layers(id)` | 默认图层 |
| `display_coord_system` | VARCHAR(16) | NOT NULL | 展示坐标系 |
| `settings` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展配置 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | 更新时间 |

---

## 15. 未知设备治理

### 15.1 unknown_devices

未知设备聚合记录。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 未知设备 ID |
| `tenant_hint` | UUID | FK `tenants(id)` | 租户线索 |
| `protocol` | VARCHAR(32) | NOT NULL | 协议 |
| `identity_type` | VARCHAR(32) | NOT NULL | 身份类型 |
| `raw_value` | VARCHAR(255) | NOT NULL | 原始值 |
| `normalized_value` | VARCHAR(255) | NOT NULL | 归一化值 |
| `first_seen_at` | TIMESTAMPTZ | NOT NULL | 首次出现 |
| `last_seen_at` | TIMESTAMPTZ | NOT NULL | 最近出现 |
| `seen_count` | BIGINT | NOT NULL DEFAULT 1 | 出现次数 |
| `status` | VARCHAR(32) | NOT NULL | `new` / `ignored` / `claimed` / `blocked` |
| `claimed_device_id` | UUID | FK `devices(id)` | 认领后的设备 |
| `claimed_by` | UUID | FK `accounts(id)` | 认领人 |
| `claimed_at` | TIMESTAMPTZ |  | 认领时间 |
| `metadata` | JSONB | NOT NULL DEFAULT `'{}'` | 扩展 |

约束与索引：

```text
UNIQUE (tenant_hint, protocol, identity_type, normalized_value) WHERE tenant_hint IS NOT NULL
UNIQUE (protocol, identity_type, normalized_value) WHERE tenant_hint IS NULL
INDEX (protocol, identity_type, normalized_value)
INDEX (tenant_hint, status, last_seen_at DESC)
```

### 15.2 unknown_device_observations

未知设备观测样本。用于排查和认领，不进入正式 telemetry 主表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | UUID | PK | 样本 ID |
| `unknown_device_id` | UUID | FK `unknown_devices(id)`, NOT NULL | 未知设备 |
| `received_at` | TIMESTAMPTZ | NOT NULL | 接收时间 |
| `remote_addr` | INET |  | 来源地址 |
| `gateway_id` | VARCHAR(64) |  | 网关 |
| `sample_payload` | JSONB | NOT NULL DEFAULT `'{}'` | 样本 |
| `raw_message_id` | UUID | FK `telemetry_raw_messages(id)` | 原始报文 |

索引：

```text
INDEX (unknown_device_id, received_at DESC)
```

治理规则：

- 未知设备默认不进入正式 `telemetry_observations`。
- 可以保存短保留样本，用于排查和认领。
- 认领后创建或绑定 `devices` 与 `device_identities`。
- 被阻断身份应进入 `device_identities.status = 'blocked'` 或独立阻断列表。

---

## 16. 当前 MVP 到目标 Schema 的迁移映射

| 当前表/字段 | 目标 Schema | 迁移说明 |
|---|---|---|
| `tenant_id VARCHAR('default')` | `tenants.id UUID` + `tenants.slug` | 先创建 default 租户，再回填 UUID |
| `fleets` | `organizations` | `organizations.type = 'fleet'` |
| `vehicles` | `assets` + `vehicle_profiles` + `asset_device_bindings` | 车辆变为资产类型 |
| `vehicles.device_id` | `asset_device_bindings` | 迁移为历史绑定 active 记录 |
| `devices.imei` | `device_identities` | `identity_type = 'imei'` |
| `devices.phone` | `device_identities` | `identity_type = 'phone'` 或 `msisdn` |
| `devices.protocol` | `devices.protocol_hint` + `device_identities.protocol` | 协议拆到设备预期和身份匹配 |
| `telemetry` | `telemetry_observations` | 增加 UUID 设备、资产快照、PostGIS 点位 |
| `telemetry.lat/lng` | `telemetry_observations.position` | 同时可保留 lat/lng 兼容 |
| `alerts.acknowledged` | `alerts.status` + `alert_events` | 告警生命周期状态机 |
| `geofences.geometry` | `geofences.geometry` + `geofence_scopes` | 增加作用范围 |
| `users` | `accounts` | 登录账号命名更清晰 |
| `user_roles` | `account_roles` | 增加 scope |

建议迁移阶段：

1. 新增 `tenants`，创建 `slug = 'default'`。
2. 新建目标主数据表，不立即删除旧表。
3. 回填 `organizations`、`asset_types`、`assets`、`vehicle_profiles`、`devices`、`device_identities`。
4. 根据旧 `vehicles.device_id` 回填 `asset_device_bindings`。
5. 新写入路径直接写入目标表，特别是 `telemetry_observations`、状态快照、事件和告警。
6. API、repository、gateway 和 web 一步切到目标模型，不做长期旧 API 兼容层。
7. 验证 demo、smoke、前端页面后，再移除旧表、旧 repository 和旧路径。

---

## 17. P0 Migration 拆分建议

后续真正写 SQL migration 时，建议按依赖和风险拆分：

| 顺序 | Migration | 内容 |
|---|---|---|
| 1 | `tenancy_core` | `tenants`、`organizations`、`accounts`、权限 scope |
| 2 | `asset_core` | `asset_types`、`assets`、`vehicle_profiles`、`asset_groups` |
| 3 | `device_core` | 厂商、型号、设备、身份、组件、SIM |
| 4 | `binding_state` | 资产设备绑定、状态快照 |
| 5 | `telemetry_observations` | Timescale hypertable、PostGIS 点位、索引 |
| 6 | `events_alerts` | 事件、告警规则、告警生命周期 |
| 7 | `geospatial_media_commands` | 围栏、媒体、命令 |
| 8 | `dictionaries_settings` | 字典、翻译、单位、地图 |
| 9 | `unknown_device_governance` | 未知设备治理 |
| 10 | `backfill_mvp_data` | 当前 MVP 数据回填 |

每一步都应有对应 down migration 或明确不可逆说明。

---

## 18. 待进入 DDL 前的确认项

以下确认项已经进入 DDL 设计基线：

1. 新 DDL 使用 `pgcrypto gen_random_uuid()`；当前 `uuid-ossp` 仅作为旧 migration 兼容保留。
2. `telemetry_observations` chunk interval 先按 1 天设计。
3. `telemetry_raw_messages` 采用“大报文对象存储”策略：数据库保留元数据、对象 URI、hash、大小和必要解析摘要；小报文或失败样本可按配置短期入库。
4. 旧 API 不做长期兼容层，直接一步到位围绕目标模型重设 API：`assets` 替代 `vehicles` 根模型，`organizations.type = 'fleet'` 替代 `fleets` 根模型。
5. P0 暂不启用 Row Level Security；所有 repository 查询必须显式带 `tenant_id`，并在代码 review 和测试中重点约束。
6. 直接做 demo seed v2，按目标 schema 生成租户、组织、资产、设备、身份、绑定、telemetry、告警和围栏示例数据。

### 18.1 代码改造原则

数据库结构确定后，gateway、API 和 web 应围绕目标数据模型调整，而不是继续在旧 `vehicles + fleets + telemetry(device_id string)` 模型上打补丁。

建议改造顺序：

1. 先落目标 DDL 和 demo seed v2，确保数据库可以从空库启动。
2. 调整 repository/domain service，让后端内部以 `assets`、`devices`、`device_identities`、`asset_device_bindings`、`telemetry_observations` 为核心。
3. 调整 gateway ingest：先通过 `device_identities` 解析设备，再根据 `asset_device_bindings` 写入资产快照 telemetry。
4. 调整 API contract：对外暴露资产、组织、设备、身份、绑定、telemetry、告警等目标资源；车辆作为 `asset_type = vehicle` 的一种视图或筛选。
5. 调整 web：导航和页面可以仍展示“车辆/车队”业务概念，但数据来源应变为 `assets(vehicle)` 和 `organizations(fleet)`。
6. 最后移除旧表、旧 repository 和旧 API 路径，避免新旧模型长期并存造成语义漂移。

---

## 19. 核心结论

P0 Schema 应先解决真实系统最关键的结构性问题：

- `tenant_id` 从字符串升级为 UUID 外键，`slug` 只做可读标识。
- `fleets` 迁移为 `organizations.type = 'fleet'`。
- `vehicles` 迁移为 `assets + vehicle_profiles`。
- `devices` 与 `device_identities` 分离，解决多协议、多身份和未知设备治理。
- MDVR 这类复合设备用一条主设备加 `device_components` 管理摄像头、IO、串口传感器和算法模块。
- `asset_device_bindings` 保留历史绑定，telemetry 写入时保存资产快照。
- `telemetry_observations` 采用 TimescaleDB hypertable，使用 PostGIS 点位和 `tenant_id + device_id + ts + ingest_seq` 去重。
- `events` 与 `alerts` 分离，告警有规则、实例和生命周期事件。
- 字典采用系统字典加租户覆盖，展示可配置，核心状态机仍受平台约束。
