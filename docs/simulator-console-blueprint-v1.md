# OpenFMS Simulator Console 蓝图 v1

**版本:** 1.0  
**日期:** 2026-07-22  
**状态:** 开发与联调工具蓝图，供模拟器、网关、Demo 验收和真实设备联调规划使用  

---

## 1. 目的

本文档定义 OpenFMS Simulator Console 的产品定位、交互结构、系统边界和阶段实施范围。

Simulator Console 是一个轻量 Web 控制台，用于模拟 GPS 终端、Dashcam、MDVR、未知设备等车载 IoT 设备，通过真实协议连接 OpenFMS Gateway，并让开发者、实施人员和演示人员直观控制模拟设备行为。

它解决的问题是：

- 不依赖命令行即可启动和停止模拟设备。
- 不手写 YAML 即可配置 gateway 地址、协议、设备数量和上报场景。
- 可以直观看到设备发往网关的数据、网关返回的 ACK 和平台下发命令。
- 可以稳定复现地图、轨迹、告警、命令、视频占位、未知设备治理等验收场景。
- 为真实设备联调前提供可重复、可观察、可对比的协议链路基线。

---

## 2. 产品定位

Simulator Console 的定位是：

> 面向开发、联调、演示和交付验收的模拟终端控制台。

它不是车队运营用户的业务功能，不应进入普通业务导航，也不应承担资产、设备、告警、报表等业务管理职责。

推荐部署形态：

- 作为独立服务随 Docker demo 启动。
- 默认用于本机或内网环境。
- 可从 OpenFMS Web 的“开发与交付验收入口”跳转。
- 不默认暴露到公网。
- 不直接写 OpenFMS 数据库、Redis 业务通道或业务 API。

---

## 3. 核心原则

### 3.1 只通过协议进入 Gateway

Simulator Console 只能控制模拟设备行为。模拟设备必须像真实设备一样，通过 JT/T 808、JT/T 1078、Teltonika FMB 等 wire protocol 连接 Gateway。

禁止行为：

- 直接写 `telemetry_observations`。
- 直接写 `alerts`。
- 直接写 `asset_state_snapshots`。
- 直接调用 OpenFMS 业务 API 伪造 telemetry、alert 或 media 数据。
- 绕过 Gateway 直接发布正式业务事件。

允许行为：

- 控制模拟设备连接、断开、上报、报警、响应命令。
- 展示模拟器自身日志和协议收发记录。
- 读取模拟器进程内状态。
- 可选读取 OpenFMS 只读 API 用于验收辅助，但不能作为数据注入路径。

### 3.2 控制台与业务 Web 解耦

P0 阶段不把模拟器控制逻辑塞进 OpenFMS 主 Web。主 Web 可以提供入口，但模拟器控制台应作为独立工具维护。

原因：

- 模拟器是开发与交付工具，不是业务用户功能。
- 模拟器会涉及协议细节、调试日志、异常注入，不应污染业务 UI。
- 独立工具便于专项 worktree 开发，降低对主线 Web 的影响。

### 3.3 场景可重复

默认场景应尽量确定性，便于测试和验收：

- 固定设备身份。
- 固定路线。
- 固定报警触发点。
- 固定视频通道响应。
- 固定未知设备样例。

随机化能力可以存在，但必须显式开启，不能影响默认 demo 和 CI smoke。

### 3.4 先支持联调闭环，再追求复杂仿真

P0 目标不是做复杂仿真平台，而是把 OpenFMS 的核心业务链路稳定打通：

- 设备连接。
- 位置上报。
- 报警上报。
- 平台命令下发与设备响应。
- 视频控制信令占位。
- Unknown Device 识别。
- 接入诊断可观测。

复杂场景如大规模压力测试、真实地图路径规划、驾驶行为模型、视频流转码，可放到后续阶段。

### 3.5 控制面、业务面与依赖边界

Simulator Console 的 HTTP API 是模拟器自身的控制面，不是 OpenFMS 主业务 API 的扩展。两者必须保持以下硬边界：

- OpenFMS Backend 继续监听 `8080`，其 `/api/*` 承担正式业务能力。
- Simulator Console 默认监听 `8090`，Docker demo 默认发布到 `0.0.0.0:8090`，支持本机和局域网访问；其 `/api/*` 只管理进程内模拟设备、场景和事件。
- Simulator Console 路由不得注册到 Backend router、主 API gateway 或主 Web 业务导航。
- `cmd/simulator-console` 与 `internal/simulator` 不得引用 OpenFMS `internal/api`、业务 `internal/service`、repository、数据库驱动或 Redis client。
- 允许复用无业务状态的协议模型与 codec，例如 JT/T 808 编解码；复用代码不等于跨服务调用。
- Simulator Control API 的写操作只能改变模拟器进程内状态，并通过 wire protocol 驱动设备行为。
- 自动化验收脚本可以只读查询 Backend 或数据库来断言最终结果，但该能力不得编译进 Simulator Console 运行时。
- 后续新增 Simulator API 时仍应保留独立进程、独立端口和独立路由所有权；如需主 Web 入口，只提供外部跳转。

