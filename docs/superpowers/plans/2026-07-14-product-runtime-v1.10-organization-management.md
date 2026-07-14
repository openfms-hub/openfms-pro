# Product Runtime v1.10：组织管理 MVP 实施计划

## 1. 目标

在 Product Runtime v1.9 全局组织范围和车队资源工作台基础上，完成组织管理 MVP：

- 提供正式的组织管理 API。
- 提供组织树、详情和生命周期管理 Web 工作区。
- 允许租户管理员创建、编辑、停用、启用和归档组织。
- 保护根组织、租户边界、子组织、资产和账号范围引用。
- 组织变更后同步刷新全局组织范围和相关资源页面。
- 继续保持车队是 `organizations.type = fleet` 的业务视图。

设计依据：

- [Product Runtime v1.10：组织管理 MVP 设计](../specs/2026-07-14-product-runtime-v1.10-organization-management-design.md)

## 2. 实施约束

- 所有文档以中文为主要叙述语言，仅保留必要技术术语和代码标识。
- 使用分支 `codex/product-runtime-v1.10-organization-management`。
- 每个独立任务完成验证后单独本地提交。
- 本地没有 Go 环境，所有 Go 格式化、测试和构建均在 Docker 中执行。
- 不引入 Kafka、NATS、ltree、closure table 或独立组织服务。
- 不重构整套 Web 导航或迁移 UI 框架。
- 不实现组织移动、拖拽、批量操作、账号角色管理或委派式组织管理。
- 不推送远程仓库，除非用户明确要求。

## 3. 任务顺序

```text
Task 1 契约校准
  -> Task 2 组织仓储与生命周期规则
      -> Task 3 组织管理 API
          -> Task 4 全局组织范围刷新能力
              -> Task 5 Web 组织管理工作区
                  -> Task 6 Demo 组织树与集成验证
                      -> Task 7 Docker 验收、版本与状态文档
```

该顺序确保 Web 不会先依赖尚未稳定的写入契约，也避免在 Demo 数据和运行时之间反复修改字段语义。

## 4. Task 1：API 契约与领域规则校准

### 4.1 工作内容

- 更新 `docs/api-contract-v1.md` 的 Organizations 章节。
- 明确 v1.10 运行时端点：
  - `POST /api/organizations`
  - `GET /api/organizations/{id}`
  - `PUT /api/organizations/{id}`
  - `DELETE /api/organizations/{id}`
- 明确创建和更新字段、详情统计字段和稳定错误码。
- 明确 `DELETE` 表示归档，不物理删除。
- 明确 `organization:write + tenant scope` 写权限。
- 明确 `/api/organization-scope` 只返回活动业务范围，组织管理列表可查询非活动状态。
- 保持 `/api/fleets` 为兼容接口，不扩展新功能。

### 4.2 验收标准

- API 契约与设计文档一致。
- 文档不把目标能力误写成已完成运行时。
- 不包含运行时代码改动。

### 4.3 验证

```bash
git diff --check
```

### 4.4 建议提交

```text
docs: align organization management v1.10 contract
```

## 5. Task 2：组织仓储与生命周期规则

### 5.1 数据结构补齐

扩展 `repository.Organization`，使其与现有表字段保持一致：

- `SortOrder`
- 必要的 `Metadata`，只有运行时确实需要时才引入

避免为了“完整映射”读取当前功能不需要的大型 JSON 字段。

### 5.2 仓储接口

将 Fleet 专用写入能力收敛到通用组织仓储，建议增加：

```go
ListManagement(ctx, tenantID, filter, scope)
GetDetail(ctx, tenantID, organizationID, scope)
CreateOrganization(ctx, input)
UpdateOrganization(ctx, input)
ArchiveOrganization(ctx, tenantID, organizationID)
```

组织详情返回：

- 组织本身。
- 上级组织名称。
- 直接子组织数量。
- 后代数量。
- 直属未归档资产数量。
- 有效账号组织范围引用数量。

### 5.3 列表查询

- 租户范围账号可按状态查询当前租户的 `active`、`inactive`、`archived` 组织。
- 组织范围账号只读取其有效活动子树。
- 支持现有分页、关键字、类型、状态、父组织、子树和排序契约。
- 查询在仓储层分页，不把整个租户组织集合加载后再分页。
- 列表和总数查询使用同一筛选条件。

### 5.4 创建规则

