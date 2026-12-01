# OpenFMS v1.91 状态

**状态:** 实现中：Task 2（坐标转换）、Task 6（地图页噪声修复）已合并到 main 并推送；Task 3（高德）**代码已完成，位于分支 `codex/v1.91-task3-backend`，未合并、未推送，且没有任何真实 Key 的验证证据**；Task 4、5、7 待开始；计划与 design 待主线审核
**更新日期:** 2026-11-30
**已提交基线:** main `bc5c54a`（合并 Task 2、Task 6，已推送；VERSION=v1.90）。Task 3 分支最新提交 `adde225`（本地，未推送）。`deploy` 栈仍运行 `218f96a`，不含这些改动，收口时由集成负责人重建
**计划:** [plan.md](plan.md)

## 当前结论

- 用户已确认：坐标转换在前端适配器内实现，API 只返回 WGS84；v1.91 采用系统级 Key（admin 账号创建和维护），多租户自建 Key、系统 Key 回退和积分计量留待后续。
- 交付顺序为高德、百度、Google，各自独立提交。
- 用户正在申请高德 Web JS Key 与安全密钥、百度浏览器端 ak、Google Maps Key；目前**没有任何真实 Key 的验证证据**。

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 设计与 Key 通路 | **设计完成，决策已确认，待主线审核** | [design.md](design.md)：不需要 DDL；浏览器端 Key 经 `/map-settings` 的 `sdk` 字段只下发默认供应商的；高德 `security_js_code` 推荐 Backend 代理 + 短期令牌，不下发浏览器；SDK 加载走 `resolveMapRuntime`，失败回退 OSM；Key 取值收敛为 `ResolveBrowserCredentials`。4 个决策已由用户确认（design 第 5 节），令牌派生已细化；其余待主线审核。限制：全部来自读代码，三家 SDK 的加载与鉴权失败行为、高德代理路径清单均未用真实 Key 验证；Task 3 起不得在审核通过前写适配器代码。 |
| Task 2 坐标转换模块 | **已合并 main（`bc5c54a`）并推送** | 新增 `web/src/utils/coordTransform.ts`（WGS84↔GCJ-02↔BD-09，境外不转换）；`selectDisplayPoint` 无 `display_position` 时自动转换，不再丢点；新增 `getDrawCoordSystem`：后端 `render_mode` 为 `placeholder`/`fallback` 时底图是 OSM（WGS84），按 WGS84 绘点，避免 `gcj02`/`bd09` 点在 OSM 上偏数百米。验证：web 单元测试 422/422、`tsc --project tsconfig.build.json`、lint 通过。限制：单测是性质测试（偏移量级、往返误差、境外不变），没有与高德/百度官方坐标逐点比对，需真实 Key 的浏览器验证；`tsc` 默认配置在 `src/test/pages` 下有既有的 fixture 类型报错（本任务未改这些文件）。 |
| Task 3 高德适配器 | **代码完成，未验证**（分支 `codex/v1.91-task3-backend`，未合并、未推送） | 提交：`765d8df` 令牌签名器；`75542a7` `ResolveBrowserCredentials`；`6d6cb3c` `/map-settings` 返回 `sdk` 并放宽为登录即可读；`ee2c35d` `MapPage` 只对 `/asset-marker-rules` 保留 `dictionary:read` 门控；`5033585` 高德代理 `/api/map-proxy/amap/{token}/*`；`2da9a4f` SDK 加载器与 `resolveMapRuntime`；`b25337c` 高德适配器与工厂分支；`90e0a5a` `getDrawCoordSystem` 恒为 `wgs84`；`adde225` 三个页面先解析运行时再建地图。自动化验证：Go 在 Docker 内 gofmt、vet、`-race` 测试通过（handler、auth、repository、router 包）；web tsc、lint 无报错，单元测试 56 个文件 460/460。测试里发现并修复：代理路径白名单可被 `%2e%2e` 绕过（现解码后再校验）；SDK 缺失时工厂回退 OSM 却仍报告 `amap_js`。**未验证：** ① 代理路径白名单来自高德文档，不是真实 SDK 流量，且只放行 GET；② 高德 JS API 2.0 的类名、方法名、事件名（`complete`、`close`、`AMap.ToolBar`、`setBounds` 参数）只对 mock 测试；③ 坐标是否与高德实际位置一致；④ Key 无效时是否回退——**未实现**，需真实 Key 确定监听哪些事件；⑤ 三个页面没有页面级的回退提示测试，也没在浏览器里看过；⑥ 限流是单进程内存；⑦ 令牌出现在 Nginx 访问日志中，脱敏未评估；⑧ `east_ops` 读 `/map-settings` 未在运行环境验证。行为变化：详情面板与轨迹折线改用原始 WGS84 坐标，不再用 `display_position`（GCJ-02），面板里显示的坐标数字随之改变。design 与计划仍待主线审核，而代码已按用户确认的 4 个决策写完，主线审核时需一并复核。 |
| Task 4 百度适配器 | 待开始 | 依赖百度 ak |
| Task 5 Google 适配器 | 待开始 | 依赖 Google Key |
| Task 6 地图页噪声修复 | **已合并 main（`bc5c54a`）并推送** | 后端：`GET /devices` 新增 `latest_telemetry_at`（`ListDevicesWorkspace` 内一次分组 `MAX(ts)` 查询，走 `idx_telemetry_observations_device_ts`）；仅列表接口填充，单设备接口为 null。前端：`MapPage` 在 `latest_telemetry_at===null` 且无 `latest_telemetry` 时跳过 `/location`；无 `dictionary:read` 时不请求 `/map-settings`、`/asset-marker-rules`，使用默认值。验证：handler 测试通过；新增仓库测试在隔离 Timescale（一次性 `v190-task6-e2e` 库）上通过；web 单元 424/425，唯一失败是 `TrackHistory` 在 UTC 容器下的时区断言，设 `TZ=Asia/Shanghai` 后 `TrackHistory`+`MapPage` 19/19 通过；lint、build 通过。浏览器验证（ego-browser，隔离栈 `v191-task6`，当前分支构建）：admin 打开 `/map`，4 台有遥测设备各请求一次 `/location`，全部 200；另建的从未上报设备（`latest_telemetry_at=null`）没有被请求，无 404。`east_ops`（无 `dictionary:read`）打开 `/map`，没有请求 `/map-settings` 与 `/asset-marker-rules`，无 403，其余请求均 200。同提交另修复 3 个因 slug 超长/组织 type 非法而失败的既有设备仓库测试，设备仓库测试 17/17 通过；`TrackHistory` 测试改为与时区无关，UTC 与 Asia/Shanghai 下均通过。限制：没有在修复前的版本上复现“13 次 404”做前后对比；未验证 `west_ops`；地图渲染只看了网络请求，未做视觉验收；`telemetry_observations` 大表上的查询计划未实测；`telemetry_observations` 大表上的查询计划未实测。 |
| Task 7 回归与收口 | 待开始 | — |

## 已知前提与未验证项

- v1.90 浏览器验收已中止，失败项 2.2、4.5、9.3、9.4、13.3、15.1 和阻塞项 12.3 均未复验；v1.91 的相关修复只会以自动化证据说明。
- 现状核查（2026-11-28）：高德、百度、Google 目前只走 `placeholder`；`display_position` 写库为 NULL；`selectDisplayPoint` 在坐标系不匹配时返回空。这些是读代码得到的结论，尚未用运行环境复现。
- Task 3 的高德适配器、代理和页面接入在拿到真实高德 Key（Web 端 JS API Key 与安全密钥，域名白名单含 `localhost` 与实际访问地址）并在浏览器验证前，只能标为“未验证”，不能写成已完成。验证后需按抓包结果修订代理路径白名单。
- 百度（Task 4）、Google（Task 5）适配器未开始；`resolveMapRuntime` 对 `bmapgl`、`google_maps_js` 目前按“浏览器端暂不支持”回退 OSM。
- 本版不改 `VERSION`，收口时才提升。
