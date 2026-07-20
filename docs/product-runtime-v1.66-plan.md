# Product Runtime v1.66 轨迹 / 围栏适配多地图 MVP 计划

## 背景

v1.65 已让地图页和历史轨迹页通过 `createMapAdapter` 工厂运行，并支持第三方供应商 placeholder 渲染模式。v1.66 的目标是继续收口地图工具类能力，确保轨迹和围栏不直接绑定具体地图 SDK。

## 目标

- 历史轨迹继续通过 `MapAdapter` 绘制线路、起终点、当前位置和告警点。
- 围栏页面增加基础地图预览能力，并通过 `MapAdapter` 绘制 polygon。
- 围栏预览在 OSM native 和第三方 placeholder 模式下都不空白。
- 不引入复杂围栏编辑器。

## 非目标

- 不做拖拽画围栏。
- 不做圆形、线路围栏编辑器。
- 不做批量围栏下发。
- 不接真实 Google / 高德 / 百度 SDK。

## 实施项

- 新增围栏地图预览弹窗。
- 解析当前 demo 使用的 WKT `POLYGON((lng lat,...))` 几何形状。
- 使用 `createMapAdapter` 创建地图实例。
- 使用 `setPolygon` 绘制围栏。
- 补充围栏预览相关 i18n、样式和单元测试。

## 验收点

- `Geofences` 页面列表正常。
- 点击围栏 `地图预览` 后可看到地图弹窗。
- polygon 围栏被绘制在地图上。
- 当前默认 OSM 下预览正常。
- 当默认供应商为 placeholder 时，围栏预览仍不空白。
