# Product Runtime v1.56 状态

## 版本定位

v1.56 在 v1.55 的真实 Gateway 下行链路基础上，新增第一个带参数的低风险资产指令：

```text
set_position_report_interval
```

该版本用于验证 OpenFMS 指令框架能处理参数校验、协议参数映射、模拟设备应用参数和端到端验收。

## 已完成

- Backend 新增平台标准命令：
  - `set_position_report_interval`
- Backend 参数校验：
  - `interval_seconds` 必填。
  - 必须为整数。
  - 有效范围为 `5` 到 `3600` 秒。
- 资产可用命令中，支持 JT/T 808 且在线的绑定设备会返回：
  - `request_location_once`
  - `set_position_report_interval`
- 命令创建时按 `command_type` 和 `device_id` 选择执行设备，避免多命令场景下误选。
- `asset_commands.params`、attempt request payload 和 audit payload 会记录 `interval_seconds`。
- Gateway 新增命令映射：
  - `set_position_report_interval` -> `protocol.CmdSetParams`
- JT/T 808 codec 新增 `0x8103` 终端参数设置编码：
  - P0 使用参数 ID `0x0029` 表示位置上报间隔秒数。
- Simulator 新增 `0x8103` 处理：
  - 识别位置上报间隔参数。
  - 返回 `0x0001` 终端通用应答。
  - 将后续路线点上报间隔调整为新值。
- Web 资产详情页“资产指令”区域新增：
  - 上报间隔选择。
  - 设置间隔按钮。
  - 命令历史参数摘要。
- `VERSION` 更新为 `v1.56`。

## 当前状态语义

v1.56 继续沿用 MVP 状态语义：

```text
queued -> dispatching -> succeeded / failed
```

其中 `succeeded` 仍表示：

> Gateway 已找到在线设备连接，并成功写入下行协议报文。

Simulator 会返回终端通用应答，并应用新的上报间隔；但平台命令最终状态暂不强依赖 telemetry 频率变化完成。

## 明确不做

- 不做完整设备参数配置中心。
- 不做批量参数下发。
- 不做离线可靠队列。
- 不做自动重试和超时治理。
- 不做租户级上报频率策略。
- 不做 JT/T 1078 视频命令。
- 不做电子围栏下发。

## 手工验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.56`。
2. 登录 `admin / admin123`。
3. 进入 `沪A1002` 资产详情页。
4. “资产指令”区域能看到：
   - `立即定位`
   - `设置间隔`
5. 选择上报间隔，例如 `10s`，点击“设置间隔”。
6. 命令历史新增 `set_position_report_interval`，参数显示为 `10s`。
7. 命令最终状态为 `succeeded`，或能看到明确失败原因。
8. Gateway 日志出现 command dispatch / dispatched，`command_type=set_position_report_interval`。
9. Simulator 日志出现收到 `0x8103`，并显示旧间隔和新间隔。
10. 后续地图或资产详情中的最后上报时间可按新间隔继续刷新。
11. `Audit Logs` 中可看到 `command.create / asset_command`，并记录参数。

## 验证结果

- `go test ./internal/... ./cmd/...`：通过。
- `web npm run build`：通过。
- Docker demo smoke：对 `沪A1002` 创建 `set_position_report_interval`，参数 `interval_seconds = 10`，最终状态为 `succeeded`。
- Gateway 日志确认收到并下发 `set_position_report_interval`。
- Simulator 日志确认收到 JT/T 808 `0x8103`，并将上报间隔从 `5s` 调整为 `10s`，后续路线点按新间隔继续上报。
- Docker PostgreSQL 约束确认：`asset_commands_type_check` 已允许 `request_location_once` 和 `set_position_report_interval`。
- 本版本同时修复 Gateway 同一 TCP 连接上 ACK 写入与命令写入并发竞争、write deadline 泄漏的问题，避免后续下行命令影响正常上行 ACK。

## 后续建议

- v1.57：命令中心 MVP，集中查看命令状态、失败原因、参数和回执。
- v1.58：命令失败、超时、重试和取消治理。
- v1.59：进入 JT/T 1078 `start_live_video` 直播命令 MVP。
