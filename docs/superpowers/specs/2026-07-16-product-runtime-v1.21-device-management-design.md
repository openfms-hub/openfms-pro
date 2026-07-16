# Product Runtime v1.21：设备管理闭环设计

日期：2026-07-16

## 1. 背景

v1.20 已完成顶部全局快速搜索，OpenFMS 的平台工作台已经可以快速定位资产、设备、司机和告警。当前用户体验中仍有一个明显缺口：未知设备被 Claim 为正式设备后，用户还不能方便地补全设备档案，例如设备型号、协议、设备身份、组件、绑定资产等。

这说明当前系统虽然已经具备设备数据模型和部分 API，但设备管理能力还没有形成完整业务闭环。真实 IoT 平台中，设备是网关接入、资产绑定、telemetry、告警、视频、SIM、组件和未知设备治理的核心资源。v1.21 应优先补齐设备建档和设备档案维护能力。

## 2. 核心目标

v1.21 主目标：**建立设备管理闭环，让用户可以创建、编辑、查看、补全和治理设备档案。**

核心目标：

1. 设备列表保持 Resource Workspace 统一体验。
2. 设备详情页升级为可维护的设备档案工作台。
3. 支持标准设备建档表单。
4. 支持编辑设备基础信息。
5. 支持查看和维护设备身份。
6. 支持查看设备组件，并为后续 MDVR、摄像头、油感、门磁等复合设备建模预留入口。
7. 支持设备与资产绑定关系的清晰展示和基础操作。
8. Unknown Device Claim 后可以补全关键设备信息，而不是停留在不可维护状态。

## 3. 不做范围

v1.21 不做：

- 不重构网关协议层。
- 不引入多设备资产可信源仲裁。
- 不做完整 SIM 管理。
- 不做设备命令下发。
- 不做固件升级。
- 不做远程参数配置。
- 不做设备批量导入。
- 不做完整视频通道配置中心。
- 不做地图资产面板实现。
- 不引入新的基础设施。

## 4. 设备建档最小字段

设备建档表单应面向业务用户，而不是暴露底层数据库字段。

P0 字段：

| 字段 | 说明 | 规则 |
|---|---|---|
| `name` | 设备名称 | 必填，用户可读 |
| `serial_no` | 设备序列号 | 可选，但建议填写 |
| `model_code` | 设备型号 | 从已有型号或简单输入中选择，P0 可先使用文本/下拉 |
| `protocol_hint` | 协议提示 | 例如 `jt808`, `jt1078`, `teltonika_fmb` |
| `status` | 档案状态 | `active`, `inactive`, `suspended`, `retired` |
| `primary_identity_type` | 主身份类型 | 例如 `terminal_phone`, `imei`, `serial_no` |
| `primary_identity_value` | 主身份值 | 必填，用于网关识别 |
| `bound_asset_id` | 绑定资产 | 可选 |
| `notes` | 备注 | 可选 |

其中 `status` 是设备档案生命周期状态，不表示在线/离线。在线/离线来自 `device_state_snapshots.online_status`。

## 5. 设备详情工作台

设备详情页应采用 Resource Detail Workspace 思路，不只是字段展示。

推荐分区：

| 分区 | 内容 |
|---|---|
| Header | 设备名称、状态、协议、型号、在线状态、最后上报 |
| Profile | 设备基础信息、序列号、型号、协议提示、备注 |
| Identities | IMEI、终端手机号、序列号、厂商身份等 |
| Binding | 当前绑定资产、绑定时间、绑定状态 |
| Components | 主机、摄像头通道、传感器、IO/RS232/RS485/BLE 子组件 |
| Runtime | 最新位置、速度、数据年龄、接入延迟、最近 telemetry |
| Governance | 从未知设备认领来源、最近观测、异常状态 |

v1.21 应优先完成 Profile、Identities、Binding、Components 的基础展示和维护入口。

## 6. 设备身份

设备身份是网关接入匹配的核心，不应继续隐藏在设备列表的兼容字段里。

P0 规则：

- 一个设备可以有多个身份。
- 至少有一个主身份用于接入匹配。
- 身份类型建议使用字典或前端固定枚举，但后端仍以字符串保存以支持协议扩展。
- 新增身份时必须校验同租户内唯一性。
- 禁用或删除身份时，不应影响历史 telemetry，只影响未来接入匹配。

常见身份类型：

| 类型 | 场景 |
|---|---|
| `terminal_phone` | JT/T 808、JT/T 1078 终端手机号 |
| `imei` | Teltonika、部分 GPS 终端 |
| `serial_no` | 设备序列号 |
| `mac` | BLE、Wi-Fi、局域网设备 |
| `vendor_device_id` | 厂商平台或私有协议设备 ID |

