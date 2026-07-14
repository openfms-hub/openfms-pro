# Product Runtime v1.8 告警媒体证据 MVP 实施计划

日期：2026-07-14

对应设计文档：[`2026-07-14-product-runtime-v1.8-alert-media-evidence-design.md`](../specs/2026-07-14-product-runtime-v1.8-alert-media-evidence-design.md)

长期媒体架构基线：[`OpenFMS 视频与多媒体蓝图 v1`](../../video-media-blueprint-v1.md)

## 1. 目标

在不引入对象存储、转码服务、流媒体服务器或消息队列的前提下，将当前告警详情中的 `media_hints` 占位展示升级为真实、可解释、受权限保护的媒体证据体验，并在设备详情中展示 MDVR / Dashcam 媒体通道。

v1.8 完成后，运营人员应能：

- 在告警详情中查看媒体类型、视频通道、采集时间、持续时长和预览状态。
- 打开受控的 demo 证据预览。
- 明确识别“可预览”“不可用”“不支持”状态。
- 在设备详情中查看媒体通道，而不是只能从通用组件中推断。
- 继续从告警进入资产、设备、地图和轨迹上下文。

## 2. 架构约束

- 继续使用现有 Go + Chi + PostgreSQL + React 架构。
- 媒体二进制不写入 PostgreSQL。
- 标准 Docker profile 不新增 MinIO、S3、FFmpeg、流媒体服务器、Kafka 或 NATS。
- 浏览器不得直接获得 `storage_uri`。
- 媒体 metadata 和 preview 都必须执行 tenant 与 organization scope 校验。
- 当前运行时 API 前缀是 `/api`，本计划使用 `/api/media/{id}`，不擅自引入 `/api/v1`。
- v1.8 只做 read-only evidence，不做上传、删除、直播、录像检索和转码。
- 本地无 Go 环境，所有 Go 测试必须通过 Docker 运行。

## 3. 分支与提交策略

实施前从干净的本地 `main` 创建：

```bash
git checkout -b codex/product-runtime-v1.8-alert-media-evidence
```

每个 Task 完成测试和 review 后独立提交。建议提交顺序：

1. `feat: add scoped media evidence repository`
2. `feat: expose alert media evidence contract`
3. `feat: add controlled media preview API`
4. `feat: expose device media channels`
5. `feat: render alert media evidence`
6. `feat: add device channel context and demo evidence`
7. `docs: close product runtime v1.8`

不在 Task 中夹带无关重构、依赖升级或 UI 视觉重做。

## 4. 目标文件结构

### Backend

- 新建 `internal/service/repository/media.go`
- 新建 `internal/service/repository/media_test.go`
- 修改 `internal/service/repository/repositories.go`
- 修改 `internal/service/repository/alert.go`
- 修改 `internal/service/repository/alert_test.go`
- 修改 `internal/service/repository/device.go`
- 修改 `internal/service/repository/device_test.go`
- 新建 `internal/service/media/preview.go`
- 新建 `internal/service/media/preview_test.go`
- 新建 `internal/service/media/demo/adas-forward-collision-preview.jpg`
- 新建 `internal/api/handler/media.go`
- 新建 `internal/api/handler/media_test.go`
- 修改 `internal/api/handler/response.go`
- 修改 `internal/api/handler/alert_geofence_test.go`
- 修改 `internal/api/handler/device.go`
- 修改 `internal/api/handler/device_test.go`
- 修改 `internal/api/router/router.go`

### Database / demo

- 新建 `migrations/000023_demo_media_evidence.up.sql`
- 新建 `migrations/000023_demo_media_evidence.down.sql`

### Web

- 修改 `web/src/types/index.ts`
- 修改 `web/src/api/client.ts`
- 修改 `web/src/test/api/client-2.test.ts`
- 新建 `web/src/components/alert/AlertMediaEvidence.tsx`
- 新建 `web/src/test/components/alert/AlertMediaEvidence.test.tsx`
- 修改 `web/src/pages/Alerts.tsx`
- 修改 `web/src/test/pages/Alerts.test.tsx`
- 修改 `web/src/pages/DeviceDetail.tsx`
- 修改 `web/src/test/pages/DeviceDetail.test.tsx`
- 修改 `web/src/i18n/index.ts`
- 修改 `web/src/App.css`
- 新建 `web/e2e/16-alert-media-evidence.spec.ts`

