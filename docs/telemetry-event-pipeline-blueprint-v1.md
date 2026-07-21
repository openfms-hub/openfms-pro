# OpenFMS Telemetry / Event Pipeline 蓝图 v1

**状态:** 平台架构蓝图，供 Product Runtime v1.3+、gateway ingestion、API、Web、告警规则和通知运行时规划使用  
**范围:** canonical ingestion event、identity resolution、asset-device binding、telemetry 写入、状态快照、事件、告警、轨迹、raw replay  
**不属于本文范围:** 协议 codec 细节、Web 页面 UI 细节、完整通知渠道实现、完整媒体服务实现

---

## 1. 背景

OpenFMS 已经形成三份关键蓝图：

- 数据模型蓝图定义资产、设备、身份、telemetry、事件、告警、未知设备和多租户数据结构。
- 网关接入蓝图定义真实 IoT 设备和模拟器数据如何通过多协议进入平台，并输出 canonical ingestion event。
- Web 平台蓝图定义运营用户如何查看地图、轨迹、告警、设备、资产和后续通知能力。

中间仍需要一份 pipeline 蓝图回答：

> 设备上报进入 backend 后，如何从 raw/canonical event 变成 telemetry、资产状态、设备状态、事件、告警、轨迹查询数据和通知输入。

本文是这个中间层的设计边界。

---

## 2. 目标

Telemetry / Event Pipeline 的目标是把“协议事实”转化为“平台事实”和“业务状态”：

```text
Gateway Canonical Event
  -> identity resolution
  -> unknown device governance
  -> raw message storage
  -> asset-device binding resolution
  -> telemetry_observations
  -> asset/device state snapshots
  -> events
  -> alerts
  -> notification runtime input
  -> Web/API read models
```

设计目标：

- 支持多厂商、多协议、多设备同资产。
- 保留原始事实，便于排障、审计和 replay。
- 将 unknown device 与正式 telemetry 分流。
- 保证轨迹查询、轨迹回放、实时地图和告警详情的数据一致性。
- 允许 P0 继续使用 Redis `telemetry:*`，但目标契约逐步收敛到 canonical ingestion event。
- 默认 pipeline 应优先进程内 worker、数据库事务和 Redis 等轻量机制；Kafka、NATS、Pulsar 或复杂流处理平台只能作为规模化可选增强。
- 让 gateway 保持轻量，不把资产绑定和业务融合放到协议接入层。

---

## 3. 非目标

P0/P1 不要求，也不应默认引入：

- 立即引入 Kafka、NATS、Pulsar 或复杂流计算引擎。
- 立即实现分布式 exactly-once。
- 立即实现完整视频流媒体服务。
- 立即做所有告警规则类型。
- 立即做复杂驾驶行为评分模型。
- 立即做跨租户数据湖或 BI 仓库。

这些能力应在 pipeline 边界稳定后逐步演进，并只在部署规模、吞吐量或高可用要求确实需要时作为可选增强。

---

## 4. 职责边界

OpenFMS 对模拟器或真实设备的数据处理，应按“接入、解析、处理、存储、应用”分层负责。任何一层都不应越界承担其它层的核心职责，否则后续接入多协议、多厂家设备时会快速失控。

推荐总边界：

```text
模拟器 / 真实设备
  -> Gateway 接入层
  -> Protocol Codec / Adapter
  -> Canonical Ingestion Event
  -> Pipeline / Service
  -> Storage
  -> API / Web / App / AI Agent
```

### 4.0 总体职责矩阵

