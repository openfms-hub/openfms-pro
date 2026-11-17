# v1.89 Task 4 PostgreSQL/Timescale 恢复交接

**日期:** 2026-11-17  
**基线:** `6635257`  
**隔离数据库:** `openfms_v189_restore2`（原库 `openfms` 与 volume 保留）

## 验证结果

从隔离 `openfms` 数据库生成 899 KiB 的 custom-format `pg_dump`，恢复到两个全新数据库。两个恢复库均可查询 Timescale hypertable，并恢复关键业务数据：

| 数据 | 原库 | 恢复库 |
| --- | ---: | ---: |
| devices | 14 | 14 |
| asset_device_bindings | 44 | 44 |
| telemetry_observations | 4340 | 4340 |
| accounts | 4 | 4 |
| organizations | 6 | 6 |

10 台 v1.89 持续运行设备在恢复库中各有 432 条遥测。恢复库中的 6 个组织和 4 个 active 账号可读，Timescale hypertable `public.telemetry_observations` 存在并包含 3 个 chunk。

## 已知限制

`pg_restore --exit-on-error` 在恢复后置约束时报告 Timescale 内部 chunk 上的外键错误：`table "telemetry_observations" is not a hypertable`。该错误不阻止扩展、hypertable、业务表和数据恢复，但当前流程不能宣称后置约束阶段无错误通过。后续应在运维脚本中加入 Timescale 官方 pre/post restore 流程，或显式过滤内部 chunk 约束，再将恢复流程升级为完全无错误验收。

本次只验证 PostgreSQL/Timescale 业务数据；Redis 状态、对象存储媒体和运行中的 Backend 连接没有纳入这次备份范围。
