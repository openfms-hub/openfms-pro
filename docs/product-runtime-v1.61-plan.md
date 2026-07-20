# Product Runtime v1.61 真实设备联调可观测性 MVP 计划

## 目标

v1.61 的目标是在真实 JT/T 808、JT/T 1078 设备接入前，补齐最小联调可观测性。

这个版本不做完整监控平台，而是让开发者和实施人员能快速判断问题发生在哪一层：

- 设备是否连上 Gateway。
- 设备以什么协议和身份被识别。
- 是否形成已知设备或未知设备。
- telemetry / alert 是否解析并进入业务数据。
- command 是否成功下发到 Gateway。
- 失败时能看到可读原因。

## 设计原则

- 资产仍是业务主体，设备是数据来源和命令执行载体。
- 可观测性优先服务真实设备联调，不做复杂运维监控。
- 优先复用现有设备详情、命令中心、未知设备页面，不新增大型监控模块。
- 日志、API、Web 展示要使用同一套术语，避免“设备 ID / 协议身份 / 原始身份”混淆。
- 不持久化完整大报文，不在 Web 中展示原始报文全文。

## 范围

### Backend

- 设备详情 API 增加联调诊断摘要。
- 诊断摘要建议字段：
  - 最近协议 `last_protocol`
  - 最近协议身份 `last_protocol_identity`
  - 最近在线状态 `last_online_status`
  - 最近连接或上报时间 `last_seen_at`
  - 最近 telemetry 时间 `last_telemetry_at`
  - 最近命令类型 `last_command_type`
  - 最近命令状态 `last_command_status`
  - 最近命令失败原因 `last_command_failure_reason`
- 命令详情 API 保持现有结构，但补充更清晰的 result / failure reason 语义。
- Unknown Devices API 确认或补充：
  - protocol
  - raw identity
  - normalized identity
  - last observed time
  - observation count
  - latest parse summary / payload summary

### Gateway / Protocol

- 统一关键日志字段：
  - `event`
  - `protocol`
  - `device_id`
  - `protocol_device_id`
  - `remote_addr`
  - `command_id`
  - `command_type`
  - `result`
  - `error`
- 关键事件日志：
  - `device_connected`
  - `device_disconnected`
  - `frame_decoded`
  - `frame_parse_failed`
  - `command_dispatch_received`
  - `command_dispatched`
  - `command_dispatch_failed`
  - `unknown_device_observed`
- 日志保持结构化，便于 Docker logs 排查。

### Simulator

- 保持 demo simulator 可作为联调基线。
- 日志中明确：
  - scenario
  - device name
  - protocol
  - masked identity
  - cycle
  - command received / response sent
- 对 JT/T 1078 下行命令继续输出明确日志。

### Web

#### 设备详情

增加“联调诊断”区域，展示：

- 最近协议。
- 最近协议身份。
- 当前在线状态。
- 最近上报时间。
- 最近命令类型。
- 最近命令状态。
- 最近失败原因。

该区域只展示诊断摘要，不展示完整原始报文。

#### 命令中心

增强命令详情表达：

- 明确区分：
  - 平台设备 ID
  - 协议身份
  - 协议
  - 协议命令
- 对状态语义做清晰提示：
  - `succeeded` 表示 Gateway 已成功写入下行报文。
  - 终端业务动作是否完成，可能需要后续终端回执、telemetry 或媒体事件确认。
- 失败原因显示为可读文案，保留原始错误信息。

#### Unknown Devices

增强列表或详情展示：

- 协议。
- 原始身份。
- 标准化身份。
- 最近观测时间。
- 观测次数。
- 最近解析摘要。

## 不做

- 不做 Prometheus / Grafana。
- 不做完整设备监控中心。
- 不做 PCAP、抓包、二进制报文解析 UI。
- 不做原始报文全文持久化和全文展示。
- 不做真实设备厂商专属适配。
- 不做视频播放、录像检索或媒体运行时。
- 不做复杂告警通知运行时。

## 验收点