| 环节 | 核心职责 | 不应承担 |
| --- | --- | --- |
| 模拟器 / 真实设备 | 按真实设备行为连接网关、发送协议报文、接收下行指令 | 不直接写数据库，不绕过网关调用业务 API 模拟 telemetry |
| Gateway 接入层 | 连接管理、会话、心跳、收包、发包、基础 ack、下行命令写回在线设备 | 不判断资产归属、组织权限、告警处置、报表统计 |
| Protocol Codec / Adapter | 协议 framing、decode、encode、厂家字段解析、转换为 canonical event | 不直接写业务表，不把协议字段硬编码成 Web 展示模型 |
| Pipeline / Service | 身份匹配、未知设备治理、资产绑定解析、telemetry 写入、状态快照、事件/告警生成、命令状态推进 | 不处理 TCP 连接，不承担播放器、转码或复杂 BI |
| Storage | 保存 raw/canonical facts、telemetry、状态快照、事件、告警、命令、媒体对象和查询索引 | 不做复杂业务决策 |
| API / Web / App / AI Agent | 按权限查询、展示、操作、处置、辅助分析 | 不解析协议，不直接处理原始设备报文，不绕过 pipeline 写状态 |

这条边界可以压缩成一句平台规则：

> Gateway 负责接入和协议适配，Pipeline 负责把标准事件处理成业务状态，Storage 负责保存事实和状态，API/Web/App/AI Agent 负责面向用户呈现和操作。

### 4.1 Gateway 职责

Gateway 负责：

- 连接、会话、心跳、ack。
- 协议 framing、decode、encode。
- observed identity 提取。
- telemetry payload、alarm/event hint、sensor payload 标准化。
- raw metadata 采集。
- 输出 canonical ingestion event。

Gateway 不负责资产绑定、组织权限、规则计算、状态融合和通知发送。

### 4.2 Pipeline 职责

Pipeline 负责：

- 接收 canonical ingestion event。
- 保存 raw message 元数据和必要样本。
- 解析 identity 到 `device_identities` / `devices`。
- 未匹配时进入 `unknown_devices` / `unknown_device_observations`。
- 根据 `asset_device_bindings` 解析写入时资产快照。
- 写入 `telemetry_observations`。
- 更新 `asset_state_snapshots` 和 `device_state_snapshots`。
- 生成 `events`。
- 触发或更新 `alerts`。
- 为 notification runtime 输出候选通知事件。

### 4.3 API/Web 职责

API/Web 负责：

- 按租户和 organization scope 查询数据。
- 展示地图、轨迹、告警、设备和 unknown device 治理。
- 调用告警处置 API。
- 不直接参与 telemetry 写入和状态融合。

### 4.4 Simulator 职责

Simulator 应像真实设备一样工作：

- 通过 JT/T 808、JT/T 1078、Teltonika FMB 或其它协议连接 Gateway。
- 按协议上报位置、状态、报警、媒体会话相关数据。
- 接收并响应平台下发的协议命令。
- 用 demo 场景和 demo 设备身份服务验收目标。

Simulator 不应通过内部 API 直接伪造资产状态、告警或命令结果。只有在测试工具明确标记为 fixture / seed 的情况下，才允许直接初始化数据库数据。

### 4.5 Storage 职责

Storage 层保存事实、状态和索引，但不承担业务解释：

- `telemetry_raw_messages` 或对象存储保存原始报文、大报文和解析元数据。
- `telemetry_observations` 保存标准 telemetry fact。
- `asset_state_snapshots` 和 `device_state_snapshots` 保存当前状态。
- `events` 和 `alerts` 保存业务事件和告警。
- `asset_commands`、`command_attempts`、`command_responses` 保存命令生命周期。
- `media_channels`、`media_streams`、`media_objects` 保存媒体通道、直播会话和媒体对象引用。
- `unknown_devices` 保存未识别设备治理状态。

业务判断应由 Pipeline / Service 层完成，再以明确结果写入 Storage。

---

## 5. 输入契约

目标输入是 gateway canonical ingestion event。P0 可以兼容 `protocol.NormalizedTelemetry`，但 backend 应逐步向 envelope 结构过渡。

推荐输入结构：

