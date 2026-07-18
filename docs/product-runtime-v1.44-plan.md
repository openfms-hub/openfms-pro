# Product Runtime v1.44 接入治理 Demo 闭环计划

## 1. 定位

v1.44 是《OpenFMS 商用车队运营闭环 v1 规划》的第二个实施版本。

v1.43 已把地图页收敛为实时运营入口。v1.44 不继续扩展地图 UI，而是证明 OpenFMS 可以通过协议接入真实设备或模拟设备，并把设备身份、未知设备治理、设备建档、资产绑定、位置上报和资产状态串成一条可验收链路。

本版本采用“主线会话定义验收 + 专项 worktree 处理网关/模拟器增强”的方式。

## 2. 目标

v1.44 要回答一个核心问题：

> 一个通过协议接入的设备，如何从 wire identity 进入 OpenFMS 的设备治理和资产业务链路？

具体目标：

1. 明确一个默认 JT/T 808 demo 终端身份，作为接入治理验收主链。
2. 模拟器只通过网关协议接入，不直接写数据库、Redis 或业务 API。
3. 已知设备上报位置后，能更新 telemetry、资产当前位置和历史轨迹。
4. 未知设备上报后，能进入 Unknown Devices 治理列表。
5. Unknown Device Claim 后，能形成正式设备身份。
6. 正式设备可绑定资产。
7. 绑定资产后再次上报，能驱动资产当前位置和轨迹。
8. Web 只做必要入口和反馈，不把 Unknown Devices、Devices、Map 做成复杂大页面。

## 3. 设计原则

### 3.1 克制 UI

v1.43 出现过资产列表过度承载信息的问题。v1.44 必须避免同类问题。

默认规则：

- 列表只做查找、筛选、选择和主操作。
- 复杂上下文放到详情页、详情抽屉、Claim 弹窗或验收文档中。
- 不在 Unknown Devices 列表行、Devices 列表行、Map 资产列表行堆叠过多入口。
- 只有接入治理链路中必须执行的动作才放进当前版本。
- “看起来有用”的 UI 增强必须先讨论，不直接实现。

### 3.2 资产是业务主体，设备是数据来源

设备上报数据后，最终业务视角仍是资产。

本版本不处理多设备可信源仲裁，但必须保持：

- telemetry 保留 source device / observed identity。
- 地图、轨迹和资产状态按 `asset_id` 聚合。
- 一个资产绑定多个设备时，不在运营视图中重复生成多个资产。

### 3.3 网关不承担业务归属判断

网关只负责：

- 连接。
- 协议解析。
- observed identity 提取。
- canonical event 输出。

设备是否已登记、是否绑定资产、是否进入 unknown device、是否更新资产状态，由 backend ingestion 和业务数据模型处理。

## 4. 主链流程

```mermaid
flowchart LR
  A["Simulator JT/T 808"] --> B["Gateway"]
  B --> C["Protocol decode"]
  C --> D["Canonical telemetry event"]
  D --> E["Backend ingestion"]
  E --> F{"Identity matched?"}
  F -- "known" --> G["Device"]
  F -- "unknown" --> H["Unknown Device"]
  H --> I["Claim as Device"]
  I --> J["Device Identity"]
  J --> K["Bind Asset"]
  G --> K
  K --> L["Telemetry Observation"]
  L --> M["Asset State Snapshot"]
  M --> N["Map / Track"]
```

## 5. 会话与 Worktree 分工

| 工作项 | 执行位置 | 原因 |
| --- | --- | --- |
| v1.44 总体计划和验收标准 | 主线会话 | 涉及产品闭环和验收边界 |
| Web 小范围收口 | 主线会话 | 只允许必要的入口、提示和验收反馈 |
| Unknown Device / Device 页面轻量调整 | 主线会话 | 当前功能已有基础，不做大重构 |
| 模拟器场景增强 | 专项 worktree 优先 | 协议、场景和 smoke 更适合隔离开发 |
| 网关解析或 ingestion 修正 | 专项 worktree 优先，主线审核 | 涉及协议和接入边界 |
| 数据库重大结构变更 | 暂不作为 v1.44 主目标 | 当前应优先用已有模型串闭环 |
| UI 框架或页面大改 | 不做 | 与接入治理目标无关 |

## 6. 范围

### 6.1 做

- 固定 v1.44 demo 接入身份和资产绑定目标。
- 明确已知设备链路：
  - 模拟器上报。
  - 网关解析。
  - backend ingestion。
  - telemetry 写入。
  - asset state 更新。
  - 地图和轨迹可见。
- 明确未知设备链路：
  - 固定未知终端上报。
  - Unknown Devices 中 seen count 增加。
  - Claim 成新设备。
  - 新设备具备 identity。
  - 新设备可绑定资产。
- 增加必要验收脚本或文档，让人工验收不依赖猜测。
- 版本号更新为 `v1.44`。
- Docker 验证路径必须完整。

### 6.2 不做

