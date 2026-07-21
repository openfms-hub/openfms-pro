# OpenFMS 网关接入层蓝图 v1

**版本:** 1.0  
**日期:** 2026-07-09  
**状态:** 平台架构蓝图，供网关、协议、ingestion、unknown device、telemetry pipeline 和后续 v1.3+ 规划使用  

---

## 1. 目的

本文档定义 OpenFMS 网关接入层的长期设计边界。它承接：

- [OpenFMS 数据模型蓝图 v1](data-model-blueprint-v1.md)
- [OpenFMS API Contract v1](api-contract-v1.md)
- [OpenFMS Protocol Abstraction Layer Spec](protocol-abstraction.md)
- [OpenFMS Web 平台功能蓝图 v1](web-platform-blueprint-v1.md)

数据模型蓝图回答“设备、身份、telemetry、事件和告警如何建模”；Web 蓝图回答“用户如何使用这些能力”；本网关蓝图回答：

> 真实 IoT 设备和模拟器数据如何进入 OpenFMS，如何被识别、标准化、隔离、治理，并进入后续 telemetry、事件、告警、视频和状态链路。

本文档不替代具体协议规范，也不替代后续 Telemetry/Event Pipeline 蓝图。它定义网关接入层的边界、职责、数据流、协议扩展方式和治理策略。

端到端数据链路的完整职责矩阵以 [Telemetry / Event Pipeline 蓝图 v1](telemetry-event-pipeline-blueprint-v1.md) 为准：

```text
模拟器 / 真实设备
  -> Gateway 接入层
  -> Protocol Codec / Adapter
  -> Canonical Ingestion Event
  -> Pipeline / Service
  -> Storage
  -> API / Web / App / AI Agent
```

本网关蓝图只定义其中的 Gateway 接入层与 Protocol Codec / Adapter 边界。

---

## 2. 网关层定位

OpenFMS 网关接入层应定位为：

> 多协议、多厂商、多形态 IoT 设备进入平台的边界层。

它负责接入设备、解析协议、识别上报身份、维护连接会话、产生标准化接入事件，并将数据交给 backend ingestion。它不应变成业务数据库服务，也不应承载完整资产权限、告警规则和报表逻辑。

推荐边界：

```text
设备 / 模拟器 / 厂商平台
  -> Gateway 接入
  -> Protocol Codec
  -> Canonical Ingestion Event
  -> Redis / Message Bus
  -> Backend Ingest
  -> Identity Resolution
  -> Telemetry / Raw Message / Unknown Device
  -> Event / Alert / State Snapshot
```

---

## 3. 当前实现基线

当前 OpenFMS 已具备可运行 Docker demo：

- `cmd/gateway` 启动多个协议监听服务。
- 协议 codec 通过 `internal/core/protocol.Codec` 抽象。
- 当前 codec 包括 JT/T 808、JT/T 1078、Teltonika FMB。
- 网关 TCP server 负责 handshake、decode、ack、normalize、session register。
- 网关将 normalized telemetry 发布到 Redis `telemetry:{device_id}`。
- backend ingestion 订阅 `telemetry:*`，写入目标模型 telemetry。
- WebSocket 和 Web 地图消费 backend 派生的实时状态。

当前实现是 P0 可运行基线，但仍需在目标架构上明确：

- gateway 事件 envelope。
- 原始报文保留策略。
- unknown device 治理边界。
- 多协议身份归一化。
- MDVR、JT/T 1078、视频通道和事件视频接入边界。
- command 下行和设备配置边界。
- 可观测性、重放、幂等和扩展机制。

---

## 4. 设计原则

### 4.1 协议接入和业务治理解耦

网关负责协议和连接，backend 负责业务治理。

网关可以识别上报身份和协议，但不应依赖复杂业务查询才能接收数据。设备是否已登记、是否绑定资产、是否处于阻断状态、是否产生 unknown device，应由 backend ingestion 和治理服务统一判定。网关可以做连接级拦截和 blocklist 快速判断，但不应把资产绑定、组织权限和业务状态融合放进协议接入路径。

### 4.2 设备身份不是设备主键

网关收到的 IMEI、JT/T 808 终端号、Teltonika IMEI、手机号、SIM、厂商 SN、MQTT client id 都是 observed identity。它们应进入 `device_identities` 或 `unknown_devices` 的匹配流程，而不是直接等同于 `devices.id`。

