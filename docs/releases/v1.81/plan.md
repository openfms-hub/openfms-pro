# Product Runtime v1.81 Unknown Device 验收闭环计划

**状态:** Planned  
**建议执行方式:** 主线功能分支或专项 worktree，按实际改动范围决定  
**建议主责:** 主线产品会话统筹；如涉及 Simulator Console 深改，由 `02-网关及模拟器` 专项配合  
**范围:** Simulator Console 模板 / Gateway 接入诊断 / Unknown Device 治理 / Device Claim / 地图与告警可见性 / Demo 验收入口  

## 1. 版本目标

v1.81 的目标是把 v1.80 的 Simulator Console 能力用于验证 OpenFMS 的真实业务闭环：

> 一个未建档 JT/T 808 模拟终端通过 Gateway 上报后，平台应能识别为 Unknown Device；用户可在 OpenFMS Web 中认领该设备，绑定到资产；后续位置、状态、告警和接入诊断应在业务侧持续可见。

本版本重点不是继续增加模拟器 UI 控件，而是把“模拟器 -> Gateway -> Backend -> Unknown Device -> Claim -> Device/Asset -> Map/Alert/Diagnostics”的链路跑稳。

## 2. 背景

v1.80 已完成：

- 独立 Simulator Console。
- 7 类测试模板。
- JT/T 808 注册、鉴权、心跳、定位、报警。
- 终端参数查询/设置模拟。
- 故障注入 P0。
- JT/T 1078 轻量能力模型。
- CSV 路线。

这些能力已经可以模拟多类终端行为，但目前仍需要人工在多个页面之间判断链路是否完整。v1.81 应将最关键的 Unknown Device 治理闭环标准化，避免后续开发只停留在“模拟器能发包”层面。

## 3. 设计原则

- Simulator Console 继续只通过 wire protocol 接入 Gateway。
- OpenFMS 业务侧结果必须通过 Backend ingestion、Unknown Device、Claim、Device、Asset、Telemetry、Alert 等正式链路形成。
- 不允许用测试工具直接写业务表修正结果。
- 不做复杂 UI 大改。
- 不引入 Kafka、NATS 或其它重型中间件。
- v1.81 只做一个稳定、可重复的业务验收闭环；复杂真实厂家兼容进入后续协议专项。

## 4. 实现范围

### 4.1 Unknown Device 模板标准化

确保 Simulator Console 的 Unknown Device 模板满足：

- 使用固定、明确、不与 demo 正式设备冲突的 terminal identity。
- 默认路线和上报间隔确定。
- 默认可触发至少一种报警。
- 在 Console 事件中清楚显示注册、鉴权、定位、ACK 和报警。
- 在文档中说明该身份预期会进入 OpenFMS Unknown Devices。

### 4.2 Unknown Device 业务侧可见性

OpenFMS Web 中 Unknown Devices 页面应能清楚展示：

- protocol。
- raw value / normalized value。
- first seen / last seen。
- seen count。
- sample payload 摘要。
- 最近接入诊断状态。
- 认领入口。

如果当前字段已有但体验不稳定，本版本应修正字段展示、刷新、筛选或空状态，而不是新增复杂功能。

### 4.3 Claim 到 Device 的闭环

Claim 流程应确保：

- 用户可选择或填写设备名称、型号、协议身份、绑定资产。
- Claim 成功后 Unknown Device 不再作为未认领对象重复干扰。
- 新 Device 具备正确的 `device_identities`。
- 绑定到资产后，后续 telemetry 能归属到正式设备与资产。
- 审计日志记录 Claim 操作。

本版本不要求从资产侧新增复杂绑定向导；如已有能力不足，只补最小入口或修复阻断问题。

### 4.4 地图与接入诊断联动

Claim 后再次通过 Simulator Console 上报：

- 接入诊断页应显示正式设备链路。
- 地图应显示绑定资产位置。
- Marker 状态应反映在线、告警或异常位置。
- 资产详情中的设备/位置状态应可查。

本版本只做必要修正，不做地图 UI 大改。

### 4.5 告警与异常样例

通过 Simulator Console 触发：

- SOS。
- 超速。
- 定位故障。
- 异常经纬度。

