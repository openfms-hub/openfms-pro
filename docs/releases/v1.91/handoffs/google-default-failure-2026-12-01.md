# v1.91 Google“设为默认”失败：只读排查交接

**日期：**2026-12-01  
**范围：**隔离栈 `v191-amap-verify`（Web `http://localhost:28800`），main `b9a9c0d`；只调查，不改产品代码、不改配置、不提交。  
**结论：**产品缺陷。Google 已启用、`api_key` 凭据状态为 configured；但 repository 选择默认图层时硬编码 `layer.code='standard'`，而 Google seed 和运行库都只有 `roadmap`。查询无行被错误映射为“供应商不存在”404。与用户配置、Key 有效性或外网无关；本次未验证 Google SDK 加载或渲染。

## 证据链（全部脱敏）

- `GET /api/map-settings` 只读观察：HTTP 200，默认供应商 `amap`、坐标系 `gcj02`（本轮 POST 前、后及续办开始再查，均为 amap）。另一个 Agent 可能临时切换供应商，因此仅代表观察时刻；本次没有写入或恢复操作。
- `GET /api/map-providers`：Google `enabled=true`、`credential_required=true`、`credential_status=configured`、`required_secret_keys=[api_key]`、`missing_secret_keys=[]`；高德需要 `api_key`+`security_js_code`，百度需要 `ak`，都已配置。Mapbox 尚未启用，缺的是 `access_token`。浏览器卡片的“Missing credentials: Access Token”来自 Mapbox，**不是** Google。脱敏字段见 `/tmp/openfms-v191-verify/google/providers-readonly.json`；不保留凭据末四位。
- 前一次在 Google 为非默认时发出的 `POST /api/map-providers/{id}/set-default`：HTTP **404**，错误码 `common.not_found`、消息 “Map provider not found”；请求前后默认都是 amap。脱敏响应：`/tmp/openfms-v191-verify/google/set-default-google.json`。这是已发生的失败请求，没有再重复写请求。
- 只读 SQL（仅隔离栈 `timescale`，未读取 secret_config）：`map_providers` / `map_layers`：高德 `standard`、`satellite`；百度 `standard`；Google **`roadmap`**；Mapbox **`streets`**；OSM `standard`。`standard_count`：Google=0、Mapbox=0，其他各=1。Google 配置行 `enabled=true`、`status=configured`、脱敏 `api_key` mask configured=true。运行库默认图层在只读观察时为 amap/standard。输出见 `/tmp/openfms-v191-verify/google/layers-readonly.txt` 与 `lookup-readonly.txt`。
- Seed：`migrations/000015_dictionaries_settings.up.sql:285-295` 固定 Google 图层码 `roadmap`、Mapbox 图层码 `streets`；迁移文件 `:340-343` 自身也有 `standard` JOIN，但本次故障直接发生在 repository 设置默认的查询。
- Repository：`internal/service/repository/map_settings.go:357-366` 先验证 enabled/凭据；`:379-390` 用 `JOIN map_layers ... AND layer.code = 'standard'`，`sql.ErrNoRows` 返回 `ErrNotFound`；`:397-417` 的写入发生在该查询**之后**，所以 404 时配置不变。`:529-539` 各供应商的必需凭据字段。另 `ListProviders` 在 `:177-180` 也只 LEFT JOIN `standard`，使 Google/Mapbox 在列表显示时拿不到真实图层类型等信息。
- Handler：`internal/api/handler/map_settings.go:95-110` 将凭据缺失映射为 400 `map_provider.credential_required`，`ErrNotFound` 映射为 404 `common.not_found`。本次 404 不是凭据错误。
- 前端：`web/src/pages/MapSettings.tsx:48-60` 捕获异常后统一显示 `map_settings.set_default_failed`，丢弃响应错误码；翻译为 “Failed to set default provider”。请求定义在 `web/src/api/client.ts:235-236`。这掩盖了 404 和具体原因，增加排障成本。

## 影响范围与建议（未实施）

1. Google 只要保持 seed 的 `roadmap` 图层，**即使凭据齐全也无法设为默认**；Mapbox 若将来启用并配置 `access_token`，其 `streets` 图层也会遇到同一问题（未做写入实测）。高德/百度/OSM 有 `standard`，不受本条路径影响。
2. 修复 `internal/service/repository/map_settings.go`：将设置默认时的硬编码 `standard` 改为明确的默认图层选择规则（例如 provider-specific `google→roadmap`、`mapbox→streets`，其余 `standard`，或者数据库声明默认图层后按配置读取）；同步检查 `ListProviders` 中的 `standard` JOIN，以及 migration seed 初始化的图层选择。不能仅把 `ErrNotFound` 改成另一错误码而不修查询。应保留“供应商没有任何可用图层”时的明确错误，避免任意选第一层导致卫星/街道混用。评估已有租户配置兼容性；本任务不做迁移。
3. 回归测试：在真实迁移 seed 的数据库上测试 Google `roadmap` 成功设置默认并验证返回 `wgs84` 和默认图层 ID；补 Mapbox `streets`、高德/百度 `standard`、无图层、未配置密钥、未启用以及跨租户隔离用例。现有 `internal/service/repository/map_settings_test.go:235-350` 主要覆盖高德和 OSM，未覆盖 Google/Mapbox 的设置默认路径。
4. 前端 `web/src/pages/MapSettings.tsx:48-60` 按服务端错误码提供可理解的错误提示，保留未识别错误兜底；后端不要将“图层不存在”误报为“供应商不存在”。避免展示密钥、令牌。

**未验证：**Google SDK 实际加载、地图渲染、Google Key 有效性以及 Mapbox 启用后的实际响应。仅诊断“设置默认”失败；没有尝试更改默认供应商或 Key。所有证据文件均不含密钥/令牌/安全密钥。