1. Web 左上角显示 `v1.61`。
2. 登录 `admin / admin123`。
3. 打开沪A1002 主定位设备详情，可看到联调诊断区域。
4. 诊断区域能展示最近协议、协议身份、在线状态、最近上报时间。
5. 打开沪A1002 MDVR 设备详情，可看到 JT/T 1078 协议身份和最近命令状态。
6. 命令中心详情中平台设备 ID、协议身份、协议命令展示清晰。
7. 命令失败时，详情中能看到可读失败原因。
8. Unknown Devices 页面能看清未知设备协议、原始身份、标准化身份和最近观测时间。
9. Docker logs 中 gateway / simulator 的连接、断开、命令下发日志可用于排查。
10. 不影响 v1.60 的发起直播 / 停止直播链路。

## 具体实现任务

### Task 1：Backend 诊断数据模型

在设备详情 API 中增加 `diagnostics` 摘要字段，建议结构：

```json
{
  "diagnostics": {
    "last_protocol": "jtt808",
    "last_protocol_identity": "13800001002",
    "last_online_status": "online",
    "last_seen_at": "...",
    "last_telemetry_at": "...",
    "last_command_type": "request_location_once",
    "last_command_status": "succeeded",
    "last_command_failure_reason": ""
  }
}
```

数据来源优先复用现有表：

- `devices`
- `device_identities`
- `device_state_snapshots`
- `telemetry_observations`
- `asset_commands`

### Task 2：Web 设备详情页增加“联调诊断”区域

在设备详情页增加轻量 section，展示：

- 最近协议。
- 最近协议身份。
- 在线状态。
- 最近上报时间。
- 最近 telemetry 时间。
- 最近命令类型。
- 最近命令状态。
- 最近失败原因。

不做图表，不做复杂监控。

### Task 3：命令中心详情优化

命令详情中强化字段表达：

- 平台设备 ID。
- 协议身份。
- 协议。
- 协议命令。
- result。
- failure reason。

补充状态语义：`succeeded` 表示 Gateway 已成功写入下行报文，不等价于终端业务动作已完整确认。

### Task 4：Unknown Devices 可观测性增强

检查现有 Unknown Devices 页面和 API，补齐或优化展示：

- protocol。
- raw identity。
- normalized identity。
- last observed time。
- observation count。
- latest summary。

如果后端已有字段，优先只改 Web 展示；如果缺字段，再补 API。

### Task 5：Gateway / Simulator 日志规范化

只做关键日志字段统一，不引入监控系统：

- device connected / disconnected。
- command dispatch received。
- command dispatched / failed。
- unknown device observed。
- simulator command received / response sent。

重点是 Docker logs 能排障。

### Task 6：版本与文档状态

- `VERSION` 更新为 `v1.61`。
- 新增 `docs/product-runtime-v1.61-status.md`。
- 保留本计划文档。
- 更新必要的 API / 文档说明。

### Task 7：验证

自动验证：

- Docker Go 目标测试。
- `web npm run build`。
- Docker rebuild：
  - `backend`
  - `frontend`
  - `gateway`
  - `simulator`
- API smoke：
  - 设备详情 diagnostics 存在。
  - 命令详情字段正常。
  - Unknown Devices 页面数据正常。
  - `start_live_video / stop_live_video` 不回归。

## 自动验证建议

- Docker Go 目标测试：
  - `./internal/service/repository`
  - `./internal/api/handler`
  - `./internal/api/router`
  - `./cmd/backend`
  - `./cmd/gateway`
  - `./cmd/simulator`
- Web build：
  - `npm run build`
- Docker demo rebuild：
  - `backend`
  - `frontend`
  - `gateway`
  - `simulator`
- API smoke：
  - 登录 `admin / admin123`
  - 查询设备详情诊断字段
  - 查询命令详情
  - 查询未知设备列表
  - 验证 `start_live_video / stop_live_video` 仍可正常执行

## 后续关系

v1.61 只建立最小排障可见性。后续版本继续在这个基础上推进：

- v1.62：设备厂商、型号、能力模板管理。
- v1.63：MapAdapter 抽象。
- v1.64：地图供应商与 API Key 配置。
- v1.68：视频通道与 JT/T 1078 联调增强。
- v1.69：真实设备告警数据闭环。
