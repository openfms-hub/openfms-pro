# Product Runtime v1.18：可停靠组织树面板实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.18：可停靠组织树面板设计](../specs/2026-07-15-product-runtime-v1.18-dockable-organization-tree-design.md)

## 1. 分支

```text
codex/product-runtime-v1.18-dockable-org-tree
```

v1.18 从已合并 v1.17 的 `main` 新建分支。

## 2. 主线

v1.18 聚焦“组织树长期可见”的运营效率：

- 新增可停靠组织树面板。
- 支持隐藏、左侧、右侧三种停靠状态。
- 停靠偏好保存在 localStorage。
- 面板选择作为页面内组织筛选，不改变顶部全局范围。
- 资产页作为第一落点。

## 3. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-15-product-runtime-v1.18-dockable-organization-tree-design.md`
- `docs/superpowers/plans/2026-07-15-product-runtime-v1.18-dockable-organization-tree.md`

提交：

```text
docs: plan dockable organization tree v1.18
```

## 4. Task 1：停靠偏好与面板组件

文件：

- `web/src/hooks/useOrganizationTreeDockPreference.ts`
- `web/src/components/organization/DockableOrganizationTreePanel.tsx`
- `web/src/test/hooks/useOrganizationTreeDockPreference.test.ts`
- `web/src/test/components/organization/DockableOrganizationTreePanel.test.tsx`
- `web/src/App.css`
- `web/src/i18n/index.ts`

工作：

1. 实现 `hidden | left | right` localStorage 偏好。
2. 实现可停靠组织树面板组件。
3. 支持选择组织和清除组织。
4. 显示当前范围说明。

提交：

```text
feat(web): add dockable organization tree panel
```

## 5. Task 2：Layout 停靠控制

文件：

- `web/src/components/Layout.tsx`
- `web/src/test/components/Layout.test.tsx`
- `web/src/App.css`
- `web/src/i18n/index.ts`

工作：

1. 顶部运营上下文栏增加停靠位置控制。
2. 支持隐藏、左侧、右侧。
3. 控制状态保存到 localStorage。
4. 不影响顶部全局组织范围选择器。

提交：

```text
feat(web): add organization tree dock controls
```

## 6. Task 3：资产页接入可停靠面板

文件：

- `web/src/pages/Vehicles.tsx`
- `web/src/test/pages/Vehicles.test.tsx`
- `web/src/App.css`

工作：

1. 资产页读取停靠偏好。
2. 左侧停靠时，在内容区左侧显示组织树。
3. 右侧停靠时，在内容区右侧显示组织树。
4. 面板选中组织写入 `organization_id` query。
5. Reset Filters 清除页面内组织筛选。
6. 顶部全局组织范围不被面板选择改变。

提交：

```text
feat(web): dock organization tree in asset workspace
```

## 7. Task 4：E2E、版本和验收收口

文件：

- `web/e2e/24-dockable-organization-tree.spec.ts`
- `VERSION`
- `docs/product-runtime-v1.18-status.md`
- `docs/testing.md`

验证命令：

```text
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 24-dockable-organization-tree.spec.ts
git diff --check
```

提交：

```text
chore: prepare product runtime v1.18 acceptance
```

## 8. 手动验收点

- 左上角版本号为 `v1.18`。
- 顶部组织范围树形选择仍正常。
- 组织树面板支持隐藏、左侧、右侧。
- 资产页左侧停靠时，组织树在功能导航右侧、内容区左侧。
- 资产页右侧停靠时，组织树在内容区右侧。
- 点击组织树节点后，资产列表按组织筛选。
- 面板选择不改变顶部全局组织范围。
- 刷新页面后停靠偏好保持。

## 9. 完成定义

v1.18 完成时应满足：

- 可停靠组织树面板可用。
- 停靠偏好可保存。
- 资产页接入面板并保持 scope 从属关系。
- Docker demo 可运行。
- 自动化测试和人工验收通过。
