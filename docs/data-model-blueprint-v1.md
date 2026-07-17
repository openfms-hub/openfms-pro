# OpenFMS 数据模型蓝图 v1

**版本:** 1.0  
**日期:** 2026-07-04  
**状态:** 设计蓝图，供后续 ERD、迁移和服务重构使用  

---

## 1. 背景与目标

当前 OpenFMS 是一个可运行在 Docker 中的单租户 MVP 和 demo，核心能力集中在车辆、设备、实时位置、历史轨迹、告警、围栏和基础账号权限。这个 MVP 验证了网关、Redis、后端、TimescaleDB 和前端地图的基本链路，但现有数据结构仍偏 demo 化：

- 业务资产、IoT 设备、协议身份没有清晰分层。
- 车辆与设备绑定缺少历史关系。
- Telemetry 和告警使用字符串 `device_id`，难以稳定关联资产、设备和租户。
- 多租户、多组织、权限范围、未知设备治理、多媒体和路线任务缺少系统级模型。

OpenFMS 的目标应从传统车辆/车队管理工具升级为：

> 一个可扩展的多形态 IoT 资产综合管理平台。

第一阶段以车辆为主，未来可以扩展到船舶、人员、宠物、无人机、集装箱、工程设备、拖挂、移动工具等资产类型。平台应支持多厂商、多协议、多设备种类接入，并围绕资产提供定位、轨迹、报警、视频、电子围栏、路线、司机行为、里程、油耗、能耗、运维和权限管理。

---

## 2. 设计原则

### 2.1 资产为中心，设备为数据来源

业务用户关心的是资产，例如车、船、人、无人机、设备，而不是 IMEI 或 TCP 会话。

`Asset` 是业务中心；`Device` 是采集、通信和控制终端；`DeviceIdentity` 是设备在协议、厂商平台或网络中的识别凭据。

OpenFMS 的基本定位是“多设备融合的资产管理平台”。这意味着一个资产可以绑定多个设备，但资产在业务运营视图中必须保持唯一。设备是定位、视频、传感器、ADAS/DMS、IO/CAN、算法事件和通信链路的数据来源，不应因为一个资产绑定了多个设备，就在地图、资产列表、轨迹入口或告警资产上下文中重复出现多个资产。

推荐约束：

- 资产是运营对象，设备是数据输入和运维对象。
- `Asset 1:N Device` 是正常模型，不是异常情况。
- 资产列表、实时地图、轨迹查询、告警复盘和报表统计应按 `asset_id` 聚合。
- 设备列表、设备详情、未知设备治理、协议诊断和接入运维才按 `device_id` 展示。
- 多个设备对同一资产上报位置、传感器、视频或事件时，应进入统一的资产状态、轨迹、告警、媒体和传感器上下文。
- 需要解释数据来源时，界面应显示来源设备、通道、组件或身份，而不是把来源设备提升为新的资产。

一句话原则：

> OpenFMS 以资产为业务主体，以设备为多源数据输入，通过多设备融合形成统一的资产运行状态、位置、轨迹、告警、媒体和传感器上下文。

### 2.2 设备身份独立建模

不要把 IMEI、SIM、终端手机号、JT/T 808 终端号、Teltonika IMEI、MQTT client id 或厂商 device sn 直接等同于设备主键。

一个设备可以拥有多个身份；一个身份在生命周期中也可能经历未知、待认领、已验证、释放、封禁等状态。

### 2.3 关系必须有历史

资产与设备、车辆与司机、资产与车队、资产与路线都不是永久一对一。凡是会影响轨迹、统计、责任归属和审计的关系，都应使用带有效期的关系表。

### 2.4 Telemetry 是不可变事实流

Telemetry 应尽量追加写入，不在原记录上修改业务含义。实时地图、列表页和告警判断使用派生的状态快照表。

### 2.5 事件和告警分离

事件是事实，告警是需要处理的异常或风险。进入围栏、点火、急刹车、设备上线都是事件；非授权进入围栏、离线超时、危险驾驶、异常油耗才是告警。

### 2.6 多媒体独立成域

图片、视频、音频、直播流和录像片段不应塞进 telemetry。多媒体对象应独立建模，并可关联资产、设备、通道、事件和告警。

### 2.7 配置数据化

资产类型、设备类型、告警类型、单位、地图、语言、字典项、规则模板都应数据化。平台应允许租户级配置，而不是把所有业务枚举硬编码在前端或后端。

配置数据化不等于所有枚举都交给租户自由维护。影响平台核心行为的状态值应由代码和数据库约束共同保护；影响展示、分类、客户习惯和多语言的值可以进入字典或翻译表。

推荐分层：

| 类型 | 例子 | 建议 |
|---|---|---|
| 核心状态机 | `device.status`、`device.lifecycle_status`、`asset.status`、`alert.status`、`command.status`、`identity.status` | 代码枚举 + DB CHECK；字典/翻译只负责显示 |
| 平台 canonical 类型 | `device_models.device_type`、`asset_types.code`、`alert.type` | 平台内置稳定编码，可通过字典扩展展示和映射 |
| 租户业务分类 | `fuel_type`、`license_class`、`vehicle_usage_type`、颜色、证件类型 | 字典表 |
| 展示配置 | 文案、颜色、排序、图标、多语言 | 字典表或 translations |

例如 `device.status = active / inactive / suspended / retired` 会驱动业务逻辑，不应允许租户任意新增状态；但这些状态的显示名称、颜色和多语言文本可以通过字典或翻译配置。

### 2.8 复合设备按主机和子组件建模

真实车载 IoT 中，一个 MDVR 主机可能同时具备 GPS 定位、多路视频、ADAS/DMS、IO 输入、RS232/RS485 外接油感和门磁。平台不应默认把所有外设都登记成独立设备。

