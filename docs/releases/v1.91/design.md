# OpenFMS v1.91 设计：多地图 Key 通路与适配器加载

**状态:** 第 5 节的 4 项决策已由用户确认（2026-11-29）；2026-12-04 主线审核：有条件通过，见第 6 节。实现已先于审核合并，下文以第 6 节的更正为准
**日期:** 2026-11-29
**范围:** 浏览器端 Key 的存放与下发、高德安全密钥处理、SDK 动态加载与失败回退、Key 取值收敛点、是否需要 DDL。

以下“现状”均来自 2026-11-29 读代码，未在运行环境复现。涉及三家 SDK 行为的内容来自官方文档记忆，**未用真实 Key 验证**，标为“待验证”。

## 1. 现状

- Key 存放：表 `tenant_map_provider_configs`（迁移 000038）有 `public_config`、`secret_config`（JSONB）、`secret_mask`。`secret_config` 在库中是明文 JSON，没有加密。
- 必填密钥由 `mapProviderRequiredSecretKeys` 决定：高德 `api_key` + `security_js_code`；百度 `ak`；Google `api_key`。设置页 `MapSettings.tsx` 按这些名字录入，接口只回掩码（`configured` + `last4`），前端拿不到明文。
- 下发：`GET /map-settings` 只返回瓦片、坐标系、`adapter_kind`、`render_mode`，没有 Key 字段。
- 权限：`/map-settings`、`/map-providers`、`/asset-marker-rules` 都要 `dictionary:read`。没有该权限的账号（如 `east_ops`）读不到设置，Task 6 之后地图页对他们直接用 OSM 兜底。
- 适配器：`createMapAdapter` 同步返回 MapLibre 实现，不看供应商；`getDrawCoordSystem` 在 `render_mode` 为 `placeholder`/`fallback` 时按 WGS84 绘点，否则按 `display_coord_system`。使用适配器的页面有三个：`MapPage`、`TrackHistory`、`Geofences`。
- 部署：`nginx.conf` 只代理 `/api/` 到 backend，没有 CSP 响应头，不会拦截第三方 SDK 域名。

## 2. 设计决策

### 2.1 Key 存放：不改 DDL，不迁移数据

- 浏览器端 Key（高德 `api_key`、百度 `ak`、Google `api_key`）继续存在 `secret_config` 里，沿用现有字段名和设置页，已保存过的值不用重新录入。
- 高德 `security_js_code` 继续存在 `secret_config`，**永不下发给浏览器**（见 2.3）。
- 不往 `public_config` 搬 Key：它会被设置页整体回写，混放容易误改，而且需要数据迁移。
- **结论：v1.91 不需要 DDL。**

### 2.2 Key 下发：只给默认供应商，且只给浏览器端 Key

`GET /map-settings` 新增可选对象 `sdk`，仅当默认供应商是高德/百度/Google 且凭据齐全时返回：

```json
"sdk": {
  "kind": "amap_js | bmapgl | google_maps_js",
  "key": "<浏览器端 Key>",
  "version": "2.0",
  "service_host": "/api/map-proxy/amap/<token>"   // 仅高德
}
```

- 不返回其他供应商的 Key，不返回 `security_js_code`，不返回掩码以外的任何服务端密钥。
- `adapter_kind` 取值扩展为 `amap_js`、`bmapgl`、`google_maps_js`；凭据齐全时 `render_mode=native`，缺失时仍为 `placeholder`/`fallback`。
- **浏览器端 Key 本来就对浏览器可见**，防滥用只能靠各平台侧的域名/Referer 白名单。design 和设置页提示里都要写明：Key 必须在平台侧限制域名。

### 2.3 高德安全密钥

高德 JS API 2.0 要求配置 `securityJsCode`，官方推荐不要把它放进前端，而是用 `serviceHost` 指向自己的代理，由代理在转发时补上 `jscode`。静态 Nginx 配置无法按租户注入，所以不选 Nginx。

| 方案 | 做法 | 优点 | 缺点 |
| --- | --- | --- | --- |
| **A（推荐）Backend 代理 + 短期签名令牌** | 新增 `/api/map-proxy/amap/{token}/...`，白名单转发到高德，转发时追加 `jscode`；`token` 在 `/map-settings` 响应里签发，内含租户 ID 和过期时间 | `jscode` 不出服务端；不需要 DDL | 要写代理、签名和限流；SDK 发请求不带登录态，只能靠令牌识别租户；需用真实 Key 验证 |
| B 直接下发 `security_js_code` | 浏览器设置 `window._AMapSecurityConfig = { securityJsCode }` | 实现最简单 | 安全密钥暴露给所有登录用户，等于放弃它的保护作用 |

