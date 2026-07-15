# Product Runtime v1.17：平台布局与组织树工作台基础实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.17：平台布局与组织树工作台基础设计](../specs/2026-07-15-product-runtime-v1.17-platform-layout-organization-tree-design.md)

## 1. 分支

```text
codex/product-runtime-v1.17-platform-layout-org-tree
```

v1.17 从已合并 v1.16 的 `main` 新建分支。

## 2. 主线

v1.17 聚焦 Web 平台骨架和组织树体验：

- 固定“左侧功能导航 + 顶部运营上下文 + 右侧内容区”的布局语义。
- 将顶部全局组织范围选择器升级为树形选择。
- 抽取可复用组织树组件。
- 资产列表作为第一个页面内组织树筛选样板。
- 保持已有 organization scope、RBAC 和 Resource Workspace 语义不变。

## 3. 范围

做：

- 新增 `OrganizationTree` 轻量组件。
- 新增 `GlobalOrganizationScopePicker`。
- 顶部 `context-bar` 使用树形组织范围选择。
- 资产列表接入页面内组织树筛选。
- 必要 i18n、样式、单元测试、E2E。
- 更新 `VERSION` 为 `v1.17`。
- 新增 v1.17 状态文档。

不做：

- 不引入新 UI 框架。
- 不做全局资产/设备搜索完整实现。
- 不一次性改造所有资源页。
- 不做可拖拽布局。
- 不新增后端表结构。
- 不新增权限。
- 不引入复杂基础设施。

## 4. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-15-product-runtime-v1.17-platform-layout-organization-tree-design.md`
- `docs/superpowers/plans/2026-07-15-product-runtime-v1.17-platform-layout-organization-tree.md`

工作：

1. 明确 v1.17 主线和不做范围。
2. 明确全局组织范围树和页面内组织树筛选关系。
3. 明确资产列表作为样板页。
4. 拆分后续任务。

验证：

- 文档中文为主。
- 不进入运行时代码。

提交：

```text
docs: plan platform layout organization tree v1.17
```

## 5. Task 1：组织树组件基础

文件：

- `web/src/components/organization/OrganizationTree.tsx`
- `web/src/components/organization/index.ts`
- `web/src/test/components/organization/OrganizationTree.test.tsx`
- `web/src/App.css`
- `web/src/i18n/index.ts`

工作：

1. 抽取组织树组件，复用 `utils/organizationTree.ts`。
2. 支持展开、折叠、搜索、当前选中。
3. 支持 tenant-wide 选项。
4. 支持 compact/panel 两种基本显示密度。
5. 空状态和搜索无结果状态明确。

测试：

- 渲染树形层级。
- 展开/折叠子节点。
- 搜索组织名称或编码。
- 选择组织触发回调。
- tenant-wide 选项触发回调。

提交：

```text
feat(web): add reusable organization tree
```

## 6. Task 2：顶部全局组织范围树形选择

文件：

- `web/src/components/organization/GlobalOrganizationScopePicker.tsx`
- `web/src/components/Layout.tsx`
- `web/src/test/components/Layout.test.tsx`
- `web/src/App.css`
- `web/src/i18n/index.ts`

工作：

1. 将 `Layout` 中普通 select 替换为树形组织范围选择器。
2. 保持 `activeScope` 和 localStorage 兼容。
3. tenant scope 用户可选择全租户范围。
4. organization scope 用户只能选择可见组织。
5. no-scope 显示不可用状态。
6. 点击外部或选择后关闭面板。

测试：

- admin 看到 tenant-wide 和组织树。
- 选择组织后调用 `setActiveScope` 并刷新页面上下文。
- no-scope 显示不可用状态。
- 原有版本号和导航测试继续通过。

提交：

```text
feat(web): use organization tree for global scope
```

## 7. Task 3：资产页页面内组织树筛选样板

文件：

- `web/src/pages/Vehicles.tsx`
- `web/src/test/pages/Vehicles.test.tsx`
- `web/src/App.css`
- `web/src/i18n/index.ts`

工作：

1. 将资产列表的组织 select 替换为页面内组织树筛选。
2. 页面内组织树只使用 `organizationsWithinActiveScope` 的结果。
3. 选择组织写入 `organization_id` query。
4. 清除组织筛选删除 `organization_id` query。
5. Reset 筛选只清除页面内筛选，不改变顶部全局组织范围。
6. 越界组织仍显示 `scope.out_of_scope`。

测试：

- 选择页面内组织后，请求携带 `organization_id`。
- Reset 后清除页面内组织筛选。
- organization scope 下页面内组织树只能展示子集。
- 越界 query 显示 out-of-scope。

提交：

```text
feat(web): add organization tree filter to asset workspace
```

## 8. Task 4：E2E、版本和验收收口

文件：

- `web/e2e/23-platform-layout-organization-tree.spec.ts`
- `VERSION`
- `docs/product-runtime-v1.17-status.md`
- `docs/testing.md`

工作：

1. 更新 `VERSION` 为 `v1.17`。
2. 增加平台布局与组织树 E2E。
3. 验证顶部全局组织范围树形选择。
4. 验证资产页页面内组织树筛选。
5. Docker Demo 重建。
6. 写 v1.17 状态文档。

验证命令：

```text
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 23-platform-layout-organization-tree.spec.ts
git diff --check
```

提交：

```text
chore: prepare product runtime v1.17 acceptance
```

## 9. 手动验收点

建议产品负责人重点验收：

- 左上角版本号为 `v1.17`。
- 顶部“组织范围”可以用树形方式选择。
- tenant scope 下可选择全租户范围和具体组织。
- organization scope 用户只能看到自己的组织范围及下级。
- 资产列表可用页面内组织树进一步筛选。
- 页面内组织树筛选不改变顶部全局组织范围。
- Reset 筛选只清除页面内筛选。
- 左侧功能导航仍稳定，不混入组织树。

## 10. 风险与处理

| 风险 | 处理 |
|---|---|
| 组织树组件和组织管理页重复 | v1.17 先抽共享树组件，组织管理页可小幅复用或保留现状，避免大重写 |
| 全局 scope 选择影响过大 | 保持 `useOrganizationScope` 和 localStorage 契约不变 |
| 页面内组织树占用空间 | 资产页先做样板，采用可折叠或紧凑面板 |
| 大组织树性能 | P0 用当前可见组织数组，搜索和展开在前端处理；后续再做懒加载 |
| E2E 依赖 demo 组织名称 | 使用稳定 seed 名称和角色账号，必要时同时断言 URL/query |

## 11. 完成定义

v1.17 完成时应满足：

- Web 平台布局语义清晰稳定。
- 顶部全局组织范围具备直观树形选择体验。
- 资产列表具备页面内组织树筛选样板。
- 全局组织范围和页面内组织筛选保持从属关系。
- Docker demo 可运行。
- 自动化测试和人工验收通过。
