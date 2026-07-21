# Product Runtime v1.71 接入诊断到设备治理闭环计划

**状态:** Implemented  
**范围:** Backend / Web / API Contract / Demo 验证  
**文档位置:** `docs/releases/v1.71/plan.md`

## 1. 版本目标

v1.71 的目标是把 v1.70 的“看见接入问题”推进到“可操作地完成治理”。

v1.70 已经新增“接入诊断中心”，能统一看到正式设备、Unknown Devices、协议身份、最近 telemetry、最近命令、告警和媒体上下文。但现场联调时，用户看到问题后，还需要明确下一步该做什么：

- Unknown Device 应如何认领为正式设备？
- 已认领设备是否绑定到了正确资产？
- 设备身份、型号、协议、能力模板是否完整？
- 治理完成后，是否能回到诊断中心确认状态变化？

v1.71 不做复杂自动修复，也不新增协议能力。它要打通“诊断发现 -> 治理动作 -> 复查确认”的最短路径。

## 2. 背景

OpenFMS 当前已经具备：

- `Unknown Devices` 页面：支持 Claim / Ignore / Block。
- `Devices` 页面：支持设备建档、型号选择、身份、资产绑定。
- `Ingestion Diagnostics` 页面：聚合显示正式设备与未知设备接入状态。
- `Asset Detail`：可以查看绑定设备和发起命令。

但这些能力之间仍偏分散。真实设备联调时，最常见的工作流不是“管理设备列表”，而是：

```mermaid
flowchart LR
  A["接入诊断发现 unknown"] --> B["确认协议身份"]
  B --> C["认领为新设备或已有设备"]
  C --> D["补全型号 / 协议 / 设备身份"]
  D --> E["绑定资产"]
  E --> F["返回接入诊断复查"]
```

v1.71 应围绕这个工作流做小而完整的闭环。

## 3. 产品定位

v1.71 是“设备接入治理闭环 MVP”，不是新的设备 CMDB。

核心用户是：

- 现场联调工程师。
- 平台运维人员。
- 设备接入实施人员。

核心场景是：

- 新设备或模拟器第一次接入。
- 协议身份尚未登记，进入 Unknown Devices。
- 运维人员需要快速完成设备建档和资产绑定。
- 完成后回到诊断中心确认它已变成正式设备、能看到 telemetry 或状态。

## 4. 设计原则

### 4.1 诊断中心只做入口，不承载复杂编辑

`/ingestion-diagnostics` 可以提供“治理入口”和“建议动作”，但不在诊断中心直接塞入完整 Claim 表单。复杂表单仍由 Unknown Devices / Devices 页面承担。

### 4.2 Unknown Claim 必须围绕真实接入身份

Claim 过程必须保留协议、identity_type、raw_value、normalized_value 的来源关系。不能为了快速建档而丢失原始接入身份。

### 4.3 资产绑定是设备治理的一部分，但不是必选

有些设备先建档，后绑定资产；有些现场场景会边认领边绑定。v1.71 支持推荐路径，但不强制所有 Claim 必须绑定资产。

### 4.4 治理结果要可复查

完成 Claim / Bind 后，应能一键返回接入诊断中心，并通过 keyword 或身份值快速复查。

### 4.5 不做自动化魔法

v1.71 不做自动 Claim、自动绑定、自动推断车型或设备型号。系统可以给出建议，但最终由用户确认。

## 5. 实现范围

### 5.1 Ingestion Diagnostics 增强治理入口

在接入诊断详情抽屉中增加更明确的“下一步动作”区域：

| 状态 | 建议动作 |
| --- | --- |
| `unknown` | 跳转 Unknown Device Claim |
| `no_telemetry` | 跳转设备详情检查身份 / 型号 / 绑定 |
| `stale` | 跳转命令中心或资产详情执行立即定位 |
| `command_failed` | 跳转命令详情查看失败原因 |
| `alerting` | 跳转告警列表 |
| `connected` / `identified` | 可跳转设备或资产详情复核 |

P0 不在诊断中心直接执行写操作。

### 5.2 Unknown Device Claim 回跳与上下文保持

增强 Unknown Device 治理页面：

- 从诊断中心进入时，保留 `return_to=/ingestion-diagnostics`。
- Claim 成功后提供“返回接入诊断复查”入口。
- 回到诊断中心时自动带上 keyword，例如协议身份值。
- Claim 表单继续显示 protocol、identity_type、raw_value，但只读展示，避免误改源身份。

### 5.3 Claim 后设备建档完整性提示

Claim 成功或查看被认领设备时，提供最小完整性检查：

- 是否有设备型号。
- 是否有协议身份。
- 是否绑定资产。
- 是否有 telemetry。
- 是否有 media channel。

这些检查只做提示和跳转，不阻塞用户保存。

### 5.4 设备详情治理入口增强

设备详情页增加“接入治理摘要”：

