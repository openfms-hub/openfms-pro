# Product Runtime v1.65 Google / 高德 / 百度基础切换 MVP 状态

## 状态

已实现，等待人工验收。

## 实现范围

- `MapSettings` / `MapProvider` 运行视图增加：
  - `adapter_kind`
  - `render_mode`
  - `runtime_warning`
- 后端支持已配置凭据并启用的 Google / 高德 / 百度 / Mapbox 供应商进入默认供应商链路。
- 对尚未接入真实 SDK 的第三方供应商使用 `placeholder` 渲染模式。
- `placeholder` 模式使用 OSM fallback 瓦片，避免地图页和历史轨迹页空白。
- `Map Settings` 页面显示供应商渲染模式和占位渲染提示。
- Web 地图页、历史轨迹页改为通过 `createMapAdapter` 工厂创建地图实例。

## 非目标

- 不接入真实 Google Maps JS SDK。
- 不接入真实高德 JSAPI。
- 不接入真实百度地图 JSAPI。
- 不验证真实第三方 API Key。
- 不实现地图瓦片代理。

## 验证

- Go 针对性测试：
  - `go test ./internal/service/repository ./internal/api/handler ./internal/api/router -run "MapSettings|MapProvider"`
- Web 地图相关单元测试：
  - `npm run test:unit -- src/test/pages/MapSettings.test.tsx src/test/utils/mapProviders.test.ts src/test/pages/MapPage.test.tsx src/test/pages/TrackHistory.test.tsx`

## 人工验收点

- Web 左上角版本显示为 `v1.65`。
- `Map Settings` 中 OSM 仍为默认且地图可正常显示。
- 未配置凭据的 Google / 高德 / 百度 / Mapbox 不能设为默认。
- 给高德或 Google 填写假凭据并启用后，可以设置为默认。
- 设置为默认后，地图页仍能打开，资产 marker、popup 正常。
- 历史轨迹页仍能回放轨迹。
- `Map Settings` 中该供应商显示 `placeholder` 渲染模式，并有占位渲染提示。
- API 响应仍不返回密钥明文。
