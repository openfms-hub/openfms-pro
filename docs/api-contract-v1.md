# OpenFMS API Contract v1

本文档定义 OpenFMS 目标数据模型下的 API 契约，用于指导后续 DDL、repository、handler、gateway 和 web 改造。

当前 `docs/api.md` 是 API 文档入口页；旧 MVP API 参考已归档到 `docs/archive/legacy-mvp-api.md`。本文档是当前活跃 API 契约。

当前 P0 runtime 已经围绕目标数据模型运行，但仍保留少量 demo 友好路径和响应兼容层。本文档同时标注：

- **P0 runtime contract:** 当前后端和 Web 实际遵循的接口契约。
- **Target resource contract:** 目标模型成熟后建议收敛到的资源边界。

Product Runtime v1 Web 页面遵循 `docs/product-workspace-ux-baseline-v1.md`。当 API 响应结构变化时，应同时更新本文档和 UX baseline 的字段需求，确保后端、Web 与产品工作流保持一致。

---

## 1. 设计目标

- API 以目标数据模型为中心，不长期兼容旧 `vehicles + fleets + telemetry(device_id string)` 语义。
- `assets` 是资产根资源，车辆是 `asset_type = vehicle` 的资产视图。
- `organizations` 是组织和车队根资源，车队使用 `type = fleet`。
- `devices`、`device_identities`、`asset_device_bindings` 是 IoT 接入治理核心资源。
- `telemetry_observations` 用于轨迹和历史遥测查询；地图当前状态读取 `asset_state_snapshots`。
- `events` 与 `alerts` 分离；告警有规则、实例和生命周期事件。
- 国内地图展示支持 `position/display_position` 和坐标系字段。
- P0 暂不启用 RLS，但所有接口必须在 tenant scope 内查询。

---

## 2. 通用约定

### 2.1 Base URL

```text
/api
```

目标 v1 API 可使用现有 `/api` 前缀。若希望和 MVP API 并行运行，可临时使用 `/api/v1`，但长期建议只有一个目标 API。

### 2.2 认证

沿用 JWT：

```http
Authorization: Bearer <access_token>
```

认证接口：

| Method | Path | 说明 |
|---|---|---|
| POST | `/auth/login` | 登录 |
| POST | `/auth/refresh` | 刷新 token |
| GET | `/auth/me` | 当前账号、角色、权限、租户上下文 |

### 2.3 租户上下文

P0 使用 token 中的 `tenant_id` 作为默认租户上下文。所有业务接口都只返回当前租户数据。

可选请求头：

```http
X-Tenant-Slug: default
```

用途：

- 单租户 demo 默认 `default`。
- 未来多租户管理后台可通过 slug 选择租户。
- 普通用户不可通过 header 越权切换租户。

### 2.4 响应 Envelope

P0 runtime 统一使用响应 envelope。所有 JSON 成功响应外层为：

```json
{
  "data": {},
  "request_id": "request-id"
}
```

所有 JSON 错误响应外层为：

```json
{
  "error": {
    "code": "asset.not_found",
    "message": "Asset not found"
  },
  "request_id": "request-id"
}
```

约定：

- `request_id` 与响应头 `X-Request-ID` 一致。
- 本文后续资源章节中的 `Response` 或 `Response item` 默认描述 `data` 内的 payload，不重复展示 envelope。
- `204 No Content` 不返回 body，也不返回 envelope。
- Web client 当前按 `res.data.data` 解包业务 payload；后端 handler/middleware 不应返回裸 payload。

### 2.5 分页

列表接口统一支持：

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `page` | integer | 1 | 页码 |
| `page_size` | integer | 20 | 每页数量，最大 100 |
| `sort` | string | 资源默认 | 例如 `created_at:desc` |

分页 payload：

```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

完整响应示例：

```json
{
  "data": {
    "items": [],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 0,
      "total_pages": 0
    }
  },
  "request_id": "request-id"
}
```

Product Runtime v1.5 首批标准化资源包括 `/assets`、`/devices`、`/alert-rules`、`/geofences`、`/unknown-devices`。这些接口必须继续使用 `items + pagination` 作为列表 payload，不回退为裸数组。payload 仍包在统一 envelope 的 `data` 字段中。

首批 Resource Workspace 列表的通用查询参数：

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `page` | integer | 1 | 页码，必须大于等于 1 |
| `page_size` | integer | 20 | 每页数量，必须大于等于 1，最大 100 |
| `sort` | string | 资源默认 | 必须命中对应资源的 allowlist |
| `keyword` | string | 空 | 关键词搜索；空值应按未提供处理 |
| `status` | string | 空 | 资源状态筛选；空值应按未提供处理 |
| `organization_id` | UUID | 空 | 显式组织范围筛选 |
| `org_id` | UUID | 空 | `organization_id` 的兼容别名 |

首批资源 sort allowlist：

| 资源 | 默认 sort | 允许 sort |
|---|---|---|
| `/assets` | `last_seen_at:desc` | `last_seen_at:desc`, `last_seen_at:asc`, `created_at:desc`, `created_at:asc`, `name:asc`, `name:desc` |
| `/devices` | `created_at:desc` | `created_at:desc`, `created_at:asc`, `name:asc`, `name:desc`, `last_seen_at:desc` |
| `/alert-rules` | `created_at:desc` | `created_at:desc`, `created_at:asc`, `name:asc`, `name:desc`, `severity:asc`, `updated_at:desc` |
| `/geofences` | `created_at:desc` | `created_at:desc`, `created_at:asc`, `updated_at:desc`, `name:asc`, `name:desc` |
| `/unknown-devices` | `last_seen_at:desc` | `last_seen_at:desc`, `first_seen_at:desc`, `seen_count:desc`, `observation_count:desc` |

列表参数错误使用稳定错误码：

| 场景 | HTTP | `error.code` |
|---|---|---|
| `page` 不是有效正整数 | 400 | `list.invalid_page` |
| `page_size` 不是有效范围内正整数 | 400 | `list.invalid_page_size` |
| `sort` 未命中资源 allowlist | 400 | `list.invalid_sort` |
| `organization_id` / `org_id` 不是 UUID 或其他筛选参数格式非法 | 400 | `list.invalid_filter` |

如果请求显式提供 `organization_id` 或 `org_id`，但该组织不在当前账号可见业务范围内，接口必须返回 `403` 和 `scope.out_of_scope`。这类请求不能静默降级为当前账号的默认范围，也不能伪装为空列表。

Telemetry、event、raw message 等时间序列或高吞吐流式资源，后续可以按场景引入 cursor 或 time-window pagination；不强制套用本节的 page/page_size 形态。

### 2.6 错误格式

错误语义由 `error.code` 表达，错误说明由 `error.message` 表达。P0 runtime 暂不统一返回 `details` 字段；需要字段级校验错误时，可在后续扩展为：

```json
{
  "error": {
    "code": "asset.not_found",
    "message": "Asset not found",
    "details": {
      "id": "uuid"
    }
  },
  "request_id": "request-id"
}
```

常见状态码：

| 状态码 | 说明 |
|---|---|
| 200 | 成功 |
| 201 | 创建成功 |
| 202 | 已接受异步操作 |
| 204 | 无响应体成功 |
| 400 | 参数错误 |
| 401 | 未认证 |
| 403 | 无权限 |
| 404 | 不存在 |
| 409 | 冲突，例如编码重复、绑定冲突 |
| 422 | 业务规则校验失败 |
| 500 | 服务端错误 |

### 2.7 坐标对象

接口中点位统一使用 GeoJSON Point 风格，坐标顺序为 `[lng, lat]`。

```json
{
  "type": "Point",
  "coordinates": [121.4737, 31.2304],
  "coord_system": "wgs84"
}
```

展示坐标：

```json
{
  "type": "Point",
  "coordinates": [121.4782, 31.2289],
  "coord_system": "gcj02"
}
```

### 2.8 时间

所有时间字段使用 ISO 8601/RFC3339：

```text
2026-07-05T10:30:00+08:00
```

数据库使用 `TIMESTAMPTZ`。

### 2.9 Runtime freshness summary

Product Runtime v1.7 exposes runtime summaries on asset, device, and alert detail responses so Web can show whether a single-device asset has usable current telemetry context.

Common runtime fields:

| 字段 | 说明 |
|---|---|
| `freshness_status` | `fresh`、`stale` 或 `missing` |
| `freshness_reason` | 后端可读原因，例如 `recent_telemetry`、`telemetry_stale`、`position_missing`、`no_bound_device` |
| `latest_telemetry_at` | 最新遥测时间；无遥测时为 `null` |
| `last_received_at` | 后端收到最新遥测的时间；无遥测时为 `null` |
| `source_device_id` / `source_device_name` | 当前 runtime 使用的来源设备；无来源时为 `null` |
| `data_age_seconds` | 当前时间与遥测时间的差值；无法计算时为 `null` |
| `data_delay_seconds` | 接收时间与遥测时间的差值；无法计算时为 `null` |

Semantics:

- `fresh`: 当前资产或设备有可用最新遥测，且仍在 freshness 窗口内。
- `stale`: 曾经有可用遥测，但最新遥测已经超出 freshness 窗口，或缺少关键位置字段。
- `missing`: 没有可用遥测、没有有效绑定设备，或 runtime 来源无法确定。

### 2.10 Resource Workspace 筛选提交语义（Product Runtime v1.15）

Web 资源工作台的自由输入筛选采用提交式语义：

- 文本、时间、ID 输入先写入页面草稿值。
- 点击“筛选”或在输入框按 Enter 后，才更新 URL 查询参数并触发 API 请求。
- 下拉框和单选类筛选仍可即时更新，因为它们是明确选择动作。
- “刷新”只刷新已提交查询，不读取未提交草稿。
- “重置筛选”清空已提交查询，并同步清空草稿值。

该规则不改变 API 参数本身，但要求 Web 不再对 Action、Resource Type、keyword 等自由输入字段逐字符请求。

---

### 2.11 Global Search / 全局快速搜索（Product Runtime v1.20）

全局快速搜索是平台顶部运营上下文栏的轻量聚合入口，用于快速定位资产、设备、司机和告警。它不是新的资源权限域，也不引入独立搜索基础设施。

v1.20 搜索必须继续使用当前 PostgreSQL 查询能力，不引入 Elasticsearch、Meilisearch、Typesense、搜索索引表或异步索引任务。

#### 2.11.1 搜索

```http
GET /api/search
```

请求参数：

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `q` | string | 必填 | 搜索关键词，trim 后至少 2 个字符。 |
| `limit` | integer | 8 | 总结果数量上限，范围 1-20。 |
| `types` | string | 空 | 可选逗号分隔类型：`asset,device,driver,alert`；为空表示搜索当前账号有权限的全部 P0 类型。 |
| `organization_id` | UUID | 空 | 可选组织子范围，必须在当前账号 scope 与顶部全局组织范围内。Web v1.20 默认不额外传。 |

P0 搜索类型：

| 类型 | 资源 | 搜索字段 | 跳转 |
|---|---|---|---|
| `asset` | 资产/车辆 | name、code、plate_no、VIN | `/assets/{id}` |
| `device` | 设备 | name、serial_no、protocol_hint、device identity raw/normalized value | `/devices/{id}` |
| `driver` | 司机 | name、employee_no、phone、email、license_no | `/drivers?driver_id={id}` |
| `alert` | 告警 | title、detail、type、asset/device context | `/alerts?alert_id={id}` |

权限与 scope：

- 需要登录。
- 不新增 `search:read` 权限。
- 每类结果按对应资源读取权限决定是否返回：`vehicle:read`/`asset:read`、`device:read`、`person:read`、`alert:read`。
- 搜索结果必须满足：账号授权 scope ∩ 顶部全局组织范围 ∩ 资源读取权限。
- 无有效业务 scope 的账号返回空结果，不默认放权。
- `href` 只是 Web 跳转提示，目标页面和详情 API 仍必须独立校验权限。

响应 payload：

```json
{
  "query": "沪A1002",
  "items": [
    {
      "type": "asset",
      "id": "asset-uuid",
      "title": "沪A1002",
      "subtitle": "A1002 · 上海城市配送车队",
      "status": "online",
      "matched_field": "plate_no",
      "href": "/assets/asset-uuid"
    }
  ]
}
```

完整响应示例：

```json
{
  "data": {
    "query": "沪A1002",
    "items": [
      {
        "type": "asset",
        "id": "asset-uuid",
        "title": "沪A1002",
        "subtitle": "A1002 · 上海城市配送车队",
        "status": "online",
        "matched_field": "plate_no",
        "href": "/assets/asset-uuid"
      }
    ]
  },
  "request_id": "request-id"
}
```

错误：

| 场景 | HTTP | `error.code` |
|---|---|---|
| `q` 为空或不足 2 字符 | 400 | `search.query_too_short` |
| `limit` 非法 | 400 | `search.invalid_limit` |
| `types` 包含未知类型 | 400 | `search.invalid_type` |
| `organization_id` 越权 | 403 | `scope.out_of_scope` |
| 未认证 | 401 | `auth.unauthorized` |

---

## 2A. Dashboard / 运营总览（Product Runtime v1.15-v1.16）

Dashboard 是已有业务资源的聚合视图，不是独立资源域。v1.15-v1.16 不新增 `dashboard:read` 权限。

### 2A.1 获取运营总览

```http
GET /api/dashboard/overview
```

用途：返回当前账号、当前租户和当前业务范围内的运营摘要，用作 Web 默认首页。

请求参数：

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `organization_id` | UUID | 空 | 可选。页面组织范围子集，必须在当前账号可见业务范围内。 |
| `recent_limit` | integer | 5 | 最近告警、未知设备、通知条数，范围 1-10。 |

权限与 scope：

- 需要登录。
- 不要求 `dashboard:read`。
- 必须有有效业务 scope；无有效 scope 返回 `403 scope.required`。
- `organization_id` 越权返回 `403 scope.out_of_scope`。
- 每个 section 按对应权限决定 `visible`。

| Section | 展示条件 |
|---|---|
| `assets` | `vehicle:read` |
| `devices` | `device:read` |
| `alerts` | `alert:read` |
| `notifications` | `alert:read` |
| `unknown_devices` | `unknown_device:read` 且 tenant scope |

响应 payload：

```json
{
  "scope": {
    "tenant_id": "tenant-uuid",
    "organization_id": "org-uuid",
    "organization_name": "上海城市配送车队",
    "scope_kind": "organization"
  },
  "scope_summary": {
    "tenant_id": "tenant-uuid",
    "organization_id": "org-uuid",
    "organization_name": "上海城市配送车队",
    "scope_kind": "organization"
  },
  "sections": {
    "assets": {
      "visible": true,
      "total": 32,
      "online": 20,
      "offline": 8,
      "alerting": 4
    },
    "devices": {
      "visible": true,
      "total": 34,
      "online": 21,
      "offline": 13,
      "stale": 5
    },
    "alerts": {
      "visible": true,
      "open": 6,
      "active": 3,
      "acknowledged": 2,
      "closed_today": 4,
      "recent": [
        {
          "id": "alert-uuid",
          "title": "Overspeed",
          "type": "overspeed",
          "severity": "warning",
          "status": "active",
          "asset_id": "asset-uuid",
          "asset_name": "沪A1002",
          "asset_code": "VH-SH-A1002",
          "device_name": "MDVR-001",
          "last_seen_at": "2026-07-15T08:00:00Z"
        }
      ]
    },
    "unknown_devices": {
      "visible": true,
      "open": 2,
      "recent": [
        {
          "id": "unknown-device-uuid",
          "protocol": "jtt808",
          "identity_type": "terminal_id",
          "normalized_value": "013800009999",
          "status": "new",
          "last_seen_at": "2026-07-15T08:00:00Z"
        }
      ]
    },
    "notifications": {
      "visible": true,
      "unread": 1,
      "recent": [
        {
          "id": "notification-uuid",
          "alert_id": "alert-uuid",
          "channel": "web",
          "status": "delivered",
          "title": "Overspeed",
          "created_at": "2026-07-15T08:00:00Z"
        }
      ]
    }
  },
  "metrics": [
    {
      "key": "alerts_open",
      "label_key": "dashboard.alerts_open",
      "value": 6,
      "severity": "warning",
      "link": {
        "resource": "alerts",
        "href": "/alerts?status=active",
        "filters": {
          "status": "active"
        }
      }
    }
  ],
  "work_items": [
    {
      "id": "alert-uuid",
      "key": "alert:alert-uuid",
      "resource": "alerts",
      "title": "Overspeed",
      "subtitle": "沪A1002",
      "status": "active",
      "severity": "warning",
      "occurred_at": "2026-07-15T08:00:00Z",
      "link": {
        "resource": "alerts",
        "href": "/alerts?alert_id=alert-uuid",
        "filters": {
          "alert_id": "alert-uuid"
        }
      }
    }
  ],
  "quick_links": [
    {
      "key": "assets",
      "label_key": "nav.assets",
      "path": "/vehicles",
      "permission": "vehicle:read",
      "resource": "vehicles",
      "href": "/vehicles"
    }
  ],
  "quick_actions": [
    {
      "key": "alerts",
      "label_key": "nav.alerts",
      "path": "/alerts?status=active",
      "permission": "alert:read",
      "resource": "alerts",
      "href": "/alerts?status=active",
      "filters": {
        "status": "active"
      }
    }
  ],
  "generated_at": "2026-07-15T08:00:05Z"
}
```

统计口径：

- `assets.alerting`：当前有未关闭告警的资产数量。
- `devices.stale`：无 `last_seen_at` 或最近上报超过 30 分钟的设备数量。
- `alerts.open`：`status <> closed` 的告警数量。
- `unknown_devices` 只统计当前租户内状态为 `new` 的未知设备。
- `metrics`：v1.16 标准运营指标数组。每个指标可带 `link`，用于 Web 从 Dashboard 进入资源工作台。
- `work_items`：v1.16 待处理事项数组，来源于最近告警、未知设备和通知。每项必须遵守当前权限与 scope。
- `quick_actions`：v1.16 快捷操作数组，与 `quick_links` 保持兼容；新增 `resource`、`href`、`filters` 供前端复用。
- `scope_summary`：v1.16 当前 Dashboard 范围摘要。为兼容 v1.15，`scope` 字段继续保留。

错误：

| 场景 | HTTP | `error.code` |
|---|---|---|
| 未登录 | 401 | `common.unauthorized` |
| 无有效业务 scope | 403 | `scope.required` |
| `organization_id` 越权 | 403 | `scope.out_of_scope` |
| `organization_id` 非 UUID | 400 | `list.invalid_filter` |
| `recent_limit` 非 1-10 | 400 | `dashboard.invalid_recent_limit` |

---

## 3. 权限点

P0 权限点建议：

```text
tenant:read
organization:read
organization:write
asset:read
asset:write
vehicle:read
vehicle:write
device:read
device:write
device_identity:read
device_identity:write
asset_binding:read
asset_binding:write
telemetry:read
event:read
alert:read
alert:write
alert_rule:read
alert_rule:write
geofence:read
geofence:write
person:read
person:write
media:read
command:read
command:write
unknown_device:read
unknown_device:write
dictionary:read
dictionary:write
account:read
account:write
role:read
role:write
audit:read
```

组织范围权限通过 `account_roles.scope_type/scope_id` 控制。

---

## 4. 资源总览

| 领域 | 资源 |
|---|---|
| 租户组织 | `/organization-scope`、`/organizations`、`/accounts`、`/roles`、`/permissions`、`/audit-logs` |
| 资产 | `/assets`、`/vehicles`、`/asset-groups` |
| 设备 | `/devices`、`/device-identities`、`/device-components`、`/device-sessions`、`/sims` |
| 绑定状态 | `/asset-device-bindings`、`/assets/{id}/state`、`/devices/{id}/state` |
| Telemetry | `/telemetry-observations`、`/assets/{id}/track`、`/devices/{id}/track` |
| 通知 | `/notifications`、`/notifications/unread-count` |
| 事件告警 | `/events`、`/alerts`、`/alert-rules` |
| 运营报表 | `/reports/operations-summary` |
| 空间 | `/geofences`、`/places` |
| 人员 | `/persons`、`/drivers` |
| 媒体指令 | `/media-objects`、`/media-streams`、`/commands` |
| 治理配置 | `/unknown-devices`、`/dictionaries`、`/map-settings` |

---

## 5. 认证与当前用户

### 5.1 POST /auth/login

Request:

```json
{
  "username": "admin",
  "password": "admin123",
  "tenant_slug": "default"
}
```

Response:

```json
{
  "access_token": "jwt",
  "refresh_token": "jwt",
  "expires_in": 900,
  "tenant": {
    "id": "tenant-uuid",
    "slug": "default",
    "name": "OpenFMS Demo"
  },
  "account": {
    "id": "account-uuid",
    "username": "admin",
    "display_name": "Administrator",
    "locale": "zh-CN",
    "timezone": "Asia/Shanghai",
    "permissions": ["asset:read", "device:read"]
  }
}
```

### 5.2 GET /auth/me

Response:

```json
{
  "tenant": {
    "id": "tenant-uuid",
    "slug": "default",
    "name": "OpenFMS Demo"
  },
  "account": {
    "id": "account-uuid",
    "username": "admin",
    "display_name": "Administrator",
    "roles": [
      {
        "id": "role-uuid",
        "code": "admin",
        "scope_type": "tenant",
        "scope_id": null
      }
    ],
    "permissions": ["asset:read", "asset:write"]
  }
}
```

### 5.3 GET /organization-scope

`/organization-scope` 是 Product Runtime v1 的前后端共同业务范围边界。它返回当前账号在当前租户内的有效组织范围和 scope 摘要，不返回资产、设备、告警或 telemetry 列表。

权限：

```text
已登录账号可读取自己的有效 scope，不要求 organization:read
```

`organization:read` 只控制 `/organizations` 管理列表和详情，不控制 `/organization-scope`。无组织管理权限的业务账号仍需要读取自己的有效业务范围，否则 Web 无法正确应用全局组织范围。

范围语义：

- 所有 scope 都先受当前 token 的 `tenant_id` 限制，不能跨 tenant。
- `tenant` scope 表示当前租户内全量可见，包含未归属组织的资产、设备和未知设备治理数据。
- `organization` scope 表示该组织自身和所有子组织，使用 `organizations.path` materialized path 前缀匹配。
- 同一账号多个 scope 按并集计算。
- 无有效 scope 时返回 `200` 和空业务范围，不默认放权。
- `asset_group`、`asset`、`device` scope 可进入摘要字段，具体资源 API 在后续任务中接入 enforcement。

Response:

```json
{
  "data": {
    "tenant_id": "11111111-1111-1111-1111-111111111111",
    "has_tenant_scope": true,
    "allow_unassigned_resources": true,
    "allow_unknown_devices": true,
    "direct_scopes": [
      {
        "scope_type": "tenant",
        "scope_id": "11111111-1111-1111-1111-111111111111"
      }
    ],
    "root_organization_ids": [
      "22222222-2222-2222-2222-222222222222"
    ],
    "organization_ids": [
      "22222222-2222-2222-2222-222222222222"
    ],
    "organizations": [
      {
        "id": "22222222-2222-2222-2222-222222222222",
        "parent_id": null,
        "code": "root",
        "name": "Default Tenant",
        "type": "company",
        "path": "/root",
        "status": "active"
      }
    ]
  },
  "request_id": "request-id"
}
```

Empty scope response:

```json
{
  "data": {
    "tenant_id": "11111111-1111-1111-1111-111111111111",
    "has_tenant_scope": false,
    "allow_unassigned_resources": false,
    "allow_unknown_devices": false,
    "direct_scopes": [],
    "root_organization_ids": [],
    "organization_ids": [],
    "organizations": []
  },
  "request_id": "request-id"
}
```

---

## 6. Organizations

组织、区域、公司、项目组和车队统一使用 organizations。车队是：

```text
organizations.type = fleet
```

### 6.1 Endpoints

Product Runtime v1.10 的组织管理端点：

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/organizations` | `organization:read` | 范围内列表、树和管理查询 |
| POST | `/organizations` | `organization:write` + tenant scope | 创建组织 |
| GET | `/organizations/{id}` | `organization:read` | 详情和轻量统计 |
| PUT | `/organizations/{id}` | `organization:write` + tenant scope | 更新名称、类型和状态 |
| DELETE | `/organizations/{id}` | `organization:write` + tenant scope | 归档组织，不物理删除 |

