# v1.90 长测与回归复用手册

**状态:** Active
**来源:** [Task 5 交接](../releases/v1.90/handoffs/task5-long-run-2026-11-26.md)、[Task 6 交接](../releases/v1.90/handoffs/task6-regression-closeout-2026-11-27.md)、提交 `8e75fb0`、`9056b09`。

本手册只沉淀可复用步骤。具体数值和结论以交接文档为准；本机隔离环境的结果不代表真实设备、固件或生产容量。

## 1. 50 台长时运行（隔离环境）

- 必须使用独立 Compose project、端口和卷，不在共享 `deploy` 栈上执行；脚本拒绝 `COMPOSE_PROJECT_NAME=deploy` 和重复身份。
- 50 台身份为 `990000190001`—`990000190050`（JTT808），配置 `deploy/simulator/v190-50-device.yaml`，seed 为 `test/seed-v190-interruption-50.sql`。50 台绑定同一个 demo 资产，不是 50 个资产。
- 运行命令（在仓库或 worktree 根目录；Compose 文件需先按本机端口冲突情况复制调整）：

```sh
COMPOSE_FILE=test/compose.lifecycle-task5.yml \
COMPOSE_PROJECT_NAME=v190-task5-long-run \
SIMULATOR_CONFIG=deploy/simulator/v190-50-device.yaml \
SEED_SQL=test/seed-v190-interruption-50.sql \
DURATION_SECONDS=7200 FAULT_TARGET=none FAULT_AFTER_SECONDS=0 \
DRAIN_SECONDS=60 RUN_ID=<唯一 RUN_ID> \
REPORT_DIR=/tmp/openfms-v190-runs ./scripts/smoke-v190-interruption.sh
```

- 资源采样（只读，另开终端）：

```sh
python3 test/sample-v190-resources.py --project v190-task5-long-run \
  --compose-file test/compose.lifecycle-task5.yml \
  --output /tmp/openfms-v190-runs/<RUN_ID>.resources.jsonl \
  --report /tmp/openfms-v190-runs/<RUN_ID>.txt
```

- 判定：只有 `reconciliation_gap=0` 才算 PASS。对账范围是“模拟器已成功发送的日志 vs 数据库行”，**不证明 ACK 前丢失、Pub/Sub 投递完整性或生产容量**。
- 结束后用 `docker compose ... stop` 停止服务，不要 `down`，保留卷。
- Timescale 挂载（2026-11-28 已修复）：镜像 `PGDATA` 为 `/home/postgres/pgdata/data`，旧 Compose 把卷挂在 `/var/lib/postgresql/data`，卷是空的，数据写在容器可写层，删除容器即丢数据。现在卷挂载到 `/home/postgres/pgdata`。在隔离项目中已验证：写入探针数据、`down`（不带 `-v`）、重建容器后数据仍在。**已有旧挂载的容器不能直接 recreate**：新卷是空的，必须先迁移数据；共享 `deploy` 已于 2026-11-28 迁移完成（流程见 status.md）。本次长测（Task 5）使用的是旧挂载，其结论仍不能证明卷耐久性。

## 2. Go 格式化与测试（本机无 Go，用 Docker）

```sh
docker run --rm -v "$PWD":/workspace -w /workspace golang:1.26-alpine sh -lc 'gofmt -l $(find . -name "*.go" -not -path "./web/*") ; ./scripts/test-go.sh'
```

`gofmt -l` 应无输出；有输出则用 `gofmt -w` 修复后复测。

## 3. Web 单元测试：组织树竞态

现象：单个测试文件通过，整文件偶发失败。根因类型：组织树“面板先渲染、树数据后填充”。

- 点击组织树节点前，用 `findByText` 等待节点出现，不用同步 `getByText`（提交 `8e75fb0`：MapPage / Alerts / Devices）。
- 页面里存在多个同名文本时，把点击范围限定在目标面板内（提交 `9056b09`：Reports 的 dock panel）。
- 验证不要只跑一两轮：全量 `npm run test:unit` 多轮（本次修复后 10 轮），并对涉及文件单独重复跑。

## 4. 交付前检查

见 [交付前运行一致性检查](delivery-gate.md)。需要工作树干净、`origin/<branch>` 与 HEAD 一致、共享 `deploy` 前端 bundle 含 VERSION 与 commit。更新共享 `deploy` 栈需集成负责人授权。
