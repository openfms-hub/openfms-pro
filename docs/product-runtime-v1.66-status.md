# Product Runtime v1.66 轨迹 / 围栏适配多地图 MVP 状态

## 状态

已实现，等待人工验收。

## 实现范围

- `TrackHistory` 已通过 `createMapAdapter` 运行。
- `Geofences` 增加地图预览弹窗。
- 围栏预览通过 `createMapAdapter` 创建地图实例。
- 当前支持 WKT polygon 预览。
- 围栏 polygon 通过 `MapAdapter.setPolygon` 绘制。

## 非目标

- 不支持拖拽绘制围栏。
- 不支持复杂围栏编辑。
- 不支持真实第三方 SDK 渲染。

## 验证

- Web 地图相关单元测试：
  - `npm run test:unit -- src/test/pages/MapSettings.test.tsx src/test/utils/mapProviders.test.ts src/test/pages/MapPage.test.tsx src/test/pages/TrackHistory.test.tsx src/test/pages/Geofences.test.tsx`
- Web 构建：
  - `npm run build`

## 人工验收点

- Web 左上角版本显示为 `v1.66`。
- 历史轨迹页仍可查询和回放沪 A1002 轨迹。
- 围栏页面列表正常。
- 点击围栏 `地图预览`，可以打开地图弹窗。
- 围栏 polygon 可以显示在地图上。
- 关闭弹窗后页面状态正常。
