# OpenFMS v1.90 Task 1：交付状态与故障矩阵设计

**状态:** 设计草案完成，待主线审核后进入隔离实测
**日期:** 2026-11-17
**基线:** `4d8ae09`

## 1. 目的

本设计把当前设备上报链路的可观察阶段和失败边界固定下来，供 v1.90 Task 2、Task 3 的脚本、计数和报告使用。本文只记录当前实现事实与待验证假设，不改变消息架构，不宣称至少一次或零丢失交付。

## 2. 当前实际链路

```text
设备报文
  -> Gateway decode / identity check
  -> Gateway protocol ACK write
  -> Gateway normalize
  -> Redis PUBLISH telemetry:{device_id}
  -> Backend IngestService receive
  -> repository.Insert / PostgreSQL transaction commit
  -> telemetry_observations + snapshots
```

告警和诊断是旁路：

```text
NormalizedTelemetry.Alarms -> Redis PUBLISH alerts:{tenant}
Gateway diagnostic         -> Redis PUBLISH ingestion:diagnostics
Backend diagnostic ingest  -> ingestion diagnostics tables
```

### 2.1 已确认的代码事实

| 阶段 | 当前实现 | 成功含义 | 当前失败边界 |
| --- | --- | --- | --- |
| Decode/identity | `internal/gateway/server/server.go` 解码并校验会话身份 | Gateway 能识别一条协议帧 | 解码/身份不符会结束或跳过当前连接处理 |
| Protocol ACK | `Codec.EncodeAck` 后直接写 TCP 连接 | 设备收到协议层 ACK；不代表业务入库 | ACK 写失败记录 diagnostic 并结束处理 |
| Normalize | Codec 输出 `NormalizedTelemetry` | 得到标准遥测对象 | normalize 失败不进入 Redis telemetry |
| Redis publish | `Client.PublishTelemetry` 调用 Redis `PUBLISH` | Redis 客户端接受发布请求；当前未保存 subscriber 数量 | 无订阅者、Redis 中断或发布错误不会形成持久待处理记录 |
| Backend consume | `IngestService` 订阅 `telemetry:*`，同步调用 `handleMessage` | Backend 收到 Pub/Sub 消息 | channel 关闭会结束 Run；当前没有消费位点或重放 |
| DB transaction | `TelemetryRepository.InsertObservation` 开启事务并写事实/快照 | 事务提交后可查询业务数据 | 写库失败只记错误诊断并返回，当前消息不会自动重试 |
| Diagnostic publish | Gateway/Backend 诊断同样走 Redis Pub/Sub | 诊断消费者在线时可入库 | Redis 中断或消费者不在线时诊断可能丢失 |

`PUBLISH` 的返回值目前未进入业务计数，因此 v1.90 报告不得把“发布调用返回”写成“Backend 已收到”。

## 3. 统一计数口径

每轮测试必须使用唯一测试窗口、独立身份和独立数据库范围，记录以下计数：

| 计数 | 来源 | 口径 |
| --- | --- | --- |
| `frames_decoded` | Gateway 日志/diagnostic `protocol_message` | 通过 decode 和会话身份校验的协议帧 |
| `acks_written` | 协议客户端 ACK 计数；Gateway 当前需通过无 `ack_write` 错误的帧窗口或专项探针估算 | TCP ACK 写成功；不等价于入库 |
| `normalized_events` | Gateway normalize 成功日志/测试探针 | Codec 产出非空标准事件 |
| `publish_attempts` | Gateway 发布计数 | 调用 Redis publish 的次数 |
| `publish_errors` | Gateway `gateway_publish` error | Redis 发布调用返回错误 |
| `redis_delivered` | Redis subscriber 侧可选计数 | 仅在专项探针订阅时使用，不代表 DB 成功 |
| `db_commits` | `telemetry_observations` 查询 | 测试窗口内新增并成功提交的事实行 |
| `db_rejected_or_failed` | Backend diagnostic `telemetry_persist` | Backend 收到但写库失败的消息数 |
| `alerts_created_or_updated` | `events` / `alerts` 查询 | 按测试窗口和测试身份统计；需区分新建与更新 |
| `recovered_after_restart` | 故障后新消息和连接计数 | 恢复后重新可接收并入库，不追认中断期间未保存的数据 |

