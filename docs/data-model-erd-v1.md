# OpenFMS 数据模型 ERD v1

**版本:** 1.0  
**日期:** 2026-07-05  
**状态:** ERD 草案，基于 `docs/data-model-blueprint-v1.md`  

---

## 1. 目标与边界

本文是 OpenFMS 多形态 IoT 资产平台的数据模型 ERD 草案，目标是把蓝图中的实体、关系、主外键和分域边界固化为可评审的关系模型。

本文件不直接定义 SQL DDL，不替代 migration。字段类型、索引、分区、TimescaleDB hypertable、PostGIS 细节和迁移脚本将在后续 `data-model-schema-v1.md` 与 migration plan 中定义。

设计目标：

- 以 `assets` 作为平台业务核心，车辆只是第一种资产类型。
- 以 `devices` 作为 IoT 数据来源，协议身份由 `device_identities` 独立表达。
- 用历史绑定关系表达资产-设备、司机-资产、资产分组、路线分配。
- 用 telemetry 事实流、状态快照、事件、告警、多媒体对象支撑位置、轨迹、视频、报警和运营分析。
- 保留单租户 MVP 的落地性，同时为多租户、多组织、多设备类型、多资产类型扩展留出结构。

---

## 2. 关系建模约定

### 2.1 命名约定

- 表名使用复数蛇形命名，例如 `assets`、`device_identities`。
- 主键默认使用 `id`。
- 多租户业务表默认包含 `tenant_id`。
- 历史关系表使用 `effective_from` / `effective_to`。
- 快照表使用 `*_snapshots`。
- 事件和告警分离：`events` 记录事实，`alerts` 记录需要处理的异常。

### 2.2 字典与枚举边界

核心状态机字段采用平台枚举 + DB CHECK，字典只负责显示、颜色、排序和多语言：

```text
asset.status
asset.lifecycle_status
device.status
device.lifecycle_status
device_identity.status
alert.status
command.status
```

租户业务分类和展示配置进入字典：

```text
fuel_type
license_class
vehicle_usage_type
color
unit_type
map_provider
language
```

`asset_types.code`、`device_models.device_type`、`alert.type` 属于平台 canonical 类型，可以通过字典扩展显示或映射，但不应由租户随意改变其核心语义。

### 2.3 快照字段约定

`telemetry_observations.asset_type` 与 `telemetry_observations.device_type` 是写入时快照字段：

- `asset_type` 权威来源是 `assets.asset_type_id -> asset_types.code`。
- `device_type` 权威来源是 `devices.model_id -> device_models.device_type`。
- telemetry 中保留这两个字段用于高频查询、报表聚合、数据源分析和历史语义稳定。

### 2.4 复合设备约定

MDVR、视频网关、采集器这类复合设备只登记一条主 `devices` 记录。摄像头通道、IO、RS232/RS485/CAN 外设、ADAS/DMS 算法模块作为 `device_components` 或 `media_channels` 管理。

只有具备独立通信、独立身份、独立生命周期、独立库存或资产管理需求的硬件，才登记为独立 `devices`。

---

## 3. ERD 总览

```mermaid
erDiagram
  TENANTS ||--o{ ORGANIZATIONS : owns
  TENANTS ||--o{ ACCOUNTS : owns
  TENANTS ||--o{ ASSETS : owns
  TENANTS ||--o{ DEVICES : owns
  TENANTS ||--o{ PERSONS : owns
  TENANTS ||--o{ GEOFENCES : owns
  TENANTS ||--o{ ALERT_RULES : owns
  TENANTS ||--o{ DICTIONARIES : owns
  TENANTS ||--o{ TENANT_SETTINGS : owns

  ORGANIZATIONS ||--o{ ORGANIZATIONS : parent
  ORGANIZATIONS ||--o{ ASSETS : contains
  ORGANIZATIONS ||--o{ DEVICES : contains
  ORGANIZATIONS ||--o{ PERSONS : contains

  ASSET_TYPES ||--o{ ASSETS : classifies
  ASSETS ||--o| VEHICLE_PROFILES : extends
  ASSETS ||--o{ ASSET_DEVICE_BINDINGS : binds
  DEVICES ||--o{ ASSET_DEVICE_BINDINGS : installed_on
  DEVICES ||--o{ DEVICE_IDENTITIES : has
  DEVICES ||--o{ DEVICE_COMPONENTS : has
  DEVICES ||--o{ DEVICE_SESSIONS : connects

  ASSETS ||--o| ASSET_STATE_SNAPSHOTS : current_state
  DEVICES ||--o| DEVICE_STATE_SNAPSHOTS : current_state
  ASSETS ||--o{ TELEMETRY_OBSERVATIONS : observed_as
  DEVICES ||--o{ TELEMETRY_OBSERVATIONS : produces
  DEVICE_IDENTITIES ||--o{ TELEMETRY_OBSERVATIONS : identifies

  ASSETS ||--o{ EVENTS : emits
  DEVICES ||--o{ EVENTS : emits
  EVENTS ||--o{ ALERTS : triggers
  ALERT_RULES ||--o{ ALERTS : creates
  ALERTS ||--o{ ALERT_EVENTS : history

  ASSETS ||--o{ MEDIA_OBJECTS : has_media
  DEVICES ||--o{ MEDIA_OBJECTS : captures
  EVENTS ||--o{ MEDIA_OBJECTS : evidence
  ALERTS ||--o{ MEDIA_OBJECTS : evidence
```

