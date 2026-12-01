# v1.91 坐标范围过滤交接（2026-12-01）

- 状态：待主线审核
- 负责人及接收者：坐标过滤专项 → 总指挥 779eac7
- 基线：`b9a9c0d`；分支：`codex/v1.91-fix-coord-range`；worktree：`/Users/honsen/.paseo/worktrees/04vitn3a/v191-fix-coord-range`
- 审核目标代码提交：`1729f83`（本交接文档另行提交）

## 只读根因调查

页面验收交接记录 90 点轨迹含经度 4220.98，但未保存坏点原始响应、设备身份或质量字段；本专项**没有访问或修改** `v191-amap-verify` / 共享 deploy 的数据，不能确定该样本究竟是 CSV 模拟器注入还是设备协议报文异常。

代码路径：普通模拟器配置在 `internal/simulator/config/config.go` 拒绝越界 route 点，但 `internal/simulator/runtime/manager.go` 的 CSV 导入保留越界数值（对应 `TestParseCSVRouteRetainsInvalidCoordinatesForGatewayQuality`）。`internal/gateway/codec/jtt808/codec.go` 把无符号原始经纬度整数除以 1e6，未在解码处判范围；4220.98 接近 uint32/1e6 的取值域，**提示但不足以证明**来自 JT/T 808。`internal/service/repository/telemetry.go` 的 `isValidTelemetryPosition` 已标 `quality.invalid_position`，禁止进入 position 几何与最新快照，但仍保留原始 lat/lng 遥测事实用于诊断；`ListAssetTrack` 不按位置有效性筛选。`internal/api/handler/asset.go` 的 `newAssetTrackResponses` 又从原始 lng/lat 无条件组装 GeoPoint，因此 API 可向轨迹页返回越界点。当前前端防御足以保证地图绘制，但不足以保证 API 消费者均不受污染；建议主线另行评估后端轨迹输出按 quality/范围过滤或显式标记，并结合隔离数据追溯源头。此项没有擅改协议、网关或入库策略。

## 变更

`web/src/utils/coordinates.ts` 在 `selectDisplayPoint` 匹配或转换前对两个候选点做有限数及闭区间范围校验；有效候选保持原有优先级，坏 display 点可回退有效 raw 点。过滤后轨迹构建、地图位置、fitBounds、折线与标记均不会使用该坏点。仅对每个无效点对象首次过滤发出不含坐标/凭据的 `console.warn`，避免重复渲染刷屏。轨迹原始明细表保留数据条数，但无效坐标显示 `-`，避免漏出无效值；全部非法时地图/回放采用既有 `no_playback_points` 空态。

## 验证与限制

- `cd web && npm run lint`：通过。
- `cd web && ./node_modules/.bin/tsc --project tsconfig.build.json`：通过。
- `cd web && TZ=Asia/Shanghai npm run test:unit -- src/test/utils/coordinates.test.ts src/test/utils/trackPlayback.test.ts src/test/pages/TrackHistory.test.tsx src/test/pages/MapPage.test.tsx`：4 文件 / 35 测试通过；覆盖 4220.98、纬度越界、NaN/Infinity、null、边界 ±180/±90、混合与全部非法、地图页位置和轨迹页空态。已有 React Router、React act 与 i18next 测试警告。
- `git diff --check`：通过。未改 Go，未运行 Go 测试。未接入浏览器构造真实坏点的验收：**浏览器未验证**。没有启动、更新或接触 Compose 栈；Docker 镜像未更新；人工验收、合并 main、远程推送均未执行。
- 原始轨迹 API 仍返回污染数据；轨迹表保留原始点记录（无效坐标显示 `-`），地图入口之外的其他 API 使用者需要独立处理。边界值虽满足范围校验，但地图投影对极点的支持未做真实浏览器验证。下一步主线复核后决定是否追加 API 过滤与脏点来源调查。
