# OpenFMS 地图与 UI 平台抽象蓝图 v1

**版本：** 1.1
**日期：** 2026-07-16
**状态：** 平台架构蓝图，供地图能力、地图供应商、围栏绘制、轨迹展示、Web UI 体系和后续 Product Runtime 规划使用  

---

## 1. 目的

本文档总结 OpenFMS 在地图能力与 Web UI 体系上的长期抽象方向，回答以下问题：

- 当前 MapLibre 与未来 MapAdapter 的区别是什么。
- 后续接入 Google Maps、高德、百度、Mapbox 等地图时，业务页面应如何保持稳定。
- 放大、缩小、移动、标注、画线、画多边形、轨迹展示、围栏编辑等地图能力应如何统一。
- 中国地图场景下，WGS84、GCJ-02、BD-09 坐标系与纠偏策略应如何放置。
- MapCN 这类基于 MapLibre 的组件集合能否使用，应该放在哪一层。
- 后续引入 shadcn、Radix、Tailwind 或其他 UI 框架时，如何避免大规模重构。
- Web 平台如何逐步形成统一的 Design System，而不是每个页面各自实现控件。

本文档不是具体版本的 Implementation Plan。它定义方向、边界和演进原则，后续 v1.x / v2 可以按实际需求从中切出任务。

---

## 2. 当前基线

截至 2026-07-14，OpenFMS Web 地图能力主要基于 MapLibre GL。

当前典型使用位置包括：

- `web/src/pages/MapPage.tsx`：实时地图、资产标记、资产弹窗。
- `web/src/pages/TrackHistory.tsx`：历史轨迹、轨迹线、轨迹点、回放。
- `web/src/pages/Geofences.tsx`：围栏列表和固定示例围栏展示。
- `web/src/pages/MapSettings.tsx`：地图供应商和图层配置。

当前已具备的数据模型基础：

- `map_providers`
- `map_layers`
- `tenant_map_settings`

当前主要能力：

- 地图缩放、拖拽和视图移动。
- 资产 Marker 和 Popup。
- GeoJSON source + line layer 展示轨迹线。
- 轨迹点和回放标记。
- 基于瓦片 URL 模板的地图供应商配置。

当前仍缺少：

- 统一的 OpenFMS MapAdapter 接口。
- 高德、百度、Google Maps 官方 SDK 适配。
- 完整的交互式围栏绘制。
- 统一的地图覆盖物、事件、图层和绘制工具抽象。
- 坐标系转换与纠偏的统一运行时策略。
- 地图组件与资源工作台之间更稳定的组合模式。

---

## 3. 核心原则

### 3.1 MapLibre 是地图引擎，MapAdapter 是 OpenFMS 抽象层

MapLibre 是一个具体的第三方地图渲染引擎。它负责渲染地图、图层、Marker、Popup、GeoJSON source 和用户交互。

MapAdapter 是 OpenFMS 自己定义的地图能力接口。它负责把 OpenFMS 的业务语义翻译成具体地图引擎的调用。

```text
OpenFMS 地图业务页面
  -> OpenFMS MapAdapter
      -> MapLibreAdapter
      -> GoogleMapsAdapter
      -> AMapAdapter
      -> BaiduMapsAdapter
```

因此，MapAdapter 不是替代 MapLibre，而是隔离 MapLibre。

### 3.2 业务页面不直接绑定具体地图 SDK

长期目标是让实时地图、轨迹回放、围栏、告警地图、资产详情等页面优先调用 OpenFMS 自己的地图接口，而不是直接调用某个 SDK 的 API。

例如：

```ts
mapAdapter.focusPoint({ lng, lat, zoom: 14 })
mapAdapter.addAssetMarker(assetMarker)
mapAdapter.drawTrack(trackGeometry)
mapAdapter.startPolygonDrawing()
```

底层可以分别翻译为：

```text
MapLibreAdapter.focusPoint()
  -> map.flyTo(...)

AMapAdapter.focusPoint()
  -> amap.setZoomAndCenter(...)

BaiduMapsAdapter.focusPoint()
  -> bmap.centerAndZoom(...)
```

### 3.3 先稳定业务能力，再抽象地图适配器

OpenFMS 当前仍处于 v1.x 产品骨架建设阶段。地图抽象不宜过早做成庞大的通用框架。

推荐节奏：

