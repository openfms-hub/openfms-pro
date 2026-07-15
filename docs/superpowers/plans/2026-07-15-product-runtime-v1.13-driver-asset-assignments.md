# Product Runtime v1.13 司机与资产指派实施计划

日期：2026-07-15

## 1. 目标

在 v1.12 Driver 聚合资源上完成司机与资产指派的历史查询、创建、结束、冲突保护和双向运营上下文。实现继续使用单体 Go API、PostgreSQL/TimescaleDB 和现有 React Resource Workspace，不引入额外基础设施。

## 2. 已确认边界

- 指派区间统一为 `[effective_from, effective_to)`。
- 状态由时间派生，不新增 status 列。
- 同一司机的指派不可重叠，同一资产的指派也不可重叠。
- primary、temporary、shift 均遵循相同冲突规则。
- 读取要求 `person:read + vehicle:read`。
- 写入要求 `person:write + vehicle:write`。
- 指派可见性要求司机和资产同时在有效 scope 内。
- 不提供普通 PUT/DELETE；历史通过结束原指派并创建新指派修正。
- 不新增侧栏工作台，能力进入司机抽屉和资产详情。
- 不建设排班、考勤、多人岗位或自动识别司机。

## 3. Task 1：冻结 API 契约

### 文件

- 修改 `docs/api-contract-v1.md`
- 测试文档内部端点、字段、权限和错误码一致性

### 内容

新增 v1.13 Driver Assignment 章节：

```text
GET  /driver-asset-assignments
POST /driver-asset-assignments
GET  /driver-asset-assignments/{id}
POST /driver-asset-assignments/{id}/end
```

列表参数：

- page、page_size。
- driver_id、asset_id、organization_id。
- assignment_type、status。
- from、to。
- sort。

明确：

- 创建、结束请求与响应 JSON。
- 半开区间、派生状态和时间窗相交语义。
- 权限组合与 scope。
- 冲突、无效时间、已结束和状态错误码。
- `/drivers?driver_id=` Web 上下文与 Driver 列表精确过滤。

### 验证

- 文档路径和权限与计划一致。
- 所有示例使用 tenant UUID、driver UUID、asset UUID，不使用内部占位编码作为真实 UUID。

### 提交

```text
docs: define driver assignment v1.13 contract
```

## 4. Task 2：Migration 29 时间冲突约束

### 文件

- 新增 `migrations/000029_driver_assignment_intervals.up.sql`
- 新增 `migrations/000029_driver_assignment_intervals.down.sql`
- 修改 `internal/infra/db/demo_seed_integration_test.go`
- 新增或扩展 migration 隔离验证脚本/测试

### Up

1. `CREATE EXTENSION IF NOT EXISTS btree_gist`。
2. 在建立约束前显式检测 driver 重叠和 asset 重叠；存在时抛出可识别异常。
3. 建立：
   - `driver_assignments_no_driver_overlap`
   - `driver_assignments_no_asset_overlap`
4. 增加 `(tenant_id, effective_from DESC)` 和必要的 open interval 辅助索引。

约束使用：

```sql
tstzrange(
  effective_from,
  COALESCE(effective_to, 'infinity'::timestamptz),
  '[)'
)
```

### Down

- 移除两个排他约束。
- 移除本版本辅助索引。
- 不删除 `btree_gist` 扩展。

### 验证

- 在 PostgreSQL/TimescaleDB 隔离库执行全量 migration 至 29。
- repeated up 不重复创建对象。
- down/up 可恢复。
- 三条固定 Demo 指派 UUID、时间和值不变。
- 相邻区间创建成功。
- 同司机重叠返回 exclusion violation。
- 同资产重叠返回 exclusion violation。
- 不同司机和不同资产的重叠区间允许。

### 提交

```text
feat(db): enforce driver assignment intervals
```

## 5. Task 3：指派仓储与事务

### 文件

- 新增 `internal/service/repository/driver_assignment.go`
- 新增 `internal/service/repository/driver_assignment_management_integration_test.go`
- 修改 `internal/service/repository/repositories.go`
- 修改 `internal/service/repository/errors.go`
- 修改 `internal/service/repository/driver.go`

### 模型

```go
type DriverAssignment struct {
    ID, TenantID uuid.UUID
    DriverID, PersonID uuid.UUID
    DriverName, EmployeeNo string
    DriverOrgID *uuid.UUID
    DriverOrgName string
    AssetID uuid.UUID
    AssetCode, AssetName string
    AssetOrgID *uuid.UUID
    AssetOrgName string
    AssignmentType string
    Status string
    EffectiveFrom time.Time
    EffectiveTo *time.Time
    CreatedAt, UpdatedAt time.Time
}
```

