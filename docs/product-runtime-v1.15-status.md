# Product Runtime v1.15 状态

日期：2026-07-15

## 1. 当前状态

Product Runtime v1.15 的代码实现、Docker Demo 更新和自动化验证已完成。

当前状态：**实现完成，产品负责人手动验收待执行**。

## 2. 已完成范围

- 新增默认运营 Dashboard，作为登录后的首页。
- 实时地图迁移为独立入口 `/map`，Dashboard 可跳转进入地图。
- 新增 `/api/dashboard/overview` API，聚合资产、设备、告警、未知设备、通知与近期事件概览。
- Dashboard 不引入独立 `dashboard:read` 权限，各卡片按现有资源权限显示；无权限的分区返回空数据，避免越权泄露。
- unknown devices 概览仅在 tenant scope 且未指定 organization filter 时展示。
- 新增 Web Dashboard 页面、导航入口、i18n 文案和 E2E 验收用例。
- 统一 Resource Workspace 筛选体验：文本、时间、自由输入类筛选改为草稿态，点击 `Filter` 或按 Enter 后才提交；下拉选择仍保持即时生效。
- 覆盖页面包括资产、设备、组织/车队、告警、告警规则、围栏、未知设备、司机、账号、角色、审计日志。
- 修正 E2E 对新筛选契约的旧假设，避免“输入一个字符就请求”的体验回退。
- `VERSION` 更新为 `v1.15`。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| Dashboard API Handler 与 Router 测试 | 通过 |
| Resource Workspace 筛选单元测试 | 通过 |
| Dashboard Web 单元测试 | 通过 |
| 完整 Go Docker 回归 | 通过：`go test ./...` |
| 完整 Web 单元测试 | 通过：39 个文件，324 项测试 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| Dashboard 专项 E2E | 通过 |
| 完整 Playwright E2E | 通过：69 项测试 |
| `git diff --check` | 通过 |

## 4. Docker 运行时

- Demo stack 已通过 `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` 重建。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- 左侧副标题显示 `v1.15`。
- 登录后默认进入 Dashboard；实时地图可通过导航或 Dashboard 操作进入 `/map`。

## 5. 开发者验收

已在真实 Chromium E2E 中验证：

- admin 登录后进入 Dashboard，可看到资产、设备、告警、未知设备、通知等概览。
- Dashboard 的地图入口可进入 `/map`。
- organization scope 用户不会看到 tenant-only 的未知设备概览。
- no-scope 用户可登录，但 Dashboard 显示无业务范围状态。
- 审计日志等文本筛选字段输入时不会每个字符触发请求，提交筛选后才刷新结果。
- 司机 E2E 用例已避免依赖首页固定 demo 数据，适配长期本地验收环境中的历史测试数据累积。

## 6. 产品负责人手动验收

状态：**待执行**。

建议重点验收：

- 左上角版本号为 `v1.15`。
- 登录后首页为 Dashboard，而不是实时地图。
- Dashboard 关键数字、近期告警、近期通知等内容可正常加载。
- 点击 Dashboard 中的地图入口可进入实时地图。
- 使用 organization scope 账号登录时，Dashboard 内容遵循当前组织范围，不显示未知设备 tenant-only 信息。
- 在审计日志、设备、告警规则、围栏、未知设备等页面中，文本输入筛选不会逐字符刷新，点击 `Filter` 或按 Enter 后才生效。

## 7. 已知非阻断项

- v1.15 Dashboard 是运营总览 MVP，不实现拖拽布局、用户自定义卡片、复杂趋势图或跨租户运营看板。
- Dashboard 聚合仍基于当前 PostgreSQL 查询，不引入 Kafka、NATS、Elasticsearch 等额外基础设施。
- 地图仍以当前 MapLibre 渲染能力为基础，地图引擎抽象与多地图 SDK 深度适配留到后续版本。
- Vite 主 Bundle 大于 500 kB 的既有提示仍存在，本版本不引入代码拆分。
- React Router v7 future flag 与 jsdom navigation 相关测试警告仍存在，当前不影响测试结果。

## 8. 版本边界

v1.15 的核心目标是让 OpenFMS 从“登录后直接进入单一功能页”升级为“登录后进入统一运营总览”，同时修正 Resource Workspace 文本筛选体验。它不扩展新的业务域，也不引入复杂基础设施，仍保持当前自部署 MVP 的轻量架构原则。
