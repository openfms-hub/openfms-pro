# OpenFMS 资产指令下发框架蓝图 v1

**版本：** 1.0  
**日期：** 2026-07-19  
**状态：** 平台架构蓝图，供资产远程管控、JT/T 808、JT/T 1078、视频、围栏、设备参数和后续 Product Runtime 规划使用  

---

## 1. 目的

本文档定义 OpenFMS 资产指令下发框架的长期设计边界。它回答以下问题：

- 用户为什么应从资产发起指令，而不是直接从协议或设备报文发起指令。
- 一个资产绑定多个设备时，平台如何选择实际执行设备。
- 平台标准命令如何映射到 JT/T 808、JT/T 1078 和未来厂商协议。
- 指令如何创建、排队、下发、回执、超时、失败、重试和审计。
- 设备能力模板如何决定某个资产上可用哪些命令。
- 视频直播、历史视频调阅、电子围栏、参数设置等能力如何共享同一指令底座。
- P0 阶段应实现哪些最小能力，哪些高风险能力必须延后。

本文档不替代具体协议规范，也不替代 v1.54 之后的 Implementation Plan。后续实现应先基于本文档拆分版本计划，再进入 DDL、API、Gateway 和 Web 开发。

---

## 2. 平台定位

OpenFMS 前期已经完成资产、设备、组织、telemetry、地图、轨迹、告警、媒体证据和报表的基础闭环。下一阶段需要从“被动查看数据”进入“主动管控资产”。

资产指令下发框架的定位是：

> 以资产为业务操作对象，以设备为实际执行载体，以协议适配层为转换边界，形成可追踪、可审计、可扩展的远程管控能力。

推荐业务链路：

```text
Web 资产操作
  -> API 创建平台标准命令
  -> Command Service 校验资产、设备、能力和权限
  -> Command Job 入库
  -> Gateway Dispatch
  -> Protocol Adapter 转换为 JT/T 808 / JT/T 1078 / 厂商协议
  -> Device / Simulator 执行或响应
  -> Gateway 接收回执
  -> Command 状态更新
  -> Web 展示结果、失败原因和审计记录
```

---

## 3. 核心原则

### 3.1 资产是操作对象，设备是执行载体

用户在业务上关心的是“对某辆车、某条船、某个宠物定位器、某个无人机执行操作”，而不是直接选择某个协议报文。

因此 Web 主入口应优先放在资产详情、地图资产弹窗、告警详情和轨迹上下文中。设备详情可以显示命令历史和设备级命令，但不应取代资产视角。

### 3.2 平台标准命令与协议命令分层

平台标准命令表达业务意图，例如：

- `request_location_once`
- `set_position_report_interval`
- `set_geofence`
- `start_live_video`
- `stop_live_video`
- `query_video_records`

协议命令表达具体协议报文，例如：

- JT/T 808 终端参数设置。
- JT/T 808 位置信息查询。
- JT/T 808 文本信息下发。
- JT/T 1078 实时音视频传输请求。
- JT/T 1078 远程录像检索。
- 厂商私有协议命令。

业务层不能直接依赖协议报文结构。协议适配层负责把平台命令转换为具体协议 payload。

### 3.3 设备能力决定可用命令

OpenFMS 不可能一次支持所有设备和所有指令。设备是否可执行某个命令，应由设备型号、能力模板、设备组件、协议和绑定状态共同决定。

示例：

- 普通 GPS 终端支持 `request_location_once`、`set_position_report_interval`。
- MDVR 支持定位、视频通道、直播、历史录像检索。
- Dashcam 支持视频、抓拍、ADAS/DMS 事件。
- 外接传感器通常不直接接收平台命令，由主机设备代为执行。

### 3.4 一个资产可以有多个执行设备

OpenFMS 是多设备融合的资产管理平台，不假设 `1 个资产 = 1 个设备`。

一个资产可能同时绑定：

- 有线 GPS。
- 无线 GPS。
- 4G Dashcam。
- MDVR。
- 冷链监控设备。
- 胎压或蓝牙网关。

命令下发时必须解决“由哪个设备执行”的问题。P0 可以使用显式选择或简单能力匹配，P1/P2 再做自动路由优先级。

### 3.5 指令必须有状态机

指令不是一次 HTTP 请求。它跨 Web、API、数据库、Gateway、协议连接和设备响应，必须有可持久化状态机。

平台至少要区分：

