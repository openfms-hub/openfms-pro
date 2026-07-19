# Product Runtime v1.55 状态

## 版本定位

v1.55 将 v1.54 的资产指令 backend demo dispatch 推进为 Gateway 真实下行闭环。

本版本继续只实现首个 P0 命令：

```text
request_location_once
```

## 已完成

- 新增轻量 command bus 消息契约：
  - `command:dispatch`
  - `command:responses`
- Backend 创建命令后不再直接生成 demo 成功回执，而是：
  - 创建 `asset_command_attempts`
  - 将命令状态置为 `dispatching`
  - 通过 Redis 发布 `command:dispatch`
- Backend 新增 command response worker：
  - 订阅 `command:responses`
  - 写入 `asset_command_responses`
  - 更新 `asset_commands.status`
- Gateway 新增 command dispatcher：
  - 订阅 `command:dispatch`
  - 根据 `protocol` 找到对应 gateway server
  - 将 `request_location_once` 映射为 `protocol.CmdPositionQuery`
  - 调用 `Server.SendCommand` 向在线设备连接写入协议报文
  - 发布 gateway dispatch result 到 `command:responses`
  - 输出 command dispatch / sent / failed 日志
- JT/T 808 simulator 增强：
  - 等待 ack 时可识别服务端下发的 `0x8201`
  - 收到后立即回传 `0x0201` 位置信息
  - 输出收到位置信息查询和回传位置日志
- 资产详情页保留 v1.54 的“资产指令”入口：
  - 点击“立即定位”后短延迟刷新命令历史和资产详情
- `VERSION` 更新为 `v1.55`。

## 关键实现规则

### 设备 UUID 与协议身份分离

平台内 `devices.id` 是数据库 UUID。

Gateway 在线 session 使用的是协议身份，例如 JT/T 808 的 `terminal_id` / `phone`。

因此 `command:dispatch` 中同时包含：

- `device_id`：平台设备 UUID。
- `protocol_device_id`：真实下行使用的协议身份。

Gateway 只使用 `protocol_device_id` 查找在线连接并编码下发。

### Gateway 不做业务权限判断

Backend 负责：

- tenant 校验。
- organization scope 校验。
- 资产与设备绑定校验。
- 设备能力与协议身份校验。
- command / attempt 持久化。

Gateway 负责：

- 协议编码。
- 在线 session 查找。
- TCP 写入。
- 发送结果回传。

## 当前状态语义

v1.55 的状态闭环是：

```text
queued -> dispatching -> succeeded / failed
```

其中 `succeeded` 表示：

> Gateway 已找到在线设备连接，并成功写入下行协议报文。

它还不等同于长期意义上的“终端业务执行完成”。后续版本需要进一步区分：

- gateway sent
- terminal acknowledged
- terminal executed
- telemetry refreshed

## 问题复盘

v1.55 是首次把指令从 API 打通到 Gateway 和模拟设备的版本，因此暴露的问题主要来自链路边界，而不是来自 `request_location_once` 本身。

### 平台设备 ID 不能直接用于协议下行

数据库中的 `devices.id` 是平台 UUID，用于平台建模、关联和审计。Gateway 在线 session 使用的是协议身份，例如 JT/T 808 的终端手机号。

本版本明确修正为：Backend 创建 dispatch 消息时必须携带 `protocol_device_id`，Gateway 使用 `protocol_device_id` 查找在线连接。

### Backend 不能继续生成 demo 成功回执

v1.54 的 backend demo dispatch 只适合验证 command model。进入真实下行后，Backend 必须把命令发布给 Gateway，并等待 Gateway 通过 `command:responses` 回传发送结果。

因此本版本取消“后端直接成功”，改为 Redis `command:dispatch` / `command:responses` 的轻量闭环。

### 在线状态与真实 TCP 连接存在时间差

`device_state_snapshots.online_status = online` 只能表示最近状态在线，不保证 Gateway 当前一定持有可写 TCP 连接。模拟器本身也会断开和重连，命令可能刚好打在离线窗口。

本版本处理方式：

- Backend 可用命令查询先过滤在线设备。
- Gateway 下发遇到短暂 `device not connected` 时等待一小段时间再失败。
- Web 提交命令后做延迟刷新，避免用户只看到中间状态。

### Simulator 必须像真实设备一样处理下行

真实设备收到 JT/T 808 `0x8201` 位置信息查询后，应回传 `0x0201` 位置信息应答。原模拟器只做上报，不处理下行，因此无法验证真实闭环。

本版本增强模拟器：等待上行 ack 时可识别服务端下发的 `0x8201`，并用当前路线点回传 `0x0201`。

### 后续指令处理规则

后续新增任何指令，都应遵循同一流程：

1. 先定义平台标准命令和参数 schema。
2. 再定义设备能力、协议、绑定角色和在线条件。
3. Backend 负责 tenant、organization scope、资产绑定、设备能力和参数校验。
4. Gateway 只负责协议编码、session 查找、TCP 写入和回执事件。
5. Simulator 或真实设备必须补齐对应协议响应，用于端到端验收。
6. 明确状态含义，不能把“gateway 已写入”误当作所有场景下的“设备最终执行成功”。

## 明确不做

- 不做可靠队列 / outbox。
- 不做 retry / cancel / timeout 后台治理。
- 不做命令中心完整页面。
- 不做 JT/T 1078 直播命令。
- 不做参数设置命令。
- 不做围栏下发。
- 不做高风险命令审批。

## 手工验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.55`。
2. 启动 JT/T 808 simulator，并保持设备在线。
3. 进入资产详情页，例如 `沪A1002`。
4. 点击“立即定位”。
5. 资产命令历史出现 `request_location_once`，状态最终为 `succeeded`。
6. Gateway 容器日志出现 command dispatch / dispatched 相关日志。
7. Simulator 日志出现收到 `0x8201` 并回传 `0x0201` 的日志。
8. `Audit Logs` 中仍能看到 `command.create / asset_command`。

## 验证结果

- `go test ./internal/... ./cmd/...`：通过。
- `web npm run build`：通过。
- Docker demo smoke：对 `沪A1002` 创建 `request_location_once`，最终状态为 `succeeded`；Gateway 日志确认 dispatch/dispatched，Simulator 日志确认收到 `0x8201` 并回传 `0x0201`。

## 后续建议

- v1.56：实现 `set_position_report_interval` 参数设置命令。
- v1.57：补命令中心、超时、失败原因和重试治理。
- v1.58：进入 JT/T 1078 直播命令 MVP。
