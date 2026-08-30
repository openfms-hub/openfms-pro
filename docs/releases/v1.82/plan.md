# Product Runtime v1.82 正式设备接入验收闭环计划

**状态:** Planned  
**建议执行方式:** 主线产品会话统筹；如需改 Simulator Console / Gateway Runtime，由 `02-网关及模拟器` 专项配合  
**范围:** Device 建档 / 协议身份匹配 / 资产绑定 / Gateway 接入 / Telemetry 归属 / 告警归属 / 接入诊断 / Demo 验收  

## 1. 版本目标

v1.82 的目标是把 OpenFMS 从“未知设备治理闭环”推进到“正式设备接入验收闭环”：

> 一个已经在 OpenFMS 中建档、绑定资产、配置协议身份的 JT/T 808 设备，通过 Simulator Console 或真实终端接入 Gateway 后，平台应稳定识别为正式设备，并把位置、状态、告警、接入诊断归属到正确资产。

本版本重点回答：

- 设备建档后，协议身份是否能稳定匹配到正式设备？
- 同一设备再次上报时，是否不会落入 Unknown Device？
- 设备绑定资产后，位置、状态、告警是否归属到资产？
- 开发者或交付人员如何证明这个闭环是通的？

## 2. 背景

v1.79 已建立接入链路可观测性。  
v1.80 已建立 Simulator Console。  
v1.81 已把 Unknown Device 到 Claim 到正式设备/资产的验收入口标准化。

但真实项目中更常见的流程是：

1. 先在平台建档设备。
2. 录入设备协议身份。
3. 将设备绑定到资产。
4. 设备或模拟器按真实协议接入。
5. 平台把数据归属到正式设备与资产。

因此 v1.82 应围绕“正式设备接入”建立可重复验收闭环，而不是继续做孤立的 Web 表单优化。

## 3. 设计原则

- 正式设备与 Unknown Device 是两条不同治理路径：
  - 已建档且身份命中：进入正式设备链路。
  - 未建档或身份不命中：进入 Unknown Device。
- 设备身份匹配必须以协议身份为准，而不是只依赖设备名称、资产名称或 UI 选择。
- 资产是业务运营对象；设备只是数据来源。遥测、告警、地图展示最终应能归属到资产。
- Simulator Console 仍不得直接写业务 API、数据库或 Redis。
- 不引入新消息中间件。
- 不做 Web 视觉大改。

## 4. 实现范围

### 4.1 正式设备建档前置条件

明确并验证正式设备接入所需最小资料：

- device name。
- device model。
- protocol hint。
- protocol identity：
  - protocol，如 `jtt808`。
  - identity type，如 `terminal_phone_number`。
  - raw value。
  - normalized value。
- asset binding：
  - asset id。
  - binding role，如 `primary_tracker` 或 `auxiliary_tracker`。

如现有 Add Device / Claim / Device Profile 已支持这些能力，本版本只补验收链路和缺口修复，不做大表单重构。

### 4.2 协议身份匹配验证

Gateway / Backend 接收到 JT/T 808 注册、鉴权、心跳、定位、报警时，应验证：

- terminal identity 能规范化。
- normalized identity 能匹配 `device_identities`。
- 命中正式设备后，不再创建新的 Unknown Device。
- ingestion diagnostics 显示 kind 为正式 device。
- 最近连接、最近协议消息、最近 telemetry 写入时间持续更新。

如果发现 identity 规范化在注册、鉴权、定位之间不一致，应优先修复规范化逻辑。

### 4.3 资产归属验证

正式设备绑定资产后，再次上报应验证：

- telemetry 写入正式设备。
- asset_state_snapshots 更新对应资产。
- 地图 marker 显示对应资产最新位置。
- 资产详情显示最近上报、设备、诊断上下文。
- 告警事件能关联到资产与设备。

本版本不处理复杂“多设备融合可信度决策”；默认按已有绑定角色和当前数据链路归属。

### 4.4 Simulator Console 验收配合

如果现有 Simulator Console 已能手动配置 terminal identity，本版本只需要写清验收步骤。

如果现有 Console 不方便选择“已建档设备身份”，可由 `02-网关及模拟器` 专项补一个最小能力：

- 允许生成一个与 OpenFMS demo 正式设备身份一致的 JT/T 808 模拟终端。
- 或允许手动输入 terminal identity。
- Console 事件中标明该设备预期命中正式设备，而不是 Unknown Device。