直接子级和全部后代继续使用列表查询，不在 v1.10 增加重复端点：

```text
GET /organizations?parent_id={id}
GET /organizations?organization_id={id}
```

`/api/fleets` 不作为目标长期根资源。前端可以显示“车队”，但 API 使用：

```text
GET /organizations?type=fleet
```

### 6.2 GET /organizations

Product Runtime v1.9 起，该接口使用统一的 `items + pagination` 列表结构，并执行当前账号的租户与组织范围约束。

Product Runtime v1.10 增加组织管理语义：

- tenant scope 账号可以按状态查询当前租户的 `active`、`inactive` 和 `archived` 组织。
- organization scope 账号只读取其有效活动组织子树。
- `/organization-scope` 继续只返回参与业务范围的活动组织，不承担管理列表职责。

Query：

| 参数 | 说明 |
|---|---|
| `page` | 页码，默认 1 |
| `page_size` | 每页数量，默认 20，最大 100；支持 10 |
| `sort` | 默认 `updated_at:desc`；支持创建时间、更新时间、名称和编码的升降序 |
| `keyword` | 按名称或编码模糊搜索；兼容别名 `search` |
| `type` | `company` / `department` / `fleet` / `project` / `region` |
| `parent_id` | 只查询指定父组织的直接子级 |
| `organization_id` | 查询指定组织及其全部后代；兼容别名 `org_id`、`ancestor_id` |
| `status` | `active` / `inactive` / `archived` |

范围规则：

- 返回结果只能来自当前账号的有效组织范围。
- `organization_id`、`org_id`、`ancestor_id` 或 `parent_id` 指向范围外组织时，返回 `403 scope.out_of_scope`。
- 非法 UUID、类型或状态返回 `400 list.invalid_filter`。
- 非法排序返回 `400 list.invalid_sort`。
- `/organizations?type=fleet` 是 P0 车队列表的目标 API；`/api/fleets` 暂时保留为兼容接口。

Response item:

```json
{
  "id": "org-uuid",
  "tenant_id": "tenant-uuid",
  "parent_id": null,
  "name": "Shanghai Fleet",
  "code": "shanghai-fleet",
  "type": "fleet",
  "status": "active",
  "path": "/root/shanghai-fleet",
  "depth": 1,
  "created_at": "2026-07-05T10:30:00+08:00",
  "updated_at": "2026-07-05T10:30:00+08:00"
}
```

列表 payload：

```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

### 6.3 POST /organizations

Request:

```json
{
  "parent_id": "parent-org-uuid",
  "name": "浦东运营部",
  "code": "PD-OPS",
  "type": "department"
}
```

Rules:

- `name`、`code`、`type` 和 `parent_id` 必填。
- `name` 去除首尾空格后长度为 1 至 128。
- `code` 长度为 2 至 64，只允许字母、数字、连字符和下划线。
- `code` 在租户内唯一，创建后不可修改。
- `type` 必须为 `company`、`department`、`fleet`、`project` 或 `region`。
- 父组织必须属于当前租户且为 `active`。
- 新组织默认状态为 `active`。
- `id`、`tenant_id`、`path`、`depth` 和时间戳由后端生成。
- 写入要求 `organization:write` 且账号具有 tenant scope。

### 6.4 GET /organizations/{id}

详情响应：

```json
{
  "id": "organization-uuid",
  "tenant_id": "tenant-uuid",
  "parent_id": "parent-uuid",
  "parent_name": "上海城市配送车队",
  "name": "浦东运营部",
  "code": "PD-OPS",
  "type": "department",
  "status": "active",
  "path": "/root/FLEET-SH/PD-OPS",
  "depth": 2,
  "direct_child_count": 0,
  "descendant_count": 0,
  "direct_asset_count": 3,
  "account_scope_count": 0,
  "created_at": "2026-07-14T10:00:00Z",
  "updated_at": "2026-07-14T10:00:00Z"
}
```

详情必须执行当前租户和账号有效组织范围约束。跨租户或范围外组织不能泄露存在性。

### 6.5 PUT /organizations/{id}

Request：

```json
{
  "name": "浦东运营中心",
  "type": "department",
  "status": "active"
}
```

Rules：

- 使用完整的可编辑字段语义，`name`、`type` 和 `status` 必填。
- `status` 只支持 `active` 与 `inactive` 之间转换。
- 不允许通过该端点修改 `code`、`parent_id`、`path`、`depth` 或 `tenant_id`。
- 根组织不可通过该端点修改。
- 停用前必须确认没有活动子组织、直属未归档资产和有效账号组织范围引用。
- 启用前父组织必须为 `active`。
- `archived` 组织不能通过普通更新恢复。

### 6.6 DELETE /organizations/{id}

`DELETE` 表示归档：

- 根组织不可归档。
- 存在未归档子组织时不可归档。
- 存在直属未归档资产或有效账号组织范围引用时不可归档。
- 成功后将状态更新为 `archived`，不物理删除。
- v1.10 不提供恢复归档组织的 API。

### 6.7 根组织保护

每个租户的根组织满足：

```text
code = root
parent_id = null
depth = 0
```

根组织的名称、编码、类型、父组织和状态在 v1.10 均为只读。租户名称与根组织名称同步进入后续租户设置版本。

### 6.8 组织管理错误码

| HTTP | `error.code` | 场景 |
|---|---|---|
| 400 | `organization.invalid_name` | 名称为空或过长 |
| 400 | `organization.invalid_code` | 编码格式不合法 |
| 400 | `organization.invalid_type` | 类型不受支持 |
| 400 | `organization.invalid_status` | 状态值或状态转换不受支持 |
| 403 | `scope.out_of_scope` | 读取范围外组织或父组织 |
| 403 | `organization.tenant_scope_required` | 非 tenant scope 账号尝试写组织结构 |
| 404 | `organization.not_found` | 当前租户和范围内组织不存在 |
| 409 | `organization.code_conflict` | 租户内编码重复 |
| 409 | `organization.root_protected` | 尝试修改或归档根组织 |
| 409 | `organization.parent_inactive` | 父组织不是活动状态 |
| 409 | `organization.has_active_children` | 停用前仍有活动子组织 |
| 409 | `organization.has_children` | 归档前仍有未归档子组织 |
| 409 | `organization.in_use` | 停用或归档前仍被资产或账号范围引用 |
| 409 | `organization.archived` | 尝试更新或重复归档已归档组织 |

### 6.9 Fleet 兼容边界

- Web 车队列表继续读取 `/organizations?type=fleet`。
- `/api/fleets` 暂时保留旧调用兼容。
- v1.10 不在 `/api/fleets` 增加新组织管理能力。
- Fleet 兼容仓储应逐步复用通用组织生命周期规则，避免两套写逻辑漂移。

### 6.10 Accounts（Product Runtime v1.11 目标）

账号管理属于租户级安全配置，不受顶部全局组织范围选择器收窄。所有正式账号端点除功能权限外，还要求当前账号具有 tenant scope。organization scope 账号不能通过这些接口管理下级账号，委派式账号管理不属于 v1.11。

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/accounts` | `account:read` + tenant scope | 账号管理列表 |
| POST | `/accounts` | `account:write` + tenant scope | 创建账号 |
| GET | `/accounts/{id}` | `account:read` + tenant scope | 账号详情 |
| PUT | `/accounts/{id}` | `account:write` + tenant scope | 更新账号档案 |
| DELETE | `/accounts/{id}` | `account:write` + tenant scope | 停用账号，不物理删除 |
| POST | `/accounts/{id}/enable` | `account:write` + tenant scope | 重新启用 disabled 账号 |
| POST | `/accounts/{id}/reset-password` | `account:write` + tenant scope | 管理员重置密码 |
| GET | `/accounts/{id}/role-bindings` | `account:read` + `role:read` + tenant scope | 读取角色与范围绑定 |
| PUT | `/accounts/{id}/role-bindings` | `account:write` + `role:write` + tenant scope | 完整替换角色与范围绑定 |

