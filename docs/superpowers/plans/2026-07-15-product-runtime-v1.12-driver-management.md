# Product Runtime v1.12：人员与司机档案管理 MVP 实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.12：人员与司机档案管理 MVP 设计](../specs/2026-07-15-product-runtime-v1.12-driver-management-design.md)

## 1. 目标

基于既有 `persons`、`drivers` 和组织 scope，实现可实际使用的司机档案管理闭环，不提前引入 v1.13 的指派写入规则。

## 2. 约束

- 分支：`codex/product-runtime-v1.12-driver-management`。
- 文档和用户文案优先中文。
- 每个 Task 验证后独立本地提交，不推远程。
- 本地无 Go 环境，Go 格式化、测试和构建使用 Docker。
- 复用 PostgreSQL、Redis、现有 Resource Workspace，不引入新服务。
- `/drivers` 是正式 Driver 聚合接口，不新增重复 `/persons` 管理页面。
- 读取使用账号 scope、顶部全局组织范围和页面筛选交集。
- 写入要求 `person:write` 且目标资源在有效 scope。
- v1.12 的指派数据只读，新增和结束指派进入 v1.13。

## 3. 任务顺序

```text
Task 1 API 契约
  -> Task 2 Demo 权限 migration
      -> Task 3 Driver 聚合仓储
          -> Task 4 正式 Driver API
              -> Task 5 Driver Web 工作台
                  -> Task 6 E2E、Docker、版本和状态收口
```

## 4. Task 1：API 契约

更新 `docs/api-contract-v1.md`：

- `/drivers` 列表、详情、创建、更新、停用、启用、暂停。
- 统一分页、筛选、排序和错误结构。
- person/driver 聚合字段和证照状态。
- 组织 scope 读取与写入规则。
- employee_no、license_no 冲突和生命周期错误码。
- v1.12 指派摘要只读边界。

验证：`git diff --check`。

提交：

```text
docs: define driver management v1.12 contract
```

## 5. Task 2：Demo 权限 migration

新增 migration 28：

- 默认租户 operator 增加 `person:read`。
- 不授予 `person:write`。
- admin 权限集合保持完整。
- east_ops、west_ops、noscope 账号和 scope 不变。
- 不修改既有 persons、drivers、assignments UUID 和字段。

测试：

- 空库全量 migration。
- repeated runner、直接 repeated up、down/up。
- operator 精确新增和移除权限。
- 三名 Demo 司机及指派不变。

提交：

```text
feat(db): grant demo driver read access
```

## 6. Task 3：Driver 聚合仓储

新增 `internal/service/repository/driver.go`：

- Driver、DriverListFilter、DriverAssignmentSummary。
- 数据库分页、总数、keyword、组织、状态和证照状态过滤。
- allowlist 排序。
- `GetDetail` 返回当前有效指派只读摘要。
- `Create` 同事务写 person、driver、audit。
- `Update` 同事务更新 person 和 driver 档案。
- `Disable`、`Enable`、`Suspend` 状态转换。
- tenant UUID 与 AccountScope 双重边界。
- 组织必须 active 且可见。
- employee_no、license_no 冲突映射。
- 范围外和跨租户统一 Not Found。

证照状态使用纯函数覆盖 missing、expired、expiring、valid 边界日期。

集成测试使用真实 PostgreSQL，覆盖：

- 分页、筛选、排序。
- tenant、organization、none scope。
- 未归属司机可见性。
- 创建事务回滚。
- 唯一冲突。
- 组织移动范围保护。
- 生命周期转换。
- 审计完整性。
- 当前指派摘要不泄露范围外资产。

提交：

```text
feat(repository): add scoped driver management
```

## 7. Task 4：正式 Driver API

新增 Driver Handler 和路由：

```text
GET    /api/drivers
POST   /api/drivers
GET    /api/drivers/{id}
PUT    /api/drivers/{id}
DELETE /api/drivers/{id}
POST   /api/drivers/{id}/enable
POST   /api/drivers/{id}/suspend
```

要求：

- read 路由使用 `person:read`。
- write 路由使用 `person:write`。
- 解析账号授权 scope，再应用可选顶部范围请求参数。
- 组织范围通过服务端 scope 验证，不依赖 Web 选项隐藏。
- 严格 JSON 解码，拒绝未知和只读字段。
- email、日期、状态和必填字段校验。
- 稳定错误码映射。
- 响应不包含 metadata 内部扩展。

测试 Handler、路由权限、范围外详情和非法写入。

提交：

```text
feat(api): add driver management endpoints
```

## 8. Task 5：Driver Web 工作台

新增：

- `/drivers` 路由和“司机”导航。
- `DriverRecord` 等 TypeScript 类型和 API client。
- 统一 Resource Workspace。
- keyword、组织、司机状态、证照状态筛选。
- 10/20/50/100 分页。
- 详情抽屉和当前资产只读摘要。
- 创建、编辑、暂停、停用、启用。
- 写按钮按 `person:write` 和有效 scope 控制。
- 中英文文案。

组织筛选必须使用 `organizationsWithinActiveScope` 和 `resolvePageOrganizationScope`，不能越过顶部范围。

单元测试覆盖：

- tenant 管理员列表和写入口。
- organization scope 只显示有效组织选项。
- 无 scope 和无权限状态。
- URL 查询、分页和筛选。
- 抽屉、创建、编辑和生命周期。
- 长姓名、证照号、组织名不破坏布局。

提交：

```text
feat(web): add driver management workspace
```

## 9. Task 6：E2E、Docker 与状态收口

E2E：

1. admin 查看三名 Demo 司机和指派摘要。
2. east_ops 只看上海司机，west_ops 只看北京司机。
3. noscope 可登录但没有司机资源。
4. admin 创建司机、编辑档案、暂停、启用和停用。
5. organization scope + person:write 的测试角色只能在授权组织写入。
6. 跨租户、范围外组织和冲突字段拒绝。
7. 现有资产、设备、地图、轨迹、告警、组织、账号和角色回归。

完整验证：

```text
Docker Go test ./...
Web unit test
Web lint
Web build
Playwright full E2E
Docker compose demo rebuild
/ready and schema version
1280x720 Chromium developer acceptance
```

收口：

- `VERSION` 更新为 `v1.12`。
- 新增 `docs/product-runtime-v1.12-status.md`。
- 更新 `docs/README.md`。
- 明确产品负责人统一手动验收暂缓至 v1.13。
- E2E 测试数据按专用前缀清理。

提交：

```text
chore: prepare product runtime v1.12 acceptance
```

## 10. 完成标准

- 司机档案可以在 Web 完成创建、读取、编辑和生命周期操作。
- 组织 scope 在 API 和 Web 均无法绕过。
- person 与 driver 不产生孤立或半提交数据。
- 现有三名 Demo 司机和指派可用。
- 自动化、Docker 和开发者验收通过。
- 状态文档不将暂缓的产品负责人验收写为通过。