- 指令已创建。
- 指令等待下发。
- 网关已发送。
- 设备已确认收到。
- 设备执行成功。
- 设备执行失败。
- 指令超时。
- 指令被取消。

### 3.6 所有指令必须可追踪、可审计

每条指令必须记录：

- 谁发起。
- 对哪个资产发起。
- 选择或路由到哪个设备。
- 使用哪个标准命令和协议命令。
- 参数是什么。
- 何时下发。
- Gateway 返回什么。
- 设备回执是什么。
- 最终状态是什么。
- 失败原因是什么。

高风险命令必须有更强约束，例如二次确认、权限隔离、审计和后续审批。

### 3.7 默认架构保持简单

P0 不引入 Kafka、NATS、复杂工作流引擎或独立 Command Service。可先由 backend + PostgreSQL + Redis + gateway 完成闭环。

当命令量、批量任务、定时任务、审批和重试变复杂后，再考虑拆分独立服务或后台任务系统。

### 3.8 平台设备 ID 与协议设备身份必须分离

OpenFMS 内部的 `devices.id` 是平台设备 UUID，用于数据库关联、权限校验、审计和 API 返回。

Gateway 在线连接使用的是协议设备身份，例如：

- JT/T 808 的手机号 / 终端号。
- JT/T 1078 的终端手机号、SIM 标识或协议约定身份。
- Teltonika 或厂商私有协议中的 IMEI / vendor device id。

因此所有命令下发都必须同时保留：

- `device_id`：平台设备 UUID。
- `protocol_device_id`：真实协议下行目标。

Backend 创建命令前必须从 `device_identities` 解析当前可用协议身份；Gateway 不应使用平台 UUID 查找 TCP session。

### 3.9 后续指令必须按统一流程接入

每新增一种指令，不应直接在 Web、API 或 Gateway 中临时拼接逻辑，而应按以下顺序接入：

1. 定义平台标准命令，例如 `set_position_report_interval`、`start_live_video`。
2. 定义参数 schema、风险等级、权限要求和审计要求。
3. 定义设备能力判断规则，说明哪些协议、型号、组件或绑定角色支持该命令。
4. 定义协议映射，把平台命令转换为 JT/T 808、JT/T 1078 或厂商协议命令。
5. 定义状态语义，明确成功代表 gateway sent、terminal acknowledged、terminal executed，还是 telemetry refreshed。
6. 定义验收场景，包括 Web 操作、API 结果、Gateway 日志、Simulator / 真实设备响应和审计日志。

低风险指令可以先按 MVP 状态机实现；参数修改、围栏下发、视频控制和车辆控制类指令必须显式评估失败、超时、重试和高风险权限。

---

## 4. 领域模型

### 4.1 核心实体

```mermaid
erDiagram
  ASSETS ||--o{ ASSET_DEVICE_BINDINGS : binds
  DEVICES ||--o{ ASSET_DEVICE_BINDINGS : bound_to
  DEVICE_MODELS ||--o{ COMMAND_TEMPLATES : supports
  DEVICES ||--o{ DEVICE_COMMAND_CAPABILITIES : overrides
  ASSETS ||--o{ COMMAND_JOBS : target
  DEVICES ||--o{ COMMAND_TARGETS : executes
  COMMAND_TEMPLATES ||--o{ COMMAND_JOBS : defines
  COMMAND_JOBS ||--o{ COMMAND_TARGETS : has
  COMMAND_TARGETS ||--o{ COMMAND_ATTEMPTS : dispatches
  COMMAND_ATTEMPTS ||--o{ COMMAND_RESPONSES : receives
  COMMAND_JOBS ||--o{ COMMAND_EVENTS : records
  ACCOUNTS ||--o{ COMMAND_JOBS : creates
```

### 4.2 建议实体说明

| 实体 | 作用 | P0 建议 |
|---|---|---|
| `command_templates` | 平台标准命令定义、参数 schema、风险等级、适用能力 | 可先用代码常量或 seed 表 |
| `device_command_capabilities` | 某型号或某设备支持哪些命令 | 可优先从 `device_models.capabilities` 推导 |
| `command_jobs` | 一次用户发起的业务命令 | P0 必须有 |
| `command_targets` | 该命令实际发给哪个设备或通道 | P0 可合并到 job，也建议独立设计 |
| `command_attempts` | 每次下发尝试，记录 gateway 和协议上下文 | P0 建议有 |
| `command_responses` | 设备回执、协议应答、执行结果 | P0 建议有 |
| `command_events` | 状态变迁日志 | P0 可用 command audit/event 表表达 |

