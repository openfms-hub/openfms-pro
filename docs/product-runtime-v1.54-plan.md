# Product Runtime v1.54 资产指令下发框架 MVP 计划

## 1. 定位

v1.54 是《OpenFMS 资产指令下发框架蓝图 v1》的第一个实施版本。

当前 OpenFMS 已具备资产、设备、组织范围、地图、轨迹、告警、媒体证据和报表中心的基础闭环。下一阶段需要从“查看资产状态”进入“对资产发起低风险远程管控操作”。

本版本只实现首个低风险平台标准命令：

```text
request_location_once
```

该命令用于验证资产指令下发框架，而不是追求一次支持大量 JT/T 808、JT/T 1078 或厂商私有命令。

核心判断：

> v1.54 的价值不是多做几个按钮，而是建立可扩展的 command model、状态机、API、Web 入口和 demo 回执闭环。

本版本建议在主线会话执行，不拆专项 worktree。

原因：

- 需要同时打通 DDL、repository、API、Web 和 demo 验收。
- 命令模型属于平台核心边界，必须与资产、设备、组织 scope、审计和后续协议适配保持一致。
- 本版本只实现一个低风险命令，范围可控。

---

## 2. 目标

v1.54 要回答一个核心问题：

> 用户能否从资产详情页对某个资产发起一次“立即定位”命令，并在 OpenFMS 中看到该命令的创建、下发、回执或超时状态？

具体目标：

1. 以资产为入口发起命令，而不是从协议报文或 gateway 内部入口发起。
2. 通过资产绑定关系选择实际执行设备。
3. 服务端校验资产、设备、组织 scope 和设备能力。
4. 命令状态持久化，可查询、可追踪。
5. P0 支持 `request_location_once` 的 demo 回执闭环。
6. Web 能在资产详情页展示可用命令、发起命令和最近命令历史。
7. 命令创建和状态结果具备审计或可审计事件基础。
8. Docker demo 能支撑人工验收。

---

## 3. 范围

### 3.1 数据模型

做：

- 新增命令相关 DDL：
  - `asset_commands`
  - `asset_command_attempts`
  - `asset_command_responses`
- 命令必须关联：
  - `tenant_id`
  - `asset_id`
  - `device_id`
  - `command_type`
  - `status`
  - `params`
  - `created_by`
  - `created_at`
  - `updated_at`
- attempts 记录每次下发尝试：
  - gateway / protocol / request id / sent_at / status / error。
- responses 记录设备或 demo 回执：
  - protocol response / response payload / received_at / success / failure reason。

不做：

- 不做完整 command template 管理后台。
- 不做批量命令表。
- 不做审批表。
- 不做定时任务表。
- 不做高风险命令安全模型。

### 3.2 命令状态机

做：

P0 状态：

```text
queued
  -> sent
  -> acknowledged
  -> succeeded

queued
  -> sent
  -> timeout

queued
  -> failed
```

允许保留更完整状态枚举：

```text
queued / dispatching / sent / acknowledged / succeeded / failed / timeout / cancelled
```

但 v1.54 只需要跑通最小路径。

不做：

- 不做复杂 retry 策略。
- 不做自动取消。
- 不做长时间后台调度。

### 3.3 首个命令：request_location_once

业务含义：

> 对资产当前绑定的定位能力设备发起“立即定位”请求，用于要求设备尽快上报一次当前位置。

P0 行为：

- Web 在资产详情页显示“立即定位”命令。
- 如果资产只有一个支持定位命令的绑定设备，默认选择该设备。
- 如果资产绑定多个支持该命令的设备，P0 可以要求用户选择设备。
- 如果无可用设备，按钮不可用并显示原因。
- 提交后创建 command。
- P0 可以先由 backend 生成 demo acknowledged/succeeded 回执，或接入已有 gateway/simulator 能力。

协议方向：

- JT/T 808 可映射为位置信息查询。
- P0 不要求完整二进制协议下发成功，但数据模型和 API 必须为真实下发留出 `protocol`、`protocol_command`、`correlation_id` 和 response payload。

不做：

- 不修改位置上报频率。
- 不下发围栏。
- 不发起直播。
- 不做历史视频调阅。
- 不做断油断电。

### 3.4 API

做：

新增或实现以下 API：

| API | 用途 |
|---|---|
| `GET /assets/{id}/commands/available` | 查询该资产当前可用命令 |
| `POST /assets/{id}/commands` | 从资产发起命令 |
| `GET /commands` | 查询命令列表 |
| `GET /commands/{id}` | 查询命令详情 |

