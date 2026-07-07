# OpenFMS Target Model Runtime Closure v1

**日期:** 2026-07-07
**分支:** `main`
**状态:** 目标数据模型 runtime 闭环已合并并推送到 `main`；里程碑 tag `v0.2.0-target-model-runtime` 已推送。

---

## 1. 阶段结论

OpenFMS 已从单租户 MVP/demo 的旧表模型推进到目标数据模型驱动的可运行 demo。

当前本地分支已经完成：

- DDL Phase A：`000008` 到 `000017` 目标 schema 与 demo seed v2；`000019` 删除旧 MVP 表。
- 后端 repository/service/handler：围绕目标租户、组织、资产、设备、身份、绑定、telemetry、事件、告警、围栏和未知设备治理运行。
- Gateway ingest：正式设备写入 `telemetry_observations` 与状态快照；未知身份进入 unknown device governance。
- Web：类型、API client、主要页面和 E2E 断言已对齐目标模型。
- Runtime：Docker demo stack 可启动，demo seed v2 可驱动主要页面与 E2E。

旧 MVP 表已通过 `000019_drop_legacy_mvp_tables` 删除。当前 MVP/demo 不保留旧数据，运行基线是“空库 + 目标 schema + demo seed v2”。

---

## 2. 已完成提交

| Commit | 内容 |
|---|---|
| `e2a221b` | 租户 UUID、认证上下文、fleet/organization wrapper |
| `f2c75c5` | assets、devices、device identities、bindings、telemetry observations 与 snapshots |
| `01f299f` | events 与 alerts 目标模型 |
| `30e3bc1` | geofence 目标模型 |
| `f2aafb8` | unknown device governance API |
| `fae09b0` | Web client types/API helper 对齐目标模型 |
| `7017ce2` | Web 页面字段对齐目标模型 |
| `24aacd1` | Docker runtime 与 E2E 验证 |
| `68203ca` | 目标模型 runtime 阶段收口文档 |
| `e3f9c4d` | 旧 MVP 表 cleanup readiness 审计 |
| `24a424c` | 账号/角色 runtime 切到 `accounts/account_roles/roles.tenant_uuid` |
| `b7a235a` | API contract 对齐 P0 runtime envelope 与 compatibility endpoints |
| `9e4f82c` | 删除旧 MVP 表、`legacy_*` 表和 `roles.tenant_id` |

---

## 3. 一致性审计结论

| 维度 | 结论 |
|---|---|
| 蓝图 | `data-model-blueprint-v1.md` 已覆盖多租户、组织、资产、设备身份、telemetry、事件告警、未知设备治理和复合设备建模 |
| ERD | `data-model-erd-v1.md` 与蓝图一致，保留 `asset_type/device_type` telemetry 快照字段与 MDVR component 约定 |
| Schema | `data-model-schema-v1.md` 与 DDL Phase A 对齐，明确 PostGIS `geometry(Point,4326)`、Timescale chunk interval、display coordinate 约定 |
| Migration | `000008` 到 `000017` 已落地；`000018` skipped；`000019` implemented |
| API | 当前代码继续保留 `/vehicles`、`/fleets` 等业务友好路径，但内部数据来源已切到 `assets` 与 `organizations`；`api-contract-v1.md` 已标注 P0 envelope 与 compatibility endpoints |
| Web | 主要页面已能展示 demo seed v2 的车辆资产、MDVR 设备、组件、telemetry、告警和围栏 |
| 测试 | Go、Web unit、build、E2E 已覆盖目标模型 runtime 主路径 |

---

## 4. 已验证命令

2026-07-07 `000019` 后完整验证矩阵：

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker exec deploy-timescale-1 psql -U openfms -d openfms -c "SELECT COUNT(*) FROM telemetry_observations;"
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git status --short
docker compose -f deploy/docker-compose.yml ps
```

结果：

- `telemetry_observations` count：`4`
- Go tests：pass
- Web unit tests：`14 files / 132 tests` pass
- Web build：pass，存在 Vite large chunk warning
- Playwright E2E：`24 passed`
- Git worktree：clean
- Docker demo stack：backend/gateway/timescale/redis healthy，frontend 与 simulators running

---

## 5. 当前保留风险

| 风险 | 说明 | 建议 |
|---|---|---|
| Compatibility endpoints 尚未收敛 | P0 runtime 保留 `/fleets`、`/alerts/{id}/ack`、`/devices/{id}/location`、WebSocket `location/status` 等 demo 友好路径/消息 | API v1 已标注为兼容层；Web 完成目标 API 切换后逐步收敛 |
| RLS 暂未启用 | P0 依赖 repository 显式 tenant filter | 多租户正式化前补跨租户测试与 RLS/策略评审 |
| 中国地图纠偏未实现 | 数据结构已有 `display_position/display_coord_system`，但 P0 未做纠偏计算 | 接入地图 provider 时补坐标转换服务 |

---

## 6. 推荐下一步

1. 已产出 [legacy-cleanup-readiness-v1.md](./legacy-cleanup-readiness-v1.md)，作为 `000019` 前置审计清单。
2. 已补齐账号/角色域目标模型：`accounts/account_roles/roles.tenant_uuid`。
3. 已校准 API contract v1 的当前实现态与目标态差异。
4. 已实现旧 MVP 表删除 migration，并通过空库重建与 runtime 验证。
5. 已合并并推送到 `main`，并清理开发分支 `codex-code-migration-v1`。
6. 已创建并推送里程碑 tag：`v0.2.0-target-model-runtime`。
7. 已产出下一阶段计划：[Product Runtime v1 Implementation Plan](./superpowers/plans/2026-07-07-product-runtime-v1.md)。
8. 下一阶段进入 Product Runtime v1：组织权限范围、资产详情、设备详情、未知设备治理、轨迹查询、告警规则配置。