推荐规则：

- 有独立通信、独立身份、独立生命周期和独立资产管理需求的硬件，登记为 `device`。
- 通过主机 IO、串口、CAN、视频通道接入且不直接与平台通信的外设，登记为主机的通道或子组件。
- Telemetry 的数据来源仍是主机设备，外设数据通过 `sensor_payload`、事件和告警表达。

### 2.9 MVP 简化但不破坏目标模型

第一阶段可以只实现车辆、GPS 设备、基础告警和单租户 `default`，但表设计和服务边界不应阻断未来多资产、多组织、多协议和多媒体扩展。

---

## 3. 顶层领域模型

OpenFMS 建议划分为 14 个数据域：

| 数据域 | 核心职责 | MVP 优先级 |
|---|---|---|
| 租户与组织 | 租户、组织树、账号、角色、权限、审计 | P0 |
| 资产中心 | 多形态资产、资产类型、资产分组、扩展档案 | P0 |
| IoT 设备中心 | 设备、厂商、型号、身份、能力、子组件、会话、SIM | P0 |
| 资产设备绑定 | 资产与设备的历史绑定关系 | P0 |
| 实时状态 | 资产状态快照、设备状态快照 | P0 |
| Telemetry 与轨迹 | 位置、传感器、原始报文、行程、统计 | P0/P1 |
| 事件 | 设备、资产、围栏、驾驶行为等事实事件 | P1 |
| 告警 | 规则、告警实例、处理生命周期、抑制 | P0/P1 |
| 地理空间 | 围栏、地点、区域、围栏作用范围 | P0/P1 |
| 路线与任务 | 路线、站点、任务、执行记录 | P2 |
| 人员与司机 | 人员档案、司机、驾照、司机资产分配 | P1 |
| 多媒体 | 通道、录像、图片、直播、证据文件 | P2 |
| 指令与控制 | 下发命令、响应、配置、升级 | P1/P2 |
| 字典、单位、语言、地图 | 租户配置、字典、多语言、多单位、多地图 | P1 |

优先级说明：

- **P0:** 从当前 MVP 升级为真实系统骨架必须具备。
- **P1:** 实际客户试点或商业化早期需要。
- **P2:** 平台化、行业扩展和高级功能需要。

---

## 4. 核心关系概览

```text
Tenant
  ├── Organization
  ├── Account / Role / Permission
  ├── Asset
  │     ├── VehicleProfile / VesselProfile / DroneProfile / ...
  │     ├── AssetGroupMembership
  │     ├── AssetDeviceBinding
  │     ├── AssetStateSnapshot
  │     ├── TelemetryObservation
  │     ├── Event
  │     ├── Alert
  │     ├── Trip
  │     └── MediaObject
  ├── Device
  │     ├── DeviceIdentity
  │     ├── DeviceCapability
  │     ├── DeviceSession
  │     ├── DeviceStateSnapshot
  │     ├── Command
  │     └── TelemetryObservation
  ├── Person / Driver
  ├── Geofence / Route / Place
  ├── AlertRule
  ├── Dictionary
  └── TenantSettings
```

核心关系规则：

- 一个租户拥有多个组织、资产、设备、人员、规则、围栏和配置。
- 一个资产属于一个主组织，但可通过分组、路线、任务等参与多个业务集合。
- 一个资产可以绑定多个设备；一个设备也可以在不同时间绑定到不同资产。
- 一个设备可以拥有多个身份。
- Telemetry 必须记录租户、设备、设备身份、原始上报身份；资产信息可通过绑定关系推导，也可在写入时冗余快照。
- 告警可以关联资产、设备、司机、事件、规则和媒体证据。

---

## 5. 实体蓝图

### 5.1 租户与组织域

#### tenants

表示平台租户、客户或部署实例。单租户 MVP 也应保留 `default` 租户。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 租户内部主键，UUID |
| `slug` | 租户可读标识，例如 `default`、`acme-logistics` |
| `name` | 租户名称 |
| `status` | active / suspended / archived |
| `default_locale` | 默认语言 |
| `default_timezone` | 默认时区 |
| `metadata` | 扩展配置 |
| `created_at` / `updated_at` | 时间戳 |

业务表统一存储 `tenant_id UUID`。`slug` 用于 URL、配置、人类识别和单租户默认值，不作为外键。

#### organizations

企业内部组织树，例如总部、区域、分公司、车队、项目组。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 组织 ID |
| `tenant_id` | 租户 |
| `parent_id` | 父组织 |
| `name` | 组织名称 |
| `code` | 组织编码 |
| `type` | company / department / fleet / project / region |
| `status` | active / inactive |
| `path` | materialized path，例如 `/root/east/shanghai` |
| `depth` | 组织层级深度 |
| `sort_order` | 同级排序 |
| `metadata` | 扩展属性 |

组织树采用 materialized path，用于高效查询组织树和权限范围。`parent_id` 表达直接父子关系，`path` 表达完整层级路径。常见查询包括：

- 查询某组织及其所有下级组织的资产、设备、人员和告警。
- 判断用户在某组织范围内是否有权限访问子组织资源。
- 按区域、分公司、车队聚合在线数、告警数和运营指标。
- 将告警规则、围栏或路线任务应用到某组织及其下级组织。

P0 阶段 `path` 使用普通文本实现。PostgreSQL 可直接使用文本路径加前缀查询；如果组织树和权限查询变得更复杂，后续也可以升级为 `ltree` 类型。第一阶段不引入 `organization_closure`，避免过早增加维护成本。

