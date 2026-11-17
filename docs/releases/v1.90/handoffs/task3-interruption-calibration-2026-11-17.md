# v1.90 Task 3 中断校准交接

- 状态：进行中
- 负责人及接收者：主线协调 Agent -> v1.90 后续专项
- 基线提交：`64c6102`
- 当前提交：待提交
- Docker 项目：`openfms-v190-interruption`
- 数据影响：仅使用隔离项目的 `openfms-v190-interruption_pg_data`；未删除 volume，未触碰共享 `deploy` 栈

## 已执行场景

使用 `scripts/smoke-v190-interruption.sh`、校准配置 `deploy/simulator/v189-calibration.yaml`，每次 12 秒运行，在第 3 秒重启目标服务：

| Run ID | 故障目标 | Simulator sent | DB delta | 结果 |
| --- | --- | ---: | ---: | --- |
| `v190-redis-rerun` | Redis | 3 | 6 | PASS：恢复后继续入库 |
| `v190-backend-rerun` | Backend | 3 | 6 | PASS：恢复后继续入库 |
| `v190-timescale-rerun` | PostgreSQL/Timescale | 3 | 4 | PASS：恢复后继续入库 |

随后将数据库统计收窄到本次 run 的 `received_at` 窗口，`v190-windowed-rerun` 无故障基线发送 3、数据库增量 3，结果 PASS。该窗口化口径用于后续正式矩阵，避免历史数据和异步落库污染对账。

另有无故障基线 `v190-baseline-rerun`：发送 2，DB delta 5，入口通过但计数不一致，不能作为对账通过证据。

## 解释边界

- `sent` 来自 Simulator 日志，`db delta` 来自测试身份的数据库行数差异；两者不是同一事件键集合。
- 当前脚本还没有独立记录 ACK 成功、Redis subscriber delivery、Backend consume 和 PostgreSQL commit 的逐事件关联。
- 因此本交接只证明服务重启后的短时恢复路径可用，不证明故障期间无丢失、无重复或具备持久重试。

## 下一步

1. 增加独立 diagnostic/subscriber 探针和 run id 关联，补齐 ACK、publish、consume、commit 四段计数。
2. 在隔离项目执行组合故障和更长故障窗口，记录原始日志与恢复时间。
3. 完成证据后再决定是否进入 Task 4 的重试/补偿设计。