### 4.3 P0 简化模型

P0 可以先使用简化表：

```text
asset_commands
asset_command_attempts
asset_command_responses
```

但字段设计应保留向长期模型演进的空间，不能只做某一个按钮的临时表。

---

## 5. 指令状态机

推荐状态机：

```mermaid
stateDiagram-v2
  [*] --> queued
  queued --> dispatching
  dispatching --> sent
  sent --> acknowledged
  acknowledged --> succeeded
  acknowledged --> failed
  sent --> timeout
  dispatching --> failed
  queued --> cancelled
  sent --> cancelled
  failed --> retrying
  timeout --> retrying
  retrying --> dispatching
  succeeded --> [*]
  failed --> [*]
  timeout --> [*]
  cancelled --> [*]
```

状态含义：

| 状态 | 含义 |
|---|---|
| `queued` | 平台已创建命令，等待下发 |
| `dispatching` | backend 或 gateway 正在准备下发 |
| `sent` | 协议报文已发送到连接或发送通道 |
| `acknowledged` | 设备已确认收到，未必代表执行成功 |
| `succeeded` | 设备执行成功或平台判定成功 |
| `failed` | 协议、设备或平台明确失败 |
| `timeout` | 超过等待时间未收到预期回执 |
| `cancelled` | 用户或系统取消 |
| `retrying` | 正在准备再次下发 |

P0 可以把 `acknowledged` 和 `succeeded` 简化，但数据模型应能区分“收到”和“执行完成”。

---

## 6. 标准命令分类

### 6.1 参数与定位类

| 标准命令 | 业务用途 | JT/T 808 方向 | P0 |
|---|---|---|---|
| `request_location_once` | 立即定位 | 位置信息查询 | 建议首批 |
| `set_position_report_interval` | 修改位置上报频率 | 终端参数设置 | 建议首批 |
| `set_heartbeat_interval` | 修改心跳间隔 | 终端参数设置 | 延后 |
| `query_terminal_params` | 查询终端参数 | 终端参数查询 | 延后 |

### 6.2 围栏类

| 标准命令 | 业务用途 | 协议方向 | P0 |
|---|---|---|---|
| `set_geofence` | 下发电子围栏 | JT/T 808 区域设置或厂商扩展 | 暂不实现 |
| `delete_geofence` | 删除设备侧围栏 | JT/T 808 区域删除或厂商扩展 | 暂不实现 |
| `enable_geofence` | 启用围栏 | 厂商能力差异较大 | 暂不实现 |

围栏 P0 仍以平台侧围栏判断为主。设备侧围栏下发要等命令框架和协议适配稳定后再做。

### 6.3 视频类

| 标准命令 | 业务用途 | JT/T 1078 方向 | P0 |
|---|---|---|---|
| `start_live_video` | 发起直播 | 实时音视频传输请求 | 已在 v1.59 形成会话占位闭环 |
| `stop_live_video` | 停止直播 | 停止实时音视频传输 | 已在 v1.60 形成会话停止闭环 |
| `query_video_records` | 检索历史录像 | 远程录像检索 | P1/P2 |
| `playback_video` | 发起历史视频回放 | 远程录像回放 | P1/P2 |

视频类命令依赖媒体会话、通道、码流、播放地址和超时治理，不应在 command P0 中一次做完。

### 6.4 设备控制类

| 标准命令 | 业务用途 | 风险 |
|---|---|---|
| `reboot_device` | 重启设备 | 中 |
| `restore_factory_settings` | 恢复出厂 | 高 |
| `firmware_upgrade` | 远程升级 | 高 |

设备控制类需要严格权限和审计，P0 暂不实现。

### 6.5 车辆控制类

| 标准命令 | 业务用途 | 风险 |
|---|---|---|
| `cut_fuel_power` | 断油断电 | 极高 |
| `restore_fuel_power` | 恢复油电 | 极高 |

车辆控制类涉及安全、合规和责任边界。P0 只做蓝图规划，不实现。

### 6.6 文本、语音和提示类

| 标准命令 | 业务用途 | P0 |
|---|---|---|
| `send_text_message` | 终端屏幕文本下发 | 暂不实现 |
| `tts_broadcast` | TTS 播报 | 暂不实现 |
| `take_photo` | 抓拍 | 可在媒体 P1 中考虑 |