```json
{
  "event_id": "uuid",
  "tenant_hint": "default",
  "gateway_id": "gateway-1",
  "protocol": "jtt808",
  "received_at": "2026-07-09T10:00:00Z",
  "remote_addr": "10.0.0.10:12345",
  "observed_identity": {
    "identity_type": "terminal_no",
    "raw_value": "013800000001",
    "normalized_value": "013800000001"
  },
  "message": {
    "message_id": "0x0200",
    "sequence_no": 42,
    "message_type": "location_report"
  },
  "payload": {
    "ts": "2026-07-09T10:00:00Z",
    "position": {
      "lng": 121.4737,
      "lat": 31.2304,
      "coord_system": "wgs84"
    },
    "speed": 42.5,
    "heading": 180,
    "ignition": true,
    "sensor_payload": {
      "fuel_level": 72.4,
      "door_open": false
    },
    "quality": {
      "satellites": 12,
      "accuracy": 8.5
    },
    "alarm_hints": [
      {
        "type": "overspeed",
        "severity": "warning",
        "detail": "speed above threshold"
      }
    ]
  },
  "raw": {
    "hash": "sha256...",
    "size_bytes": 128,
    "storage_ref": "object://raw/...",
    "inline_sample": "hex-prefix"
  }
}
```

关键要求：

- `event_id` 或等价幂等键必须存在。
- `protocol + identity_type + normalized_value` 是 identity resolution 的核心输入。
- `received_at` 是平台接收时间；`payload.ts` 是设备事件时间。
- `position` 保留原始坐标，默认 WGS84；展示坐标由后续坐标处理生成。
- `sensor_payload` 保持开放 JSON，但应尽量带 component/channel hint。
- `alarm_hints` 是设备或协议上报的事件线索，不等于最终告警实例。

---

## 6. Pipeline 主流程

### 6.1 Step 1: Envelope Validation

校验输入结构：

- 必填字段是否存在。
- 时间字段是否可解析。
- identity 是否可归一化。
- 坐标范围是否合理。
- raw metadata 是否可追踪。

失败策略：

- 结构不可解析：写 decode error / dead-letter，不进入正式 telemetry。
- 坐标异常但其他字段可用：可写 telemetry，但 `quality` 标记 `invalid_position`。
- 时间异常：使用 `received_at` 作为 fallback，并在 `quality` 中标记。

### 6.2 Step 2: Raw Message Storage

Pipeline 应优先保存 raw metadata：

- 小报文或失败样本可短期 inline 保存。
- 大报文保存对象存储 URI、hash、大小和 content type。
- 解析摘要进入 `payload_json`。
- parse 状态使用 `parsed` / `failed` / `ignored`。

Raw message 记录可先于正式 identity resolution 创建。identity 成功后补充 `tenant_id`、`device_id`、`identity_id`。

### 6.3 Step 3: Tenant Resolution

租户解析来源按优先级：

1. 已验证 `device_identities.tenant_id`。
2. gateway / endpoint / API key / MQTT namespace 提供的 tenant hint。
3. 协议 identity 可唯一匹配的租户。
4. 无法确定时进入 unknown device，`tenant_hint` 可为空。

原则：

- 不能跨 tenant 匹配设备。
- tenant hint 只是线索，不是最终授权。
- 同一 identity 在多个租户冲突时，应进入冲突治理，不自动归属。

### 6.4 Step 4: Identity Resolution

使用：

```text
tenant_id + protocol + identity_type + normalized_value
```

匹配 `device_identities`。

状态处理：

| identity 状态 | Pipeline 行为 |
|---|---|
| `verified` | 继续解析设备和绑定 |
| `pending` | 可记录 raw 和 observation，是否进入正式 telemetry 由策略决定 |
| `blocked` | 记录 block hit，不进入正式 telemetry |
| `released` | 不继续绑定，进入 unknown 或 ignored |
| not found | 写 unknown device / observation |

### 6.5 Step 5: Unknown Device 分流

未匹配身份默认不写入正式 `telemetry_observations`。

Pipeline 应：

