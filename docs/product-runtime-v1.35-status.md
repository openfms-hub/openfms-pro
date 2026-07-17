# OpenFMS Product Runtime v1.35 状态记录

## 版本目标

v1.35 对车辆/资产建档表单做轻量标准化，降低 `Plate`、`Asset Code`、`Fleet`、`Brand`、`Model`、`Color` 等字段的理解成本，并让列表页与资产详情页的编辑体验保持一致。

## 本版本范围

- `Add Vehicle` 新建资产时，`Plate`、`Asset Code`、`Fleet` 明确为必填。
- 保存前增加显式校验，缺少关键字段时给出统一错误提示。
- `Brand`、`Model`、`Color` 增加 `?` 字段说明。
- 资产详情页编辑档案同步使用品牌、车型、颜色字段说明。
- 保持品牌、车型、颜色为当前前端最小下拉选项；后续 v1.38 再统一进入轻量字典/配置来源。

## 本版本不做

- 不改数据库结构。
- 不引入完整字典管理后台。
- 不扩展资产类型建档模板；当前仍以车辆为主。
- 不重构车辆 API，只做 Web 表单标准化和提交前校验。

## 自动化验证

| 验证项 | 目标 |
| --- | --- |
| `Vehicles.test.tsx` | 新建车辆表单必填项和字段说明 |
| `AssetDetail.test.tsx` | 资产详情编辑表单字段说明一致 |
| `version.test.ts` | Web 使用构建注入版本 |
| `npm run build` | 前端生产构建通过 |

## 手工验收建议

1. 打开 Web，确认左上角版本为 `v1.35`。
2. 进入 `Vehicles / 车辆` 页面，点击 `Add Vehicle`。
3. 确认 `Plate`、`Asset Code`、`Fleet` 有必填标记。
4. 确认 `Plate`、`Asset Code`、`Fleet`、`VIN`、`Brand`、`Model`、`Color` 均有清晰字段说明。
5. 新建一辆车辆，确认保存后列表和资产详情展示一致。
6. 打开资产详情编辑档案，确认品牌、车型、颜色字段说明与车辆列表表单一致。
