# Product Runtime v1.70 设备接入诊断中心 MVP 计划

**状态:** Implemented  
**范围:** Gateway / Simulator / Backend / Web 的设备接入联调可观测性  
**文档位置:** `docs/releases/v1.70/plan.md`  

## 1. 版本目标

v1.70 的目标是建立一个面向真实设备联调的“设备接入诊断中心 MVP”。

它要回答现场联调时最常见的几个问题：

- 设备有没有连上 Gateway？
- 设备用的是什么协议、什么上报身份？
- 平台是否识别成正式设备，还是进入 Unknown Devices？
- 最近有没有位置、告警、媒体或命令交互？
- 如果数据没有出现在地图/告警/命令中心，问题大概卡在哪一层？

v1.70 不是做完整监控平台，也不是引入日志系统、APM 或消息中间件。它是一个面向 OpenFMS MVP 到真实设备联调阶段的轻量诊断工作台。

## 2. 背景

OpenFMS 当前已经完成：

- Gateway 支持 JT/T 808、JT/T 1078、Teltonika FMB 基础接入。
- Simulator 可按真实协议接入 Gateway，并触发位置、命令、视频会话占位、告警。
- v1.61 已在设备详情中加入 diagnostics 摘要。
- v1.69 已打通协议报警到 event / alert / map / detail 的闭环。
- Web 已有 Devices、Unknown Devices、Commands、Alerts、Map 等独立页面。

但真实设备联调时，用户仍需要在多个页面和 Docker logs 之间来回切换。v1.70 应把这些碎片化信息组织成一个统一入口，降低联调成本。

## 3. 产品定位

新增页面建议命名：

- 中文：`接入诊断`
- 英文：`Ingestion Diagnostics`
- 路由：`/ingestion-diagnostics`

导航建议放在“命令中心 / 地图设置 / 审计日志”附近，属于运维和联调工具，不属于普通车队运营高频页面。

页面关注对象不是资产，而是“设备接入链路”。核心视角如下：

```mermaid
flowchart LR
  A["设备 / 模拟器"] --> B["Gateway 会话"]
  B --> C["协议身份"]
  C --> D{"平台识别"}
  D -->|已登记| E["Device"]
  D -->|未登记| F["Unknown Device"]
  E --> G["Telemetry / State"]
  E --> H["Commands"]
  E --> I["Alerts"]
  E --> J["Media / 1078"]
```

## 4. 设计原则

### 4.1 诊断中心不替代业务页面

诊断中心只提供“链路状态、最近上下文、跳转入口”。资产管理、设备建档、告警处置、命令详情、Unknown Claim 仍由各自业务页面负责。

### 4.2 先复用现有数据，不新增复杂存储

P0 优先聚合现有表和 Redis 派生状态：

- `devices`
- `device_identities`
- `device_state_snapshots`
- `telemetry_observations`
- `unknown_devices`
- `asset_commands`
- `alerts`
- `media_channels`
- `live_stream_sessions`

如必须补字段，优先补轻量字段或 API 聚合，不做新的链路追踪系统。

### 4.3 诊断结论要可解释

页面应给出清晰状态，不只堆字段。例如：

- `connected`：Gateway 最近看到在线状态。
- `identified`：协议身份能匹配正式设备。
- `unknown`：协议身份进入 Unknown Devices。
- `no_telemetry`：有设备档案但暂无 telemetry。
- `stale`：最后上报已超过新鲜度阈值。
- `command_failed`：最近命令失败，显示 failure reason。

### 4.4 不让 Gateway 承担业务判断

Gateway 仍只负责连接、协议解析和标准化输出。诊断中心看到的资产、告警、命令、Unknown 状态，由 backend 聚合生成。

### 4.5 面向真实设备联调，而不是炫技

不引入 Kafka、NATS、APM、OpenTelemetry、Loki、Prometheus 等新依赖。后续如果需要可扩展，但 v1.70 不把它们作为默认架构。

## 5. 实现范围

### 5.1 Backend 诊断聚合 API

新增一个只读 API：

```text
GET /ingestion-diagnostics
```

权限建议：

- P0：复用 `device:read`。
- 后续可细分为 `ingestion:read` 或 `diagnostics:read`。

查询参数建议：

| 参数 | 说明 |
| --- | --- |
| `keyword` | 搜索设备名、设备编码、协议身份、Unknown identity |
| `protocol` | `jtt808` / `jtt1078` / `teltonika_fmb` 等 |
| `status` | `connected` / `identified` / `unknown` / `stale` / `no_telemetry` / `command_failed` |
| `organization_id` | 当前全局组织范围内的子组织筛选 |
| `page` / `page_size` | 标准分页参数 |
| `sort` | `last_seen_at:desc` 等安全排序白名单 |

