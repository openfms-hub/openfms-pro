# Product Runtime v1.64 地图供应商与 API Key 配置 MVP 状态

## 状态

已实现，等待人工验收。

## 实现范围

- 新增 `tenant_map_provider_configs`，支持租户级地图供应商启用状态、公开配置、敏感配置、密钥掩码和配置状态。
- `GET /api/map-providers` 返回供应商运行视图，包含：
  - `enabled`
  - `renderable`
  - `credential_required`
  - `credential_status`
  - `credential_mask`
  - `public_config`
- 新增 `PUT /api/map-providers/{id}/config`，用于保存供应商配置。
- API 不返回 `secret_config` 明文。
- `POST /api/map-providers/{id}/set-default` 增加启用、凭据、可渲染校验。
- Web `Map Settings` 页面增加供应商配置弹窗。
- OSM 继续作为无凭据 fallback。

## 非目标

- 不接入真实 Google / 高德 / 百度 SDK。
- 不验证第三方 API Key 的真实有效性。
- 不实现服务端地图代理、KMS 或外部 Secret Manager。
- 不改变 v1.63 已完成的 MapAdapter 基础渲染链路。

## 验证

- Go 针对性测试：
  - `go test ./internal/service/repository ./internal/api/handler ./internal/api/router -run "MapSettings|MapProvider"`
- Web 单元测试：
  - `npm run test:unit -- src/test/pages/MapSettings.test.tsx src/test/utils/mapProviders.test.ts`
- Web 构建：
  - `npm run build`

## 人工验收点

- Web 左上角版本显示为 `v1.64`。
- `Map Settings` 页面可以看到 OSM、Google、AMap、Baidu、Mapbox 等供应商。
- OSM 显示为无需凭据，并保持可用。
- Google / 高德 / 百度 / Mapbox 在没有密钥时显示为未配置或不可设为默认。
- 点击供应商 `配置`，可启用供应商并填写对应密钥字段。
- 保存后页面只显示掩码状态，例如 `****1234`，不显示密钥明文。
- 未实现真实地图 SDK 的供应商即使已配置凭据，也不应误导为已可渲染。