组织 `code` 是租户内稳定、可读的业务编码，不使用完整 UUID 作为展示值。当前 materialized path 以组织编码作为路径段，因此修改组织编码时必须同步重写该组织及全部后代路径。具体格式和兼容规则见 [OpenFMS 资源编码规范 v1](resource-code-convention-v1.md)。

#### accounts

系统登录账号。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 账号 ID |
| `tenant_id` | 租户 |
| `username` | 登录名 |
| `password_hash` | 密码哈希 |
| `email` / `phone` | 联系方式 |
| `display_name` | 展示名 |
| `locale` | 用户语言偏好 |
| `timezone` | 用户时区 |
| `status` | active / disabled / locked |

#### roles / permissions / account_roles

权限模型应支持 RBAC，并预留资源范围。

核心关系：

```text
account -> account_roles -> role -> role_permissions -> permission
```

建议 `account_roles` 包含：

| 字段 | 说明 |
|---|---|
| `scope_type` | tenant / organization / asset_group / asset / device |
| `scope_id` | 作用范围 ID |

这样可以表达“某用户是 A 组织管理员”或“某用户只能查看某个车队”。

#### audit_logs

记录关键操作审计。

典型事件：

- 设备认领
- 资产设备绑定/解绑
- 告警确认/关闭
- 角色权限变更
- 远程命令下发
- 围栏或规则变更

---

### 5.2 资产中心

#### asset_types

定义平台支持的资产类型。

示例类型：

```text
vehicle
vessel
person
pet
drone
container
equipment
trailer
battery
tool
```

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 类型 ID |
| `code` | 类型编码 |
| `name` | 默认名称 |
| `icon` | UI 图标 |
| `category` | mobile / fixed / wearable / vehicle / vessel / aircraft |
| `schema` | 可选 JSON schema，用于扩展属性校验 |
| `is_system` | 是否系统内置 |

#### assets

平台最核心的业务资产表。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 资产 ID |
| `tenant_id` | 租户 |
| `org_id` | 主所属组织 |
| `asset_type_id` | 资产类型 |
| `name` | 资产名称 |
| `code` | 租户内资产编码 |
| `status` | active / inactive / archived |
| `lifecycle_status` | pending / operating / maintenance / retired |
| `metadata` | 低频扩展属性 |
| `created_at` / `updated_at` | 时间戳 |

建议唯一性：

```text
unique (tenant_id, code)
```

`code` 是租户内部稳定资产编号，不等同于车牌、设备号或 IMEI。它的作用是连接客户自己的资产台账、ERP、维修系统、财务系统和批量导入导出流程。车牌可能变更，设备可能换绑，资产名称也可能调整，但资产编码应尽量稳定。

UUID 只作为内部主键。业务方未提供资产编码时，平台可以生成简短兜底编码，但不得继续使用完整 UUID 拼接成面向用户的编码。具体规则见 [OpenFMS 资源编码规范 v1](resource-code-convention-v1.md)。

示例：

```text
VH-000123
TRUCK-SH-0098
DRONE-0007
PET-COLLAR-1024
```

`code` 可以由系统自动生成，也可以由租户按内部规则录入。对于早期 MVP，可允许为空或自动生成；进入真实客户使用时，应推荐租户内唯一。

#### vehicle_profiles

车辆资产扩展档案。仅当 `asset_type = vehicle` 时存在。

核心字段：

| 字段 | 说明 |
|---|---|
| `asset_id` | 对应 assets.id |
| `plate_no` | 车牌号 |
| `vin` | VIN |
| `brand` / `model` | 品牌与型号 |
| `color` | 颜色 |
| `fuel_type` | gasoline / diesel / electric / hybrid / lng / hydrogen |
| `engine_no` | 发动机号 |
| `gross_weight` | 总质量 |
| `rated_load` | 额定载重 |
| `seat_count` | 座位数 |
| `registration_date` | 注册日期 |
| `inspection_expiry` | 年检到期 |
| `insurance_expiry` | 保险到期 |

未来可增加：

```text
vessel_profiles
drone_profiles
pet_profiles
person_asset_profiles
equipment_profiles
```

#### asset_groups / asset_group_memberships

资产分组，用于车队、项目、运营集合、临时分组或权限范围。

`asset_group_memberships` 应包含有效期字段：

| 字段 | 说明 |
|---|---|
| `asset_id` | 资产 |
| `group_id` | 分组 |
| `effective_from` / `effective_to` | 有效期 |

---

### 5.3 IoT 设备中心

#### device_vendors

设备厂商。

示例：

```text
teltonika
concox
queclink
meitrack
hikvision
dahua
custom
```

#### device_models

设备型号和能力模板。型号是设备类型、支持协议和默认能力的权威来源。

核心字段：

| 字段 | 说明 |
|---|---|
| `vendor_id` | 厂商 |
| `model_code` | 型号编码 |
| `device_type` | gps_tracker / mdvr / dashcam / obd / sensor / mobile_app |
| `supported_protocols` | 协议列表 |
| `capabilities` | 能力 JSON |

`capabilities` 描述这个型号理论支持的能力，用于前端功能展示、后端命令校验、告警规则适用性判断和 telemetry 字段解释。

示例：

```json
{
  "positioning": ["gps", "beidou"],
  "sensors": ["fuel", "temperature", "door"],
  "media": {
    "video": true,
    "channels": 4,
    "audio": true
  },
  "commands": [
    "position_query",
    "reboot",
    "take_photo",
    "start_video_stream"
  ],
  "telemetry_fields": [
    "lat",
    "lng",
    "speed",
    "heading",
    "fuel_level",
    "temperature"
  ],
  "protocols": ["jtt808", "jtt1078"]
}
```

