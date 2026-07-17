# Product Runtime v1.27 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.27 聚焦资产建档与资产详情工作台完善。

本阶段目标：

- `VERSION` 更新为 `v1.27`。
- 资产详情页支持编辑 Profile。
- 资产详情页作为资源详情工作台，清晰展示档案、实时状态、当前司机、绑定设备和未关闭告警。
- 资产详情的地图、轨迹、告警入口带当前资产上下文。
- 资产表单继续沿用必填 `*`、字段帮助 `?`、提交式保存体验。
- 资产建档和资产详情 Profile 编辑中的 Brand、Model、Color 改为预设下拉选项。
- Map 页自动清理越过当前全局组织范围的旧页面级 `organization_id`，避免地图容器消失。

## 2. 边界

v1.27 不做：

- 不做资产批量导入。
- 不做完整多资产类型动态表单。
- 不做资产分组替代组织。
- 不做复杂多设备可信源仲裁。
- 不做资产绑定设备新增/解绑入口。
- 不做报表统计。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web AssetDetail tests | 通过 |
| Web Vehicles tests | 通过 |
| Web MapPage regression tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Docker backend/frontend smoke | 通过 |

补充验证：

- Docker frontend 构建产物已确认注入 `v1.27`。

## 4. 手动验收重点

1. 左上角版本号显示 `v1.27`。
2. 资产列表可以创建车辆资产，必填项和字段帮助正常显示。
3. 资产详情页点击编辑 Profile，可修改车辆档案字段。
4. 保存后资产详情刷新显示最新档案。
5. 资产详情显示所属组织、实时状态、当前司机、绑定设备、未关闭告警。
6. 查看地图入口带 `asset_id`，资产有组织时带 `organization_id`。
7. 查看轨迹和查看告警入口带 `asset_id`。
8. 组织树筛选与 Filter Organization 互斥规则不回退。
9. Brand、Model、Color 在资产建档和详情编辑中可通过下拉选择。
10. 在 Map 页切换全局组织范围后，旧页面级组织筛选不会导致地图容器消失。