- P0：继续使用 MapLibre，稳定实时地图、轨迹回放、围栏展示和地图设置。
- P1：在地图功能增强时逐步抽出 `MapAdapter`，先实现 `MapLibreAdapter`。
- P2：在真实项目需要 Google Maps、高德、百度时，再增加对应 Adapter。

### 3.4 坐标系统一由平台治理

地图业务不能把坐标纠偏散落在页面里。中国地图场景必须清晰区分：

- WGS84：GPS / 北斗原始定位常见坐标。
- GCJ-02：高德、腾讯、Google 中国区常见坐标。
- BD-09：百度地图坐标。

推荐长期策略：

- 数据库存储 canonical position，优先使用 WGS84 / PostGIS `geometry(Point, 4326)`。
- API 返回时明确坐标语义。
- Web 渲染前根据当前地图 Provider 的坐标系进行转换。
- MapAdapter 或 map runtime 负责调用统一坐标转换工具。
- 页面组件不直接写纠偏逻辑。

### 3.5 地图供应商切换不等于地图引擎切换

需要区分两类切换：

| 类型 | 示例 | 难度 | 说明 |
|---|---|---|---|
| MapLibre 兼容瓦片 / Style 切换 | OSM、MapTiler、Mapbox style、XYZ raster tile | 较低 | 仍由 MapLibre 渲染 |
| 地图 SDK / 引擎切换 | Google Maps JS、高德 JS、百度 JS | 较高 | 需要对应 Adapter |

因此，`map_providers` 和 `map_layers` 可以支持多种供应商配置，但不能假设所有供应商都只是换一个 `tile_url_template`。

---

## 4. MapAdapter 能力边界

### 4.1 P1 推荐接口范围

第一阶段 MapAdapter 不追求覆盖所有地图 SDK 能力，只覆盖 OpenFMS 业务已经需要的稳定能力。

推荐能力：

| 能力 | 说明 |
|---|---|
| `createMap` | 创建地图实例 |
| `destroy` | 销毁地图实例和事件监听 |
| `setCenter` | 设置中心点 |
| `setZoom` | 设置缩放 |
| `flyTo` / `focusPoint` | 聚焦资产、告警或轨迹点 |
| `fitBounds` | 适配轨迹、围栏或资产集合视野 |
| `addMarker` | 添加资产、告警、设备等标记 |
| `updateMarker` | 更新标记位置和状态 |
| `removeMarker` | 移除标记 |
| `openPopup` | 打开信息弹窗 |
| `addPolyline` | 绘制轨迹或线路 |
| `addPolygon` | 绘制围栏 |
| `setLayerVisible` | 控制图层显示 |
| `onMapClick` | 地图点击事件 |
| `onMarkerClick` | 标记点击事件 |

### 4.2 P2 扩展接口范围

后续根据业务成熟度再扩展：

| 能力 | 说明 |
|---|---|
| `startPointDrawing` | 交互式画点 |
| `startPolylineDrawing` | 交互式画线 |
| `startPolygonDrawing` | 交互式画多边形 |
| `startCircleDrawing` | 交互式画圆形围栏 |
| `editGeometry` | 编辑已有围栏 |
| `measureDistance` | 距离测量 |
| `measureArea` | 面积测量 |
| `clusterMarkers` | 标记聚合 |
| `heatmap` | 热力图 |
| `routePreview` | 路线规划预览 |

交互式绘制可以优先选择 MapLibre 生态中成熟的绘制库。是否使用 Terra Draw、Mapbox Draw 兼容库或自研轻量绘制工具，应在围栏编辑进入具体开发任务时再评估。

---

## 5. MapCN 的定位

MapCN 可以作为 OpenFMS 后续地图 UI 的参考或局部组件来源，但不应被理解为地图引擎。

MapCN 的定位：

- React 地图组件集合。
- 基于 MapLibre GL。
- 倾向 Tailwind / shadcn 风格。
- 适合参考地图控件、布局和交互模式。

它不能替代：

- MapLibre 引擎。
- Google Maps / 高德 / 百度官方 SDK。
- OpenFMS 自己的 MapAdapter。
- OpenFMS 的地图供应商授权、Key 管理和坐标系治理。

推荐方式：

```text
OpenFMS 地图业务组件
  -> OpenFMS Map Workspace / MapAdapter
  -> MapLibre GL
  -> 可配置地图供应商

MapCN
  -> 可参考 UI 组件和交互模式
  -> 不作为平台地图抽象的核心依赖
```