- upsert `unknown_devices`。
- 更新 first_seen、last_seen、seen_count。
- 保存 `unknown_device_observations` 样本。
- 关联 raw message。
- 支持后续认领为正式 device identity。

认领后：

- 新上报进入正式 telemetry。
- 旧 unknown observations 是否回放进入正式 telemetry，作为运营动作，不自动发生。

### 6.6 Step 6: Device Resolution

identity 解析成功后得到：

- `device_id`
- `device_model_id`
- `device_type` 快照
- capabilities / component definitions

如果 device 不存在、停用或生命周期异常：

- 可记录 raw 和 operational event。
- 是否进入 telemetry 由设备状态策略决定。

### 6.7 Step 7: Asset Binding Resolution

使用 `asset_device_bindings` 查找在 telemetry `ts` 时刻有效的绑定：

```text
device_id + ts
  -> active binding where effective_from <= ts < effective_to
  -> asset_id
  -> org_id snapshot
  -> asset_type snapshot
  -> binding_role
```

原则：

- telemetry 写入时保留 asset 快照，避免历史查询被当前绑定变化污染。
- 一个设备在同一时刻原则上只能绑定到一个主资产；特殊共享设备应显式建模。
- 一个资产可以同时绑定多个设备。
- binding role 用于后续状态融合，不由 gateway 判断。

未绑定设备：

- 可写入 device-scoped telemetry，`asset_id` 为空。
- tenant 级用户在设备管理中可见未绑定设备。
- 不进入资产状态快照，除非后续绑定回放策略明确允许。

---

## 7. Telemetry 写入规则

### 7.1 telemetry_observations 是事实流

`telemetry_observations` 记录设备上报事实，不应被后续资产绑定变化改写。

必须保存：

- `tenant_id`
- `asset_id` 写入时快照，可为空
- `device_id`
- `identity_id`
- `asset_type` 写入时快照
- `device_type` 写入时快照
- `protocol`
- `observed_device_id`
- `ts`
- `received_at`
- `ingest_seq`
- `position` / `coord_system`
- `display_position` / `display_coord_system`
- `sensor_payload`
- `quality`
- `raw_message_id`

### 7.2 幂等与去重

推荐幂等键：

```text
tenant_id + device_id + protocol + message_id + sequence_no + received_at bucket
```

落库唯一约束仍按 TimescaleDB 友好方式：

```text
tenant_id + device_id + ts + ingest_seq
```

处理策略：

- 同一设备同一 `ts` 有多条有效报文时递增 `ingest_seq`。
- 完全重复报文不重复写入 telemetry，可更新 raw seen count 或忽略。
- replay 应保留原始 `ts`，但记录 replay metadata。

### 7.3 时间语义

- `ts`: 设备事件时间，用于轨迹、告警发生时间、历史查询。
- `received_at`: 平台接收时间，用于排障、延迟统计、运营监控。
- `created_at`: 数据库写入时间，如表有该字段。

查询轨迹和告警详情时默认使用 `ts`。排障页面可对比 `ts` 与 `received_at`。

### 7.4 坐标语义

OpenFMS 保留两类坐标：

- `position`: 原始定位点，PostGIS `geometry(Point, 4326)`，通常为 WGS84。
- `display_position`: 展示坐标，PostGIS `geometry(Point, 4326)`，可为 GCJ-02 / BD-09 等。

策略：

- codec 不隐式改写原始坐标。
- pipeline 可按租户、地图 provider 或区域策略生成 `display_position`。
- 国内地图展示优先使用 `display_position`。
- 空间判断要明确使用原始坐标还是展示坐标；默认业务地理计算使用 `position`，地图展示使用 `display_position`。

---

## 8. 多设备同资产融合策略

Pipeline 必须支持一个资产同时绑定多个独立设备。

典型绑定：

```text
Asset A
  -> Device 1: primary_tracker
  -> Device 2: backup_tracker
  -> Device 3: regulatory_dashcam
  -> Device 4: mdvr
       -> component: door sensor
       -> component: temperature sensor
```

