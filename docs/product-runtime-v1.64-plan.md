# Product Runtime v1.64 地图供应商与 API Key 配置 MVP 计划

## 背景

v1.63 已完成 `MapAdapter` 抽象，当前默认地图仍通过 MapLibre + OSM 可正常运行。v1.64 的目标是把地图供应商配置从“只可查看和切换默认供应商”推进到“可管理供应商运行配置和 API Key 状态”。

本版本不要求真实 Google / 高德 / 百度 Key 已申请完成。没有真实 Key 时，Google / 高德 / 百度可以保持禁用或未配置状态，不影响 v1.64 的开发和验收。

## 当前基础

系统已有：

- 数据表：
  - `map_providers`
  - `map_layers`
  - `tenant_map_settings`
- 后端：
  - `GET /api/map-settings`
  - `GET /api/map-providers`
  - `POST /api/map-providers/{id}/set-default`
- Web：
  - `MapSettings` 页面可查看当前供应商。
  - 可将 renderable 的供应商设置为默认。
- 现状限制：
  - Google / 高德 / 百度等供应商缺少明确的 API Key / credential 配置模型。
  - Web 只能看到供应商是否可渲染，不能维护配置。
  - 不能区分“禁用”“未配置 Key”“已配置 Key 但不启用”“可选择为默认”等状态。
  - 敏感字段不能直接暴露给前端，但当前还没有专门的脱敏响应契约。

## 目标

v1.64 建立地图供应商配置 MVP：

- 支持租户级地图供应商启用/禁用。
- 支持保存 API Key / access token / client key 等敏感配置。
- API 响应只返回脱敏状态，不返回明文密钥。
- Web 地图设置页可维护供应商配置。
- 默认地图仍保持 OSM 可用。
- 没有真实第三方 Key 时，Google / 高德 / 百度仍可显示为“未配置/禁用”，不影响 demo。

## 设计原则

- OSM 是无凭据 fallback，必须始终可用。
- 第三方地图 Key 不写入代码、不写入前端构建产物、不写入文档示例明文。
- Web 只显示配置状态，例如：
  - `not_configured`
  - `configured`
  - `disabled`
  - `renderable`
- 后端负责决定供应商是否可设为默认。
- v1.64 不接真实第三方地图 SDK，不验证真实瓦片或 JSAPI 加载。
- 高德 `jscode` 等安全密钥按敏感配置处理，后续可通过服务端代理使用。
- 配置能力以租户为边界，不跨租户共享密钥。

## 数据模型建议

优先新增租户级配置表，而不是把敏感配置塞进 `map_providers.metadata`。

建议新增：

### `tenant_map_provider_configs`

字段建议：

| 字段 | 说明 |
| --- | --- |
| `id` | UUID 主键 |
| `tenant_id` | 租户 ID |
| `provider_id` | 地图供应商 ID |
| `enabled` | 租户是否启用该供应商 |
| `public_config` | 可返回前端的非敏感配置 JSON |
| `secret_config` | 敏感配置 JSON，API 不返回明文 |
| `secret_mask` | 脱敏摘要 JSON，例如是否已配置 key、尾号 |
| `status` | `not_configured` / `configured` / `invalid` |
| `updated_by` | 最近更新账号 |
| `updated_at` | 更新时间 |

唯一约束：

- `(tenant_id, provider_id)`

敏感字段 P0 先存在数据库 JSONB 中；后续生产化可演进到：

- 外部 Secret Manager。
- KMS 加密。
- 环境变量引用。
- 服务端代理签名。

P0 阶段不引入复杂密钥管理系统。

## API 设计

### `GET /api/map-providers`

扩展现有响应，增加配置状态字段：

```json
{
  "id": "uuid",
  "code": "amap",
  "name": "Amap",
  "provider_type": "tile",
  "enabled": false,
  "is_default": false,
  "display_coord_system": "gcj02",
  "requires_coordinate_correction": true,
  "credential_required": true,
  "credential_status": "not_configured",
  "credential_mask": {
    "api_key": false,
    "security_js_code": false
  },
  "renderable": false
}
```

### `PUT /api/map-providers/{id}/config`

用于租户级配置供应商：

```json
{
  "enabled": true,
  "public_config": {
    "region": "CN"
  },
  "secret_config": {
    "api_key": "******",
    "security_js_code": "******"
  }
}
```

规则：

- `secret_config` 只写入，不在 GET 响应返回明文。
- 空字符串表示不更新该字段；如需清空，使用显式 `clear_secret_keys`。
- `enabled=true` 时，如供应商要求 credential，但缺少必需字段，应返回 400。
- `osm` 不需要 credential，可启用且可设默认。

可选请求扩展：

```json
{
  "clear_secret_keys": ["api_key"]
}
```

### `POST /api/map-providers/{id}/set-default`

保留现有接口，但规则升级：

- 供应商必须 `enabled=true`。
- 如果供应商要求 credential，必须 `credential_status=configured`。
- 仍必须具备可渲染配置。
- 否则返回明确错误码，例如：
  - `map_provider.disabled`
  - `map_provider.credential_required`
  - `map_provider.not_renderable`

