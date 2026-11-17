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

## 恢复流程

可重复入口为 `scripts/restore-v189-timescale.sh`。流程在目标库依次执行 `timescaledb_pre_restore()`、`pg_restore --exit-on-error --no-owner --no-privileges --disable-triggers` 和 `timescaledb_post_restore()`，已在第三个全新数据库验证无错误完成。

## 已知限制

不执行 Timescale pre/post restore 时，`pg_restore --exit-on-error` 会在恢复后置约束时报告内部 chunk 外键错误：`table "telemetry_observations" is not a hypertable`。加入官方 pre/post restore 流程后，该错误消失，恢复库可无错误完成关键数据核验。

本次只验证 PostgreSQL/Timescale 业务数据；Redis 状态、对象存储媒体和运行中的 Backend 连接没有纳入这次备份范围。
