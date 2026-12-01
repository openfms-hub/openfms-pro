# v1.91 默认图层修复交接

- 状态：待主线审核；基线 `b9a9c0d`；负责人：专项 Agent；接收者：总指挥 779eac7。
- 分支/工作树：`codex/v1.91-fix-default-layer`，`/Users/honsen/.paseo/worktrees/04vitn3a/v191-fix-default-layer`；审核目标代码提交 `7a95457`。
- 范围：Google→roadmap、Mapbox→streets、其他→standard 的约定选择；列表同步按约定 JOIN；约定图层缺失返回 `map_provider.default_layer_missing` (400)，而非“供应商不存在”；前端按错误码提示，不回显服务端消息。未做地图适配器、数据迁移或版本升级。
- 取舍：现有 `map_providers` 无默认图层字段，`tenant_map_settings.default_layer_id` 是租户当前选择，不是供应商目录约定。选择固定 seed 约定而非任取第一图层；既有租户设置不会回写，切换默认时才改该租户的 ID 与坐标系。迁移中的 `standard` JOIN 仅用于初始化高德默认，与本次 Google/Mapbox 切换无关。已有自定义图层但缺约定层时明确报错，不自动选卫星图层。
- 验证：独立 `v191-fixlayer-test` Compose 项目，仅启动 timescale，绑定本地 `127.0.0.1:25491`、独立卷 `v191-fixlayer-test_pg_data`，运行当前 migrations 000001–000042 后，在 `golang:1.26-bookworm` 中用 `scripts/test-go.sh -run 'TestMapDefaultLayer|TestMapSettingsRepository(ConfiguredPlaceholder|SetDefaultProvider|ListProviders)' -count=1` 通过。数据库用假测试凭据：Google roadmap、Mapbox streets、高德/百度 standard、对应坐标系与存储的默认图层 ID、缺图层/只有 satellite、禁用、缺凭据、未知供应商、跨租户隔离均通过。repository 层 Google→高德切换通过，但**未用真实 Google Key 验证 HTTP API、SDK 或浏览器渲染**。
- Web：`cd web && TZ=Asia/Shanghai npm run lint`、`TZ=Asia/Shanghai npx tsc --project tsconfig.build.json`、`TZ=Asia/Shanghai npm run test:unit -- src/test/pages/MapSettings.test.tsx` 均通过（10 tests）。
- 已知限制：扩大 Go 运行至 `scripts/test-go.sh -run 'TestMap(DefaultLayer|SettingsRepository)' -count=1` 时，**已有** `TestMapSettingsRepositoryGetFallsBackWhenConfiguredLayerIsNotRenderable` 失败：断言 amap 无 URL 必须回退 OSM，而当前 `Get` 为已有 SDK placeholder 返回 amap；本次未改 Get 或该断言。其余匹配测试通过。未执行全部 Go 回归/浏览器人工验收/真实 Key 切换，不能据此称真实 SDK 可用。
- 数据影响：只写隔离测试库（假 Key）；不碰共享 deploy 和 v191-amap-verify。隔离容器/卷留存以便主线复核；停止/清理需确认。
- 下一步：主线审核代码与错误语义，决定是否单独修正旧 Get 测试断言；以有效 Key 和隔离浏览器环境验收实际 HTTP 切换与地图渲染，再由主线决定合并、部署与推送。当前无授权合并 main / push。
