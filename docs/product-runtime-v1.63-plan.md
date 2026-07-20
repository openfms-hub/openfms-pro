# Product Runtime v1.63 MapAdapter 抽象 MVP 计划

## 背景

OpenFMS 当前地图能力主要基于现有 Web 地图实现，已经支持资产 marker、地图弹窗、轨迹回放、围栏展示等基础能力。后续要支持 Google Maps、高德、百度等多地图供应商，不能继续让业务页面直接依赖某一个地图引擎的 API。

v1.63 的目标不是立即接入多个地图供应商，而是先建立 `MapAdapter` 抽象边界，把现有地图调用收敛到统一接口，为 v1.64/v1.65 的供应商配置与真实切换做准备。

## 关于 API Key 的判断

v1.63 不强依赖 Google / 高德 / 百度 API Key。

原因：

- 本版只做抽象层和现有 MapLibre 适配，仍使用当前可运行的默认地图能力。
- 提前引入真实第三方 Key 会把版本风险扩大到账号、配额、域名白名单、计费、安全密钥和跨网络访问等问题。
- 多地图供应商真正需要 Key 的阶段是：
  - v1.64：地图供应商与 API Key 配置。
  - v1.65：Google / 高德 / 百度基础切换。

建议你可以现在开始申请 Key，但不阻塞 v1.63 开发。

### Key 准备建议

#### Google Maps

- 可以先用 Google Maps JavaScript API 的 Demo Key 做原型验证，但它只适合测试/原型，不适合生产。
- 标准 API Key 通常需要 Google Cloud 项目、启用 Maps JavaScript API、配置结算账号，并对 Key 做来源域名和 API 限制。
- 建议只在 v1.65 前准备，不在 v1.63 写入代码或仓库。

#### 高德地图

- 需要注册高德开放平台开发者账号，创建应用，添加 Web 端 JSAPI Key。
- 新申请的 JSAPI Key 通常需要配套安全密钥 `jscode`。
- 高德官方更推荐通过代理服务器携带安全密钥，不建议在前端明文放置安全密钥。
- v1.64 需要预留“公开 key + 服务端代理/安全密钥”的配置模型。

#### 百度地图

- 可作为 v1.65 的补充供应商接入。
- 由于百度地图 JSAPI 通常使用 AK 和白名单策略，建议等 v1.64 配置模型确定后再接入。

## 设计原则

- 业务页面不直接调用具体地图引擎 API。
- 现有 MapLibre 能力必须继续稳定运行。
- 先抽象“OpenFMS 当前真正需要的地图能力”，不一次性覆盖所有地图 API。
- 坐标数据仍以 OpenFMS 内部标准为准：
  - 后端存储以 WGS84 为基础。
  - 展示层根据地图供应商要求进行坐标转换或使用 display position。
- MapAdapter 是 Web 层抽象，不替代后端地图供应商配置、API Key 管理和坐标治理。
- 适配层要支持后续扩展，但 v1.63 不做过度通用化。

## 范围

### Web

新增或整理地图抽象层，建议位置：

- `web/src/map/`
- 或 `web/src/components/map/adapter/`

建议核心接口：

```ts
type MapPoint = {
  lng: number
  lat: number
  coordSystem?: 'wgs84' | 'gcj02' | 'bd09'
}

type MapViewport = {
  center: MapPoint
  zoom: number
}

type MapMarkerInput = {
  id: string
  position: MapPoint
  title?: string
  status?: string
  payload?: unknown
}

type MapPolylineInput = {
  id: string
  points: MapPoint[]
  color?: string
  width?: number
}

type MapPolygonInput = {
  id: string
  points: MapPoint[]
  color?: string
  fillColor?: string
}
```

MapAdapter P0 能力：

- 初始化地图。
- 销毁地图。
- 设置中心点和缩放级别。
- fit bounds。
- 添加/更新/删除 marker。
- marker click 回调。
- 添加/更新/删除 polyline。
- 添加/更新/删除 polygon。
- 弹窗或业务层 popup 挂载点。
- resize。

### MapLibreAdapter

- 将当前地图页、轨迹回放、围栏展示中依赖 MapLibre 的核心调用，逐步收敛到 `MapLibreAdapter`。
- v1.63 只要求当前已实现页面行为不回退：
  - 地图页资产 marker 可展示。
  - 点击 marker 可显示资产信息。
  - 轨迹线可展示。
  - 围栏几何可展示。