---

## 7. 命令路由

### 7.1 路由输入

命令路由需要以下信息：

- `asset_id`
- 标准命令类型
- 命令参数
- 用户权限
- 当前组织 scope
- 资产绑定设备列表
- 设备在线状态
- 设备能力
- 协议和网关连接状态
- 可选通道，例如视频 CH1、CH2

### 7.2 P0 路由策略

P0 建议采用保守策略：

1. 如果资产只有一个支持该命令的在线设备，自动选择。
2. 如果资产有多个支持该命令的设备，Web 要求用户显式选择执行设备。
3. 如果没有在线设备，但命令允许离线排队，则进入 `queued`。
4. 如果命令不允许离线排队，则直接失败并给出原因。
5. 如果设备能力不支持该命令，不允许创建命令。

### 7.3 后续路由策略

P1/P2 可增加：

- 主设备优先级。
- 监管设备和企业自有设备优先级。
- 设备角色，例如 `primary_tracker`、`video_host`、`auxiliary_tracker`。
- 命令类型与设备角色映射。
- 多设备并发下发。
- 失败自动切换备用设备。

---

## 8. 协议适配

### 8.1 分层模型

```text
PlatformCommand
  -> CommandRouter
  -> DeviceCommandTarget
  -> ProtocolCommandAdapter
  -> GatewayOutboundEnvelope
  -> Protocol Packet
```

### 8.2 平台命令示例

```json
{
  "command_type": "set_position_report_interval",
  "asset_id": "asset-001",
  "device_id": "device-001",
  "params": {
    "interval_seconds": 30
  }
}
```

### 8.3 JT/T 808 映射示例

`set_position_report_interval` 可映射为终端参数设置。协议适配器负责：

- 校验参数范围。
- 转换为 JT/T 808 参数 ID 和二进制 payload。
- 生成流水号。
- 记录 protocol correlation id。
- 解析终端通用应答。

### 8.4 JT/T 1078 映射示例

`start_live_video` 可映射为实时音视频传输请求。协议适配器负责：

- 选择视频通道。
- 设置码流类型。
- 设置媒体服务器地址和端口。
- 生成直播会话。
- 等待设备推流或返回失败。

### 8.5 Gateway 边界

Gateway 负责：

- 维护设备连接会话。
- 发送协议报文。
- 接收协议回执。
- 把回执转换为 command response event。

Gateway 不负责：

- 判断用户权限。
- 判断资产是否可见。
- 管理业务审批。
- 决定命令是否允许。
- 解释业务结果。

---

## 9. API 边界

### 9.1 建议 API

P0 可设计以下 API：

| API | 用途 |
|---|---|
| `GET /assets/{id}/commands/available` | 查询该资产当前可用命令 |
| `POST /assets/{id}/commands` | 从资产发起命令 |
| `GET /commands` | 查询命令列表 |
| `GET /commands/{id}` | 查询命令详情 |
| `POST /commands/{id}/cancel` | 取消尚未完成的命令 |
| `POST /commands/{id}/retry` | 重试失败或超时命令 |

### 9.2 创建命令输入

```json
{
  "command_type": "request_location_once",
  "device_id": "optional-device-id",
  "channel_id": "optional-channel-id",
  "params": {},
  "client_request_id": "optional-idempotency-key"
}
```

### 9.3 权限建议

建议新增权限：

| 权限 | 含义 |
|---|---|
| `command:read` | 查看命令历史 |
| `command:create` | 创建低风险命令 |
| `command:retry` | 重试命令 |
| `command:cancel` | 取消命令 |
| `command:high_risk` | 执行高风险命令 |
| `command:video` | 发起视频相关命令 |

P0 可以只实现 `command:read` 和 `command:create`，高风险权限先规划。

---

## 10. Web 体验

### 10.1 入口

建议入口：

- 资产详情页：主要命令入口。
- 地图 Marker Popup：少量高频安全命令入口，例如立即定位。
- 告警详情页：上下文命令入口，例如请求当前位置、发起事件视频。
- 设备详情页：查看设备命令历史和设备能力。

### 10.2 命令面板

资产详情页建议增加“指令”区域：

- 可用命令列表。
- 命令风险等级。
- 执行设备选择。
- 参数表单。
- 提交确认。
- 最近命令历史。
- 状态和失败原因。