### 8.1 Source 保留原则

每条 telemetry 必须保留 source：

- source device
- source identity
- protocol
- binding role
- component/channel hint
- raw message

资产状态可以融合，但事实流不能丢失来源。

### 8.2 主位置选择

`asset_state_snapshots.last_position` 不是简单使用“最新一条 telemetry”，而应由策略决定。

P0 推荐规则：

1. 优先使用 active binding 中 `binding_role = primary_tracker` 的设备位置。
2. primary_tracker 超过 offline threshold 未上报时，使用 `backup_tracker`。
3. 如果只有 MDVR / Dashcam 且有定位能力，可使用其位置。
4. 过滤无效坐标、漂移点、低质量定位。
5. 多源同一时间冲突时，保留 telemetry 事实，在 `quality` 或 state metadata 中标记冲突。

未来可引入可配置 priority：

```json
{
  "position_source_priority": [
    "primary_tracker",
    "regulatory_dashcam",
    "mdvr",
    "backup_tracker"
  ],
  "fallback_after_seconds": 300
}
```

### 8.3 运动状态

`motion_status` 可由速度、点火、ACC、位置变化综合判断。

P0 建议：

- `moving`: speed 高于阈值，或连续位置变化明显。
- `stopped`: ignition on 但速度低于阈值。
- `idle`: ignition off 或长时间静止。
- `unknown`: 缺少有效数据。

状态来源和判断字段应记录在 snapshot metadata。

### 8.4 传感器融合

外接传感器通过主设备上报时：

- 原始扩展进入 `telemetry_observations.sensor_payload`。
- 如果组件已登记，可解析 component_id / component_channel。
- 需要形成业务状态的字段进入 `asset_state_snapshots.sensor_state` 或独立 domain snapshot。
- 需要处置的异常进入 `events` / `alerts`。

示例：

| 传感器 | telemetry | asset state | event/alert |
|---|---|---|---|
| 门磁 | `sensor_payload.door_open` | 当前门状态 | 异常开门事件 |
| 油感 | `fuel_level` 或 sensor payload | 当前油量 | 油量骤降告警 |
| 温湿度 | sensor payload | 当前温湿度 | 超温告警 |
| 胎压 | sensor payload | 当前胎压 | 胎压异常告警 |

---

## 9. 状态快照更新

### 9.1 asset_state_snapshots

资产状态快照服务消费 telemetry facts，按融合策略更新：

- last_telemetry_at
- last_position
- display_position
- speed
- heading
- online_status
- motion_status
- current_device_id
- sensor_state / metadata

注意：

- snapshot 是读模型，不是事实源。
- 历史轨迹查询不从 snapshot 读，而从 telemetry 读。
- snapshot 可被重建。

### 9.2 device_state_snapshots

设备状态快照关注设备运维：

- last_seen_at
- last_telemetry_at
- online_status
- protocol
- gateway_id
- remote_addr
- battery / power 状态
- firmware/version metadata

设备在线不等于资产在线。资产在线应由绑定角色、位置来源和业务策略融合得出。

### 9.3 乱序和迟到数据

IoT 场景常见迟到和乱序。

建议：

- telemetry facts 按原始 `ts` 写入。
- snapshot 只接受比当前 `last_telemetry_at` 更新、或在允许修正窗口内质量更高的数据。
- 迟到数据仍可用于轨迹查询和报表。
- 如果迟到数据触发事件，应根据规则类型决定是否生成历史事件，避免对当前告警造成误扰。

---

## 10. Event 生成

`events` 是事实事件流，记录“发生过什么”。它不等同于告警。

事件来源：

- 设备报警 hint：SOS、断电、低电、震动、ADAS/DMS。
- telemetry 派生：超速、急加速、急刹、长时间停留。
- geofence 判断：进围栏、出围栏、越界停留。
- 设备状态：上线、离线、频繁重连。
- 系统或用户操作：手工标注、规则变更、处置动作。