P0 可暂缓：

| API | 原因 |
|---|---|
| `POST /commands/{id}/cancel` | v1.54 不做取消闭环 |
| `POST /commands/{id}/retry` | v1.54 不做重试策略 |

创建命令输入：

```json
{
  "command_type": "request_location_once",
  "device_id": "optional-device-id",
  "params": {},
  "client_request_id": "optional-idempotency-key"
}
```

返回建议：

```json
{
  "id": "command-id",
  "asset_id": "asset-id",
  "device_id": "device-id",
  "command_type": "request_location_once",
  "status": "queued",
  "created_at": "2026-07-19T00:00:00Z"
}
```

### 3.5 权限和组织 scope

做：

- 命令必须遵循 tenant 和 organization subtree scope。
- 用户必须能看见目标资产。
- 用户必须能看见或通过目标资产访问执行设备。
- P0 可先复用现有资产读写权限或 admin 权限。
- 预留权限：
  - `command:read`
  - `command:create`

不做：

- 不实现 `command:high_risk`。
- 不做多级审批。
- 不做双人确认。

### 3.6 Command Service

做：

- 校验资产存在且在 scope 内。
- 查询资产当前有效设备绑定。
- 根据设备能力判断是否支持 `request_location_once`。
- 选择执行设备。
- 创建 command。
- 创建 attempt。
- P0 生成 demo response 或调用 gateway dispatch stub。
- 更新状态。

P0 设备能力判断建议：

- 设备协议为 `jtt808`，或设备型号 capability 声明支持定位命令。
- 如果当前能力字段不完整，P0 可先用协议和设备类型兜底，但必须在代码中集中封装，不能散落在 Web。

### 3.7 Gateway 和 Simulator

做：

- P0 可以先实现 backend demo dispatch：
  - command 创建后进入 `sent`。
  - 短时间内生成 `acknowledged` 或 `succeeded` response。
- 如果现有 gateway/simulator 已便于接入，可增加最小 outbound envelope。
- 文档必须明确当前是 demo 回执还是真实协议下发。

不做：

- 不强制在 v1.54 完整实现 gateway TCP 下行。
- 不强制 simulator 真实解析 JT/T 808 位置信息查询。
- 不做 1078 视频下行。

建议：

- v1.54 先以 backend demo dispatch 跑通模型。
- v1.55 再进入 gateway/simulator 真实下行闭环。

原因：

- 先把 command model 和状态机稳定下来。
- 避免 DDL/API/Web/Gateway 同时大改导致调试成本过高。

### 3.8 Web

做：

资产详情页新增“指令”区域：

- 显示可用命令：
  - `request_location_once`
- 显示执行设备：
  - 默认设备，或要求用户选择。
- 显示不可用原因：
  - 无绑定设备。
  - 设备不支持命令。
  - 设备离线或无连接。
  - 当前账号无权限。
- 支持发起命令。
- 显示最近命令历史：
  - 命令类型。
  - 执行设备。
  - 状态。
  - 创建时间。
  - 完成时间。
  - 失败原因。

可选：

- 地图 Marker Popup 增加“立即定位”入口。

v1.54 建议只做资产详情页入口，避免地图页和资产详情页同时改动过大。

不做：

- 不做命令中心完整页面。
- 不做批量命令 UI。
- 不做高风险确认 UI。
- 不做 1078 视频直播 UI。

### 3.9 审计

做：

- 记录命令创建操作。
- 记录命令最终状态或 response 事件。

P0 可以使用：

- 现有 audit logs。
- 或 command event 表。

原则：

- 不能只有前端提示，没有服务端记录。
- 命令参数、目标资产、执行设备和发起人必须可追踪。

---

## 4. 任务拆分

### Task 1：DDL 和 Repository

内容：

- 新增 migrations。
- 新增 command repository。
- 实现：
  - 创建命令。
  - 创建 attempt。
  - 创建 response。
  - 更新状态。
  - 按资产查询命令历史。
  - 按 command id 查询详情。
- 单测覆盖：
  - 创建命令。
  - 状态更新。
  - 资产 scope 查询。
  - 组织子树 scope 查询。

验收：

- migration 可在 Docker PostgreSQL 中全量执行。
- repository 测试通过。

### Task 2：Command Service 和 API

内容：

- 新增 command service。
- 实现 asset command available。
- 实现 create command。
- 实现 command list/detail。
- 接入权限和 scope 校验。
- 实现 `request_location_once` demo dispatch。

验收：