---

## 4. 租户、组织与权限 ERD

```mermaid
erDiagram
  TENANTS {
    uuid id PK
    string slug
    string name
    string status
    string default_locale
    string default_timezone
    json metadata
  }

  ORGANIZATIONS {
    uuid id PK
    string tenant_id FK
    uuid parent_id FK
    string name
    string code
    string type
    string status
    string path
    int depth
    int sort_order
    json metadata
  }

  ACCOUNTS {
    uuid id PK
    string tenant_id FK
    string username
    string password_hash
    string email
    string phone
    string display_name
    string locale
    string timezone
    string status
  }

  ACCOUNT_ORG_MEMBERSHIPS {
    uuid id PK
    string tenant_id FK
    uuid account_id FK
    uuid org_id FK
    string status
    timestamptz effective_from
    timestamptz effective_to
  }

  ROLES {
    uuid id PK
    string tenant_id FK
    string name
    string code
    string status
  }

  PERMISSIONS {
    uuid id PK
    string code
    string description
  }

  ROLE_PERMISSIONS {
    uuid role_id FK
    uuid permission_id FK
  }

  ACCOUNT_ROLES {
    uuid id PK
    string tenant_id FK
    uuid account_id FK
    uuid role_id FK
    string scope_type
    uuid scope_id
    timestamptz effective_from
    timestamptz effective_to
  }

  AUDIT_LOGS {
    uuid id PK
    string tenant_id FK
    uuid actor_account_id FK
    string action
    string target_type
    uuid target_id
    json payload
    timestamptz created_at
  }

  TENANTS ||--o{ ORGANIZATIONS : owns
  ORGANIZATIONS ||--o{ ORGANIZATIONS : parent
  TENANTS ||--o{ ACCOUNTS : owns
  ORGANIZATIONS ||--o{ ACCOUNT_ORG_MEMBERSHIPS : has_members
  ACCOUNTS ||--o{ ACCOUNT_ORG_MEMBERSHIPS : joins
  TENANTS ||--o{ ROLES : owns
  ROLES ||--o{ ROLE_PERMISSIONS : grants
  PERMISSIONS ||--o{ ROLE_PERMISSIONS : included
  ACCOUNTS ||--o{ ACCOUNT_ROLES : receives
  ROLES ||--o{ ACCOUNT_ROLES : assigned
  ACCOUNTS ||--o{ AUDIT_LOGS : acts
```

设计要点：

- `tenants.id` 是业务表外键，使用 UUID；`tenants.slug` 是可读标识，例如 `default`。
- `organizations.path` 是普通文本 materialized path，配合 `tenant_id + path` 索引支持组织树查询和权限范围过滤。
- `account_roles.scope_type/scope_id` 用于表达租户、组织、资产分组、资产、设备等资源范围。
- `permissions.code` 是平台级稳定权限编码，不按租户重复建。

---

## 5. 资产中心 ERD

