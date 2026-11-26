# v1.90 Task 4：最小诊断与重试决策（2026-11-26）

## 结论

本轮实施最小诊断探针，暂不实施 Gateway 缓冲、Redis 重试、持久队列或新的消息基础设施。Task 3 的 7/7 `gap=0` 只证明短窗内“模拟器已等待 Gateway ACK 的上报事件”与 DB 行数一致；本轮新增的 Gateway publish 计数显示 Redis broker 接受了发布请求并报告了订阅者数量，但仍不能证明 Backend 已消费、事务已提交，更不能证明 ACK 前丢失或 Pub/Sub 未投递不存在。

因此当前建议为 **go**：先合并诊断字段和操作报告增强，维持现有 best-effort Pub/Sub 语义；对持久重试作 **no-go（当前证据不足）**。不改变协议 ACK 语义，不引入 Kafka/NATS，不把一次成功的 `PUBLISH` 当作业务成功。

## 可观测链路与定义

| 层 | 当前/新增观测 | 成功含义 | 仍不能证明 |
|---|---|---|---|
| Simulator | `event=telemetry_sent` | `SendLocation` 返回成功；客户端已写报文并收到匹配的 Gateway ACK | ACK 之后的 Redis、Backend 消费和 DB 提交 |
| Gateway decode/ACK | 既有 `frame_decoded`、`ack_write_failed` 日志 | Gateway 解码帧；ACK 写入 TCP 成功时没有写错误 | 设备是否收到 ACK、业务是否入库 |
| Gateway normalize/publish | 新增 `gateway_publish_attempt`、`gateway_publish_succeeded`、`gateway_publish_failed`；成功日志带 `redis_subscribers` | Redis `PUBLISH` 命令返回成功；返回值是当时匹配到的订阅者数量 | 订阅者是否实际处理消息、是否写库、是否发生重复 |
| Backend consume/persist | 既有 `telemetry ingest started`、`telemetry ingest redis channel closed`、`failed to persist telemetry`；smoke 报告按时间窗统计 | 可观察服务启动、订阅 channel 关闭和持久化错误 | 没有错误日志不等于消息一定被消费；Pub/Sub 没有位点和重放 |
| DB | `telemetry_observations` 严格唯一计数 | 事务提交后的事实行可查询 | ACK 前丢失、Redis 发布后未消费、日志缺失 |

新增的 `gateway_publish_gap = sent_unique - gateway_publish_successes` 仅为同一 smoke 窗口的诊断差值。`redis_subscribers` 是 Redis `PUBLISH` 返回的 broker-level 计数，不是 delivery ACK。

## 最小实现

提交 `0bf1840` 包含：

1. `internal/infra/redis/client.go` 新增 `PublishTelemetryWithSubscribers`，保留原 `PublishTelemetry` API；使用 Redis `Publish(...).Result()` 返回 subscriber count。
2. `internal/gateway/server/server.go` 在 telemetry 发布前后记录结构化 attempt/success/failure 日志，并记录 `redis_subscribers`；发布失败仍只记录错误，不盲目重试。
3. `scripts/smoke-v190-interruption.sh` 对 Gateway/Backend 日志按 `traffic_started_at` 截取，避免历史日志污染；报告新增 publish attempt/success/error/gap、subscriber sum、zero-subscriber、ACK write error、Backend persist/channel-close/start 字段，并输出 `diagnostic_probe_status`。

该实现没有增加存储、后台 worker、重试循环或新依赖。

## 实测证据

使用提交 `0bf1840f1cbfe7e313f773f6cbb1fc8a89b7c4b0` 构建 Docker 镜像，在独立 Compose project `v190-retry-smoke`、身份 `990000190001`、`deploy/simulator/v190-interruption-smoke.yaml` 下运行：