- 协议身份数量。
- 主协议身份。
- 绑定资产。
- 最近 telemetry。
- 最近诊断状态入口。

提供返回接入诊断中心的链接：

```text
/ingestion-diagnostics?keyword=<protocol_identity>
```

### 5.5 API 支持

优先复用现有 API：

- `GET /ingestion-diagnostics`
- `GET /unknown-devices`
- `GET /unknown-devices/{id}`
- `POST /unknown-devices/{id}/claim-new-device`
- `POST /unknown-devices/{id}/claim-existing-device`
- `POST /unknown-devices/{id}/bind-asset`
- `GET /devices/{id}`

如前端需要更稳定地定位 Unknown Device，可补充：

```text
GET /unknown-devices/{id}
```

当前已有时不新增。

### 5.6 Demo 验收数据

确保 demo 环境中至少保留：

- 1 个可治理的 Unknown Device。
- 1 个已认领但未绑定资产的设备。
- 1 个已认领并绑定资产、能在接入诊断中看到正式设备状态的设备。

如果现有 seed 已满足，则不新增 demo 数据。

## 6. 非目标

v1.71 不做：

- 自动 Claim。
- 自动资产绑定。
- 大规模设备 CMDB。
- 厂商协议插件市场。
- Gateway 真实 session history。
- 设备型号/能力模板的复杂配置中心。
- 新协议解析。
- 新下行指令。
- Web 大规模 UI 改版。

## 7. 数据 / API / 权限影响

### 7.1 数据模型

P0 不新增核心表。

如需要记录“从诊断中心进入 Claim”的来源，只通过 URL query 或 audit metadata 表达，不新增业务字段。

### 7.2 API Contract

需要补充：

- 诊断中心 action link / next_action 语义，或明确前端自行根据状态生成动作。
- Unknown Claim 成功后的建议跳转语义。

如果后端不新增字段，则 API 文档只记录使用约定。

### 7.3 权限

沿用现有权限：

- 查看诊断：`device:read`
- 查看 Unknown：`unknown_device:read`
- Claim / Ignore / Block：`unknown_device:write`
- 设备建档/编辑：`device:write`
- 资产绑定：`asset_binding:write`

诊断入口需要根据用户权限隐藏不可执行的治理入口，不能让无权限用户点击后才失败。

## 8. 实施任务拆分

### Task 1：诊断中心下一步动作

- 为不同 `diagnostic_status` 增加建议动作。
- 抽屉内显示可跳转入口。
- 根据用户权限控制按钮可见性。

### Task 2：Unknown Device 治理回跳

- 支持 `return_to` 和 `return_keyword`。
- Claim 成功后显示返回接入诊断入口。
- 保持 protocol / identity 展示只读清晰。

### Task 3：设备详情接入治理摘要

- 在设备详情增加接入治理摘要。
- 展示身份、绑定、telemetry、诊断回查入口。
- 不新增复杂编辑流程。

### Task 4：Demo 与测试

- Web 页面测试覆盖诊断 action link。
- Unknown Claim 回跳测试。
- 设备详情治理摘要测试。
- 运行 Web build。
- Docker demo 重建并验证。

### Task 5：文档

- 更新 `docs/api-contract-v1.md`。
- 创建 `docs/releases/v1.71/status.md`。
- 更新 `VERSION` 为 `v1.71`。

## 9. 人工验收点

1. 左上角版本显示 `v1.71`。
2. 接入诊断详情抽屉中出现“下一步动作”区域。
3. Unknown Device 行可跳转到治理页面。
4. Claim 成功后，可返回接入诊断中心复查。
5. 回到接入诊断中心后，keyword 自动聚焦到刚治理的协议身份。
6. 设备详情页出现接入治理摘要。
7. 设备详情可跳回接入诊断中心复查。
8. 无 `unknown_device:write` 权限的账号不能看到 Claim 动作入口。
9. Devices、Unknown Devices、Commands、Alerts、Map 既有功能不受影响。

## 10. 风险与处理

| 风险 | 处理 |
| --- | --- |
| 诊断中心变成复杂编辑页 | 只显示建议动作和跳转，不嵌入完整表单 |
| Claim 后状态复查不明显 | 用 return_to + keyword 聚焦复查 |
| 权限入口误导用户 | 按权限隐藏写操作入口 |
| 表单逻辑继续分散 | 保持 Unknown Devices / Devices 为真实治理表单 |
| 过度设计完整性评分 | 只做最小检查，不引入评分体系 |

## 11. 后续衔接

- v1.72：系统配置中心第一阶段，管理设备厂商、型号、能力模板、地图 API Key、资产图标规则等基础参数。
- v1.73：设备型号与能力模板在命令、媒体、诊断中的一致性使用。
- v1.74：真实业务 Demo 场景打磨，形成从接入、定位、告警、命令、视频占位到报表的完整演示路径。