角色绑定是提权敏感操作，服务端必须同时检查账号和角色两个功能域的权限，不能只凭 `account:write` 授予高权限角色。

#### 6.10.1 GET /accounts

Query：

| 参数 | 说明 |
|---|---|
| `page` / `page_size` | 统一分页，默认 1 / 20 |
| `keyword` | username、display_name、email、phone |
| `status` | `active` / `disabled` / `locked` |
| `role_id` | 按角色过滤 |
| `scope_type` | v1.11 允许 `tenant` / `organization` |
| `organization_id` | 按组织 scope 过滤 |
| `sort` | username、display_name、created_at、updated_at、last_login_at 的 asc/desc |

Response item：

```json
{
  "id": "account-uuid",
  "username": "east_ops",
  "display_name": "East Fleet Operator",
  "email": "east_ops@openfms.local",
  "phone": null,
  "locale": "zh-CN",
  "timezone": "Asia/Shanghai",
  "status": "active",
  "last_login_at": "2026-07-15T08:00:00+08:00",
  "role_count": 1,
  "scope_summary": ["上海城市配送车队"],
  "created_at": "2026-07-05T00:00:00Z",
  "updated_at": "2026-07-15T00:00:00Z"
}
```

列表响应使用 `items + pagination`。`password_hash`、`auth_version` 和敏感 metadata 永不返回。

#### 6.10.2 POST /accounts

```json
{
  "username": "shanghai_viewer",
  "password": "initial-password",
  "display_name": "Shanghai Viewer",
  "email": "viewer@example.com",
  "phone": null,
  "locale": "zh-CN",
  "timezone": "Asia/Shanghai"
}
```

- username 租户内唯一，创建后不可修改。
- password 最少 8 字符，只在请求中出现。
- email 可为空；非空时租户内唯一。
- 创建状态固定为 active。
- 创建时可以没有角色绑定，账号可登录但业务资源不可见。
- 成功返回 `201` 和账号详情。

#### 6.10.3 PUT /accounts/{id}

使用完整可编辑档案：

```json
{
  "display_name": "Shanghai Readonly Operator",
  "email": "readonly@example.com",
  "phone": "13800000000",
  "locale": "zh-CN",
  "timezone": "Asia/Shanghai"
}
```

不接受 username、tenant_id、status、password、password_hash、auth_version 或角色绑定字段。

#### 6.10.4 生命周期与密码

- `DELETE /accounts/{id}` 将 active 账号更新为 disabled，并递增 auth_version。
- `POST /accounts/{id}/enable` 只允许 disabled -> active，不恢复旧 auth_version。
- locked 账号不通过普通 enable 解锁。
- `POST /accounts/{id}/reset-password` 请求为 `{ "new_password": "..." }`，更新 hash 并递增 auth_version，成功返回 `204`。
- 停用或重置密码后，旧 access/refresh token 在下一次 HTTP 请求或 WebSocket 握手时返回 401。
- 当前操作者不能停用自己、替换自己的绑定或使用管理员接口重置自己的密码。
- 任一操作不能使有效租户管理员数量变为 0。

#### 6.10.5 Role Bindings

GET response：

```json
[
  {
    "role_id": "role-uuid",
    "role_code": "operator",
    "role_name": "Operator",
    "scope_type": "organization",
    "scope_id": "organization-uuid",
    "scope_name": "上海城市配送车队"
  }
]
```

PUT 使用完整替换语义：

```json
{
  "bindings": [
    {
      "role_id": "role-uuid",
      "scope_type": "organization",
      "scope_id": "organization-uuid"
    }
  ]
}
```

规则：

- tenant scope 的 scope_id 必须为 null 或省略。
- organization scope 必须提供当前租户内 active 组织。
- role 必须属于当前租户且为 active。
- v1.11 拒绝 asset_group、asset、device 等其它 scope_type。
- 完全相同的绑定去重；非法绑定使整个事务失败并保留原集合。
- 当前操作者不能替换自己的绑定。

#### 6.10.6 Account 错误码

| HTTP | Code | 说明 |
|---|---|---|
| 400 | `account.invalid_username` | username 格式或长度错误 |
| 400 | `account.invalid_email` | email 格式错误 |
| 400 | `account.invalid_status` | 状态转换非法 |
| 400 | `account.invalid_password` | 密码不满足最小要求 |
| 400 | `account.invalid_role_binding` | 绑定结构或 scope_type 非法 |
| 403 | `account.tenant_scope_required` | 当前账号无 tenant scope |
| 403 | `account.self_protected` | 尝试执行自锁操作 |
| 404 | `account.not_found` | 当前租户内账号不存在 |
| 404 | `account.role_out_of_tenant` | 角色不存在或不属于当前租户 |
| 404 | `account.organization_out_of_tenant` | 组织不存在或不属于当前租户 |
| 409 | `account.username_conflict` | username 已存在 |
| 409 | `account.email_conflict` | email 已存在 |
| 409 | `account.organization_inactive` | 组织非 active |
| 409 | `account.last_tenant_admin` | 操作会移除最后一个有效租户管理员 |

### 6.11 Roles（Product Runtime v1.11 目标）

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/roles` | `role:read` + tenant scope | 角色管理列表 |
| POST | `/roles` | `role:write` + tenant scope | 创建自定义角色 |
| GET | `/roles/{id}` | `role:read` + tenant scope | 角色详情与权限 |
| PUT | `/roles/{id}` | `role:write` + tenant scope | 更新自定义角色 |
| DELETE | `/roles/{id}` | `role:write` + tenant scope | 归档自定义角色 |
| PUT | `/roles/{id}/permissions` | `role:write` + tenant scope | 完整替换权限集合 |

GET /roles 支持：

- page、page_size、keyword。
- status：active / archived。
- is_system。
- permission_code。
- name、code、created_at、updated_at 排序。

角色详情：

```json
{
  "id": "role-uuid",
  "code": "fleet_viewer",
  "name": "Fleet Viewer",
  "description": "Read-only fleet operations",
  "is_system": false,
  "status": "active",
  "permissions": [
    { "id": "permission-uuid", "code": "asset:read", "module": "asset", "description": "Read assets" }
  ],
  "account_binding_count": 2,
  "created_at": "2026-07-15T00:00:00Z",
  "updated_at": "2026-07-15T00:00:00Z"
}
```

创建：

```json
{
  "code": "fleet_viewer",
  "name": "Fleet Viewer",
  "description": "Read-only fleet operations"
}
```

- code 租户内唯一且创建后不可修改。
- 客户端不能创建 is_system 角色。
- 初始状态 active，初始权限集合为空。

更新只接受 name 和 description。DELETE 固定表示 archived，不物理删除，不允许恢复。

权限替换：

```json
{
  "permission_ids": ["permission-uuid-1", "permission-uuid-2"]
}
```

- 请求集合是保存后的完整真值，空数组表示清空全部权限。
- 系统角色和 archived 角色不可更新权限。
- 任一 permission ID 不存在时整个请求失败，原权限集合保持不变。
- 权限替换不能使有效租户管理员数量变为 0。
- 有任何 account_roles 引用的自定义角色不能归档。

#### 6.11.1 Role 错误码

| HTTP | Code | 说明 |
|---|---|---|
| 400 | `role.invalid_code` | code 格式或长度错误 |
| 400 | `role.invalid_name` | name 无效 |
| 400 | `role.invalid_permission` | 权限 ID 不存在 |
| 403 | `role.tenant_scope_required` | 当前账号无 tenant scope |
| 403 | `role.system_protected` | 尝试修改系统角色 |
| 404 | `role.not_found` | 当前租户内角色不存在 |
| 409 | `role.code_conflict` | code 已存在 |
| 409 | `role.in_use` | 角色仍有账号绑定 |
| 409 | `role.last_tenant_admin` | 权限变更会移除最后一个有效租户管理员 |
| 409 | `role.archived` | 尝试更新已归档角色 |

### 6.12 Permissions（Product Runtime v1.11 目标）

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/permissions` | `role:read` + tenant scope | 平台权限字典 |

支持 module 和 keyword 过滤，按 module/code 稳定排序：

```json
{
  "items": [
    {
      "id": "permission-uuid",
      "code": "organization:read",
      "module": "organization",
      "name": "organization:read",
      "description": "Read organizations"
    }
  ]
}
```

v1.11 权限字典只读，不提供权限定义 CRUD。

### 6.13 认证版本和登录时间（Product Runtime v1.11 目标）

- Access/Refresh token claims 包含内部 auth_version。
- Auth middleware 验证账号 active、tenant 匹配和 auth_version 匹配。
- migration 前签发、缺少 auth_version 的旧 token 在升级后失效，用户需要重新登录。
- HTTP 与 WebSocket 握手执行同一账号状态检查。
- 成功登录在签发令牌前更新 last_login_at；更新失败则登录失败，不签发部分状态令牌。
- JWT 中的 roles 只作为显示上下文，不作为最终权限来源；功能权限和 scope 继续从数据库计算。

### 6.14 兼容边界

- `/api/users` 保留并继续映射 accounts 目标表，由 `user:read/user:write` 保护。
- `/api/users` 不增加统一分页、role binding 或新的安全管理能力。
- 新 Web 只使用 `/api/accounts`。
- `/api/roles` 在 v1.11 一步切换为统一分页正式契约，仓库内旧调用同步升级，不提供裸数组双语义。

---

## 7. Assets

资产是 OpenFMS 的业务中心。车辆、船舶、宠物、人员、无人机等都应是资产类型。

### 7.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/assets` | `vehicle:read` / target `asset:read` | 资产列表，P0 runtime 先返回车辆资产 |
| POST | `/assets` | `asset:write` | 创建资产 |
| GET | `/assets/{id}` | `vehicle:read` / target `asset:read` | 资产详情，P0 runtime 先支持车辆资产 |
| PUT | `/assets/{id}` | `asset:write` | 更新资产 |
| DELETE | `/assets/{id}` | `asset:write` | 归档资产 |
| GET | `/assets/{id}/state` | `asset:read` | 当前状态 |
| GET | `/assets/{id}/bindings` | `asset_binding:read` | 设备绑定历史 |
| GET | `/assets/{id}/track` | `telemetry:read` | 轨迹 |
| GET | `/assets/{id}/telemetry` | `telemetry:read` | 遥测明细 |
| GET | `/assets/{id}/alerts` | `alert:read` | 资产告警 |

### 7.2 GET /assets

P0 runtime note:

- 当前实现优先返回 `asset_type = vehicle` 的资产。
- 查询参数先支持 `org_id`，后续再扩展 `asset_type`、`group_id`、`online_status` 和全文搜索。
- 长期权限点应收敛到 `asset:read`；P0 为兼容现有权限体系，路由可暂用 `vehicle:read`。

Query:

| 参数 | 说明 |
|---|---|
| `asset_type` | `vehicle` / `drone` / `person` 等 |
| `org_id` | 主所属组织 |
| `include_descendants` | 是否包含下级组织 |
| `group_id` | 资产分组 |
| `status` | `active` / `inactive` / `archived` |
| `lifecycle_status` | `pending` / `operating` / `maintenance` / `retired` |
| `online_status` | 来自状态快照 |
| `search` | 名称、编码、车牌等 |
| `include_state` | 是否包含当前状态 |
| `include_profile` | 是否包含类型档案 |

Response item:

```json
{
  "id": "asset-uuid",
  "tenant_id": "tenant-uuid",
  "org_id": "org-uuid",
  "asset_type": "vehicle",
  "name": "沪A12345",
  "code": "VH-SH-001",
  "status": "active",
  "lifecycle_status": "operating",
  "profile": {
    "plate_no": "沪A12345",
    "vin": "VIN001",
    "brand": "Yutong",
    "model": "Bus X",
    "fuel_type": "diesel"
  },
  "state": {
    "online_status": "online",
    "motion_status": "moving",
    "last_telemetry_at": "2026-07-05T10:30:00+08:00",
    "position": {
      "type": "Point",
      "coordinates": [121.4737, 31.2304],
      "coord_system": "wgs84"
    },
    "display_position": {
      "type": "Point",
      "coordinates": [121.4782, 31.2289],
      "coord_system": "gcj02"
    },
    "speed": 48.5,
    "heading": 180,
    "fuel_level": 62.5,
    "current_device_id": "device-uuid"
  },
  "created_at": "2026-07-05T10:30:00+08:00",
  "updated_at": "2026-07-05T10:30:00+08:00"
}
```

### 7.3 GET /assets/{id}

P0 runtime response:

```json
{
  "asset": {
    "id": "asset-uuid",
    "tenant_id": "tenant-uuid",
    "org_id": "org-uuid",
    "asset_type": "vehicle",
    "code": "VH-SH-001",
    "name": "沪A12345",
    "status": "active",
    "lifecycle_status": "operating",
    "plate_no": "沪A12345",
    "vin": "VIN001",
    "brand": "Yutong",
    "model": "Bus X",
    "color": "white",
    "current_device_id": "device-uuid",
    "created_at": "2026-07-05T10:30:00+08:00",
    "updated_at": "2026-07-05T10:30:00+08:00"
  },
  "current_state": {
    "asset_id": "asset-uuid",
    "last_telemetry_at": "2026-07-05T10:30:00+08:00",
    "position": {
      "type": "Point",
      "coordinates": [121.4737, 31.2304],
      "coord_system": "wgs84"
    },
    "display_position": null,
    "speed": 48.5,
    "heading": 180,
    "online_status": "online",
    "motion_status": "moving",
    "ignition": true,
    "fuel_level": 62.5,
    "current_device_id": "device-uuid",
    "runtime": {
      "freshness_status": "fresh",
      "freshness_reason": "recent_telemetry",
      "latest_telemetry_at": "2026-07-05T10:30:00+08:00",
      "last_received_at": "2026-07-05T10:30:02+08:00",
      "source_device_id": "device-uuid",
      "source_device_name": "MDVR",
      "data_age_seconds": 45,
      "data_delay_seconds": 2
    }
  },
  "bound_devices": [
    {
      "binding_role": "primary_tracker",
      "status": "active",
      "device": {
        "id": "device-uuid",
        "name": "MDVR",
        "model_code": "demo-mdvr",
        "protocol_hint": "jtt808",
        "status": "active",
        "lifecycle_status": "installed"
      },
      "runtime": {
        "freshness_status": "fresh",
        "freshness_reason": "bound_device_current",
        "latest_telemetry_at": "2026-07-05T10:30:00+08:00",
        "last_received_at": "2026-07-05T10:30:02+08:00",
        "source_device_id": "device-uuid",
        "source_device_name": "MDVR",
        "data_age_seconds": 45,
        "data_delay_seconds": 2
      }
    }
  ],
  "open_alerts": [
    {
      "id": "alert-uuid",
      "asset_id": "asset-uuid",
      "device_id": "device-uuid",
      "type": "overspeed",
      "severity": "warning",
      "status": "active",
      "title": "Vehicle overspeed",
      "triggered_at": "2026-07-05T10:30:00+08:00",
      "last_seen_at": "2026-07-05T10:32:00+08:00"
    }
  ]
}
```

v1.7 runtime notes:

- `current_state.runtime` describes the asset-level runtime view selected from the active bound source device.
- Each `bound_devices[].runtime` describes the bound device's own latest telemetry view. If omitted for compatibility, Web may fall back to `bound_devices[].device.runtime`.
- `open_alerts` is the real unclosed alert list for the asset, not a placeholder count. It may be an empty array when no active, acknowledged, suppressed, or cleared-but-not-closed alerts exist.

### 7.4 GET /assets/{id}/track

Query:

| 参数 | 说明 |
|---|---|
| `from` | 起始时间，RFC3339；默认最近 24 小时 |
| `to` | 结束时间，RFC3339；默认当前时间 |

Web 复盘入口可以通过 `/tracks` 路由携带告警上下文参数，但后端 `GET /assets/{id}/track` 仍只接收轨迹查询所需的 `from` 和 `to`：

| Web 路由参数 | 说明 |
|---|---|
| `asset_id` | 需要复盘的资产 |
| `alert_id` | 来源告警，用于返回告警详情 |
| `alert_time` | 告警发生时间；Web 默认取前后 10 分钟作为轨迹查询窗口 |
| `alert_type` | 来源告警类型，仅用于复盘上下文展示 |