如果未来引入 MapCN，应先评估：

- 与当前 React / Vite / CSS 技术栈的兼容成本。
- 是否强依赖 Tailwind / shadcn。
- MapLibre 版本兼容性。
- 组件可维护性和许可证。
- 示例底图的商业授权限制。

---

## 6. Web UI Design System 方向

### 6.1 当前阶段不急于全面替换 UI 框架

OpenFMS v1.x 的重点是稳定业务骨架：

- 资源工作台。
- 统一分页和筛选。
- 详情抽屉。
- 地图与轨迹。
- 告警处置。
- 媒体证据。
- 组织范围。
- 设备和未知设备治理。

因此，当前不建议为了视觉升级立即大规模引入 shadcn / Tailwind / Radix 并重构页面。

### 6.2 先抽象 OpenFMS 业务组件

Web 页面应优先沉淀 OpenFMS 自己的业务组件：

| 组件 | 作用 |
|---|---|
| `ResourceWorkspace` | 资源列表统一工作台 |
| `FilterBar` | 筛选区 |
| `DataTable` | 表格、分页、空态、加载态 |
| `DetailDrawer` | 详情抽屉 |
| `StatusBadge` | 状态表达 |
| `ActionToolbar` | 批量和行级操作 |
| `FormField` | 表单字段布局 |
| `MapWorkspace` | 地图工作台布局 |
| `MediaPreview` | 图片、视频、不可用状态预览 |
| `AlertTimeline` | 告警处置时间线 |

页面依赖这些 OpenFMS 组件，而不是到处直接依赖某个 UI 框架。

### 6.3 UI 框架是底层实现，不是产品架构

未来可以引入：

- shadcn/ui
- Radix UI
- Tailwind CSS
- TanStack Table
- 其他成熟组件库

但它们应该位于底层：

```text
OpenFMS 页面
  -> OpenFMS 业务组件
      -> OpenFMS 基础 UI 组件
          -> shadcn / Radix / Tailwind / 其他实现
```

这样未来更换视觉系统、做主题、做暗色模式、做客户定制时，不会把每个业务页面都推倒重来。

### 6.4 平台统一体验优先

OpenFMS 面向自部署企业用户，Web 平台应优先追求：

- 信息密度适中。
- 操作路径稳定。
- 表格、筛选、分页、详情、状态表达一致。
- 地图、轨迹、告警、视频之间上下文清晰。
- 桌面浏览器体验优先。
- 移动 Web 保持可用，但不作为现阶段深度优化重点。

未来如需为不同企业或行业快速开发应用功能，应在统一平台体验之上做配置化、模块化和行业扩展，而不是复制多套完全不同的 UI。

---

## 7. 地图与 UI 的组合关系

地图能力不应孤立存在。它应作为资源工作台和业务详情的一部分。

典型组合：

```text
实时地图
  -> 顶部全局组织范围
  -> 地图 Provider / 图层切换
  -> 资产 Marker
  -> 资产 Popup / 右侧详情抽屉
  -> 告警 / 围栏 / 轨迹叠加

轨迹回放
  -> 资源选择
  -> 时间范围
  -> 轨迹线
  -> 回放控制
  -> 停车 / 告警 / 事件点

围栏管理
  -> 围栏列表工作台
  -> 围栏详情
  -> 地图绘制 / 编辑模式
  -> 规则关联

告警详情
  -> 告警基础信息
  -> 告警位置地图
  -> 关联轨迹
  -> 事件视频 / 抓拍
  -> 处置时间线
```

地图页面、资源列表、详情抽屉和媒体证据应保持相同的视觉语言和交互规律。

### 7.1 地图资产面板

实时地图不能只依赖地图上的 Marker。企业客户资产数量变多后，用户需要通过列表、筛选、搜索和状态快速定位资产；但这不代表要把资产塞进组织树，也不代表顶部全局组织范围选择器要承担资产选择职责。

OpenFMS 推荐在实时地图中引入 **地图资产面板**，作为地图页内的资源操作层。

职责分层：

| 层级 | 职责 | 不应承担的职责 |
|---|---|---|
| 顶部全局组织范围选择器 | 定义当前用户查看数据的最大组织范围 | 不展示资产节点，不作为资产列表 |
| 地图资产面板 | 在当前组织范围内检索、筛选、选择和定位资产 | 不突破顶部组织范围，不替代组织权限 |
| 地图 Marker / Popup / Drawer | 展示空间位置、状态、轻量上下文和详情入口 | 不承载完整资源管理列表 |