Filter：

```go
Page
DriverID
AssetID
OrganizationID
AssignmentType
Status
From
To
Sort
```

### 方法

```go
ListManagement
GetDetail
Create
End
```

### Scope SQL

- driver 使用 person.org_id。
- asset 使用 asset.org_id，或既有 AccountScope direct AssetIDs。
- tenant scope 放行租户内归属和未归属资源。
- organization scope 要求两侧 org_id 均在 OrganizationIDs。
- no scope 返回空分页或 not found。
- organization_id 页面筛选要求两侧组织均位于选中组织子树。

### 创建事务

- 验证 assignment_type 和时间。
- 锁定 driver/person、asset。
- 验证 active person/driver/asset 和非 retired asset。
- 验证两侧 scope。
- 插入 assignment。
- 按排他约束名称映射：
  - `ErrAssignmentDriverTimeConflict`
  - `ErrAssignmentAssetTimeConflict`
- 写 `assignment.created` 审计。

### 结束事务

- 锁定 assignment、driver/person、asset。
- 重新验证 scope。
- 未传 effective_to 时使用服务端 now。
- 验证新结束时间晚于 effective_from，且早于既有 effective_to。
- 已经结束的历史区间返回 `ErrAssignmentAlreadyEnded`。
- 更新 effective_to 和 updated_at。
- 写 `assignment.ended` 审计。

### Driver 精确上下文

扩展 `DriverListFilter.DriverID`，用于 `/drivers?driver_id=` 精确加载并打开抽屉；仍执行 tenant 和 scope。

### 集成测试

- current/upcoming/ended 派生边界。
- 时间窗相交。
- driver_id、asset_id、组织、类型、状态、排序、分页。
- tenant/org/none scope，两侧范围交集。
- 未归属资源语义。
- driver/person/asset 状态保护。
- 创建、结束、重复结束。
- 同司机和同资产冲突映射。
- 相邻区间允许。
- 并发创建最终只有一条成功。
- 审计 before/after。

### 提交

```text
feat(repository): add scoped driver assignments
```

## 6. Task 4：正式 Assignment API

### 文件

- 新增 `internal/api/handler/driver_assignment.go`
- 新增 `internal/api/handler/driver_assignment_test.go`
- 修改 `internal/api/handler/driver.go`
- 修改 `internal/api/router/router.go`
- 修改 `internal/api/router/router_test.go`

### 路由

```text
GET  /api/driver-asset-assignments
POST /api/driver-asset-assignments
GET  /api/driver-asset-assignments/{id}
POST /api/driver-asset-assignments/{id}/end
```

### Handler

- 使用严格 JSON，拒绝未知字段和多个 JSON 对象。
- UUID、RFC3339、status、assignment_type、sort 白名单校验。
- from/to 要求完整且 `to > from`。
- 创建返回 201。
- 结束返回 200 和更新后的详情，便于 Web 立即刷新上下文。
- Driver 列表解析可选 driver_id。

### 权限

- GET 同时挂 `person:read`、`vehicle:read`。
- POST/End 同时挂 `person:write`、`vehicle:write`。

### 错误映射

- 400：invalid_type、invalid_time、invalid filter/sort。
- 403：scope.out_of_scope。
- 404：assignment.not_found。
- 409：driver/asset inactive、driver/asset conflict、already_ended。
- 500：未知数据库错误。

### 测试

- 列表参数传递和分页 envelope。
- date/time 和严格 JSON。
- 权限组合逐项缺失时 403。
- scope、冲突、状态错误码。
- 返回 status 和时间字段格式。

### 提交

```text
feat(api): add driver assignment endpoints
```

## 7. Task 5：Web 指派运营上下文

### 文件

- 修改 `web/src/types/index.ts`
- 修改 `web/src/api/client.ts`
- 修改 `web/src/pages/Drivers.tsx`
- 修改 `web/src/pages/AssetDetail.tsx`
- 修改 `web/src/i18n/index.ts`
- 修改 `web/src/App.css`
- 修改 `web/src/test/pages/Drivers.test.tsx`
- 修改 `web/src/test/pages/AssetDetail.test.tsx`
- 扩展 API client 测试

### Driver 类型与 API