- 不一次支持所有协议。
- 不新增 Kafka、NATS 等复杂基础设施。
- 不做高并发性能目标。
- 不做完整设备生命周期工作流。
- 不做复杂多设备融合仲裁。
- 不做地图页继续扩展。
- 不做 Unknown Devices / Devices 页面大规模 UI 重构。
- 不做 JT/T 1078 媒体入库或视频播放。
- 不做 Teltonika 主验收链。

## 7. 任务拆分

### Task 1：接入治理验收链确认

执行位置：主线会话。

内容：

- 明确 v1.44 主验收协议：JT/T 808。
- 明确 demo 已知设备身份。
- 明确 demo 未知设备身份。
- 明确目标资产，例如现有 demo 资产 `沪A1002` 或新增清晰命名的验收资产。
- 明确验收账号和组织范围。
- 明确哪些数据由 seed 提供，哪些数据由模拟器运行产生。

输出：

- 更新本计划文档或新增状态文档。
- 明确命令级验收路径。

### Task 2：已知设备上报到资产状态闭环

执行位置：主线会话为主；如发现 gateway / ingestion 问题，拆专项 worktree。

内容：

- 使用 simulator JT/T 808 已知身份上报位置。
- 验证 telemetry_observations 增量。
- 验证 asset_state_snapshots 更新。
- 验证 Web 地图可见。
- 验证历史轨迹可查询。

不做：

- 不新增复杂位置融合规则。
- 不引入新地图交互。

### Task 3：未知设备治理闭环

执行位置：主线会话为主；如 simulator 未知身份场景不足，拆专项 worktree。

内容：

- 使用固定未知 JT/T 808 身份上报。
- 验证 Unknown Devices 列表出现或 seen count 增加。
- 通过 Web Claim as New Device。
- 确认新设备具备 protocol identity。
- Claim 成功后进入设备详情。

UI 约束：

- Claim 弹窗只保留必要字段。
- 不在列表行增加复杂说明。
- 错误信息必须明确，不出现“点击无反应”。

### Task 4：Claim 后设备绑定资产并重新上报

执行位置：主线会话为主。

内容：

- 将 Claim 后设备绑定到目标资产。
- 再运行模拟器上报。
- 验证新设备数据能进入资产 telemetry / track。
- 验证地图资产仍只出现一次。

不做：

- 不实现多设备可信源仲裁。
- 不因为同一资产多个设备上报而在地图重复展示资产。

### Task 5：验收脚本、Docker 与状态文档

执行位置：主线会话。

内容：

- 更新 `VERSION` 为 `v1.44`。
- 更新或新增 smoke 脚本，仅覆盖必要验收链。
- 更新 E2E 或补充轻量 API 验证。
- Docker rebuild。
- 新增 `product-runtime-v1.44-status.md`。

建议验证：

```bash
docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway frontend
docker compose -f deploy/docker-compose.yml --profile simulator-smoke run --rm simulator-smoke-jtt808
./scripts/smoke-simulator-v1.sh
curl -fsS http://localhost:8080/ready
```

Go 测试继续通过 Docker 执行，不依赖本地 Go 环境。

## 8. 手动验收清单

1. 登录 Web，确认版本号为 `v1.44`。
2. 进入地图页，确认当前 demo 资产位置可见。
3. 运行 JT/T 808 simulator smoke。
4. 回到地图页，确认资产位置或最后上报状态更新。
5. 进入历史轨迹，确认目标资产有新增轨迹点。
6. 进入 Unknown Devices，确认固定未知身份出现或 seen count 增加。
7. 点击 Claim，作为新设备认领。
8. Claim 表单只展示必要字段，保存失败时必须显示明确错误。
9. Claim 成功后进入设备详情。
10. 确认设备详情中存在协议身份。
11. 将该设备绑定到目标资产。
12. 再运行 simulator 上报。
13. 确认资产地图仍只显示一个资产 marker。
14. 确认轨迹仍按资产聚合，而不是按设备重复分裂。

## 9. 风险与处理

| 风险 | 处理 |
| --- | --- |
| 当前 simulator smoke 已能验证 telemetry 增量，但 Web 人工路径不够直观 | 补验收文档和必要入口，不大改 UI |
| 已知身份、未知身份和 seed 数据命名不够清晰 | v1.44 先固定验收身份和目标资产 |
| Claim 后立即重新上报可能受身份匹配或缓存影响 | 用脚本或明确步骤验证 ingestion 行为 |
| 设备绑定资产后同一资产多个设备上报 | 地图继续按资产唯一展示，不做融合仲裁 |
| 网关或 ingestion 需要修正 | 拆专项 worktree，主线只审核边界和合并 |

## 10. 后续衔接

v1.44 完成后，v1.45 再进入告警事件业务闭环。

v1.45 应在 v1.44 的真实接入链路基础上，选择一个可复现告警类型，例如超速或离线，把“设备上报 -> event/alert -> 告警处置”串起来。