```mermaid
erDiagram
  ASSET_TYPES {
    uuid id PK
    string code
    string name
    string category
    string icon
    json schema
    bool is_system
  }

  ASSETS {
    uuid id PK
    string tenant_id FK
    uuid org_id FK
    uuid asset_type_id FK
    string name
    string code
    string status
    string lifecycle_status
    json metadata
  }

  VEHICLE_PROFILES {
    uuid asset_id PK FK
    string plate_no
    string vin
    string brand
    string model
    string color
    string fuel_type
    string engine_no
    numeric gross_weight
    numeric rated_load
    int seat_count
    date registration_date
    date inspection_expiry
    date insurance_expiry
  }

  ASSET_GROUPS {
    uuid id PK
    string tenant_id FK
    uuid org_id FK
    string name
    string code
    string group_type
    string status
    json metadata
  }

  ASSET_GROUP_MEMBERSHIPS {
    uuid id PK
    string tenant_id FK
    uuid group_id FK
    uuid asset_id FK
    timestamptz effective_from
    timestamptz effective_to
  }

  ASSET_RELATIONS {
    uuid id PK
    string tenant_id FK
    uuid source_asset_id FK
    uuid target_asset_id FK
    string relation_type
    timestamptz effective_from
    timestamptz effective_to
  }

  TENANTS ||--o{ ASSETS : owns
  ORGANIZATIONS ||--o{ ASSETS : contains
  ASSET_TYPES ||--o{ ASSETS : classifies
  ASSETS ||--o| VEHICLE_PROFILES : vehicle_details
  TENANTS ||--o{ ASSET_GROUPS : owns
  ASSET_GROUPS ||--o{ ASSET_GROUP_MEMBERSHIPS : includes
  ASSETS ||--o{ ASSET_GROUP_MEMBERSHIPS : member_of
  ASSETS ||--o{ ASSET_RELATIONS : source
  ASSETS ||--o{ ASSET_RELATIONS : target
```

设计要点：

- `assets.code` 是租户内稳定业务编号，建议唯一：`unique (tenant_id, code)`。
- `vehicle_profiles.asset_id` 与 `assets.id` 一对一，车辆只是资产扩展之一。
- `asset_group_memberships` 使用有效期，避免把车队/分组历史覆盖掉。
- `asset_relations` 用于拖挂、主从设备、人员和工具等资产间关系，P1/P2 可落地。

---

## 6. IoT 设备中心 ERD

```mermaid
erDiagram
  DEVICE_VENDORS {
    uuid id PK
    string name
    string code
    string status
    json metadata
  }

  DEVICE_MODELS {
    uuid id PK
    uuid vendor_id FK
    string model_code
    string name
    string device_type
    json supported_protocols
    json capabilities
  }

  DEVICES {
    uuid id PK
    string tenant_id FK
    uuid org_id FK
    uuid vendor_id FK
    uuid model_id FK
    string name
    string serial_no
    string protocol_hint
    string status
    string lifecycle_status
    json metadata
  }

  DEVICE_IDENTITIES {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    string protocol
    string identity_type
    string raw_value
    string normalized_value
    string status
    timestamptz first_seen_at
    timestamptz last_seen_at
    timestamptz verified_at
    json metadata
  }

  DEVICE_CAPABILITIES {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    string capability
    string status
    json config
  }

  DEVICE_COMPONENTS {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    string component_type
    string channel_no
    string name
    string semantic_type
    string bus_type
    string direction
    string unit
    json calibration
    string status
    json metadata
  }

  SIMS {
    uuid id PK
    string tenant_id FK
    string iccid
    string msisdn
    string operator
    string status
    string data_plan
    json metadata
  }

  DEVICE_SIM_BINDINGS {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    uuid sim_id FK
    string status
    timestamptz effective_from
    timestamptz effective_to
  }

  DEVICE_SESSIONS {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    uuid identity_id FK
    string protocol
    string gateway_id
    string remote_addr
    timestamptz connected_at
    timestamptz disconnected_at
    string disconnect_reason
    timestamptz last_heartbeat_at
  }

  DEVICE_VENDORS ||--o{ DEVICE_MODELS : makes
  DEVICE_VENDORS ||--o{ DEVICES : vendor
  DEVICE_MODELS ||--o{ DEVICES : model
  TENANTS ||--o{ DEVICES : owns
  ORGANIZATIONS ||--o{ DEVICES : contains
  DEVICES ||--o{ DEVICE_IDENTITIES : has
  DEVICES ||--o{ DEVICE_CAPABILITIES : overrides
  DEVICES ||--o{ DEVICE_COMPONENTS : has
  DEVICES ||--o{ DEVICE_SIM_BINDINGS : uses
  SIMS ||--o{ DEVICE_SIM_BINDINGS : assigned
  DEVICES ||--o{ DEVICE_SESSIONS : connects
  DEVICE_IDENTITIES ||--o{ DEVICE_SESSIONS : authenticates
```

设计要点：

