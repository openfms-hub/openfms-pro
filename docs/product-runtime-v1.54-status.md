# Product Runtime v1.54 状态

## 版本定位

v1.54 完成资产指令下发框架 MVP 的第一步，实现首个低风险平台标准命令：

```text
request_location_once
```

本版本重点不是完整 JT/T 808 / JT/T 1078 真实下行，而是建立资产指令的基础数据模型、API 契约、状态闭环和 Web 验收入口。

## 已完成

- 新增命令持久化模型：
  - `asset_commands`
  - `asset_command_attempts`
  - `asset_command_responses`
- 后端新增 command repository：
  - 查询资产可用命令。
  - 从资产发起命令。
  - 查询命令列表和命令详情。
  - 记录下发 attempt 与 demo response。
  - 按资产组织 scope 控制可见性。
- 后端新增 API：
  - `GET /api/assets/{id}/commands/available`
  - `POST /api/assets/{id}/commands`
  - `GET /api/commands`
  - `GET /api/commands/{id}`
- 资产详情页新增“资产指令”区块：
  - 展示“立即定位”按钮。
  - 多执行设备时支持选择绑定设备。
  - 展示最近命令历史。
  - 命令发送后刷新资产详情和命令历史。
- 命令创建写入审计日志：
  - `action = command.create`
  - `resource_type = asset_command`
- `VERSION` 更新为 `v1.54`。

## P0 行为

当前 `request_location_once` 使用 backend demo dispatch：

```text
queued -> sent -> succeeded
```

后端会生成一条 demo attempt 和一条 demo response，用于验证平台命令模型、状态机、API 和 Web 闭环。

## 明确不做

- 不做真实 Gateway TCP 下行。
- 不做模拟器真实接收下行指令。
- 不做批量命令。
- 不做命令重试、取消、超时后台任务。
- 不做高风险命令审批。
- 不做直播、视频调阅、围栏下发、位置上报频率修改等其它命令。

这些能力应在后续版本中基于同一 command model 扩展。

## 手工验收点

1. Docker 环境启动后，Web 左上角版本显示为 `v1.54`。
2. 使用 `admin / admin123` 登录。
3. 进入有绑定设备的资产详情页，例如 `沪A1002`。
4. 页面出现“资产指令”区块。
5. “立即定位”按钮可点击。
6. 点击后命令历史出现一条 `request_location_once` 记录，状态为 `succeeded`。
7. 如果资产绑定多台可执行设备，可在“执行设备”中选择具体设备。
8. `Audit Logs` 中可看到 `command.create` / `asset_command` 记录。

## 后续建议

- v1.55：接入 Gateway / Simulator 的真实 JT/T 808 下行闭环。
- v1.56：实现 `set_position_report_interval` 参数设置命令。
- v1.57：完善命令中心、重试、取消、超时治理。
- v1.58：进入 JT/T 1078 直播命令 MVP。