- 在事务中读取并校验父组织。
- 父组织必须属于当前租户且为 `active`。
- 生成 UUID、`path`、`depth` 和时间戳。
- `code` 创建后不可修改。
- 映射租户内唯一键冲突为领域冲突。

### 5.5 更新规则

- 允许更新 `name`、`type` 和 `active/inactive` 状态。
- 不接受 `code`、`parent_id`、`path`、`depth` 和 `tenant_id` 更新。
- 根组织不可更新。
- 停用前检查活动子组织、直属未归档资产和有效账号范围引用。
- 启用前检查父组织为 `active`。
- 已归档组织不可通过普通更新恢复。

### 5.6 归档规则

- 根组织不可归档。
- 存在未归档子组织时拒绝。
- 存在直属未归档资产或有效账号范围引用时拒绝。
- 使用事务完成依赖检查与状态更新。
- 更新状态为 `archived`，不物理删除。

### 5.7 Fleet 兼容

- `CreateFleet`、`UpdateFleet` 和 `DeleteFleet` 可在不破坏旧接口的前提下调用通用组织方法。
- 不在本任务直接移除 `FleetRepository`。
- 增加回归测试，确保旧 `/api/fleets` 数据仍来自 `organizations(type=fleet)`。

### 5.8 测试

- 正常创建与路径深度计算。
- 跨租户父组织拒绝。
- 重复编码冲突。
- 根组织保护。
- 停用依赖检查。
- 启用时父组织检查。
- 归档子组织、资产和账号范围引用检查。
- 归档记录仍存在但不进入活动范围。
- 管理列表支持非活动状态和分页。

### 5.9 Docker 验证

```bash
docker run --rm \
  --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  sh -c '/usr/local/go/bin/gofmt -w internal/service/repository/organization.go internal/service/repository/organization_test.go && /usr/local/go/bin/go test ./internal/service/repository -run "TestOrganization" -count=1'
```

### 5.10 建议提交

```text
feat(repository): add organization lifecycle management
```

## 6. Task 3：组织管理 API

### 6.1 Handler 重构

- 将组织列表 Handler 从 `organization_scope.go` 移至独立 `organization.go`，保持文件职责清晰。
- 保留 `OrganizationScopeHandler` 专注于业务范围摘要。
- `OrganizationHandler` 负责列表、创建、详情、更新和归档。

### 6.2 路由

```text
GET    /api/organizations
POST   /api/organizations
GET    /api/organizations/{id}
PUT    /api/organizations/{id}
DELETE /api/organizations/{id}
```

路由权限：

- 读取：`organization:read`
- 写入：`organization:write`
- Handler 内继续校验 `has_tenant_scope`

### 6.3 请求校验

- 名称去除首尾空格后为 1 至 128 字符。
- 编码长度 2 至 64，只允许字母、数字、连字符和下划线。
- 类型必须命中固定 allowlist。
- 创建状态固定为 `active`，不接受客户端创建归档组织。
- 更新使用完整的可编辑字段 `name + type + status`。
- 拒绝请求体中的受保护字段或明确忽略并通过响应返回真值；优先选择拒绝，避免客户端误判。

### 6.4 错误映射

- `organization.invalid_name`
- `organization.invalid_code`
- `organization.invalid_type`
- `organization.invalid_status`
- `organization.tenant_scope_required`
- `organization.not_found`
- `organization.code_conflict`
- `organization.root_protected`
- `organization.parent_inactive`
- `organization.has_active_children`
- `organization.has_children`
- `organization.in_use`
- `scope.out_of_scope`

### 6.5 Handler 测试

- 创建、详情、更新、停用、启用和归档成功路径。
- 缺少读取或写入权限。
- 组织范围账号写入被拒绝。
- 跨租户组织不可见。
- 非法字段和重复编码错误。
- 根组织和依赖保护。
- 统一响应 envelope 与 `request_id`。

### 6.6 Docker 验证

```bash
docker run --rm \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  sh -c '/usr/local/go/bin/gofmt -w internal/api/handler/organization.go internal/api/handler/organization_test.go internal/api/router/router.go && /usr/local/go/bin/go test ./internal/api/handler ./internal/api/router -run "TestOrganization" -count=1'
```

### 6.7 建议提交

```text
feat(api): add organization management endpoints
```

## 7. Task 4：Web 全局组织范围刷新能力