因此，即使两个独立服务都使用 `/api/*` 路径，也不会发生路由冲突：服务归属由监听地址和端口隔离。部署层不得把 `8090` 的控制路由误挂到 `8080` 的业务 API 下。

---

## 4. 推荐界面布局

采用“顶部参数区 + 左侧设备列表 + 右侧设备详情”的三段式布局。

```text
┌────────────────────────────────────────────────────────────────────┐
│ 顶部参数区                                                           │
│ Gateway Host / Port / 协议 / 设备数量 / 身份规则 / 场景 / 启停        │
├────────────────────────────┬───────────────────────────────────────┤
│ 左侧：模拟设备列表           │ 右侧：选中设备详情与协议收发             │
│                            │                                       │
│ - 设备名称                  │ ┌───────────────────────────────────┐ │
│ - 协议                      │ │ 上半区：网关 -> 设备                 │ │
│ - 终端身份                  │ │ ACK / 下行命令 / 参数设置 / 直播请求  │ │
│ - 连接状态                  │ ├───────────────────────────────────┤ │
│ - 上报状态                  │ │ 下半区：设备 -> 网关                 │ │
│ - 最近上报时间              │ │ 注册 / 鉴权 / 心跳 / 定位 / 报警 / 响应 │ │
│ - 最近命令结果              │ └───────────────────────────────────┘ │
└────────────────────────────┴───────────────────────────────────────┘
```

### 4.1 顶部参数区

顶部参数区用于配置当前模拟批次：

- Gateway Host：例如 `gateway`、`localhost`、局域网 IP。
- Gateway Port：按协议自动填充，可手动覆盖。
- 协议选择：`JT/T 808`、`JT/T 1078`，后续扩展 `Teltonika FMB`。
- 设备数量：生成 N 个模拟设备。
- 身份规则：手机号段、terminal id 前缀、IMEI 前缀。
- 上报间隔：5s、10s、30s、60s 或自定义。
- 场景模板：城市配送、机场车队、静止设备、异常移动、未知设备、MDVR 视频占位。
- 批量操作：生成设备、连接、断开、开始上报、停止上报、清空日志。

顶部参数是“批量默认值”。单个设备仍可在详情区覆盖部分参数。

### 4.2 左侧模拟设备列表

左侧展示当前模拟设备池：

- 设备名称。
- 协议。
- protocol identity，例如 terminal id、phone、IMEI。
- 连接状态：未连接、连接中、在线、断开、异常。
- 上报状态：未开始、上报中、暂停。
- 最近上报时间。
- 最近 ACK 状态。
- 最近命令状态。
- 当前报警状态。

列表应支持：

- 按协议筛选。
- 按状态筛选。
- 按身份搜索。
- 批量选择。
- 单设备点击后在右侧展示详情。

### 4.3 右侧设备详情区

右侧展示选中模拟设备的状态和操作。

建议分为三块：

- 设备状态摘要。
- 网关到设备的数据。
- 设备到网关的数据。

设备状态摘要展示：

- 当前连接目标。
- 当前上报间隔。
- 当前路线点位。
- 当前速度。
- ACC 状态。
- 报警状态。
- 最近命令。
- 最近错误。

网关到设备区域展示：

- ACK。
- 平台下发命令。
- 设置上报间隔。
- 单次点名定位。
- 发起直播。
- 视频控制。
- 命令处理结果。

设备到网关区域展示：

- 注册。
- 鉴权。
- 心跳。
- 位置上报。
- 报警上报。
- 车辆状态。
- 扩展字段。
- 1078 控制响应。
- RTP transport boundary。

每条收发记录至少包含：

- 时间。
- 方向。
- 协议。
- message id。
- 摘要。
- 处理结果。
- 耗时。
- 错误信息。

P0 不展示完整原始二进制 payload；如需展示，只能展示脱敏后的十六进制摘要，并默认折叠。

---

## 5. 设备操作能力

### 5.1 基础连接操作

- 连接 Gateway。
- 断开连接。
- 重连。
- 模拟网络中断。
- 模拟心跳超时。
- 暂停/恢复周期上报。

### 5.2 位置与车辆状态

- 单次位置上报。
- 周期位置上报。
- 调整速度。
- 调整方向角。
- 切换路线。
- 静止/行驶状态切换。
- ACC On/Off。
- 开门/关门。