### 4.3 原始事实必须可追溯

协议报文、接入时间、网关实例、远端地址、协议、observed identity、解析结果和错误都应可追溯。P0 可简化存储，但目标架构必须能支持排障、重放、审计和证据链。

### 4.4 Canonical Event 先于业务表

网关不应直接写 `telemetry_observations`。它应输出 canonical ingestion event，由 backend ingest 负责 identity resolution、binding resolution、raw message storage、telemetry write、state snapshot update、event/alert pipeline。

### 4.5 复合设备按主机和组件表达

MDVR 主机通过 GPS、视频通道、ADAS/DMS、IO、RS232/RS485 外接传感器上报数据时，网关仍以主机身份接入。摄像头、油感、门磁等通过 `device_components`、`sensor_payload`、media channel 和事件表达。

### 4.6 网关不处理资产-设备业务关系

OpenFMS 不应假设 `1 个资产 = 1 个设备`。真实业务中，一个车辆、船舶、宠物或其他资产可以同时安装多个独立通信设备。

典型场景：

- 汽车租赁车辆同时安装一个有线 GPS 和多个无线 GPS。
- 网约车同时安装政府监管 4G Dashcam 和企业自有 MDVR。
- 物流配送车安装 4G Dashcam 或 4G MDVR，并通过主机接入门磁、温湿度、载重、胎压等传感器。
- 同一资产同时有定位终端、视频终端、冷链监控主机和蓝牙传感器网关。

目标业务模型应表达为：

```text
Asset
  -> Device 1 独立主设备
       -> DeviceComponent / Sensor / Channel
  -> Device 2 独立主设备
       -> DeviceComponent / Sensor / Channel
  -> Device 3 独立主设备
       -> DeviceComponent / Sensor / Channel
```

这些关系属于 backend 数据模型和 pipeline 的职责，不属于网关职责。对网关来说，上述设备只是不同连接、不同协议身份、不同通道和不同报文来源。网关不应判断：

- 设备当前绑定哪个资产。
- 一个资产绑定了几个设备。
- 哪个设备是主定位设备。
- 哪个设备是监管设备或企业自有设备。
- 多个设备上报冲突时哪个优先。
- 某个传感器最终是否进入资产状态。

网关需要做的是保留足够的数据来源信息，使 backend pipeline 能够处理多设备同资产场景：

- observed device identity。
- protocol。
- gateway id。
- remote addr。
- message type。
- component/channel hint。
- raw message metadata。
- observed timestamp / received timestamp。

设备建模和绑定判断规则仍应由 backend 和业务配置承担：

- 有独立通信、独立身份、独立生命周期和独立运维需求的硬件，登记为 `device`。
- 通过主机 IO、RS232、RS485、CAN、蓝牙等接入且不直接与平台通信的外设，登记为 `device_components`。
- `asset_device_bindings` 必须支持一个资产绑定多个设备。
- binding role 应表达设备角色，例如 `primary_gps`、`backup_gps`、`regulatory_dashcam`、`mdvr`、`sensor_gateway`、`cold_chain_monitor`。
- telemetry 必须在 backend 写入时保留 source device / source identity，不能只保留 asset。

多个设备为同一资产上报位置、状态、告警和传感器数据时，网关只负责“接进来、解出来、标准化、带来源发出去”。哪个位置成为资产当前主位置、多个传感器如何融合、冲突如何处理，应由后续 Telemetry/Event Pipeline 蓝图定义。

### 4.7 Unknown 不等于丢弃

未知身份上报不应静默丢弃。系统应可选择：

- 记录 unknown device。
- 保存短保留 raw message / observation。
- 不进入正式 telemetry。
- 认领后未来上报进入正式 telemetry。

### 4.8 P0 保持简单，但不破坏扩展

当前 Redis Pub/Sub 可以继续作为 P0 事件通道，并应作为标准自托管部署的默认选择。目标设计只需要保留消息通道抽象，使未来大规模部署可以选择 Kafka、NATS、Pulsar、MQTT broker 或云消息服务，而不改变协议 codec 和 Web/API 边界；这些重型组件不应成为默认依赖。

---

## 5. 网关职责边界

### 5.1 网关应负责

