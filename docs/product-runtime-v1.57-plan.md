# Product Runtime v1.57 命令中心 MVP 计划

## 1. 版本定位

v1.57 的目标是建立 OpenFMS 的“命令中心 MVP”，把 v1.54 到 v1.56 已实现的资产指令能力，从资产详情页的局部能力，整理成一个可运营、可排查、可审计的统一工作台。

当前已经有两个真实可验证命令：

```text
request_location_once
set_position_report_interval
```

v1.57 不新增第三个设备指令。它的重点是让用户和开发者能清楚回答：

- 最近下发了哪些命令？
- 是对哪个资产、哪个设备下发的？
- 参数是什么？
- 当前状态是什么？
- 是 Gateway 下发成功，还是失败？
- 失败原因是什么？
- Gateway / Simulator / 设备回执记录在哪里？
- 这条命令是否有对应审计日志？

## 2. 为什么先做命令中心

v1.55 和 v1.56 已经证明下行链路可跑通，但验收主要依赖：

- 资产详情页命令历史。
- Gateway 容器日志。
- Simulator 容器日志。
- API smoke。

这对开发验证足够，但对实际产品不够。真实企业用户和运维人员需要一个统一入口排查命令执行情况，否则后续继续增加视频、围栏、参数设置、批量命令时，问题会变得不可控。

命令中心的价值是：

- 把所有命令历史集中展示。
- 把参数、状态、回执、失败原因结构化展示。
- 为后续 retry、cancel、timeout、审批和批量任务预留产品入口。
- 减少每个资产详情页承担过多运维排查职责。

## 3. 本版本要做

### 3.1 Web：新增命令中心页面

新增一个独立页面，例如：

```text
/commands
```

导航建议放在“运营”或“系统运营”相关分组下，中文显示为：

```text
命令中心
```

页面采用现有 Resource Workspace 风格，不做新的 UI 框架。

核心列表字段：

| 字段 | 说明 |
|---|---|
| 命令类型 | `request_location_once` / `set_position_report_interval` |
| 状态 | `queued` / `dispatching` / `succeeded` / `failed` 等 |
| 资产 | 资产名称、车牌或编码 |
| 执行设备 | 设备名称、平台设备 ID |
| 协议身份 | `protocol_device_id` |
| 协议 | `jtt808` 等 |
| 协议命令 | `jtt808.position_query` / `jtt808.set_position_report_interval` |
| 参数 | 例如 `interval_seconds=30` |
| 失败原因 | 无失败时显示 `-` |
| 创建时间 | 命令创建时间 |
| 完成时间 | 有完成时间时显示 |

### 3.2 Web：筛选与分页

命令中心应遵循 v1.15 之后统一筛选体验：

- 用户输入筛选项时不立即请求。
- 点击 `Apply Filters` 后请求。
- 点击 `Reset Filters` 后恢复默认。
- 支持 Page Size，包含 `10`。

P0 筛选项：

- 命令类型。
- 状态。
- 资产关键字或资产 ID。
- 设备关键字或设备 ID。
- 时间范围。

如果后端暂不支持关键字查询，P0 可以先支持已有 API 参数，文档标注后续补齐。

### 3.3 Web：命令详情抽屉

点击列表中的命令，右侧打开详情抽屉。

详情内容：

- 基本信息：
  - 命令 ID。
  - 命令类型。
  - 状态。
  - 租户。
  - 资产。
  - 设备。
  - 协议身份。
- 参数：
  - JSON 格式展示。
  - 对 `set_position_report_interval` 显示友好摘要。
- 协议上下文：
  - `protocol`
  - `protocol_command`
  - `correlation_id`
- Attempts：
  - attempt no。
  - gateway id。
  - status。
  - request payload。
  - sent at。
  - error message。
- Responses：
  - response type。
  - status。
  - success。
  - response payload。
  - failure reason。
  - received at。
- 审计入口：
  - 跳转到 Audit Logs，并带上 `resource_type=asset_command` 和 `resource_id`。

### 3.4 Backend：补足命令列表契约

优先复用现有接口：

```text
GET /api/commands
GET /api/commands/{id}
```