交互关系：

```mermaid
flowchart LR
  A["顶部全局组织范围"] --> B["地图资产面板"]
  B --> C["资产搜索 / 状态筛选 / 类型筛选"]
  B --> D["资产列表 / 分组 / 选择态"]
  D --> E["地图聚焦资产 Marker"]
  E --> F["资产 Popup"]
  F --> G["右侧详情抽屉或资产详情页"]
  A --> H["地图 Marker 数据范围"]
```

关键规则：

- 组织树只表达组织结构和权限范围，不混入资产节点。
- 顶部全局组织范围是最大可见范围；地图资产面板内的组织筛选只能选择其子集。
- 地图资产面板显示的资产、地图 Marker、全局搜索结果必须遵循同一 scope 规则。
- 点击资产面板中的资产，应聚焦地图、打开对应 Marker 的 Popup，并可进一步打开右侧详情抽屉。
- 点击地图 Marker，应反向选中或高亮资产面板中的对应资产。
- 资产状态可以通过列表状态、图标颜色、Marker 样式和告警标识共同表达。

P1 最小能力：

- 资产关键词搜索。
- 在线状态、运行状态、告警状态筛选。
- 资产类型筛选。
- 当前组织范围内的资产列表。
- 点击列表资产定位地图并打开 Popup。

P2 增强能力：

- 资产分组、线路、任务、风险名单等运营集合筛选。
- 大量资产下的虚拟滚动、地图聚合和批量操作。
- 保存视图，例如“今日高风险车辆”“离线超过 24 小时”“机场车队运行中车辆”。
- 可停靠/收起/浮动的地图资产面板。

地图资产面板是实时地图工作台的一部分，不等同于资产中心的完整 Resource Workspace。资产建档、批量导入、绑定设备、详情维护等主流程仍应回到资产中心。

---

## 8. 推荐演进路线

### 8.1 v1.x

- 继续使用 MapLibre 作为默认地图引擎。
- 完善地图供应商配置和默认地图体验。
- 继续沉淀 `ResourceWorkspace`、详情抽屉、筛选、分页等业务组件。
- 地图页面优先支持资产标记、弹窗、轨迹线、回放、基础图层切换。
- 实时地图应引入地图资产面板，用于大量资产场景下的资产检索、筛选、定位和状态浏览。
- 围栏先保持展示和基础管理，交互式绘制进入后续任务。

### 8.2 v2 前后

- 抽出 `MapAdapter` 接口。
- 先实现 `MapLibreAdapter`，把现有地图页面逐步迁移到统一接口。
- 建立坐标转换工具和地图 Provider runtime 策略。
- 评估 shadcn / Radix / Tailwind 是否作为基础 UI 实现层。
- 形成 OpenFMS Design System 第一版。

### 8.3 v2+

- 根据真实客户项目需要，引入 `AMapAdapter`、`BaiduMapsAdapter`、`GoogleMapsAdapter`。
- 增强围栏绘制、路线规划、测距、面积、聚合、热力图等高级地图能力。
- 支持更多行业 UI 扩展和模块化应用装配。
- 支持更成熟的主题、暗色模式、品牌定制和桌面工作台布局。

---

## 9. 暂不做的事情

当前不建议：

- 立即重写所有地图页面为完整 MapAdapter 架构。
- 立即同时接入 Google Maps、高德、百度多个官方 SDK。
- 立即引入 Tailwind + shadcn 并重构全部 Web 页面。
- 将 MapCN 作为平台地图核心依赖。
- 在业务页面中散落坐标纠偏逻辑。
- 为了未来能力提前引入过重的地图或 UI 平台复杂度。

---

## 10. 与其他蓝图的关系

- [Web Platform Blueprint v1](web-platform-blueprint-v1.md)：定义 Web 应用层功能骨架。
- [Product Workspace UX Baseline v1](product-workspace-ux-baseline-v1.md)：定义资源工作台 UX 基线。
- [OpenFMS 视频与多媒体蓝图 v1](video-media-blueprint-v1.md)：定义媒体证据、预览、通道和存储边界。
- [OpenFMS 数据模型蓝图 v1](data-model-blueprint-v1.md)：定义地图供应商、资产、设备、事件、告警等数据基础。

本文档补充的是地图运行时抽象和 UI 体系抽象，重点保护 Web 平台后续演进的稳定性。
