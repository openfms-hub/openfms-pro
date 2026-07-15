# Product Runtime v1.15：运营总览工作台 MVP 设计

日期：2026-07-15

## 1. 背景

截至 v1.14，OpenFMS 已经完成资产、设备、实时地图、轨迹回放、地图设置、通知中心、告警处置、媒体证据、组织管理、账号角色权限、司机档案、司机资产指派和审计日志中心。

这些能力已经能支撑单个业务页面的闭环，但用户登录后仍缺少一个“今天系统总体运行怎么样”的入口。当前默认首页仍是实时地图；地图适合运营监控，但不适合快速回答：

- 当前范围内有多少资产在线、离线、告警。
- 未处理告警有多少，最近发生了什么。
- 有多少未知设备需要治理。
- 设备接入和数据新鲜度是否异常。
- 哪些高频入口需要立即处理。

v1.15 建议补齐 **运营总览工作台 MVP**。它不是大屏，不是 BI，不是复杂报表，而是一个轻量、可自部署、面向日常运营的首页。

## 2. 目标

v1.15 的目标：

1. 提供统一的运营总览首页。
2. 汇总当前账号可见业务范围内的关键指标。
3. 给出最近告警、未知设备、通知和快捷入口。
4. 保持与 Resource Workspace、组织范围选择器、权限模型一致。
5. 为后续报表分析、风险趋势、维护和行业化工作台建立基础。

## 3. 非目标

v1.15 不做：

- 可拖拽自定义 Dashboard。
- BI 报表、复杂图表、同比环比、任意维度分析。
- 大屏模式或电视墙模式。
- 多租户平台运营视图。
- 新消息队列、搜索服务、OLAP、ClickHouse、Elasticsearch。
- 实时流式推送 Dashboard。
- 完整风险评分、司机画像或车辆健康评分。

## 3.1 补充范围：统一资源筛选体验

v1.14 手动体验发现：Audit Logs 等资源工作台中，文本筛选框每输入一个字符就更新 URL 并触发列表查询，实际使用体验很差。v1.15 应先统一修正 Resource Workspace 的筛选交互，再继续 Dashboard。

统一规则：

- 文本输入、时间输入、ID 输入采用“草稿值”。
- 用户点击“筛选”按钮或在输入框中按 Enter 后，才更新 URL 查询参数并触发请求。
- 下拉框、单选类筛选可以继续即时生效，因为它们是明确选择动作。
- “重置筛选”清空已提交条件，并同步重置草稿值。
- “刷新”只刷新当前已提交查询，不把未提交草稿误作为查询条件。

覆盖页面包括：

- 资产、设备、车队。
- 告警、告警规则、围栏。
- 未知设备。
- 司机。
- 账号、角色。
- 审计日志。

这项体验属于 v1.15 的基础 UX 修正，不新增后端能力，不改变 API contract。

## 4. 产品定位

运营总览工作台应回答：

> 当前组织范围内，有什么值得运营人员马上关注？

它的使用者包括：

- 运营监控人员：看资产状态、告警、地图入口。
- 设备运维人员：看设备离线、未知设备、接入异常入口。
- 租户管理员：看账号、组织、审计、配置入口。
- 安全人员：看未处理告警、媒体证据、规则入口。

## 5. 首页策略

### 5.1 默认首页调整

当前 `/` 是实时地图。v1.15 建议：

- `/` 调整为运营总览工作台。
- `/map` 或 `/realtime-map` 承载实时地图。
- 左侧导航保留“地图”入口。

理由：

- 正式产品默认首页应是工作台，而不是单一地图视图。
- 地图仍是高频入口，但不应挤占所有登录场景。
- Web 平台蓝图已明确“正式产品可默认工作台，地图作为高频入口”。

### 5.2 渐进兼容

为减少变更风险：

- v1.15 可先新增 `/dashboard` 并让 `/` 跳转或渲染 Dashboard。
- 原地图页面移动到 `/map`。
- 现有 E2E 与链接逐步替换。

## 6. 权限与 scope

### 6.1 Scope

Dashboard 必须遵循全局组织范围选择器：

- tenant scope：统计当前租户内全部可见资源。
- organization scope：统计当前组织子树内可见资源。
- no scope：显示“无可见业务范围”，不默认放权。

Dashboard 统计不能越过当前账号的业务范围。

### 6.2 权限

v1.15 不新增 `dashboard:read` 权限。

原因：

- Dashboard 是已有业务资源的聚合，不是独立敏感资源域。
- 新增独立权限会让 MVP 权限矩阵复杂化。
- 是否展示某个卡片，应由对应业务权限决定。

建议规则：

| 模块 | 展示条件 |
|---|---|
| 资产指标 | `vehicle:read` |
| 设备指标 | `device:read` |
| 告警指标与最近告警 | `alert:read` |
| 未知设备 | `unknown_device:read` 且 tenant scope |
| 通知摘要 | `alert:read` |
| 组织快捷入口 | `organization:read` |
| 账号/角色快捷入口 | `account:read` / `role:read` 且 tenant scope |
| 审计快捷入口 | `audit:read` 且 tenant scope |

如果账号无任何可展示业务权限，但有有效 scope，应显示空态与可联系管理员的提示。

## 7. API 设计

### 7.1 建议新增接口

```http
GET /api/dashboard/overview
```

用途：返回当前账号、当前 active organization scope 下的运营摘要。

请求参数：

| 参数 | 说明 |
|---|---|
| `organization_id` | 可选。页面组织范围子集。必须在当前 active/global scope 内。 |
| `recent_limit` | 可选。最近告警/未知设备条数，默认 5，最大 10。 |

权限：

- 需要登录。
- 不使用单一 `dashboard:read`。
- 服务端按账号权限与 scope 返回可见 sections。