- DriverAssignmentRecord。
- DriverAssignmentCreateInput。
- DriverAssignmentEndInput。
- getDriverAssignmentsPage。
- getDriverAssignment。
- createDriverAssignment。
- endDriverAssignment。

### 司机工作台

- 支持 URL `driver_id`，精确加载并自动打开抽屉。
- 当前资产行增加 `/assets/{id}` 链接。
- 抽屉加载最近指派历史。
- 有 person:write + vehicle:write 时显示“指派资产”和“结束指派”。
- 资产选择只加载当前全局组织范围内 active、非 retired 资产。
- 创建弹窗包含资产、类型、开始、可选结束时间。
- 时间输入转换为 RFC3339，按浏览器本地时间展示。
- 弹窗 max-height、内部滚动和 sticky actions。
- 成功后刷新 Driver 详情和指派历史。

### 资产详情

- 有 person:read 时加载 asset_id 指派。
- 显示当前司机和最近历史。
- 司机链接到 `/drivers?driver_id=<id>`。
- 无当前司机显示明确空状态。
- 无 person:read 时不发请求、不展示区块。

### 测试

- driver_id URL 自动打开抽屉。
- 历史状态、时间和资产链接。
- 创建和结束请求结构。
- 双写权限缺一不可。
- 顶部组织范围传入资产候选与指派列表。
- AssetDetail 当前司机、历史、互链和权限隐藏。
- 长姓名、工号、资产编码不溢出。

### 提交

```text
feat(web): add driver assignment operations
```

## 8. Task 6：v1.13 收口与验收

### 文件

- 新增 `web/e2e/20-driver-asset-assignments.spec.ts`
- 修改旧版本号 E2E 断言
- 修改 `VERSION` 为 `v1.13`
- 新增 `docs/product-runtime-v1.13-status.md`
- 修改 `docs/README.md`

### E2E

1. admin 打开司机抽屉，查看固定当前资产和历史。
2. admin 创建临时测试司机，给可见资产创建相邻的未来指派。
3. 验证同司机和同资产重叠分别返回 409。
4. 结束指派并在司机和资产上下文看到 ended。
5. east_ops 只能看上海指派，且无写按钮。
6. west_ops 只能看北京指派。
7. noscope 无指派资源。
8. 司机到资产、资产到司机链接可达。

E2E 优先使用现有固定资产，避免创建无必要的资产。测试时间使用足够远的未来区间，避免干扰固定当前指派；若固定资产存在 open-ended 指派，则先创建独立测试资产或在隔离测试租户中完成冲突 API 用例，不修改 Demo 主指派。

### 全量验证

- Migration 29 全量、重复 up、down/up。
- Docker `go test ./... -count=1`。
- Web 全量单元测试。
- Web Lint 和 production build。
- 完整 Playwright。
- Docker rebuild 和 `/ready`。
- schema 29、固定 Demo 数据、权限和版本检查。
- 1280×720 Chromium 司机抽屉、指派弹窗、资产详情截图。
- 控制台 error 断言。

### 清理

- 删除 `E2E-ASG-*` 指派与关联审计。
- 删除测试专用人员/司机/资产（若创建）。
- 固定 Demo 恢复为 3 名司机和 3 条主指派。

### 状态文档

准确记录：

- 实现范围。
- 测试数量和结果。
- Docker schema 与健康状态。
- 开发者验收方式。
- 产品负责人 v1.11-v1.13 统一验收仍待执行。
- 已知非阻断项与 v1.14 边界。

### 提交

```text
chore: prepare product runtime v1.13 acceptance
```

## 9. 提交与分支策略

- 当前分支：`codex/product-runtime-v1.13-driver-asset-assignments`。
- 每个 Task 单独本地提交。
- 每个 Task 提交前执行对应定向测试。
- Task 6 完成全部回归后，快进合并本地 `main`。
- 不推送远程，等待用户统一验收和后续指令。

## 10. 完成定义

v1.13 只有同时满足以下条件才算完成：

- PostgreSQL 能在并发下阻止同司机或同资产重叠指派。
- API 不能绕过权限、scope 和状态保护。
- admin 可从司机工作台创建、查看和结束指派。
- 资产详情可查看当前司机和历史，并与司机抽屉互链。
- east_ops、west_ops、noscope 行为符合授权边界。
- 自动化、Docker、开发者真实 Chromium 验收全部通过。
- E2E 数据已清理，状态文档与运行时一致。
