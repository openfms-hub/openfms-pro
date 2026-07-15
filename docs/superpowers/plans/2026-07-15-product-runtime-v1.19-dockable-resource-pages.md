# Product Runtime v1.19：多资源页可停靠组织树实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.19：多资源页可停靠组织树设计](../specs/2026-07-15-product-runtime-v1.19-dockable-resource-pages-design.md)

## 1. 分支

```text
codex/product-runtime-v1.19-dockable-resource-pages
```

v1.19 从已合并 v1.18 的 `main` 新建分支。

## 2. 主线

v1.19 聚焦“把 v1.18 的组织树停靠能力从资产页样板推广到核心资源页”：

- 沉淀共享 dock layout。
- 设备页接入组织树停靠。
- 告警页接入组织树停靠。
- 司机页接入组织树停靠。
- 围栏页先确认语义，不强行接入。
- 保持顶部全局组织范围和页面内组织筛选的从属关系。

## 3. 不做范围

- 不做自由拖拽。
- 不做面板宽度调整。
- 不做后端账号级偏好。
- 不做组织树懒加载。
- 不做地图引擎抽象。
- 不做大规模 UI 重构。
- 不新增业务模块。
- 不强行把租户级配置页改成组织级页面。

## 4. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-15-product-runtime-v1.19-dockable-resource-pages-design.md`
- `docs/superpowers/plans/2026-07-15-product-runtime-v1.19-dockable-resource-pages.md`

工作：

1. 明确 v1.19 主线与不做范围。
2. 梳理 Assets、Devices、Alerts、Drivers、Geofences 的接入分级。
3. 明确共享 dock layout 方向。
4. 明确自动化和手动验收点。

提交：

```text
docs: plan dockable resource pages v1.19
```

## 5. Task 1：共享 Dock Layout 抽象

文件：

- `web/src/components/resource/ResourceWorkspaceDockLayout.tsx`
- `web/src/components/resource/index.ts`
- `web/src/test/components/resource/ResourceWorkspaceDockLayout.test.tsx`
- `web/src/pages/Vehicles.tsx`

工作：

1. 新增 `ResourceWorkspaceDockLayout`。
2. 复用 v1.18 现有 dock CSS。
3. 将资产页从手写 dock layout 迁移到共享组件。
4. 保持资产页行为完全不变。

提交：

```text
feat(web): add shared resource workspace dock layout
```

验收：

- 资产页 v1.18 单测继续通过。
- 新增共享 layout 单测。
- v1.18 E2E 继续通过。

## 6. Task 2：设备页接入组织树停靠

文件：

- `web/src/pages/Devices.tsx`
- `web/src/test/pages/Devices.test.tsx`
- 可能涉及后端设备列表测试：
  - `internal/api/handler/device_test.go`
  - `internal/service/repository/device_test.go`

工作：

1. 设备页读取完整 `scope`、`activeScope`、`hasBusinessScope`。
2. 使用 `organizationsWithinActiveScope` 和 `resolvePageOrganizationScope`。
3. 筛选区增加 `PageOrganizationTreeFilter`。
4. `GET /devices` 请求带 `organization_id`。
5. 接入 `DockableOrganizationTreePanel` 和共享 dock layout。
6. 验证 organization scope 和越界 `organization_id`。

提交：

```text
feat(web): dock organization tree in device workspace
```

验收：

- tenant scope 下设备页可选择任意可见组织筛选。
- organization scope 下只能看到授权组织及下级。
- 未绑定设备在 tenant scope 下继续可见。
- 页面内组织筛选不改变顶部全局组织范围。

## 7. Task 3：告警页接入组织树停靠

文件：

- `web/src/pages/Alerts.tsx`
- `web/src/test/pages/Alerts.test.tsx`

工作：

1. 将现有组织 select 替换为 `PageOrganizationTreeFilter`。
2. 接入 `DockableOrganizationTreePanel` 和共享 dock layout。
3. 保留 `alert_id` deep link 和详情抽屉。
4. 保留告警确认、关闭、备注、媒体证据展示。
5. 验证 Reset Filters 清除 `organization_id`，不破坏告警详情流程。