### Docs / version

- 修改 `docs/api-contract-v1.md`
- 修改 `docs/testing.md`
- 修改 `docs/README.md`
- 新建 `docs/product-runtime-v1.8-status.md`
- 修改 `VERSION`

## 5. 核心契约

### 5.1 媒体证据响应

告警详情新增 `media_evidence`，保持数组始终非 `null`：

```json
{
  "media_evidence": [
    {
      "id": "68000000-0000-0000-0000-000000000001",
      "media_type": "clip",
      "asset_id": "30000000-0000-0000-0000-000000000002",
      "device_id": "20000000-0000-0000-0000-000000000004",
      "event_id": "67000000-0000-0000-0000-000000000001",
      "alert_id": "67000000-0000-0000-0000-000000000002",
      "channel": {
        "id": "64500000-0000-0000-0000-000000000001",
        "channel_no": "CH1",
        "name": "前向视频通道",
        "channel_type": "front_camera",
        "status": "active"
      },
      "started_at": "2026-07-05T02:19:50Z",
      "ended_at": "2026-07-05T02:20:20Z",
      "duration_seconds": 30,
      "preview": {
        "status": "available",
        "kind": "image",
        "url": "/api/media/68000000-0000-0000-0000-000000000001/preview"
      },
      "metadata": {
        "codec": "h264",
        "resolution": "1080p"
      }
    }
  ]
}
```

### 5.2 兼容规则

- v1.8 保留 `media_hints` 字段，避免一次性破坏已有客户端和测试。
- Web 优先读取 `media_evidence`；当后端只有旧 `media_hints` 时可显示兼容摘要。
- v1.9 或后续版本再评估删除 `media_hints`，v1.8 不删除。

### 5.3 Preview 状态

允许状态：

- `available`：后端能够通过受信任 resolver 返回预览。
- `unavailable`：媒体记录存在，但当前部署没有可用预览。
- `unsupported`：媒体类型或预览格式不在 P0 支持范围内。

允许 kind：

- `image`
- `video`
- `audio`
- `none`

v1.8 的 demo 只要求真实支持 `image`。视频和音频可以返回 `unsupported` 或 `unavailable`，不得伪装成已播放。

## Task 1：建立媒体领域模型与受 scope 保护的仓储

### 文件

- 新建 `internal/service/repository/media.go`
- 新建 `internal/service/repository/media_test.go`
- 修改 `internal/service/repository/repositories.go`

### 目标

建立小型只读 `MediaRepository`，为告警详情、媒体详情、preview 和设备通道提供统一数据来源。

### 步骤

- [ ] 1.1 先写失败的 repository tests，覆盖：
  - tenant-scope 用户可读取当前 tenant 的媒体。
  - organization-scope 用户可通过可见 asset 读取媒体。
  - organization-scope 用户可通过可见 device / 绑定资产读取媒体。
  - 媒体本身未直接关联 asset/device、但关联到可见 alert 时仍可读取。
  - 媒体关联到不可见 alert 时不可读取。
  - 无业务 scope 返回 `ErrNotFound`。
  - 跨 tenant UUID 返回 `ErrNotFound`。
  - 媒体缺少 channel、asset 或 event 时仍可正常扫描。
  - `ListByAlertScoped` 按 `created_at DESC` 排序并限制数量。
  - `ListChannelsByDevice` 返回 channel 与 component 关联信息。