- `device_models.device_type` 是设备类型的权威来源，`devices` 不重复存 `device_type`。
- `device_models.supported_protocols` 表示型号理论支持；`devices.protocol_hint` 表示当前预期接入；`device_identities.protocol` 用于实际身份匹配。
- `device_identities` 匹配键为 `protocol + identity_type + normalized_value`。
- `device_components` 用于 MDVR 摄像头通道、IO、RS232/RS485/CAN 外设和 ADAS/DMS 算法模块。
- SIM 主关系绑定到设备，通过 `device_sim_bindings` 保留历史。

---

## 7. 资产设备绑定与状态快照 ERD

```mermaid
erDiagram
  ASSET_DEVICE_BINDINGS {
    uuid id PK
    string tenant_id FK
    uuid asset_id FK
    uuid device_id FK
    string binding_role
    string status
    timestamptz effective_from
    timestamptz effective_to
    timestamptz installed_at
    timestamptz removed_at
    uuid installed_by FK
    uuid removed_by FK
    string notes
  }

  ASSET_STATE_SNAPSHOTS {
    uuid asset_id PK FK
    string tenant_id FK
    timestamptz last_telemetry_at
    geometry last_position
    string coord_system
    geometry display_position
    string display_coord_system
    numeric speed
    numeric heading
    numeric altitude
    string online_status
    string motion_status
    bool ignition
    numeric fuel_level
    numeric battery_level
    numeric odometer
    uuid current_driver_id FK
    uuid current_device_id FK
    timestamptz updated_at
  }

  DEVICE_STATE_SNAPSHOTS {
    uuid device_id PK FK
    string tenant_id FK
    string online_status
    timestamptz last_seen_at
    uuid last_session_id FK
    numeric signal_strength
    numeric battery_level
    string firmware_version
    string network_type
    string ip_address
    timestamptz updated_at
  }

  ASSETS ||--o{ ASSET_DEVICE_BINDINGS : has_binding
  DEVICES ||--o{ ASSET_DEVICE_BINDINGS : bound_to
  ACCOUNTS ||--o{ ASSET_DEVICE_BINDINGS : installed_by
  ASSETS ||--o| ASSET_STATE_SNAPSHOTS : current_state
  DEVICES ||--o| DEVICE_STATE_SNAPSHOTS : current_state
  DEVICES ||--o{ ASSET_STATE_SNAPSHOTS : current_primary
  DEVICE_SESSIONS ||--o| DEVICE_STATE_SNAPSHOTS : last_session
```

设计要点：

- 同一个资产同一时间只能有一个 active `primary_tracker`。
- 同一个设备同一时间通常只能绑定一个主资产，特殊设备类型可配置为多绑定。
- `asset_state_snapshots` 面向地图和运营看板，`device_state_snapshots` 面向设备运维。
- `current_device_id` 是快照字段，权威历史仍在 `asset_device_bindings`。

---

## 8. Telemetry、事件与告警 ERD

```mermaid
erDiagram
  TELEMETRY_OBSERVATIONS {
    string tenant_id FK
    uuid org_id FK
    uuid asset_id FK
    uuid device_id FK
    uuid identity_id FK
    string asset_type
    string device_type
    string protocol
    string observed_device_id
    timestamptz ts
    timestamptz received_at
    int ingest_seq
    uuid observation_id
    geometry position
    string coord_system
    geometry display_position
    string display_coord_system
    numeric lat
    numeric lng
    numeric altitude
    numeric speed
    numeric heading
    numeric accuracy
    int satellites
    bool ignition
    numeric odometer
    numeric fuel_level
    numeric battery_level
    json sensor_payload
    json quality
    uuid raw_message_id FK
  }

  TELEMETRY_RAW_MESSAGES {
    uuid id PK
    string tenant_id FK
    uuid identity_id FK
    string protocol
    timestamptz received_at
    binary payload_bytes
    json payload_json
    string parse_status
    string error_message
  }

  EVENT_TYPES {
    uuid id PK
    string code
    string category
    string default_severity
    bool is_system
  }

  EVENTS {
    uuid id PK
    string tenant_id FK
    uuid asset_id FK
    uuid device_id FK
    uuid driver_id FK
    uuid event_type_id FK
    string severity
    timestamptz ts
    string source
    json payload
    string correlation_id
  }

  ALERT_RULES {
    uuid id PK
    string tenant_id FK
    string name
    string type
    string severity
    bool enabled
    json condition
    json schedule
    int dedup_window
    json metadata
  }

  ALERT_RULE_SCOPES {
    uuid id PK
    string tenant_id FK
    uuid rule_id FK
    string scope_type
    uuid scope_id
  }

  ALERTS {
    uuid id PK
    string tenant_id FK
    uuid asset_id FK
    uuid device_id FK
    uuid driver_id FK
    uuid rule_id FK
    uuid event_id FK
    string type
    string severity
    string status
    string fingerprint
    string title
    string description
    timestamptz triggered_at
    timestamptz last_seen_at
    timestamptz acknowledged_at
    uuid acknowledged_by FK
    timestamptz cleared_at
    uuid cleared_by FK
    json metadata
  }

  ALERT_EVENTS {
    uuid id PK
    string tenant_id FK
    uuid alert_id FK
    string event_type
    uuid actor_account_id FK
    string note
    json payload
    timestamptz created_at
  }

  ASSETS ||--o{ TELEMETRY_OBSERVATIONS : observed
  DEVICES ||--o{ TELEMETRY_OBSERVATIONS : produces
  DEVICE_IDENTITIES ||--o{ TELEMETRY_OBSERVATIONS : identifies
  TELEMETRY_RAW_MESSAGES ||--o| TELEMETRY_OBSERVATIONS : parsed_into

  EVENT_TYPES ||--o{ EVENTS : classifies
  ASSETS ||--o{ EVENTS : emits
  DEVICES ||--o{ EVENTS : emits
  DRIVERS ||--o{ EVENTS : involved
  EVENTS ||--o{ ALERTS : triggers

  ALERT_RULES ||--o{ ALERT_RULE_SCOPES : applies_to
  ALERT_RULES ||--o{ ALERTS : creates
  ALERTS ||--o{ ALERT_EVENTS : lifecycle
  ACCOUNTS ||--o{ ALERTS : acknowledges
  ACCOUNTS ||--o{ ALERT_EVENTS : acts
```