- TCP/UDP/HTTP/MQTT 等接入监听。
- 协议 framing、decode、encode、ack。
- 设备 handshake、心跳、连接会话。
- 上报身份提取和 observed identity 标准化。
- 协议字段标准化为 canonical event。
- 原始报文元数据采集。
- 基础连接级限流和防护。
- 下行命令路由到在线会话。
- 连接日志和可观测性。

### 5.2 网关不应负责

- 资产权限判断。
- 组织 scope 判断。
- 告警规则计算。
- 行程切分和报表统计。
- 用户级通知发送。
- Web 页面状态拼装。
- 复杂业务数据 join。
- 长期媒体存储。

这些职责应在 backend services、pipeline services、media services 或 Web/API 层完成。

---

## 6. 分层架构

```text
Gateway Runtime
  ├── Listener Layer
  │     ├── TCP listener
  │     ├── UDP listener
  │     ├── HTTP webhook receiver
  │     └── MQTT adapter
  ├── Protocol Codec Layer
  │     ├── JT/T 808
  │     ├── JT/T 1078
  │     ├── Teltonika FMB
  │     └── Vendor private protocols
  ├── Session Layer
  │     ├── handshake
  │     ├── online/offline
  │     ├── heartbeat
  │     └── command route
  ├── Normalization Layer
  │     ├── observed identity
  │     ├── telemetry
  │     ├── alarm/event hint
  │     ├── component payload
  │     └── media/session hint
  ├── Ingestion Publisher
  │     ├── Redis P0
  │     └── future message bus
  └── Observability
        ├── metrics
        ├── logs
        ├── traces
        └── dead-letter / decode errors
```

---

## 7. 协议扩展模型

当前 `protocol.Codec` 是正确方向。目标协议接入应保持 codec 插件式扩展。

协议扩展的核心原则是：

```text
Protocol Adapter / Codec
  -> Canonical Ingestion Event
  -> Backend Pipeline
```

上层资产、设备、轨迹、告警、Web 页面和 API 不应关心数据来自 JT/T 808、JT/T 1078、Teltonika、厂商私有协议、MQTT、HTTP webhook 还是第三方平台同步。

### 7.1 Codec 职责

每个 codec 负责：

- 协议名称和默认端口。
- handshake。
- framing。
- decode。
- ack。
- command encode。
- normalize。
- heartbeat interval。

协议层需要统一抽象出：

- observed identity。
- message type。
- telemetry payload。
- alarm/event hint。
- component/channel hint。
- media/session hint。
- raw metadata。
- command encode/decode。

### 7.2 Codec 不负责

- 查询或判断资产绑定。
- 写数据库。
- 生成最终业务告警。
- 决定用户是否可见。
- 发送 WebSocket。

### 7.3 协议注册

新增协议应只新增 codec 包和必要配置：

```text
internal/gateway/codec/vendorx
  -> implements protocol.Codec
  -> self-registers
  -> gateway starts listener or adapter
```

成熟阶段可将协议注册从 Go blank import 演进为配置驱动或插件驱动，但 P0/P1 不必过早动态化。

### 7.4 厂商协议适配

新增厂商协议时，不应修改资产、设备、轨迹、告警和 Web 页面模型。理想接入步骤：

1. 新增协议 adapter/codec。
2. 定义 observed identity 提取规则。
3. 定义 raw message metadata。
4. 映射 telemetry、alarm/event hint、component/channel hint。
5. 将结果输出为 canonical ingestion event。
6. 使用 backend identity resolution 和 unknown device 治理闭环。

如果厂商平台通过 HTTP API 或 webhook 推送数据，也应视为一种 gateway adapter，而不是绕过 identity、raw message、unknown device 和 telemetry pipeline。

---

## 8. Canonical Ingestion Event

网关对外应输出 canonical ingestion event，而不只是 `NormalizedTelemetry`。