- [ ] 1.2 在 Docker 中运行失败测试：

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./internal/service/repository -run 'TestMediaRepository' -count=1
```

预期：因 `MediaRepository`、`MediaObject` 或相关方法不存在而失败。

- [ ] 1.3 定义：
  - `MediaObject`
  - `MediaChannel`
  - `MediaPreviewDescriptor`
  - `MediaRepository`
  - `GetByIDScoped`
  - `ListByAlertScoped`
  - `ListChannelsByDevice`

- [ ] 1.4 SQL 必须始终以 `tenant_id` 为第一边界，并通过 tenant scope、显式 asset/device scope、asset org，或关联 alert 的可见 asset/device 判断可见性；所有关系 join 同时校验相同 tenant。

- [ ] 1.5 未授权和不存在统一返回 `ErrNotFound`，不暴露资源是否存在。

- [ ] 1.6 将 `Media MediaRepository` 接入 `Repositories` 与 `NewRepositories`。

- [ ] 1.7 重新运行 repository tests，确认通过。

### 完成标准

- 媒体读取不存在 tenant 或 organization scope 泄漏。
- 返回模型不向 API 层暴露数据库查询细节。
- 空集合返回空 slice。

## Task 2：将告警 `media_hints` 升级为真实 `media_evidence`

### 文件

- 修改 `internal/service/repository/alert.go`
- 修改 `internal/service/repository/alert_test.go`
- 修改 `internal/api/handler/response.go`
- 修改 `internal/api/handler/alert_geofence_test.go`

### 目标

告警详情复用 `MediaRepository.ListByAlertScoped`，返回完整媒体证据，同时保留旧 hints 兼容字段。

### 步骤

- [ ] 2.1 先补失败测试：
  - `AlertDetail.MediaEvidence` 包含媒体 ID、channel、时间、时长和 preview descriptor。
  - 无媒体时序列化为 `"media_evidence": []`。
  - `media_hints` 继续存在。
  - metadata 仅包含允许的展示字段，不返回 `storage_uri`、preview 内部 URI 或潜在凭据。

- [ ] 2.2 运行失败测试：

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./internal/service/repository ./internal/api/handler \
  -run 'TestAlert.*MediaEvidence|TestAlertHandler.*MediaEvidence' -count=1
```

- [ ] 2.3 为 `AlertDetail` 增加 `MediaEvidence []*MediaObject`。

- [ ] 2.4 由 alert repository 调用媒体仓储，删除重复媒体 SQL；旧 `loadAlertMediaHints` 可由 evidence 转换生成，避免两次查询。

- [ ] 2.5 在 `response.go` 增加：
  - `mediaEvidenceResponse`
  - `mediaChannelResponse`
  - `mediaPreviewResponse`
  - 安全 metadata 映射函数

- [ ] 2.6 `storage_uri` 不进入 JSON response。

- [ ] 2.7 运行 focused tests 和完整 handler tests。

### 完成标准

- `GET /api/alerts/{id}` 返回真实 evidence。
- 旧客户端仍能读取 `media_hints`。
- 告警详情只执行一次媒体集合查询。

## Task 3：增加受控媒体详情与 preview API

### 文件

- 新建 `internal/service/media/preview.go`
- 新建 `internal/service/media/preview_test.go`
- 新建 `internal/service/media/demo/adas-forward-collision-preview.jpg`
- 新建 `internal/api/handler/media.go`
- 新建 `internal/api/handler/media_test.go`
- 修改 `internal/api/router/router.go`

### 目标

实现：

```text
GET /api/media/{id}
GET /api/media/{id}/preview
```

### 步骤

- [ ] 3.1 先写 preview resolver 失败测试，覆盖：
  - 明确允许的 `demo://adas-forward-collision-preview.jpg` 返回 JPEG bytes。
  - 未登记的 `demo://` URI 返回 unavailable。
  - `s3://`、`file://` 和任意 `http(s)://` 不被读取或代理。
  - 不支持的媒体类型返回 unsupported。

- [ ] 3.2 使用 `go:embed` 嵌入一个小型、合成、无敏感信息的 JPEG demo 证据图。

- [ ] 3.3 demo 图片应通过图像生成或可信测试资产生成，并在开发者验收时检查内容与尺寸；不要用手绘 SVG 替代事件证据图。

- [ ] 3.4 先写 handler 失败测试，覆盖：
  - metadata endpoint 正常返回。
  - preview 返回正确 `Content-Type`。
  - preview 设置 `X-Content-Type-Options: nosniff`。
  - preview 使用 `Cache-Control: private`。
  - 无 scope、跨 tenant、越权 organization 返回非泄露式 not found。
  - unavailable / unsupported 返回稳定错误码。