### 7.2 响应结构

```json
{
  "scope": {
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
      "recent": []
    },
    "unknown_devices": {
      "visible": true,
      "open": 2,
      "recent": []
    },
    "notifications": {
      "visible": true,
      "unread": 1
    }
  },
  "quick_links": [
    { "key": "map", "href": "/map" },
    { "key": "alerts", "href": "/alerts?status=active" }
  ],
  "generated_at": "2026-07-15T08:00:00Z"
}
```

### 7.3 隐藏 section 的语义

不建议返回 403 后让整个 Dashboard 不可用。应返回：

```json
{
  "visible": false,
  "reason": "permission_denied"
}
```

这样一个只有 `vehicle:read` 的账号仍可看到资产摘要，而不会因为缺少 `alert:read` 失去整个首页。

### 7.4 为什么不直接由 Web 聚合多个 API

v1.15 可以复用现有仓储查询，但不建议 Web 通过多个列表 API 拼 Dashboard：

- 页面会产生过多请求。
- 各模块 scope 与权限错误更难统一。
- 指标口径容易在前端漂移。
- 后续要加趋势或缓存时不方便。

新增一个轻量 overview API 更适合长期维护。

## 8. 指标口径

### 8.1 资产指标

资产口径基于 `assets` 与 `asset_state_snapshots`：

- `total`: 当前 scope 内未 archived/retired 的资产数量。
- `online`: 当前资产状态为 online 或最近状态新鲜。
- `offline`: 当前资产状态为 offline/stale/missing。
- `alerting`: 当前有未关闭告警的资产数量。

v1.15 不计算今日里程、运行时长和停车次数。

### 8.2 设备指标

设备口径基于 `devices` 与最新 telemetry/runtime：

- `total`: 当前 scope 内可见设备数量；tenant scope 包含未绑定资产设备。
- `online`: 设备运行时新鲜。
- `offline`: 设备离线或缺少最新数据。
- `stale`: 最新 telemetry 超过 freshness 阈值但仍有历史数据。

设备与资产状态不能混用。

### 8.3 告警指标

告警口径基于 `alerts`：

- `open`: 未关闭告警总数。
- `active`: active 状态。
- `acknowledged`: 已确认未关闭。
- `closed_today`: 当前自然日关闭数量。
- `recent`: 最近发生或更新时间倒序的未关闭告警。

v1.15 不做风险评分。

### 8.4 未知设备指标

未知设备只对 tenant scope 管理员展示。

- `open`: pending / new 状态未知设备数量。
- `recent`: 最近上报未知设备。

organization scope 账号不展示未知设备卡片。

### 8.5 通知指标

复用通知中心：

- `unread`: 当前账号未读通知数。

## 9. Web 设计

### 9.1 页面布局

建议布局：

```text
Dashboard
  ├── 顶部：标题 + 当前组织范围摘要 + 更新时间
  ├── 第一行：关键指标卡片
  │   ├── 资产
  │   ├── 设备
  │   ├── 告警
  │   └── 未知设备 / 通知
  ├── 中部：最近告警 + 运营快捷入口
  └── 底部：设备接入摘要 / 未知设备摘要 / 系统提示
```

不要做营销式 hero，不做大面积装饰，不做浮夸图表。

### 9.2 交互

- 卡片点击进入对应 Resource Workspace。
- 最近告警点击进入告警详情抽屉或告警列表。
- 未知设备点击进入治理页面。
- 地图快捷入口进入 `/map`。
- 顶部组织范围变化后，Dashboard 自动刷新。

### 9.3 空态

- no scope：显示统一无业务范围空态。
- 无权限：显示“当前账号暂无可展示的工作台模块”。
- 无数据：显示 0 值和友好空态，不报错。

## 10. 数据一致性

Dashboard 是运营摘要，不是财务报表。

要求：

- 数据可有秒级或分钟级延迟。
- 不需要事务级跨模块一致。
- 每次响应带 `generated_at`。
- 前端显示“更新时间”。

v1.15 不引入缓存；如未来查询变重，可在后端加短 TTL 内存缓存。

## 11. 测试要求

后端：

- tenant scope 与 organization scope 指标隔离。
- no scope 返回业务范围不足。
- 缺少某模块权限时，对应 section 不可见。
- 未知设备只对 tenant scope 展示。
- overview API 不泄漏跨组织/跨租户数据。

Web：

- Dashboard 渲染指标卡片。
- 组织范围变化后重新加载。
- 点击卡片跳转正确页面。
- 权限不足 section 不显示或显示合理空态。
- no scope 空态准确。

E2E：

- admin 登录后默认首页为 Dashboard，版本号为 `v1.15`。
- admin 可看到资产、设备、告警、未知设备摘要。
- east_ops 只能看到组织范围内的资产/设备/告警摘要，不显示未知设备管理卡片。
- noscope 可登录但 Dashboard 显示无业务范围。
- 地图入口仍可访问 `/map`。

## 12. 验收标准

v1.15 完成后，产品负责人可手动验收：

1. 左上角版本显示 `v1.15`。
2. 登录后默认进入运营总览工作台。
3. admin 可看到资产、设备、告警、未知设备、通知等摘要。
4. 点击地图快捷入口能进入实时地图。
5. 顶部组织范围切换后，指标随范围变化。
6. east_ops 不看到租户级未知设备治理摘要。
7. noscope 不看到业务指标，只看到无业务范围提示。

## 13. 后续方向

v1.15 之后可以继续：

- v1.16：设备接入诊断与在线会话。
- v1.17：事件列表与事件详情。
- v1.18：基础报表分析。
- v1.19：资产维护/证照/成本。
- v2：可配置 Dashboard、趋势图、报表导出和行业模板。