设计要点：

- `telemetry_observations` 是 TimescaleDB hypertable 候选，推荐时间维度为 `ts`。
- 主键/唯一约束遵循 TimescaleDB 原则，必须包含时间分区字段。推荐使用 `tenant_id + device_id + ts + ingest_seq` 作为去重和排序基础；`observation_id` 可作为外部引用 UUID，但不作为主键依赖。
- `asset_id`、`asset_type`、`device_type` 是写入时快照，用于历史语义和高频查询。
- 原始定位建议存 WGS84 `position geometry(Point, 4326)`；国内地图展示可存或实时计算 `display_position`，例如高德/腾讯使用 GCJ-02，百度使用 BD-09。
- `sensor_payload` 承载 MDVR IO、RS232 油感、门磁、ADAS/DMS 等扩展数据；需要处理的结果进入 `events` 或 `alerts`。
- `events` 是事实流；`alerts` 是处理流，有状态机和生命周期事件。
- `alerts.fingerprint` 用于去重、合并和重复告警窗口。

---

## 9. 地理空间、路线与任务 ERD

```mermaid
erDiagram
  GEOFENCES {
    uuid id PK
    string tenant_id FK
    string name
    string type
    geometry geometry
    string status
    json metadata
  }

  GEOFENCE_SCOPES {
    uuid id PK
    string tenant_id FK
    uuid geofence_id FK
    string scope_type
    uuid scope_id
  }

  PLACES {
    uuid id PK
    string tenant_id FK
    uuid org_id FK
    string name
    string category
    geometry location
    json metadata
  }

  ROUTES {
    uuid id PK
    string tenant_id FK
    uuid org_id FK
    string name
    string route_type
    string status
    json metadata
  }

  ROUTE_POINTS {
    uuid id PK
    string tenant_id FK
    uuid route_id FK
    int sequence
    geometry location
    json metadata
  }

  ROUTE_STOPS {
    uuid id PK
    string tenant_id FK
    uuid route_id FK
    uuid place_id FK
    int sequence
    int planned_dwell_seconds
    json metadata
  }

  ROUTE_ASSIGNMENTS {
    uuid id PK
    string tenant_id FK
    uuid route_id FK
    string assignee_type
    uuid assignee_id
    timestamptz effective_from
    timestamptz effective_to
    string status
  }

  MISSIONS {
    uuid id PK
    string tenant_id FK
    uuid route_id FK
    string name
    string status
    timestamptz planned_start_at
    timestamptz planned_end_at
  }

  MISSION_EXECUTIONS {
    uuid id PK
    string tenant_id FK
    uuid mission_id FK
    uuid asset_id FK
    uuid driver_id FK
    string status
    timestamptz started_at
    timestamptz ended_at
    json result
  }

  GEOFENCES ||--o{ GEOFENCE_SCOPES : applies_to
  TENANTS ||--o{ PLACES : owns
  ORGANIZATIONS ||--o{ PLACES : contains
  ROUTES ||--o{ ROUTE_POINTS : path
  ROUTES ||--o{ ROUTE_STOPS : stops
  PLACES ||--o{ ROUTE_STOPS : stop_place
  ROUTES ||--o{ ROUTE_ASSIGNMENTS : assigned
  ROUTES ||--o{ MISSIONS : template
  MISSIONS ||--o{ MISSION_EXECUTIONS : executed
  ASSETS ||--o{ MISSION_EXECUTIONS : executes
  DRIVERS ||--o{ MISSION_EXECUTIONS : drives
```