Event 生成原则：

- 每个事件保留 `tenant_id`、`asset_id`、`device_id`、`event_type`、`ts`、`source`、`position` 和 payload。
- 设备上报 alarm hint 可以直接生成 device event，也可以作为规则输入。
- 事件应尽量幂等，避免同一报文反复生成重复事件。
- 事件可被告警引用，也可独立展示。

---

## 11. Alert 生成和生命周期

`alerts` 是需要运营人员关注或处置的异常实例。

### 11.1 规则输入

Alert Rule Engine 可消费：

- telemetry observation
- event
- asset state snapshot
- device state snapshot
- geofence / route context
- schedule / tenant policy

### 11.2 指纹和去重

告警应使用 fingerprint 合并重复触发：

```text
tenant_id + rule_id/type + asset_id/device_id + normalized target
```

示例：

- 同一车辆持续超速：一个 active alert，更新 `last_seen_at`。
- 同一车辆多次进出围栏：按规则决定合并或生成多个 alert。
- 同一设备频繁掉线：一个 active alert，重复触发写 `alert_events.repeated`。

### 11.3 生命周期

状态：

- `active`
- `acknowledged`
- `cleared`
- `suppressed`
- `closed`

处置：

- 确认：记录确认人、确认时间和备注。
- 清除：系统自动或人工清除。
- 关闭：人工完成处置。
- 后续可升级为工单流程。

### 11.4 通知输出

Alert 生成或状态变化后，可输出 notification candidate：

```text
alert.triggered
alert.repeated
alert.escalated
alert.cleared
```

是否邮件、SMS、声音提醒、Web push，应由 notification policy 决定，不由 alert engine 直接发送。

---

## 12. 轨迹查询与轨迹回放数据保证

v1.3 轨迹回放依赖 telemetry 数据质量。

Pipeline 应保证：

- 每条位置 telemetry 有稳定的 `asset_id` 写入时快照。
- 同一资产多设备上报时，track API 可选择 source 策略。
- `position` 和 `display_position` 语义清晰。
- `ts` 可用于排序，`received_at` 可用于排障。
- `quality` 能标识无效点、漂移点、迟到点、来源设备。

轨迹查询策略：

| 模式 | 数据来源 |
|---|---|
| 默认资产轨迹 | 使用资产主位置策略筛选后的 telemetry |
| 按设备轨迹 | 使用指定 `device_id` telemetry |
| 全来源诊断轨迹 | 展示同一资产所有 source device telemetry |
| 回放轨迹 | 使用默认资产轨迹，保留速度、方向、停留点和事件标记 |

P0 可以先实现默认资产轨迹。诊断模式和多源对比可放到 v1.4+。

---

## 13. Geofence / Route / Map Context

围栏和路线判断应作为 pipeline 或 rule engine 的可选处理阶段。

输入：

- telemetry position
- asset_id / asset_type
- org scope
- geofence / route definitions
- schedule

输出：

- geofence enter / exit events
- route deviation events
- potential alerts

注意：

- 地图展示坐标和业务判断坐标必须明确。
- 中国地图纠偏不应污染原始 telemetry。
- 围栏判断使用哪套坐标，应在 map provider / tenant policy 中明确。

---

## 14. Media Event 边界

MDVR、Dashcam、ADAS/DMS 事件可能带事件视频、截图或录像片段。

Pipeline 只负责：

- 从 canonical event 生成事件或告警。
- 在 event/alert payload 中保留 media hint。
- 创建或关联 `media_objects` 元数据。

不负责：

- 直播流转发。
- 视频文件转码。
- 长期媒体对象生命周期。

这些属于 media service。

---

## 15. 可观测性与运营

Pipeline 必须可运营，否则真实设备接入后很难排障。

建议指标：

- ingestion events received。
- parse/validation failures。
- identity matched / unknown / blocked。
- raw messages stored。
- telemetry written。
- events generated。
- alerts triggered。
- snapshot updates。
- processing latency。
- late telemetry count。
- duplicate/drop count。

