# OpenFMS Legacy Cleanup Readiness v1

**日期:** 2026-07-06  
**分支:** `codex-code-migration-v1`  
**状态:** 合并前审计文档；不执行旧表删除，不修改代码行为。

---

## 1. 结论

当前分支已经完成目标数据模型 runtime 切换，但还不建议立即设计或执行
`000019_drop_legacy_mvp_tables`。

审计结论：

- 车辆、车队、设备、telemetry、告警、围栏、未知设备治理的主路径已经切到目标表。
- 后端业务 SQL 没有发现对旧 `vehicles`、`fleets`、旧 `telemetry`、`legacy_devices`、
  `legacy_alerts`、`legacy_geofences` 的直接读写。
- 账号/角色域仍存在旧表兼容残留：`users`、`user_roles`、`roles.tenant_id`。
- API contract v1 与当前 runtime envelope 仍有差异，需要后续统一“实现态”和“目标态”。

因此，`000019` 的前置任务不是直接删除旧表，而是先完成账号/角色域目标化和 API contract 校准。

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
| `users` | 仍有写入/更新/删除 | `internal/service/repository/user.go` | 暂不能删除 |
| `user_roles` | 权限读取仍依赖 | `internal/service/repository/role.go` | 暂不能删除 |
| `roles.tenant_id` | 角色列表/创建仍使用旧 tenant 字段 | `internal/service/repository/role.go` | 需要目标化 |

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

## 5. 账号与角色域残留

账号读取已经部分目标化：

- `GetByUsername`
- `GetByID`
- `List`

这些方法读取 `accounts` 并 join `tenants`。

仍需目标化：

| 文件 | 当前行为 | 目标行为 |
|---|---|---|
| `internal/service/repository/user.go` | `Create` 写 `users` | 写 `accounts`，使用 UUID `tenant_id` |
| `internal/service/repository/user.go` | `Update` 更新 `users` | 更新 `accounts` |
| `internal/service/repository/user.go` | `Delete` 删除 `users` | P0 建议将 `accounts.status='disabled'`，不物理删除 |
| `internal/service/repository/role.go` | `Create/List/GetByID` 使用 `roles.tenant_id` | 使用 `roles.tenant_uuid` 或统一为目标 `tenant_id UUID` |
| `internal/service/repository/role.go` | `GetUserPermissions` join `user_roles` | join `account_roles` |
| `internal/api/handler/user_role.go` | handler 仍暴露 `/users` 业务路径 | 路径可保留，内部应全部读写 `accounts` |

建议将这部分作为下一项代码任务单独执行，避免和 `000019` cleanup 混在一起。

---

## 6. API Contract 差异

`docs/api-contract-v1.md` 是目标契约草案；当前 runtime 实现仍使用统一 envelope：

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

目标契约中部分示例仍是裸对象或 `{ error, message, details }` 风格。合并前无需立即改 runtime，
但需要在下一轮 contract 校准中明确：

- P0 是否统一保留 `{ data, request_id }` envelope。
- 分页列表是否升级为 `{ data, page, page_size, total, request_id }`。
- 错误体是否继续使用 nested `error.code/error.message`。
- `/users` 是否在文档中改称 account compatibility API。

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
- `RoleRepository` 仍以旧 `roles.tenant_id` 查询，且 permissions 仍通过 `user_roles` 推导。
- `UserHandler.Get/Update/Delete` 依赖 `user.TenantID == claims.TenantID` 比较；当 `claims.TenantID`
  是 UUID 而 `user.TenantID` 是 slug 时可能误判。当前 `GetByID/List` 返回 slug 和 UUID 两个字段，
  后续账号域目标化时应统一比较 UUID。

---

## 8. 进入 `000019` 前置清单

在设计 `000019_drop_legacy_mvp_tables` 前，必须满足：

- [ ] `UserRepository.Create/Update/Delete` 已切到 `accounts`。
- [ ] `RoleRepository.Create/List/GetByID` 已切到目标 tenant UUID 字段。
- [ ] `RoleRepository.GetUserPermissions` 已切到 `account_roles`。
- [ ] `/users` handler 的 tenant 比较统一为 UUID。
- [ ] API contract v1 标注当前 envelope，或 runtime 调整到目标 envelope。
- [ ] 完整验证通过：`go test ./...`、`npm run test:unit`、`npm run build`、`npm run test:e2e`。
- [ ] 对旧表做最终精确扫描，确认 runtime 不再读写。
- [ ] 如存在真实历史数据，先设计离线备份/导出策略。

---

## 9. 推荐后续任务

### Task 13A：Account/Role Target Model Completion

目标：

- 把账号和角色 CRUD 从旧 `users/user_roles/roles.tenant_id` 完整切到 `accounts/account_roles/roles.tenant_uuid`。
- 保持 `/users` 和 `/roles` API 路径兼容，但内部不再写旧账号关系表。

### Task 13B：API Contract Runtime Alignment

目标：

- 将 `docs/api-contract-v1.md` 从目标草案校准为“当前实现态 + 后续目标态”。
- 明确 envelope、分页、错误格式、兼容路径命名。

### Task 13C：Draft PR Preparation

目标：

- 推送当前分支。
- 创建 Draft PR。
- 在 PR 描述中引用 `target-model-runtime-closure-v1.md` 和本文件。

建议优先做 Task 13A，再评估是否已经足够安全进入 Draft PR。