设计要点：

- 围栏不应默认全租户生效，必须通过 `geofence_scopes` 绑定组织、资产分组、资产、资产类型或路线。
- `places` 是业务地点，可被路线停靠点、围栏、任务和报表共享。
- 路线和任务域第一阶段可不完全落地，但 ERD 保留扩展边界。

---

## 10. 人员与司机 ERD

```mermaid
erDiagram
  PERSONS {
    uuid id PK
    string tenant_id FK
    uuid org_id FK
    string name
    string phone
    string email
    string employee_no
    string status
    json metadata
  }

  DRIVERS {
    uuid id PK
    string tenant_id FK
    uuid person_id FK
    string license_no
    string license_class
    date license_expiry
    string status
  }

  DRIVER_LICENSES {
    uuid id PK
    string tenant_id FK
    uuid driver_id FK
    string license_no
    string license_class
    date issued_at
    date expires_at
    json metadata
  }

  DRIVER_ASSET_ASSIGNMENTS {
    uuid id PK
    string tenant_id FK
    uuid driver_id FK
    uuid asset_id FK
    string assignment_type
    timestamptz effective_from
    timestamptz effective_to
    string status
  }

  DRIVER_BEHAVIOR_EVENTS {
    uuid id PK
    string tenant_id FK
    uuid driver_id FK
    uuid asset_id FK
    uuid event_id FK
    string behavior_type
    string severity
    timestamptz ts
    json payload
  }

  DRIVER_BEHAVIOR_SCORES {
    uuid id PK
    string tenant_id FK
    uuid driver_id FK
    date period_start
    date period_end
    numeric score
    json metrics
  }

  PERSONS ||--o| DRIVERS : has_driver_profile
  DRIVERS ||--o{ DRIVER_LICENSES : has
  DRIVERS ||--o{ DRIVER_ASSET_ASSIGNMENTS : assigned
  ASSETS ||--o{ DRIVER_ASSET_ASSIGNMENTS : operated_by
  DRIVERS ||--o{ DRIVER_BEHAVIOR_EVENTS : generates
  EVENTS ||--o{ DRIVER_BEHAVIOR_EVENTS : source
  DRIVERS ||--o{ DRIVER_BEHAVIOR_SCORES : scored
```

设计要点：

- `accounts` 是可登录账号，`persons` 是人员档案，`drivers` 是人员的司机身份，不应混为一张表。
- `driver_asset_assignments` 使用有效期，支撑班次、临时驾驶和历史责任归属。
- 驾驶行为可由 telemetry、ADAS/DMS、视频事件或人工导入生成。

---

## 11. 多媒体与指令控制 ERD

```mermaid
erDiagram
  MEDIA_CHANNELS {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    string channel_no
    string name
    string type
    string status
    json capabilities
    json metadata
  }

  MEDIA_OBJECTS {
    uuid id PK
    string tenant_id FK
    uuid asset_id FK
    uuid device_id FK
    uuid driver_id FK
    uuid event_id FK
    uuid alert_id FK
    uuid channel_id FK
    string media_type
    string storage_uri
    timestamptz started_at
    timestamptz ended_at
    int duration_seconds
    json metadata
  }

  MEDIA_STREAMS {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    uuid channel_id FK
    string stream_url
    string status
    timestamptz started_at
    timestamptz ended_at
  }

  COMMANDS {
    uuid id PK
    string tenant_id FK
    uuid device_id FK
    uuid asset_id FK
    string command_type
    json payload
    string status
    uuid requested_by FK
    timestamptz requested_at
    timestamptz expires_at
  }

  COMMAND_ATTEMPTS {
    uuid id PK
    string tenant_id FK
    uuid command_id FK
    int attempt_no
    string status
    timestamptz sent_at
    string error_message
  }

  COMMAND_RESPONSES {
    uuid id PK
    string tenant_id FK
    uuid command_id FK
    uuid attempt_id FK
    string response_status
    json payload
    timestamptz received_at
  }

  DEVICES ||--o{ MEDIA_CHANNELS : has
  MEDIA_CHANNELS ||--o{ MEDIA_OBJECTS : captures
  MEDIA_CHANNELS ||--o{ MEDIA_STREAMS : streams
  ASSETS ||--o{ MEDIA_OBJECTS : has_media
  DEVICES ||--o{ MEDIA_OBJECTS : records
  EVENTS ||--o{ MEDIA_OBJECTS : evidence
  ALERTS ||--o{ MEDIA_OBJECTS : evidence
  DEVICES ||--o{ COMMANDS : receives
  ASSETS ||--o{ COMMANDS : context
  ACCOUNTS ||--o{ COMMANDS : requests
  COMMANDS ||--o{ COMMAND_ATTEMPTS : attempts
  COMMANDS ||--o{ COMMAND_RESPONSES : responses
  COMMAND_ATTEMPTS ||--o{ COMMAND_RESPONSES : receives
```

