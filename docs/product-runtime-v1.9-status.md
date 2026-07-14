# Product Runtime v1.9 状态

日期：2026-07-14

## 1. 当前状态

Product Runtime v1.9 的代码实现、自动化验证、Docker Demo 更新和 HTTP 运行时验收已经完成。

当前状态：**已完成**。

## 2. 已完成范围

- 将全局组织范围提升为 Web 外壳共享状态，避免业务页面重复请求组织范围。
- 顶部上下文栏新增组织范围选择器，支持租户、组织和无有效范围状态。
- 浏览器保存的组织范围失效时，自动回退至有效租户范围、组织根或无范围状态。
- 资产页与告警页的页面组织筛选只能收窄顶部全局范围。
- 组织范围账号未指定页面组织时，默认以顶部组织作为 API 查询边界。
- URL 中残留范围外组织时，Web 显示明确越权错误，不伪装为空列表。
- 新增 `GET /api/organizations`，支持统一分页、筛选、排序和组织子树查询。
- 组织列表执行租户边界和账号有效组织范围约束。
- 非法筛选和排序使用稳定错误码；范围外组织返回 `403 scope.out_of_scope`。
- 车队页切换至 `/api/organizations?type=fleet`，不再依赖旧裸数组列表。
- 车队页升级为统一资源工作台，支持关键字、状态、组织范围、分页和每页 10 条。
- 车队页新增轻量查看抽屉和“查看资产”快捷入口。
- `/api/fleets` 继续作为兼容接口保留，v1.9 不实现完整组织 CRUD。
- API 契约文档已与 Product Runtime v1.9 实际行为对齐。
- `VERSION` 已更新为 `v1.9`，Docker Web 构建自动注入版本号。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| 组织 Handler 聚焦测试 | 通过 |
| 完整 Go Docker 回归 | 通过：`go test ./... -count=1`，包含 integration |
| Web 聚焦测试 | 通过：车队页与 API client |
| 完整 Web 单元测试 | 通过：32 个测试文件、277 项测试 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| Docker Demo 重建 | 通过 |

完整 Go 回归命令：

```bash
docker run --rm \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  /usr/local/go/bin/go test ./... -count=1
```

Web 验证命令：

```bash
cd web
npm run test:unit
npm run lint
npm run build
```

## 4. Docker 运行时验收

已完成：

- Backend、Gateway、TimescaleDB 和 Redis 健康。
- Frontend、JT/T 808 Simulator 和 Teltonika Simulator 正常运行。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- 使用 Demo 默认管理员账号登录成功。
- `/api/organization-scope` 返回租户范围、组织根和 2 个车队组织。
- `/api/organizations?type=fleet&page=1&page_size=10&sort=name:asc` 返回 2 条车队数据。
- 车队 API 返回 `items + pagination`，其中 `page_size=10`、`total=2`、`total_pages=1`。

## 5. 产品负责人手动验收

状态：**通过**。

产品负责人已完成手动验证并确认：

- 页面顶部正确显示“组织范围”选择器。
- 选择组织范围后能够影响全局业务数据范围。
- 全局组织范围切换行为符合 v1.9 设计预期，未发现阻断问题。

当前 Codex 浏览器控制运行时初始化失败，因此本轮未伪报浏览器视觉验收通过；该问题不影响 OpenFMS Docker 服务本身。

## 6. 已知非阻断项

- Vite 仍提示主 Bundle 大于 500 kB，本版本未安排代码拆分。
- 既有 Web 测试仍会输出 React Router future flag、部分 `act(...)` 和 jsdom navigation 提示，但测试全部通过。
- `/api/fleets` 仍保留旧兼容读写接口；Web 车队列表已经切换到 `/api/organizations?type=fleet`。
- 完整组织 CRUD、组织树编辑、角色范围分配和资产分组不属于 v1.9。

## 7. 版本边界

v1.9 建立的是组织范围和车队资源工作台的稳定骨架，不是完整组织管理中心。产品负责人于 2026-07-14 确认核心组织范围全局联动符合预期，v1.9 按当前版本边界验收完成。