推荐 envelope：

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
    }
  },
  "raw": {
    "hash": "sha256...",
    "size_bytes": 128,
    "storage_ref": "object://raw/...",
    "inline_sample": "hex-prefix"
  }
}
```

P0 可以继续用 Redis `telemetry:{device_id}`，但 v1 接口应逐步向 envelope 收敛。这样可以支持：

- 多协议统一接入。
- unknown device observations。
- raw message 存储。
- decode error 追踪。
- telemetry 重放。
- downstream pipeline 幂等处理。

---

## 9. 设备身份识别

### 9.1 Observed Identity

网关只提取 observed identity：

| 协议/来源 | observed identity |
|---|---|
| JT/T 808 | 终端手机号、终端 ID、认证码 |
| JT/T 1078 | 终端 ID、通道号、音视频逻辑通道 |
| Teltonika FMB | IMEI |
| HTTP/MQTT | client id、device sn、token、厂商设备号 |
| 厂商平台 webhook | vendor device id、sn、imei |

### 9.2 Identity Resolution

backend ingest 根据：

```text
tenant_id + protocol + identity_type + normalized_value
```

匹配 `device_identities`。

匹配结果：

| 结果 | 处理 |
|---|---|
| verified | 解析为正式 device，继续 binding resolution |
| pending | 可记录 observation，但不一定进入正式 telemetry |
| blocked | 拒绝或隔离，记录安全事件 |
| not found | 写 unknown_devices / unknown_device_observations |
| duplicate/conflict | 写入冲突事件，进入人工治理 |

### 9.3 Unknown Device

Unknown device 治理应由 backend 统一完成：

- 网关上报 observed identity。
- backend 未匹配时创建或更新 unknown device。
- 记录 first_seen、last_seen、observation_count、protocol、raw_value、normalized_value、remote_addr、gateway_id。
- Web 可认领为新设备、认领到已有设备、忽略、阻断。
- 认领后未来上报进入正式 telemetry。

---

## 10. Telemetry 标准化

Gateway normalize 的结果应尽量表达“设备声称的事实”，而不是业务解释。

### 10.1 标准字段

- observed time。
- received time。
- position。
- speed。
- heading。
- altitude。
- satellites。
- accuracy。
- ignition。
- odometer。
- fuel level。
- temperature。
- sensor payload。
- quality。
- protocol。
- observed identity。

### 10.2 Sensor Payload

MDVR 或车载终端通过 IO、RS232、RS485、CAN、扩展字段上报外设数据时，建议进入 `sensor_payload`：

```json
{
  "fuel_sensor": {
    "component_channel": "rs232-1",
    "level": 72.4,
    "unit": "%"
  },
  "door_sensor": {
    "component_channel": "io-2",
    "open": false
  }
}
```

backend 可根据 `device_components` 解释这些 payload，但网关不应强依赖业务组件表。

### 10.3 坐标策略

设备上报原始坐标应作为 raw position 进入 pipeline。国内地图展示所需 GCJ02/BD09 纠偏应在 backend pipeline 或地图服务中处理，不应在协议 codec 中隐式改写原始坐标。

### 10.4 来源信息保留

网关层不关心设备与资产的业务绑定关系，但每条 telemetry 都必须保留清晰的数据来源，供 backend pipeline 后续解析、绑定和融合：

- source device。
- source identity。
- protocol。
- gateway id。
- component/channel hint。
- observed timestamp。
- received timestamp。

backend pipeline 根据 asset-device binding 和 binding role 解释这些来源。示例：

```text
租赁车辆 A
  -> wired GPS: primary_gps
  -> wireless GPS 1: backup_gps
  -> wireless GPS 2: backup_gps

网约车 B
  -> regulatory Dashcam: regulatory_dashcam
  -> company MDVR: mdvr

配送车 C
  -> 4G MDVR: mdvr
       -> door sensor: io component
       -> temperature sensor: rs485 component
       -> load sensor: rs232 component
