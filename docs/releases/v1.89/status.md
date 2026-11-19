# OpenFMS v1.89 状态

**状态:** 已合并并推送 main；完成部分隔离验收，原计划验收矩阵仍有缺口
**更新日期:** 2026-11-19
**基线:** `45eed54`（Task 5 完成，VERSION 更新为 `v1.89`）

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 隔离栈与运行参数 | 基础定义与短时校准完成 | [Task 1 交接](handoffs/task1-isolated-runtime-2026-11-16.md)、脚本 `smoke-v189-sustained.sh` |
| Task 2 分级持续运行 | 10 台/30 分钟通过 | [Task 2 交接](handoffs/task2-sustained-runtime-2026-11-17.md)；发送 3910，入库 3910 |
| Task 3 Gateway/Pipeline 资源与恢复 | Gateway 单次重启恢复通过 | [Task 3 交接](handoffs/task3-gateway-recovery-2026-11-17.md)；10/10 设备重连，窗口写入 250 条 |
| Task 4 PostgreSQL/Timescale 备份恢复 | pre/post restore 流程通过 | [Task 4 交接](handoffs/task4-postgresql-restore-2026-11-17.md)、`scripts/restore-v189-timescale.sh` |
| Task 5 组合重启、命令与业务查询 | Console、轨迹、告警链路通过 | [Task 5 交接](handoffs/task5-combined-operations-2026-11-17.md)；轨迹 849 点，overspeed 告警可查 |
| Task 6 文档、VERSION、Docker 收口 | 完成 | [Task 6 交接](handoffs/task6-closeout-2026-11-17.md)；VERSION `v1.89`，Console 镜像构建通过 |

## 范围边界

- 所有持续运行使用独立 Compose project、命名卷和测试身份。
- 不停止用户 `deploy` 栈，不删除现有数据库或 Docker volume。
- v1.89 只形成带主机资源和时长条件的工程验收报告，不外推生产容量。

## 下一步

1. v1.89 审核修订提交 `6800563` 已进入 main 和远程；合并推送不等于人工验收通过。
2. 50 台/2 小时、Redis 故障窗口和浏览器人工验收尚未补齐，不能宣称原计划矩阵全部通过。
3. v1.90 已有部分短时校准，当前收敛状态及后续优先级见 [收敛交接](../v1.90/handoffs/consolidation-2026-11-19.md)。以上测试为历史证据，本次未重跑。