P0 runtime response item:

```json
{
  "ts": "2026-07-05T10:30:00+08:00",
  "device_id": "013800001001",
  "position": {
    "type": "Point",
    "coordinates": [121.4737, 31.2304],
    "coord_system": "wgs84"
  },
  "display_position": {
    "type": "Point",
    "coordinates": [121.4782, 31.2289],
    "coord_system": "gcj02"
  },
  "speed": 48.5,
  "heading": 180,
  "ignition": true,
  "quality": {
    "source": "telemetry_observations",
    "late": false
  }
}
```

### 7.5 POST /assets

Request:

```json
{
  "asset_type": "vehicle",
  "org_id": "org-uuid",
  "name": "沪A12345",
  "code": "VH-SH-001",
  "status": "active",
  "lifecycle_status": "operating",
  "profile": {
    "plate_no": "沪A12345",
    "vin": "VIN001",
    "brand": "Yutong",
    "model": "Bus X",
    "fuel_type": "diesel",
    "registration_date": "2025-01-01"
  },
  "metadata": {}
}
```

Rules:

- `asset_type = vehicle` 时创建 `vehicle_profiles`。
- `code` 租户内唯一。
- `plate_no` 如提供，租户内建议唯一。

---

## 8. Vehicles View

车辆作为资产视图保留，方便前端和用户使用。它不是独立根模型。

### 8.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/vehicles` | `vehicle:read` | 等价于 `/assets?asset_type=vehicle` |
| POST | `/vehicles` | `vehicle:write` | 创建车辆资产 |
| GET | `/vehicles/{id}` | `vehicle:read` | 车辆资产详情 |
| PUT | `/vehicles/{id}` | `vehicle:write` | 更新车辆资产和 profile |
| DELETE | `/vehicles/{id}` | `vehicle:write` | 归档车辆资产 |

### 8.2 POST /vehicles

Request:

```json
{
  "org_id": "fleet-org-uuid",
  "name": "沪A12345",
  "code": "VH-SH-001",
  "plate_no": "沪A12345",
  "vin": "VIN001",
  "brand": "Yutong",
  "model": "Bus X",
  "fuel_type": "diesel"
}
```

Response 与 `assets(asset_type=vehicle)` 一致。

---

## 9. Devices

`devices` 表示具体 IoT 主设备。IMEI、终端号、手机号等不是设备主键，而是 `device_identities`。

### 9.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/devices` | `device:read` | 设备列表 |
| POST | `/devices` | `device:write` | 创建设备 |
| GET | `/devices/{id}` | `device:read` | 设备详情 |
| PUT | `/devices/{id}` | `device:write` | 更新设备 |
| DELETE | `/devices/{id}` | `device:write` | 归档设备 |
| GET | `/devices/{id}/state` | `device:read` | 设备当前状态 |
| GET | `/devices/{id}/identities` | `device_identity:read` | 身份列表 |
| POST | `/devices/{id}/identities` | `device_identity:write` | 新增身份 |
| GET | `/devices/{id}/components` | `device:read` | 组件列表 |
| POST | `/devices/{id}/components` | `device:write` | 新增组件 |
| POST | `/devices/{id}/media-channels` | `device:write` | 新增媒体通道 |
| POST | `/devices/{id}/asset-binding` | `device:write` + `asset_binding:write` | 绑定或更换资产 |
| GET | `/devices/{id}/sessions` | `device:read` | 连接会话 |

### 9.2 GET /devices

Query:

| 参数 | 说明 |
|---|---|
| `org_id` | 所属组织 |
| `vendor_id` | 厂商 |
| `model_id` | 型号 |
| `device_type` | 从型号推导 |
| `protocol` | `protocol_hint` 或身份协议 |
| `identity` | IMEI/终端号/手机号搜索 |
| `status` | `active` / `inactive` / `suspended` / `retired` |
| `lifecycle_status` | `inventory` / `installed` / `repair` / `lost` / `retired` |
| `online_status` | 来自状态快照 |
| `include_state` | 是否包含状态 |
| `include_identities` | 是否包含身份 |

Response item:

```json
{
  "id": "device-uuid",
  "tenant_id": "tenant-uuid",
  "org_id": "org-uuid",
  "vendor": {
    "id": "vendor-uuid",
    "code": "demo",
    "name": "Demo"
  },
  "model": {
    "id": "model-uuid",
    "model_code": "demo-mdvr",
    "name": "Demo MDVR",
    "device_type": "mdvr"
  },
  "name": "MDVR-SH-001",
  "serial_no": "SN001",
  "protocol_hint": "jtt808",
  "status": "active",
  "lifecycle_status": "installed",
  "identities": [
    {
      "id": "identity-uuid",
      "protocol": "jtt808",
      "identity_type": "terminal_id",
      "normalized_value": "013800001001",
      "status": "verified"
    }
  ],
  "state": {
    "online_status": "online",
    "last_seen_at": "2026-07-05T10:30:00+08:00",
    "firmware_version": "1.0.0",
    "network_type": "4g"
  },
  "created_at": "2026-07-05T10:30:00+08:00",
  "updated_at": "2026-07-05T10:30:00+08:00"
}
```

### 9.3 GET /devices/{id}

P0 runtime response:

```json
{
  "id": "device-uuid",
  "tenant_id": "tenant-uuid",
  "org_id": "org-uuid",
  "name": "MDVR-SH-001",
  "device_id": "013800001001",
  "model_code": "demo-mdvr",
  "device_type": "mdvr",
  "protocol_hint": "jtt808",
  "status": "active",
  "lifecycle_status": "installed",
  "bound_asset": {
    "id": "asset-uuid",
    "code": "A1002",
    "name": "沪A1002",
    "asset_type": "vehicle"
  },
  "latest_telemetry": {
    "ts": "2026-07-05T10:30:00+08:00",
    "device_id": "device-uuid",
    "asset_id": "asset-uuid",
    "position": {
      "type": "Point",
      "coordinates": [121.4737, 31.2304],
      "coord_system": "wgs84"
    },
    "display_position": {
      "type": "Point",
      "coordinates": [121.4782, 31.2289],
      "coord_system": "gcj02"
    },
    "speed": 48.5,
    "heading": 180,
    "ignition": true,
    "fuel_level": 62.5
  },
  "runtime": {
    "freshness_status": "fresh",
    "freshness_reason": "latest_device_telemetry",
    "latest_telemetry_at": "2026-07-05T10:30:00+08:00",
    "last_received_at": "2026-07-05T10:30:02+08:00",
    "source_device_id": "device-uuid",
    "source_device_name": "MDVR-SH-001",
    "data_age_seconds": 45,
    "data_delay_seconds": 2
  },
  "identities": [],
  "components": [],
  "media_channels": [
    {
      "id": "media-channel-uuid",
      "channel_no": "CH1",
      "name": "前向视频通道",
      "channel_type": "front_camera",
      "status": "active",
      "component_id": "component-uuid",
      "component_name": "前向摄像头"
    }
  ]
}
```

v1.8 runtime notes:

- `runtime` is the device-level freshness summary for the same source device.
- `latest_telemetry` is the latest telemetry observation used by the detail page. It may be `null` when `runtime.freshness_status = "missing"`.
- `media_channels` is always an array and is loaded on device detail only. Device list responses do not load channels, avoiding per-row queries.
- A media channel describes capture/playback semantics. It complements, rather than replaces, `device_components`.

### 9.4 POST /devices

Request:

```json
{
  "org_id": "org-uuid",
  "vendor_id": "vendor-uuid",
  "model_id": "model-uuid",
  "name": "MDVR-SH-001",
  "serial_no": "SN001",
  "protocol_hint": "jtt808",
  "status": "active",
  "lifecycle_status": "inventory",
  "primary_identity_type": "terminal_id",
  "primary_identity_value": "013800001001",
  "bound_asset_id": "asset-uuid",
  "identities": [
    {
      "protocol": "jtt808",
      "identity_type": "terminal_id",
      "raw_value": "013800001001",
      "normalized_value": "013800001001"
    }
  ],
  "metadata": {}
}
```

Rules:

- `device_type` 不在 request 中提交，由 `model_id` 推导。
- v1.21 Web 建档表单可使用 `primary_identity_type` / `primary_identity_value` 创建主身份；`identities[]` 用于高级场景一次提交多个身份。
- identity 创建时默认 `status = verified`，除非请求显式传入 `pending`。
- `protocol_hint` 应是该型号 `supported_protocols` 的成员之一。
- `status` 是设备档案状态，只允许 `active` / `inactive` / `suspended` / `retired`，不能用 `online` / `offline` 表示运行时在线状态。
- `bound_asset_id` 可选；传入时必须在当前账号 scope 内。

v1.21 兼容说明：

- `model_code` 可作为 `model_id` 的轻量替代，后端会尝试解析到 `device_models`。
- `protocol` 作为旧字段仍被接受，但新 Web 应优先提交 `protocol_hint`。

### 9.5 PUT /devices/{id}

Request:

```json
{
  "name": "MDVR-SH-001",
  "serial_no": "SN001",
  "model_code": "demo-mdvr",
  "protocol_hint": "jtt808",
  "status": "active",
  "lifecycle_status": "installed"
}
```

Rules:

- 只更新请求中出现的字段。
- `status` 和 `lifecycle_status` 必须符合设备档案枚举。
- 在线/离线状态不通过该接口更新。

### 9.6 POST /devices/{id}/identities

Request:

```json
{
  "protocol": "jtt808",
  "identity_type": "terminal_id",
  "raw_value": "013800001001",
  "status": "verified"
}
```

Response:

```json
{
  "id": "identity-uuid",
  "protocol": "jtt808",
  "identity_type": "terminal_id",
  "raw_value": "013800001001",
  "normalized_value": "013800001001",
  "status": "verified"
}
```

Rules:

- `protocol` 为空时使用设备 `protocol_hint`。
- 同租户内 `(protocol, identity_type, normalized_value)` 必须唯一。
- 该接口用于设备详情维护和 Unknown Device Claim 后补全。

### 9.7 POST /devices/{id}/components

Request:

```json
{
  "component_type": "sensor_channel",
  "channel_no": "IO1",
  "name": "Door Sensor",
  "semantic_type": "door_sensor",
  "bus_type": "io",
  "direction": "input",
  "unit": "",
  "status": "active"
}
```

Response:

```json
{
  "id": "component-uuid",
  "component_type": "sensor_channel",
  "channel_no": "IO1",
  "name": "Door Sensor",
  "semantic_type": "door_sensor",
  "bus_type": "io",
  "direction": "input",
  "unit": "",
  "status": "active"
}
```

Rules:

- 该接口是 v1.25 的设备详情内组件建档入口，适合 MDVR/Dashcam 外接摄像头、IO、串口、传感器和算法模块。
- `component_type`、`channel_no`、`semantic_type` 必填。
- `channel_no` 是设备侧通道号或接口号，例如 `CH1`、`IO1`、`RS232-1`。
- `semantic_type` 表示业务含义，例如 `front_camera`、`door_sensor`、`fuel_level`、`dms_algorithm`。
- 创建前必须能在当前账号 scope 内查看该设备。

### 9.8 POST /devices/{id}/media-channels

Request:

```json
{
  "component_id": "component-uuid",
  "channel_no": "CH1",
  "name": "Front Camera",
  "channel_type": "front_camera",
  "status": "active"
}
```

Response:

```json
{
  "id": "media-channel-uuid",
  "component_id": "component-uuid",
  "component_name": "Front Camera Component",
  "channel_no": "CH1",
  "name": "Front Camera",
  "channel_type": "front_camera",
  "status": "active"
}
```

Rules:

- 该接口是 v1.25 的设备详情内媒体通道建档入口。
- `channel_no`、`channel_type` 必填。
- `component_id` 可选；传入时必须是当前设备下的组件。
- 媒体通道用于直播、截图、事件视频和告警关联媒体的通道语义，不替代 `device_components`。

### 9.9 POST /devices/{id}/asset-binding

Request:

```json
{
  "asset_id": "asset-uuid",
  "notes": "updated from device profile"
}
```

Rules:

- `asset_id` 必须在当前账号 scope 内。
- 如果设备已有 active 绑定且目标资产不同，后端先结束旧绑定，再创建新绑定。
- 如果设备已经绑定同一资产，接口返回当前设备详情，不重复创建绑定。
- 该接口是 v1.21 的最小换绑入口；完整安装/拆机/历史审计流程后续再扩展。

---

## 10. Device Identities

设备身份用于协议接入匹配、未知设备认领和审计。

### 10.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/device-identities` | `device_identity:read` | 身份列表 |
| POST | `/device-identities` | `device_identity:write` | 创建身份 |
| GET | `/device-identities/{id}` | `device_identity:read` | 详情 |
| PUT | `/device-identities/{id}` | `device_identity:write` | 更新 |
| POST | `/device-identities/{id}/verify` | `device_identity:write` | 标记 verified |
| POST | `/device-identities/{id}/release` | `device_identity:write` | 释放身份 |
| POST | `/device-identities/{id}/block` | `device_identity:write` | 阻断身份 |

### 10.2 POST /device-identities

Request:

```json
{
  "device_id": "device-uuid",
  "protocol": "jtt808",
  "identity_type": "terminal_id",
  "raw_value": " 013800001001 ",
  "normalized_value": "013800001001",
  "status": "verified",
  "metadata": {}
}
```

Rules:

- 匹配键为 `protocol + identity_type + normalized_value`。
- `raw_value` 保留原始上报或录入值。
- `normalized_value` 可由后端自动计算；若前端提交，后端仍需校验。

---

## 11. Device Components

MDVR、网关、采集器等复合设备的摄像头、IO、串口传感器和算法模块使用 components。

### 11.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/device-components` | `device:read` | 全局组件查询，后续扩展 |
| POST | `/device-components` | `device:write` | 全局创建组件，后续扩展 |
| GET | `/device-components/{id}` | `device:read` | 详情，后续扩展 |
| PUT | `/device-components/{id}` | `device:write` | 更新，后续扩展 |
| DELETE | `/device-components/{id}` | `device:write` | 删除或停用，后续扩展 |

v1.25 当前实现优先使用设备详情内入口：`GET /devices/{id}/components` 与 `POST /devices/{id}/components`。

### 11.2 POST /device-components

Request:

```json
{
  "device_id": "mdvr-device-uuid",
  "component_type": "sensor_channel",
  "channel_no": "RS232-1",
  "name": "Fuel Sensor",
  "semantic_type": "fuel_level",
  "bus_type": "rs232",
  "direction": "input",
  "unit": "percent",
  "calibration": {
    "offset": 0,
    "scale": 1
  },
  "status": "active",
  "metadata": {}
}
```

MDVR 示例组件：

```text
CH1 front_camera
CH2 cabin_camera
DI1 door_open
RS232-1 fuel_level
ADAS algorithm
DMS algorithm
```

---

## 12. Asset Device Bindings

资产与设备的历史绑定关系。

### 12.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/asset-device-bindings` | `asset_binding:read` | 绑定列表 |
| POST | `/asset-device-bindings` | `asset_binding:write` | 创建绑定 |
| GET | `/asset-device-bindings/{id}` | `asset_binding:read` | 详情 |
| PATCH | `/asset-device-bindings/{id}/end` | `asset_binding:write` | 结束绑定 |
| PATCH | `/asset-device-bindings/{id}/cancel` | `asset_binding:write` | 取消绑定 |

### 12.2 POST /asset-device-bindings

Request:

```json
{
  "asset_id": "asset-uuid",
  "device_id": "device-uuid",
  "binding_role": "primary_tracker",
  "effective_from": "2026-07-05T10:30:00+08:00",
  "installed_at": "2026-07-05T10:30:00+08:00",
  "notes": "Installed during demo setup"
}
```

Rules:

- 同一资产同一时间只能有一个 active `primary_tracker`。
- P0 默认同一设备同一时间只能绑定一个主资产。
- 结束绑定应设置 `effective_to`、`removed_at`、`status = ended`。

---

## 13. Asset Groups

资产分组用于临时运营分组、项目分组和权限集合。组织型车队优先使用 `organizations(type=fleet)`。