```

上面的车辆 A/B/C 关系只是 backend pipeline 的解释结果。网关看到的是独立设备、协议身份、通道和上报数据。以下问题不在网关层解决：

- 哪个设备的位置作为资产主位置。
- 多个设备位置冲突时如何判断。
- 传感器数据如何融合到资产状态。
- 设备离线是否意味着资产离线。
- 监管设备和企业自有设备告警如何合并。

这些由后续 Telemetry/Event Pipeline 蓝图定义。

---

## 11. 原始报文与重放

目标数据模型已有 `telemetry_raw_messages` 方向。网关蓝图建议：

### 11.1 保存内容

- tenant id / tenant hint。
- gateway id。
- protocol。
- observed identity。
- remote addr。
- received at。
- message id / sequence no。
- payload hash。
- payload size。
- storage ref。
- decode status。
- decode error。

### 11.2 存储策略

P0:

- 小报文可短期 inline 或只保留摘要。
- 大报文和视频相关报文使用对象存储引用。

P1:

- 对象存储保留 raw payload。
- 数据库保存 metadata 和 hash。
- 支持按 device、identity、time、protocol 查询 raw message。

P2:

- 支持 raw message replay。
- 支持 decode 版本对比。
- 支持 dead-letter queue 和人工重放。

---

## 12. MDVR、JT/T 1078 与视频边界

MDVR 是 OpenFMS 第一阶段重要设备形态。它通常同时具备：

- GPS/北斗定位。
- JT/T 808 信令。
- JT/T 1078 音视频流。
- 多路摄像头。
- ADAS/DMS 事件。
- IO、RS232、RS485、CAN 外设接入。

### 12.1 P0/P1 边界

P0/P1 不要求完整视频播放闭环，但必须保证模型和接入边界正确：

- MDVR 主机登记为 `device`。
- 摄像头、ADAS/DMS、IO、RS232 外设登记为 `device_components`。
- 定位和传感器数据进入 telemetry。
- 设备报警进入 event/alert pipeline。
- 视频通道和事件视频先在设备详情、告警详情中占位。

### 12.2 视频流边界

JT/T 1078 gateway 负责：

- 设备连接和控制信令。
- 通道识别。
- 流会话状态。
- 基础媒体包接入。

独立 media service 负责：

- 流转码。
- HLS/WebRTC/FLV 输出。
- 录像存储。
- 截图。
- 事件视频片段。
- 播放鉴权。

不建议让主 gateway 进程长期承担重媒体处理职责。

---

## 13. 下行命令

网关层需要支持下行命令，但命令生命周期应由 backend 管理。

推荐流程：

```text
Web/API
  -> backend 创建 command
  -> command queue
  -> gateway 找在线 session
  -> codec encode
  -> device ack
  -> backend 更新 command status
