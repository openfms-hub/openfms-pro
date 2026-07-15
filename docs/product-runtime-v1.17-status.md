# Product Runtime v1.17 状态

日期：2026-07-15

## 1. 当前状态

Product Runtime v1.17 的代码实现、Docker Demo 更新和自动化验证已完成。

当前状态：**实现完成，产品负责人手动验收待执行**。

## 2. 已完成范围

- 明确 Web 平台布局语义：左侧功能导航、顶部运营上下文、右侧内容区。
- 新增可复用 `OrganizationTree` 组件，支持搜索、展开、折叠、选中和 tenant-wide 选项。
- 顶部全局组织范围选择器从普通下拉升级为树形选择器。
- 保持现有 `openfms.active_organization_scope` 和 `useOrganizationScope` 契约不变。
- 新增页面内 `PageOrganizationTreeFilter`。
- 资产列表作为第一个样板页，接入页面内组织树筛选。
- 页面内组织筛选仍写入 `organization_id` query，后端请求契约不变。
- organization scope 用户只能看到授权组织树子集。
- 左侧功能导航保持稳定，不承载组织树。
- `VERSION` 更新为 `v1.17`。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| OrganizationTree 组件单元测试 | 通过 |
| Layout 顶部组织树单元测试 | 通过 |
| 资产页组织树筛选单元测试 | 通过 |
| i18n 测试 | 通过 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| 完整 Go Docker 回归 | 通过 |
| 完整 Web 单元测试 | 通过 |
| v1.17 专项 E2E | 通过 |
| `git diff --check` | 通过 |

## 4. Docker 运行时

- Demo stack 已通过 `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` 重建。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- 左侧副标题显示 `v1.17`。
- 顶部组织范围可用树形方式选择。
- 资产列表可用页面内组织树进一步筛选。

## 5. 开发者验收

已在自动化和真实浏览器 E2E 中验证：

- admin 可从顶部树形选择器切换全局组织范围。
- 顶部组织范围选择后继续写入原有 localStorage active scope。
- 资产列表页面内组织树只能展示当前全局范围内的组织。
- 页面内组织筛选写入 `organization_id` query。
- Reset Filters 清除页面内组织筛选，但不改变顶部全局组织范围。
- organization scope 用户看不到 tenant-wide 选项和未授权组织。

## 6. 产品负责人手动验收

状态：**待执行**。

建议重点验收：

- 左上角版本号为 `v1.17`。
- 顶部“组织范围”以树形方式选择组织。
- tenant scope 下可选择全租户范围和具体组织。
- organization scope 用户只能看到自己的组织范围及下级。
- 资产列表可用页面内组织树进一步筛选。
- 页面内组织树筛选不改变顶部全局组织范围。
- Reset Filters 只清除页面内筛选。
- 左侧功能导航仍稳定，不混入组织树。

## 7. 已知非阻断项

- v1.17 不实现完整全局资产/设备搜索，仅固定顶部运营上下文区域。
- v1.17 不一次性改造设备、司机、告警、围栏等其它资源页，后续版本逐步跟随。
- 组织树当前基于前端可见组织数组渲染；大规模组织树懒加载留到后续。
- Vite 主 Bundle 大于 500 kB 的既有提示仍存在，本版本不引入代码拆分。
- React Router v7 future flag 测试警告仍存在，当前不影响测试结果。

## 8. 版本边界

v1.17 的核心目标是把 OpenFMS 的平台工作台骨架定稳：功能导航负责进入模块，顶部组织范围决定最大业务范围，页面内组织树用于进一步筛选资源。它不做视觉大改，也不引入新基础设施，为后续更多资源页统一接入组织树和全局搜索打基础。