能力模板表达“这个型号应该能做什么”。如果某台具体设备因安装、授权、固件或硬件批次导致能力不同，可以通过 `device_capabilities` 或 `devices.metadata` 做实例级覆盖。

#### devices

硬件或软件终端资产。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 设备 ID |
| `tenant_id` | 租户 |
| `org_id` | 所属组织，可为空 |
| `vendor_id` / `model_id` | 厂商与型号 |
| `name` | 设备名称 |
| `serial_no` | 硬件序列号，可为空 |
| `protocol_hint` | 当前预期接入协议，可为空 |
| `status` | active / inactive / suspended / retired |
| `lifecycle_status` | inventory / installed / repair / lost / retired |
| `metadata` | 扩展属性 |
| `created_at` / `updated_at` | 时间戳 |

`devices` 不重复保存 `device_type`。设备类型应从 `device_models.device_type` 推导，避免同一型号下多处维护不一致。

协议信息分三层：

| 层级 | 字段 | 含义 |
|---|---|---|
| 型号级 | `device_models.supported_protocols` | 这个型号理论支持哪些协议 |
| 设备级 | `devices.protocol_hint` | 这台设备当前预期使用哪个协议接入 |
| 身份级 | `device_identities.protocol` | 某个身份实际属于哪个协议，匹配时最精确 |

例如同一型号可能同时支持 JT/T 808 和厂商私有协议，但某台设备在当前租户中只按 JT/T 808 接入，此时 `protocol_hint = jtt808`。

#### device_identities

设备身份，是接入治理的核心表。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 身份 ID |
| `tenant_id` | 租户，可在未知阶段为空或为 tenant hint |
| `device_id` | 对应设备，可在未知阶段为空 |
| `protocol` | jtt808 / jtt1078 / teltonika_fmb / mqtt / http_api |
| `identity_type` | imei / terminal_id / phone / iccid / msisdn / client_id / vendor_device_id |
| `raw_value` | 原始上报或原始录入值 |
| `normalized_value` | 归一化后的值 |
| `status` | unknown / pending / verified / released / blocked |
| `first_seen_at` / `last_seen_at` | 首次和最近出现时间 |
| `verified_at` | 验证时间 |
| `metadata` | 扩展信息 |

`raw_value` 保留设备上报或用户录入时未经清洗的原始身份，`normalized_value` 是平台用于匹配的标准化值。

示例：

```text
identity_type:    phone
raw_value:        "00013800001001"
normalized_value: "13800001001"
```

```text
identity_type:    imei
raw_value:        " 359339080123456 "
normalized_value: "359339080123456"
```

保留 `raw_value` 的目的：

- 排查协议解析、BCD 编码、前导零、大小写、空格等问题。
- 审计用户或厂商系统原始录入。
- 在归一化结果相同但来源不同的场景下保留追溯能力。

身份匹配必须使用：

```text
protocol + identity_type + normalized_value
```

不要只用裸 `device_id` 字符串匹配。

#### device_capabilities

记录设备具体能力。

示例能力：

```text
gps
beidou
video
audio
fuel
temperature
humidity
can
obd
door_sensor
panic_button
remote_command
firmware_upgrade
```

`device_capabilities` 是具体设备的能力覆盖。型号默认能力来自 `device_models.capabilities`；如果某台设备因为授权、安装方式、固件版本或硬件批次不同，需要增减能力，可在这里记录实例级差异。

#### device_components

设备子组件或外设通道，用于管理 MDVR、网关、采集器这类复合设备下的摄像头、IO、串口传感器、CAN 输入等。

设备子组件不是完整 IoT 设备。它们通常没有自己的协议会话、SIM、网关连接和独立身份，而是通过主机设备一并上报数据。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 子组件 ID |
| `tenant_id` | 租户 |
| `device_id` | 所属主设备 |
| `component_type` | media_channel / io_channel / sensor_channel / can_channel / algorithm |
| `channel_no` | 通道号或端口号 |
| `name` | 名称 |
| `semantic_type` | front_camera / cabin_camera / door_open / fuel_level / adas / dms 等 |
| `bus_type` | video / io / rs232 / rs485 / can / analog / algorithm |
| `direction` | input / output，可为空 |
| `unit` | 单位，可为空 |
| `calibration` | 标定参数 |
| `status` | active / inactive / faulty |
| `metadata` | 扩展属性 |

MDVR 示例：

```text
device: MDVR 主机
  - component: CH1 前向摄像头，media_channel，front_camera
  - component: CH2 驾驶室摄像头，media_channel，cabin_camera
  - component: DI1 门磁，io_channel，door_open
  - component: RS232-1 油量传感器，sensor_channel，fuel_level
  - component: ADAS 算法，algorithm，adas
  - component: DMS 算法，algorithm，dms
```

是否登记为独立 `device` 的判断标准：

| 场景 | 建议 |
|---|---|
| 普通门磁接入 MDVR DI1 | `device_components` |
| RS232 油感探头接入 MDVR | `device_components` |
| 摄像头接入 MDVR CH1 | `media_channels` 或 `device_components` |
| 独立蓝牙温度记录仪，有自己的 MAC 或 SN | `devices` |
| 独立电子铅封，有自己的通信身份 | `devices` |
| 独立油量采集网关，直接接入平台 | `devices` |

#### device_sessions

设备连接会话记录，用于在线状态、排障和审计。

核心字段：

| 字段 | 说明 |
|---|---|
| `device_id` / `identity_id` | 设备和身份 |
| `protocol` | 协议 |
| `gateway_id` | 网关实例 |
| `remote_addr` | 设备来源地址 |
| `connected_at` / `disconnected_at` | 连接时间 |
| `disconnect_reason` | 断开原因 |
| `last_heartbeat_at` | 最近心跳 |

