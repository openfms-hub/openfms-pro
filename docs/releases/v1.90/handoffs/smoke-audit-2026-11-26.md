# v1.90 中断 Smoke 身份与计数审计

日期：2026-11-26

## 审计结论

`scripts/smoke-v190-interruption.sh` 原先默认使用 `deploy/simulator/v189-calibration.yaml` 中的 `13800001002`。该身份也出现在共享 demo/formal 模拟器配置中；若误用共享 Compose 项目或让多个模拟器连接同一 Gateway，会产生会话替换和窗口计数污染。

原脚本只在 `sent > 0` 且数据库窗口差值 `db_delta > 0` 时报告 `PASS`。这不能区分发送后丢失、额外写入、重复发送或其他同身份进程污染。数据库查询也没有明确唯一计数键。

## 最小修复

- 新增 `deploy/simulator/v190-interruption-smoke.yaml`，使用专用 JT/T 808 terminal identity `990000190001`。
- 新增 `test/seed-v190-interruption.sql`，将专用 identity 绑定到隔离数据库中的 demo device；脚本默认执行该 seed。
- 脚本拒绝 `COMPOSE_PROJECT_NAME=deploy`，并拒绝配置内重复 terminal identity。
- 脚本同时记录原始发送行数和按 `protocol_device_id + message_id + cycle + point` 去重后的期望数。
- 数据库实际数按 `COUNT(DISTINCT (device_id, ts, ingest_seq))` 统计；报告写出 `expected`、`actual`、`reconciliation_gap` 和失败原因。只有差值为零才报告 `PASS`。
- 增加数据库写入排空等待，避免 Backend 尚未完成消费时提前读数。

## 验证

- `sh -n scripts/smoke-v190-interruption.sh`：通过。
- `docker compose ... config`：通过。
- 使用全新隔离项目 `openfms-v190-smoke-audit`、临时 backend 端口映射运行 8 秒基线：`sent_unique=2`、`db_delta=2`、`gap=0`、`PASS`。
- 同一隔离项目 Redis 重启场景：脚本完成严格对账并输出逐项计数；本次运行 `sent_unique=2`、`db_delta=2`、`gap=0`，说明故障发生在两次上报之间，未产生可观测缺口。
- Docker `scripts/test-go.sh`：全量通过。

## 限制

该脚本仍只对日志中已成功发送的事件与数据库事实行做对账，不能证明 ACK 前丢失、Redis Pub/Sub 未投递或故障窗口事件可恢复；这些阶段需要独立诊断探针。ShellCheck 未安装，因此仅完成 POSIX `sh -n` 静态检查。