响应建议：

```json
{
  "items": [
    {
      "kind": "device",
      "device_id": "device-uuid",
      "device_name": "沪A1002 主定位器",
      "asset_id": "asset-uuid",
      "asset_name": "沪A1002",
      "protocol": "jtt808",
      "protocol_identity": "13800001002",
      "identity_type": "phone",
      "connection_status": "online",
      "diagnostic_status": "identified",
      "last_seen_at": "2026-07-21T10:30:00+08:00",
      "last_telemetry_at": "2026-07-21T10:29:58+08:00",
      "last_received_at": "2026-07-21T10:30:00+08:00",
      "last_command_type": "set_position_report_interval",
      "last_command_status": "succeeded",
      "last_alert_type": "overspeed",
      "open_alert_count": 2,
      "media_channel_count": 4,
      "links": {
        "device": "/devices/device-uuid",
        "asset": "/assets/asset-uuid",
        "alerts": "/alerts?device_id=device-uuid",
        "commands": "/commands?device_id=device-uuid"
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

Unknown Device 行建议：

```json
{
  "kind": "unknown_device",
  "unknown_device_id": "unknown-uuid",
  "protocol": "jtt808",
  "protocol_identity": "13999990001",
  "identity_type": "phone",
  "connection_status": "observed",
  "diagnostic_status": "unknown",
  "first_seen_at": "...",
  "last_seen_at": "...",
  "seen_count": 3,
  "links": {
    "unknown_device": "/unknown-devices?keyword=13999990001"
  }
}
```

### 5.2 Web 接入诊断 Resource Workspace

新增 `/ingestion-diagnostics` 页面，采用现有 Resource Workspace 模式。

列表字段建议：

- 类型：Device / Unknown Device。
- 设备或身份。
- 资产。
- 协议。
- 协议身份。
- 连接状态。
- 诊断状态。
- 最近连接/观测。
- 最近 telemetry。
- 最近命令。
- 未关闭告警。
- 操作入口。

Filter 建议：

- Keyword。
- Protocol。
- Diagnostic Status。
- Page Size。

如果页面使用左/右组织树 dock，则 Filter 区域不重复放 Organization。

### 5.3 诊断详情抽屉

点击行后打开详情抽屉。

Device 详情抽屉显示：

- 基础识别：平台设备 ID、名称、协议、协议身份、身份类型。
- 绑定上下文：资产、组织。
- 时序上下文：last seen、last telemetry、last received、数据年龄、数据延迟。
- 最近命令：类型、状态、失败原因、命令中心入口。
- 最近告警：类型、状态、告警中心入口。
- 媒体上下文：media channel count、最近 live stream session 状态。

Unknown Device 详情抽屉显示：

- protocol、identity type、raw value、normalized value。
- first seen、last seen、seen count。
- sample payload 摘要。
- Claim / Ignore / Block 跳转入口。

抽屉只做摘要和跳转，不在本版本实现复杂编辑。

### 5.4 诊断状态规则

P0 诊断状态按简单规则计算：

| 状态 | 规则 |
| --- | --- |
| `unknown` | 来自 `unknown_devices`，尚未 claim |
| `identified` | 有正式 `device`，且身份可用 |
| `connected` | 最近 `device_state_snapshots.online_status = online` |
| `stale` | 有 telemetry，但超过系统新鲜度阈值 |
| `no_telemetry` | 有设备和身份，但没有 telemetry |
| `command_failed` | 最近命令状态为 failed |
| `alerting` | 未关闭告警数大于 0 |

排序优先级建议：

```text
command_failed > unknown > alerting > stale > no_telemetry > connected > identified
```

如果一个设备同时满足多个状态，列表展示最高优先级状态，详情抽屉展示所有上下文。

### 5.5 与现有页面的关系

| 页面 | v1.70 关系 |
| --- | --- |
| Devices | 继续负责设备档案、身份、组件、通道、绑定 |
| Unknown Devices | 继续负责 Claim / Ignore / Block |
| Commands | 继续负责命令详情和状态 |
| Alerts | 继续负责告警处置 |
| Map | 继续负责资产位置展示 |
| Ingestion Diagnostics | 聚合联调状态和跳转入口 |

## 6. 非目标

v1.70 不做：

- 新增 Gateway 数据库写入路径。
- 完整日志中心。
- APM / tracing / metrics 平台。
- 多协议插件市场。
- 设备协议报文重放工具。
- 大规模监控告警规则。
- Web 大规模 UI 重构。
- 自动修复设备绑定或自动 Claim。
- 真实视频播放增强。

## 7. 数据 / API / 协议影响

### 7.1 数据模型

P0 不新增核心业务表。优先通过 repository 聚合现有数据。

如发现必须持久化 Gateway session history，应另开蓝图或后续版本，不在 v1.70 强行加入。

### 7.2 API Contract

需要在 `docs/api-contract-v1.md` 增加 `Ingestion Diagnostics` 小节，定义：

- `GET /ingestion-diagnostics`
- 查询参数
- 响应字段
- scope 和权限语义

### 7.3 协议层

协议层不新增业务语义。只要求保持：

- protocol。
- observed identity。
- normalized telemetry。
- alarm hint。
- media/session hint。
- command result/failure。

## 8. 实施任务拆分

### Task 1：Backend 聚合设计与 API

- 定义 `IngestionDiagnosticItem` repository/service 类型。
- 聚合正式 devices 和 unknown devices。
- 支持 keyword、protocol、status、organization scope、分页、排序。
- 返回标准 `items + pagination`。

### Task 2：Web Resource Workspace 页面

- 新增 `/ingestion-diagnostics` 路由。
- 新增导航入口。
- 使用现有 Resource Workspace 组件。
- 实现列表、筛选、分页、空态、错误态。

### Task 3：诊断详情抽屉

- Device 行显示身份、资产、遥测、命令、告警、媒体摘要。
- Unknown 行显示 unknown identity、观测次数、治理入口。
- 详情只读，提供跳转。

### Task 4：状态规则与测试

- 实现诊断状态计算。
- 覆盖 `unknown`、`no_telemetry`、`stale`、`command_failed`、`alerting`、`connected`。
- Go repository/handler 测试。
- Web 页面测试。

### Task 5：文档与 Docker 验证

- 更新 `VERSION` 为 `v1.70`。
- 更新 `docs/api-contract-v1.md`。
- 创建 `docs/releases/v1.70/status.md`。
- Docker demo 重建。
- 使用 simulator 验证设备和 unknown device 均进入诊断中心。

## 9. 测试要求

### Go

- Repository 聚合测试。
- Handler/API response 测试。
- Scope 测试：组织范围外的设备/资产不返回；tenant scope 可见当前租户内正式设备和 unknown devices。
- `go test ./internal/...` 通过。

### Web

- 页面渲染测试。
- Filter / Page Size / Pagination 测试。
- Device 行抽屉测试。
- Unknown Device 行抽屉测试。
- 跳转链接测试。
- `npm run test:unit -- IngestionDiagnostics` 或相关测试通过。
- `npm run build` 通过。

### Docker

- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `curl -fsS http://localhost:8080/ready`
- 登录 `admin / admin123`。
- 打开 `/ingestion-diagnostics` 验证正式设备和 unknown device。

