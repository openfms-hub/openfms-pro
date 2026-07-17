# Product Runtime v1.26 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.26 聚焦人工验收后的体验纠偏和规则固化。

本阶段目标：

- 修复 Web 版本号显示，统一从根目录 `VERSION` 读取。
- 地图页移除重复的右侧资产上下文面板。
- 地图页改为组织树 + 当前范围资产列表 + 地图聚焦。
- Fleets 页面已有组织树时，Filter 区域不再显示 Organization。
- Vehicles、Devices、Drivers、Alerts 页面已有组织树时，Filter 区域同样不再显示 Organization。
- 资产、设备列表的 `organization_id` 查询按所选组织子树过滤，选择 Root 组织可看到其下级组织资源。
- 地图页移除右上角 `Online/Offline + Positions` 状态提示，避免与组织范围资产列表重复且语义不清。
- 在 Web 蓝图中固化“页面组织树与 Filter Organization 互斥”规则。

## 2. 边界

v1.26 不做：

- 不新增业务模块。
- 不做地图引擎适配。
- 不做围栏/轨迹地图重构。
- 不做全量页面组织树改造。
- 不做 UI 视觉大改。
- 不做设备组件编辑/删除扩展。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web MapPage tests | 通过 |
| Web Fleets tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Backend repository tests | 通过 |
| Docker backend/frontend smoke | 通过 |

补充验证：

- Docker frontend 构建产物已确认注入 `v1.26`。

## 4. 手动验收重点

1. 左上角版本号显示 `v1.26`。
2. 地图页不再显示重复的右侧资产上下文面板。
3. 地图页 marker 点击后仍显示轻量 Asset Info popup。
4. 地图页左/右侧面板显示组织树和当前范围资产列表。
5. 点击资产列表中的资产，地图聚焦到该资产最后位置。
6. Fleets 页面组织树正常。
7. Fleets Filter 区域不再显示 Organization。
8. Vehicles、Devices、Drivers、Alerts 页面 Filter 区域不再显示 Organization。
9. 地图页组织树选择 Root 组织时，可显示下级组织资产。
10. 地图页右上角不再显示 `Online/Offline + Positions` 状态提示。

补充确认：

- Docker frontend 生产 bundle 已确认不包含 `scope.organization_filter`、`PageOrganizationTreeFilter`、`map-status`、`ws-indicator`、`position-count`。
