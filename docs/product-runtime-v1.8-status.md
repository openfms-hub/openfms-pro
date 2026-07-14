# Product Runtime v1.8 状态

日期：2026-07-14

## 1. 当前状态

Product Runtime v1.8 的代码实现、自动化验证、Docker demo 更新、开发者验收和产品负责人手工验收已经完成。

当前状态：**已完成**。

## 2. 已完成范围

- 新增受 tenant 与 organization scope 保护的媒体仓储。
- 告警详情新增 `media_evidence`，并保留 `media_hints` 兼容字段。
- 新增 `GET /api/media/{id}` 与 `GET /api/media/{id}/preview`。
- Preview API 只解析受信任的 demo 引用，不读取任意本地、S3 或 HTTP(S) URI。
- API 不序列化 `storage_uri`、内部 preview URI 或未允许的 metadata。
- 设备详情新增 `media_channels`，设备列表不引入通道 N+1 查询。
- Web 告警详情显示证据类型、通道、采集时间、时长、metadata 和预览状态。
- Web 使用认证 Axios 请求获取 preview Blob，并在关闭、切换和卸载时释放 object URL。
- 设备详情新增 CH1 / CH2 媒体通道区域及空状态。
- Demo migration 提供一条可预览 clip 和一条 unavailable snapshot。
- `VERSION` 已更新为 `v1.8`，Docker Web 构建自动注入版本号。
- 修复存储语言为 `en` 时仍初始化为中文的问题。
- 修复移动侧栏英文标签侵入内容区的问题。
- 将围栏停用状态统一为 schema 使用的 `inactive`，修复停用筛选失效。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| Backend media focused Docker tests | 通过：repository、media、handler |
| Backend broader Docker regression | 通过：repository、media、handler |
| Full Go Docker regression | 通过：`go test ./... -count=1`，含 gateway、codec 与 integration |
| Web focused regression | 通过：8 files / 104 tests |
| Full Web unit regression | 通过：31 files / 261 tests |
| Web production build | 通过 |
| Docker demo rebuild | 通过，所有核心服务正常运行 |
| Migration down / up / repeated up | 通过，两条固定 evidence 结果稳定 |
| E2E 14、15、16 | 通过：5 tests |
| Demo preview image | 通过：浏览器 `naturalWidth` 与 `naturalHeight` 均大于 0 |

Backend broader regression command:

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./internal/service/repository ./internal/service/media ./internal/api/handler -count=1
```

Additional full regression commands:

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./... -count=1
cd web && npm run test:unit
```

Final Web and E2E commands:

```bash
cd web
npm run test:unit -- \
  src/test/components/Layout.test.tsx \
  src/test/components/alert/AlertMediaEvidence.test.tsx \
  src/test/pages/Alerts.test.tsx \
  src/test/pages/DeviceDetail.test.tsx \
  src/test/pages/Geofences.test.tsx \
  src/test/api/client-2.test.ts \
  src/test/i18n/i18n.test.ts \
  src/test/version.test.ts
npm run build
npm run test:e2e -- \
  14-alert-workflow.spec.ts \
  15-single-device-runtime.spec.ts \
  16-alert-media-evidence.spec.ts
```

## 4. 开发者验收

已完成：

- 中文桌面视图显示 `v1.8`。
- 告警详情显示 available 与 unavailable 两种 evidence。
- 预览弹窗显示真实合成 JPEG，关闭入口可达。
- 关闭预览后仍处于同一告警上下文。
- 告警备注、确认、关闭和抽屉关闭入口可达。
- 设备详情显示 CH1 与 CH2。
- 英文桌面副标题显示 `Commercial Fleet Platform v1.8`。
- 英文移动视图 390 x 844 下，证据内容、预览弹窗和处置操作可达。
- 移动侧栏只显示图标，不再与主内容重叠。

开发者验收截图生成于：

```text
/tmp/openfms-v18-desktop-zh-preview.png
/tmp/openfms-v18-mobile-en-evidence.png
```

## 5. 已知非阻断警告

- Vite 构建继续报告主 bundle 大于 500 kB；本版本未引入代码拆分任务。
- 部分既有 React 测试仍输出 Router future flag、`act(...)` 和 jsdom navigation 警告，但测试均通过。
- `NO_COLOR` 与 Playwright `FORCE_COLOR` 的提示不影响测试结果。

## 6. 产品负责人验收

状态：**通过**。

验收结论：

- CH1 clip 的媒体信息和静态证据图片预览符合 v1.8 边界。
- v1.8 不实现视频播放；`clip` 表示媒体业务类型，本版本只提供受控图片 preview。
- 不使用公网随机视频作为 demo 依赖。真实视频播放与仓库内置短视频可在后续版本规划。
- CH2 snapshot 正确显示“不可用”。
- 当前产品主要面向桌面浏览器；移动 Web 后续只维持基础可用性，不做深度适配，独立 APP 另行规划。

产品负责人于 2026-07-14 确认 v1.8 按上述边界验收通过。

## 7. 验收后修正

- 清理 repository test 泄漏到 demo 全局地图配置中的 `Test GCJ` Provider，并为该测试增加资源清理。
- 设备协议筛选与实际数据对齐：保留 `JT/T 808`，增加 `Teltonika FMB`，移除设备列表中无对应正式协议值的 `OpenFMS Demo` 选项。
- Fleets 仍使用 `/fleets` 兼容 wrapper 和旧列表页面。统一筛选、分页和 Resource Workspace 将与 organizations / fleet 边界一起进入后续任务，避免在前端制造伪分页。
