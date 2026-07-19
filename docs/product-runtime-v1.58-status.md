# Product Runtime v1.58 状态

## 版本定位

v1.58 完成命令失败、重试与取消治理 MVP。该版本不新增设备指令类型，而是把既有命令链路从“能下发、能查看”推进到“能排查、能重试、能取消、能审计”。

## 已完成

- 数据库 migration 新增：
  - `000035_v158_command_governance`
- `asset_commands.status` 扩展 `retrying` 状态。
- Backend 新增命令操作接口：
  - `POST /api/commands/{id}/cancel`
  - `POST /api/commands/{id}/retry`
- `/api/commands` 读取接口改为使用 `command:read` 权限。
- `/api/commands/{id}/cancel` 和 `/api/commands/{id}/retry` 使用 `command:write` 权限。
- 取消治理：
  - 允许取消 `queued`、`dispatching`、`sent`、`acknowledged`。
  - 不允许取消 `succeeded`、`failed`、`timeout`、`cancelled`。
  - 取消后状态为 `cancelled`。
  - 取消后写入取消原因。
  - 迟到的 Gateway response 不会覆盖 `cancelled` 状态。
- 重试治理：
  - 允许重试 `failed`、`timeout`。
  - 不允许重试 `queued`、`dispatching`、`retrying`、`sent`、`acknowledged`、`succeeded`、`cancelled`。
  - 重试复用原命令 ID、资产、设备、协议和参数。
  - 重试会追加新的 `asset_command_attempts.attempt_no`。
  - 重试后重新走现有 Gateway dispatch 链路。
- 审计：
  - 取消写入 `command.cancel / asset_command`。
  - 重试写入 `command.retry / asset_command`。
  - 审计 metadata 包含资产、设备、命令类型、前后状态等关键上下文。
- Web 命令中心增强：
  - 详情抽屉中对失败或超时命令显示 `Retry`。
  - 详情抽屉中对可取消状态命令显示 `Cancel`。
  - 操作成功后刷新详情和列表。
  - 操作失败时显示明确错误。
- `VERSION` 更新为 `v1.58`。

## 当前状态语义

v1.58 的命令状态机仍保持 MVP 简洁模型：

```text
queued -> dispatching -> succeeded / failed
failed -> retrying -> dispatching -> succeeded / failed
timeout -> retrying -> dispatching -> succeeded / failed
queued / dispatching / sent / acknowledged -> cancelled
```

其中：

- `succeeded` 表示 Gateway 已成功写入下行协议报文。
- `failed` 表示 Gateway dispatch 或协议发送失败。
- `cancelled` 表示用户取消后平台不再接受后续 response 覆盖该命令状态。
- `retrying` 是用户发起重试后的过渡状态，随后会进入新一轮 `dispatching`。

终端是否真正执行业务动作、参数是否真正生效、telemetry 是否产生可观察变化，仍属于后续版本继续细化的执行确认语义。

## 明确不做

- 不新增第三类设备指令。
- 不做自动重试策略。
- 不做后台 timeout 扫描任务。
- 不做离线可靠队列。
- 不做命令审批流。
- 不做批量命令。
- 不引入 Kafka、NATS 或独立任务队列。
- 不做设备业务生效确认。

## 手工验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.58`。
2. 进入“命令中心”，命令列表可正常加载。
3. 打开失败或超时命令详情，能看到 `Retry`。
4. 点击 `Retry` 后命令详情刷新，attempts 中新增一条尝试记录。
5. 如果设备在线，重试后命令可进入 `succeeded`；如果设备离线，应显示明确失败原因。
6. 打开可取消状态命令详情，能看到 `Cancel`。
7. 点击 `Cancel` 后命令状态变为 `cancelled`。
8. 已成功命令不显示 `Retry` 或 `Cancel`。
9. 已取消命令不显示 `Retry` 或 `Cancel`。
10. `Audit Logs` 中可看到 `command.retry` 和 `command.cancel`。
11. 资产详情页原有“立即定位”和“设置上报间隔”能力不回退。

## 验证结果

- `web npm run build`：通过。
- Docker Go 容器内执行 `gofmt`：通过。
- Docker Go 容器内执行 `go test ./internal/... ./cmd/...`：通过。
- Docker demo `backend/frontend` rebuild：通过，容器健康。
- Docker Web bundle：确认包含 `v1.58`。
- `GET /ready`：通过。
- PostgreSQL 约束确认：`asset_commands_status_check` 已允许 `retrying`。
- `POST /api/commands/{id}/retry`：通过，失败命令重试后 attempts 从 `1` 增加到 `2`，并在在线模拟器场景下变为 `succeeded`。
- `POST /api/commands/{id}/cancel`：通过，构造的 `queued` 命令被置为 `cancelled`，并保留取消原因。
- 审计日志确认：`command.retry / asset_command` 和 `command.cancel / asset_command` 已写入。

## 后续建议

- v1.59：进入 JT/T 1078 `start_live_video` 直播命令 MVP。
- v1.60：命令执行确认语义增强，区分 Gateway 写入、终端应答、业务生效和 telemetry 结果。
- 后续 AI Agent 可以基于命令中心、attempts、responses 和 audit logs，解释命令失败并给出下一步建议。