提交：

```text
feat(web): dock organization tree in alert workspace
```

验收：

- 告警页可按停靠组织树筛选。
- 告警详情抽屉仍可打开。
- 告警处置动作不受影响。
- 顶部全局组织范围不被面板选择改变。

## 8. Task 4：司机页接入组织树停靠

文件：

- `web/src/pages/Drivers.tsx`
- `web/src/test/pages/Drivers.test.tsx`

工作：

1. 将现有组织 select 替换为 `PageOrganizationTreeFilter`。
2. 接入 `DockableOrganizationTreePanel` 和共享 dock layout。
3. 保持司机详情抽屉、编辑、新增和资产指派流程。
4. 资产指派候选列表继续使用当前页面组织范围。
5. 验证权限不足、无业务范围和越界组织状态。

提交：

```text
feat(web): dock organization tree in driver workspace
```

验收：

- 司机页可按组织树筛选。
- 司机详情和指派入口正常。
- organization scope 用户不能越权。
- Reset Filters 清除页面组织筛选。

## 9. Task 5：围栏页语义评估与可选接入

文件：

- `web/src/pages/Geofences.tsx`
- `web/src/test/pages/Geofences.test.tsx`
- `internal/api/handler/geofence_test.go`
- `internal/service/repository/geofence_test.go`
- `docs/api-contract-v1.md` 如需补契约说明

工作：

1. 确认 `GET /geofences` 是否支持 `organization_id`。
2. 区分围栏归属组织 `org_id` 和围栏作用范围 `geofence_scopes`。
3. 如果语义清楚且后端 scope 安全，则接入组织树停靠。
4. 如果语义不清，记录在 v1.19 status 的延期项，不做 UI 硬接入。

评估结论：

- 当前 `GeofenceHandler` 要求 tenant scope 管理围栏。
- organization scope 用户访问 `/geofences` 返回空列表，详情和创建返回 forbidden。
- `GeofenceListFilter` 当前没有 `OrganizationID` 字段，repository workspace list 不按 `org_id` 过滤。
- `geofence_scopes` 表示围栏作用范围，不能简单等同于资源归属组织。
- 因此 v1.19 不接入 Geofences 停靠组织树，后续应单独规划“围栏工作台语义整理”。

提交：

```text
docs: clarify geofence organization scope follow-up
```

或如果接入：

```text
feat(web): dock organization tree in geofence workspace
```

验收：

- 不允许为了 UI 统一而产生错误业务语义。
- 若接入，必须验证 tenant scope、organization scope 和越界组织。
- 若不接入，状态文档必须明确后续处理原因。

## 10. Task 6：E2E、版本和验收收口

文件：

- `web/e2e/25-dockable-resource-pages.spec.ts`
- `VERSION`
- `docs/product-runtime-v1.19-status.md`
- `docs/testing.md`

验证命令：

```text
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 24-dockable-organization-tree.spec.ts 25-dockable-resource-pages.spec.ts
git diff --check
```

提交：

```text
chore: prepare product runtime v1.19 acceptance
```

## 11. 手动验收点

- 左上角版本号为 `v1.19`。
- 资产页 v1.18 行为不回退。
- 顶部组织范围树形选择仍正常。
- 设备页可使用停靠组织树筛选。
- 告警页可使用停靠组织树筛选，告警详情仍可打开和处置。
- 司机页可使用停靠组织树筛选，司机详情和资产指派入口正常。
- 页面内组织筛选不改变顶部全局组织范围。
- Reset Filters 清除页面内组织筛选。
- 刷新页面后停靠偏好保持。
- organization scope 账号看不到越权组织。

## 12. 完成定义

v1.19 完成时应满足：

- 共享 dock layout 可复用。
- 资产页不回退。
- 设备、告警、司机页面接入可停靠组织树。
- 围栏页语义有明确结论。
- Docker demo 可运行。
- 自动化测试和人工验收通过。
