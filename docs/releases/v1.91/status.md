# OpenFMS v1.91 状态

**状态:** 规划中，计划待主线审核；尚未开始实现
**更新日期:** 2026-11-28
**已提交基线:** `218f96a`（VERSION=v1.90，已推送；`deploy` 栈运行同一提交）
**计划:** [plan.md](plan.md)

## 当前结论

- 用户已确认：坐标转换在前端适配器内实现，API 只返回 WGS84；v1.91 采用系统级 Key（admin 账号创建和维护），多租户自建 Key、系统 Key 回退和积分计量留待后续。
- 交付顺序为高德、百度、Google，各自独立提交。
- 用户正在申请高德 Web JS Key 与安全密钥、百度浏览器端 ak、Google Maps Key；目前**没有任何真实 Key 的验证证据**。

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 设计与 Key 通路 | 待开始 | — |
| Task 2 坐标转换模块 | **代码完成，待主线审核** | 新增 `web/src/utils/coordTransform.ts`（WGS84↔GCJ-02↔BD-09，境外不转换）；`selectDisplayPoint` 无 `display_position` 时自动转换，不再丢点；新增 `getDrawCoordSystem`：后端 `render_mode` 为 `placeholder`/`fallback` 时底图是 OSM（WGS84），按 WGS84 绘点，避免 `gcj02`/`bd09` 点在 OSM 上偏数百米。验证：web 单元测试 422/422、`tsc --project tsconfig.build.json`、lint 通过。限制：单测是性质测试（偏移量级、往返误差、境外不变），没有与高德/百度官方坐标逐点比对，需真实 Key 的浏览器验证；`tsc` 默认配置在 `src/test/pages` 下有既有的 fixture 类型报错（本任务未改这些文件）。 |
| Task 3 高德适配器 | 待开始 | 依赖高德 Key |
| Task 4 百度适配器 | 待开始 | 依赖百度 ak |
| Task 5 Google 适配器 | 待开始 | 依赖 Google Key |
| Task 6 地图页噪声修复 | 待开始 | 复核记录见 [v1.90 复核](../v1.90/recheck-2026-11-28.md) |
| Task 7 回归与收口 | 待开始 | — |

## 已知前提与未验证项

- v1.90 浏览器验收已中止，失败项 2.2、4.5、9.3、9.4、13.3、15.1 和阻塞项 12.3 均未复验；v1.91 的相关修复只会以自动化证据说明。
- 现状核查（2026-11-28）：高德、百度、Google 目前只走 `placeholder`；`display_position` 写库为 NULL；`selectDisplayPoint` 在坐标系不匹配时返回空。这些是读代码得到的结论，尚未用运行环境复现。
- 本版不改 `VERSION`，收口时才提升。
