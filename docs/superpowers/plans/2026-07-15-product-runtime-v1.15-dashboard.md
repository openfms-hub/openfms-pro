# Product Runtime v1.15：运营总览工作台 MVP 实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.15：运营总览工作台 MVP 设计](../specs/2026-07-15-product-runtime-v1.15-dashboard-design.md)

## 1. 分支

```text
codex/product-runtime-v1.15-dashboard
```

v1.14 已本地快进合并回 `main`，v1.15 从 `main` 新建分支。

## 2. 主线

v1.15 建立 OpenFMS 的默认运营总览工作台。它把已有资产、设备、告警、未知设备、通知和组织范围能力汇总成一个登录后可用的首页。

关键词：

- 轻量 Dashboard，不做 BI。
- 统一 scope，不越权。
- 复用现有 PostgreSQL 和 Go API，不引入额外基础设施。
- Web 以桌面浏览器体验为主。
- 地图继续保留为高频入口，但不再占用默认首页。

## 3. 范围

做：

- 统一 Resource Workspace 文本筛选体验。
- 新增 `/api/dashboard/overview`。
- 新增 Dashboard Repository/Handler/Router。
- Dashboard API 按权限返回可见 section。
- Dashboard API 按账号 scope 与可选 `organization_id` 统计。
- 新增 Web Dashboard 页面。
- 默认 `/` 为 Dashboard。
- 实时地图迁移到 `/map`。
- 左侧导航新增“工作台”，保留“地图”。
- Dashboard 显示资产、设备、告警、未知设备、通知摘要。
- 卡片和快捷入口跳转到既有页面。
- 更新 `VERSION` 为 `v1.15`。
- 新增 E2E 与状态文档。

不做：

- 可配置 Dashboard。
- 复杂图表和趋势分析。
- 报表导出。
- 维护、成本、油耗、里程统计。
- 大屏模式。
- 新权限 `dashboard:read`。
- Kafka、NATS、Elasticsearch、ClickHouse。

## 4. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-15-product-runtime-v1.15-dashboard-design.md`
- `docs/superpowers/plans/2026-07-15-product-runtime-v1.15-dashboard.md`

工作：

1. 明确 v1.15 主线。
2. 明确权限、scope、API、Web 和验收边界。
3. 切分后续任务。

验证：

- 文档中文为主。
- 不进入运行时代码。

提交：

```text
docs: plan dashboard v1.15
```

## 5. Task 1：统一 Resource Workspace 筛选体验

文件：

- `web/src/components/resource/useResourceFilterDraft.ts`
- `web/src/components/resource/index.ts`
- `web/src/App.css`
- `web/src/pages/Vehicles.tsx`
- `web/src/pages/Devices.tsx`
- `web/src/pages/Fleets.tsx`
- `web/src/pages/Alerts.tsx`
- `web/src/pages/AlertRules.tsx`
- `web/src/pages/Geofences.tsx`
- `web/src/pages/UnknownDevices.tsx`
- `web/src/pages/Drivers.tsx`
- `web/src/pages/Accounts.tsx`
- `web/src/pages/Roles.tsx`
- `web/src/pages/AuditLogs.tsx`
- 相关页面单元测试。

工作：

1. 新增统一 `useResourceFilterDraft`。
2. 文本、时间和 ID 输入先写入 draft。
3. 点击“筛选”或按 Enter 后再更新 URL 查询参数。
4. 下拉框继续即时生效。
5. “刷新”只刷新已提交查询。
6. “重置筛选”清空已提交条件，并由 URL 同步重置 draft。

验证：

- Audit Logs 的 Action、Resource Type、时间范围输入不会逐字符请求。
- 各 Resource Workspace 仍能提交筛选、重置筛选和分页。
- 既有页面单测更新为提交式筛选语义。
- Web lint 和 build 通过。

提交：

```text
feat(web): standardize resource filter submission
```

## 6. Task 2：API Contract 与后端 Dashboard Overview

文件：

- `docs/api-contract-v1.md`
- `internal/service/repository/dashboard.go`
- `internal/service/repository/repositories.go`
- `internal/api/handler/dashboard.go`
- `internal/api/handler/dashboard_test.go`
- `internal/api/router/router.go`
- `internal/api/router/router_test.go`

工作：

1. 在 API Contract 增加 Dashboard 章节。
2. 新增 Dashboard Repository。
3. 新增 overview 查询模型。
4. 按 account scope 和权限构造 section。
5. 支持 `organization_id` 和 `recent_limit`。
6. organization_id 必须在当前账号 scope 内。
7. no scope 返回 `403 scope.required` 或等价错误。
8. 权限不足的 section 返回 `visible=false`，不让整个 Dashboard 失败。