### 10.3 高风险命令交互

高风险命令必须：

- 显示风险说明。
- 要求二次确认。
- 要求更高权限。
- 记录审计。
- 后续可扩展审批流程。

P0 不实现高风险命令。

---

## 11. 审计和安全

命令是强审计对象。

必须审计：

- 创建命令。
- 取消命令。
- 重试命令。
- Gateway 下发结果。
- 设备回执。
- 高风险命令确认。

安全要求：

- 命令必须遵循 tenant 和 organization subtree scope。
- 用户不能对不可见资产或设备下发命令。
- 用户不能绕过资产直接对隐藏设备下发命令。
- 命令参数必须服务端校验，不能只依赖 Web 表单。
- 协议 payload 不能直接由前端提交。
- 高风险命令不能默认开放给 admin 之外的普通角色。

---

## 12. 与现有蓝图的关系

### 12.1 数据模型蓝图

命令模型应接入目标数据模型：

- `assets` 是业务主体。
- `devices` 是执行载体。
- `asset_device_bindings` 决定资产和设备关系。
- `device_models.capabilities` 决定设备能力。
- `organizations.path` 决定组织子树权限。

### 12.2 网关蓝图

网关负责下行连接和协议适配，但不承载资产权限和业务规则。

### 12.3 视频与多媒体蓝图

直播和录像调阅应建立在命令框架之上：

- 命令负责发起和追踪。
- 媒体会话负责流状态。
- 媒体对象负责持久证据。

### 12.4 地图与 UI 蓝图

地图上的资产操作应调用同一命令 API，不能做地图页私有下发逻辑。

---

## 13. P0 建议范围

v1.54 或后续首个实现版本建议只做：

- 命令蓝图确认。
- DDL 和 API 契约设计。
- `asset_commands`、`asset_command_attempts`、`asset_command_responses` 基础模型。
- 资产详情页命令面板。
- 命令历史列表。
- 一个低风险 JT/T 808 demo 命令：
  - `request_location_once`，或
  - `set_position_report_interval`
- 模拟器能返回简单回执。
- Gateway 能接收 command dispatch 并生成 response event。
- 命令状态能从 `queued` 走到 `sent` / `acknowledged` / `timeout`。
- 审计创建命令和最终状态。

不做：

- 断油断电。
- 车辆控制。
- 批量命令。
- 定时命令。
- 多级审批。
- 真实视频流播放。
- 完整历史视频检索。
- 多协议全覆盖。
- 通用命令模板设计器。

---

## 14. 后续版本建议

| 阶段 | 目标 |
|---|---|
| P0 | 命令框架、状态机、资产详情入口、一个低风险 JT/T 808 demo 命令 |
| P1 | 设备参数设置、立即定位、命令历史、重试、超时治理 |
| P1 | JT/T 1078 直播命令、视频通道选择、直播会话状态 |
| P2 | 历史视频检索和回放、媒体对象关联 |
| P2 | 围栏下发、设备侧围栏状态同步 |
| P2 | 批量命令、定时命令、失败重试策略 |
| P3 | 高风险车辆控制、审批、双人确认、合规策略 |

---

## 15. 开放问题

后续进入实施计划前需要确认：

1. P0 首个命令选择 `request_location_once`，还是 `set_position_report_interval`。
2. P0 是否要求 gateway 真实向 simulator 下发，还是先完成 backend 状态机和模拟回执。
3. 命令是否允许设备离线排队。
4. 命令有效期默认多久，例如 30 秒、2 分钟或 10 分钟。
5. 多设备绑定资产时，P0 是否强制用户选择设备。
6. 命令结果是否进入普通审计日志，还是单独 `command_events`。
7. Web 首个入口放在资产详情页，还是资产详情页 + 地图 Marker Popup。

---

## 16. 结论

资产指令下发框架是 OpenFMS 从“监控平台”走向“资产管控平台”的关键底座。

正确方向不是逐个堆协议按钮，而是先建立：

```text
资产操作入口
  -> 平台标准命令
  -> 设备能力判断
  -> 执行设备路由
  -> 协议适配
  -> Gateway 下发
  -> 设备回执
  -> 状态机
  -> 审计与可追踪
```

只有这个底座稳定后，电子围栏下发、视频直播、历史视频调阅、设备参数设置和高风险车辆控制才有可扩展的实现路径。
