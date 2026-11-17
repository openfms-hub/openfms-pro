# v1.90 Task 2 中断校准交接

- 状态：进行中
- 负责人及接收者：主线协调 Agent -> v1.90 后续专项
- 基线提交：`919dd91`
- 当前提交：待提交
- 工作目录：`/Users/honsen/works/openfms-v2`
- 本轮变更范围：新增 `scripts/smoke-v190-interruption.sh`；不修改业务代码、不改变消息架构
- 非目标：不把短时校准当作 50 台/2 小时或完整故障矩阵通过证据

## 验证入口

```sh
DURATION_SECONDS=10 \
FAULT_TARGET=none \
SIMULATOR_CONFIG=deploy/simulator/v189-calibration.yaml \
RUN_ID=v190-baseline-rerun \
./scripts/smoke-v190-interruption.sh
```

```sh
DURATION_SECONDS=12 \
FAULT_TARGET=redis \
FAULT_AFTER_SECONDS=3 \
SIMULATOR_CONFIG=deploy/simulator/v189-calibration.yaml \
RUN_ID=v190-redis-rerun \
./scripts/smoke-v190-interruption.sh
```

## 实测结果

- `v190-baseline-rerun`：发送 2，数据库增量 5，结果 PASS。
- `v190-redis-rerun`：Redis 在第 3 秒重启，发送 3，数据库增量 6，结果 PASS。
- `v190-10-device-baseline`：10 台配置自动提取 `13999990001..10`，发送 50，数据库窗口增量 50，结果 PASS。
- 报告目录：`/tmp/openfms-v190-runs/`；该目录仅保存可重新生成的本机运行输出。
- 两次运行均使用 Compose project `openfms-v190-interruption`，未触碰共享 `deploy` 栈。

## 限制

- 短时运行无法推导长时资源趋势或生产容量。
- 当前脚本的 `sent` 来自 Simulator 日志，ACK、Redis subscriber delivery 和 DB commit 仍需在 Task 3 通过独立探针补齐。
- 首次构建时发现并修复了 Compose 构建输出混入容器 ID 的脚本问题；修复后基线和 Redis 故障校准均通过。

## 下一步

继续扩展 Backend、PostgreSQL 和组合故障校准，保留每次 run id 与原始日志；完成短矩阵后再决定是否启动 50 台/2 小时运行。