## Web 设计

在现有 `MapSettings` 页面增强：

- 当前供应商摘要保留。
- 供应商卡片增加：
  - 启用/禁用状态。
  - Credential 状态。
  - API Key 是否已配置的脱敏标识。
  - 坐标系提示。
  - 是否可设为默认。
- 提供配置弹窗或抽屉：
  - `Enabled` 开关。
  - API Key 输入。
  - 高德安全密钥 `security_js_code` 输入。
  - Mapbox token 输入。
  - Google API Key 输入。
  - 保存按钮。
- 已配置过的密钥不回显明文，只显示 `Configured`。
- 保存后刷新供应商列表。

## 供应商字段建议

### OSM

- credential_required: false
- 默认启用。
- 可作为 fallback。

### Google

- credential_required: true
- secret:
  - `api_key`
- public:
  - `region`
  - `language`

### 高德 AMap

- credential_required: true
- secret:
  - `api_key`
  - `security_js_code`
- public:
  - `version`
  - `plugins`
- 备注：
  - `security_js_code` 不能明文进入前端长期配置。
  - v1.65 如接真实 JSAPI，应优先考虑服务端配置或代理策略。

### 百度

- credential_required: true
- secret:
  - `ak`
- public:
  - `version`

### Mapbox

- credential_required: true
- secret:
  - `access_token`
- public:
  - `style`

## 不做

- 不接入真实 Google / 高德 / 百度地图渲染。
- 不实现服务端地图代理。
- 不实现 KMS/Secret Manager。
- 不实现 Key 可用性在线检测。
- 不实现地图供应商费用统计。
- 不实现路径规划、地理编码、逆地理编码。
- 不改变 MapAdapter 的运行时渲染逻辑。

## 验收点

1. Web 左上角显示 `v1.64`。
2. 地图设置页可看到 OSM、Google、高德、百度、Mapbox 等供应商。
3. Google / 高德 / 百度在没有 Key 时显示“未配置/禁用”或不可设为默认。
4. 可以为某个供应商打开配置弹窗并保存配置。
5. 保存后列表显示 credential 已配置，但不显示明文 Key。
6. 禁用或未配置凭据的供应商不能设置为默认。
7. OSM 仍可作为默认供应商，并保持地图页可正常加载。
8. `/api/map-providers` 不返回明文密钥。
9. Docker demo 无需真实 API Key 即可启动和通过验收。

## 实施任务

### Task 1：补充契约与状态文档

- 新增 `docs/product-runtime-v1.64-status.md`。
- 如实现中调整 API 响应字段，同步更新 `docs/api-contract-v1.md`。

### Task 2：新增租户级供应商配置迁移

- 新增 `tenant_map_provider_configs`。
- seed 默认配置：
  - OSM enabled。
  - Google / 高德 / 百度 / Mapbox disabled 或 not_configured。

### Task 3：Repository 扩展

- 扩展 `MapProvider` runtime view。
- 新增 `UpdateProviderConfig`。
- 实现 secret 脱敏：
  - 返回是否已配置。
  - 可返回尾号，例如 `****abcd`，但不返回完整值。

### Task 4：API Handler 扩展

- 新增 `PUT /api/map-providers/{id}/config`。
- `GET /api/map-providers` 返回 credential 状态。
- `set-default` 校验 enabled / credential / renderable。
- 增加明确错误码。

### Task 5：Web 类型与 API Client

- 扩展 `MapProvider` 类型。
- 新增 `updateMapProviderConfig`。
- 增加错误展示。

### Task 6：MapSettings 页面增强

- 增加配置入口。
- 增加配置弹窗。
- 增加凭据状态展示。
- 保留现有设置默认供应商能力。

### Task 7：验证与 Docker 更新

- Go targeted tests。
- Web build。
- MapSettings 页面测试。
- Docker rebuild。

## 自动验证建议

- Go：
  - `go test ./internal/service/repository ./internal/api/handler ./internal/api/router -run 'MapSettings|MapProvider'`
- Web：
  - `npm run build`
  - `npm run test:unit -- src/test/pages/MapSettings.test.tsx src/test/utils/mapProviders.test.ts`
- Docker：
  - `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`

## 风险与控制

- 风险：把敏感 Key 暴露到前端。
  - 控制：GET 响应只返回 mask/status，不返回 secret_config。
- 风险：没有真实 Key 导致无法验收。
  - 控制：v1.64 只验收配置闭环，不验收真实地图加载。
- 风险：配置模型过度复杂。
  - 控制：P0 用 JSONB 保存 public/secret 配置，不引入外部 Secret Manager。
- 风险：高德安全密钥未来需要服务端代理。
  - 控制：本版只记录配置状态，v1.65 接真实供应商前再确认加载策略。

## 后续关系

- v1.65：Google / 高德 / 百度基础切换。
- v1.66：轨迹 / 围栏适配多地图。
- v1.67：资产图标与 marker 规则。