OpenFMS Web 应至少能在告警、事件或接入诊断中看到对应结果。若业务告警规则不完整，应明确记录当前结果属于事件、告警还是诊断，不用强行伪造成告警。

### 4.6 Demo 验收入口增强

Demo 验收入口可增加一组“Unknown Device 治理闭环”检查项：

- Simulator Console 可访问。
- Unknown template 是否可用。
- Unknown Device 是否出现。
- Claim 是否完成。
- Claim 后正式设备 telemetry 是否继续增长。
- 地图是否出现资产位置。

该入口只作为开发与交付验收入口，不变成普通业务 CRUD 页面。

## 5. 非目标

v1.81 不做：

- 主 Web 大规模 UI 重构。
- 完整 JT/T 808 厂商兼容矩阵。
- 808-2011/2013/2019 golden fixture 全覆盖。
- JT/T 1078 真实媒体流。
- Teltonika Console。
- 压力测试。
- 报表统计。
- 新消息中间件。
- 生产级 Simulator Console 认证权限。

## 6. 数据/API/协议影响

### 6.1 数据

优先复用现有表：

- `unknown_devices`
- `unknown_device_observations`
- `devices`
- `device_identities`
- `asset_device_bindings`
- `telemetry_observations`
- `asset_state_snapshots`
- `ingestion_link_snapshots`
- `audit_logs`

如发现缺口，优先判断是 seed/demo 数据问题、查询问题还是字段缺失。v1.81 不应轻易新增核心表。

### 6.2 API

可能涉及：

- Unknown Device 列表/详情。
- Claim API。
- Device/Asset binding API。
- Ingestion diagnostics API。
- Demo acceptance API。

API 调整必须保持前端契约稳定；新增字段应向后兼容。

### 6.3 协议

协议层不做大改。Simulator Console 继续使用 v1.80 的 JT/T 808 wire protocol 能力。只在确有必要时修复阻断 Unknown/Claim 闭环的身份归一化问题。

## 7. 测试要求

Go 验证必须通过 Docker 执行。

至少包含：

- Unknown Device repository / handler 针对性测试。
- Claim 流程测试。
- Device identity 匹配测试。
- Ingestion diagnostics 对 unknown/formal device 的查询测试。
- Web 相关单测，如 Unknown Devices、Demo Acceptance 或 Map 最小变更。
- `./scripts/test-go.sh -count=1`。
- Web build 或相关 test。
- Docker demo smoke。

如新增 smoke 脚本，命名建议：

```text
scripts/smoke-unknown-device-claim-v1.81.sh
```

脚本可只读查询数据库用于最终断言，但不得让 Simulator Console 运行时代码依赖数据库。

## 8. Docker 更新要求

完成后必须更新 Docker 环境供人工验收。

验收前应确认：

- backend healthy。
- gateway healthy。
- redis healthy。
- timescale healthy。
- frontend running。
- simulator-console running。

如默认模板身份或 seed 数据发生变化，必须写入状态文档。

## 9. 人工验收点

1. 启动 Docker demo 与 Simulator Console。
2. 打开 `http://localhost:8090`。
3. 选择 Unknown Device 模板，生成 1 台设备并连接。
4. 开始上报，确认 Console 中出现注册、鉴权、定位和 ACK。
5. 在 OpenFMS Web 的 Unknown Devices 中看到该设备。
6. 打开 Unknown Device 详情，确认 protocol、identity、sample payload、seen count 和最近时间。
7. 执行 Claim，选择设备型号并绑定到一个资产。
8. Claim 成功后再次从 Simulator Console 上报。
9. 在接入诊断中看到正式设备链路。
10. 在地图或资产详情中看到绑定资产位置。
11. 触发 SOS/超速/定位故障，确认业务侧可见。
12. 查看 Audit Logs，确认 Claim 或绑定操作有记录。
13. 停止上报或断开连接，确认诊断状态能体现链路变化。

## 10. 完成定义

v1.81 完成时应满足：

- Unknown Device 到 Claim 到正式设备/资产位置可见的闭环可重复。
- 自动化测试覆盖关键路径。
- Docker 环境已更新。
- 人工验收点可执行。
- 状态文档记录实际实现、测试结果、访问方式和限制。
- 不破坏 Simulator Console 的独立工具边界。