该能力只服务联调验收，不并入主 Web 业务导航。

### 4.5 Demo 验收入口增强

Demo 验收中心可增加“正式设备接入闭环”检查项：

- 正式设备是否存在。
- 协议身份是否存在。
- 是否绑定资产。
- 最近 telemetry 是否增长。
- 接入诊断是否为正式设备。
- 地图是否出现资产位置。
- 告警是否能关联资产。

该入口仍定位为开发与交付验收入口，不扩展为普通业务 CRUD 页面。

### 4.6 Smoke 验证脚本

建议新增一个轻量 smoke：

```text
scripts/smoke-formal-device-ingestion-v1.82.sh
```

脚本目标：

- 触发或等待一个正式 JT/T 808 设备上报。
- 查询设备身份命中结果。
- 查询 telemetry 增量。
- 查询 asset_state_snapshots 最新位置。
- 查询 ingestion diagnostics。
- 输出明确 PASS/FAIL。

脚本可只读查询数据库和 API 结果；不得绕过 Gateway 注入业务数据。

## 5. 非目标

v1.82 不做：

- 完整多设备融合策略。
- 完整 JT/T 808 厂商兼容矩阵。
- JT/T 1078 视频流。
- 多地图供应商深化。
- Web 大规模 UI 重构。
- 报表中心增强。
- 通知运行时。
- 新设备协议插件市场。
- 性能压测。

## 6. 数据/API/协议影响

### 6.1 数据

优先复用：

- `devices`
- `device_identities`
- `asset_device_bindings`
- `telemetry_observations`
- `asset_state_snapshots`
- `alerts`
- `ingestion_link_snapshots`
- `unknown_devices`
- `audit_logs`

本版本原则上不新增核心表。

### 6.2 API

可能涉及：

- Devices detail / identity / binding API。
- Assets detail / state API。
- Ingestion diagnostics API。
- Demo 验收数据读取。

API 新字段必须向后兼容。

### 6.3 协议

协议层重点是验证 JT/T 808 正式设备身份匹配，不扩大协议覆盖面。

本版本不宣称完整 JT/T 808 版本兼容，只验收当前 OpenFMS 支持的基础链路：

- 注册。
- 鉴权。
- 心跳。
- 定位。
- 基础报警。
- 平台通用应答。

## 7. 测试要求

Go 验证必须通过 Docker 执行。

至少包含：

- Device identity 匹配 repository / service 测试。
- Ingestion diagnostics 正式设备查询测试。
- 正式设备 telemetry 归属资产测试。
- Unknown Device 不误创建回归测试。
- 必要的 Web 测试，如 Demo 验收入口或设备详情最小改动。
- `./scripts/test-go.sh -count=1`。
- Web unit/build，若涉及 Web。
- Docker demo smoke。

## 8. Docker 更新要求

完成后必须更新 Docker 环境供人工验收。

验收前应确认：

- backend healthy。
- gateway healthy。
- redis healthy。
- timescale healthy。
- frontend running。
- simulator-console running。

如新增或调整 demo 正式设备 identity，必须写入状态文档。

## 9. 人工验收点

1. 启动 Docker demo 与 Simulator Console。
2. 在 Web 中确认存在一个正式设备，且该设备配置了 JT/T 808 协议身份。
3. 确认该设备已绑定到某个资产。
4. 在 Simulator Console 中使用该正式设备 identity 连接 Gateway。
5. 发送注册、鉴权、心跳和定位。
6. 在接入诊断中确认该链路显示为正式 device，而不是 unknown device。
7. 在 Unknown Devices 中确认没有为该 identity 新增未认领记录。
8. 在资产详情中看到最近上报时间更新。
9. 在地图中看到对应资产位置更新。
10. 触发 SOS 或超速，确认告警可关联到资产与设备。
11. 查看 Audit Logs，确认设备建档、身份、绑定等人为操作有记录。
12. 停止上报或断开连接，确认接入诊断能体现链路变化。

## 10. 完成定义

v1.82 完成时应满足：

- 正式设备建档到真实协议接入到资产可见的闭环可重复。
- 已建档设备不会误进入 Unknown Device。
- 自动化测试覆盖关键路径。
- Docker 环境已更新。
- 状态文档记录实际实现、验证命令和人工验收点。