### 页面接入

优先接入以下页面：

- Map 页面。
- Track History 页面。
- Geofences 页面中已有地图预览或几何展示部分。

如果某个页面地图代码耦合较重，本版允许先建立 wrapper，不强制一次性完全替换所有内部实现。

## 不做

- 不接入真实 Google Maps。
- 不接入真实高德地图。
- 不接入真实百度地图。
- 不新增地图 API Key 管理页面。
- 不实现坐标纠偏后台服务。
- 不实现路径规划、导航、地理编码、逆地理编码。
- 不实现地图供应商计费统计。
- 不重做地图页整体 UI。

## 验收点

1. Web 左上角显示 `v1.63`。
2. 地图页可正常加载。
3. 地图页可显示当前组织范围下的资产 marker。
4. 点击资产 marker 可显示资产信息弹窗。
5. 切换顶部全局组织范围后，地图资产显示仍符合组织范围规则。
6. 历史轨迹页面可正常显示轨迹线和点。
7. 围栏相关页面不出现地图渲染错误。
8. MapLibre 仍是当前默认地图引擎。
9. 没有要求配置 Google / 高德 / 百度 Key。

## 实施任务

### Task 1：梳理当前地图调用点

- 查找 Web 中直接依赖 MapLibre、地图容器、marker、popup、polyline、polygon 的位置。
- 标记哪些属于地图页，哪些属于轨迹/围栏。

### Task 2：定义 MapAdapter 类型与工具函数

- 新增 MapAdapter 类型定义。
- 定义 OpenFMS 内部地图点、线、面输入结构。
- 明确坐标字段命名：
  - `lng`
  - `lat`
  - `coordSystem`

### Task 3：实现 MapLibreAdapter

- 把 MapLibre 初始化、图层、source、marker、popup 等操作封装到 adapter。
- 保持现有视觉和交互不变。

### Task 4：地图页接入 Adapter

- 地图页通过 adapter 管理 marker。
- marker click 后仍显示现有资产信息。
- 保持组织范围、资产列表和地图联动逻辑不变。

### Task 5：轨迹与围栏最小接入

- 轨迹线绘制使用 adapter 或 adapter wrapper。
- 围栏几何绘制使用 adapter 或 adapter wrapper。
- 若完整迁移风险偏大，可先用兼容层包住现有实现。

### Task 6：版本、文档与验证

- 更新 `VERSION` 为 `v1.63`。
- 新增 `docs/product-runtime-v1.63-status.md`。
- 更新 `docs/README.md` 索引。
- Docker rebuild，支持你手工验收。

## 自动验证建议

- Web：
  - `npm run build`
  - 相关页面测试：
    - Map 页面基础渲染。
    - Track History 页面轨迹渲染。
    - Geofence 页面不回退。
- Docker：
  - `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- 手工：
  - 地图页 marker。
  - marker popup。
  - 轨迹回放。
  - 围栏页面。

## 风险与控制

- 风险：地图代码容易牵动页面交互。
  - 控制：v1.63 不做 UI 重构，只替换底层地图调用边界。
- 风险：抽象过度导致当前 MapLibre 体验退化。
  - 控制：只抽象 OpenFMS 已使用的能力，不追求覆盖所有地图供应商特性。
- 风险：不同地图供应商坐标系不一致。
  - 控制：v1.63 只定义接口字段和 coordSystem，不实现完整纠偏服务。

## 后续关系

- v1.64：地图供应商与 API Key 配置。
- v1.65：Google / 高德 / 百度基础切换。
- v1.66：轨迹 / 围栏适配多地图。
- v1.67：资产图标与 marker 规则。

## 参考

- Google Maps JavaScript API 官方文档说明 Maps JavaScript API 需要 API Key，标准生产 Key 需要账号、启用 API 和结算配置；也提供仅适合原型验证的 Demo Key。
- Google Maps Platform 价格页显示不同 API/SKU 有免费使用额度和阶梯价格，真实产品接入前应设置预算和 Key 限制。
- 高德 JSAPI 官方文档说明 Web JSAPI Key 需要在开放平台创建应用并添加 Key，新申请 Key 需要配套安全密钥 `jscode`，并推荐通过代理服务器方式使用安全密钥。
