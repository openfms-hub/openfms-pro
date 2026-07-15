# Product Runtime v1.16 状态

日期：2026-07-15

## 1. 当前状态

Product Runtime v1.16 的代码实现、Docker Demo 更新和自动化验证已完成。

当前状态：**实现完成，产品负责人手动验收待执行**。

## 2. 已完成范围

- Dashboard 从 v1.15 的基础概览页深化为可行动的运营入口。
- `/api/dashboard/overview` 新增 `scope_summary`、`metrics`、`work_items`、`quick_actions`，同时保留 `scope`、`sections`、`quick_links` 兼容字段。
- Dashboard 指标卡片改为 metrics 驱动，支持携带资源页筛选条件跳转。
- 新增待处理事项列表，聚合最近告警、未知设备和通知。
- Dashboard Web 显示当前 scope 摘要，并随顶部组织范围切换刷新。
- unknown devices 等 tenant-only 内容继续只在 tenant scope 下可见，organization scope 不展示对应入口和待处理项。
- Web 类型、i18n、单元测试和 E2E 已覆盖 v1.16 新契约。
- `VERSION` 更新为 `v1.16`。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| Dashboard API Handler 与 Router 测试 | 通过 |
| Dashboard Web 单元测试与 i18n 测试 | 通过 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| 完整 Go Docker 回归 | 通过 |
| 完整 Web 单元测试 | 通过 |
| Dashboard 专项 E2E | 通过 |
| `git diff --check` | 通过 |

## 4. Docker 运行时

- Demo stack 已通过 `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` 重建。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- 左侧副标题显示 `v1.16`。
- 登录后默认进入 Dashboard，指标卡片、待处理事项和快捷入口可进入对应资源页或地图页。

## 5. 开发者验收

已在自动化和真实浏览器 E2E 中验证：

- admin 登录后进入 Dashboard，可看到资产、设备、告警、未知设备、通知等运营指标。
- Dashboard API 返回 v1.16 新增的 `scope_summary`、`metrics`、`work_items` 和 `quick_actions`。
- 点击告警指标进入 `/alerts?status=active`。
- 点击地图快捷入口进入 `/map`。
- organization scope 用户不会看到 tenant-only 的未知设备指标和待处理事项。
- no-scope 用户可登录，但 Dashboard 显示无业务范围状态。

## 6. 产品负责人手动验收

状态：**待执行**。

建议重点验收：

- 左上角版本号为 `v1.16`。
- Dashboard 顶部显示当前组织范围摘要。
- 切换顶部组织范围后，Dashboard 数据随之变化。
- 点击未处理告警指标进入告警列表，并带有 `status=active` 筛选。
- admin/tenant scope 下可见未知设备入口；organization scope 下不可见未知设备 tenant-only 入口。
- 点击地图快捷入口进入实时地图。
- Resource Workspace 的筛选体验仍然是提交式，不回退为逐字符请求。

## 7. 已知非阻断项

- v1.16 不实现用户自定义 Dashboard、拖拽卡片、复杂趋势图或 BI 报表。
- Dashboard 聚合继续基于当前 PostgreSQL 查询，不引入 Kafka、NATS、Elasticsearch、ClickHouse 等额外基础设施。
- 部分深层资源页筛选仍按当前 Resource Workspace 已支持字段实现，后续如需要更细过滤再扩展 API。
- Vite 主 Bundle 大于 500 kB 的既有提示仍存在，本版本不引入代码拆分。
- React Router v7 future flag 测试警告仍存在，当前不影响测试结果。

## 8. 版本边界

v1.16 的核心目标是让 Dashboard 成为日常运营工作的入口：先看范围、再看指标、再处理事项、再跳转到资源工作台。它不扩展新的业务域，也不引入复杂基础设施，仍保持 OpenFMS 当前自部署 MVP 的轻量架构原则。