需要确认或补足：

- 命令列表返回分页信息。
- 命令列表返回足够的资产、设备、协议身份、参数、失败原因字段。
- 命令详情返回 attempts 和 responses。
- 过滤参数与 Web 一致。

如当前 API 已满足，则只做前端接入和小范围字段修正。

### 3.5 Backend：失败原因展示规范

v1.57 不实现完整 timeout/retry，但要先把失败原因展示规范统一：

- `command.unavailable`：当前资产没有可执行设备。
- `device not connected`：Gateway 当前没有在线连接。
- `unsupported command type`：Gateway 或协议适配器不支持该命令。
- `encode command`：协议编码失败。
- `publish command response failed`：Gateway 回传响应失败。

Web 不需要把所有错误翻译成复杂业务话术，但要避免只显示 `Command operation failed`。

## 4. 本版本不做

- 不新增第三个指令。
- 不做批量命令。
- 不做自动重试。
- 不做取消命令。
- 不做离线可靠队列 / outbox。
- 不做审批流。
- 不做完整命令模板管理。
- 不做设备参数配置中心。
- 不做 JT/T 1078 视频直播命令。
- 不做电子围栏下发。

## 5. 页面关系

```mermaid
flowchart LR
  A["资产详情页"] --> B["创建资产命令"]
  C["地图资产弹窗"] --> A
  B --> D["asset_commands"]
  D --> E["命令中心列表"]
  E --> F["命令详情抽屉"]
  F --> G["Attempts"]
  F --> H["Responses"]
  F --> I["Audit Logs"]
```

资产详情页仍保留快速操作入口；命令中心负责全局查询、排查和复盘。

## 6. 数据与 API 原则

### 6.1 资产仍是业务入口

命令中心不是为了让用户绕过资产直接操作设备。它主要用于查询和排查。

创建命令仍优先从：

- 资产详情页。
- 地图资产弹窗。
- 告警详情上下文。

发起。

### 6.2 设备仍是执行载体

命令中心可以显示设备信息，但不把设备变成主要业务对象。

列表中必须同时展示：

- 资产。
- 执行设备。
- 协议身份。

这样才能体现 OpenFMS 的基本原则：资产是业务主体，设备是数据来源和执行载体。

### 6.3 状态语义必须保持诚实

v1.57 仍不把 `succeeded` 包装成“设备业务执行完全成功”。

页面上可以显示说明：

```text
succeeded 表示 Gateway 已成功写入下行报文；终端执行、生效和 telemetry 变化可能属于后续阶段。
```

该说明建议出现在命令详情抽屉中，不需要在列表中占用空间。

## 7. 验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.57`。
2. 登录 `admin / admin123`。
3. 导航中可以进入“命令中心”。
4. 命令列表能看到历史的：
   - `request_location_once`
   - `set_position_report_interval`
5. 列表支持分页和 Page Size `10`。
6. 按命令类型筛选有效。
7. 按状态筛选有效。
8. 点击一条命令后打开详情抽屉。
9. 详情抽屉能看到参数、协议身份、attempts、responses、失败原因。
10. 从详情抽屉可以跳转到对应 Audit Logs。
11. 从资产详情页下发新命令后，命令中心刷新后能看到新记录。
12. 如果命令失败，列表和详情能显示明确失败原因。

## 8. 实施顺序

1. 检查现有 `GET /api/commands` 和 `GET /api/commands/{id}` 返回字段。
2. 必要时补足 backend filter 和 response 字段。
3. 新增 Web 命令中心页面。
4. 接入统一分页、筛选和 Resource Workspace 交互。
5. 实现详情抽屉。
6. 补充 i18n 文案。
7. 更新 `VERSION` 到 `v1.57`。
8. 输出 v1.57 status 文档。
9. 运行 Go 测试、前端构建、Docker demo smoke。

## 9. 后续版本建议

- v1.58：命令 timeout、失败原因规范、手动 retry / cancel。
- v1.59：JT/T 1078 `start_live_video` 直播指令 MVP。
- v1.60：电子围栏下发最小闭环。
- v1.61：设备参数配置中心的只读/编辑框架。