### 7.1 工作内容

- 扩展 `OrganizationScopeProvider`，提供显式 `reloadScope()`。
- 组织范围重新加载后重新校验持久化的 `activeScope`。
- 当前组织停用或归档后，按以下顺序回退：
  1. tenant scope；
  2. 有效可见组织根；
  3. `none`。
- 避免并发刷新覆盖较新的范围结果。
- 保持现有 `useOrganizationScope()` 调用方兼容。

### 7.2 测试

- 创建组织后可重新加载并出现在范围选项中。
- 当前组织失效后正确回退。
- 租户权限失效后不能继续使用持久化 tenant scope。
- 重新加载失败时保留明确错误状态，不静默放权。
- 资产、告警和车队页面继续复用共享范围。

### 7.3 验证

```bash
cd web
npm run test:unit -- --run src/test/hooks/useOrganizationScope.test.ts src/test/components/Layout.test.tsx
npm run lint
npm run build
```

### 7.4 建议提交

```text
feat(web): support organization scope refresh
```

## 8. Task 5：Web 组织管理工作区

### 8.1 API Client 与类型

新增或补齐：

- `getOrganizationsPage`
- `getOrganizationDetail`
- `createOrganization`
- `updateOrganization`
- `archiveOrganization`
- `OrganizationListItem`
- `OrganizationDetail`
- `OrganizationInput`

旧 Fleet client 保持兼容。

### 8.2 导航与路由

- 新增 `/organizations` 页面。
- 侧边栏增加“组织管理”。
- 使用已有图标体系，不引入新图标库。
- 当前单层侧边栏保持不变。

### 8.3 页面结构

- 页面标题和总数。
- 左侧组织树：稳定宽度、搜索、展开和选中状态。
- 右侧组织详情和直接子组织列表。
- 当前组织 ID 保存到 URL。
- 顶部全局组织范围决定树的最大可见范围。
- 桌面端优先，窄屏只保证基础可用，不进行深度移动适配。

### 8.4 组织树工具

建议新增纯函数：

- `buildOrganizationTree`
- `filterOrganizationTree`
- `organizationAncestorIds`
- `flattenVisibleOrganizationTree`

要求：

- 使用 `id + parent_id` 构建树。
- 输入顺序不影响树结构。
- 孤立节点可显示为当前范围根，不导致页面崩溃。
- 搜索结果保留祖先链。
- 不解析 `path` 推断父子关系。

### 8.5 表单与操作

- 创建下级组织：父组织只读，输入名称、编码和类型。
- 编辑组织：名称、类型、状态。
- 停用与归档必须二次确认。
- 根组织隐藏受保护操作。
- 组织范围账号或缺少写权限时显示只读工作区。
- 保存成功后调用 `reloadScope()` 并刷新列表与详情。
- 错误码映射为可理解的中文和英文提示。

### 8.6 详情与快捷入口

- 显示上级组织、路径、层级和时间。
- 显示直接子组织、后代、直属资产和账号范围引用数量。
- 提供按当前组织子树查看资产的入口。
- `fleet` 类型组织提供前往车队页的入口。

### 8.7 Web 测试

- 树构建、搜索和祖先链。
- URL 选中状态。
- 创建、编辑、停用、启用和归档。
- 根组织和只读账号操作边界。
- API 错误提示。
- 写成功后范围刷新。
- 加载、空数据、错误、无范围和无权限状态。
- 车队与资产页面回归。

### 8.8 验证

```bash
cd web
npm run test:unit -- --run src/test/pages/Organizations.test.tsx src/test/hooks/useOrganizationScope.test.ts
npm run test:unit
npm run lint
npm run build
```

### 8.9 建议提交

```text
feat(web): add organization management workspace
```

## 9. Task 6：Demo 组织树与集成验证

### 9.1 Migration

新增独立 migration，不修改已发布 migration：

```text
OpenFMS Demo
├── 上海城市配送车队
│   └── 浦东运营部
└── 北京干线运输车队
    └── 顺义运营部
```

要求：

- 固定 UUID、编码和时间语义。
- `ON CONFLICT` 或等价方式保证重复执行稳定。
- 不改变既有车队 UUID 和资产归属。
- 增加一个无依赖测试组织，供停用和归档手动验收。
- down migration 只删除本 migration 创建且未被用户修改引用的 Demo 组织；测试数据库中验证回滚。

