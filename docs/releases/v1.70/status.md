# Product Runtime v1.70 设备接入诊断中心 MVP 状态

**状态:** Implemented  
**日期:** 2026-07-21  
**范围:** Backend / Web / API Contract / Docker Demo 验证

## 已完成

- 新增只读 API：`GET /api/ingestion-diagnostics`。
- 聚合正式设备与未知设备接入诊断信息。
- 正式设备诊断包含协议身份、绑定资产、连接状态、最近 telemetry、最近命令、未关闭告警、媒体通道、直播状态。
- 未知设备诊断包含协议、身份、首次发现、最后发现、出现次数、样例报文。
- 支持标准分页、关键词、协议、诊断状态筛选和安全排序。
- 权限 P0 复用 `device:read`。
- Unknown Devices 继续保持租户级 scope 可见，不跨租户、不进入组织子树筛选。
- Web 新增“接入诊断 / Ingestion Diagnostics”页面和左侧导航入口。
- 页面采用现有 Resource Workspace：列表、Filter、PageSize、分页、详情抽屉、跳转入口。
- 更新 `VERSION` 为 `v1.70`。
- 更新 `docs/api-contract-v1.md`。

## 验证

- Go：`go test ./internal/service/repository ./internal/api/handler ./internal/api/router` 通过。
- Web：`npm run test:unit -- IngestionDiagnostics` 通过。
- Web：`npm run build` 通过。

## 人工验收建议

1. 左上角版本显示 `v1.70`。
2. 左侧导航出现“接入诊断”。
3. 打开 `/ingestion-diagnostics`，能看到正式设备行。
4. 如果当前租户存在未知设备，能看到 Unknown Device 行。
5. Protocol filter 能筛选 `jtt808` / `jtt1078` / `teltonika_fmb`。
6. Diagnostic Status filter 能筛选 `unknown`、`alerting`、`connected`、`no_telemetry` 等。
7. 点击正式设备行，抽屉显示设备、资产、telemetry、命令、告警、媒体摘要。
8. 点击未知设备行，抽屉显示身份、first/last seen、seen count、sample payload。
9. 组织范围不越过顶部全局组织范围。
10. Devices、Unknown Devices、Commands、Alerts、Map 既有页面保持可用。

## 非目标确认

- 不新增 Gateway 写库路径。
- 不新增日志中心、APM、Kafka、NATS、OpenTelemetry 等复杂基础设施。
- 不在诊断中心做设备编辑、Claim、告警处置或命令重试。
- 不改变 Gateway “只负责连接、协议解析和标准化输出”的职责边界。