### 13.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/asset-groups` | `asset:read` | 分组列表 |
| POST | `/asset-groups` | `asset:write` | 创建分组 |
| GET | `/asset-groups/{id}` | `asset:read` | 分组详情 |
| PUT | `/asset-groups/{id}` | `asset:write` | 更新分组 |
| DELETE | `/asset-groups/{id}` | `asset:write` | 删除或停用 |
| GET | `/asset-groups/{id}/members` | `asset:read` | 成员列表 |
| PUT | `/asset-groups/{id}/members` | `asset:write` | 替换成员 |

---

## 14. SIMs

SIM 服务设备通信终端，主关系绑定到 `devices`，不是直接绑定资产。

### 14.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/sims` | `device:read` | SIM 列表 |
| POST | `/sims` | `device:write` | 创建 SIM |
| GET | `/sims/{id}` | `device:read` | SIM 详情 |
| PUT | `/sims/{id}` | `device:write` | 更新 SIM |
| POST | `/device-sim-bindings` | `device:write` | 绑定 SIM 到设备 |
| PATCH | `/device-sim-bindings/{id}/end` | `device:write` | 结束 SIM 绑定 |

---

## 15. Telemetry

### 15.1 Query Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/telemetry-observations` | `telemetry:read` | 通用遥测查询 |
| GET | `/assets/{id}/track` | `telemetry:read` | 资产轨迹 |
| GET | `/devices/{id}/track` | `telemetry:read` | 设备轨迹 |
| GET | `/assets/{id}/telemetry/latest` | `telemetry:read` | 最新遥测 |
| GET | `/devices/{id}/telemetry/latest` | `telemetry:read` | 最新设备遥测 |

### 15.2 GET /telemetry-observations

Query:

| 参数 | 说明 |
|---|---|
| `asset_id` | 资产 |
| `device_id` | 设备 |
| `org_id` | 组织快照 |
| `asset_type` | 资产类型快照 |
| `device_type` | 设备类型快照 |
| `protocol` | 协议 |
| `start` | 开始时间 |
| `end` | 结束时间 |
| `bbox` | `minLng,minLat,maxLng,maxLat` |
| `fields` | 返回字段选择 |
| `limit` | 最大返回数量，默认 1000 |
| `order` | `asc` / `desc` |

Response item:

```json
{
  "observation_id": "observation-uuid",
  "tenant_id": "tenant-uuid",
  "org_id": "org-uuid",
  "asset_id": "asset-uuid",
  "device_id": "device-uuid",
  "identity_id": "identity-uuid",
  "asset_type": "vehicle",
  "device_type": "mdvr",
  "protocol": "jtt808",
  "observed_device_id": "013800001001",
  "ts": "2026-07-05T10:30:00+08:00",
  "received_at": "2026-07-05T10:30:02+08:00",
  "position": {
    "type": "Point",
    "coordinates": [121.4737, 31.2304],
    "coord_system": "wgs84"
  },
  "display_position": {
    "type": "Point",
    "coordinates": [121.4782, 31.2289],
    "coord_system": "gcj02"
  },
  "speed": 48.5,
  "heading": 180,
  "altitude": 12.4,
  "ignition": true,
  "odometer": 120034.5,
  "fuel_level": 62.5,
  "sensor_payload": {
    "io": {
      "di1": {
        "component_id": "component-uuid",
        "semantic": "door_open",
        "value": false
      }
    }
  },
  "quality": {
    "fix_type": "gps",
    "valid": true
  }
}
```

### 15.3 Track Response

`GET /assets/{id}/track` 面向地图轨迹绘制，可返回轻量点：

```json
{
  "asset_id": "asset-uuid",
  "start": "2026-07-05T00:00:00+08:00",
  "end": "2026-07-05T23:59:59+08:00",
  "points": [
    {
      "ts": "2026-07-05T10:30:00+08:00",
      "position": {
        "type": "Point",
        "coordinates": [121.4737, 31.2304],
        "coord_system": "wgs84"
      },
      "display_position": {
        "type": "Point",
        "coordinates": [121.4782, 31.2289],
        "coord_system": "gcj02"
      },
      "speed": 48.5,
      "heading": 180,
      "ignition": true
    }
  ]
}
```

Product Runtime v1.3 playback rules:

- Track playback consumes the same ordered `points` array; no separate playback endpoint is required for v1.3.
- Points must be sorted by `ts ASC` before the Web starts playback.
- Web should use `display_position` only when its coordinate system matches `/map-settings.display_coord_system`; otherwise it falls back to `position`.
- `speed`, `heading`, `ignition`, `device_id`, and `quality` are optional but should be preserved when available for the current point summary.
- v1.3 does not require stop detection, trip segmentation, event markers, media linkage, or export fields.

---

## 16. Events

事件是事实流，不一定需要人工处理。

### 16.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/events` | `event:read` | 事件列表 |
| GET | `/events/{id}` | `event:read` | 事件详情 |

Query:

| 参数 | 说明 |
|---|---|
| `asset_id` | 资产 |
| `device_id` | 设备 |
| `driver_id` | 司机 |
| `event_type` | 事件类型 |
| `severity` | 等级 |
| `source` | `telemetry` / `device` / `rule` / `user` / `system` |
| `start` / `end` | 时间范围 |

Response item:

```json
{
  "id": "event-uuid",
  "asset_id": "asset-uuid",
  "device_id": "device-uuid",
  "event_type": "geofence_enter",
  "severity": "info",
  "source": "rule",
  "ts": "2026-07-05T10:30:00+08:00",
  "position": {
    "type": "Point",
    "coordinates": [121.4737, 31.2304],
    "coord_system": "wgs84"
  },
  "payload": {}
}
```

---

## 17. Alerts

告警是需要处理的事件或规则实例。

### 17.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/alerts` | `alert:read` | 告警 Resource Workspace 列表 |
| GET | `/alerts/{id}` | `alert:read` | 告警详情，含资产、设备、规则、事件和媒体证据 |
| GET | `/alerts/{id}/events` | `alert:read` | 告警生命周期时间线 |
| PATCH | `/alerts/{id}/acknowledge` | `alert:write` | 确认，并返回刷新后的告警详情 |
| PATCH | `/alerts/{id}/ack` | `alert:write` | 旧 API 兼容确认入口 |
| PATCH | `/alerts/{id}/clear` | `alert:write` | 清除 |
| PATCH | `/alerts/{id}/close` | `alert:write` | 关闭，并返回刷新后的告警详情 |
| POST | `/alerts/{id}/comments` | `alert:write` | 添加备注，并返回创建的时间线事件 |

### 17.2 GET /alerts

Query:

| 参数 | 说明 |
|---|---|
| `status` | `active` / `acknowledged` / `cleared` / `suppressed` / `closed` |
| `severity` | `info` / `warning` / `critical` |
| `type` | 告警类型 |
| `asset_id` | 资产 |
| `device_id` | 设备 |
| `organization_id` | 当前全局组织范围内的子组织筛选 |
| `start` / `end` | 触发时间 |
| `keyword` | 标题、描述、资产、设备等关键词 |
| `page` / `page_size` | 标准分页参数 |
| `sort` | `last_seen_at:desc` 等安全排序白名单 |

Response:

```json
{
  "items": [
    {
      "id": "alert-uuid",
      "asset_id": "asset-uuid",
      "asset_name": "沪A1002",
      "asset_code": "A1002",
      "device_id": "device-uuid",
      "device_name": "MDVR-1002",
      "rule_id": "rule-uuid",
      "rule_name": "Default Overspeed Rule",
      "event_id": "event-uuid",
      "type": "overspeed",
      "severity": "warning",
      "status": "active",
      "fingerprint": "overspeed:asset-uuid",
      "title": "Vehicle overspeed",
      "description": "Speed exceeded 80 km/h",
      "triggered_at": "2026-07-05T10:30:00+08:00",
      "last_seen_at": "2026-07-05T10:32:00+08:00",
      "metadata": {
        "source": "telemetry",
        "protocol": "jtt808",
        "observed_device_id": "13800001002",
        "speed": 86.5,
        "position": { "lat": 31.2149, "lng": 121.4488 }
      }
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

### 17.3 GET /alerts/{id}

Response:

```json
{
  "alert": {
    "id": "alert-uuid",
    "type": "overspeed",
    "severity": "warning",
    "status": "active",
    "title": "Vehicle overspeed",
    "description": "Speed exceeded 80 km/h",
    "metadata": {
      "source": "telemetry",
      "protocol": "jtt808",
      "observed_device_id": "13800001002",
      "speed": 86.5,
      "position": { "lat": 31.2149, "lng": 121.4488 },
      "raw_alarm": { "type": "overspeed", "severity": "warning" }
    }
  },
  "asset": { "id": "asset-uuid", "name": "沪A1002", "asset_type": "vehicle" },
  "device": { "id": "device-uuid", "name": "MDVR-1002", "device_type": "mdvr" },
  "rule": { "id": "rule-uuid", "name": "Default Overspeed Rule", "type": "overspeed" },
  "event": { "id": "event-uuid", "event_type": "overspeed", "ts": "2026-07-05T10:30:00+08:00" },
  "asset_runtime": {
    "freshness_status": "fresh",
    "freshness_reason": "recent_telemetry",
    "latest_telemetry_at": "2026-07-05T10:30:00+08:00",
    "last_received_at": "2026-07-05T10:30:02+08:00",
    "source_device_id": "device-uuid",
    "source_device_name": "MDVR-1002",
    "data_age_seconds": 45,
    "data_delay_seconds": 2
  },
  "device_runtime": {
    "freshness_status": "fresh",
    "freshness_reason": "latest_device_telemetry",
    "latest_telemetry_at": "2026-07-05T10:30:00+08:00",
    "last_received_at": "2026-07-05T10:30:02+08:00",
    "source_device_id": "device-uuid",
    "source_device_name": "MDVR-1002",
    "data_age_seconds": 45,
    "data_delay_seconds": 2
  },
  "media_hints": [
    { "media_type": "event_video", "channel_no": "1", "status": "placeholder" }
  ],
  "media_evidence": [
    {
      "id": "media-uuid",
      "media_type": "clip",
      "asset_id": "asset-uuid",
      "device_id": "device-uuid",
      "event_id": "event-uuid",
      "alert_id": "alert-uuid",
      "channel": {
        "id": "media-channel-uuid",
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
        "url": "/api/media/media-uuid/preview"
      },
      "metadata": {
        "codec": "h264",
        "resolution": "1080p"
      }
    }
  ]
}
```

v1.7 runtime notes:

- `asset_runtime` is the asset freshness view at the time the alert detail is loaded.
- `device_runtime` is the triggering or associated device freshness view.
- Either field may be `null` when the alert is not associated with that resource, but single-device asset runtime alerts should include both where data exists.

v1.8 media evidence notes:

- `media_evidence` is always an array. Missing optional relations, channel data, timestamps, or metadata do not invalidate an evidence item.
- `preview.status` is `available`, `unavailable`, or `unsupported`; `preview.kind` is `image`, `video`, `audio`, or `none`.
- The Web should prefer `media_evidence`. `media_hints` remains temporarily for compatibility and may be removed in a later version.
- Only safe display metadata is returned. `storage_uri`, internal preview references, credentials, and arbitrary metadata are never serialized.

v1.69 protocol alarm context notes:

- Device/protocol-originated alerts should populate `alert.metadata` with source context for operations and real-device debugging.
- Recommended keys are `source`, `protocol`, `observed_device_id`, `speed`, `position`, and `raw_alarm`.
- `metadata.position` is a lightweight display context for the alert. Spatial queries and asset current position still rely on telemetry/runtime tables, not this JSON field.
- Web may show selected metadata fields as “来源上下文”; it should not depend on full raw protocol payload shape.

### 17.4 GET /alerts/{id}/events

Returns alert lifecycle events in chronological order. Events include system transitions and operator actions such as `triggered`, `acknowledged`, `commented`, and `closed`.

```json
[
  {
    "id": "event-uuid",
    "alert_id": "alert-uuid",
    "event_type": "commented",
    "actor_account_id": "account-uuid",
    "actor_display_name": "Operator",
    "occurred_at": "2026-07-05T10:35:00+08:00",
    "payload": { "comment": "Driver contacted" }
  }
]
```

### 17.5 PATCH /alerts/{id}/acknowledge

Request:

```json
{
  "comment": "Operator has contacted the driver"
}
```

Rules:

- 设置 `status = acknowledged`。
- 写入 `alert_events(event_type = acknowledged)`。
- 保留 `acknowledged_by` 和 `acknowledged_at`。
- `/alerts/{id}/ack` 保持兼容旧客户端，但新 Web 应使用 `/acknowledge`。

### 17.6 POST /alerts/{id}/comments

Request:

```json
{
  "comment": "Checked event video placeholder"
}
```

Rules:

- 空备注返回 `400`。
- 写入 `alert_events(event_type = commented)`。
- 返回创建的时间线事件。

### 17.7 PATCH /alerts/{id}/close

Request:

```json
{
  "comment": "Handled by operations team"
}
```

Rules:

- 设置 `status = closed`。
- 写入一次 `alert_events(event_type = closed)`。
- 重复关闭应幂等，不重复写入 `closed` 事件。
- 返回刷新后的告警详情。
- v1.6 复用 `cleared_by` 与 `cleared_at` 表达关闭人和关闭时间，后续如进入工单化流程再拆分字段。

---

## 18. Alert Rules

Product Runtime v1.2 treats this area as an **Alert Policy Builder** while preserving the existing `/alert-rules` resource. The builder maps typed form fields into `condition`, `dedup_window_seconds`, and `metadata.notifications`.

### 18.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/alert-rules` | `alert_rule:read` | 规则列表 |
| POST | `/alert-rules` | `alert_rule:write` | 创建规则 |
| GET | `/alert-rules/{id}` | `alert_rule:read` | 详情 |
| PUT | `/alert-rules/{id}` | `alert_rule:write` | 更新 |
| DELETE | `/alert-rules/{id}` | `alert_rule:write` | 删除 |
| POST | `/alert-rules/{id}/enable` | `alert_rule:write` | 启用 |
| POST | `/alert-rules/{id}/disable` | `alert_rule:write` | 停用 |

### 18.2 POST /alert-rules

Request:

```json
{
  "code": "overspeed-default",
  "name": "Default Overspeed",
  "type": "overspeed",
  "severity": "warning",
  "enabled": true,
  "condition": {
    "metric": "speed",
    "operator": ">",
    "threshold": 80,
    "duration_seconds": 30
  },
  "schedule": {},
  "dedup_window_seconds": 300,
  "metadata": {
    "notifications": {
      "web_sound": true,
      "email": true,
      "sms": false
    }
  },
  "scopes": [
    {
      "scope_type": "organization",
      "scope_id": "fleet-org-uuid",
      "include_descendants": true
    }
  ]
}
```

v1.2 common condition examples:

Overspeed:

```json
{
  "metric": "speed",
  "operator": ">",
  "threshold": 80,
  "duration_seconds": 30
}
```

Offline:

```json
{
  "metric": "last_seen_gap",
  "operator": ">",
  "threshold_seconds": 600
}
```

Geofence transition:

```json
{
  "geofence_id": "geofence-uuid",
  "transition": "enter"
}
```

v1.2 notification metadata:

```json
{
  "notifications": {
    "web_sound": true,
    "email": true,
    "sms": false
  }
}
```

Rules:

- `condition` remains JSONB so the rule engine can evolve without DDL churn.
- `dedup_window_seconds` stores basic duplicate suppression.
- `metadata.notifications` is the v1.2 storage location for Web sound, email, and SMS flags.
- Future notification center work may migrate notification flags to dedicated notification policy/channel tables.
- v1.2 keeps alert rules tenant-level unless a later design explicitly defines organization-level inheritance.

---

## 19. Geofences

当前 runtime 中，Geofences 仍按租户级空间配置资源处理：创建、编辑、删除和详情读取要求 tenant scope。`org_id` 和 `geofence_scopes` 是后续围栏归属和作用范围建模基础，但 Product Runtime v1.19 暂不把 `organization_id` 作为 `/geofences` 列表筛选契约。

注意：

