# Product Runtime v1.50 状态

日期：2026-07-18

## 1. 目标

v1.50 聚焦运营报表 MVP，让管理者能在一个轻量页面中查看当前组织范围内的资产、告警和上报活跃度概览。

本版本明确不做里程、油耗、成本、驾驶行为评分或复杂 BI 报表。里程统计后续应通过后台作业或统计任务体系计算并沉淀结果。

## 2. 本次完成

- `VERSION` 更新为 `v1.50`。
- 新增 Web 端 `Reports` 页面，并加入左侧导航。
- 报表页支持：
  - 顶部全局组织范围约束。
  - 页面内组织树子集筛选。
  - 今日、最近 24 小时、最近 7 天时间范围。
  - 资产总数、在线、离线、告警中资产数。
  - open/new/closed 告警数量。
  - 有上报资产数量。
  - 告警类型分布。
  - Top 告警资产。
  - 最近有上报资产。
- 新增后端接口：
  - `GET /reports/operations-summary`
- 报表统计按资产唯一计数，不因一个资产绑定多个设备而重复。
- `asset_type` P0 固定为 `vehicle`，传入其它类型会返回 `400 report.invalid_asset_type`。
- 更新 API Contract v1，补充运营报表接口契约。

## 3. 保持不变

- 不引入独立报表引擎。
- 不引入 Kafka、NATS、OLAP 或外部 BI 组件。
- 不做前端估算里程。
- 不改变现有 Dashboard、Map、Alerts 的主流程。
- 设备仍作为资产的数据来源，报表主体仍是资产。

## 4. 自动化验证

已执行：

```bash
cd web
npm run test:unit -- src/test/pages/Reports.test.tsx src/test/components/Layout.test.tsx src/test/i18n/i18n.test.ts
npm run build
```

通过结果：

```text
Reports targeted unit test：2 tests passed
Layout targeted unit test：10 tests passed
i18n targeted unit test：9 tests passed
Web production build：passed
```

后端已执行：

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/gofmt -w internal/service/repository/report.go internal/service/repository/repositories.go internal/api/handler/report.go internal/api/router/router.go && /usr/local/go/bin/go test ./internal/service/repository ./internal/api/handler'
```

通过结果：

```text
Go repository and handler targeted tests：passed
```

## 5. 手动验收重点

1. 登录 Web，确认版本号为 `v1.50`。
2. 打开 `Reports`。
3. 确认页面能显示资产、告警、上报活跃度指标。
4. 切换时间范围，确认报表重新加载。
5. 在组织树选择不同组织，确认报表数据按当前组织范围变化。
6. 确认 Top 告警资产入口能跳转到告警列表。
7. 确认最近上报资产入口能跳转到地图页。
8. 确认报表没有里程估算字段。
