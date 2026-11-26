# v1.90 Task 3 正式故障矩阵（2026-11-26）

## 执行范围

本轮基于 `main=37ebd8c76700050ec4025b330d615486e2c9dcbc`、`VERSION=v1.89`，在任务分支 `codex/v1.90-fault-matrix` 的隔离 Compose 项目中执行 7 格短窗矩阵。每格使用唯一 Compose project 和自动命名的独立 `pg_data`/`simulator_credentials` volume；测试结束执行 `docker compose down`，未使用 `down -v`，卷保留。共享 `deploy` 项目及其卷未操作。

由于 Docker BuildKit 活动目录权限限制，先用任务分支构建了镜像（`v190-fm-build-gateway`、`v190-fm-build-backend`、`v190-fm-build-simulator`），再用临时展开 Compose 文件 `/tmp/v190-fm-isolated.yml` 运行；该临时文件未提交。每格参数均为 `DURATION_SECONDS=20`、故障格 `FAULT_AFTER_SECONDS=8`、`DRAIN_SECONDS=5`，专用身份 `990000190001`，配置 `deploy/simulator/v190-interruption-smoke.yaml`，seed `test/seed-v190-interruption.sql`。

短窗每格只有 1 台设备、约 20 秒，不能替代 design 目标的 50 台/2 小时正式容量与长时稳定性测试。

## 矩阵结果

| 场景 | RUN_ID / Compose project | 参数 | 结果 | 计数 | 恢复观察 | 原始报告与日志 |
|---|---|---|---|---|---|---|
| 无故障基线 1 | `fm-baseline-1-20261126` / `v190-fm-baseline-1` | `none`, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | 单连接注册、5 条 telemetry 入库；结束时由测试停止 simulator | `/tmp/openfms-v190-runs/fm-baseline-1-20261126.txt` 及同名 `.simulator.log`、`.gateway.log`、`.backend-timescale.log` |
| 无故障基线 2 | `fm-baseline-2-20261126` / `v190-fm-baseline-2` | `none`, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | 与基线 1 一致，无重复连接 | `/tmp/openfms-v190-runs/fm-baseline-2-20261126.txt` 及同名日志 |
| Redis 重启 1 | `fm-redis-1-20261126` / `v190-fm-redis-1` | `redis`, after 8s, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | Redis 在 01:20:54 UTC 重启；本轮短窗内 Gateway 日志未出现错误，DB 对账完整 | `/tmp/openfms-v190-runs/fm-redis-1-20261126.txt` 及同名日志 |
| Redis 重启 2 | `fm-redis-2-20261126` / `v190-fm-redis-2` | `redis`, after 8s, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | Redis 在 01:21:40 UTC 重启；5 条均持久化 | `/tmp/openfms-v190-runs/fm-redis-2-20261126.txt` 及同名日志 |
| Backend 重启 1 | `fm-backend-1-20261126` / `v190-fm-backend-1` | `backend`, after 8s, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | Backend 在 01:22:29 UTC 重启；Backend 日志显示 shutdown 后 ingestion/alert/device-status 服务重新启动；全部 5 条入库 | `/tmp/openfms-v190-runs/fm-backend-1-20261126.txt` 及同名日志 |
| Timescale/PostgreSQL 重启 1 | `fm-timescale-1-20261126` / `v190-fm-timescale-1` | `timescale`, after 8s, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | Timescale 在 01:23:19 UTC 收到 shutdown，约 1 秒后 ready；全部 5 条入库 | `/tmp/openfms-v190-runs/fm-timescale-1-20261126.txt` 及同名日志 |
| Gateway 重启 1 | `fm-gateway-1-20261126` / `v190-fm-gateway-1` | `gateway`, after 8s, 20s, drain 5s | **PASS** | sent_unique=5, db_delta=5, gap=0 | Gateway 在 01:24:07 UTC shutdown，01:24:08 UTC 恢复监听；模拟器重新注册并建立新连接，恢复后继续发送，全部 5 条入库 | `/tmp/openfms-v190-runs/fm-gateway-1-20261126.txt` 及同名日志 |

## 结论与边界

本短窗矩阵对“模拟器发送日志中的唯一 telemetry 与 Timescale 中按 `(device_id, ts, ingest_seq)` 去重后的行数”进行了严格对账；7/7 格 `gap=0`。因此，本轮对 Redis、Backend、Timescale、Gateway 的一次重启恢复以及无故障基线取得了入库计数证据，且 Redis 重启重复运行 2 次均通过。Gateway 重启格还观察到重启后重新注册和新连接建立。

该证据不覆盖 ACK 发出前的丢失、Redis Pub/Sub 消息未投递、发送日志自身缺失、重复业务消息被下游接受后的语义，也不覆盖 50 台/2 小时的容量、长时重连风暴、并发多身份冲突或跨故障叠加。脚本 PASS 只表示本轮 `sent_unique - db_delta == 0`，不能据此宣称端到端 ACK 或 Pub/Sub 完整性。

Timescale 日志中可见镜像初始化期间的 Timescale background worker template 警告；这是容器初始化常见日志，本轮服务最终 ready 且对应格 PASS，未观察到影响本轮对账的持久化错误。

## 验证与清理

- `sh -n scripts/smoke-v190-interruption.sh`：通过。
- `shellcheck`：本机未安装，未执行。
- 任务分支镜像构建：`docker compose -p v190-fm-build -f test/compose.lifecycle-review.yml build gateway backend simulator`：通过。
- 每格运行命令均为 `COMPOSE_FILE=/tmp/v190-fm-isolated.yml ./scripts/smoke-v190-interruption.sh`，具体环境变量见上表及原始报告。
- 7 个矩阵 Compose 项目均已 `docker compose down`；容器和网络已停止/移除，命名卷保留；未操作 `deploy` 项目或其卷。
