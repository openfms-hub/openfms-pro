# Product Runtime v1.20：全局快速搜索设计

日期：2026-07-16

## 1. 背景

v1.17 到 v1.19 已经把 OpenFMS 的平台工作台骨架基本定稳：

- 顶部全局组织范围决定最大业务范围。
- 资源页可以使用页面内组织树筛选。
- 资产、设备、告警、司机等核心资源页已经统一到 Resource Workspace 体验。

当资产、设备、司机和告警数量增长后，用户不能只靠左侧菜单和列表筛选工作。真实运营中，用户经常会直接知道一个车牌、设备号、司机姓名或告警关键词，然后希望快速定位资源。因此 v1.20 需要提供一个轻量、统一、遵守权限和组织范围的全局快速搜索入口。

## 2. 核心目标

v1.20 主目标：**在顶部运营上下文栏增加全局快速搜索，并新增轻量聚合搜索 API。**

核心目标：

1. 用户可从顶部直接搜索资产、设备、司机和告警。
2. 搜索结果必须遵守账号权限、租户边界和顶部全局组织范围。
3. 搜索结果可直接跳转到资源详情或对应资源工作台上下文。
4. 后端使用当前 PostgreSQL 查询能力，不引入 Elasticsearch、Meilisearch、Typesense 等新基础设施。
5. Web 搜索体验轻量、稳定，不逐字符打爆接口。

## 3. 不做范围

v1.20 不做：

- 全文搜索引擎。
- 拼音搜索。
- 中文分词。
- 搜索历史。
- 搜索收藏。
- 高级搜索页面。
- 跨租户搜索。
- 搜索结果权限绕过。
- 地图空间搜索。
- 媒体内容搜索。
- 搜索索引表或异步索引任务。
- 大规模 UI 重构。

## 4. 搜索入口

### 4.1 Web 位置

全局搜索放在顶部运营上下文栏 `context-bar` 中，与以下控件同层：

- 顶部组织范围选择器。
- 组织树停靠控制。

建议布局：

```text
顶部运营上下文栏
┌────────────────────────────────────────────────────────────┐
│ 组织范围 [树形选择]   搜索资产/设备/司机/告警...   组织树停靠 │
└────────────────────────────────────────────────────────────┘
```

### 4.2 交互规则

- 输入少于 2 个字符时不发起搜索。
- 输入后 debounce 300ms。
- 搜索中显示 loading 状态。
- 无结果显示空状态。
- 请求失败显示轻量错误状态。
- `Esc` 关闭结果面板。
- `Enter` 打开第一个结果。
- 鼠标点击结果直接跳转。
- 清空输入后关闭结果面板。

### 4.3 结果展示

结果面板按资源类型分组或按 relevance 混排均可。v1.20 建议使用简单混排，结果项展示：

- 类型：资产、设备、司机、告警。
- 主标题：车牌/设备名/司机姓名/告警标题。
- 副标题：编码、组织、状态、匹配字段等。
- 状态：在线/离线、告警状态、司机状态等。
- 跳转目标。

## 5. 搜索资源范围

### 5.1 P0 资源

| 类型 | 资源 | 搜索字段 | 跳转 |
|---|---|---|---|
| `asset` | 资产/车辆 | name、code、plate_no、VIN | `/assets/{id}` |
| `device` | 设备 | name、serial_no、protocol_hint、identity raw/normalized value | `/devices/{id}` |
| `driver` | 司机 | name、employee_no、phone、email、license_no | `/drivers?driver_id={id}` |
| `alert` | 告警 | title、detail、type、asset/device context | `/alerts?alert_id={id}` |

### 5.2 P1 暂不纳入

以下资源 v1.20 暂不进入全局搜索：

- geofences：当前仍是 tenant-scope 配置资源，组织语义待整理。
- accounts/roles：属于租户安全配置，不应混入运营搜索。
- audit logs：查询场景不同，应留在审计中心。
- media：视频与图片需要单独媒体搜索和权限设计。
- organizations：已有顶部组织树，后续可另做组织搜索增强。

## 6. API 设计

### 6.1 Endpoint

```text
GET /api/search?q={keyword}&limit={limit}&types={types}
```

参数：