| RUN_ID | 场景/参数 | 结果与诊断计数 | 观察 |
|---|---|---|---|
| `retry-probe-final-20261126` | `FAULT_TARGET=none`, 10s, drain 5s | PASS；sent_unique=2，db_delta=2，gap=0；publish_attempts=2，successes=2，publish_errors=0，publish_gap=0，subscriber_sum=6，zero_subscriber=0，ack_write_errors=0，persist_errors=0 | 每次发布返回 3 个订阅者，短窗未见发布或持久化错误 |
| `retry-probe-final-redis-20261126` | `FAULT_TARGET=redis`, after 5s, 15s, drain 5s | PASS；sent_unique=4，db_delta=4，gap=0；publish_attempts=4，successes=4，publish_errors=0，publish_gap=0，subscriber_sum=12，zero_subscriber=0，ack_write_errors=0，persist_errors=0 | Redis 重启约 1 秒内完成；本次故障窗口未制造可观测 publish error 或零订阅者事件 |

原始文件：

- `/tmp/openfms-v190-runs/retry-probe-final-20261126.txt`
- `/tmp/openfms-v190-runs/retry-probe-final-20261126.txt.gateway.log`
- `/tmp/openfms-v190-runs/retry-probe-final-20261126.txt.backend.log`
- `/tmp/openfms-v190-runs/retry-probe-final-redis-20261126.txt`
- `/tmp/openfms-v190-runs/retry-probe-final-redis-20261126.txt.gateway.log`
- `/tmp/openfms-v190-runs/retry-probe-final-redis-20261126.txt.backend.log`

3 个订阅者反映当前隔离 Backend 中 telemetry ingest、alert engine 和 WebSocket hub 的订阅；该数字不构成 Backend 消费确认。

## 重试决策

当前不实现持久重试，理由如下：

- Task 3 和本轮短窗都没有稳定复现 `gateway_publish_failed`、`redis_subscribers=0`、Backend channel close 或 `telemetry_persist` 错误导致的缺口。
- Redis Pub/Sub 是无历史位点的 best-effort 通道。对一次 `PUBLISH` 错误做 Gateway 重试可能恢复瞬时连接错误，但没有事件 ID 和幂等边界时会引入重复；对“返回 0 个订阅者”重试也无法保证消费者稍后能收到。
- Gateway 已先写协议 ACK，再发布业务事件。把发布重试直接塞进 ACK 路径会改变延迟和失败语义；把 ACK 改成等待 DB 也超出本任务范围。
- 目前没有业务分类证据表明哪些事件必须至少一次交付，也没有经过设计确认的最小持久存储位置、清理策略、租户隔离和容量预算。

下一阶段只有在以下任一条件满足时才重新评审持久重试：

1. 故障注入稳定制造“Simulator ACK 成功、Gateway publish error/zero subscriber、DB 缺失”的可重复样本；
2. 观测到 Backend channel close 或持久化失败与唯一事件缺口存在确定关联；
3. 产品明确某类遥测/告警必须至少一次交付，并给出可接受重复、延迟和存储成本。

届时应先设计事件唯一键、Gateway/Backend 幂等边界、有限重试上限、持久化位置、恢复扫描和清理策略，再决定采用数据库 outbox、Redis Streams 或其他方案；在设计确认前不引入 Kafka/NATS。

## 验证与限制

- Docker 定向测试：`go test ./internal/gateway/server ./internal/infra/redis`：通过。
- Docker 全量：容器内运行 `./scripts/test-go.sh`：通过，所有 Go 包通过。
- Docker 镜像构建：Gateway、Backend、Simulator：通过。
- Smoke 脚本静态检查：`sh -n scripts/smoke-v190-interruption.sh`：通过。
- 直接在宿主执行 `scripts/test-go.sh`：因本机无 Go 可执行文件退出 `go executable not found`；随后已按仓库规则在 Docker 内完成同一入口验证。
- `shellcheck`：本机未安装。
- 隔离 Compose 容器和网络已停止/移除，卷保留；共享 `deploy` 栈及其卷未操作。

本轮仍不能观测 ACK 发出前丢包、Redis Pub/Sub 消息在订阅者内部的处理结果、Backend 进程崩溃瞬间的未消费消息，亦不能用短窗结果推断 50 台/2 小时可靠性。