## 10. 人工验收点

1. Web 左上角版本显示 `v1.70`。
2. 左侧导航出现“接入诊断 / Ingestion Diagnostics”。
3. 页面能看到至少一个正式设备诊断行，例如沪A1002 相关设备。
4. 页面能看到至少一个 Unknown Device 诊断行。
5. Protocol filter 可筛选 `jtt808` / `jtt1078` 等。
6. Diagnostic Status filter 可筛选 unknown、alerting、connected、no telemetry 等状态。
7. 点击正式设备行，抽屉显示设备身份、资产、最近 telemetry、最近命令、未关闭告警等摘要。
8. 点击 Unknown Device 行，抽屉显示 raw/normalized identity、first/last seen、seen count，并能跳转治理入口。
9. 页面组织范围遵守顶部全局组织范围；无有效 scope 时业务资源不可见。
10. 不影响 Devices、Unknown Devices、Commands、Alerts、Map 的既有功能。

## 11. 风险与处理

| 风险 | 处理 |
| --- | --- |
| 诊断中心变成新 CRUD 页面 | 只读聚合和跳转，不做编辑 |
| 与 Devices diagnostics 重复 | Devices 保留单设备局部诊断；v1.70 提供全局联调列表 |
| 状态规则过复杂 | P0 使用可解释的简单优先级 |
| Gateway session 历史不足 | P0 用 `device_state_snapshots` 和 latest telemetry；历史链路追踪后续再做 |
| Unknown 与正式设备混合查询复杂 | 返回统一 item，但保留 `kind` 区分 |
| UI 过度设计 | 采用 Resource Workspace，不做大视觉重构 |

## 12. 后续版本衔接

- v1.71：Unknown Device 到正式设备/资产运营闭环增强。
- v1.72：系统配置中心第一阶段。
- v1.73：真实业务 Demo 场景打磨。
- v1.74+：如真实设备联调需要，再考虑 Gateway session history、raw message replay、协议诊断详情。