- organization scope 账号当前不能管理围栏。
- `GET /geofences` 在 organization scope 下返回空列表。
- 围栏归属组织 `org_id` 不等同于围栏作用范围 `geofence_scopes`。
- 后续若将围栏升级为组织级资源，需要单独定义归属、作用范围、权限和地图绘制入口。

### 19.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/geofences` | `geofence:read` | 围栏列表 |
| POST | `/geofences` | `geofence:write` | 创建围栏 |
| GET | `/geofences/{id}` | `geofence:read` | 详情 |
| PUT | `/geofences/{id}` | `geofence:write` | 更新 |
| DELETE | `/geofences/{id}` | `geofence:write` | 删除或停用 |
| GET | `/geofences/{id}/scopes` | `geofence:read` | 作用范围 |
| PUT | `/geofences/{id}/scopes` | `geofence:write` | 替换作用范围 |

### 19.2 POST /geofences

Request:

```json
{
  "org_id": "org-uuid",
  "name": "Warehouse Zone",
  "type": "polygon",
  "geometry": {
    "type": "Polygon",
    "coordinates": [
      [
        [121.47, 31.23],
        [121.48, 31.23],
        [121.48, 31.24],
        [121.47, 31.24],
        [121.47, 31.23]
      ]
    ],
    "coord_system": "wgs84"
  },
  "status": "active",
  "scopes": [
    {
      "scope_type": "organization",
      "scope_id": "fleet-org-uuid",
      "include_descendants": true
    }
  ],
  "metadata": {}
}
```

---

## 20. Unknown Devices

未知设备治理接口用于处理未登记、身份错误、攻击流量或测试设备。

### 20.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/unknown-devices` | `unknown_device:read` | 未知设备列表 |
| GET | `/unknown-devices/{id}` | `unknown_device:read` | 详情 |
| GET | `/unknown-devices/{id}/observations` | `unknown_device:read` | 样本 |
| POST | `/unknown-devices/{id}/claim` | `unknown_device:write` | 认领为设备身份 |
| POST | `/unknown-devices/{id}/claim-new-device` | `unknown_device:write` | v1.2 引导式认领并创建设备 |
| POST | `/unknown-devices/{id}/claim-existing-device` | `unknown_device:write` | v1.2 引导式认领到已有设备 |
| POST | `/unknown-devices/{id}/bind-asset` | `unknown_device:write` / `asset_binding:write` | v1.2 可选绑定资产 |
| POST | `/unknown-devices/{id}/ignore` | `unknown_device:write` | 忽略 |
| POST | `/unknown-devices/{id}/block` | `unknown_device:write` | 阻断 |

### 20.2 GET /unknown-devices

Response item:

```json
{
  "id": "unknown-device-uuid",
  "tenant_hint": "tenant-uuid",
  "protocol": "jtt808",
  "identity_type": "terminal_id",
  "raw_value": "013800009999",
  "normalized_value": "013800009999",
  "first_seen_at": "2026-07-05T10:30:00+08:00",
  "last_seen_at": "2026-07-05T10:35:00+08:00",
  "seen_count": 12,
  "status": "new"
}
```

### 20.3 POST /unknown-devices/{id}/claim

Compatibility request:

Request:

```json
{
  "device_id": "device-uuid",
  "identity_type": "terminal_id",
  "status": "verified"
}
```

Rules:

- 创建或更新 `device_identities`。
- 将 unknown device 标记为 `claimed`。
- 后续同一身份上报进入正式设备解析流程。

### 20.4 Product Runtime v1.2 Guided Claim

`POST /unknown-devices/{id}/claim-new-device`

Request:

```json
{
  "device": {
    "name": "MDVR 013800009999",
    "model_id": "device-model-uuid",
    "model_code": "demo-mdvr",
    "serial_no": "SN-MDVR-001",
    "protocol_hint": "jtt808",
    "status": "active",
    "lifecycle_status": "installed",
    "metadata": {
      "source": "unknown_device_claim"
    }
  },
  "identity": {
    "status": "verified"
  },
  "asset_binding": {
    "asset_id": "asset-uuid",
    "status": "active"
  }
}
```

`asset_binding` is optional. If omitted, the created device remains staged and unbound.

v1.21 notes:

- Claim New Device reuses the device profile fields from `POST /devices`.
- `model_code` can be used when Web does not have a model UUID.
- `protocol_hint` defaults to the unknown device protocol when omitted.
- Created devices use `status = active` and `lifecycle_status = installed` by default.
- Claim success response includes `claimed_device_id`; Web should provide a path to `/devices/{claimed_device_id}`.

`POST /unknown-devices/{id}/claim-existing-device`

Request:

```json
{
  "device_id": "device-uuid",
  "identity": {
    "status": "verified"
  }
}
```

Rules:

- Only tenant-scope accounts can manage unknown devices.
- Backend derives protocol, identity type, raw value, and normalized value from the unknown row.
- Backend validates the unknown row belongs to the current tenant.
- Claiming records `claimed_device_id`, `claimed_identity_id`, `claimed_by`, and `claimed_at`.
- Future telemetry for the claimed identity should resolve through formal device identity matching.

---

## 21. Media

Product Runtime v1.8 provides a small, read-only media evidence boundary. It does not provide a standalone media center, upload, delete, transcoding, recording search, or live-stream runtime.

### 21.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/media/{id}` | contextual read permission | 受 scope 保护的媒体元数据 |
| GET | `/media/{id}/preview` | contextual read permission | 受控的媒体预览内容 |

`contextual read permission` means that media is reached through a visible authoritative parent. In v1.8, alert evidence uses `alert:read`, while device channel context uses `device:read`; a standalone `media:read` permission is deferred.

### 21.2 GET /media/{id}

Response uses the same normalized evidence object returned in `alerts/{id}.media_evidence`:


```json
{
  "id": "media-uuid",
  "media_type": "clip",
  "asset_id": "asset-uuid",
  "device_id": "device-uuid",
  "event_id": "event-uuid",
  "alert_id": "alert-uuid",
  "channel": {
    "id": "media-channel-uuid",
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
    "url": "/api/media/media-uuid/preview"
  },
  "metadata": { "codec": "h264", "resolution": "1080p" }
}
```

Scope and disclosure rules:

- Every lookup is constrained by `tenant_id` and effective account scope.
- Organization-scoped access is inherited through the linked alert, asset, or device.
- No valid business scope means no media visibility.
- Cross-tenant, out-of-scope, and nonexistent UUIDs use the same `404` non-disclosure behavior.

### 21.3 GET /media/{id}/preview

The endpoint returns supported preview bytes after the same scoped metadata lookup.

Response behavior:

- `200`: supported preview with an explicit `Content-Type`, `Content-Disposition: inline`, private cache headers, and `X-Content-Type-Options: nosniff`.
- `404 media.preview_unavailable`: media exists but no trusted preview is available.
- `415 media.preview_unsupported`: the preview kind is not supported by the current runtime.
- The browser must use an authenticated request; it must not use `storage_uri` as an image or video URL.
- v1.8 resolves only explicitly trusted repository-owned demo preview references. It never fetches arbitrary `http(s)://`, `file://`, or `s3://` locations.

### 21.4 Deferred target interfaces

The following blueprint interfaces are not runtime APIs in v1.8:

```text
GET /media?asset_id=&device_id=&event_id=&alert_id=&from=&to=
POST /media/uploads
POST /media-streams
GET /media-streams/{id}
DELETE /media-streams/{id}
```

---

## 22. Commands

资产控制指令。P0 运行时从资产发起命令，设备是执行载体。

### 22.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/commands` | `command:read` | 命令列表 |
| GET | `/commands/{id}` | `command:read` | 详情 |
| GET | `/assets/{id}/commands/available` | `vehicle:read` | 查询资产当前可用命令 |
| POST | `/assets/{id}/commands` | `vehicle:write` | 从资产发起命令 |
| POST | `/commands/{id}/cancel` | `command:write` | 取消 |
| POST | `/commands/{id}/retry` | `command:write` | 重试失败或超时命令 |

### 22.2 POST /assets/{id}/commands

Request:

```json
{
  "device_id": "device-uuid",
  "command_type": "set_position_report_interval",
  "params": {
    "interval_seconds": 30
  },
  "client_request_id": "optional-client-request-id"
}
```

Rules:

- 后端校验资产、设备绑定、设备在线状态、协议身份和命令能力。
- P0 支持 `request_location_once`、`set_position_report_interval`、`start_live_video` 和 `stop_live_video`。
- `start_live_video` 会创建 `media_streams` 直播会话占位；当前只表示会话状态，不表示真实播放器能力已完成。
- `stop_live_video` 会关联当前 active 的 `media_streams` 会话，并将其从 `stopping` 推进到 `stopped`。
- 命令状态使用 `queued / dispatching / retrying / sent / acknowledged / succeeded / failed / timeout / cancelled`。
- 每次发送写入 `asset_command_attempts`，Gateway 或终端响应写入 `asset_command_responses`。
- `succeeded` 在当前 MVP 中表示 Gateway 已成功写入下行协议报文，不等价于终端业务动作已完全生效。

---

## 22.5 Ingestion Diagnostics

设备接入诊断中心。用于真实设备、模拟器、Gateway、后台处理链路联调时，聚合查看正式设备与未知设备的最近接入状态。

### 22.5.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/ingestion-diagnostics` | `device:read` | 设备接入诊断列表 |

### 22.5.2 GET /ingestion-diagnostics

Query:

| 参数 | 说明 |
|---|---|
| `keyword` | 搜索设备名、序列号、协议身份、Unknown identity |
| `protocol` | 协议筛选，例如 `jtt808`、`jtt1078`、`teltonika_fmb` |
| `status` | 诊断状态筛选 |
| `organization_id` | 当前全局组织范围内的子组织筛选，仅作用于正式设备绑定资产子树 |
| `page` / `page_size` | 标准分页 |
| `sort` | `last_seen_at:desc`、`last_seen_at:asc`、`protocol:asc`、`status:asc` |

Response:

```json
{
  "items": [
    {
      "kind": "device",
      "device_id": "device-uuid",
      "device_name": "沪A1002 主定位器",
      "model_code": "demo-mdvr",
      "device_type": "mdvr",
      "capability_summary": ["position", "video_live", "media_channels", "remote_command", "sensor_io"],
      "asset_id": "asset-uuid",
      "asset_name": "沪A1002",
      "asset_code": "A1002",
      "protocol": "jtt808",
      "protocol_identity": "013800001002",
      "identity_type": "phone",
      "connection_status": "online",
      "diagnostic_status": "connected",
      "diagnostic_statuses": ["connected"],
      "last_seen_at": "2026-07-21T08:00:00Z",
      "last_connected_at": "2026-07-21T07:55:00Z",
      "last_disconnected_at": null,
      "last_protocol_message_at": "2026-07-21T07:59:57Z",
      "last_gateway_publish_at": "2026-07-21T07:59:58Z",
      "last_telemetry_written_at": "2026-07-21T07:59:59Z",
      "last_remote_addr": "10.0.0.8:51002",
      "last_error_at": null,
      "last_error_stage": "",
      "last_error_summary": "",
      "last_telemetry_at": "2026-07-21T07:59:58Z",
      "last_received_at": "2026-07-21T08:00:00Z",
      "last_command_type": "request_location_once",
      "last_command_status": "succeeded",
      "last_alert_type": "overspeed",
      "last_alert_status": "active",
      "open_alert_count": 1,
      "media_channel_count": 4,
      "live_stream_status": "active"
    },
    {
      "kind": "unknown_device",
      "unknown_device_id": "unknown-device-uuid",
      "model_code": "",
      "device_type": "",
      "capability_summary": [],
      "protocol": "jtt808",
      "protocol_identity": "013899990001",
      "identity_type": "phone",
      "connection_status": "unknown",
      "diagnostic_status": "unknown",
      "diagnostic_statuses": ["unknown"],
      "first_seen_at": "2026-07-21T07:00:00Z",
      "last_seen_at": "2026-07-21T07:30:00Z",
      "seen_count": 3,
      "sample_payload": {
        "msg_id": "0x0200"
      }
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 2,
    "total_pages": 1
  }
}
```

Rules:

- P0 权限复用 `device:read`；后续可细分为 `diagnostics:read`。
- 正式设备遵守当前账号的业务 scope；组织筛选按组织子树解释。
- Unknown Devices 只在租户级 scope 可见；指定 `organization_id` 时不返回 unknown device 行。
- `model_code`、`device_type`、`capability_summary` 仅对正式设备表达型号上下文。
- Unknown Device 在认领并建档前不能被视为具备型号能力；其 `capability_summary` 必须为空。
- `last_connected_at`、`last_disconnected_at` 和 `last_protocol_message_at` 来自 Gateway 接入诊断事件。
- `last_gateway_publish_at` 仅表示 Gateway 已将标准化 telemetry 发布到 Redis；`last_telemetry_written_at` 才表示 Backend 已完成数据库写入。
- `last_error_stage` / `last_error_summary` 只返回受限长度的阶段错误摘要，不返回完整原始报文、认证令牌或协议密钥。
- 尚未解析出身份候选的握手失败无法关联正式设备或 Unknown Device，使用 Gateway 结构化日志中的 `connection_id` 和 `remote_addr` 排查。
- `capability_summary` 表示型号模板能力摘要，不等价于设备实例当前一定可用。实例可用性还要结合协议身份、资产绑定、遥测新鲜度、媒体通道和命令运行时。
- 诊断状态优先级为 `command_failed > unknown > alerting > stale > no_telemetry > connected > identified`。
- `stale` 的 P0 阈值为 15 分钟。
- 诊断中心是只读聚合入口，不承担设备编辑、Unknown Claim、告警处置或命令重试。
- v1.71 起，前端可根据 `diagnostic_status` 生成下一步动作入口：
  - `unknown`：跳转 `/unknown-devices?keyword=<identity>&claim_id=<unknown_device_id>&return_to=/ingestion-diagnostics&return_keyword=<identity>`。
  - `no_telemetry`：跳转设备详情检查身份、型号、绑定和 telemetry。
  - `stale`：跳转资产详情或命令中心发起复查动作。
  - `command_failed`：跳转命令中心查看最近失败原因。
  - `alerting`：跳转告警列表处理未关闭告警。
- v1.71 起，Unknown Claim 成功后可通过 `return_to` 和 `return_keyword` 返回接入诊断中心复查；该约定为前端导航契约，不新增后端字段。

---

## 23. Dictionaries And Settings

### 23.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/dictionaries` | `dictionary:read` | 字典列表 |
| GET | `/dictionaries/{code}/items` | `dictionary:read` | 字典项 |
| PUT | `/dictionaries/{code}/items` | `dictionary:write` | 租户覆盖或维护业务项 |
| GET | `/map-settings` | `dictionary:read` | 当前租户地图设置 |
| GET | `/map-providers` | `dictionary:read` | 地图供应商配置列表 |
| PUT | `/map-providers/{id}/config` | `dictionary:write` | 更新租户级地图供应商配置和凭据状态 |
| POST | `/map-providers/{id}/set-default` | `dictionary:write` | 设置默认地图供应商 |
| GET | `/asset-marker-rules` | `dictionary:read` | 当前租户资产 marker 规则 |
| PUT | `/asset-marker-rules` | `dictionary:write` | 批量保存当前租户资产 marker 规则 |

Rules:

- 核心状态机编码不可由租户任意新增。
- 租户可覆盖显示名、颜色、图标、排序。
- 租户自定义业务分类应通过 `canonical_code` 映射回平台 canonical 类型。

### 23.2 GET /map-settings

Product Runtime v1.2 uses map settings as the frontend-safe runtime contract for provider and coordinate display behavior.

Response:

```json
{
  "provider": "osm",
  "style_url": null,
  "tile_url_template": "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
  "display_coord_system": "wgs84",
  "attribution": "OpenStreetMap contributors",
  "requires_coordinate_correction": false
}
```

Rules:

- Default Docker demo uses `provider = osm` and `display_coord_system = wgs84`.
- China-oriented providers such as AMap or Tencent should use `display_coord_system = gcj02`.
- Baidu should use `display_coord_system = bd09` in a future provider configuration.
- Web marker rendering should prefer `display_position` when it matches the configured display coordinate system.
- Paid provider credentials are not part of the v1.2 contract.

