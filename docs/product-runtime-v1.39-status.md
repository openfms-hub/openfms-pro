# OpenFMS Product Runtime v1.39 状态记录

## 目标

提升审计详情可读性。v1.37 已补齐关键操作审计，v1.38 已让筛选更容易；v1.39 让用户打开单条审计记录时，可以先看到字段级变更摘要，而不是只能阅读完整 JSON。

## 本次完成

- `Audit Logs` 详情抽屉新增 `Change Summary / 变更摘要`。
- 对 `before_data` 和 `after_data` 做一层字段比较：
  - 字段名
  - 变更前
  - 变更后
- 对普通对象生成摘要；数组或复杂对象以紧凑 JSON 文本显示。
- 保留原始 `Before`、`After`、`Metadata` JSON 区域，便于排查完整上下文。
- 无字段级变更时显示空摘要提示。

## 保持不变

- 不引入复杂 diff 引擎。
- 不做嵌套字段深度 diff。
- 不做审计导出、防篡改链或审批流。

## 验收建议

1. 打开 Web，确认左上角版本为 `v1.39`。
2. 进入 `Audit Logs`。
3. 打开一条 `asset.updated`、`device.updated`、`account.updated` 或类似有 before/after 的审计记录。
4. 确认详情抽屉中出现 `变更摘要`。
5. 确认摘要表展示字段、变更前、变更后。
6. 确认原始 JSON 区域仍然存在。