报告必须同时给出：

```text
ack_gap       = acks_written - db_commits
successful_publish_calls = publish_attempts - publish_errors
publish_gap   = normalized_events - successful_publish_calls
persist_gap   = redis_delivered - db_commits
recovery_loss = 故障窗口内未能在恢复后查询到的唯一测试事件
```

这些差值只是诊断指标，不能直接解释为丢失原因，必须结合故障阶段和日志确认。

## 4. 故障矩阵

所有故障注入在隔离 Compose project 执行，保留 volume，不使用 `down -v`。每种场景至少执行一次短校准；通过后再决定是否执行长时版本。

| 场景 | 注入方式 | 观察重点 | 预期记录 |
| --- | --- | --- | --- |
| Gateway 重启 | 仅重启 gateway 容器 | 连接重建、ACK、恢复后新消息 | 中断时长、重连数、窗口前后计数 |
| Redis 重启/不可用 | 停止或重启 redis，保持 Gateway/Backend | Gateway 发布错误、ACK 与入库差异、诊断是否丢失 | Redis 故障窗口、publish error、恢复后是否继续 |
| Backend 重启 | 重启 backend，保持 Gateway/Redis | Pub/Sub 消息在无人订阅时的结果、恢复后订阅是否恢复 | 中断窗口、未消费数量、恢复时间 |
| PostgreSQL 重启 | 重启 timescale，保持上游 | Backend 写库错误、服务 ready 恢复、Redis 消息是否已丢 | DB 不可用时间、persist error、恢复后新消息 |
| 组合中断 | 先 Redis 后 Backend，或按矩阵指定顺序 | 多故障叠加时计数是否仍可解释 | 每个阶段独立时间线，不合并成一个模糊窗口 |

### 4.1 故障判定原则

- Gateway ACK 成功但 Redis/Backend/PostgreSQL 未完成，不得记为“业务成功”。
- 故障恢复后新消息可入库，只证明恢复链路可用，不证明故障窗口消息补回。
- 任何补回或重试必须用唯一事件键核对，不能依靠重新 seed 或总行数增加推断。
- Redis Pub/Sub 没有历史位点；若实测缺失，记录为当前架构边界，Task 4 再决定是否设计补偿。
- 诊断事件丢失时，必须依靠独立日志或外部计时补充证据，不能用诊断表为空证明没有故障。

## 5. 可靠性决策门槛

Task 3 完成前不新增持久队列或数据库 outbox。Task 4 只有在以下证据出现时才进入实现：

1. 业务需要区分可接受的 best-effort 丢失与必须补偿的事件类型；
2. 故障矩阵能稳定复现缺失或重复，并能定位到 Redis Pub/Sub、Backend 消费或 DB 提交边界；
3. 能提出最小存储位置、幂等键、重试上限、清理策略、租户隔离和恢复流程；
4. 能在不改变 Gateway 协议 ACK 语义的前提下验证实现。

如果不满足上述门槛，Task 4 输出“不实施持久重试”的架构决策，并补齐诊断和操作手册，而不是扩大基础设施。

## 6. 待实测问题

- Redis 重启期间 Gateway 是否持续 ACK 设备报文，以及设备是否会按协议重传。
- Backend `PubSub.Channel` 关闭后，进程内服务是否由现有 supervisor 自动重启并重新订阅。
- Redis 发布无订阅者时的返回值和当前代码是否会记录该差异。
- PostgreSQL 短暂不可用时，Backend 的错误重试、健康检查和恢复时间。
- 告警旁路与遥测写库在 Redis 故障时是否产生不同的缺口。
- 50 台/2 小时条件下 `ChannelSize(256)`、连接数和 DB 增长是否出现资源边界。

## 7. Task 2 输出要求

Task 2 必须提供：

- 故障场景唯一 run id 和 UTC 起止时间；
- 设备身份、提交、镜像、Compose project、卷和资源配额；
- 每个计数的来源命令或日志字段；
- 故障注入和恢复命令；
- 失败时保留原始日志路径，不用重新 seed 覆盖原现场；
- 可重复的短校准命令，再决定是否启动长时测试。