### 9.2 集成测试

- migration up 后三层组织存在。
- repeated up 不重复。
- down/up 可恢复。
- 新组织出现在 `/organization-scope` 和 `/organizations` 的正确位置。
- `fleet` 类型创建后车队页可见。
- 组织停用后业务范围刷新。

### 9.3 Docker 验证

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker compose -f deploy/docker-compose.yml --profile demo ps
```

### 9.4 建议提交

```text
test: add organization management demo hierarchy
```

## 10. Task 7：完整回归、Docker 验收与状态文档

### 10.1 自动化验证

- 完整 Go Docker 测试。
- 完整 Web 单元测试。
- Web Lint。
- Web 生产构建。
- 相关 E2E 测试。
- `git diff --check`。

```bash
docker run --rm \
  --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  /usr/local/go/bin/go test ./... -count=1

cd web
npm run test:unit
npm run lint
npm run build
```

### 10.2 开发者 Docker 验收

- 登录和 `v1.10` 版本显示。
- 三层组织树。
- 创建下级组织。
- 编辑名称和类型。
- 停用与重新启用无依赖组织。
- 根组织保护。
- 有子组织、资产或账号范围引用时归档被拒绝。
- 创建 `fleet` 后车队页可见。
- 组织变更后顶部范围选择器同步刷新。
- 从组织详情进入正确筛选的资产页。
- 现有资产、设备、告警、地图、轨迹、围栏和未知设备页面回归。

### 10.3 版本和文档

- 自动化测试、Docker 运行时和开发者验收完成后更新 `VERSION` 为 `v1.10`。
- 新增 `docs/product-runtime-v1.10-status.md`。
- 更新 `docs/README.md`。
- 产品负责人手动验收前，状态必须写为“待产品负责人验收”。
- 不将未实际执行的浏览器验收写为通过。

### 10.4 建议提交

```text
chore: prepare product runtime v1.10 acceptance
```

产品负责人验收通过后单独提交：

```text
docs: record product runtime v1.10 acceptance
```

## 11. 手动验收清单

- 左上角显示 `v1.10`。
- 顶部全局组织范围保持正常。
- 组织管理页显示根组织、两个车队和下级运营部。
- 组织树搜索名称和编码正常。
- 创建下级组织后无需整页刷新即可出现。
- 创建重复编码时显示明确冲突提示。
- 编辑组织名称后顶部选择器和页面筛选同步更新。
- 无依赖组织可以停用、启用和归档。
- 根组织不能编辑、停用或归档。
- 有依赖组织的停用或归档显示具体阻断原因。
- 组织范围账号只能查看授权子树，不能修改组织结构。
- 新建车队类型组织出现在车队页。
- “查看资产”进入正确组织范围的资产列表。
- 现有主要页面无白屏或明显回归。

## 12. 主要风险与控制

### 12.1 业务范围与管理列表混淆

风险：为了显示非活动组织，把它们错误加入 `/organization-scope`。

控制：业务范围端点继续只返回活动组织；管理列表由仓储层按权限查询。

### 12.2 停用导致账号失去范围

风险：停用被账号直接引用的组织后，账号突然失去业务可见性。

控制：v1.10 对有效账号范围引用返回 `organization.in_use`，不允许停用。

### 12.3 归档造成资源孤立

风险：组织归档后资产或子组织仍引用该组织。

控制：归档前检查未归档子组织、直属未归档资产和账号范围引用。

### 12.4 两套 Fleet 写逻辑漂移

风险：`/api/fleets` 与 `/api/organizations` 对相同记录执行不同规则。

控制：Fleet 兼容仓储逐步调用通用组织生命周期方法，并增加兼容回归测试。

### 12.5 状态刷新产生过期范围

风险：组织停用后 Web 仍保留旧顶部范围。

控制：所有组织写操作完成后统一调用 `reloadScope()` 并重新校验持久化状态。

## 13. 完成定义

Product Runtime v1.10 完成需要同时满足：

- Task 1 至 Task 7 全部完成并分别提交。
- API、仓储、Web 和 Demo 行为符合已确认设计。
- 自动化测试全部通过。
- Docker Demo 正常运行。
- 开发者完成实际手动验收。
- 产品负责人完成手动验收。
- 状态文档准确记录结果和已知非阻断项。

在这些条件满足前，不应将 v1.10 标记为“已完成”。