**已确认采用 A。** 若 A 在真实 Key 验证中走不通，才退到 B，并在 status 里写明已暴露。

A 的约束：

- 代理只放行 GET，路径白名单（高德样式/矢量/搜索等 SDK 实际用到的路径，具体清单以真实 Key 抓包为准），拒绝其他路径。
- 令牌格式与派生（不使用 JWT，避免被当成登录令牌）：
  - 载荷 JSON：`{"v":1,"t":"<tenant_id>","p":"amap","exp":<unix 秒>}`，base64url（无填充）编码为 `P`。
  - 派生密钥：`K = HMAC-SHA256(JWT_SECRET, "openfms/map-proxy/v1")`，不新增密钥配置，也不直接用 `JWT_SECRET` 签名。
  - 令牌：`P + "." + base64url(HMAC-SHA256(K, P))`；校验用 `hmac.Equal`，并检查 `v`、`p`、`exp`。
  - 有效期 1 小时，每次拉 `/map-settings` 都重新签发；轮换 `JWT_SECRET` 会使现有令牌失效，因有效期短可接受。
  - 令牌放在代理路径里，会进入 Nginx 访问日志。因有效期短且只能访问白名单路径，接受这一点，并在 Task 3 评估是否在日志中脱敏。
  - SDK 实际如何拼接 `serviceHost` 与路径，以真实 Key 抓包为准，未验证。
- 按令牌/IP 限流；日志不记录 `jscode`，不记录完整查询串。
- 代理不是开放转发：令牌无效、过期、租户未启用高德时返回 403。

### 2.4 `/map-settings` 的权限（已确认）

没有 `dictionary:read` 的账号读不到设置，会永远看 OSM，和“切换默认地图不需要改代码”的目标冲突。

- **已确认：** `GET /map-settings` 放宽为“已登录即可”。它不含任何服务端密钥，只含浏览器端 Key，而浏览器端 Key 对所有会打开地图的用户本来就必须可见。`/map-providers`、`/asset-marker-rules` 不变。
- 影响：Task 6 已合并的 `MapPage` 里，“无 `dictionary:read` 就不请求 `/map-settings`”要改成只对 `/asset-marker-rules` 生效，并更新对应单测。
- 未采用：新增 `GET /map-runtime` 专用接口。改动更小，但多一个接口。

### 2.5 坐标：页面一律传 WGS84，适配器内部转换

与 plan 的已确认决策一致。落到接口上：

- 页面给适配器的 `MapPoint` 一律是 WGS84；适配器按自身地图转换（高德 GCJ-02、百度 BD-09、Google/OSM 不转）。
- 因此 `getDrawCoordSystem` 在适配器落地后应恒为 `wgs84`，`display_coord_system` 只作为信息字段保留。这一步放在 Task 3 随高德适配器一起改，并同步修改 `MapPage`/`TrackHistory`/`AssetDetail` 的调用点和测试。
- 围栏等在地图上产生的坐标，适配器在输出前转回 WGS84；GCJ-02 反算约 1–2 米误差，仅用于显示。
- 复用 Task 2 的 `coordTransform.ts`，适配器不另写转换。

### 2.6 SDK 动态加载与失败回退

`createMapAdapter` 当前是同步的，而三家 SDK 都要异步加载。为避免“半个适配器”的重放逻辑，采用先解析运行时、再创建适配器：

```ts
resolveMapRuntime(settings): Promise<{ settings: MapSettings; fallbackReason?: string }>
createMapAdapter(options)   // 保持同步，只接收已解析的 settings
```

- `resolveMapRuntime` 负责加载对应 SDK（`<script>` 动态注入，同一页面同一 SDK 只加载一次），带超时（建议 10 秒）。成功则返回原 settings；失败则返回 OSM 的 settings 和 `fallbackReason`。
- 三个页面在创建地图前先 `await resolveMapRuntime(...)`，有 `fallbackReason` 时显示提示条，沿用现有 `runtime_warning` 的 i18n 机制，新增文案中英文各一份。
- 三种回退场景：未配置 Key（后端已返回 `placeholder`/`fallback`）；SDK 加载失败或超时；Key 无效。
- **Key 无效的检测是尽力而为：** SDK 脚本通常能加载成功，鉴权失败体现在后续请求或 SDK 的错误回调里，三家表现不同。
- **2026-12-01 浏览器验证（高德，隔离栈 `v191-amap-verify`）：** 仅在浏览器端替换 `/map-settings` 响应里的 `sdk.key`（库内设置未改）后，`/map`、`/tracks`、`/geofences` 均回退 OSM 并显示“SDK 加载失败”提示，无控制台报错。该结论**只覆盖 SDK 加载失败路径**；Key 加载成功但 `/_AMapService` 返回非 200 的运行期鉴权失败**未验证**，百度、Google 同样未验证。见 [pages-verify-2026-12-01.md](handoffs/pages-verify-2026-12-01.md)。

