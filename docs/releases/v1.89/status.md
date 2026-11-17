# OpenFMS v1.89 状态

**状态:** Task 2 10 台/30 分钟持续运行通过；Task 3 Gateway 重启恢复通过；Task 4 数据恢复基本通过但有 Timescale 后置约束限制；Task 5-6 尚未开始
**更新日期:** 2026-11-17
**基线:** `67d672b`（v1.88 收口，VERSION `v1.88`）

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 隔离栈与运行参数 | 基础定义与短时校准完成 | [Task 1 交接](handoffs/task1-isolated-runtime-2026-11-16.md)、脚本 `smoke-v189-sustained.sh` |
| Task 2 分级持续运行 | 10 台/30 分钟通过 | [Task 2 交接](handoffs/task2-sustained-runtime-2026-11-17.md)；发送 3910，入库 3910 |
| Task 3 Gateway/Pipeline 资源与恢复 | Gateway 单次重启恢复通过 | [Task 3 交接](handoffs/task3-gateway-recovery-2026-11-17.md)；10/10 设备重连，窗口写入 250 条 |
| Task 4 PostgreSQL/Timescale 备份恢复 | 关键数据恢复通过，后置约束有已知限制 | [Task 4 交接](handoffs/task4-postgresql-restore-2026-11-17.md) |
| Task 5 组合重启、命令与业务查询 | 未开始 | 等待 Task 2-4 |
| Task 6 文档、VERSION、Docker 收口 | 未开始 | 等待前序任务 |

## 范围边界

- 所有持续运行使用独立 Compose project、命名卷和测试身份。
- 不停止用户 `deploy` 栈，不删除现有数据库或 Docker volume。
- v1.89 只形成带主机资源和时长条件的工程验收报告，不外推生产容量。

## 下一步

1. 修订 Task 4 恢复脚本，处理 Timescale pre/post restore 和内部 chunk 约束错误。
2. 执行 Task 5：组合重启、命令下发、轨迹和告警查询；不得将当前结果外推为生产容量结论。
