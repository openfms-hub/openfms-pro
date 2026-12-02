# v1.91 Task 5 Google Maps JavaScript API 适配器交接

- 状态：实现与单测已提交（`0026c96`）；**未用真实 Google Key 验证**，只做过 SDK mock 单测。Task 5 必须标为“**未验证（仅 SDK mock 单测）**”，不得宣称适配器可用。
- 负责人及接收者：Task 5 专项（Venus）→ 总指挥 Agent 779eac7。
- 基线提交：`1f29978`（本地 main，未推送）；分支：`codex/v1.91-task5-google`；worktree：`v191-task5-google`。
- 提交：`0026c96`（feat(map): add Google Maps JS adapter, SDK loader and factory selection）。

## 改了什么

- `web/src/map/googleAdapter.ts`（新建）：`MapAdapter` 全量实现。标记用 `OverlayView` 保留调用方传入的 DOM 元素（`MapPage` 会原地改它），弹窗用 `InfoWindow`，折线/多边形用 `Polyline`/`Polygon`，`fitBounds`（单点用 `setCenter`+`setZoom`，多点用 `LatLngBounds`+`fitBounds`，`maxZoom` 用 `idle` 事件钳制），缩放控件用 `setOptions({ zoomControl: true, zoomControlOptions: { position } })`（构造时 `disableDefaultUI: true`），`resize` 用 `google.maps.event.trigger(map, 'resize')`，`destroy` 清理标记/折线/多边形/监听器并用 `container.replaceChildren()` 清空 Google 注入的 DOM（Google 无 `destroy()`）。
- `web/src/map/googleTypes.ts`（新建）：本适配器用到的 Google Maps JS API 子集（core `maps` 库，无需 `importLibrary()`）。**修正了草稿里 `InfoWindow.open({ map })` 的错误**：真实签名是 `open(map?, anchor?)`。
- `web/src/map/mapRuntime.ts`：新增 `loadGoogle`。用 `callback=__openfmsGoogleReady` 加载 `https://maps.googleapis.com/maps/api/js`，以“回调触发 且 `window.google.maps.Map` 存在”为就绪条件；超时/失败/脚本错误时清理回调与缓存并回退 OSM（沿用现有 `runtime_warning` 提示，不出现空白地图）。`switch` 增加 `google_maps_js` 分支，替换原先 `default` 里的“浏览器端暂不支持”回退。
- `web/src/map/adapterFactory.ts`：`adapter_kind === 'google_maps_js' && render_mode === 'native'` 且 `window.google.maps.Map` 存在时选 `GoogleAdapter`；SDK 不在页面上则回退 OSM（与 AMap/BMapGL 同构）。页面（地图/轨迹/围栏）没有按供应商写分支，无需改动。
- 坐标：`toGoogleLatLng` 原样透传 WGS84，不做 GCJ-02/BD-09 转换，保持“境内 Google 自身有偏移、不补偿、仅面向海外”的注释口径。
- 单测：`googleAdapter.test.ts`（14 个）、`mapRuntime.test.ts`（+4 个 Google 加载器用例，并把原“google 无浏览器适配器”用例改为 `mapbox_js`）、`adapterFactory.test.ts`（+1 个工厂选择用例）。

### 对来源不明草稿的采纳与改动

工作区原有两份未跟踪草稿（`googleAdapter.ts` 约 235 行、`googleTypes.ts` 约 40 行）。逐行对照 `MapAdapter` 接口与 Google Maps JS API 后：

- **采纳**：`OverlayView` 保留调用方 DOM 元素、`LatLngBounds`+`fitBounds`、`idle` 钳制 `maxZoom`、`setOptions` 加缩放控件、`closeclick` 复位弹窗状态、单一弹窗抢占、`destroy` 用 `replaceChildren()`、WGS84 不转换。
- **修正**：`InfoWindow.open({ map })` → `open(map)`（草稿把 Google 的 `open(map?, anchor?)` 写成了对象参数，真实 SDK 上会不显示弹窗）。类型层同步改为 `open(map: GoogleMap, anchor?: unknown)`。
- **补齐**：工厂选择分支、`resolveMapRuntime` 的 `loadGoogle`（草稿没有加载器）、`window.google` 全局声明、`resetMapRuntimeForTests` 清理 Google 回调与缓存、完整单测。