建议诊断维度：

- tenant
- protocol
- gateway id
- device identity
- device id
- asset id
- message type
- raw message hash
- event id / correlation id

---

## 16. Replay 策略

Replay 用于：

- 协议 parser 修复后重放。
- unknown device 认领后补写历史。
- bug 修复后重建事件或状态。
- 排障复现。

Replay 原则：

- replay 不应破坏原始 `ts`。
- replay 应记录 replay job id / metadata。
- 可选择只重放 raw -> telemetry，或 telemetry -> events/alerts/snapshots。
- 默认不自动触发外部通知，避免历史数据扰动用户。
- replay 前应可 dry-run 估算影响范围。

---

## 17. P0 到 v1 演进路径

### 17.1 当前 P0

当前 runtime 使用：

```text
gateway codec
  -> protocol.NormalizedTelemetry
  -> Redis telemetry:{device_id}
  -> backend telemetry ingest
  -> repository.Insert
```

这个链路可以继续保持可运行，但它还缺少完整 envelope、raw message、identity resolution、binding resolution、unknown 分流和事件/告警生成边界。

### 17.2 v1.3 附近

建议只做必要收敛：

- 定义 canonical ingestion event Go 类型或 JSON contract。
- backend ingest 接受旧 `NormalizedTelemetry` 并转换为内部 envelope。
- track API 使用 `telemetry_observations` 的 asset、device、identity、protocol、observed identity 和 raw reference 字段。
- 为轨迹回放补充质量字段和 source 策略。
- alert rule builder 先消费已有 telemetry/event 字段，不引入复杂流计算。

### 17.3 v1.4 / v1.5

- 完整 raw message metadata。
- unknown device observations 增强。
- 多设备同资产 source policy 配置。
- geofence / route pipeline。
- notification runtime policy。
- replay job。
- pipeline diagnostics API。

### 17.4 v2.0 前后

- message bus 抽象，保持 Redis 默认可用，同时允许大规模部署替换。
- pipeline worker 横向扩展。
- 更严格的幂等和顺序保证。
- 高吞吐事件表或事件 Timescale 化。
- 规则引擎插件化。
- 数据湖 / BI 同步。

---

## 18. 与现有蓝图的关系

| 文档 | 关系 |
|---|---|
| `data-model-blueprint-v1.md` | 定义 pipeline 使用和写入的数据实体 |
| `data-model-schema-v1.md` | 定义 telemetry、raw、events、alerts 的落库字段 |
| `gateway-ingestion-blueprint-v1.md` | 定义 pipeline 的上游输入边界 |
| `web-platform-blueprint-v1.md` | 定义 pipeline 结果如何被运营用户使用 |
| `api-contract-v1.md` | 定义 telemetry、alerts、unknown device 等资源的 API 边界 |
| `protocol-abstraction.md` | 定义 codec 抽象与当前 P0 协议接口 |

---

## 19. 后续产物建议

建议后续按顺序补齐：

1. `Ingestion Contract v1`: canonical event envelope 字段级契约。
2. `Telemetry Source Policy v1`: 多设备同资产位置和状态融合策略。
3. `Alert Rule Runtime v1`: 告警规则 builder 到运行时的执行契约。
4. `Notification Runtime v1`: 邮件、SMS、Web、声音提醒的策略和运行边界。
5. `Replay and Retention Policy v1`: raw、telemetry、event、media 的保留与回放策略。

---

## 20. 结论

OpenFMS 的 pipeline 层应成为“设备事实”和“业务状态”之间的稳定转换层。

它不替代 gateway，也不替代 Web/API；它负责把多协议、多身份、多设备、多传感器的输入，转换为可查询、可回放、可告警、可运营的事实流和状态快照。这个边界明确后，v1.3 的轨迹回放、地图供应商、告警规则 builder 和通知运行时都可以在同一套数据语义上继续推进。
