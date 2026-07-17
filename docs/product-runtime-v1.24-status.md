# Product Runtime v1.24 状态

日期：2026-07-16

## 1. 当前状态

Product Runtime v1.24 完成组织/车队工作台轻量深化。

本阶段已完成：

- Fleets 页面接入 `ResourceWorkspaceDockLayout`。
- Fleets 页面支持可停靠组织树面板。
- 页面内组织筛选改为 `PageOrganizationTreeFilter`。
- 页面内组织筛选继续受顶部全局组织范围约束，不能越过当前 active scope。
- Reset Filters 继续清除页面内组织筛选。

## 2. 边界

v1.24 不做：

- 完整组织管理重构。
- 组织拖拽排序。
- 独立资产分组模型。
- 车队新增/编辑表单重做。
- 大规模 UI 重构。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web Fleets tests | 通过 |
| Web build | 通过 |

## 4. 手动验收重点

1. Fleets 页面默认仍正常显示列表。
2. 组织树 dock 偏好为 hidden 时，不显示停靠组织树。
3. 组织树 dock 偏好为 left/right 时，Fleets 页面显示对应停靠面板。
4. 点击停靠组织树节点，Fleets 列表按该组织范围筛选。
5. Reset Filters 清除页面内组织筛选。
6. 页面权限和无 scope 状态不回退。