- [ ] 3.5 `MediaHandler` 通过现有 account scope resolver 获取 scope，不接受客户端 tenant 参数。

- [ ] 3.6 在 router 中注册 `/api/media/{id}` 与 `/api/media/{id}/preview`，P0 使用 `alert:read` 权限。

- [ ] 3.7 不实现 Range、转码、远程 URL fetch 或文件系统任意路径读取。

- [ ] 3.8 运行：

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./internal/service/media ./internal/api/handler \
  -run 'TestPreview|TestMediaHandler' -count=1
```

### 完成标准

- 只有受信任 demo preview 可返回二进制。
- 任意数据库 URI 都不能触发服务端网络请求或任意文件读取。
- metadata 和 preview 使用同一套 scope 边界。

## Task 4：在设备详情暴露媒体通道

### 文件

- 修改 `internal/service/repository/device.go`
- 修改 `internal/service/repository/device_test.go`
- 修改 `internal/api/handler/device.go`
- 修改 `internal/api/handler/device_test.go`
- 修改 `internal/api/handler/response.go`

### 目标

`GET /api/devices/{id}` 增加 `media_channels`，并保持 `components` 不变。

### 步骤

- [ ] 4.1 先写失败测试，覆盖：
  - MDVR 详情返回 CH1 / CH2。
  - channel 包含 `channel_type`、status 和可选 component summary。
  - 非媒体设备返回空数组。
  - 越权 device 仍由现有 scoped get 拦截。

- [ ] 4.2 为 `Device` 增加 `MediaChannels []*MediaChannel`。

- [ ] 4.3 在 `enrichDeviceResponse` 已确认 device 可见之后调用 `MediaRepository.ListChannelsByDevice`。

- [ ] 4.4 在 `deviceResponse` 增加 `media_channels`。

- [ ] 4.5 保持 list endpoint 轻量，不给设备列表逐行加载 media channels。

- [ ] 4.6 运行 device repository / handler focused tests。

### 完成标准

- device detail 能直接解释 MDVR 摄像头通道。
- 不产生设备列表 N+1 查询。
- 组件和媒体通道的语义不混淆。

## Task 5：实现 Web 告警媒体证据体验

### 文件

- 修改 `web/src/types/index.ts`
- 修改 `web/src/api/client.ts`
- 修改 `web/src/test/api/client-2.test.ts`
- 新建 `web/src/components/alert/AlertMediaEvidence.tsx`
- 新建 `web/src/test/components/alert/AlertMediaEvidence.test.tsx`
- 修改 `web/src/pages/Alerts.tsx`
- 修改 `web/src/test/pages/Alerts.test.tsx`
- 修改 `web/src/i18n/index.ts`
- 修改 `web/src/App.css`

### 目标

将告警抽屉中的占位 evidence 区域升级为可扫描、可预览、可降级的证据组件。

### 步骤

- [ ] 5.1 先补失败的 TypeScript / component tests：
  - rich evidence 正常显示。
  - available image 显示缩略图和查看按钮。
  - unavailable 和 unsupported 使用不同文案与状态。
  - 空 evidence 显示明确空状态。
  - preview 图片加载失败后退回 metadata，不导致 alert drawer 崩溃。
  - 只有 `media_hints` 时显示兼容摘要。
  - evidence modal 可通过关闭按钮、overlay 和 Escape 关闭。
  - preview 使用认证 Blob 请求，并在关闭或切换时 revoke object URL。

- [ ] 5.2 增加 Web 类型：
  - `MediaEvidence`
  - `MediaChannel`
  - `MediaPreview`
  - `MediaObjectDetail`

- [ ] 5.3 增加 client helpers：
  - `getMedia(id)`
  - `getMediaPreviewBlob(id)`，通过现有 Axios client 携带 Bearer token 请求 `/media/{id}/preview`，并设置 `responseType: 'blob'`。

- [ ] 5.4 组件通过 `URL.createObjectURL(blob)` 创建临时预览地址；切换 evidence、关闭 modal 或组件卸载时必须调用 `URL.revokeObjectURL`。不得直接使用 `<img src="/api/media/...">`，因为当前 Bearer token 不会由普通图片请求自动附加。

- [ ] 5.5 `AlertMediaEvidence` 使用紧凑 evidence rows，不在已有 alert drawer 内嵌套装饰性 cards。

- [ ] 5.6 点击查看后打开有限高度、可滚动的 focused modal；关闭按钮始终可见。

- [ ] 5.7 图片包含有效 alt；未知 media type 不使用破损图标占位。

- [ ] 5.8 增加完整中英文文案，包括 loading、empty、available、unavailable、unsupported、channel、capture time、duration、preview failed。

- [ ] 5.9 运行：

```bash
cd web
npm run test:unit -- \
  src/test/components/alert/AlertMediaEvidence.test.tsx \
  src/test/pages/Alerts.test.tsx \
  src/test/api/client-2.test.ts
