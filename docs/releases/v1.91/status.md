# OpenFMS v1.91 状态

**状态:** 实现中：Task 2、Task 6 已合并 main 并推送；Task 3（高德）、默认图层修复、坐标范围过滤已合入 main 并推送，高德已用真实 Key 做过浏览器验证（见“2026-12-01 验证与修复”）；Task 4（百度）已合入 main（`d03f018`）并推送，百度已用真实 Key 做过浏览器验证并通过用户人工验收；Task 5（Google）已实现并合入 main（`0026c96`，合并 `8f6cdb0`）并推送，**未用真实 Key 验证（仅 SDK mock 单测）**；Task 7 清理（`e6ca579`、`1004c5a`）已合入 main 并推送；计划与 design 待主线审核
**更新日期:** 2026-12-04（已对照 git 历史同步合并与推送状态）
**已提交基线:** `main` 与 `origin/main` 同步（2026-12-04 为 `2c1e247`，VERSION=v1.90）；v1.91 的 Task 2–7 提交均已在 origin/main。`deploy` 栈仍运行 `218f96a`，不含这些改动，收口时由集成负责人重建
**计划:** [plan.md](plan.md)

## 当前结论

- 用户已确认：坐标转换在前端适配器内实现，API 只返回 WGS84；v1.91 采用系统级 Key（admin 账号创建和维护），多租户自建 Key、系统 Key 回退和积分计量留待后续。
- 交付顺序为高德、百度、Google，各自独立提交。
- 用户正在申请高德 Web JS Key 与安全密钥、百度浏览器端 ak、Google Maps Key；高德、百度已有真实 Key 的浏览器验证证据（见下），Google 尚无。

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 设计与 Key 通路 | **设计完成，决策已确认，待主线审核** | [design.md](design.md)：不需要 DDL；浏览器端 Key 经 `/map-settings` 的 `sdk` 字段只下发默认供应商的；高德 `security_js_code` 推荐 Backend 代理 + 短期令牌，不下发浏览器；SDK 加载走 `resolveMapRuntime`，失败回退 OSM；Key 取值收敛为 `ResolveBrowserCredentials`。4 个决策已由用户确认（design 第 5 节），令牌派生已细化；其余待主线审核。限制：全部来自读代码，三家 SDK 的加载与鉴权失败行为、高德代理路径清单均未用真实 Key 验证；Task 3 起不得在审核通过前写适配器代码。 |
| Task 2 坐标转换模块 | **已合并 main（`bc5c54a`）并推送** | 新增 `web/src/utils/coordTransform.ts`（WGS84↔GCJ-02↔BD-09，境外不转换）；`selectDisplayPoint` 无 `display_position` 时自动转换，不再丢点；新增 `getDrawCoordSystem`：后端 `render_mode` 为 `placeholder`/`fallback` 时底图是 OSM（WGS84），按 WGS84 绘点，避免 `gcj02`/`bd09` 点在 OSM 上偏数百米。验证：web 单元测试 422/422、`tsc --project tsconfig.build.json`、lint 通过。限制：单测是性质测试（偏移量级、往返误差、境外不变），没有与高德/百度官方坐标逐点比对，需真实 Key 的浏览器验证；`tsc` 默认配置在 `src/test/pages` 下有既有的 fixture 类型报错（本任务未改这些文件）。 |
| Task 3 高德适配器 | **已合入 main（`8c79f19`）并推送；真实高德 Key 浏览器验证部分通过，见“2026-12-01 验证与修复”** | 提交：`765d8df` 令牌签名器；`75542a7` `ResolveBrowserCredentials`；`6d6cb3c` `/map-settings` 返回 `sdk` 并放宽为登录即可读；`ee2c35d` `MapPage` 只对 `/asset-marker-rules` 保留 `dictionary:read` 门控；`5033585` 高德代理 `/api/map-proxy/amap/{token}/*`；`2da9a4f` SDK 加载器与 `resolveMapRuntime`；`b25337c` 高德适配器与工厂分支；`90e0a5a` `getDrawCoordSystem` 恒为 `wgs84`；`adde225` 三个页面先解析运行时再建地图。自动化验证：Go 在 Docker 内 gofmt、vet、`-race` 测试通过（handler、auth、repository、router 包）；web tsc、lint 无报错，单元测试 56 个文件 460/460。测试里发现并修复：代理路径白名单可被 `%2e%2e` 绕过（现解码后再校验）；SDK 缺失时工厂回退 OSM 却仍报告 `amap_js`。**未验证（2026-12-01 前的清单，最新结论以“2026-12-01 验证与修复”为准）：** ① 代理路径白名单来自高德文档，不是真实 SDK 流量，且只放行 GET；② 高德 JS API 2.0 的类名、方法名、事件名（`complete`、`close`、`AMap.ToolBar`、`setBounds` 参数）只对 mock 测试；③ 坐标是否与高德实际位置一致；④ Key 无效时是否回退——2026-12-01 实测：SDK 加载失败路径会回退 OSM 并提示；运行期鉴权失败未验证；⑤ 三个页面没有页面级的回退提示测试，也没在浏览器里看过；⑥ 限流是单进程内存；⑦ 令牌出现在 Nginx 访问日志中，脱敏未评估；⑧ `east_ops` 读 `/map-settings` 未在运行环境验证。行为变化：详情面板与轨迹折线改用原始 WGS84 坐标，不再用 `display_position`（GCJ-02），面板里显示的坐标数字随之改变。design 与计划仍待主线审核，而代码已按用户确认的 4 个决策写完，主线审核时需一并复核。 |
| Task 4 百度适配器 | **已合入 main（`d03f018`）并推送；真实百度 Key 浏览器验证与用户人工验收通过，遗留项见下** | 交接 [task4-baidu-2026-12-01.md](handoffs/task4-baidu-2026-12-01.md)。提交：`ded6c03` BMapGL 运行时与适配器；`1030016` 工厂选择测试；`f17d0c3` 修复 SDK 加载（百度 loader 不带 `callback` 时用 `document.write`，动态插入的脚本里不生效，`window.BMapGL` 不会出现；现在带 `callback=__openfmsBmapReady`，以回调触发且 `BMapGL.Map` 存在为就绪）；`6f4c144` 修复 Popup 开关状态（用户点 InfoWindow 自带的 × 关闭后，再点同一标记要点第二次才打开）。验证：web 单元测试 481/481、tsc、lint 通过。**真实浏览器（隔离栈）**：SDK 加载、百度底图、标记、Popup 开关（含被另一个标记抢占后重开）、滚轮缩放、`/tracks` 折线（沪A1002 共 1258 点，高德下同一数据拓扑一致）、`/geofences` 预览均通过。**用户人工验收**：可切到百度并切回高德；`/map`、`/tracks`、`/geofences` 地图随供应商切换；切换时未发现无标记；Popup 开关、缩放、五地标位置正常。限制：① 整页重载后偶发 0 个标记，只出现过 1 次，之后连续 7 次及人工验收均未复现，**原因未确认**；② `tilesloaded`、`checkResize` 未专门验证；③ 运行期鉴权失败（脚本加载成功但瓦片被拒）未验证；④ Popup 样式有待优化（用户反馈，留待后续）；⑤ 被覆盖标记的重开用了 DOM `click()`，不等于真实鼠标点击；⑥ 百度官方已将 GL v1.0 标为历史维护版本，是否升级 4.0 待决策；⑦ 百度 Referer 白名单目前为 `*`，**上线前须收紧到具体域名**；⑧ web 全局覆盖率门禁在合并前的 main 上就失败（functions 68.16%、branches 73.51%），不是本任务回归，阈值未改。 |
| Task 5 Google 适配器 | **真实 Key 部分验证（2026-12-04，见“2026-12-04 Google 真实 Key 验证”）；已合入 main 并推送（`0026c96`，合并 `8f6cdb0`；`0157ace` 让 Google 凭据已配置时 render_mode 报告 native）** | 交接 [task5-google-2026-12-02.md](handoffs/task5-google-2026-12-02.md)。提交：`0026c96`（`googleAdapter.ts`、`googleTypes.ts`、`mapRuntime.ts` 新增 `loadGoogle`、`adapterFactory.ts` 工厂分支，附单测）。坐标：WGS84 原样透传不转换（境内 Google 自身有偏移，不补偿，仅面向海外）。验证：web 单元测试 58 个文件 **500/500**、`tsc --project tsconfig.build.json`、lint 通过。修复草稿 `InfoWindow.open({ map })` → `open(map)`。**未验证项（未用真实 Google Key，且当前网络无法确认可访问 Google）**：真实 SDK 加载、底图渲染、标记位置、弹窗、轨迹线、围栏多边形、运行期鉴权失败（脚本可加载但瓦片被拒）、国内网络可达性；`tilesloaded`、`event.trigger('resize')` 在真实 SDK 上的行为未验证。仅凭 mock 单测**不得宣称可用**。下一步建议由 Tyr 独立审查。 |
| Task 6 地图页噪声修复 | **已合并 main（`bc5c54a`）并推送** | 后端：`GET /devices` 新增 `latest_telemetry_at`（`ListDevicesWorkspace` 内一次分组 `MAX(ts)` 查询，走 `idx_telemetry_observations_device_ts`）；仅列表接口填充，单设备接口为 null。前端：`MapPage` 在 `latest_telemetry_at===null` 且无 `latest_telemetry` 时跳过 `/location`；无 `dictionary:read` 时不请求 `/map-settings`、`/asset-marker-rules`，使用默认值。验证：handler 测试通过；新增仓库测试在隔离 Timescale（一次性 `v190-task6-e2e` 库）上通过；web 单元 424/425，唯一失败是 `TrackHistory` 在 UTC 容器下的时区断言，设 `TZ=Asia/Shanghai` 后 `TrackHistory`+`MapPage` 19/19 通过；lint、build 通过。浏览器验证（ego-browser，隔离栈 `v191-task6`，当前分支构建）：admin 打开 `/map`，4 台有遥测设备各请求一次 `/location`，全部 200；另建的从未上报设备（`latest_telemetry_at=null`）没有被请求，无 404。`east_ops`（无 `dictionary:read`）打开 `/map`，没有请求 `/map-settings` 与 `/asset-marker-rules`，无 403，其余请求均 200。同提交另修复 3 个因 slug 超长/组织 type 非法而失败的既有设备仓库测试，设备仓库测试 17/17 通过；`TrackHistory` 测试改为与时区无关，UTC 与 Asia/Shanghai 下均通过。限制：没有在修复前的版本上复现“13 次 404”做前后对比；未验证 `west_ops`；地图渲染只看了网络请求，未做视觉验收；`telemetry_observations` 大表上的查询计划未实测；`telemetry_observations` 大表上的查询计划未实测。 |
| Task 7 回归与收口 | **清理分支已合入 main 并推送；覆盖率门禁、E2E、浏览器验收未做** | [Task 7 清理交接](handoffs/task7-cleanup-2026-12-02.md) |

