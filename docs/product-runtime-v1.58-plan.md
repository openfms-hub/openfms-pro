# Product Runtime v1.58 命令失败、重试与取消治理 MVP 计划

## 1. 版本目标

v1.58 的目标是把 v1.54 到 v1.57 已经打通的资产指令链路，从“可下发、可查看”推进到“可治理”。

本版本不新增设备指令类型，重点完善：

- 命令状态语义。
- 失败原因展示。
- 手动重试。
- 手动取消。
- attempts / responses 的排查上下文。
- 命令操作审计。

## 2. 背景

当前命令链路已经支持：

- `request_location_once`
- `set_position_report_interval`
- Gateway 下行。
- Simulator 接收 JT/T 808 指令。
- 命令中心查看列表和详情。

但运维场景中，用户还需要回答：

- 这条命令为什么失败？
- 是否可以重试？
- 是否已经没必要继续等待？
- 重试后是否形成新的 attempt？
- 取消后是否会被后续 Gateway 回执覆盖？

v1.58 解决这些基础治理问题。

## 3. 范围

### 3.1 Backend

- 新增命令取消接口：
  - `POST /api/commands/{id}/cancel`
- 新增命令重试接口：
  - `POST /api/commands/{id}/retry`
- 取消规则：
  - 允许取消 `queued`、`dispatching`、`sent`、`acknowledged`。
  - 不允许取消 `succeeded`、`failed`、`timeout`、`cancelled`。
  - 取消后写入 `failure_reason` 或 result 中的取消原因。
  - 取消后不应被迟到的 Gateway response 覆盖。
- 重试规则：
  - 允许重试 `failed`、`timeout`。
  - 重试生成新的 `asset_command_attempts.attempt_no`。
  - 重试复用原命令 ID、资产、设备、协议和参数。
  - 重试后进入新的 dispatch 流程。
- 状态约束：
  - 增加 `retrying` 状态，用于表达用户已发起重试、正在进入下一次下发。

### 3.2 Web

- 命令中心详情抽屉增加操作：
  - `Retry`
  - `Cancel`
- 仅在当前状态允许时显示或启用对应按钮。
- 操作失败时显示明确错误。
- 操作成功后刷新详情和列表。
- 详情中强化状态说明：
  - Gateway 写入成功。
  - 终端回执。
  - 业务生效仍可能是后续状态。

### 3.3 审计

- 取消命令写入审计：
  - `command.cancel`
- 重试命令写入审计：
  - `command.retry`
- 审计元数据应包含：
  - command id。
  - asset id。
  - device id。
  - command type。
  - previous status。
  - next status。

## 4. 不做事项

- 不新增第三类命令。
- 不做自动重试策略。
- 不做后台 timeout 扫描任务。
- 不做离线可靠队列。
- 不做命令审批流。
- 不做批量命令。
- 不引入 Kafka、NATS 或独立任务队列。
- 不把 `succeeded` 包装成“设备业务动作已完全生效”。

## 5. 验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.58`。
2. 命令中心详情抽屉中，失败或超时命令显示 `Retry`。
3. 点击 `Retry` 后生成新的 attempt，命令状态重新进入 dispatch 并最终成功或失败。
4. 可取消状态的命令显示 `Cancel`。
5. 点击 `Cancel` 后命令状态为 `cancelled`。
6. 已完成命令不允许取消。
7. 已成功命令不允许重试。
8. 重试和取消都写入 `Audit Logs`。
9. 命令详情中 attempts / responses 能反映重试后的多次尝试。
10. 现有资产详情页下发命令能力不回退。

## 6. 实施顺序

1. 增加 migration，扩展命令状态约束。
2. 增强 repository：取消、重试、下一 attempt 编号、迟到 response 保护。
3. 增强 handler 和 router。
4. 增强 Web API client 和命令中心详情抽屉。
5. 更新 i18n 和 `VERSION`。
6. 补充 v1.58 status 文档。
7. 执行 Web build、Go tests、Docker rebuild 和 API smoke。
