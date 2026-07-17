# OpenFMS Product Runtime v1.38 状态记录

## 目标

提升 `Audit Logs` 的人工验收和运营检索体验，让 v1.37 新增的审计动作可以通过标准下拉筛选，而不是依赖手工输入 action/resource type 字符串。

## 本次完成

- `Audit Logs` 的 `Action` 筛选从自由输入改为标准下拉。
- `Audit Logs` 的 `Resource Type` 筛选从自由输入改为标准下拉。
- Action 下拉覆盖 v1.37 关键动作：
  - `asset.created` / `asset.updated` / `asset.archived`
  - `device.created` / `device.updated`
  - `device_identity.created` / `device_component.created`
  - `asset_device_binding.created` / `asset_device_binding.ended`
  - `unknown_device.ignored` / `unknown_device.blocked` / `unknown_device.claimed`
  - `organization.*`、`fleet.*`、`driver.*`、`assignment.*`、`account.*`、`role.*`
- Resource Type 下拉覆盖 P0 资源类型：
  - `asset`
  - `asset_device_binding`
  - `device`
  - `device_identity`
  - `device_component`
  - `unknown_device`
  - `organization`
  - `fleet`
  - `driver`
  - `driver_asset_assignment`
  - `account`
  - `role`

## 保持不变

- 筛选仍需点击 `Filter` 才提交，选择过程中不会每次变化都请求 API。
- 审计详情抽屉、分页、日期范围筛选和关键词筛选保持原有行为。
- 不做审计导出、防篡改链、复杂 diff 可视化。

## 验收建议

1. 打开 Web，确认左上角版本为 `v1.38`。
2. 进入 `Audit Logs`。
3. 在 `Action` 下拉中选择 `device.created`，点击 `Filter`，确认请求和列表按 action 筛选。
4. 在 `Resource Type` 下拉中选择 `unknown_device`，点击 `Filter`，确认筛选可用。
5. 确认切换下拉选项但未点击 `Filter` 时，不会立即重新请求列表。