### 23.3 Map Provider Management

Product Runtime v1.64 adds a tenant-level management contract for self-hosted deployments to view provider readiness, maintain provider credentials, and switch the default provider without code changes. OSM/WGS84 remains the default no-credential provider.

The response is a runtime view composed from `map_providers`, `map_layers`, `tenant_map_settings`, `tenant_map_provider_configs`, and safe metadata fields. It is not a one-to-one table projection.

`GET /map-providers` response:

```json
{
  "data": [
    {
      "id": "provider-uuid",
      "code": "osm",
      "name": "OpenStreetMap",
      "provider_type": "raster",
      "enabled": true,
      "is_default": true,
      "renderable": true,
      "adapter_kind": "maplibre_raster",
      "render_mode": "native",
      "runtime_warning": "",
      "credential_required": false,
      "credential_status": "configured",
      "credential_mask": {},
      "public_config": {},
      "style_url": null,
      "tile_url_template": "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
      "display_coord_system": "wgs84",
      "attribution": "OpenStreetMap contributors",
      "requires_coordinate_correction": false,
      "metadata": {}
    }
  ]
}
```

`PUT /map-providers/{id}/config` request:

```json
{
  "enabled": true,
  "public_config": {
    "region": "CN"
  },
  "secret_config": {
    "api_key": "provider-api-key",
    "security_js_code": "provider-security-code"
  },
  "clear_secret_keys": []
}
```

Rules:

- `osm` with `wgs84` must remain available as the default Docker demo provider.
- China-oriented providers such as AMap and Tencent use `gcj02`; Baidu uses `bd09`.
- `provider_type`, `style_url`, `tile_url_template`, `attribution`, and `requires_coordinate_correction` may be resolved from the provider, default layer, tenant map settings, or metadata.
- `secret_config` is write-only. API responses must not expose secret values in plain text.
- Existing secret values are not returned to the Web; only `credential_status` and `credential_mask` are returned.

### 23.4 System Settings Runtime View

Product Runtime v1.72 adds `/system-settings` as a Web module. It does not introduce a separate backend aggregate endpoint yet. The page composes existing configuration APIs so self-hosted deployments have one place to inspect core runtime parameters.

Current API usage:

| Area | Endpoint | Permission | P0 Behavior |
|---|---|---|---|
| Device Catalog / Vendors | `GET /device-vendors?status=active` | `dictionary:read` | Read-only list |
| Device Catalog / Models | `GET /device-models?status=active` | `dictionary:read` | Read-only list with local filtering |
| Map Providers | `GET /map-settings`, `GET /map-providers` | `dictionary:read` | Summary cards and link to `/map-settings` |
| Marker Rules | `GET /asset-marker-rules`, `PUT /asset-marker-rules` | `dictionary:read` / `dictionary:write` | Tenant-level marker runtime rules |
| Dictionary Overview | UI contract placeholder | `dictionary:read` | Canonical state groups, not editable |

Rules:

- System Settings is the preferred navigation entry for tenant-level configuration.
- P0 write affordances require both `dictionary:write` and tenant-wide scope. Organization-scoped users may view only what their permissions allow.
- Device Catalog remains the source for device vendor, model, supported protocols, and model-level capabilities. Devices should reference the catalog instead of duplicating device type semantics.
- Model-level capabilities describe theoretical support. Runtime readiness must be explained separately at device or asset level. For example, a model can support live video while a specific device still cannot start a live stream because no media channel is registered or no executable protocol identity is available.
- Product Runtime v1.74 persists asset marker rules in `asset_marker_rules`. Marker rules must not be overloaded into dictionaries or map provider metadata.
- Dictionary Overview in v1.72 documents canonical platform states. Tenant-level display overrides should not change the canonical state machine semantics.
- Empty secret input means “keep existing value”; explicit deletion uses `clear_secret_keys`.
- A disabled provider cannot be selected as default.
- A provider that requires credentials cannot be enabled without all required credentials.
- A provider that is enabled and credential-configured still cannot become default until it is renderable by the active map adapter/layer contract. v1.64 does not implement real Google/AMap/Baidu rendering.
- Product Runtime v1.65 allows configured Google/AMap/Baidu/Mapbox providers to enter a `placeholder` render mode before native SDKs are connected. In this mode the active provider and coordinate system are preserved, while the map canvas uses the OSM fallback raster layer to avoid a blank map.
- If a provider requires corrected display coordinates and the selected asset only has raw WGS84, the Web should show a coordinate warning rather than silently drawing incorrect points.
- v1.3 does not require SDK-backed AMap/Tencent/Baidu integration.

### 23.5 Asset Marker Rules

Product Runtime v1.74 adds tenant-level marker rules for map rendering. Marker rules apply to assets, not devices. Devices remain data sources for position, status, alerts, media, and sensors.

`GET /asset-marker-rules` response:

```json
{
  "data": [
    {
      "id": "rule-uuid",
      "tenant_id": "tenant-uuid",
      "asset_type": "vehicle",
      "state_key": "alert_active",
      "icon_key": "vehicle",
      "color": "#dc2626",
      "priority": 10,
      "label": "Active alert",
      "description": "Asset has open alerts",
      "enabled": true,
      "created_at": "2026-07-21T08:00:00Z",
      "updated_at": "2026-07-21T08:00:00Z"
    }
  ]
}
```

`PUT /asset-marker-rules` request:

```json
{
  "rules": [
    {
      "asset_type": "vehicle",
      "state_key": "alert_active",
      "icon_key": "vehicle",
      "color": "#dc2626",
      "priority": 10,
      "label": "Active alert",
      "description": "Asset has open alerts",
      "enabled": true
    }
  ]
}
```

Rules:

- P0 write access requires `dictionary:write` and tenant-wide scope.
- P0 supported `state_key` values are `alert_active`, `stale`, `offline`, `online_moving`, `online_stopped`, and `unknown`.
- P0 supported `icon_key` values are built-in keys: `vehicle`, `truck`, `bus`, `van`, `ship`, `person`, `pet`, `drone`, and `default_asset`.
- `priority` is a positive integer. Lower numbers take precedence.
- `color` must be a six-digit hex color such as `#dc2626`.
- Saving marker rules writes audit action `asset_marker_rules.replaced`.
- Map runtime must resolve marker state at asset level. Multiple devices bound to one asset must not create multiple asset markers.

---

## 23A. Drivers（Product Runtime v1.12）

Driver 是 `persons + drivers` 的正式运营聚合资源。Web 和外部 API 不需要先创建 person 再创建 driver。

### 23A.1 端点与权限

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/drivers` | `person:read` | 司机列表 |
| POST | `/drivers` | `person:write` | 创建人员和司机档案 |
| GET | `/drivers/{id}` | `person:read` | 司机详情和当前指派摘要 |
| PUT | `/drivers/{id}` | `person:write` | 更新人员和证照档案 |
| DELETE | `/drivers/{id}` | `person:write` | 将司机状态更新为 inactive |
| POST | `/drivers/{id}/enable` | `person:write` | 将 inactive/suspended 更新为 active |
| POST | `/drivers/{id}/suspend` | `person:write` | 将 active 更新为 suspended |

所有读取和写入还必须满足当前账号有效组织 scope。范围外或跨租户司机详情按 404 处理。

### 23A.2 列表

Query：

| 参数 | 说明 |
|---|---|
| `page` / `page_size` | 统一分页，默认 1 / 20 |
| `driver_id` | 精确司机 ID，用于资产详情返回司机工作台并打开对应抽屉 |
| `keyword` | name、employee_no、phone、email、license_no |
| `organization_id` | 页面组织筛选，必须是顶部有效范围的子集 |
| `status` | active / suspended / inactive |
| `license_status` | valid / expiring / expired / missing |
| `sort` | name、employee_no、license_expiry、created_at、updated_at 的 asc/desc |

有效范围为账号授权组织范围、顶部全局组织范围和页面 organization_id 的交集。tenant scope 可读取未归属司机；organization scope 不可读取未归属司机。

响应使用 `items + pagination`：

```json
{
  "items": [
    {
      "id": "driver-uuid",
      "person_id": "person-uuid",
      "tenant_id": "tenant-uuid",
      "org_id": "organization-uuid",
      "org_name": "上海城市配送车队",
      "name": "张明",
      "phone": "13900001001",
      "email": null,
      "employee_no": "DRV-SH-001",
      "person_status": "active",
      "driver_status": "active",
      "license_no": "SH-A1-2026-001",
      "license_class": "b2",
      "license_expiry": "2029-12-31",
      "license_status": "valid",
      "active_assignment_count": 1,
      "created_at": "2026-07-05T00:00:00Z",
      "updated_at": "2026-07-15T00:00:00Z"
    }
  ],
  "pagination": { "page": 1, "page_size": 20, "total": 1, "total_pages": 1 }
}
```

### 23A.3 创建

```json
{
  "org_id": "organization-uuid",
  "name": "赵敏",
  "phone": "13900003001",
  "email": "zhao@example.com",
  "employee_no": "DRV-SH-003",
  "license_no": "SH-B2-2026-003",
  "license_class": "b2",
  "license_expiry": "2030-12-31"
}
```

规则：

- name 必填，去首尾空格后长度 1 至 128。
- employee_no 可空，非空时租户内唯一，创建后不可修改。
- email 可空，非空时必须为合法邮箱格式。
- license_no 可空，非空时租户内唯一。
- license_class 可空，服务端统一为小写 canonical code。
- org_id 非空时必须是当前租户和有效 scope 内的 active 组织。
- tenant scope 可以省略 org_id；organization scope 必须提供有效 org_id。
- person、driver 和审计日志在同一事务创建。
- 创建状态固定为 person active、driver active。

成功返回 201 和 Driver 详情。

### 23A.4 更新

```json
{
  "org_id": "organization-uuid",
  "name": "赵敏",
  "phone": "13900003002",
  "email": "zhao.min@example.com",
  "license_no": "SH-B2-2026-003",
  "license_class": "b2",
  "license_expiry": "2031-12-31"
}
```

PUT 使用完整可编辑档案语义。请求不接受 id、tenant_id、person_id、employee_no、person_status、driver_status、metadata、created_at 或 updated_at。

### 23A.5 生命周期

- DELETE 只允许 active/suspended -> inactive，返回 204。
- suspend 只允许 active -> suspended，返回 204。
- enable 允许 inactive/suspended -> active，返回 204。
- 重复或不支持的转换返回 `driver.invalid_status`。
- 生命周期只改变 driver.status，不隐式改变 person.status。
- 每次转换都要求目标司机当前组织仍在操作者有效 scope。

### 23A.6 证照状态

`license_status` 是按请求当日计算的派生字段：

- missing：license_expiry 为空。
- expired：到期日早于当日。
- expiring：到期日位于当日至未来 30 天内。
- valid：到期日超过未来 30 天。

### 23A.7 当前指派摘要

详情额外返回 `current_assets`：

```json
{
  "current_assets": [
    {
      "assignment_id": "assignment-uuid",
      "asset_id": "asset-uuid",
      "asset_code": "VEH-SH-001",
      "asset_name": "沪A1001",
      "assignment_type": "primary",
      "effective_from": "2026-07-05T08:00:00+08:00",
      "effective_to": null
    }
  ]
}
```

当前指派满足 `effective_from <= now` 且 effective_to 为空或晚于 now，并再次应用资产可见范围。v1.12 不提供指派写入端点。

### 23A.8 错误码

| HTTP | Code | 说明 |
|---|---|---|
| 400 | `driver.invalid_name` | 姓名无效 |
| 400 | `driver.invalid_email` | 邮箱无效 |
| 400 | `driver.invalid_license_expiry` | 日期无效 |
| 400 | `driver.invalid_status` | 状态或转换无效 |
| 403 | `scope.out_of_scope` | 组织筛选或写入目标超出有效范围 |
| 404 | `driver.not_found` | 当前租户和范围内司机不存在 |
| 409 | `driver.employee_no_conflict` | 工号重复 |
| 409 | `driver.license_no_conflict` | 驾驶证号重复 |
| 409 | `driver.organization_inactive` | 目标组织不是 active |

---

## 23B. Driver Asset Assignments（Product Runtime v1.13）

司机资产指派是 Driver 与 Asset 在一个有效时间区间内的运营关系。v1.13 提供历史查询、创建和结束操作，不建设完整排班系统。

### 23B.1 端点与权限

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/driver-asset-assignments` | `person:read` + `vehicle:read` | 指派历史列表 |
| POST | `/driver-asset-assignments` | `person:write` + `vehicle:write` | 创建指派 |
| GET | `/driver-asset-assignments/{id}` | `person:read` + `vehicle:read` | 指派详情 |
| POST | `/driver-asset-assignments/{id}/end` | `person:write` + `vehicle:write` | 结束或缩短指派 |

所有读取和写入还必须满足当前账号有效 scope。一条指派只有在司机和资产同时可见时才可读取。范围外详情按 404 处理；创建时显式选择范围外司机或资产返回 403 `scope.out_of_scope`。

本版本不提供普通 PUT 或 DELETE。已发生的时间事实不可任意覆盖或物理删除，需要调整时结束原指派并创建新指派。

### 23B.2 时间区间与状态

所有指派使用半开区间：

```text
[effective_from, effective_to)
```

- effective_from 包含在区间内。
- effective_to 不包含在区间内。
- effective_to 为空表示没有计划结束时间。
- 前一条在 10:00 结束、后一条在 10:00 开始属于相邻区间，不冲突。

status 不存储在表中，按请求时刻派生：

```text
upcoming: effective_from > now
current:  effective_from <= now AND (effective_to IS NULL OR effective_to > now)
ended:    effective_to IS NOT NULL AND effective_to <= now
```

### 23B.3 冲突规则

- 同一 tenant 内，同一 driver 的指派区间不得重叠。
- 同一 tenant 内，同一 asset 的指派区间不得重叠。
- primary、temporary、shift 均执行相同规则。
- 冲突由 PostgreSQL 排他约束执行最终并发保护，不只依赖应用层先查后写。

### 23B.4 列表

Query：

| 参数 | 说明 |
|---|---|
| `page` / `page_size` | 统一分页，默认 1 / 20 |
| `driver_id` | 精确司机 UUID |
| `asset_id` | 精确资产 UUID |
| `organization_id` | 页面组织筛选，司机和资产组织都必须位于该组织子树 |
| `assignment_type` | primary / temporary / shift |
| `status` | current / upcoming / ended |
| `from` | 可选 RFC3339 查询开始时间 |
| `to` | 可选 RFC3339 查询结束时间，必须晚于 from |
| `sort` | effective_from、effective_to、created_at、updated_at 的 asc/desc |

from/to 必须同时提供。返回与查询区间 `[from, to)` 相交的指派：

```text
assignment.effective_from < to
AND
(assignment.effective_to IS NULL OR assignment.effective_to > from)
```

响应使用 `items + pagination`：

```json
{
  "items": [
    {
      "id": "assignment-uuid",
      "tenant_id": "tenant-uuid",
      "driver_id": "driver-uuid",
      "person_id": "person-uuid",
      "driver_name": "张明",
      "employee_no": "DRV-SH-001",
      "driver_org_id": "organization-uuid",
      "driver_org_name": "上海城市配送车队",
      "asset_id": "asset-uuid",
      "asset_code": "VEH-SH-001",
      "asset_name": "沪A1001",
      "asset_org_id": "organization-uuid",
      "asset_org_name": "上海城市配送车队",
      "assignment_type": "primary",
      "status": "current",
      "effective_from": "2026-07-05T08:00:00+08:00",
      "effective_to": null,
      "created_at": "2026-07-05T08:00:00+08:00",
      "updated_at": "2026-07-05T08:00:00+08:00"
    }
  ],
  "pagination": { "page": 1, "page_size": 20, "total": 1, "total_pages": 1 }
}
```

### 23B.5 创建

请求：

```json
{
  "driver_id": "driver-uuid",
  "asset_id": "asset-uuid",
  "assignment_type": "temporary",
  "effective_from": "2026-07-15T08:00:00+08:00",
  "effective_to": "2026-07-15T18:00:00+08:00"
}
```

规则：