## 验证命令与结果（全部在 `web/` 下执行）

| 命令 | 结果 |
| --- | --- |
| `npx tsc --project tsconfig.build.json` | 通过，无输出 |
| `npx eslint . --ext ts,tsx` | 通过，退出码 0 |
| `npx vitest run --coverage.enabled=false` | 58 个文件、**500/500** 通过 |

- 覆盖率门禁：未跑。合并前 main 上的覆盖率门禁本来就失败（functions 68.16%、branches 73.51%），不是本任务回归，阈值未降低。
- `tsc --project tsconfig.test.json --noEmit` 有既有 fixture 报错（`node:fs`、`Alerts.test.tsx`、`adapterFactory.test.ts` 里既有的 `window.BMapGL = { Map, Point }` 多余属性等），不是本任务引入；本任务新增/修改文件的类型错误已清零。

## 证据边界

- **已实证**（SDK mock 单测）：加载器成功/超时/失败清理与回退、工厂选择、坐标透传、标记/弹窗（含 `closeclick` 同步、单一弹窗抢占）/折线/多边形/`fitBounds`/`destroy`。这些只证明“mock 假设成立时行为正确”。
- **推断/未实证**：以下全部未用真实 Google Key 验证，mock 中的类名、方法名、事件名（`tilesloaded`、`idle`、`closeclick`、`OverlayView` 回调、`InfoWindow.open(map)` 签名）来自官方参考，不等于真实验证。

## 未验证项清单（Task 5 必须保持“未验证”状态）

1. 真实 SDK 加载（`https://maps.googleapis.com/maps/api/js` 是否按预期回调）。
2. 底图渲染（Google 瓦片是否显示）。
3. 标记位置（WGS84 点落在 Google 底图的实际位置）。
4. 弹窗（打开、× 关闭后重开、多标记抢占后重开）。
5. 轨迹线（`/tracks` 折线）。
6. 围栏多边形（`/geofences` 预览）。
7. 运行期鉴权失败（脚本加载成功但瓦片/请求被拒）是否回退 OSM——`loadGoogle` 只覆盖“加载失败/超时”，不覆盖“Key 无效但脚本可加载”。
8. 国内网络可达性（国内通常访问不了 Google，适配器仅面向海外设备）。
9. `tilesloaded`、`event.trigger('resize')` 在真实 SDK 上的行为。

## 遗留风险

- Google 无 `destroy()`，`destroy` 用 `container.replaceChildren()` 清空 DOM；若后续 Google 在该容器上还有跨实例状态，需再确认。
- `fitBounds` 的 `maxZoom` 依赖 `idle` 事件钳制，真实 SDK 上 `idle` 的触发时机未验证。
- 后端 `MapProviderNativeAdapterKind("google")` 仍返回 `""`，所以 Google 配置齐全时 `/map-settings` 仍返回 `render_mode=placeholder`（`sdk` 字段会返回）；前端 `resolveMapRuntime` 加载成功后改报 `native`。设置页对 Google 仍显示 Placeholder，与 Task 7 遗留 1（高德/百度已解决、Google 未解决）一致，属后端收口范畴，本任务按约束未改后端通路。
- 覆盖率门禁与既有 `tsconfig.test.json` fixture 报错不是本任务引入，如实记录。

## 下一步

- 建议由 Tyr 独立审查适配器与加载器（对照 `MapAdapter` 接口和 Google Maps JS API 官方参考）。
- 若后续拿到真实 Google Key 且网络可达，用隔离 Compose 项目/端口/卷做浏览器验证（密钥不落盘），再更新本交接与 status 的“未验证”状态。
- 合并 main、人工验收、主线审核、远程推送均未执行，按当次授权处理。