## 2026-12-01 验证与修复（隔离栈 `v191-amap-verify`，真实高德 Key）

- **合并状态**：Task 3（高德适配器）随 `8c79f19` 合入 main；`b9a9c0d` 把高德代理改到 `/_AMapService/{token}/*`（高德安全模式要求）。默认图层修复（`7a95457`，合并 `83dac4d`）与坐标范围过滤（`1729f83`，合并 `a070a46`）也已合入。以上均已推送（2026-12-04 核对）。
- **坐标转换**：5 个国内点与 `AMap.convertFrom` 比对，偏差 0.03–4.48 m；5 个地标目视落点通过（地标级，非米级）。东京、纽约转换值不变，但高德底图空白，目视位置未验证。见 [街道级验证](handoffs/street-level-verify-2026-12-01.md)。
- **页面**：/map、轨迹页、电子围栏页（多边形）通过。圆形围栏预览、标记聚合未验证；告警详情、资产工作台、仪表盘未发现地图调用。/map 偶发一次刷新后无标记，之后 8 次未复现。见 [页面验收](handoffs/pages-verify-2026-12-01.md)。
- **回退**：百度回退 OSM 且有提示。无效高德 Key（仅浏览器端替换 `sdk.key`）在三个页面都回退 OSM 并提示 SDK 加载失败；只覆盖 SDK 加载失败路径，Key 能加载但代理鉴权失败的情况未验证。Google 页面表现未观察。
- **Google 设为默认失败**：产品缺陷，设置默认时硬编码 `standard` 图层，而 Google 为 `roadmap`、Mapbox 为 `streets`。已修复，仓库测试在隔离库通过；未用真实 Google Key 验证 HTTP、SDK 与渲染。见 [Google 排查](handoffs/google-default-failure-2026-12-01.md)、[默认图层修复](handoffs/default-layer-fix-2026-12-01.md)。
- **坐标范围**：轨迹含经度 4220.98 的脏点曾把视野拉到大西洋。前端 `selectDisplayPoint` 现已过滤非法坐标；未做浏览器验证。后端轨迹接口仍返回这些点，脏点来源未查明。见 [坐标范围过滤](handoffs/coord-range-filter-2026-12-01.md)。
- **合并后验证**：Go 全量仅 `TestMapSettingsRepositoryGetFallsBackWhenConfiguredLayerIsNotRenderable` 失败，该测试在 `b9a9c0d` 基线上同样失败，不是本轮引入；web lint、tsc、单测 470/470 通过。
- **遗留问题**：
  1. 高德已用 `amap_js` 渲染时，`/map-settings` 仍返回 `render_mode=placeholder`，设置页显示 Placeholder，会误导用户。
  2. 上述旧测试的断言与当前行为冲突，待决定改测试还是改行为。
  3. `ListAssetTrack` 不按 `invalid_position` 过滤。
  4. 默认图层映射规则在 Go 与 SQL 中各写一份。