#### sims

SIM 卡或蜂窝网络档案。

核心字段：

| 字段 | 说明 |
|---|---|
| `iccid` | SIM 卡 ICCID |
| `msisdn` | 手机号 |
| `operator` | 运营商 |
| `status` | active / suspended / cancelled |
| `data_plan` | 套餐信息 |
| `metadata` | 扩展信息 |

SIM 的主关系应绑定到设备，而不是直接绑定到资产。SIM 服务的是通信终端；资产使用哪张 SIM，应通过资产当前绑定的设备推导。

推荐增加 `device_sim_bindings`：

| 字段 | 说明 |
|---|---|
| `id` | 绑定 ID |
| `tenant_id` | 租户 |
| `sim_id` | SIM |
| `device_id` | 设备 |
| `status` | active / ended / cancelled |
| `effective_from` / `effective_to` | 有效期 |

关系链路：

```text
asset -> active asset_device_binding -> device -> active device_sim_binding -> sim
```

这样可以正确处理：

- 车辆换设备时，SIM 跟随设备移动。
- 设备维修时，SIM 从旧设备换到新设备。
- 一个资产绑定多个设备，每个设备有自己的 SIM。
- GPS 终端和视频终端分别使用不同 SIM。

如果客户按车辆资产结算 SIM 套餐，可以在报表或状态快照中冗余 `current_sim_id`，但主关系仍建议落在设备侧。

---

### 5.4 资产设备绑定域

#### asset_device_bindings

资产与设备之间的历史绑定关系。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 绑定 ID |
| `tenant_id` | 租户 |
| `asset_id` | 资产 |
| `device_id` | 设备 |
| `binding_role` | primary_tracker / video_device / fuel_sensor / temperature_sensor / driver_terminal / auxiliary_tracker |
| `status` | active / ended / cancelled |
| `effective_from` | 生效时间 |
| `effective_to` | 失效时间 |
| `installed_at` / `removed_at` | 安装与拆除时间 |
| `installed_by` / `removed_by` | 操作人员 |
| `notes` | 备注 |

约束建议：

- 同一个资产同一时间只能有一个 active `primary_tracker`。
- 同一个设备同一时间通常只能绑定一个主资产，特殊设备类型可配置是否允许多绑定。
- 写入 telemetry 时，可根据 `device_id + ts` 找到当时绑定的 asset。

---

### 5.5 实时状态域

#### asset_state_snapshots

资产当前状态快照，用于地图、列表、看板和告警快速判断。

核心字段：

| 字段 | 说明 |
|---|---|
| `asset_id` | 资产 |
| `tenant_id` | 租户 |
| `last_telemetry_at` | 最近遥测时间 |
| `last_position` | 原始 GPS 坐标，PostGIS `geometry(Point, 4326)` |
| `coord_system` | `last_position` 的坐标系，例如 wgs84 / gcj02 / bd09 |
| `display_position` | 可选展示坐标，PostGIS `geometry(Point, 4326)` |
| `display_coord_system` | `display_position` 的坐标系，例如 gcj02 / bd09 |
| `speed` / `heading` / `altitude` | 运动状态 |
| `online_status` | online / offline / unknown |
| `motion_status` | moving / stopped / idle / unknown |
| `ignition` | 点火状态 |
| `fuel_level` / `battery_level` | 油量和电量 |
| `odometer` | 里程 |
| `current_driver_id` | 当前司机 |
| `current_device_id` | 当前主设备 |
| `updated_at` | 更新时间 |

#### device_state_snapshots

设备当前状态快照，用于设备运维。

核心字段：

| 字段 | 说明 |
|---|---|
| `device_id` | 设备 |
| `online_status` | online / offline / unknown |
| `last_seen_at` | 最近出现时间 |
| `last_session_id` | 最近会话 |
| `signal_strength` | 信号 |
| `battery_level` | 电量 |
| `firmware_version` | 固件 |
| `network_type` | 网络类型 |
| `ip_address` | 最近 IP |
| `updated_at` | 更新时间 |

---

### 5.6 Telemetry 与轨迹域

#### telemetry_observations

时序遥测主表，建议使用 TimescaleDB hypertable。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `org_id` | 组织快照 |
| `asset_id` | 资产快照，可为空 |
| `device_id` | 设备 |
| `identity_id` | 使用的设备身份 |
| `asset_type` | 资产类型快照 |
| `device_type` | 设备类型快照 |
| `protocol` | 协议 |
| `observed_device_id` | 原始或归一化上报身份 |
| `ts` | 设备事件时间 |
| `received_at` | 平台接收时间 |
| `ingest_seq` | 同一设备同一时间内的摄入序号或批次内序号 |
| `observation_id` | 可选 UUID，用于外部引用，不作为 TimescaleDB 主键依赖 |
| `position` | 原始 GPS 坐标，PostGIS `geometry(Point, 4326)`，通常为 WGS84 |
| `coord_system` | `position` 的坐标系，例如 wgs84 / gcj02 / bd09 |
| `display_position` | 可选展示坐标，PostGIS `geometry(Point, 4326)`，用于国内地图纠偏后展示 |
| `display_coord_system` | `display_position` 的坐标系，例如 gcj02 / bd09 |
| `lat` / `lng` / `altitude` | 位置 |
| `speed` / `heading` / `accuracy` | 运动数据 |
| `satellites` | 卫星数 |
| `ignition` | 点火 |
| `odometer` | 里程 |
| `fuel_level` / `battery_level` | 油量、电量 |
| `sensor_payload` | 温度、湿度、CAN、OBD、无人机姿态等扩展数据 |
| `quality` | 数据质量、定位类型、漂移判断 |
| `raw_message_id` | 原始报文引用 |

