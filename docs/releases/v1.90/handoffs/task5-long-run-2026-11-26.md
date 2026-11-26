# Task 5：50 台 / 2 小时运行交接

- 状态：**运行中，尚未验收通过**（2026-11-26 13:59 UTC checkpoint）。
- 负责人/接收者：代码开发 Agent / CEO 主协调 Agent。
- 范围：[plan.md](../plan.md) Task 5；仅配置、seed、隔离 Compose、资源探针和验收记录，不改业务 Go 代码、VERSION 或 main。
- 基线：`a1a7321a210b69286ef77ab3bcf0b030206e47b9`，VERSION `v1.89`。
- 分支：`codex/v1.90-task5-long-run`。
- 持久 worktree：`/Users/honsen/works/openfms-v2-worktrees/v190-task5`。
- 主仓库原有两份配置/seed 按字节复制进 worktree；三份未提交文件未改动。运行启动时两份配置及 Task 5 Compose 尚未提交，现保存阶段提交；实际业务镜像来自上述基线加这两份配置/seed，构建后未修改业务源码。

## 实际运行及证据

| 运行 | 参数/时间 | 已知结果 |
| --- | --- | --- |
| 配置/seed 预检 | Docker simulator `-validate-config`；50 个唯一 terminal ID；SQL ON_ERROR_STOP | 通过；设备/身份/active auxiliary binding 均 50 |
| `task5-preflight-20261126T134300Z` | 50 台、10s、drain 10s；13:44:14—13:44:26 UTC | sent_unique=150，db_delta=150，gap=0；publish success=150，publish errors/zero subscribers/ACK errors/backend persist errors=0 |
| `task5-long-20261126T134500Z` | 50 台、**DURATION_SECONDS=7200**、drain 60s、FAULT_TARGET=none；实际 traffic start **13:46:48 UTC / 21:46:48 Asia/Shanghai** | 运行中；预计约 15:46:48 UTC 后停止，实际结束时间和最终对账待填写 |

正式命令（worktree 根目录）：

```sh
COMPOSE_FILE=test/compose.lifecycle-task5.yml \
COMPOSE_PROJECT_NAME=v190-task5-long-run \
SIMULATOR_CONFIG=deploy/simulator/v190-50-device.yaml \
SEED_SQL=test/seed-v190-interruption-50.sql \
DURATION_SECONDS=7200 FAULT_TARGET=none FAULT_AFTER_SECONDS=0 \
DRAIN_SECONDS=60 RUN_ID=task5-long-20261126T134500Z \
REPORT_DIR=/tmp/openfms-v190-runs ./scripts/smoke-v190-interruption.sh
```

- identity：`990000190001`—`990000190050`，全部 JTT808，5s 上报/30s 心跳；demo-loop，cycle_delay=1s，route shanghai-a1002；50 个设备绑定同一 demo asset，**不是 50 个资产**。
- 独立项目 `v190-task5-long-run`，backend `127.0.0.1:28785`；Gateway/DB/Redis 无宿主端口。卷 `v190-task5-long-run_pg_data`、`v190-task5-long-run_simulator_credentials`。
- Docker：OrbStack / aarch64，8 CPU，内存 4181299200 bytes（约 3.894 GiB）；与其他项目共享资源，不是专用性能主机。
- main 的共享 `deploy`、`openfms-v187-e2e`、`openfms-v189-sustained` 未停止/修改。

镜像（构建命令：`docker compose -p v190-task5-long-run -f test/compose.lifecycle-review.yml -f /tmp/openfms-v190-task5.override.yml build gateway backend simulator`；之后仅改为等价的单文件 Task 5 Compose）：

| 标签 | image ID (sha256) |
| --- | --- |
| v190-task5-long-run-gateway:latest | 24b1e150bf5a754cf4649fe8918a12e4dc32878bb3bff1192dbff1efda64ecf2 |
| v190-task5-long-run-backend:latest | a8e593bb21e7045d3aaa406726e3f4f8579aa8ed33c8edb5fca6e0a8abc02d5e |
| v190-task5-long-run-simulator:latest | 1cc7910238d41d8beadd9898237130bfe5e9aea67abc7044b86ca5e2bea6fcfb |
| timescale/timescaledb-ha:pg16 | 510a4b9d5c7f7eedb0c8b051c6a8c2ec41f8e1e68c36adae5f578fa369185c40 |
| redis:7-alpine | 6ab0b6e7381779332f97b8ca76193e45b0756f38d4c0dcda72dbb3c32061ab99 |

