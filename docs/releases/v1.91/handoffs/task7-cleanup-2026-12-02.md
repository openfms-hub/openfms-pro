# v1.91 Task 7 遗留项清理交接（进行中）

- 状态：待主线审核；分支 `codex/v1.91-task7-cleanup`，基线 main `e65fdb4`，代码提交 `e6ca579`。未合并 main，未推送，未改 VERSION，未动 `deploy` 栈。
- 范围：处理 status 遗留问题中的 2、3、4；问题 1（`/map-settings` 的 `render_mode`）由后续提交 `1004c5a` 处理，见文末“主线审核记录”。

## 改动

1. **默认图层映射单一来源**（遗留 4）：`mapProviderDefaultLayers` 为唯一映射；`SetDefaultProvider` 经 `mapProviderDefaultLayerCode` 读取，`ListProviders` 的 SQL 不再硬编码 CASE，改为接收该映射的 JSON 参数。
2. **轨迹过滤非法坐标**（遗留 3）：`ListAssetTrack` 排除 `quality.invalid_position = true` 以及经纬度越界的点。只改资产轨迹查询；设备轨迹查询（`GetTrack*`）未改，如需一致需另行评估。
3. **旧测试断言对齐**（遗留 2）：`TestMapSettingsRepositoryGetFallsBackWhenConfiguredLayerIsNotRenderable` 的断言与当前行为（SDK 供应商无瓦片 URL 时 `Get` 返回该供应商 + `placeholder`，由前端 `resolveMapRuntime` 决定原生或回退 OSM）冲突，改名为 `...ReturnsPlaceholderForSDKProviderWithoutTiles` 并按当前行为断言。选择改测试而非改行为，是因为前端回退逻辑依赖该行为。

## 验证

- Go：Docker（`golang:1.26-bookworm`）内 gofmt 无输出、`go vet` 通过；连接隔离库 `v191-fixlayer-test`（迁移 000001–000042）跑 `scripts/test-go.sh -count=1`，全部包通过，含 repository 包。
- 新增的脏点用例（经度 4220.98）已做反向验证：临时撤掉过滤后该用例失败（得到 3 点，期望 2 点），恢复后通过。
- Web（`TZ=Asia/Shanghai`）：`npm run lint` 无输出，`tsc --project tsconfig.build.json` 无输出，`npm run test:unit` 57 个文件 481/481 通过。

## 未验证 / 限制

- 未跑 `npm test`（含覆盖率门禁）；该门禁在合并前的 main 上已失败（functions 68.16%、branches 73.51%），阈值未改。
- 未跑 Playwright E2E，未做浏览器人工验收；本次改动只涉及后端查询与测试。
- 过滤只在读取侧生效，库里仍保留脏点；脏点来源（设备或模拟器上报经度 4220.98 的原因）未查明。
- `ListProviders` 的 SQL 改动由现有 repository 测试覆盖，未做真实 Google Key 的切换验证。

## 待决策

- 遗留 1：高德已用 `amap_js` 原生渲染时，设置页仍显示“占位”。可选：A) 后端在 SDK 凭据可用且前端支持该 SDK（amap、baidu）时返回 `native`，需改 handler 测试里“render_mode 不变”的断言；B) 只改设置页展示，不动 API。
- 重建 `deploy`（须先备份数据库）、提升 VERSION 到 v1.91、合并 main、推送：均待用户授权。

## 主线审核记录（2026-12-02）

- 审核范围：`e6ca579`、`1004c5a`。已合入本地 main，未推送，未改 VERSION，未动 `deploy` 栈。
- `1004c5a`（遗留 1，方案 A）：`/map-settings` 与 `ListProviders` 对有客户端 SDK 适配器（amap、baidu）且凭据已配置的供应商返回 `render_mode=native`、对应 `adapter_kind`、清空 placeholder 警告；Google、Mapbox 仍为 `placeholder`。前端 SDK 加载失败回退 OSM 的路径由 `resolveMapRuntime` 按 `sdk` 字段决定，不依赖后端 `render_mode`，已读代码确认。
- 审核验证（隔离库 `v191-fixlayer-test`）：Go 内 gofmt 无输出、vet 通过、`scripts/test-go.sh -count=1` 全部包通过，地图设置与资产轨迹相关用例确实执行（非 skip）；web（`TZ=Asia/Shanghai`）lint、tsc 无报错，单测 57 个文件 481/481。
- 未验证：覆盖率门禁（合并前 main 已失败）、Playwright E2E、浏览器里设置页是否显示“原生”；`MapProviderNativeAdapterKind` 与 `web/src/map/adapterFactory.ts` 的适配器清单靠注释保持一致，没有自动化校验，新增 Google 适配器时须同步修改。