| 参数 | 类型 | 默认 | 说明 |
|---|---|---|---|
| `q` | string | 必填 | 搜索关键词，trim 后至少 2 个字符 |
| `limit` | integer | 8 | 每类或总结果数量上限，v1.20 建议总上限 8，最大 20 |
| `types` | string | 空 | 可选逗号分隔类型：`asset,device,driver,alert` |
| `organization_id` | UUID | 空 | 可选页面式组织子范围；v1.20 Web 默认使用顶部全局范围，不额外传 |

### 6.2 Response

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

字段说明：

| 字段 | 说明 |
|---|---|
| `type` | `asset`、`device`、`driver`、`alert` |
| `id` | 资源 ID |
| `title` | 结果主标题 |
| `subtitle` | 结果副标题 |
| `status` | 可选状态文本 |
| `matched_field` | 可选，命中的主要字段 |
| `href` | Web 跳转路径 |

### 6.3 错误

| 场景 | HTTP | `error.code` |
|---|---|---|
| `q` 为空或不足 2 字符 | 400 | `search.query_too_short` |
| `limit` 非法 | 400 | `search.invalid_limit` |
| `types` 包含未知类型 | 400 | `search.invalid_type` |
| 未认证 | 401 | `auth.unauthorized` |

## 7. 权限与 Scope

全局搜索不是新的权限域。它必须复用各资源原有读取权限：

| 类型 | 需要权限 |
|---|---|
| asset | `vehicle:read` 或后续 `asset:read` |
| device | `device:read` |
| driver | `person:read` |
| alert | `alert:read` |

搜索结果必须同时满足：

```text
账号授权 scope ∩ 顶部全局组织范围 ∩ 资源读取权限
```

要求：

- tenant scope 只能搜索当前租户。
- organization scope 只能搜索授权组织及下级。
- 无权限的资源类型不返回结果。
- 无业务 scope 的账号返回空结果，而不是默认放权。
- 搜索结果中的 `href` 不能成为越权入口；目标页面和详情 API 仍必须独立校验权限。

## 8. 后端实现思路

v1.20 建议新增轻量搜索 service/repository，而不是在 Web 里并发调用多个列表接口。

建议结构：

```text
internal/api/handler/search.go
internal/service/repository/search.go
```

后端流程：

1. 解析 `q`、`limit`、`types`。
2. 解析当前账号、租户、权限和 account scope。
3. 根据权限决定可搜索类型。
4. 每个类型执行轻量 SQL 查询。
5. 每类结果做 scope 过滤。
6. 合并、裁剪、返回统一结果。

不需要：

- 新表。
- 新 migration。
- 新后台任务。
- 搜索索引同步。

## 9. Web 实现思路

建议新增：

```text
web/src/components/search/GlobalSearch.tsx
web/src/components/search/index.ts
```

并扩展：

```text
web/src/api/client.ts
web/src/types/index.ts
web/src/components/Layout.tsx
web/src/i18n/index.ts
web/src/App.css
```

组件职责：

- 管理输入框。
- debounce 搜索请求。
- 展示 loading、empty、error、results。
- 支持键盘选择和跳转。
- 路由跳转后清空并关闭面板。

## 10. 验收标准

自动化验收：

- Search API handler 参数校验测试。
- Search repository scope/permission 测试。
- Web API client 测试。
- GlobalSearch 组件单元测试。
- Layout 集成测试。
- E2E 覆盖资产、设备、司机、告警搜索跳转。

手动验收：

1. 左上角版本显示 `v1.20`。
2. 顶部出现全局搜索框。
3. 搜索 `沪A1002` 可找到资产并进入资产详情。
4. 搜索设备名称或设备身份可进入设备详情。
5. 搜索司机姓名可进入司机上下文。
6. 搜索告警标题可打开告警详情。
7. 切换顶部组织范围后，搜索结果随范围变化。
8. organization scope 账号看不到越权结果。
9. 无结果、加载中、错误状态显示正常。

## 11. 后续演进

v1.20 完成后，可继续：

- v1.21：围栏工作台语义整理。
- v1.22：全局搜索增强，包括组织搜索、搜索历史、常用资源。
- 后续：拼音搜索、全文索引或专用搜索引擎，但必须在数据量和部署复杂度证明有必要后再引入。