## 2026-12-02 Task 7 遗留项清理（分支 `codex/v1.91-task7-cleanup`，`e6ca579`、`1004c5a`，已合入 main 并推送）

- 已处理：默认图层映射改为单一来源；`ListAssetTrack` 过滤非法坐标；旧 `Get` 测试断言对齐当前行为。Go 全量（隔离库）、web lint、tsc、单测 481/481 通过；未跑覆盖率门禁与 E2E。
- 遗留 1（设置页对高德显示 Placeholder）：`1004c5a` 按方案 A 处理，后端对有客户端适配器（amap、baidu）且凭据已配置的供应商返回 `native`；Google、Mapbox 仍为 `placeholder`。仅有 Go 与前端自动化证据，未在浏览器里确认设置页显示。
- 见 [Task 7 清理交接](handoffs/task7-cleanup-2026-12-02.md)。

## 已知前提与未验证项

- v1.90 浏览器验收已中止，失败项 2.2、4.5、9.3、9.4、13.3、15.1 和阻塞项 12.3 均未复验；v1.91 的相关修复只会以自动化证据说明。
- 现状核查（2026-11-28）：高德、百度、Google 目前只走 `placeholder`；`display_position` 写库为 NULL；`selectDisplayPoint` 在坐标系不匹配时返回空。这些是读代码得到的结论，尚未用运行环境复现。
- Task 3 高德适配器已用真实高德 Key 在隔离栈做过浏览器验证，仍有未验证项（见“2026-12-01 验证与修复”）。代理路径白名单是否覆盖全部真实 SDK 流量尚未抓包审计。
- 百度（Task 4）已合入 main 并已用真实 Key 验证；Google（Task 5）已合入 main 但**未用真实 Key 验证**（仅 SDK mock 单测）；`resolveMapRuntime` 已支持 `bmapgl`、`google_maps_js` 的 SDK 加载，加载失败/超时仍回退 OSM 并提示。
- 本版不改 `VERSION`，收口时才提升。


