# Product Runtime v1.19：多资源页可停靠组织树设计

日期：2026-07-15

## 1. 背景

v1.17 已经明确 OpenFMS Web 平台的基础工作台结构：

- 左侧功能导航负责进入模块。
- 顶部运营上下文负责选择全局组织范围。
- 右侧内容区承载资源工作台。
- 页面内组织筛选必须从属于顶部全局组织范围。

v1.18 已经在资产页完成可停靠组织树样板：

- 支持隐藏、左侧停靠、右侧停靠。
- 停靠偏好保存在 `localStorage`。
- 面板选择写入当前页面 `organization_id` query。
- 面板选择不改变顶部全局组织范围。

v1.19 的任务不是新增大业务模块，而是把这个已经验证过的交互模式推广到更多核心资源页，让 OpenFMS 的“组织范围驱动资源工作台”真正形成统一体验。

## 2. 核心目标

v1.19 主目标：**多资源页接入可停靠组织树，并沉淀共享接入方式**。

核心目标：

1. 保持顶部组织范围是全局最大业务范围。
2. 可停靠组织树继续只作为页面内组织筛选。
3. 设备、告警、司机页面优先接入。
4. 资产页不回退，继续作为样板页。
5. 避免每个页面复制停靠布局代码，沉淀共享组件或 helper。
6. 明确围栏页面的组织语义，避免为了统一而做错误接入。

## 3. 不做范围

v1.19 不做：

- 任意拖拽组织树。
- 面板宽度拖拽调整。
- 后端账号级布局偏好。
- 组织树懒加载。
- 大规模视觉改版。
- 地图引擎抽象。
- 新权限体系。
- 新表结构。
- 新业务模块。
- 把租户级配置页面强行改造成组织级资源页。

## 4. 统一语义

### 4.1 三层范围

所有接入停靠组织树的资源页必须遵循：

```text
有效查询范围 = 用户权限范围 ∩ 顶部全局组织范围 ∩ 页面内组织筛选
```

说明：

- 用户权限范围来自账号角色 scope。
- 顶部全局组织范围来自 `openfms.active_organization_scope`。
- 页面内组织筛选来自 URL query：`organization_id=<id>`。

### 4.2 页面内筛选

页面内组织筛选可以由两种入口修改：

- 筛选区内的组织选择器。
- 可停靠组织树面板。

二者必须共享同一个 query 参数：

```text
organization_id
```

要求：

- 点击停靠面板组织节点，写入 `organization_id`。
- 点击面板 Clear，删除 `organization_id`。
- Reset Filters 删除 `organization_id`，但不改变顶部全局组织范围。
- 隐藏组织树只改变布局，不清除 `organization_id`。
- 刷新页面后停靠位置保持，页面筛选由 URL 决定。

### 4.3 越界处理

当 URL 中的 `organization_id` 不属于当前顶部全局范围时：

- 页面显示 `scope.out_of_scope`。
- 不发起越界资源查询，或查询前被前端拦截。
- 后端仍必须做 scope 校验，前端不是安全边界。

## 5. 页面接入分级

### 5.1 P0：资产 Assets

状态：v1.18 已完成。

v1.19 只做回归，不改变语义。

### 5.2 P0：设备 Devices

接入理由：

- 设备表有 `org_id`。
- 设备可能直接归属组织，也可能通过绑定资产获得组织上下文。
- 设备运维经常按组织、车队、项目查设备。

设计要求：

- Web 设备页读取 `scope`、`activeScope`、`visibleOrganizations`。
- 增加页面内组织筛选。
- 接入可停靠组织树。
- `GET /devices` 请求带 `organization_id`。
- 组织筛选应覆盖设备自身 `org_id` 和绑定资产组织关系，具体以现有后端 repository scope 语义为准。
- 未绑定设备在 tenant scope 下仍可见；在具体 organization 筛选下默认不显示，除非后续定义“组织候选设备池”。

### 5.3 P0：告警 Alerts

接入理由：

- 告警通常依附资产、设备或规则上下文。
- 运营人员需要快速查看某个组织下的告警。
- 当前告警页已经有 `organization_id` 参数和普通下拉筛选。

设计要求：

- 保留现有告警处置、详情抽屉、媒体证据。
- 将组织筛选从普通 select 升级为 `PageOrganizationTreeFilter`。
- 接入可停靠组织树。
- 停靠面板选择不改变顶部全局范围。
- 告警详情 deep link `alert_id` 继续保留。
- Reset Filters 清除 `organization_id`，但不要错误关闭已经打开的告警详情，除非用户显式关闭抽屉。

### 5.4 P0：司机 Drivers

接入理由：

- 司机由 `persons.org_id` 承载组织归属。
- 司机与资产指派是车队运营核心。
- 当前司机页已经有 `organization_id` 参数和普通下拉筛选。

设计要求：

- 将组织筛选从普通 select 升级为 `PageOrganizationTreeFilter`。
- 接入可停靠组织树。
- 司机抽屉、资产指派候选列表继续使用当前页面组织范围。
- 创建司机时，默认组织仍可根据顶部全局组织范围推断。
- organization scope 用户只能选择授权组织及下级。