建议响应结构：

```json
{
  "scope": {},
  "sections": {},
  "quick_links": [],
  "generated_at": "2026-07-15T08:00:00Z"
}
```

测试：

- admin tenant scope 可看到全部核心 section。
- east_ops organization scope 只能看到本组织范围内资产/设备/告警。
- east_ops 不显示未知设备 section。
- noscope 返回业务范围不足。
- 缺少某模块权限时 section 不可见。
- organization_id 越权返回 403。

提交：

```text
feat(api): add dashboard overview endpoint
```

## 7. Task 3：Web Dashboard 页面与首页路由

文件：

- `web/src/pages/Dashboard.tsx`
- `web/src/api/client.ts`
- `web/src/types/index.ts`
- `web/src/App.tsx`
- `web/src/components/Layout.tsx`
- `web/src/i18n/index.ts`
- `web/src/App.css`
- `web/src/test/pages/Dashboard.test.tsx`
- 可能更新 `web/src/test/components/Layout.test.tsx`

工作：

1. 新增 Dashboard 类型和 API client。
2. 新增 Dashboard 页面。
3. `/` 渲染 Dashboard。
4. `/map` 渲染实时地图。
5. 左侧导航加入“工作台”，地图入口指向 `/map`。
6. Dashboard 卡片按 section visible 渲染。
7. no scope、无可见 section、加载失败均有清晰状态。
8. 卡片和快捷入口跳转到既有页面。
9. 顶部组织范围切换后刷新数据。

UI 原则：

- 采用安静、密集、可扫描的运营工具风格。
- 不做 hero，不做营销式说明。
- 卡片半径不超过现有系统风格。
- 桌面优先，移动只保证基本不破版。

测试：

- admin 渲染主要指标。
- no scope 空态。
- 不可见 section 不渲染。
- 点击地图快捷入口进入 `/map`。
- 组织范围变化触发重新加载。

提交：

```text
feat(web): add dashboard workspace
```

## 8. Task 4：E2E、Docker 和验收收口

文件：

- `web/e2e/22-dashboard.spec.ts`
- `VERSION`
- `docs/product-runtime-v1.15-status.md`
- `docs/testing.md`

工作：

1. 更新 `VERSION` 为 `v1.15`。
2. 新增 Dashboard E2E。
3. 更新测试文档。
4. Docker Demo 重建。
5. 开发者使用真实 Chromium 验收。
6. 写 v1.15 状态文档。

E2E 覆盖：

- admin 登录默认进入 Dashboard。
- 版本号显示 `v1.15`。
- admin 可看到资产、设备、告警、未知设备摘要。
- 地图入口可进入 `/map` 且地图正常。
- east_ops 不显示未知设备卡片。
- noscope 显示无业务范围。

验证命令：

```text
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/app -w /app golang:1.26-alpine go test ./... -count=1
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 22-dashboard.spec.ts
cd web && npm run test:e2e
git diff --check
```

提交：

```text
chore: prepare product runtime v1.15 acceptance
```

## 9. 手动验收建议

产品负责人手动验收：

1. 登录后默认页面是运营总览工作台。
2. 左上角版本号为 `v1.15`。
3. admin 可看到资产、设备、告警、未知设备、通知摘要。
4. 点击“实时地图”或地图快捷入口可进入地图页面。
5. 顶部组织范围从 tenant 切到上海车队后，指标发生变化。
6. east_ops 登录后只看到组织范围内摘要，不显示未知设备治理卡片。
7. noscope 登录后显示无业务范围。

## 10. 风险与控制

| 风险 | 控制 |
|---|---|
| Dashboard 指标口径膨胀 | v1.15 只做状态摘要，不做趋势和报表 |
| 权限聚合出错 | 后端 section 逐项按权限和 scope 计算 |
| 首页路由影响旧 E2E | 明确把地图迁移到 `/map`，同步更新测试 |
| 统计查询变慢 | MVP 数据量小，不加缓存；后续可短 TTL |
| UI 变成大屏化 | 按运营工具风格设计，信息密度优先 |

## 11. 完成定义

v1.15 完成必须满足：

- Dashboard API 可用并通过 scope/权限测试。
- Web 默认首页为 Dashboard。
- 实时地图可通过 `/map` 正常访问。
- admin/east_ops/noscope 三类账号行为符合设计。
- Docker 环境可运行。
- Go/Web/E2E 验证通过。
- 状态文档准确记录范围、验证和手动验收点。