设计要点：

- `media_channels` 表达视频/音频通道；也可与 `device_components` 中 `component_type = media_channel` 的组件对应。
- `media_objects` 可作为事件视频、报警截图、直播截帧和证据文件的统一入口。
- 命令必须有状态机，发送尝试和设备响应分开记录，避免重试覆盖历史。

---

## 12. 字典、翻译、单位和地图配置 ERD

```mermaid
erDiagram
  DICTIONARIES {
    uuid id PK
    string tenant_id FK
    string code
    string name
    string scope
    bool is_system
  }

  DICTIONARY_ITEMS {
    uuid id PK
    string tenant_id FK
    uuid dictionary_id FK
    string code
    string label
    string canonical_code
    int sort_order
    string color
    string icon
    bool enabled
    json metadata
  }

  TRANSLATIONS {
    uuid id PK
    string tenant_id FK
    string object_type
    uuid object_id
    string field
    string locale
    string text
  }

  UNIT_PREFERENCES {
    uuid id PK
    string tenant_id FK
    uuid account_id FK
    string dimension
    string unit
  }

  MAP_PROVIDERS {
    uuid id PK
    string code
    string name
    string provider_type
    json config_schema
  }

  MAP_LAYERS {
    uuid id PK
    string tenant_id FK
    uuid provider_id FK
    string name
    string layer_type
    string url_template
    json config
    bool enabled
  }

  TENANT_MAP_SETTINGS {
    uuid id PK
    string tenant_id FK
    uuid default_provider_id FK
    uuid default_layer_id FK
    json preferences
  }

  TENANT_SETTINGS {
    uuid id PK
    string tenant_id FK
    string key
    json value
  }

  TENANTS ||--o{ DICTIONARIES : owns
  DICTIONARIES ||--o{ DICTIONARY_ITEMS : has
  TENANTS ||--o{ TRANSLATIONS : owns
  TENANTS ||--o{ UNIT_PREFERENCES : owns
  ACCOUNTS ||--o{ UNIT_PREFERENCES : overrides
  MAP_PROVIDERS ||--o{ MAP_LAYERS : provides
  TENANTS ||--o{ MAP_LAYERS : configures
  MAP_PROVIDERS ||--o{ TENANT_MAP_SETTINGS : default_provider
  MAP_LAYERS ||--o{ TENANT_MAP_SETTINGS : default_layer
  TENANTS ||--o{ TENANT_SETTINGS : has
```

设计要点：

- 核心状态机的合法编码不由字典决定，字典只负责显示、颜色、排序、多语言。
- `DICTIONARIES.tenant_id` 和 `DICTIONARY_ITEMS.tenant_id` 可为空；为空表示系统内置项，非空表示租户新增或租户覆盖项。
- 租户自定义类型可以通过 `canonical_code` 映射回平台 canonical 类型。
- `unit_preferences.account_id` 为空时表示租户默认；不为空时表示用户覆盖。

---

## 13. 未知设备治理 ERD

```mermaid
erDiagram
  UNKNOWN_DEVICES {
    uuid id PK
    string tenant_hint
    string protocol
    string identity_type
    string normalized_value
    string status
    timestamptz first_seen_at
    timestamptz last_seen_at
    bigint seen_count
    json sample_payload
    uuid assigned_device_id FK
    uuid decision_by FK
    timestamptz decision_at
  }

  UNKNOWN_DEVICE_OBSERVATIONS {
    uuid id PK
    uuid unknown_device_id FK
    string protocol
    string raw_value
    timestamptz received_at
    json payload
    string source
  }

  UNKNOWN_DEVICES ||--o{ UNKNOWN_DEVICE_OBSERVATIONS : observed
  DEVICES ||--o{ UNKNOWN_DEVICES : claimed_as
  ACCOUNTS ||--o{ UNKNOWN_DEVICES : decides
```