- driver_id、asset_id、assignment_type、effective_from 必填。
- effective_from 和 effective_to 使用 RFC3339。
- effective_to 可空；非空时必须晚于 effective_from。
- 请求不接受 tenant_id、status、metadata、created_at、updated_at 或审计字段。
- driver 和关联 person 必须为 active。
- asset 必须为 active，且 lifecycle_status 不能为 retired。
- driver 和 asset 必须属于当前 tenant 并同时处于操作者有效 scope。
- tenant scope 可操作未归属资源；organization scope 不可操作未归属资源。
- 同司机或同资产时间冲突返回 409，事务不留下部分写入或审计日志。
- assignment 与 `assignment.created` 审计在同一事务提交。

成功返回 201 和完整指派详情。

### 23B.6 结束

请求：

```json
{
  "effective_to": "2026-07-15T18:00:00+08:00"
}
```

规则：

- 请求体可省略 effective_to，省略时使用服务端当前时间。
- 显式 effective_to 使用 RFC3339。
- 新结束时间必须晚于 effective_from。
- 若原 effective_to 非空，新结束时间必须早于原 effective_to。
- 已在当前时间前结束的历史指派不可重复结束。
- 允许为当前指派设置未来结束时间。
- 对尚未开始的未来指派，若省略时间导致服务端当前时间不晚于 effective_from，则返回 `assignment.invalid_time`。
- 结束时重新验证 driver、asset、tenant 和 scope。
- assignment 更新与 `assignment.ended` 审计在同一事务提交。

成功返回 200 和更新后的完整指派详情。

### 23B.7 Scope 语义

指派可见性是两侧资源可见性的交集：

```text
driver visible in account organization scope
AND
asset visible in account business scope
```

- tenant scope 可读取租户内已归属和未归属两侧资源。
- organization scope 要求 person.org_id 与 asset.org_id 都在有效 OrganizationIDs。
- direct asset scope 只能使资产可见，若司机不可见，指派仍不可见。
- organization_id 页面筛选进一步要求两侧组织都位于选中组织及其下级组织中。
- 无有效 scope 的账号可登录，但不能读取或写入指派资源。

### 23B.8 Driver 与 Asset Web 上下文

- `/drivers?driver_id=<uuid>` 使用 Driver 列表精确过滤，并在加载后自动打开司机抽屉。
- 司机抽屉通过 `/driver-asset-assignments?driver_id=<uuid>` 读取历史。
- 资产详情通过 `/driver-asset-assignments?asset_id=<uuid>` 读取当前司机和历史。
- 司机到资产使用 `/assets/{asset_id}`。
- 资产到司机使用 `/drivers?driver_id={driver_id}`。
- Web 链接和隐藏按钮不是安全边界，所有端点继续执行权限与 scope。

### 23B.9 错误码

| HTTP | Code | 说明 |
|---|---|---|
| 400 | `assignment.invalid_type` | 指派类型无效 |
| 400 | `assignment.invalid_time` | 时间格式、顺序或查询时间窗无效 |
| 400 | `list.invalid_filter` | UUID 或状态筛选无效 |
| 400 | `list.invalid_sort` | 排序字段无效 |
| 403 | `scope.out_of_scope` | 创建或结束目标超出有效范围 |
| 404 | `assignment.not_found` | 当前租户和范围内指派不存在 |
| 409 | `assignment.driver_inactive` | driver 或 person 不是 active |
| 409 | `assignment.asset_inactive` | asset 不是 active 或已经 retired |
| 409 | `assignment.driver_time_conflict` | 同一司机存在重叠区间 |
| 409 | `assignment.asset_time_conflict` | 同一资产存在重叠区间 |
| 409 | `assignment.already_ended` | 指派已经结束，不可重复结束 |

---

## 24. Notifications

Product Runtime v1.3 adds a lightweight in-app notification runtime. It consumes alert lifecycle changes and `alert_rules.metadata.notifications`, records notification candidates in the database, and exposes them to Web users. It does not send real email or SMS in v1.3.

### 24.1 Endpoints

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/notifications` | `alert:read` | 当前用户可见通知列表 |
| GET | `/notifications/unread-count` | `alert:read` | 当前用户未读通知数 |
| PATCH | `/notifications/{id}/read` | `alert:read` | 标记单条通知已读 |
| PATCH | `/notifications/read-all` | `alert:read` | 标记当前可见通知已读 |

### 24.2 Notification Record Response

```json
{
  "id": "notification-uuid",
  "tenant_id": "tenant-uuid",
  "account_id": "account-uuid",
  "alert_id": "alert-uuid",
  "rule_id": "rule-uuid",
  "channel": "web",
  "status": "pending",
  "title": "Overspeed alert",
  "body": "沪A1002 triggered overspeed",
  "payload": {
    "alert_type": "overspeed",
    "severity": "warning",
    "web_sound": true
  },
  "created_at": "2026-07-09T10:00:00Z",
  "delivered_at": null,
  "read_at": null
}
```

Rules:

- v1.3 supports in-app `web` records and Web sound intent.
- `email` and `sms` flags in `alert_rules.metadata.notifications` may create candidate records or remain visible intent, but v1.3 does not deliver through external providers.
- `account_id` identifies the target account when a notification is materialized for a user; it may be null for tenant-level candidates before fan-out.
- Notification visibility must follow tenant and organization scope rules for the related alert.
- Marking notifications as read must not change alert lifecycle state.
- No Kafka/NATS/Pulsar, external queue, SMTP, or SMS gateway is required.

---

## 25. WebSocket

### 25.1 GET /ws

连接：

```text
ws://localhost:8080/api/ws?token=<access_token>
```

### 25.2 Message Types

位置/状态：

```json
{
  "type": "asset_state",
  "tenant_id": "tenant-uuid",
  "data": {
    "asset_id": "asset-uuid",
    "asset_type": "vehicle",
    "device_id": "device-uuid",
    "online_status": "online",
    "motion_status": "moving",
    "last_telemetry_at": "2026-07-05T10:30:00+08:00",
    "position": {
      "type": "Point",
      "coordinates": [121.4737, 31.2304],
      "coord_system": "wgs84"
    },
    "display_position": {
      "type": "Point",
      "coordinates": [121.4782, 31.2289],
      "coord_system": "gcj02"
    },
    "speed": 48.5,
    "heading": 180
  }
}
```

告警：

```json
{
  "type": "alert",
  "tenant_id": "tenant-uuid",
  "data": {
    "id": "alert-uuid",
    "asset_id": "asset-uuid",
    "device_id": "device-uuid",
    "type": "overspeed",
    "severity": "warning",
    "status": "active",
    "title": "Vehicle overspeed",
    "triggered_at": "2026-07-05T10:30:00+08:00"
  }
}
```

设备状态：

```json
{
  "type": "device_state",
  "tenant_id": "tenant-uuid",
  "data": {
    "device_id": "device-uuid",
    "online_status": "offline",
    "last_seen_at": "2026-07-05T10:30:00+08:00"
  }
}
```

未知设备：

```json
{
  "type": "unknown_device",
  "tenant_id": "tenant-uuid",
  "data": {
    "id": "unknown-device-uuid",
    "protocol": "jtt808",
    "identity_type": "terminal_id",
    "normalized_value": "013800009999",
    "seen_count": 1
  }
}
```

Notification message:

```json
{
  "type": "notification",
  "payload": {
    "id": "notification-uuid",
    "channel": "web",
    "status": "pending",
    "title": "Overspeed alert",
    "alert_id": "alert-uuid",
    "web_sound": true
  }
}
```

WebSocket notification delivery is optional for v1.3; polling `/notifications/unread-count` and `/notifications` is sufficient for the MVP.

---

## 25. Audit Logs（Product Runtime v1.14）

审计日志中心暴露当前租户内关键操作的只读追溯记录。它读取现有 `audit_logs`，不允许通过 API 修改、删除或补写审计记录。

### 25.1 端点与权限

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/audit-logs` | `audit:read` + tenant scope | 审计日志列表 |
| GET | `/audit-logs/{id}` | `audit:read` + tenant scope | 审计日志详情 |

审计日志是租户级安全治理资源，不受顶部全局组织范围选择器收窄。v1.14 要求 tenant scope；organization scope 账号返回 `403 scope.tenant_required`。

### 25.2 列表

Query：

| 参数 | 说明 |
|---|---|
| `page` / `page_size` | 统一分页，默认 1 / 20 |
| `actor_account_id` | 操作账号 UUID |
| `action` | 精确动作，例如 `account.created` |
| `resource_type` | 资源类型，例如 `account`、`role`、`driver` |
| `resource_id` | 资源 UUID |
| `from` | RFC3339 起始时间，必须与 `to` 同时提供 |
| `to` | RFC3339 结束时间，必须晚于 `from` |
| `keyword` | 匹配 action、resource_type、actor username/display name |
| `sort` | `occurred_at`、`action`、`resource_type` 的 asc/desc |

响应使用 `items + pagination`：

```json
{
  "items": [
    {
      "id": "audit-uuid",
      "tenant_id": "tenant-uuid",
      "actor_account_id": "account-uuid",
      "actor_username": "admin",
      "actor_display_name": "Administrator",
      "action": "assignment.created",
      "resource_type": "driver_asset_assignment",
      "resource_id": "assignment-uuid",
      "occurred_at": "2026-07-15T08:00:00Z",
      "ip_address": null,
      "user_agent": "",
      "before_data": null,
      "after_data": {
        "driver_id": "driver-uuid",
        "asset_id": "asset-uuid"
      },
      "metadata": {}
    }
  ],
  "pagination": { "page": 1, "page_size": 20, "total": 1, "total_pages": 1 }
}
```

### 25.3 详情

详情返回单条审计日志完整字段，与列表 item 结构一致。详情仍受当前租户限制，跨租户或不存在返回 `404 audit.not_found`。

### 25.4 错误码

| HTTP | Code | 说明 |
|---|---|---|
| 400 | `list.invalid_filter` | UUID 或筛选值无效 |
| 400 | `audit.invalid_time` | 时间格式或时间窗无效 |
| 400 | `list.invalid_sort` | 排序字段无效 |
| 403 | `auth.permission_denied` | 缺少 `audit:read` |
| 403 | `scope.tenant_required` | 缺少 tenant scope |
| 404 | `audit.not_found` | 当前租户内审计记录不存在 |

---

## 26. 运营报表

### 26.1 GET /reports/operations-summary

运营报表 MVP 聚合当前租户和组织范围内的资产、告警和上报活跃度。该接口面向 Web 报表页，不做里程、油耗、成本或驾驶行为评分。

权限：

- `vehicle:read`
- `alert:read`
- `telemetry:read`

Query:

| 参数 | 说明 |
|---|---|
| `organization_id` | 可选。页面内组织树筛选，必须是当前全局组织范围的子集 |
| `from` | 统计起始时间，RFC3339 |
| `to` | 统计结束时间，RFC3339 |
| `asset_type` | 可选。P0 固定为 `vehicle`；传入其它值返回 `400 report.invalid_asset_type` |

Response:

```json
{
  "generated_at": "2026-07-18T08:30:00Z",
  "from": "2026-07-18T00:00:00Z",
  "to": "2026-07-18T08:30:00Z",
  "assets": {
    "visible": true,
    "total": 8,
    "online": 5,
    "offline": 2,
    "alerting": 1
  },
  "open_alerts": 4,
  "new_alerts": 3,
  "closed_alerts": 2,
  "reporting_assets": 6,
  "alert_types": [
    { "type": "overspeed", "count": 2 }
  ],
  "top_alert_assets": [
    { "asset_id": "asset-uuid", "asset_name": "沪A1002", "asset_code": "A1002", "count": 3 }
  ],
  "recent_asset_reports": [
    { "asset_id": "asset-uuid", "asset_name": "沪A1001", "asset_code": "A1001", "last_telemetry_at": "2026-07-18T08:20:00Z" }
  ]
}
```

口径：

- 资产统计按资产唯一计数，不因一个资产绑定多个设备重复。
- `reporting_assets` 表示统计窗口内有 telemetry 上报的资产数量。
- 告警类型分布和 Top 告警资产按 `triggered_at` 落入统计窗口的告警计算。
- `open_alerts` 表示当前仍未关闭的告警数量，不受 `from/to` 限制。
- 里程统计暂不在 P0 中计算；后续应通过后台作业或统计任务体系沉淀。

---

## 27. 关键业务流程

### 27.1 创建设备并绑定车辆

1. `POST /vehicles` 创建车辆资产。
2. `POST /devices` 创建设备和初始身份。
3. `POST /asset-device-bindings` 绑定设备到车辆。
4. gateway 收到 telemetry 后通过 identity 找到 device。
5. ingest 根据 binding 写入 `telemetry_observations.asset_id`。
6. 状态快照更新，WebSocket 推送 `asset_state`。

### 27.2 MDVR 加装摄像头和传感器

1. `POST /devices` 创建 MDVR 主设备。
2. `POST /device-components` 创建 CH1/CH2/DI1/RS232-1/ADAS/DMS。
3. `POST /asset-device-bindings` 以 `video_device` 绑定车辆。
4. telemetry 的 `sensor_payload` 引用 component id。
5. ADAS/DMS 事件进入 `events`，需要处理的进入 `alerts`。
6. 事件视频进入 `media_objects`。

### 27.3 未知设备认领

1. gateway 无法匹配 identity，写 `unknown_devices`。
2. web 显示未知设备列表。
3. 运维创建或选择设备。
4. `POST /unknown-devices/{id}/claim` 绑定身份。
5. 后续上报进入正式 telemetry。

---

## 28. 与 MVP API 的差异

P0 runtime 采用“目标数据模型内核 + demo 友好 API 路径”的过渡策略。也就是说，部分路径名称仍保留 MVP/demo 的用户语言，但内部 repository 已切到目标表。

| MVP API | v1 API |
|---|---|
| `/devices` 中直接管理 imei/phone/protocol | Target：`/devices` 管主设备，`/device-identities` 管身份；P0 runtime 仍在 `/devices` payload 中兼容 `imei/device_id/phone/protocol` 视图字段 |
| `/vehicles` 是根模型 | Target：`/assets` 是根模型，`/vehicles` 是车辆视图；P0 runtime 保留 `/vehicles`，内部读写 `assets + vehicle_profiles` |
| `/fleets` 是根模型 | Target：`/organizations?type=fleet`；P0 runtime 保留 `/fleets` wrapper，内部读写 `organizations(type='fleet')` |
| `/devices/{id}/location` | Target：`/assets/{id}/state` 或 `/devices/{id}/state`；P0 runtime 保留 `/devices/{id}/location` 作为 Web 地图兼容读口 |
| `/devices/{id}/track` | Target：`/assets/{id}/track` 和 `/devices/{id}/track`；P0 runtime 已保留 `/devices/{id}/track` |
| `/alerts/{id}/ack` | Target：`/alerts/{id}/acknowledge` 并写 alert event；P0 runtime 保留 `/alerts/{id}/ack` |
| WebSocket `location/status` | Target：`asset_state/device_state/alert/unknown_device`；P0 runtime 当前仍输出 `location/status/alert` 兼容消息 |

P0 不再追求旧 MVP 数据无损迁移；后续 cleanup 以“空库 + 目标 schema + demo seed v2”为基线验证。

---

## 29. 实施建议

建议实现顺序：

1. 先按 migration plan 落目标 schema 和 demo seed v2。
2. 实现 organizations/assets/vehicles/devices/device-identities/bindings 的 CRUD。
3. 实现 telemetry 写入、状态快照和 track 查询。
4. 实现 alerts/events/alert-rules。
5. 改 WebSocket 为 `asset_state/device_state/alert/unknown_device`。
6. 将 `/fleets`、`/alerts/{id}/ack`、`/devices/{id}/location` 等 wrapper 标记为 compatibility endpoints，并在 Web 切换后逐步收敛。
7. web 切换到目标 API。
8. 移除旧 API handler、旧 repository 和旧 MVP 表。

---

## 30. 结论

API Contract v1 将 OpenFMS 的外部接口与目标数据模型对齐。业务上仍可保留“车辆”“车队”等用户熟悉的概念，但系统边界必须以 `assets`、`organizations`、`devices`、`device_identities`、`asset_device_bindings` 和 `telemetry_observations` 为核心。
