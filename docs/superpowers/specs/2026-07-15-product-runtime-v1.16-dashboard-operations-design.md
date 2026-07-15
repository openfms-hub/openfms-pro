# Product Runtime v1.16：Dashboard 运营入口深化设计

日期：2026-07-15

状态：待审核

## 1. 背景

v1.15 已经将 OpenFMS 默认首页从实时地图调整为运营 Dashboard，并完成了 scope 联动、基础概览、资源跳转和 Filter 体验统一。

v1.16 不应急于新增大量业务模块，而应把 Dashboard 从“可见的总览页”推进为“可工作的运营入口”。用户进入平台后，应能快速识别需要处理的事项，并一键跳转到对应资源工作台、地图或详情页。

## 2. 目标

v1.16 的主目标：

- 深化 Dashboard 的运营含义。
- 建立 Dashboard 到资源页的标准跳转契约。
- 让 Scope、资源筛选、地图入口和异常事项形成闭环。
- 继续保持平台统一体验，不做大规模 UI 重构。

## 3. 产品原则

- Dashboard 是运营入口，不是 BI 报表。
- 每个指标都应能解释“我现在要看什么、处理什么”。
- 每个可点击入口都应带着明确筛选条件进入资源工作台。
- 所有统计和跳转必须遵守当前账号 scope，不做默认放权。
- 桌面浏览器优先，移动端只保证不破版。
- 不引入 Kafka、NATS、Elasticsearch、ClickHouse、BI 引擎等重型组件。

## 4. 范围

### 做

- 优化 Dashboard 卡片的信息结构和文案。
- 为 Dashboard 增加待处理事项区，例如未确认告警、离线设备、未知设备、最近通知。
- 为每个运营卡片提供标准跳转链接，进入目标 Resource Workspace 时自动携带筛选条件。
- 增强 Dashboard API 返回 quick actions / deep links，前后端共用跳转契约。
- 增加 Dashboard 当前 scope 摘要，帮助用户理解当前看到的数据范围。
- 增加 Dashboard 到地图的标准入口，例如查看当前 scope 下资产位置。
- 增加 Dashboard 相关单元测试和 E2E。

### 不做

- 不做可拖拽 Dashboard。
- 不做用户自定义卡片。
- 不做复杂趋势图、日报、周报或 BI。
- 不做大屏模式。
- 不做新的地图引擎抽象。
- 不做完整通知运行时升级。
- 不新增独立 `dashboard:read` 权限。
- 不引入新的基础设施。

## 5. Dashboard 信息结构

建议分为四层：

1. Scope 摘要
2. 关键运营指标
3. 待处理事项
4. 快捷入口与最近动态

### 5.1 Scope 摘要

显示当前 Dashboard 数据范围：

- 当前租户。
- 当前全局组织范围。
- 是否 tenant-wide。
- organization scope 时显示组织名称。
- 无业务范围时显示 no-scope 状态，不展示业务数据。

该摘要只解释当前范围，不提供额外越权切换能力；实际切换仍使用顶部全局组织范围选择器。

### 5.2 关键运营指标

推荐指标：

- 资产总数。
- 在线资产数。
- 离线/数据陈旧资产数。
- 活跃设备数。
- 未确认告警数。
- 今日新增告警数。
- 未知设备数，tenant scope 才可见。

每个指标都应有跳转：

- 离线/数据陈旧资产 -> `/vehicles?state=stale` 或等价查询。
- 未确认告警 -> `/alerts?status=open`。
- 未知设备 -> `/unknown-devices?status=new`。
- 活跃设备 -> `/devices?status=active`。

若目标页面当前还没有对应 filter，则 v1.16 可先支持 Dashboard deep link 所需的最小 filter 契约。

### 5.3 待处理事项

待处理事项不是简单列表堆叠，而是可行动的 work queue。

P0 建议：

- 最近未确认告警。
- 最近离线或数据陈旧设备。
- 最近未知设备。
- 未读通知。

每项至少包含：

- 标题。
- 资源类型。
- 时间。
- 状态。
- 跳转地址。

### 5.4 快捷入口

推荐快捷入口：

- 查看实时地图。
- 查看告警中心。
- 查看未知设备治理。
- 查看设备列表。
- 查看资产列表。

快捷入口按权限和 scope 显示，不可见资源不渲染。

## 6. Deep Link 契约

Dashboard 不应生成随意字符串链接。v1.16 建议建立一个轻量 deep link 契约：

```json
{
  "label": "Open alerts",
  "resource": "alerts",
  "href": "/alerts?status=open",
  "filters": {
    "status": "open"
  }
}
```

原则：

- `href` 供 Web 直接跳转。
- `resource` 供前端识别图标和权限。
- `filters` 表达业务含义，便于测试和后续客户端复用。
- 不能把当前用户无权访问的链接返回给前端。
- organization scope 由后端按账号 scope 约束；前端不自行拼越权组织。

## 7. API 设计方向

继续使用：

```text
GET /api/dashboard/overview
```

可扩展字段：

- `scope_summary`
- `metrics`
- `work_items`
- `quick_actions`
- `generated_at`

示意：

```json
{
  "scope_summary": {
    "tenant_id": "default",
    "scope_type": "organization",
    "organization_id": "...",
    "organization_name": "上海城市配送车队"
  },
  "metrics": [
    {
      "key": "open_alerts",
      "label": "Open alerts",
      "value": 3,
      "severity": "critical",
      "link": {
        "resource": "alerts",
        "href": "/alerts?status=open",
        "filters": {"status": "open"}
      }
    }
  ],
  "work_items": [],
  "quick_actions": []
}
```

## 8. Web 体验

- Dashboard 页面保持当前安静、工具型风格。
- 指标卡片应减少解释性长文案，强调数字、状态和行动入口。
- 待处理事项列表要可扫描，行高和信息密度适合桌面。
- 空状态要说明“当前范围内暂无待处理事项”，不要误导为系统无数据。
- 点击卡片或事项进入对应 Resource Workspace，并保留当前全局 scope。
- 不在本版本引入 shadcn 或新的大型 UI 组件库。

## 9. 权限与 Scope

- Dashboard 本身不新增权限。
- 每个 section 继续按既有权限判断。
- tenant scope 可见 tenant-only section，例如未知设备。
- organization scope 不显示 tenant-only 的未知设备 section。
- no-scope 用户可登录，但 Dashboard 显示无业务范围状态。
- Deep link 不允许突破当前 scope。

## 10. 验收标准

- admin 看到完整 Dashboard。
- organization scope 用户看到与组织范围一致的数据。
- no-scope 用户看到无业务范围状态。
- 点击未确认告警指标进入告警列表，并带上 open/pending 筛选。
- 点击未知设备指标进入未知设备列表，并带上状态筛选，仅 tenant scope 可见。
- 点击地图快捷入口进入 `/map`。
- Dashboard 的数据随顶部全局组织范围切换刷新。
- Web 单元测试、E2E、lint、build、Go Docker 测试通过。

## 11. 后续方向

v1.16 完成后，可继续考虑：

- v1.17：地图与资产状态联动增强。
- v1.18：告警工作台/通知运行时深化。
- v1.19：资源详情页工作台统一。
- v2 之后：可配置 Dashboard、大屏、报表与统计分析。