设计要点：

- 多租户或公网接入默认将未知身份进入 quarantine。
- 单租户私有部署可配置为自动创建 pending 设备。
- 未知设备 telemetry 默认不进入正式 telemetry 表，或进入短保留隔离区。
- 认领后可按策略回放隔离数据。

---

## 14. MVP/P1/P2 分期建议

### P0 MVP 骨架

P0 应优先落地：

```text
tenants
organizations
accounts
roles
permissions
role_permissions
account_roles

asset_types
assets
vehicle_profiles
asset_groups
asset_group_memberships

device_vendors
device_models
devices
device_identities
device_components
asset_device_bindings
device_sessions
sims
device_sim_bindings

asset_state_snapshots
device_state_snapshots
telemetry_observations
telemetry_raw_messages

event_types
events
alert_rules
alert_rule_scopes
alerts
alert_events

geofences
geofence_scopes
dictionaries
dictionary_items
tenant_settings
audit_logs
unknown_devices
```

### P1 商业化早期

P1 建议落地：

```text
persons
drivers
driver_asset_assignments
driver_behavior_events
driver_behavior_scores
places
media_channels
media_objects
commands
command_attempts
command_responses
unit_preferences
translations
```

### P2 平台扩展

P2 建议落地：

```text
routes
route_points
route_stops
route_assignments
missions
mission_executions
media_streams
asset_relations
driver_licenses
map_providers
map_layers
tenant_map_settings
```

---

## 15. 当前 MVP 表映射

| 当前表 | 目标表 | 迁移说明 |
|---|---|---|
| `devices` | `devices` + `device_identities` | 设备资产与 IMEI/phone/protocol 身份拆分 |
| `vehicles` | `assets` + `vehicle_profiles` + `asset_device_bindings` | 车辆升级为资产类型，设备绑定改历史关系 |
| `fleets` | `organizations` | 当前 MVP 中 fleet 优先视为组织型车队，目标模型中 `organizations.type = fleet` |
| `telemetry` | `telemetry_observations` | 增加 asset/device/identity/tenant/快照字段 |
| `alerts` | `alerts` + `alert_events` + `alert_rules` | 增加状态机、规则、生命周期事件 |
| `geofences` | `geofences` + `geofence_scopes` | 增加作用范围 |
| `users` | `accounts` | 登录账号命名更清晰 |
| `roles` / `permissions` | 保留并扩展 scope | 支持组织和资源范围 |

---

## 16. 已确认设计决策

后续 schema 设计按以下共识执行：

1. `tenant_id` 使用 UUID 外键；`tenants.slug` 作为可读标识和单租户默认标识。
2. `organizations.path` 在 P0 使用普通文本 materialized path，暂不使用 PostgreSQL `ltree`。
3. P0 引入 `device_components`，用于 MDVR、IO、串口传感器、摄像头通道和算法模块等复合设备场景。
4. `telemetry_observations` 遵循 TimescaleDB 原则，不使用普通自增 ID 作为主键；推荐 `tenant_id + device_id + ts + ingest_seq` 作为去重和排序基础，可另设 `observation_id UUID` 供外部引用。
5. `asset_state_snapshots.last_position` 和 telemetry `position` 使用 PostGIS `geometry(Point, 4326)`；同时保留 `coord_system`、`display_position`、`display_coord_system` 以支持中国地图 GCJ-02/BD-09 纠偏展示。
6. P0 阶段 `events` 使用普通 PostgreSQL 表；未来高频事件再考虑 Timescale 化或拆分。
7. 字典采用“系统字典 + 租户覆盖”：系统项不可直接修改，租户可新增业务分类、覆盖显示属性，并通过 `canonical_code` 映射回平台 canonical 类型。
8. 当前 `fleets` 优先映射到 `organizations`，目标模型中使用 `organizations.type = fleet`；临时运营分组再进入 `asset_groups`。

---

## 17. 下一步

建议下一份产物为：

```text
docs/data-model-schema-v1.md
```

内容包括：

- 每张 P0 表的字段类型。
- 主键、外键、唯一约束和 CHECK 约束。
- 关键索引。
- TimescaleDB hypertable 和 retention policy 草案。
- PostGIS 字段类型。
- 与当前 migration 的兼容迁移策略。