```

### 完成标准

- 告警详情不再以 `event_video_placeholder` 作为主要呈现。
- 预览状态清晰，错误可恢复。
- 抽屉操作和关闭入口在桌面与移动 viewport 均可到达。

## Task 6：设备通道 Web、demo migration 与端到端场景

### 文件

- 修改 `web/src/pages/DeviceDetail.tsx`
- 修改 `web/src/test/pages/DeviceDetail.test.tsx`
- 修改 `web/src/i18n/index.ts`
- 修改 `web/src/App.css`
- 新建 `migrations/000023_demo_media_evidence.up.sql`
- 新建 `migrations/000023_demo_media_evidence.down.sql`
- 新建 `web/e2e/16-alert-media-evidence.spec.ts`

### 目标

让 Docker demo 同时具备一个可预览 evidence 和一个不可预览 evidence，并在设备详情显示 CH1 / CH2。

### 步骤

- [ ] 6.1 先写 DeviceDetail unit test，断言：
  - 独立媒体通道 section 存在。
  - channel number、name、type、status 显示正确。
  - 空 channel 使用明确空状态。

- [ ] 6.2 新 migration 只调整 demo 固定 ID，不修改历史 migration：
  - 为现有 clip metadata 增加受控 `preview_uri`。
  - 新增一条无 preview 的 demo evidence，用于 unavailable 状态。
  - down migration 删除新增 evidence，并移除现有 demo clip 的 preview metadata key。

- [ ] 6.3 migration 使用稳定 UUID 和 `ON CONFLICT`，保证重复启动可预测。

- [ ] 6.4 新 E2E 覆盖：
  1. 登录 demo。
  2. 打开包含 evidence 的 seeded alert。
  3. 看到 media type、CH1 和 duration。
  4. 打开真实 preview 并确认图片非空。
  5. 关闭 preview 后 alert drawer 仍可操作。
  6. 看到 unavailable evidence 的降级状态。
  7. 从 alert 进入 device detail。
  8. 设备详情显示 CH1 / CH2。

- [ ] 6.5 E2E 不依赖公网、S3 或当前时间；通过固定 demo 关系发现记录。

- [ ] 6.6 在 Docker 中应用 migration 并运行 E2E。

### 完成标准

- demo 数据足以人工体验 evidence 正常态和降级态。
- preview 图片真实非空，不是文本伪装。
- device media channels 与 seeded component/channel 一致。

## Task 7：API 文档、版本、完整验证与验收收口

### 文件

- 修改 `docs/api-contract-v1.md`
- 修改 `docs/testing.md`
- 修改 `docs/README.md`
- 新建 `docs/product-runtime-v1.8-status.md`
- 修改 `VERSION`

### 步骤

- [ ] 7.1 API Contract 记录：
  - alert detail `media_evidence`。
  - `GET /api/media/{id}`。
  - `GET /api/media/{id}/preview`。
  - device detail `media_channels`。
  - scope、错误码和 `media_hints` 兼容策略。

- [ ] 7.2 将 `VERSION` 更新为 `v1.8`，继续由现有构建注入机制生成 Web 版本号。

- [ ] 7.3 在 `docs/testing.md` 增加 v1.8 focused commands。

- [ ] 7.4 更新 `docs/README.md`，将 v1.5-v1.8 的 active design / plan / status 补齐，避免索引停留在 v1.4。

- [ ] 7.5 Docker-first backend focused verification：

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./internal/service/repository ./internal/service/media ./internal/api/handler \
  -run 'TestMedia|TestAlert.*MediaEvidence|TestDevice.*MediaChannel' -count=1
```