设计要点：

- `ts` 是业务时间，`received_at` 是平台接收时间，二者都必须保留。
- 主键/唯一约束遵循 TimescaleDB 原则，必须包含时间分区字段。推荐使用 `tenant_id + device_id + ts + ingest_seq` 作为去重和排序基础；如需业务引用，可使用非主键的 `observation_id UUID`。
- `asset_id` 是写入时根据绑定关系得到的快照，后续资产换绑不应改变历史记录含义。
- `asset_type` 是写入时资产类型快照，权威来源仍是 `assets.asset_type_id`。
- `device_type` 是写入时设备类型快照，权威来源仍是 `device_models.device_type`。
- `asset_type` 和 `device_type` 用于高频时序查询、报表聚合、数据源分析和历史语义稳定，避免每次大范围 telemetry 查询都 join 主数据表。
- 位置查询和围栏判断使用 PostGIS 点位字段。原始定位建议存 WGS84 `position`；国内地图展示可存或实时计算 `display_position`，例如高德/腾讯使用 GCJ-02，百度使用 BD-09。
- `sensor_payload` 用 JSONB 承载多设备类型扩展数据，但常用字段应显式列化。

MDVR 上报位置并携带扩展传感器数据时，可在同一条 telemetry 中表达：

```json
{
  "io": {
    "di1": {
      "component_id": "door-channel-id",
      "semantic": "door_open",
      "value": true
    }
  },
  "sensors": {
    "rs232_1": {
      "component_id": "fuel-sensor-channel-id",
      "semantic": "fuel_level",
      "value": 62.5,
      "unit": "percent"
    }
  },
  "algorithms": {
    "adas": {
      "event": "lane_departure",
      "confidence": 0.92
    }
  }
}
```

ADAS/DMS、门开、油量异常等需要处理的结果应进一步进入 `events` 或 `alerts`；事件视频、截图和录像片段进入 `media_objects`，并关联对应 `event_id` 或 `alert_id`。

#### telemetry_raw_messages

原始报文或原始数据保存表，用于协议排错、审计和回放。

核心字段：

| 字段 | 说明 |
|---|---|
| `id` | 原始报文 ID |
| `tenant_id` | 租户 |
| `protocol` | 协议 |
| `identity_id` | 身份 |
| `received_at` | 接收时间 |
| `payload_bytes` / `payload_json` | 原始内容 |
| `parse_status` | parsed / failed / ignored |
| `error_message` | 解析错误 |

可配置保留周期，例如 7 天、30 天或仅保存解析失败样本。

#### trips

行程记录，可由点火、移动状态或业务规则生成。

核心字段：

| 字段 | 说明 |
|---|---|
| `asset_id` | 资产 |
| `driver_id` | 司机 |
| `started_at` / `ended_at` | 起止时间 |
| `start_location` / `end_location` | 起止位置 |
| `distance` | 距离 |
| `duration` | 时长 |
| `idle_duration` | 怠速时长 |
| `max_speed` / `avg_speed` | 速度统计 |
| `fuel_used` / `energy_used` | 油耗或能耗 |
| `score` | 驾驶评分 |

#### daily_asset_stats

日聚合统计，用于报表。

典型指标：

```text
distance
online_duration
moving_duration
idle_duration
fuel_used
energy_used
alert_count
trip_count
max_speed
avg_speed
```

---

### 5.7 事件域

#### event_types

定义事件类型。

示例：

```text
device_online
device_offline
ignition_on
ignition_off
geofence_enter
geofence_exit
overspeed_detected
harsh_brake
harsh_acceleration
harsh_cornering
fuel_drop
media_uploaded
command_sent
command_ack
```

#### events

事实事件流。

P0 阶段 `events` 使用普通 PostgreSQL 表。未来如果 ADAS/DMS、视频事件、设备状态事件量显著增大，可再拆分高频事件或将部分事件 Timescale 化。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `asset_id` | 资产，可为空 |
| `device_id` | 设备，可为空 |
| `driver_id` | 司机，可为空 |
| `event_type` | 事件类型 |
| `severity` | info / warning / critical |
| `ts` | 事件时间 |
| `source` | telemetry / device / rule / user / system |
| `payload` | 事件详情 |
| `correlation_id` | 关联 ID |

事件不一定需要人工处理；需要处理的事件应升级或派生为告警。

---

### 5.8 告警域

#### alert_rules

告警规则定义。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `name` | 规则名称 |
| `type` | overspeed / geofence / offline / fuel / driving_behavior 等 |
| `severity` | 默认等级 |
| `enabled` | 是否启用 |
| `condition` | 规则条件 JSON |
| `schedule` | 生效时间段 |
| `dedup_window` | 去重窗口 |
| `metadata` | 扩展配置 |

#### alert_rule_scopes

规则作用范围。

作用范围可为：

```text
tenant
organization
asset_group
asset
asset_type
device
route
geofence
```

#### alerts

告警实例。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `asset_id` | 资产 |
| `device_id` | 设备 |
| `driver_id` | 司机 |
| `rule_id` | 规则 |
| `event_id` | 触发事件 |
| `type` | 告警类型 |
| `severity` | 等级 |
| `status` | active / acknowledged / cleared / suppressed / closed |
| `fingerprint` | 去重指纹 |
| `title` | 标题 |
| `description` | 描述 |
| `triggered_at` | 触发时间 |
| `last_seen_at` | 最近出现 |
| `acknowledged_at` / `acknowledged_by` | 确认信息 |
| `cleared_at` / `cleared_by` | 清除信息 |
| `metadata` | 扩展详情 |

