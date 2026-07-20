# OpenFMS DDL Migration Status v1

本文档记录 OpenFMS 目标数据模型 DDL Phase A 的实施状态。它是
《OpenFMS 数据模型迁移计划 v1》的执行检查点，用于进入 gateway/API/web 改造前确认
数据库边界。

---

## 1. 当前结论

DDL Phase A 覆盖 `000008` 到 `000017`：

- 建立多租户、组织树、账号与权限基础。
- 将旧 `fleets`、`vehicles`、`devices`、`telemetry`、`alerts`、`geofences` 分批映射到目标模型。
- 引入资产、车辆档案、设备身份、设备组件、SIM、资产设备绑定、状态快照。
- 引入 TimescaleDB `telemetry_observations` 与 `telemetry_raw_messages`。
- 引入 `events + alerts + alert_events` 的事件/告警模型。
- 引入围栏、地点、人员、司机、多媒体、命令下发。
- 引入字典、翻译、单位偏好、地图 provider 和租户地图设置。
- 引入未知设备治理。
- 使用目标 schema 重建 demo seed v2。

`000018_mvp_backfill_optional` 不再单独创建。旧 MVP 回填已经吸收到
`000008` 到 `000014`，目标 demo 数据由 `000017_demo_seed_v2` 提供。

`000019_drop_legacy_mvp_tables` 已实现。当前项目仍处于 MVP/demo 阶段，旧 MVP 数据不作为正式迁移资产保留；`000019` 以“空库 + 目标 schema + demo seed v2”为基线，删除旧表并移除 `roles.tenant_id` 旧字段。

---

## 2. Migration 清单

| Version | Name | Status | 说明 |
|---|---|---|---|
| `000008` | `tenant_org_core` | implemented | `tenants`、`organizations`、`accounts`、RBAC scope、`audit_logs` |
| `000009` | `asset_core` | implemented | `asset_types`、`assets`、`vehicle_profiles`、资产分组 |
| `000010` | `device_core` | implemented | 旧 `devices` 改名、目标 `devices`、身份、能力、组件、SIM |
| `000011` | `binding_state` | implemented | 资产设备绑定、资产/设备状态快照 |
| `000012` | `telemetry_observations` | implemented | 原始报文、Timescale hypertable、PostGIS 点位、旧 telemetry 回填 |
| `000013` | `events_alerts` | implemented | 事件类型、事件事实、告警规则、告警实例、告警事件 |
| `000014` | `geospatial_people_media_commands` | implemented | 新围栏、地点、人员、司机、多媒体、命令 |
| `000015` | `dictionaries_settings` | implemented | 字典、翻译、单位偏好、地图配置 |
| `000016` | `unknown_device_governance` | implemented | 未知设备、未知设备观测、汇总视图 |
| `000017` | `demo_seed_v2` | implemented | 基于目标 schema 的 demo 数据 |
| `000018` | `mvp_backfill_optional` | skipped | 回填已分散到 `000008` 到 `000014` |
| `000019` | `drop_legacy_mvp_tables` | implemented | 删除旧 MVP 表、`legacy_*` 表和 `roles.tenant_id` |
| `000034` | `v156_command_types` | implemented | 扩展 `asset_commands.command_type`，允许 `set_position_report_interval` |
| `000035` | `v158_command_governance` | implemented | 扩展 `asset_commands.status`，允许 `retrying` |
| `000036` | `v159_live_stream_command` | implemented | 扩展 `start_live_video` 命令、直播会话字段和 demo JT/T 1078 身份 |
| `000037` | `v160_stop_live_stream_command` | implemented | 扩展 `stop_live_video` 命令，并用 `stop_command_id` 关联停止直播命令 |

---

## 3. 验证记录

最近一次 DDL 验证：2026-07-05。

最近一次 runtime 验证：2026-07-07。

验证环境：

- Docker 临时容器：`timescale/timescaledb-ha:pg16`
- 数据库：`openfms_test`
- 执行范围：`migrations/*.up.sql`，即 `000001` 到 `000019`

验证结果：

- 全量 Go migration runner 执行完成，测试退出码为 `0`。
- `telemetry_observations` 为目标 Timescale hypertable；旧 `telemetry` 已由 `000019` 删除。
- 目标模型关键表有数据：

| Table | Count |
|---|---:|
| `tenants` | 1 |
| `organizations` | 3 |
| `assets` | 3 |
| `devices` | 4 |
| `device_components` | 6 |
| `telemetry_observations` | 4 |
| `events` | 3 |
| `alerts` | 3 |
| `geofences` | 2 |
| `unknown_devices` | 1 |

抽样确认：

- `assets` 通过 `asset_type_id` 关联到 `asset_types.code = 'vehicle'`。
- MDVR demo 设备包含 6 个组件：前向摄像头、驾驶室摄像头、门磁、油位传感器、ADAS、DMS。
- `telemetry_observations.position` 使用 `geometry(Point,4326)`。
- 旧 `fleets`、`vehicles`、`telemetry`、`users`、`user_roles`、`legacy_devices`、`legacy_alerts`、`legacy_geofences` 均已删除。
- `roles.tenant_id` 已删除，角色 tenant scope 使用 `roles.tenant_uuid`。

注意：

- `schema_migrations` 由 Go migration runner 管理，直接用 `psql` 执行 SQL 文件时不会自动创建
  或写入该表。
- 数据库表字段以落库模型为准，例如 `assets.id/code/name/asset_type_id`；API 可继续暴露
  `asset_id`、`asset_type` 等更适合前端的响应字段。

---

## 4. 进入代码改造前的边界

> 状态更新：截至 2026-07-07，gateway/API/web 已按
> [OpenFMS Code Migration Plan v1](./code-migration-plan-v1.md) 切换到目标模型，并通过
> Docker demo runtime 与 E2E 验证；`000019` 已删除旧 MVP 表。以下边界从“进入代码改造前要求”转为后续维护约束。

代码改造应以目标表为唯一写入模型：

- gateway ingest 通过 `device_identities` 解析正式设备；解析失败写入未知设备治理表。
- telemetry 写入 `telemetry_observations`，并同步更新 `asset_state_snapshots` 与
  `device_state_snapshots`。
- API 不再围绕旧 `vehicles/fleets/devices/telemetry/alerts/geofences` 表设计。
- web 可以继续使用“车辆”“车队”等业务语言，但数据来源应为
  `assets(asset_type = vehicle)` 和 `organizations(type = fleet)`。
- P0 暂不启用 RLS，所有 repository 查询必须显式带 `tenant_id`。

---

## 5. 后续建议

代码切换计划已经完成目标模型 runtime 闭环与 legacy cleanup。下一阶段建议：

1. 将目标模型 runtime 状态沉淀为 PR/合并说明。
2. 在合并或开 PR 前如有新增代码变更，再次运行完整验证矩阵。
3. 后续新增功能必须以 `assets`、`organizations`、`devices`、`device_identities`、
   `asset_device_bindings`、`telemetry_observations`、`events`、`alerts` 为核心，不再扩展旧 MVP 表。