### 2.7 Key 取值收敛点

后端新增单一函数，所有下发 Key 的代码都经过它：

```go
ResolveBrowserCredentials(ctx, tenantID, providerCode) (BrowserCredentials, error)
// BrowserCredentials{ Key string; SecurityCode string; Source string }
```

- v1.91 只实现 `Source="tenant"`：读该租户自己的配置，由 admin 在设置页维护（即 plan 里的“系统级”）。
- 以后做系统 Key 回退或积分计量时，只改这个函数，不动 handler 和前端。
- `SecurityCode` 只给代理用，不进入任何 API 响应。

## 3. 对任务拆分的影响

- **Task 3（高德）** 要包含：`sdk` 字段与 `ResolveBrowserCredentials`、Backend 代理与令牌、`resolveMapRuntime`、高德适配器、`getDrawCoordSystem` 改为恒 WGS84、`/map-settings` 权限调整及对 Task 6 门控的修正。后端部分建议拆成独立提交，便于单独审核。
- **Task 4（百度）、Task 5（Google）** 只加适配器、SDK 加载器和 `sdk.kind`，不再改后端通路。
- 三个适配器各自独立提交，不变。

## 4. 风险与未验证项

- 三家 SDK 的加载地址、版本参数、鉴权失败的表现，以及高德 `serviceHost` 的请求路径清单，均未用真实 Key 验证。
- 代理的安全强度取决于路径白名单和限流，真实抓包前给不出最终清单。
- `secret_config` 在数据库中是明文，沿用现状，不在 v1.91 处理；如要加密，另立任务。
- 平台侧域名白名单必须由申请 Key 的人配置，代码无法替代。
- Google 在国内网络可能访问不了，验证环境不通时在 status 中标“未验证”。
- 若真实设备接入后发现某型号上报 GCJ-02，二次转换会偏数百米，见 plan 第 7 节。

## 5. 已确认的决策（用户，2026-11-29）

| # | 问题 | 结论 |
| --- | --- | --- |
| 1 | 高德安全密钥 | 方案 A：Backend 代理 + 短期令牌，`security_js_code` 不下发；真实验证走不通才退方案 B，并在 status 写明已暴露 |
| 2 | `/map-settings` 权限 | 放宽为已登录即可；`/map-providers`、`/asset-marker-rules` 权限不变；Task 6 的门控改为只对 `/asset-marker-rules` 生效 |
| 3 | 坐标约定 | 页面一律传 WGS84，`getDrawCoordSystem` 恒为 `wgs84`，Task 3 随高德适配器改 |
| 4 | DDL | 不需要；`secret_config` 明文存储沿用现状，加密另立任务 |

这 4 项是用户决策，不等于主线已审核通过；其余部分仍待主线审核。


## 6. 2026-12-04 主线审核结论

**结论：有条件通过。** 方向合理，不需要 DDL。以下是对原文的更正和跟踪项。

**更正：**

- 高德代理实际路径为 `/_AMapService/{token}/*`（`b9a9c0d`，高德安全模式要求），不是 2.2、2.3 写的 `/api/map-proxy/amap/{token}`。
- `render_mode` 语义已变更：有客户端适配器（amap、baidu、google）且凭据已配置时报告 `native`（`1004c5a`、`0157ace`），Mapbox 仍为 `placeholder`。2.2 的描述以此为准。
- 2.3 的“路径白名单以真实抓包为准”尚未做，仍是未关闭项。

**安全跟踪项：**

- 令牌进 Nginx 访问日志的脱敏未评估；限流为单进程内存，多实例下失效，部署前提应写明为单实例。
- `/map-settings` 对所有已登录账号开放，2026-12-04 实测无任何角色的 `noscope` 可取到 `sdk`（`kind`、`key`），未返回 `security_js_code`。Key 防滥用只能靠平台侧域名限制。
- `secret_config` 明文存储：排入 v1.92 处理。
- 百度 Referer 白名单为 `*`，上线前必须收紧。

**其他：**

- `display_position` 保留不回填，目前无使用方，建议后续评估退出计划。
- 轨迹脏点（经度 4220.98）来源未查明，前端与轨迹接口各自过滤；归属待定。
- Google 设默认时硬编码 `standard` 图层的缺陷说明“设默认供应商”缺少测试，已修复，建议补充覆盖。
