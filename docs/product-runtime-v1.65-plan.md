# Product Runtime v1.65 Google / 高德 / 百度基础切换 MVP 计划

## 背景

v1.63 已建立 `MapAdapter` 抽象，v1.64 已建立租户级地图供应商配置与 API Key 状态管理。v1.65 的目标是让地图供应商配置进一步进入运行链路：当供应商已启用且凭据状态满足要求时，系统可以把它作为默认地图供应商，并让地图页、历史轨迹页继续通过统一 MapAdapter 正常运行。

当前用户的第三方地图 Key 仍可能尚未申请完成，因此本版本不依赖真实 Google / 高德 / 百度 Key，不接入真实第三方 JS SDK。

## 目标

- 支持 Google / 高德 / 百度 / Mapbox 在“已启用 + 已配置凭据”的情况下成为候选默认供应商。
- Web 地图页和历史轨迹页继续只依赖 `MapAdapter`，不直接依赖具体地图 SDK。
- 对未实现真实 SDK 的供应商提供明确的 P0 占位渲染策略，避免页面空白。
- OSM 继续作为稳定 fallback。
- `Map Settings` 页面清楚表达：
  - 配置状态。
  - 当前是否可设为默认。
  - 当前是否为 P0 占位渲染，而不是真实供应商渲染。

## 非目标

- 不接入真实 Google Maps JS SDK。
- 不接入真实高德 JSAPI。
- 不接入真实百度地图 JSAPI。
- 不实现地图供应商插件市场。
- 不实现服务端地图代理或瓦片转发。
- 不做生产级第三方 Key 校验。

## 技术方案

### 1. 后端运行契约

扩展 `MapSettings` / `MapProvider` 运行视图：

- `adapter_kind`：前端应使用的适配器类型。
  - `maplibre_raster`
  - `sdk_placeholder`
- `render_mode`：当前渲染模式。
  - `native`
  - `placeholder`
  - `fallback`
- `runtime_warning`：可选运行提示。

P0 规则：

- OSM 使用 `maplibre_raster` + `native`。
- Google / 高德 / 百度 / Mapbox 若启用且凭据完整，但尚未有真实 SDK 实现，则允许设置为默认，但返回：
  - `adapter_kind = maplibre_raster`
  - `render_mode = placeholder`
  - 使用 OSM fallback 瓦片保持地图可见
  - 保留目标供应商的 `display_coord_system` 和纠偏提示
- 未启用或凭据不完整的供应商仍不能设为默认。

### 2. Web MapAdapter 工厂

新增统一入口：

- `createMapAdapter(options)`

页面不直接调用 `createMapLibreAdapter`，而是调用工厂。v1.65 工厂仍主要返回 `MapLibreAdapter`，但会根据 `adapter_kind` / `render_mode` 生成稳定的基础样式。

### 3. 用户体验

`Map Settings` 页面增加运行模式提示：

- `Native`
- `Placeholder`
- `Fallback`

当第三方供应商处于 placeholder 模式时，明确提示“当前为占位渲染，真实供应商 SDK 将在后续版本接入”。

## 验收点

- OSM 默认地图仍正常显示。
- 高德 / Google / 百度在未配置凭据时不能设为默认。
- 配置假凭据并启用后，可将对应供应商设为默认。
- 设为默认后，地图页和历史轨迹页不空白，marker、popup、轨迹线仍可用。
- `Map Settings` 能看到该供应商为 placeholder 渲染模式。
- API 响应仍不暴露密钥明文。

## 风险与约束

- placeholder 不代表真实第三方地图已接入，只是为了提前打通供应商配置、默认选择、坐标系和 MapAdapter 运行链路。
- 中国地图供应商涉及坐标系纠偏，仍需继续坚持 `display_position` 优先的规则。
- v1.66 之后轨迹、围栏等地图工具能力必须继续走 MapAdapter，不允许页面直接绑定具体地图 SDK。