- admin 可对沪A1002 发起 `request_location_once`。
- 不可见资产不能发起命令。
- 无设备或不支持命令时返回稳定错误。
- API 单测通过。

### Task 3：Web 资产详情命令面板

内容：

- 资产详情页新增命令区域。
- 加载可用命令。
- 显示执行设备和不可用原因。
- 发起命令。
- 显示最近命令历史。
- 状态刷新或手动刷新。

验收：

- 进入资产详情能看到“指令”区域。
- 沪A1002 可发起“立即定位”。
- 发起后命令历史出现记录。
- 状态能从 queued/sent 变化到 acknowledged/succeeded 或 timeout。

### Task 4：测试、Docker 和状态文档

内容：

- 更新 `VERSION` 为 `v1.54`。
- 新增 `docs/product-runtime-v1.54-status.md`。
- Web 单测覆盖命令面板。
- Go 针对性测试。
- Docker rebuild backend/frontend。
- 手工验收说明。

验收：

- `go test` 针对 command 相关包通过。
- Web 单测通过。
- Web build 通过。
- Docker `/ready` 通过。
- 手工验收可按文档完成。

---

## 5. P0 验收场景

推荐人工验收：

1. 登录 Web：`admin / admin123`。
2. 确认版本号为 `v1.54`。
3. 进入资产详情页，例如 `沪A1002`。
4. 找到“指令”区域。
5. 确认可用命令中出现“立即定位”。
6. 点击发起命令。
7. 确认命令历史新增一条 `request_location_once`。
8. 确认状态变化：
   - P0 demo dispatch：`queued -> sent -> acknowledged/succeeded`。
   - 如果未接真实 dispatch：稳定显示 `queued` 或 `timeout`，并说明原因。
9. 在命令详情或历史中能看到：
   - 资产。
   - 执行设备。
   - 发起人。
   - 创建时间。
   - 状态。
   - response 或 failure reason。
10. 切换组织 scope 到不可见范围，确认不能对不可见资产发起命令。

---

## 6. 明确不做

v1.54 不做：

- `set_position_report_interval`。
- 电子围栏下发。
- 视频直播。
- 历史视频调阅。
- 抓拍。
- 断油断电。
- 恢复油电。
- 批量命令。
- 定时命令。
- 命令审批。
- 多级确认。
- 完整 command template UI。
- 多协议全覆盖。
- 复杂 gateway 下行队列。

---

## 7. 风险和控制

### 7.1 风险：做成单按钮临时代码

控制：

- command type、状态、attempt、response 必须是通用模型。
- Web 表单可以简单，但 API 和 repository 不能只服务一个按钮。

### 7.2 风险：Gateway 真实下行拖慢版本

控制：

- v1.54 允许 backend demo dispatch。
- 明确 v1.55 再做 gateway/simulator 真实下行。

### 7.3 风险：多设备路由过早复杂

控制：

- P0 单设备自动选择，多设备要求用户选择。
- 不做自动优先级策略。

### 7.4 风险：权限绕过

控制：

- 命令创建必须以资产 scope 为入口。
- 不允许前端直接提交协议 payload。
- 不允许对不可见资产或不可见设备发起命令。

---

## 8. 后续版本建议

| 版本 | 建议主题 |
|---|---|
| v1.55 | Gateway / Simulator 真实 JT/T 808 下行闭环 |
| v1.56 | `set_position_report_interval` 参数设置命令 |
| v1.57 | 命令中心列表、重试、取消和超时治理 |
| v1.58 | JT/T 1078 直播命令 MVP |
| v1.59 | 电子围栏下发和设备侧围栏状态 |

---

## 9. 待确认项

进入开发前建议确认：

1. v1.54 是否接受 backend demo dispatch，而不是强制 gateway 真实下行。
2. `request_location_once` 默认超时时间，例如 30 秒还是 60 秒。
3. 多设备绑定资产时，P0 是否必须手动选择设备。
4. 命令历史是否只放资产详情页，还是同步增加独立 Commands 页面。
5. P0 是否将 command 状态写入现有 audit logs，还是只写 command events。

---

## 10. 结论

v1.54 的重点是建立资产指令下发框架的最小可运行底座。

正确验收标准不是“实现了多少种指令”，而是：

```text
资产入口
  -> 标准命令
  -> 能力判断
  -> 设备选择
  -> command job
  -> attempt
  -> response
  -> 状态机
  -> Web 历史
  -> 审计追踪
```

只要 `request_location_once` 能稳定跑通，后续 JT/T 808 参数设置、JT/T 1078 视频直播、电子围栏下发和高风险车辆控制就有统一扩展路径。
