# Product Runtime v1.27：资产建档与资产详情工作台实施计划

日期：2026-07-17

设计依据：[Product Runtime v1.27：资产建档与资产详情工作台设计](../specs/2026-07-17-product-runtime-v1.27-asset-workspace-design.md)

## Task 1：版本与状态文档

- 更新 `VERSION` 为 `v1.27`。
- 新增 `docs/product-runtime-v1.27-status.md`。
- 记录 v1.27 范围、边界、验证和手动验收点。

## Task 2：资产详情 Profile 编辑

- 在 `AssetDetail` 页面新增 Profile 编辑按钮和标准表单。
- 复用 `/vehicles/{id}` 更新接口。
- 表单字段采用必填 `*` 和字段帮助 `?`。
- 保存成功后重新加载资产详情。

## Task 3：资产详情工作台增强

- 顶部摘要区补充状态和生命周期。
- Profile 区补充所属组织、编码、VIN 等关键字段。
- 快捷入口统一带资产上下文。
- 地图入口在有 `org_id` 时附带 `organization_id`。

## Task 4：测试与验收

- 更新 `AssetDetail` 单元测试，覆盖 Profile 编辑、链接上下文和工作台区块。
- 更新 `Vehicles` 单元测试，确保资产建档表单不回退。
- 运行 Web 定向测试和 build。
- 使用 Docker 重建 backend/frontend，并做 `/ready` smoke。

## 边界

- 不做资产批量导入。
- 不做资产绑定设备的新增/解绑入口。
- 不做完整多资产类型配置 UI。
- 不做大规模 UI 视觉调整。