#### alert_events

告警生命周期事件。

典型事件：

```text
triggered
repeated
acknowledged
escalated
suppressed
cleared
closed
commented
```

---

### 5.9 地理空间域

#### geofences

电子围栏。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `name` | 名称 |
| `type` | circle / polygon / polyline / corridor |
| `geometry` | PostGIS geometry |
| `status` | active / inactive |
| `metadata` | 扩展 |

#### geofence_scopes

围栏作用范围。

可绑定：

```text
organization
asset_group
asset
asset_type
route
```

#### places

地点或兴趣点，例如仓库、客户点、停车场、港口、站点。

---

### 5.10 路线与任务域

#### routes / route_points / route_stops

定义路线、路径点和停靠点。

适用场景：

- 配送路线
- 班线运输
- 巡检路线
- 船舶航线
- 无人机任务航线

#### route_assignments

路线分配给资产、司机或组织。

#### missions / mission_executions

任务计划和执行记录。P2 阶段再实现。

---

### 5.11 人员与司机域

#### persons

人员档案，不等同于系统账号。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `org_id` | 组织 |
| `name` | 姓名 |
| `phone` / `email` | 联系方式 |
| `employee_no` | 工号 |
| `status` | active / inactive |
| `metadata` | 扩展 |

#### drivers

司机身份，是 person 的业务扩展。

核心字段：

| 字段 | 说明 |
|---|---|
| `person_id` | 人员 |
| `license_no` | 驾驶证号 |
| `license_class` | 准驾类型 |
| `license_expiry` | 驾照到期 |
| `status` | active / suspended / inactive |

#### driver_asset_assignments

司机与资产的历史分配关系。

核心字段：

| 字段 | 说明 |
|---|---|
| `driver_id` | 司机 |
| `asset_id` | 资产 |
| `effective_from` / `effective_to` | 有效期 |
| `assignment_type` | primary / temporary / shift |

#### driver_behavior_events / driver_behavior_scores

记录危险驾驶事件和评分。

行为事件包括：

```text
overspeed
harsh_acceleration
harsh_brake
harsh_cornering
fatigue_driving
distraction
phone_usage
seatbelt_unfastened
```

---

### 5.12 多媒体域

#### media_channels

视频或音频通道。

核心字段：

| 字段 | 说明 |
|---|---|
| `device_id` | 设备 |
| `channel_no` | 通道号 |
| `name` | 通道名称 |
| `type` | front_camera / cabin_camera / rear_camera / audio |
| `status` | active / inactive |

#### media_objects

媒体对象，例如图片、录像、音频片段、事件证据。

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `asset_id` | 资产 |
| `device_id` | 设备 |
| `driver_id` | 司机 |
| `event_id` / `alert_id` | 关联事件或告警 |
| `channel_id` | 通道 |
| `media_type` | image / video / audio / snapshot / clip / evidence |
| `storage_uri` | 存储地址 |
| `started_at` / `ended_at` | 媒体时间 |
| `duration` | 时长 |
| `metadata` | 分辨率、编码、大小等 |

#### media_streams

直播流会话。

核心字段：

| 字段 | 说明 |
|---|---|
| `device_id` | 设备 |
| `channel_id` | 通道 |
| `stream_url` | 播放地址 |
| `status` | starting / active / stopped / failed |
| `started_at` / `ended_at` | 时间 |

---

### 5.13 指令与控制域

#### commands

平台向设备下发的命令。

命令类型示例：

```text
position_query
set_param
reboot
take_photo
start_video_stream
stop_video_stream
lock_vehicle
unlock_vehicle
firmware_upgrade
```

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | 租户 |
| `device_id` | 设备 |
| `asset_id` | 资产，可选 |
| `command_type` | 命令类型 |
| `payload` | 命令参数 |
| `status` | created / queued / sent / acknowledged / failed / expired / cancelled |
| `requested_by` | 请求人 |
| `requested_at` | 请求时间 |
| `expires_at` | 过期时间 |

#### command_attempts / command_responses

记录多次发送尝试和设备响应。

---

### 5.14 字典、单位、语言、地图配置域

#### dictionaries / dictionary_items

租户可配置字典。

典型字典：

```text
asset_status
device_status
alert_severity
vehicle_type
fuel_type
energy_type
driver_license_class
map_provider
unit_type
language
```

字典表不应接管核心状态机。`asset_status`、`device_status`、`alert_status`、`command_status` 这类状态可以在字典中配置显示名称、颜色、排序和多语言，但合法状态编码仍由平台枚举和数据库约束控制。租户可自由维护的应主要是业务分类和展示配置，例如燃料类型、证件类型、车辆用途、颜色、单位、地图和语言偏好。

推荐采用“系统字典 + 租户覆盖”：

- `tenant_id IS NULL` 表示系统内置字典或字典项。
- 租户可以新增自己的业务分类项。
- 租户可以覆盖显示名称、颜色、排序和图标。
- 核心状态机编码不允许新增非法值。
- 自定义类型通过 `canonical_code` 映射回平台 canonical 类型。

#### translations

后端可配置多语言文本。

适用对象：

```text
dictionary_item
asset_type
device_type
alert_type
rule_template
permission
```

#### unit_preferences

租户或用户单位偏好。

支持：

```text
km / mile / nautical_mile
km_h / mph / knot
liter / gallon
celsius / fahrenheit
meter / feet
```

#### map_providers / map_layers / tenant_map_settings

地图提供商和图层配置。

支持：

```text
osm
mapbox
google
amap
baidu
custom_tile
wms
wmts
```

---

## 6. 未知设备治理

真实接入场景中，未知设备一定会出现：

