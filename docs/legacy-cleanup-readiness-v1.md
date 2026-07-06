# OpenFMS Legacy Cleanup Readiness v1

**日期:** 2026-07-06  
**分支:** `codex-code-migration-v1`  
**状态:** 合并前审计文档；账号/角色 runtime 已目标化；不执行旧表删除。

---

## 1. 结论

当前分支已经完成目标数据模型 runtime 切换，但还不建议立即设计或执行
`000019_drop_legacy_mvp_tables`。

审计结论：

- 车辆、车队、设备、telemetry、告警、围栏、未知设备治理的主路径已经切到目标表。
- 后端业务 SQL 没有发现对旧 `vehicles`、`fleets`、旧 `telemetry`、`legacy_devices`、
  `legacy_alerts`、`legacy_geofences` 的直接读写。
- 账号/角色域已切到 `accounts`、`account_roles`、`roles.tenant_uuid`。
- API contract v1 已标注当前 P0 runtime envelope、错误格式和 compatibility endpoints。

当前项目仍处于 MVP/demo 阶段，旧 MVP 数据不作为正式迁移资产保留。后续基线应以“空库 + 目标 schema + demo seed v2”为准；旧表删除任务关注 runtime 依赖清理和空库重建验证，而不是旧数据无损迁移。

因此，`000019` 的前置任务不再包含账号/角色 runtime 切换或 API envelope 决策；后续重点是最终旧表扫描、完整验证和 cleanup migration 设计。

---

## 2. 审计方法

本次使用以下扫描方式确认旧表引用：

```bash
rg -n "\b(FROM|JOIN|INTO|UPDATE|DELETE FROM)\s+(vehicles|fleets|telemetry|users|user_roles|legacy_devices|legacy_alerts|legacy_geofences)\b" internal cmd web --glob '!web/node_modules/**' --glob '!web/dist/**'

rg -n "FROM (vehicles|fleets|telemetry|legacy_devices|legacy_alerts|legacy_geofences)|INTO (vehicles|fleets|telemetry|legacy_devices|legacy_alerts|legacy_geofences)|UPDATE (vehicles|fleets|telemetry|legacy_devices|legacy_alerts|legacy_geofences)|DELETE FROM (vehicles|fleets|telemetry|legacy_devices|legacy_alerts|legacy_geofences)" internal cmd web --glob '!web/node_modules/**' --glob '!web/dist/**'

rg -n "FROM (users|user_roles)|INTO (users|user_roles)|UPDATE (users|user_roles)|DELETE FROM (users|user_roles)|JOIN user_roles" internal cmd web --glob '!web/node_modules/**' --glob '!web/dist/**'
```

说明：

- `telemetry_observations` 命中不是旧 `telemetry` 表命中。
- `/vehicles`、`/fleets`、`Vehicle`、`Fleet` 等 API 或 UI 业务词不是旧表命中；当前代码中这些路径内部已映射到 `assets` 和 `organizations`。
- migration 和历史文档中的旧表引用用于回填和说明，不代表 runtime 依赖。

---

## 3. 旧表引用状态

| 旧表或旧语义 | Runtime 状态 | 证据 | 结论 |
|---|---|---|---|
| `vehicles` | 未发现业务 SQL 直接读写 | 精确 SQL 扫描无命中 | 可以作为 `000019` 候选，但需等完整 cleanup 任务 |
| `fleets` | 未发现业务 SQL 直接读写 | `FleetRepository` 读写 `organizations(type='fleet')` | 可以作为 `000019` 候选 |
| `telemetry` | 未发现旧表读写 | 命中均为 `telemetry_observations` 或 telemetry 业务词 | 可以作为 `000019` 候选 |
| `legacy_devices` | 未发现 runtime 依赖 | 精确 SQL 扫描无命中 | 可以作为 `000019` 候选 |
| `legacy_alerts` | 未发现 runtime 依赖 | 精确 SQL 扫描无命中 | 可以作为 `000019` 候选 |
| `legacy_geofences` | 未发现 runtime 依赖 | 精确 SQL 扫描无命中 | 可以作为 `000019` 候选 |
| `users` | runtime 不再写入/更新/删除；仅测试中用于防回归断言 | `UserRepository` 写 `accounts` | 可作为 `000019` 候选 |
| `user_roles` | runtime 权限读取不再依赖 | `RoleRepository.GetUserPermissions` join `account_roles` | 可作为 `000019` 候选 |
| `roles.tenant_id` | runtime 不再作为 tenant scope 依据 | `RoleRepository` 使用 `tenant_uuid` | 可在 cleanup 中移除旧字段或保留到角色表重构 |

---

## 4. 已切换到目标模型的主路径

| 领域 | 当前 runtime 数据来源 |
|---|---|
| 车辆页面/API | `assets + vehicle_profiles + asset_state_snapshots`，通过 `VehicleRepository` wrapper 暴露 `/vehicles` |
| 车队页面/API | `organizations(type='fleet')`，通过 `FleetRepository` wrapper 暴露 `/fleets` |
| 设备页面/API | `devices + device_models + device_identities + device_components + asset_device_bindings` |
| telemetry 写入 | `telemetry_observations`，并更新 `asset_state_snapshots` 与 `device_state_snapshots` |
| telemetry 查询 | `telemetry_observations` 与状态快照 |
| 告警 | `events + alerts + alert_events` |
| 围栏 | 目标 `geofences + geofence_scopes` |
| 未知设备治理 | `unknown_devices + unknown_device_observations` |