### 5.3 报警模拟

P0 建议支持 JT/T 808 常见报警：

- 紧急报警 / SOS。
- 超速报警。
- 疲劳驾驶。
- 定位模块故障。
- 天线异常。
- 终端主电源欠压。
- 进出区域或路线。
- 路段行驶时间不足或过长。

报警模拟应能验证：

- Gateway 能解析报警位。
- Backend 能形成事件或告警。
- Web 告警列表、详情、地图 marker 状态能看到变化。

### 5.4 命令响应模拟

模拟设备应能接收并响应平台命令：

- `request_location_once`：立即定位。
- `set_position_report_interval`：设置上报间隔。
- `start_live_video`：发起直播占位。
- 后续扩展：下发围栏、查询参数、查询终端属性、录像检索、历史视频调阅。

命令响应应展示：

- 是否收到下行。
- 是否解析成功。
- 是否支持该命令。
- 参数是否合法。
- 响应状态。
- 响应耗时。

### 5.5 视频与多媒体占位

P0 不做真实播放器、转码和媒体存储，只做联调边界：

- 模拟 JT/T 1078 实时音视频请求响应。
- 模拟通道可用/不可用。
- 模拟控制成功/失败。
- 模拟短 RTP transport boundary。
- 展示 CH1、CH2 等通道状态。

真实媒体服务器、HLS/FLV/WebRTC 播放、历史视频文件存储，应进入后续视频专项任务。

---

## 6. 系统架构建议

推荐方案：

```text
Browser
  -> Simulator Console Web
  -> Simulator Control API
  -> Simulator Runtime / Device Engine
  -> Wire Protocol Connection
  -> OpenFMS Gateway
  -> Backend Ingestion
  -> Storage / API / OpenFMS Web
```

组件职责：

- Simulator Console Web：提供可视化控制界面。
- Simulator Control API：管理模拟设备、场景、日志和运行状态。
- Simulator Runtime：执行设备连接、协议收发、定时上报和命令响应。
- OpenFMS Gateway：真实协议接入边界。
- OpenFMS Backend：正式 ingestion、identity resolution、telemetry、alert、command 状态处理。

推荐通信方式：

- Console Web 调用 Simulator Control API。
- Console Web 通过 SSE 或 WebSocket 接收模拟器日志。
- Simulator Runtime 通过 TCP/UDP 等真实协议连接 Gateway。
- Simulator 不直接调用 OpenFMS 业务写接口。

---

## 7. Simulator Control API 草案

P0 可提供最小 API：

| Method | Path | 用途 |
|---|---|---|
| `GET` | `/health` | 健康检查 |
| `GET` | `/api/scenarios` | 查询场景模板 |
| `POST` | `/api/devices/generate` | 按参数生成模拟设备 |
| `GET` | `/api/devices` | 查询模拟设备列表 |
| `GET` | `/api/devices/{id}` | 查询单个模拟设备详情 |
| `POST` | `/api/devices/{id}/connect` | 连接设备 |
| `POST` | `/api/devices/{id}/disconnect` | 断开设备 |
| `POST` | `/api/devices/{id}/start-reporting` | 开始周期上报 |
| `POST` | `/api/devices/{id}/stop-reporting` | 停止周期上报 |
| `POST` | `/api/devices/{id}/send-location` | 单次位置上报 |
| `POST` | `/api/devices/{id}/trigger-alert` | 触发报警 |
| `POST` | `/api/devices/{id}/settings` | 修改单设备场景、上报间隔、点火状态和注册资料 |
| `POST` | `/api/devices/{id}/route-csv` | 上传并应用单设备 CSV 路线 |
| `GET` | `/api/devices/{id}/events` | 查询设备收发日志 |
| `DELETE` | `/api/events` | 清空模拟器事件 |
| `GET` | `/api/events/stream` | 订阅模拟器事件流 |

API 返回的是模拟器自身状态，不代表 OpenFMS 业务数据最终已入库。业务结果仍应通过 OpenFMS Web/API 验收。

---

## 8. 数据模型草案

Simulator 内部可维护轻量运行态模型，不必进入 OpenFMS 主数据库。

```text
SimulatorScenario
  - id
  - name
  - protocol
  - default_gateway
  - default_interval
  - route_template
  - alert_template

SimulatorDevice
  - id
  - name
  - protocol
  - identity
  - gateway_host
  - gateway_port
  - connection_status
  - reporting_status
  - current_route_index
  - current_state
  - last_sent_at
  - last_received_at
  - last_error

SimulatorEvent
  - id
  - device_id
  - occurred_at
  - direction
  - protocol
  - message_id
  - summary
  - result
  - latency_ms
  - error
```

持久化策略：

