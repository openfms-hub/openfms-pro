# Product Runtime v1.12 状态

日期：2026-07-15

## 1. 当前状态

Product Runtime v1.12 的代码实现、自动化验证、Docker Demo 更新和开发者验收已经完成。

当前状态：**实现完成，产品负责人统一手动验收暂缓至 v1.13 完成后执行**。

## 2. 已完成范围

- 新增正式 Driver 聚合资源，对外统一管理 `persons + drivers`，不要求调用方分别维护两张表。
- 新增 `/api/drivers` 分页列表、详情、创建、更新、停用、启用和暂停端点。
- 列表支持 keyword、organization_id、driver status、license status、统一分页和白名单排序。
- 读取和写入均执行账号有效 organization scope；无 scope 返回空资源或由权限中间件拒绝，不默认放权。
- tenant scope 可查看和管理未归属司机，organization scope 不可查看或创建未归属司机。
- 页面组织筛选只能选择顶部全局组织范围的子集。
- 工号和驾驶证号按租户唯一；创建 person、driver 和审计日志在同一事务提交。
- 司机生命周期只修改 `driver.status`，不隐式停用 person。
- 证照状态按请求当日派生为 valid、expiring、expired、missing，未来 30 天边界已固定测试。
- 司机详情返回当前有效且在账号资产范围内的指派摘要；v1.12 不提供指派写入。
- 默认 Demo operator 新增 `person:read`，不新增 `person:write`。
- 新增“司机”导航和 Resource Workspace，包含统一筛选、分页、详情抽屉、当前资产摘要、创建编辑弹窗和生命周期操作。
- 写按钮同时受 `person:write` 与有效业务 scope 控制。
- `VERSION` 更新为 `v1.12`，Docker Web 自动显示当前版本。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| Migration 28 全量、重复 up、down/up 与权限精确性 | 通过 |
| Driver 仓储 PostgreSQL 集成测试 | 通过 |
| 证照日期、scope、冲突、事务、生命周期、审计和指派摘要测试 | 通过 |
| Driver Handler、错误码和路由权限测试 | 通过 |
| 完整 Go Docker 回归 | 通过：`go test ./... -count=1` |
| 完整 Web 单元测试 | 通过：37 个测试文件、310 项测试 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| v1.12 Driver 专项 E2E | 通过：4 项测试 |
| 完整 Playwright E2E | 通过：60 项测试 |
| `git diff --check` | 通过 |

专项 E2E 覆盖 admin 创建司机及暂停、启用、停用流程，east_ops 只读上海司机，west_ops 只读北京司机，noscope 可登录但无司机业务资源。验收产生的 `E2E-DRV-*` 人员、司机及关联审计数据已清理，固定 Demo 恢复为 3 名司机。

## 4. Docker 运行时

- Backend、Gateway、TimescaleDB、Redis、Frontend 和两个 Simulator 正常运行。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- Demo 数据库已应用 migration 28。
- 默认租户保留 3 名人员、3 名司机和 3 条既有主指派。
- operator 具备 `person:read`，不具备 `person:write`。
- 左侧副标题显示 `v1.12`，管理员可打开司机管理工作台。

## 5. 开发者验收

已在 1280 × 720 真实 Chromium 中验证：

- admin 可查看三名 Demo 司机、统一筛选、分页和证照状态。
- 创建弹窗完整显示，字段标签清晰，取消和保存按钮始终可达。
- 详情抽屉显示人员、组织、证照和当前资产摘要，长工号、邮箱和驾驶证号不破坏布局。
- 暂停、启用和停用操作可以从详情抽屉完成。
- east_ops、west_ops 和 noscope 的页面与 API 范围符合设计。
- 页面没有控制台错误、控件重叠或不可关闭弹窗。

Codex 内置浏览器连接仍因本机运行时 `process` 属性冲突无法初始化。本轮开发者验收使用项目 Playwright 驱动的真实 Chromium、真实视口截图和控制台错误断言完成，没有将失败的内置浏览器连接伪报为通过。

## 6. 产品负责人手动验收

状态：**暂缓，未执行**。

产品负责人已明确 v1.11、v1.12、v1.13 完成后统一验收。v1.12 建议重点回归：

- 左上角版本号为 `v1.12`，侧栏存在“司机”入口。
- admin 可见张明、李娜、王强及当前资产数，详情抽屉可查看指派摘要。
- keyword、组织、司机状态、证照状态和 Page Size 筛选分页正常。
- 新建、编辑、暂停、启用和停用操作正常，工号在编辑时不可修改。
- east_ops 只看上海范围，west_ops 只看北京范围，二者没有写按钮。
- noscope 可登录，但司机页显示无可见业务范围。

## 7. 已知非阻断项

- v1.12 只读取既有司机资产指派，不提供新增、结束或历史指派管理；该能力进入 v1.13。
- 当前详情摘要只展示有效指派，不承担排班、工时或驾驶行为统计。
- Vite 仍提示主 Bundle 大于 500 kB，未在本版本引入代码拆分。
- Web 测试仍输出既有 React Router future flag、部分 `act(...)` 和 jsdom navigation 提示，但测试全部通过。
- 当前产品主要面向桌面浏览器，本版本只保证窄屏基本可用，不做深度移动端设计。

## 8. 版本边界

v1.12 完成司机档案、证照、组织范围和生命周期的管理闭环。v1.13 在稳定 Driver 资源之上增加司机与资产指派历史、创建、结束、时间冲突保护和双向运营上下文。