```

P1 命令类型：

- 查询位置。
- 查询参数。
- 设置参数。
- 重启设备。
- 告警确认。
- 视频预览开始/停止。

命令应具备：

- command id。
- tenant id。
- device id。
- protocol。
- status。
- timeout。
- retry policy。
- request payload。
- response payload。
- audit context。

---

## 14. Redis / Message Bus 边界

当前 Redis Pub/Sub 可继续作为 P0：

```text
telemetry:{device_id}
alerts:{tenant_id}
device:status
command:{device_id}
```

标准自托管部署默认继续使用 Redis。目标架构可以抽象 message bus，但这层抽象的目的，是避免 gateway codec 绑定具体消息组件，而不是要求所有部署都引入重型消息平台：

```text
ingest.telemetry
ingest.raw_message
ingest.decode_error
device.session
device.command
device.command_ack
media.session
```

要求：

- 消息包含 tenant、protocol、gateway、observed identity。
- 消息具备 event id 或幂等键。
- 失败可进入 dead-letter。
- backend 可水平扩展消费。
- 大规模部署可从 Redis 迁移到 Kafka/NATS/Pulsar，不改变 codec；标准部署不要求这些组件。

---

## 15. 设备会话与在线状态

网关 session manager 负责连接级状态：

- connected。
- authenticated。
- last seen。
- remote addr。
- protocol。
- gateway id。
- heartbeat timeout。

backend device state snapshot 负责业务状态：

- online/offline。
- last telemetry time。
- last position。
- firmware。
- signal。
- battery。
- active command。

两者不能混淆。连接存在不代表设备有有效定位；设备离线也不代表资产失效。

---

## 16. 安全与防护

网关层应具备基础安全能力：

- 每协议端口限流。
- 每 remote addr 连接限制。
- handshake timeout。
- payload size limit。
- decode error threshold。
- blocklist identity 支持。
- TLS 或专线部署选项。
- command 权限由 backend/API 控制。

未知设备阻断应体现在 backend governance 和 gateway 运行时两侧：

- backend 标记 identity blocked。
- gateway 或 ingest 根据 blocklist 拒绝/隔离后续上报。
- blocklist 可通过缓存下发到 gateway。

---

## 17. 可观测性

网关接入层需要具备可运营能力，而不仅是输出日志。生产系统中，网关是设备接入质量、协议质量、未知设备治理和排障效率的核心入口。

### 17.1 指标

- active sessions。
- connections accepted / closed。
- handshake failures。
- decode failures。
- telemetry messages。
- alarm events。
- unknown identity observations。
- publish failures。
- command sends / acks / timeouts。
- message throughput。
- publish latency。
- queue backlog。
- blocked identity hits。
- duplicate identity conflicts。

### 17.2 日志

日志必须包含：

- gateway id。
- protocol。
- remote addr。
- observed identity。
- message id。
- tenant hint。
- error code。

### 17.3 接入运营视图

后续 Web 或运维控制台应支持接入运营视图：

- 网关实例列表。
- 各协议在线连接数。
- 各协议消息吞吐。
- 在线设备数、离线设备数。
- 心跳超时设备。
- 解码失败趋势。
- 未知身份趋势。
- 阻断身份命中。
- Redis/message bus 发布延迟和失败。

### 17.4 协议诊断

后续应支持：

- 按设备查看最近 raw messages。
- 按 identity 查看 unknown observations。
- 按 gateway 查看 decode errors。
- raw replay。
- codec version 对比。
- 按协议查看 decode failure 分布。
- 按 message id 查看异常报文样本。
- 查看 remote addr、gateway id、received at、payload hash。

### 17.5 治理与安全操作

网关运营能力还应支持：

- unknown identity 查看和跳转治理。
- blocklist identity 下发或刷新。
- abnormal remote addr 识别。
- 连接限流策略查看。
- 异常协议流量告警。
- command tracking：发送、ack、超时、失败。
- gateway 版本和 codec 版本查看。

P0 不要求完整 UI，但这些能力应作为后续“接入运营 / 网关监控 / 协议诊断”页面的目标能力。

---

## 18. 版本路线建议

### 18.1 P0 / 当前 runtime

- 保持现有 gateway + Redis + backend ingest。
- 继续支持 JT/T 808、JT/T 1078、Teltonika FMB。
- demo simulator 继续用于开发验证。
- unknown device Web 治理继续由 backend/API 管理。

### 18.2 v1.3 附近

- 不把网关作为 v1.3 主任务。
- 仅在轨迹回放、地图和通知需要时校准 ingestion 字段。
- 明确 canonical event envelope 文档。
- 明确多设备同资产上报时 canonical event 必须保留 source identity、protocol、gateway id、component/channel hint 和时间戳，backend 写入 telemetry 时再补充 source device、asset binding 和 binding role。
- 为 Telemetry/Event Pipeline 蓝图准备输入契约。

### 18.3 v1.4 / v1.5

- 增强 raw message metadata。
- 增强 unknown device observations。
- 完善 device session/state API。
- 为 MDVR 视频通道和事件视频建立接入占位。
- 设计 command lifecycle。
- 建立接入运营和协议诊断的后端能力。
- 为网关可运营页面准备 metrics、logs、diagnostics API。

### 18.4 v2.0 前后

- message bus 抽象。
- 多 gateway 实例和 gateway registry。
- 协议插件化。
- raw replay。
- 多设备同资产状态融合策略进入生产级配置。
- media service 独立化。
- 生产级监控、限流、安全策略。

---

## 19. 与后续蓝图的关系

本网关蓝图定义“数据如何进入平台”。下一份 **Telemetry/Event Pipeline 蓝图** 应定义：

- canonical event 如何落库。
- identity resolution。
- asset binding resolution。
- telemetry_observations 写入。
- asset/device state snapshot 更新。
- event 生成。
- alert rule 触发。
- notification runtime 输入。
- track history 和 playback 数据保障。

---

## 20. 非目标

本文档不做以下事情：

- 不重写具体协议标准。
- 不定义每个协议字段的完整解码规则。
- 不要求 v1.3 重构 gateway。
- 不要求且默认不引入 Kafka/NATS/Pulsar。
- 不要求立即实现完整视频流播放。
- 不替代 Telemetry/Event Pipeline 蓝图。

---

## 21. 结论

OpenFMS 网关接入层应保持清晰边界：

```text
多协议接入
  -> observed identity
  -> canonical ingestion event
  -> backend identity resolution
  -> telemetry / unknown device / event / alert / media pipeline
```

网关负责“接进来、解出来、标准化、发出去”；backend pipeline 负责“识别身份、关联资产、写入事实、生成业务状态”。这个边界能让 OpenFMS 在保持 Docker MVP 简洁的同时，逐步扩展到多厂商、多协议、MDVR、视频、命令和生产级接入治理。
