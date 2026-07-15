# Product Runtime v1.16：Dashboard 运营入口深化实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.16：Dashboard 运营入口深化设计](../specs/2026-07-15-product-runtime-v1.16-dashboard-operations-design.md)

## 1. 分支

```text
codex/product-runtime-v1.16-dashboard-ops
```

v1.16 从已合并 v1.15 的 `main` 新建分支。

## 2. 主线

v1.16 聚焦 Dashboard 的运营入口能力。它不新增大模块，而是让 v1.15 的 Dashboard 从“概览页”升级为“可行动的工作入口”。

关键词：

- Dashboard 深化。
- 资源跳转闭环。
- Scope 一致。
- 轻量 API 扩展。
- 不做 BI，不做大屏，不做 UI 重构。

## 3. 范围

做：

- 扩展 Dashboard API 返回标准 metrics、work items、quick actions。
- 增加 scope summary。
- 增加 Dashboard deep link 契约。
- 优化 Dashboard Web 信息结构。
- 从 Dashboard 跳转到告警、设备、资产、未知设备、地图时携带筛选条件。
- 为必要 Resource Workspace 增加最小筛选契约支持。
- 增加单元测试、E2E、状态文档。
- 更新 `VERSION` 为 `v1.16`。

不做：

- 可拖拽 Dashboard。
- 用户自定义卡片。
- 复杂趋势图。
- 报表导出。
- 大屏模式。
- 新权限。
- 新 UI 框架。
- 地图引擎抽象。
- Kafka、NATS、Elasticsearch、ClickHouse。

## 4. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-15-product-runtime-v1.16-dashboard-operations-design.md`
- `docs/superpowers/plans/2026-07-15-product-runtime-v1.16-dashboard-operations.md`

工作：

1. 明确 v1.16 主线。
2. 明确 Dashboard 信息结构。
3. 明确 Deep Link、scope、权限和验收边界。
4. 拆分后续任务。

验证：

- 文档中文为主。
- 不进入运行时代码。

提交：

```text
docs: plan dashboard operations v1.16
```

## 5. Task 1：Dashboard API 契约深化

文件：

- `docs/api-contract-v1.md`
- `internal/service/repository/dashboard.go`
- `internal/api/handler/dashboard.go`
- `internal/api/handler/dashboard_test.go`
- `internal/api/router/router_test.go`

工作：

1. 扩展 `/api/dashboard/overview` 响应结构。
2. 增加 `scope_summary`。
3. 增加 `metrics` 数组，支持 key、value、severity、link。
4. 增加 `work_items` 数组，表达待处理事项。
5. 增加 `quick_actions` 数组。
6. 确保所有 link 按权限和 scope 生成。
7. tenant-only section 在 organization scope 下不可见。
8. no-scope 保持业务范围不足状态。

测试：

- admin 可见完整 metrics 和 actions。
- organization scope 数据受限。
- organization scope 不返回 unknown devices link。
- no-scope 返回既有无业务范围错误。
- 缺少权限时不返回对应资源 deep link。

提交：

```text
feat(api): deepen dashboard overview actions
```

## 6. Task 2：Resource Workspace Deep Link 支持

文件：

- `web/src/components/resource/*`
- `web/src/pages/Alerts.tsx`
- `web/src/pages/Devices.tsx`
- `web/src/pages/Vehicles.tsx`
- `web/src/pages/UnknownDevices.tsx`
- 相关测试。

工作：

1. 梳理 Dashboard 需要跳转的筛选参数。
2. 告警列表支持从 URL 进入 open/pending/unacknowledged 等最小筛选。
3. 设备列表支持 active/offline/stale 等最小筛选，若后端尚无字段则先选择当前已有等价筛选。
4. 资产列表支持与 Dashboard 链接一致的基础筛选。
5. 未知设备列表支持状态筛选。
6. 确保 Filter draft 与 URL 初始状态同步。
7. 页面分页、刷新、重置筛选保持一致。

测试：

- 直接访问带 query 的资源页，筛选输入和列表请求一致。
- 点击 Filter 后仍遵循 v1.15 提交式筛选体验。
- Reset 清理 Dashboard deep link 带入的查询。

提交：

```text
feat(web): support dashboard deep links in resource workspaces
```

## 7. Task 3：Web Dashboard 运营入口优化

文件：

- `web/src/pages/Dashboard.tsx`
- `web/src/api/client.ts`
- `web/src/types/index.ts`
- `web/src/i18n/index.ts`
- `web/src/App.css`
- `web/src/test/pages/Dashboard.test.tsx`

工作：

1. 渲染 scope summary。
2. 改造指标卡片为 metrics 驱动。
3. 增加待处理事项列表。
4. 增加 quick actions。
5. 指标卡片、待处理事项、快捷入口均可点击跳转。
6. 空状态区分“无数据”“无权限”“无业务范围”。
7. Dashboard 响应全局组织范围切换。

UI 原则：

- 桌面优先。
- 信息密度适合运营工具。
- 不做 hero、不做营销说明。
- 不引入新 UI 框架。
- 文案简洁，避免解释性长段落。

测试：

- admin 渲染 metrics、work items、quick actions。
- organization scope 隐藏 tenant-only 项。
- 点击 open alerts 指标进入告警列表。
- 点击地图 action 进入 `/map`。
- no-scope 显示业务范围不足。

提交：

```text
feat(web): enhance dashboard operations workspace
```

## 8. Task 4：E2E、Docker 和验收收口

文件：

- `web/e2e/22-dashboard.spec.ts`
- `VERSION`
- `docs/product-runtime-v1.16-status.md`
- `docs/testing.md`

工作：

1. 更新 `VERSION` 为 `v1.16`。
2. 扩展 Dashboard E2E。
3. 验证 Dashboard 根据 scope 刷新。
4. 验证指标 deep link 到资源页。
5. 验证 unknown devices tenant-only。
6. Docker Demo 重建。
7. 写 v1.16 状态文档。

验证命令：

```text
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 22-dashboard.spec.ts
git diff --check
```

提交：

```text
chore: prepare product runtime v1.16 acceptance
```

## 9. 手动验收点

建议产品负责人重点验收：

- 左上角版本号为 `v1.16`。
- 登录后 Dashboard 显示当前 scope 摘要。
- 切换顶部组织范围后，Dashboard 数据随之变化。
- 点击未确认告警指标进入告警列表，并带有对应筛选。
- 点击未知设备指标进入未知设备治理，仅 admin/tenant scope 可见。
- 点击地图快捷入口进入实时地图。
- organization scope 用户不会看到 tenant-only 事项。
- Filter 体验仍然是提交式，不回退为逐字符请求。

## 10. 风险与处理

| 风险 | 处理 |
|---|---|
| 现有资源页缺少某些状态筛选 | v1.16 只补 Dashboard deep link 必需的最小筛选 |
| Dashboard API 变复杂 | 保持单 endpoint，返回轻量结构，不引入 BI 查询层 |
| scope 链接越权 | 后端生成 link 前按权限和 scope 过滤 |
| E2E 受历史 demo 数据影响 | 使用稳定 seed、scope、状态筛选和 API 辅助断言 |
| Bundle 继续变大 | 本版本不做代码拆分，只记录既有非阻断项 |

## 11. 完成定义

v1.16 完成时应满足：

- Dashboard 能表达当前 scope 下的关键运营状态。
- Dashboard 指标和待处理事项能跳转到对应资源页。
- 跳转筛选和 Resource Workspace Filter 状态一致。
- 权限和 scope 不越界。
- Docker demo 可运行。
- 自动化测试和人工验收通过。
