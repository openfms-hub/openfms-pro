# Product Runtime v1.14 状态

日期：2026-07-15

## 1. 当前状态

Product Runtime v1.14 的代码实现、自动化验证和 Docker Demo 更新已完成。

当前状态：**实现完成，产品负责人手动验收待执行**。

## 2. 已完成范围

- 新增审计日志中心 MVP，提供租户级只读审计列表与详情。
- 新增 `audit:read` 权限，并默认授予系统 `admin` 角色。
- 新增 `/api/audit-logs` 与 `/api/audit-logs/{id}` API。
- 审计中心要求 `audit:read` 且必须具备 tenant scope；organization scope 账号不可读取租户审计中心。
- 列表支持 `keyword`、`action`、`resource_type`、`resource_id`、`actor_account_id`、`from`、`to`、分页和白名单排序。
- API 返回 actor username/display name，以及 `before_data`、`after_data`、`metadata` JSON 字段。
- Web 新增“审计日志”入口，入口受 `audit:read` 控制。
- 审计日志页面采用 Resource Workspace 模式，支持筛选、分页、详情抽屉和长 JSON 折行。
- `/organization-scope` 契约校准为登录用户可读取自身 scope，不再要求 `organization:read`。
- `VERSION` 更新为 `v1.14`。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| Migration 30 up、重复 up、down/up 和权限分配检查 | 通过 |
| Audit API Handler 与 Router 测试 | 通过 |
| Audit Repository 编译与 API 专项 Docker 测试 | 通过 |
| Web 审计日志页面单元测试 | 通过：5 项测试 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| v1.14 Audit Logs 专项 E2E | 通过 |
| 完整 Go Docker 回归 | 通过：`go test ./... -count=1` |
| 完整 Web 单元测试 | 通过 |
| 完整 Playwright E2E | 通过 |
| `git diff --check` | 通过 |

## 4. Docker 运行时

- Demo 数据库已应用 migration 30。
- Backend、Gateway、TimescaleDB、Redis、Frontend 和 Simulator 正常运行。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- 左侧副标题显示 `v1.14`。
- 管理员账号可查看审计日志中心；组织范围账号不显示入口，直接访问 API 返回 403。

## 5. 开发者验收

已在真实 Chromium E2E 中验证：

- admin 登录后可从左侧导航进入审计日志中心。
- 创建临时账号会写入 `account.created` 审计日志，并可通过 API 和 Web 筛选查看。
- 点击审计记录可打开详情抽屉，查看 actor、资源、IP、User Agent、before/after/metadata。
- east_ops 这类 organization scope 账号无审计入口，访问 `/api/audit-logs` 返回 403。
- E2E 临时账号已清理；清理动作本身保留审计记录，符合审计不可篡改原则。

## 6. 产品负责人手动验收

状态：**待执行**。

建议重点验收：

- 左上角版本号为 `v1.14`。
- admin 登录后左侧可见“审计日志”。
- 审计日志列表可加载历史账号、角色、司机、指派相关操作。
- 使用“动作”筛选，例如 `account.created` 或 `assignment.created`，结果按时间倒序显示。
- 点击“查看”可打开详情抽屉，JSON 不撑破布局，关闭按钮可见。
- 使用 cyh 或 east_ops 这类无 `audit:read` 的账号登录时，不显示审计日志入口。

## 7. 已知非阻断项

- v1.14 不实现审计导出、审计删除、补写、全文搜索、SIEM 对接或组织级审计可见性。
- 审计日志仍使用普通 PostgreSQL 表，暂不引入 Elasticsearch、Kafka、NATS 等额外基础设施。
- 当前 Web 筛选优先覆盖高频字段；更复杂的差异高亮、资源跳转和 actor 下拉选择留到后续版本。
- Vite 主 Bundle 大于 500 kB 的既有提示仍存在，本版本不引入代码拆分。

## 8. 版本边界

v1.14 在 v1.11 到 v1.13 已经产生审计数据的基础上，补齐“可查询、可追溯、可验收”的审计中心入口。它只做租户级只读闭环，不扩大到组织级审计、多租户审计运营平台或安全分析平台。