- [ ] 7.6 Backend broader regression：

```bash
docker run --rm --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  go test ./internal/service/repository ./internal/service/media ./internal/api/handler -count=1
```

- [ ] 7.7 Web unit regression 与 build：

```bash
cd web
npm run test:unit -- \
  src/test/components/alert/AlertMediaEvidence.test.tsx \
  src/test/pages/Alerts.test.tsx \
  src/test/pages/DeviceDetail.test.tsx \
  src/test/api/client-2.test.ts \
  src/test/i18n/i18n.test.ts \
  src/test/version.test.ts
npm run build
```

- [ ] 7.8 Docker rebuild：

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker compose -f deploy/docker-compose.yml --profile demo ps
```

- [ ] 7.9 E2E regression：

```bash
cd web
npm run test:e2e -- \
  14-alert-workflow.spec.ts \
  15-single-device-runtime.spec.ts \
  16-alert-media-evidence.spec.ts
```

- [ ] 7.10 开发者必须亲自完成浏览器验收，至少覆盖：
  - 中文环境。
  - 英文环境。
  - 桌面 viewport。
  - 移动 viewport。
  - evidence 预览打开与关闭。
  - preview unavailable 降级状态。
  - alert drawer close 与处置按钮可达。
  - device CH1 / CH2 显示。

- [ ] 7.11 产品负责人手工验收后，在 status 文档记录结果。

- [ ] 7.12 运行：

```bash
git diff --check
git status --short --branch
```

### 完成标准

- 所有自动化验证通过，已知 warning 明确记录。
- Docker demo 无新增强制服务。
- 开发者浏览器验收和产品负责人手工验收均有证据。
- `docs/product-runtime-v1.8-status.md` 只记录实际执行结果，不预填 Passed。

## 6. 人工验收清单

产品负责人最终验收建议按以下顺序：

1. 确认左侧版本显示 `v1.8`。
2. 进入告警中心并打开 demo 告警详情。
3. 确认证据区域显示媒体类型、CH1、采集时间和 30 秒时长。
4. 打开可用 preview，确认显示真实图片。
5. 关闭 preview，确认仍停留在同一告警上下文。
6. 确认另一条 evidence 显示不可预览，而不是破损图片。
7. 确认告警抽屉关闭、备注、确认、关闭等操作仍可达。
8. 从告警进入设备详情，确认 CH1 / CH2 媒体通道。
9. 切换英文，确认文案完整且不溢出。
10. 使用无 scope 或受限组织账号验证不可越权访问 media URL。

## 7. 明确延期

以下内容不应在实施过程中进入 v1.8：

- 实时视频直播。
- JT/T 1078 完整媒体传输。
- 多通道直播宫格。
- 视频转码与 Range streaming。
- 录像时间轴与录像检索。
- 媒体上传、删除和保留策略。
- 独立视频中心。
- MinIO / S3 作为默认依赖。
- `media:read` 独立权限体系。
- ADAS / DMS 算法配置与驾驶行为评分。
- 网关运营控制台。
- 一资产多设备 telemetry source policy。

## 8. 计划完成判定

只有同时满足以下条件，才能宣布 v1.8 完成：

- Rich media evidence API 已上线并保持 hints 兼容。
- Preview API 不暴露 storage URI，不支持任意远程读取。
- 告警 UI 正常展示证据与降级状态。
- 设备详情展示 media channels。
- tenant / organization scope 自动化测试通过。
- Docker demo 自包含可体验。
- focused tests、broader regression、Web build、E2E 全部通过。
- 开发者完成中英文、桌面与移动人工验收。
- 产品负责人完成手工验收。
- status 文档准确记录实际结果。