## 2026-12-04 Google 真实 Key 验证（隔离栈 `v191-amap-verify`，build `a722040`）

**环境与方式：** 隔离栈已按 `a722040` 重建，卷保留；使用该栈库里已配置的 Google `api_key`（长度 39，未输出取值）；默认供应商为 google、图层 roadmap。ego-browser 自动化执行，非真人。国内网络下 curl 访问 `maps.googleapis.com` 超时，但浏览器可访问。

| 项 | 结果 | 依据 |
| --- | --- | --- |
| SDK 加载 | 通过 | `window.google.maps` 存在，回调 `__openfmsGoogleReady` 触发，无回退提示 |
| 底图渲染 | 通过 | 截图为中国东部 Google 道路底图，版权行 “Map data ©2026 Google, TMap Mobility”；23 个瓦片请求无 4xx/5xx；无报错浮层，说明 Key 有效且已开通 Maps JavaScript API |
| 标记 | 通过（部分） | 北京、上海各一个标记，位置与列表对应；沪A1001 的标记未确认（可能重叠或在视野外） |
| 弹窗 | 通过 | 点选沪A1002 弹出信息窗，关闭后再点可重开；使用 DOM click，非真实鼠标点击 |
| 失败请求/控制台 | 无 | |

**负责人决定：** 轨迹线（`/tracks`）、围栏（`/geofences`）、滚轮缩放不由自动化验证，后续人工参与。

**未验证：** 轨迹线、围栏多边形、缩放、运行期鉴权失败路径（脚本可加载但瓦片被拒）、沪A1001 标记、Key 的域名/Referer 限制配置。


## 2026-12-04 design / plan 主线审核

- **结论：** design 有条件通过，plan 状态改为“已执行，以 status 为准”。详见 [design.md](design.md) 第 6 节、[plan.md](plan.md) 第 10 节。审核只读文档与状态，未逐项对照代码。
- **核实：** 隔离栈 `v191-amap-verify` 用无角色账号 `noscope` 调 `/api/map-settings` 返回 200，含 `sdk`（`kind=google_maps_js`、`key` 长度 39），无 `security_js_code`。高德代理令牌路径本次未覆盖。
- **收口阻塞项：** 百度 Referer、三家 Key 域名限制、覆盖率门禁、运行期鉴权失败回退未验证、日志脱敏与代理白名单抓包，见 plan 第 10 节。
- **排入 v1.92：** `secret_config` 加密存储。