- P0 可使用进程内状态，不持久化。
- P1 可支持导入/导出场景 JSON/YAML。
- P2 再考虑保存用户自定义场景。

---

## 9. 与 OpenFMS 主平台的关系

Simulator Console 与 OpenFMS 主平台关系如下：

- OpenFMS Web 是业务体验入口。
- Demo 验收是开发与交付验收入口。
- Simulator Console 是模拟设备控制入口。
- Gateway 是唯一正式接入入口。

推荐联动方式：

```text
Simulator Console 启动模拟设备
  -> Gateway 收到协议数据
  -> Backend 写 telemetry / alert / command result
  -> OpenFMS Web 地图、轨迹、告警、命令中心展示结果
  -> Demo 验收页面汇总关键验收项
```

主平台可以提供跳转链接，例如：

- Demo 验收页面：打开 Simulator Console。
- 接入诊断页面：提示可用模拟器复现链路。
- 命令中心：提示可用模拟器验证下行命令响应。

但主平台不应直接持有模拟器设备运行态。

---

## 10. 安全与部署边界

Simulator Console 默认属于开发工具，应遵循：

- 默认用于本机或可信局域网，不应直接暴露到公网。
- 不默认公开到公网。
- 生产部署默认关闭。
- 不存储真实设备密码、鉴权令牌或厂商密钥。
- 不展示完整敏感 payload。
- 不允许通过控制台执行任意 shell 命令。
- 不允许控制非模拟器管理的真实设备。

如果未来需要在交付环境开放，应增加：

- 登录认证。
- 操作审计。
- IP allowlist。
- 场景权限。
- 操作速率限制。

---

## 11. 阶段实施范围

### P0：轻量控制台 MVP

目标：替代基本命令行操作，让开发者能用 Web 控制模拟器。

包含：

- 独立 Simulator Console Web。
- Gateway host / port / protocol 配置。
- 模拟设备数量和身份规则。
- 生成设备列表。
- 选中设备详情中修改场景、上报间隔、点火状态和 JT/T 808-2019 注册资料。
- 从 CSV 加载外部 GPS 路线并应用到单台设备。
- 单设备连接、断开、开始/停止周期上报。
- 单次位置上报。
- 几类 JT/T 808 报警触发。
- 立即定位和设置上报间隔命令响应可见。
- 简单日志流：设备发出、网关返回、错误。

不包含：

- 真实媒体播放。
- 压力测试。
- 用户自定义复杂路线编辑器。
- 生产级权限体系。

### P1：Demo 验收联动

目标：让模拟器成为 OpenFMS Demo 验收链路的一部分。

包含：

- 一键启动标准 demo 场景。
- 与 Demo 验收页面建立跳转或状态提示。
- 预置 JT/T 808 已知设备、未知设备、MDVR 控制信令场景。
- 展示命令收发链路。
- 展示 ingestion diagnostics 对应身份。
- 支持场景导入/导出。

### P2：真实联调增强

目标：支撑真实设备协议兼容、厂商差异验证和复杂场景复现。

包含：

- 协议版本选择。
- 厂商兼容 profile。
- 可配置消息序列。
- 断网、弱网、乱序、重复包模拟。
- 大批量设备压力模式。
- 路线编辑与回放。
- 1078 更完整媒体联调边界。

---

## 12. 验收标准

P0 验收应满足：

- 用户可在 Web UI 中配置 gateway host、port、协议和设备数量。
- 用户可生成模拟设备并看到设备列表。
- 用户可选择一个设备并查看收发日志。
- 用户可启动 JT/T 808 设备连接并周期上报位置。
- OpenFMS Web 地图或轨迹可以看到模拟位置结果。
- 用户可触发至少三类报警，并在 OpenFMS 告警模块看到结果。
- 用户可从 OpenFMS 下发立即定位或设置上报间隔，Simulator Console 能展示收到命令和响应结果。
- Unknown Device 场景能通过协议进入 Gateway，并在 OpenFMS Unknown Devices 中可见。
- 所有模拟数据均通过 Gateway 协议进入，不直接写业务库。

---

## 13. 后续版本建议

Simulator Console 适合作为 `02-网关及模拟器` 专项 worktree 开发，由主线负责：

- 定义版本计划。
- 审核协议边界。
- 审核验收标准。
- 验证是否真正通过 Gateway 进入 OpenFMS。
- 合并专项成果。

建议后续版本可按如下顺序：

- v1.80：Simulator Console P0 计划与基础架构。
- v1.81：JT/T 808 设备列表、连接、位置上报可视化。
- v1.82：报警触发与 OpenFMS 告警闭环。
- v1.83：命令接收与响应可视化。
- v1.84：JT/T 1078 / MDVR 控制信令可视化。
- v1.85：Demo 验收入口联动。