## 7. 设备组件

设备组件用于表达“一个主设备上挂载多个传感器或通道”的情况。

例如 MDVR：

- 主设备：MDVR 主机。
- 组件：CH1 摄像头、CH2 摄像头、ADAS、DMS、门磁、油感、温湿度、载重、胎压等。
- 网关仍以主设备身份接入。
- telemetry 和 event 可通过 channel/component key 指向组件。

v1.21 不要求完整组件配置中心，但设备详情应能展示组件，并为后续新增/编辑组件预留结构。

## 8. Unknown Device Claim 衔接

未知设备治理应从“认领动作”升级为“认领后可维护的设备档案”。

推荐流程：

```mermaid
flowchart LR
  A["未知设备"] --> B["Claim New Device"]
  B --> C["填写设备名称 / 型号 / 协议 / 主身份"]
  C --> D["可选绑定资产"]
  D --> E["生成正式设备档案"]
  E --> F["进入设备详情继续维护"]
```

关键规则：

- Claim New Device 表单应复用设备建档字段。
- 从未知设备带入的协议、身份类型、raw identity 应作为默认值。
- Claim Existing Device 应把未知身份添加到已有设备 identities。
- Claim 成功后应提供进入设备详情的路径。
- Claim 后的设备可以继续编辑型号、协议提示、备注、绑定资产等信息。

## 9. 权限和 Scope

设备管理必须继续遵守现有权限与组织范围规则。

- `device:read`：查看设备列表和详情。
- `device:write`：创建设备、编辑设备、维护组件。
- `device_identity:read`：查看设备身份。
- `device_identity:write`：新增、编辑、禁用身份。
- `asset_binding:write`：绑定或解绑资产。
- `unknown_device:write`：认领未知设备。

Scope 规则：

- tenant scope 可见当前租户内设备，包括未绑定资产的设备。
- organization scope 可见当前范围内绑定到可见资产的设备。
- 未绑定资产的设备默认只对 tenant scope 可见。
- Unknown Devices 仍是 tenant-level governance，organization scope 不默认可见。

## 10. API 影响

v1.21 应优先复用现有 API 契约：

- `GET /devices`
- `POST /devices`
- `GET /devices/{id}`
- `PUT /devices/{id}`
- `GET /devices/{id}/identities`
- `POST /devices/{id}/identities`
- `GET /devices/{id}/components`
- `POST /devices/{id}/components`
- `POST /unknown-devices/{id}/claim-new-device`
- `POST /unknown-devices/{id}/claim-existing-device`

如果现有实现缺少字段或响应结构，应补齐 API，而不是在 Web 端伪造状态。

## 11. Web 体验

设备列表：

- 保持 Resource Workspace 标准分页、筛选、排序、URL query。
- 增加“创建设备”主操作。
- 支持从设备列表进入详情。

设备建档：

- 使用标准表单模式。
- 字段分组清晰。
- 错误提示明确，例如身份重复、协议缺失、权限不足。

设备详情：

- Profile 可编辑。
- Identities 可查看和新增。
- Binding 显示绑定资产并提供跳转。
- Components 至少展示已有组件。
- Runtime 继续展示最新状态，但不与档案状态混淆。

Unknown Devices：

- Claim New Device 使用设备建档表单。
- Claim Existing Device 支持选择已有设备，并展示将新增的身份。
- Claim 成功后可进入设备详情。

## 12. 验收标准

1. 左上角版本显示 `v1.21`。
2. admin 可从设备列表创建设备。
3. 创建设备时可填写名称、序列号、协议提示、主身份、状态和可选绑定资产。
4. 设备详情可查看并编辑基础信息。
5. 设备详情可查看身份列表，并新增一个非重复身份。
6. 设备详情可查看绑定资产和组件信息。
7. Unknown Device Claim New Device 后生成正式设备，并可进入设备详情补全信息。
8. Unknown Device Claim Existing Device 后，把身份添加到已有设备。
9. organization scope 用户不能看到越权设备或 tenant-only 未知设备。
10. Docker 环境下 API、Web、gateway、simulator 的基础闭环不回退。

## 13. 后续版本候选

v1.21 完成后，可继续：

- v1.22：资产建档与资产档案表单标准化。
- v1.23：地图资产面板基础版。
- v1.24：组织/车队页面 Resource Workspace 深化，优先级可后移。
- v1.25：设备组件配置增强与视频通道管理。

