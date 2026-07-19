# Product Runtime v1.56 参数设置指令闭环计划

## 1. 版本定位

v1.56 继续完善资产指令下发框架，目标是在 v1.55 `request_location_once` 真实 Gateway 下行闭环基础上，新增第一个“带参数”的低风险设备配置命令：

```text
set_position_report_interval
```

该命令用于设置资产绑定设备的位置上报间隔，例如 5 秒、10 秒、30 秒、60 秒。

本版本的重点不是建立完整设备配置中心，而是验证：

```text
Web 参数表单
  -> API 参数校验
  -> asset_commands.params
  -> Redis command dispatch
  -> Gateway 协议映射
  -> JT/T 808 终端参数设置
  -> Simulator 接收并应用参数
  -> 后续 telemetry 上报频率变化
  -> Command 状态与审计记录
```

## 2. 为什么 v1.56 选择这个命令

`request_location_once` 只能验证“无参数点名指令”。后续 OpenFMS 要支持参数设置、围栏下发、直播控制、视频调阅等能力，必须先证明 command framework 能稳定处理参数。

`set_position_report_interval` 适合作为第二个 P0 命令：

- 业务价值明确：车队运营中经常需要调整位置上报频率。
- 风险相对可控：不会直接影响车辆安全控制。
- 协议映射清晰：可映射到 JT/T 808 终端参数设置。
- 验收直观：模拟器上报间隔变化后，Web 最后上报时间和轨迹点变化可以被观察。
- 可复用后续模式：参数 schema、表单、校验、下发、回执、审计都能沉淀为其它配置命令的样板。

## 3. 本版本要做

### 3.1 Backend

- 在 command registry / repository 中新增平台标准命令：
  - `set_position_report_interval`
- 命令参数：
  - `interval_seconds`
- 参数校验：
  - 必填。
  - 整数。
  - 建议范围：`5` 到 `3600` 秒。
  - demo 推荐选项：`5`、`10`、`30`、`60`、`300`。
- 资产可用命令查询中，针对支持 JT/T 808 且在线的设备返回该命令。
- 创建命令时将参数写入 `asset_commands.params` 和 attempt request payload。
- 沿用 v1.55 的 Redis `command:dispatch` / `command:responses`。
- 审计日志继续记录：
  - `action = command.create`
  - `resource_type = asset_command`
  - 参数摘要中包含 `interval_seconds`。

### 3.2 Gateway

- 在 command dispatcher 中新增命令映射：
  - `set_position_report_interval` -> JT/T 808 参数设置类协议命令。
- 参数转换规则：
  - 从 dispatch `params.interval_seconds` 读取上报间隔。
  - 转换为 JT/T 808 终端参数设置 payload。
- Gateway 继续只负责协议编码、在线 session 查找、TCP 写入和 response event。
- Gateway 不负责判断该间隔是否符合租户策略或业务策略。

### 3.3 JT/T 808 Codec

- 补充最小必要的终端参数设置编码能力。
- 编码逻辑应可扩展，后续可继续添加：
  - 心跳间隔。
  - TCP 重传次数。
  - APN / 服务器地址等配置。
- P0 阶段只实现位置上报间隔相关参数，不做完整 JT/T 808 参数管理。

### 3.4 Simulator

- JT/T 808 simulator 需要识别服务端下发的参数设置命令。
- 收到 `set_position_report_interval` 对应协议报文后：
  - 输出日志，明确显示旧上报间隔和新上报间隔。
  - 返回协议应答。
  - 在当前连接或后续循环中应用新的上报间隔。
- 验收时应能观察到 A1002 上报频率被改变。

### 3.5 Web

- 资产详情页“资产指令”区域新增 `set_position_report_interval`。
- UI 采用轻量表单，不做复杂 Builder：
  - 下拉或分段选项：`5s`、`10s`、`30s`、`60s`、`5min`。
  - 可保留一个自定义秒数输入，但 P0 可以先不做。
- 提交后刷新命令历史。
- 命令历史中能看到参数摘要，例如：

```text
set_position_report_interval: 10s
```

## 4. 本版本不做

- 不做完整设备参数配置中心。
- 不做参数模板管理。
- 不做批量下发。
- 不做离线命令持久排队。
- 不做自动重试策略。
- 不做租户级上报频率策略。
- 不做危险指令审批。
- 不做 JT/T 1078 直播、录像检索、视频调阅。
- 不做电子围栏下发。

## 5. 状态语义

v1.56 继续沿用 v1.55 的 MVP 状态语义：

```text
queued -> dispatching -> succeeded / failed
```

其中 `succeeded` 仍表示：

> Gateway 已找到在线设备连接，并成功写入下行协议报文。

如果 simulator 返回通用应答，可在 `asset_command_responses` 中记录协议应答；但本版本暂不把“设备已应用参数并持续按新频率上报”作为 command 最终状态的强依赖。

原因是后续真实设备场景中，参数下发成功、设备应答成功、设备实际生效、telemetry 频率变化，可能是四个不同阶段。

## 6. 验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.56`。
2. 登录 `admin / admin123`。
3. 进入 `沪A1002` 资产详情页。
4. “资产指令”区域同时能看到：
   - `request_location_once`
   - `set_position_report_interval`
5. 选择 `set_position_report_interval`，设置为例如 `10s`。
6. 命令历史新增一条记录，参数显示为 `10s`。
7. 命令最终状态为 `succeeded` 或明确失败原因。
8. Gateway 日志能看到参数设置命令 dispatch / dispatched。
9. Simulator 日志能看到收到参数设置命令，并显示上报间隔变化。
10. 后续 telemetry / 地图最后上报时间能观察到按新间隔变化。
11. `Audit Logs` 中能看到 `command.create / asset_command`，并能追踪到该命令。

## 7. 关键风险

### 7.1 JT/T 808 参数 ID 与设备实现差异

不同设备厂家对位置上报间隔参数的实现可能存在差异。v1.56 只按标准协议做 MVP 映射，真实厂商差异后续通过 protocol adapter 或 model capabilities 扩展。

### 7.2 参数生效不等于命令发送成功

设备可能接收命令但不实际应用，也可能应用后没有立刻体现到 telemetry。v1.56 不把这些复杂语义一次性做完，但文档和状态展示必须避免误导。

### 7.3 频率过高可能影响演示稳定性

如果设置过低，例如 1 秒，可能造成 Docker demo 日志和轨迹点快速增长。P0 建议限制最小值为 5 秒。

## 8. 实施顺序

1. Backend 增加命令定义、参数校验、available command 返回。
2. Gateway 增加 `set_position_report_interval` 映射。
3. JT/T 808 codec 增加参数设置编码。
4. Simulator 增加参数设置识别、应答和上报间隔应用。
5. Web 资产详情页增加轻量参数表单。
6. 补充针对性测试。
7. Docker rebuild 并做端到端 smoke。
8. 输出 v1.56 status 文档。

## 9. 后续版本建议

- v1.57：命令中心 MVP，集中查看命令状态、失败原因、筛选和详情。
- v1.58：命令超时、失败原因规范和手动重试。
- v1.59：JT/T 1078 `start_live_video` 直播指令 MVP。
- v1.60：电子围栏下发设计与最小闭环。
