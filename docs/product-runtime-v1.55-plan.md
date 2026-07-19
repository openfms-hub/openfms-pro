# Product Runtime v1.55 Gateway 指令下行闭环计划

## 1. 定位

v1.55 是资产指令下发框架的第二个实施版本，目标是把 v1.54 的 backend demo dispatch 推进到真实 Gateway 下行链路。

本版本仍只围绕首个 P0 命令：

```text
request_location_once
```

重点是让用户在资产详情页点击“立即定位”后，命令不再只由 backend 生成 demo 回执，而是进入：

```text
Web
  -> API
  -> asset_commands
  -> Redis command dispatch
  -> Gateway
  -> JT/T 808 0x8201 位置信息查询
  -> Simulator / Device
  -> JT/T 808 0x0201 位置信息应答
  -> Gateway telemetry ingest
  -> Web 资产状态刷新
```

## 2. 本版本要做

### 2.1 Backend

- 保留 v1.54 的 command model 和 API。
- 创建命令后发布 `command:dispatch` 消息到 Redis。
- dispatch 消息必须包含：
  - `tenant_id`
  - `command_id`
  - `attempt_id`
  - `asset_id`
  - `device_id`
  - `protocol`
  - `protocol_device_id`
  - `command_type`
  - `protocol_command`
  - `correlation_id`
  - `params`
- 后端订阅 `command:responses`。
- 收到 gateway dispatch result 后更新：
  - `asset_commands.status`
  - `asset_command_responses`

### 2.2 Gateway

- 启动时订阅 `command:dispatch`。
- 根据 `protocol` 找到对应 gateway server。
- 将平台命令映射为 `protocol.Command`：
  - `request_location_once` -> `protocol.CmdPositionQuery`
- 调用 `Server.SendCommand`，真正向在线设备连接写入协议报文。
- 输出明确日志：
  - 收到 command dispatch。
  - 开始发送 JT/T 808 0x8201。
  - 发送成功或失败。
- 发布 `command:responses` 给 backend。

### 2.3 Simulator

- JT/T 808 simulator 在保持连接时能识别服务端下发的 `0x8201`。
- 收到 `0x8201` 后，立即回传一条 `0x0201` 位置信息应答。
- 日志输出：
  - 收到位置信息查询。
  - 已回传当前位置。

### 2.4 Web

- v1.55 不新增复杂 UI。
- 资产详情页继续使用 v1.54 的“资产指令”区块。
- 命令提交后仍刷新命令历史和资产详情。

## 3. 本版本不做

- 不做命令中心完整页面。
- 不做重试、取消、超时后台治理。
- 不做批量命令。
- 不做高风险命令审批。
- 不做完整终端执行结果语义。
- 不支持 JT/T 1078 直播命令。
- 不支持参数设置、围栏下发、历史视频调阅。

## 4. 关键约束

### 4.1 设备 UUID 与协议身份必须区分

数据库中的 `devices.id` 是平台设备 UUID。

Gateway 在线会话识别的是协议身份，例如 JT/T 808 的手机号/终端号。

因此 backend 发布 dispatch 时必须解析 `device_identities`，使用 `protocol_device_id` 作为 gateway 下行目标。

### 4.2 Gateway 不判断资产权限

资产权限、组织 scope、设备能力、绑定关系由 backend 校验。

Gateway 只负责：

- 接收已授权的 dispatch。
- 根据协议编码。
- 根据在线 session 发送。
- 返回发送结果。

### 4.3 架构保持轻量

v1.55 使用现有 Redis Pub/Sub，不引入 Kafka、NATS 或独立 command service。

Redis Pub/Sub 在当前 Docker MVP 中足够验证 command dispatch 链路。后续如需要持久队列、重试和可靠投递，再升级为数据库 outbox 或专用队列。

## 5. 验收点

1. Docker rebuild 后 Web 版本显示 `v1.55`。
2. 启动 JT/T 808 simulator，并保持设备在线。
3. 在资产详情页点击“立即定位”。
4. Gateway 日志能看到 command dispatch / send command 相关日志。
5. Simulator 日志能看到收到 `0x8201` 位置信息查询并回传位置。
6. 资产命令历史出现 `request_location_once` 记录。
7. `Audit Logs` 中存在 `command.create / asset_command`。
8. 资产最后上报时间可被 simulator 回传位置刷新。

## 6. 风险与后续

- 当前 Redis Pub/Sub 不是可靠队列，gateway 重启窗口内可能丢失 dispatch。v1.55 接受该限制。
- 当前 command 状态以 gateway 下发成功为主，不代表所有终端都具备严格执行回执。后续要区分：
  - gateway sent
  - terminal acknowledged
  - terminal executed
  - telemetry refreshed
- v1.56 之后可继续实现参数设置类命令，例如 `set_position_report_interval`。