---

## 5. 账号与角色域目标化状态

账号读取和写入已经目标化：

- `GetByUsername`
- `GetByID`
- `List`
- `Create`
- `Update`
- `Delete`

这些方法读取或写入 `accounts` 并 join/解析 `tenants`。`Delete` 在 P0 中采用软删除语义：
`accounts.status = 'disabled'`。

角色与权限读取已经目标化：

| 文件 | 当前行为 | 目标行为 |
|---|---|---|
| `internal/service/repository/role.go` | `Create/List/GetByID` | 使用 `roles.tenant_uuid` 作为 tenant scope |
| `internal/service/repository/role.go` | `GetUserPermissions` | join `account_roles`，并限制 active account |
| `internal/api/handler/user_role.go` | 仍暴露 `/users`、`/roles` 路径 | 作为兼容 API 保留，内部使用 account/role 目标模型 |

保留说明：

- `roles.tenant_id` 旧字段仍存在于数据库表中，用于迁移期兼容和旧 seed/backfill 历史。
- `users`、`user_roles` 旧表仍存在，但 runtime 业务代码不再依赖；执行 `000019` 前仍需做最终扫描。

---

## 6. API Contract 校准状态

`docs/api-contract-v1.md` 已校准为“P0 runtime contract + Target resource contract”双层表达。当前 runtime 明确保留统一 envelope：

```json
{
  "data": {},
  "request_id": "..."
}
```

错误响应当前实现：

```json
{
  "error": {
    "code": "common.not_found",
    "message": "..."
  },
  "request_id": "..."
}
```

错误响应当前实现：

```json
{
  "error": {
    "code": "common.not_found",
    "message": "..."
  },
  "request_id": "..."
}
```

文档约定：

- 后续资源章节的 `Response` 或 `Response item` 默认描述 `data` 内 payload。
- P0 runtime 保留 `{ data, request_id }` envelope，Web client 按 `res.data.data` 解包。
- 错误体继续使用 nested `error.code/error.message`。
- `/users`、`/roles`、`/fleets`、`/alerts/{id}/ack`、`/devices/{id}/location` 等路径作为 compatibility endpoints 标注。

---

## 7. 多租户过滤审计

目标模型主路径已经普遍显式带 tenant 条件：

- `OrganizationRepository` 使用 UUID `tenant_id`。
- `AssetRepository` 使用 UUID `tenant_id`。
- `DeviceRepository` 在 identity/component/binding/list 查询中使用 tenant 条件。
- `TelemetryRepository` 写入和查询均解析 tenant，并在 SQL 中使用 `tenant_id`。
- `EventRepository`、`AlertRepository`、`GeofenceRepository`、`UnknownDeviceRepository` 均按 tenant scope 查询。

保留风险：

- 部分 wrapper 仍接受 `tenantID string`，内部再解析 UUID。这是兼容层，不是最终接口形态。
- `/users` handler 的租户判断已封装为 `userBelongsToTenant`，优先按 `TenantUUID` 比较；
  slug fallback 仅作为过渡兼容，后续可在 API contract 完成后移除。

---

## 8. 进入 `000019` 前置清单

在设计 `000019_drop_legacy_mvp_tables` 前，必须满足：

- [x] `UserRepository.Create/Update/Delete` 已切到 `accounts`。
- [x] `RoleRepository.Create/List/GetByID` 已切到目标 tenant UUID 字段。
- [x] `RoleRepository.GetUserPermissions` 已切到 `account_roles`。
- [x] `/users` handler 的 tenant 比较统一封装为 UUID 优先比较。
- [x] API contract v1 标注当前 envelope、错误格式和 compatibility endpoints。
- [ ] 完整验证通过：`go test ./...`、`npm run test:unit`、`npm run build`、`npm run test:e2e`。
- [ ] 对旧表做最终精确扫描，确认 runtime 不再读写。
- [ ] 如存在真实历史数据，先设计离线备份/导出策略。

---

## 9. 推荐后续任务

### Task 13A：Account/Role Target Model Completion

目标：

- 把账号和角色 CRUD 从旧 `users/user_roles/roles.tenant_id` 完整切到 `accounts/account_roles/roles.tenant_uuid`。
- 保持 `/users` 和 `/roles` API 路径兼容，但内部不再写旧账号关系表。

状态：已完成。

### Task 13B：API Contract Runtime Alignment

目标：

- 将 `docs/api-contract-v1.md` 从目标草案校准为“当前实现态 + 后续目标态”。
- 明确 envelope、分页、错误格式、兼容路径命名。

状态：已完成。

### Task 13C：Draft PR Preparation

目标：

- 推送当前分支。
- 创建 Draft PR。
- 在 PR 描述中引用 `target-model-runtime-closure-v1.md` 和本文件。

建议下一步优先设计旧表删除 migration，并在空库重建验证后再决定是否进入 Draft PR。