## 资源采样

原始目录 `/tmp/openfms-v190-runs/`：

- `<RUN_ID>.txt`：实际起止时间、identity、simulator container、严格对账及 Task 4 发布探针结果；运行中仅有前半部分。
- `<RUN_ID>.txt.simulator.log` / `.gateway.log` / `.backend.log`：结束后 smoke 自动保存。
- `<RUN_ID>.resources.csv`：从 13:46:20 UTC 左右开始的 Docker stats、全期累计 DB 行数和 DB bytes。旧脚本 **gateway_*、pg_data_kb、telemetry_relation_bytes 不适合作为连接/真实数据目录/chunk 大小证据**：IPv4-only/转义错误且 relation_size 不包含 chunks。保留原始数据，不伪造补齐。
- `<RUN_ID>.connections.csv`：13:54:08 UTC 起已修正 IPv4+IPv6，首条 established=50/listen=1。
- `<RUN_ID>.resources.jsonl`：13:56:29 UTC 起的准确采样，由 `test/sample-v190-resources.py` 生成；含 Docker stats、gateway established/listen/close_wait、DB rows/unique_rows/devices、db_bytes、hypertable_bytes、实际 PGDATA du；`errors` 明示采样失败。第一条 rows=6450（包含预检 150）、50 devices、DB=35027991 bytes、hypertable=5947392 bytes、PGDATA=95868 KiB、established=50/close_wait=0。
- `<RUN_ID>.simulator-events.jsonl`：捕捉 simulator die/stop/destroy 事件，供退出码验证。
- `task5-seed-verification.txt`、`task5-images.txt`：seed 实测及镜像绑定。

采样命令：

```sh
python3 test/sample-v190-resources.py --project v190-task5-long-run \
  --compose-file test/compose.lifecycle-task5.yml \
  --output /tmp/openfms-v190-runs/task5-long-20261126T134500Z.resources.jsonl \
  --report /tmp/openfms-v190-runs/task5-long-20261126T134500Z.txt
```

## 已知边界及续办

1. **必须等到实际结束**才计算正式 sent_unique / db_delta / gap 和每设备计数；预检不能代替 7200s。
2. 长测无故障；不覆盖 ACK 前丢失、Pub/Sub 未消费、故障恢复完整性。日志对账的相等基数也不是逐消息端到端唯一键证明。
3. 当前未暴露 goroutine 指标，Docker PIDs 是 OS 线程/进程数。结束后用 `simulator_stopped`、进程退出码、Gateway established/close_wait 回零、短测重跑及 Gateway 正常 shutdown 验证释放；不能声称直接测得 goroutine 回到基线。
4. **继承 Compose 的 PGDATA 挂载有差异**：命名卷挂在 `/var/lib/postgresql/data`，但当前镜像 `SHOW data_directory` 为 `/home/postgres/pgdata/data`，DB 实际写在容器可写层。长测中不改挂载/不重建 DB；结束后仅 `docker compose ... stop`，保留容器与卷。不要 `down` 导致实际 DB 随容器移除；此限制应由后续独立修复处理。
5. 结束后保存资源终点/退出证据，再同项目跑独立 RUN_ID 的 50 台短测，确认 cached credentials 复用及重新接入；短测完成后再次检查释放，再 stop 四个基础服务。保留所有卷。
6. 最终更新本交接和 status，阶段提交，确认任务分支 clean、主仓库三份改动保留。不得 merge main、push 或提升 VERSION。
7. 首次 nohup 启动受沙箱失败（`task5-20261126T133900Z` 只有空日志），未产生正式流量；正式运行使用存活的 exec 会话。恢复时检查实际容器和 `.txt`，**不要重启正在运行的正式流量**。