### 5.5 P1：围栏 Geofences

接入理由：

- `geofences` 表有 `org_id`。
- 围栏既可能是租户级配置，也可能是组织/车队级运营对象。

暂缓原因：

- 当前 Web 围栏页使用 `hasTenantScope`，更像租户级配置管理。
- 围栏作用范围还同时涉及 `geofence_scopes`。
- 如果直接套组织树，可能混淆“围栏归属组织”和“围栏作用范围”。

v1.19 处理方式：

- 先在设计和计划中明确暂不强制接入。
- 如果实现过程中发现后端列表契约已清楚支持 `organization_id` 且权限语义安全，可作为可选任务接入。
- 否则保留到后续“围栏工作台语义整理”版本处理。

## 6. 共享组件设计

v1.18 的资产页已经有页面级停靠布局。v1.19 应将其沉淀为共享能力，避免每个页面复制。

建议新增：

```tsx
ResourceWorkspaceDockLayout
```

职责：

- 根据 `dockPosition` 决定隐藏、左侧、右侧布局。
- 接收 `dockPanel` 和 `children`。
- 复用现有 CSS：`resource-workspace-dock-layout`、`dock-left`、`dock-right`、`resource-workspace-dock-main`。

建议输入：

```ts
type ResourceWorkspaceDockLayoutProps = {
  dockPosition: 'hidden' | 'left' | 'right'
  dockPanel: ReactNode
  children: ReactNode
}
```

页面侧仍负责：

- 计算 `visibleOrganizations`。
- 计算 `pageOrganizationScope`。
- 生成 `DockableOrganizationTreePanel`。
- 决定是否显示 `NoScopeState` 或 `scope.out_of_scope`。

## 7. 页面接入模板

接入资源页时，建议遵循同一模板：

```tsx
const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
const { dockPosition } = useOrganizationTreeDockPreference()
const visibleOrganizations = organizationsWithinActiveScope(scope, activeScope)
const pageOrganizationScope = resolvePageOrganizationScope(activeScope, visibleOrganizations, stringParam('organization_id'))

const dockPanel = dockPosition !== 'hidden' && visibleOrganizations.length ? (
  <DockableOrganizationTreePanel
    position={dockPosition}
    organizations={visibleOrganizations}
    activeScope={activeScope}
    selectedId={stringParam('organization_id')}
    onSelect={organizationId => updateFilter('organization_id', organizationId)}
    onClear={() => updateFilter('organization_id', '')}
  />
) : null
```

最终渲染：

```tsx
<ResourceWorkspaceDockLayout dockPosition={dockPosition} dockPanel={dockPanel}>
  <ResourceWorkspace ... />
</ResourceWorkspaceDockLayout>
```

## 8. API 契约期望

v1.19 优先复用现有查询参数：

```text
organization_id
```

页面期望：

| 页面 | API | 当前预期 |
|---|---|---|
| Assets | `GET /assets` | v1.18 已完成 |
| Devices | `GET /devices` | 补 Web 传参与测试，确认后端过滤 |
| Alerts | `GET /alerts` | 已有传参，补组织树和 dock |
| Drivers | `GET /drivers` | 已有传参，补组织树和 dock |
| Geofences | `GET /geofences` | 暂不强制接入，先确认语义 |

后端要求：

- 所有端点继续执行账号 scope 校验。
- `organization_id` 越权必须返回 403 或等价错误。
- tenant scope 下可见未归属资源的规则不被破坏。
- organization scope 下不能跨组织读取。

## 9. 验收标准

自动化验收：

- 共享 dock layout 单测。
- Devices 页面组织筛选和 dock 单测。
- Alerts 页面组织筛选和 dock 单测。
- Drivers 页面组织筛选和 dock 单测。
- v1.19 E2E 覆盖三类页面的左侧/右侧停靠和页面内筛选。
- 全量 Web 单测、lint、build。
- Go Docker 全量测试。

手动验收：

1. 左上角版本显示 `v1.19`。
2. 资产页 v1.18 行为不回退。
3. 设备页可使用停靠组织树筛选设备。
4. 告警页可使用停靠组织树筛选告警，告警详情仍可打开和处理。
5. 司机页可使用停靠组织树筛选司机，司机详情和指派入口正常。
6. 页面内组织筛选不改变顶部全局组织范围。
7. Reset Filters 清除页面内组织筛选。
8. 刷新页面后停靠偏好保持。
9. organization scope 账号不能看到越权组织节点。

## 10. 后续演进

v1.19 完成后，可继续：

- v1.20：全局资产/设备搜索基础版。
- v1.21：围栏工作台语义整理，明确归属组织、作用范围和地图绘制入口。
- 后续：组织树面板宽度调整和账号级偏好。
- 后续：更多资源页接入页面内组织树，例如通知、审计日志的 scope 展示，但不强行改造租户级配置页。