- 设备先上线，资产档案后录入。
- 客户录错 IMEI 或终端号。
- 设备换 SIM 或协议身份变化。
- 厂商平台同步过来的 ID 与本地设备不一致。
- 测试设备、攻击流量或废弃设备误接入。

建议新增 `unknown_devices` 和 `unknown_device_observations`。

### unknown_devices

核心字段：

| 字段 | 说明 |
|---|---|
| `tenant_hint` | 租户线索 |
| `protocol` | 协议 |
| `identity_type` | 身份类型 |
| `normalized_value` | 归一化身份 |
| `status` | new / quarantined / claimed / ignored / blocked |
| `first_seen_at` / `last_seen_at` | 首次和最近出现 |
| `seen_count` | 出现次数 |
| `sample_payload` | 样本数据 |
| `assigned_device_id` | 认领后的设备 |
| `decision_by` / `decision_at` | 处理人和处理时间 |

治理策略：

- 单租户私有部署可以配置为自动创建 pending 设备。
- 多租户或公网接入默认进入 quarantine。
- 未知设备 telemetry 默认不进入正式 telemetry 表，或进入短保留隔离表。
- 认领后可按策略回放隔离数据。

---

## 7. 多租户与权限边界

### 7.1 租户边界

所有业务表必须包含 `tenant_id`，包括 telemetry、alerts、events、media、commands。

推荐约束：

```text
unique (tenant_id, code)
foreign key (tenant_id, asset_id)
foreign key (tenant_id, device_id)
```

后续 SaaS 模式建议启用 PostgreSQL RLS。

### 7.2 组织边界

资产、设备、人员、围栏和规则都应可以归属组织。查询时按用户可见组织树过滤。

### 7.3 权限范围

权限不应只有“是否拥有某权限”，还应包含作用范围。

示例：

```text
user A has asset:read on organization EastRegion
user B has alert:write on asset_group ColdChainFleet
user C has device:command on asset Vehicle-001
```

---

## 8. MVP 落地建议

第一阶段建议优先实现或重构以下实体：

```text
tenants
organizations
accounts
roles
permissions

asset_types
assets
vehicle_profiles
asset_groups
asset_group_memberships

device_vendors
device_models
devices
device_identities
asset_device_bindings
device_sessions

asset_state_snapshots
device_state_snapshots
telemetry_observations
telemetry_raw_messages

event_types
events
alert_rules
alerts
alert_events

geofences
geofence_scopes

persons
drivers
driver_asset_assignments

dictionaries
dictionary_items
tenant_settings
audit_logs
```

当前 demo 可以继续只展示车辆，但内部模型应使用 `assets + vehicle_profiles`，不要继续扩散 `vehicles` 作为平台根模型。

---

## 9. 从当前模型迁移的方向

当前模型与目标模型的主要映射：

| 当前表 | 目标模型 | 说明 |
|---|---|---|
| `devices` | `devices` + `device_identities` | 拆分设备资产和 IMEI/phone/protocol 身份 |
| `vehicles` | `assets` + `vehicle_profiles` + `asset_device_bindings` | 车辆升级为一种资产类型 |
| `fleets` | `organizations` | 当前 MVP 中 fleet 优先视为组织型车队，目标模型中 `organizations.type = fleet` |
| `telemetry` | `telemetry_observations` | 增加 tenant、asset、device、identity、observed id 和 raw 引用 |
| `alerts` | `alerts` + `alert_events` + `alert_rules` | 增加状态机、规则和生命周期 |
| `geofences` | `geofences` + `geofence_scopes` | 增加作用范围 |
| `users` | `accounts` | 登录账号命名更清晰 |
| `roles` / `permissions` | 保留并增加 scope | 支持多组织和资源范围 |

迁移策略：

1. 新增目标表，不立即删除旧表。
2. 从旧 `vehicles` 回填 `assets` 和 `vehicle_profiles`。
3. 从旧 `devices.imei/phone` 回填 `device_identities`。
4. 从旧 `vehicles.device_id` 回填 `asset_device_bindings`。
5. 新写入路径直接写入 `telemetry_observations`、状态快照、事件和告警目标表。
6. API、gateway、repository 和 web 一步切到 asset/device/identity 目标模型，不做长期旧 API 兼容层。
7. 前端可以继续以车辆页面展示，但数据来自通用资产模型。

---

## 10. 后续设计产物

本蓝图只是实体和领域边界。后续应继续产出：

1. **ERD v1:** 实体关系图和关键外键。
2. **Schema v1:** PostgreSQL/TimescaleDB DDL。
3. **Migration Plan:** 从当前 MVP 表结构迁移到目标模型的步骤。
4. **API Contract v1:** 资产、设备、身份、绑定、telemetry、告警 API 契约。
5. **Ingestion Contract v1:** Gateway 到 backend 的 canonical event envelope。
6. **Permission Matrix v1:** 多租户、多组织、多角色权限矩阵。
7. **Retention Policy v1:** telemetry、raw message、media、audit 的保留策略。

---

## 11. 核心结论

OpenFMS 的数据结构不应继续围绕 `vehicles + devices + telemetry(device_id string)` 扩展。目标模型应以 `Asset` 为平台中心，以 `Device` 为数据来源，以 `DeviceIdentity` 解决多协议接入，以 `AssetDeviceBinding` 解决历史归属，以 `TelemetryObservation` 承载事实流，以 `Event/Alert` 支撑安全和运营闭环。

车辆是第一阶段最重要的资产类型，但不是平台的根抽象。只要这个抽象在第一轮重构中确立，OpenFMS 后续扩展到船舶、宠物、人员、无人机、多媒体和行业任务时，就不需要推翻核心模型。
