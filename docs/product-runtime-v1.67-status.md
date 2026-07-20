# Product Runtime v1.67 资产图标与 Marker 规则 MVP 状态

## 状态

已实现，等待人工验收。

## 实现范围

- `MapPage` 增加资产 marker 规则函数：
  - `assetTypeCode`
  - `markerLabel`
  - `buildAssetMarkerVisual`
  - `applyAssetMarkerVisual`
- marker 样式从内联圆点改为统一 `.asset-marker`。
- marker 输出：
  - `data-asset-type`
  - `data-status`
  - 类型标签
- 告警 marker 保持红色强调。
- 补充 MapPage 单元测试覆盖 marker 规则输出。

## 非目标

- 不做租户级图标配置。
- 不做资产图标上传。
- 不做复杂图例面板。

## 验证

- Web 地图相关单元测试：
  - `npm run test:unit -- src/test/pages/MapPage.test.tsx`
- Web 构建：
  - `npm run build`

## 人工验收点

- Web 左上角版本显示为 `v1.67`。
- 地图页资产 marker 显示正常。
- 沪 A1002 如存在告警，应显示红色 marker。
- 车辆 marker 内可看到 `V` 类型标签。
- 点击 marker 后 popup 正常。
