# Product Runtime v1.83 真实设备接入联调手册计划

**状态:** Planned  
**建议执行方式:** 主线产品会话执行；如发现 Gateway / Simulator / 协议实现缺口，再通知 `02 - 网关及模拟器` 专项修订  
**范围:** 真实设备接入操作手册 / 最小验收清单 / 身份匹配排障 / Gateway 与接入诊断观察路径 / Demo 验收口径  

## 1. 版本目标

v1.83 的目标不是新增复杂功能，而是把 v1.79-v1.82 已打通的能力整理成一套可复用、可交付的真实设备接入联调流程。

本版本要回答：

- 一台真实 JT/T 808 设备或 MDVR 接入 OpenFMS 前，需要在平台里准备哪些资料？
- 设备侧应该配置哪些网络、终端 ID、鉴权和上报参数？
- Gateway、Backend、Web 接入诊断分别应该怎么看？
- 正式设备、Unknown Device、身份不匹配、无遥测、无资产位置更新分别如何判断？
- 开发者、交付人员和后续 AI Agent 如何按固定清单验收“真实设备接入闭环”？

## 2. 背景

v1.79 已实现接入链路可观测性。  
v1.80 已实现独立 Simulator Console。  
v1.81 已建立 Unknown Device 到正式设备的治理验收。  
v1.82 已建立正式设备接入 smoke，验证 `13800001002` 能通过 Gateway 更新正式设备与资产状态。

下一步接真实设备时，最大的风险不是缺少页面按钮，而是联调人员不知道该按什么顺序检查：

```text
设备网络连接
  -> 协议注册/鉴权
  -> 身份规范化
  -> 正式设备或 Unknown Device 分流
  -> telemetry 入库
  -> asset_state_snapshots 更新
  -> 地图、告警、轨迹和诊断页面可见
```

因此 v1.83 应优先沉淀真实设备接入操作手册和验收清单，为后续真实 MDVR / GPS 设备接入打基础。

## 3. 设计原则

- 真实设备必须只通过 Gateway wire protocol 接入，不能绕过 Gateway 直接写 Backend API、DB 或 Redis。
- 平台业务身份以 `device_identities.normalized_value` 为准，不以设备名称、资产名称或页面选择为准。
- 已建档且身份命中的设备进入正式设备链路；未命中身份进入 Unknown Device 治理链路。
- 资产是业务运营对象，设备是数据来源；真实验收最终必须落到资产位置、状态、告警或诊断上下文。
- 联调文档必须能指导非核心开发者操作，不能只写内部实现细节。
- 不引入 Kafka、NATS、复杂监控系统或其它重型中间件。

## 4. 实现范围

### 4.1 新增真实设备接入联调手册

新增 Operations 文档：

```text
docs/operations/real-device-ingestion-guide-v1.md
```

内容包括：

- 适用范围：JT/T 808 基础接入，兼顾 MDVR 同时具备 JT/T 808 / JT/T 1078 身份的现实场景。
- 接入前置条件：
  - Docker / OrbStack 服务运行。
  - Gateway 端口可达。
  - 后端、Redis、TimescaleDB 健康。
  - Web 可登录。
- 平台建档要求：
  - Device。
  - Device Identity。
  - Device Model / Capability。
  - Asset Binding。
- 设备侧配置要求：
  - 服务器 IP / 域名。
  - Gateway 端口。
  - 终端手机号 / 终端 ID。
  - 鉴权参数。
  - 心跳间隔。
  - 位置上报间隔。
- Web 验收路径：
  - 接入诊断。
  - 设备详情。
  - 资产详情。
  - 地图。
  - 告警。
  - 历史轨迹。

### 4.2 固化最小真实设备验收清单

在手册中提供 P0 验收清单：

1. Gateway 能看到 TCP 连接。
2. 能识别协议类型。
3. 能解析注册或鉴权身份。
4. 正式设备身份命中 `device_identities`，或未知身份进入 Unknown Devices。
5. 心跳有 ACK。
6. 定位包有 ACK。
7. `telemetry_observations` 增长。
8. `asset_state_snapshots.last_telemetry_at` 更新。
9. Web 地图能看到资产最后位置。
10. 接入诊断能看到最近连接、协议消息、Gateway 发布、Backend 入库时间。

### 4.3 身份匹配与 BCD 规范化排障

补充真实联调时最容易混淆的问题：

- JT/T 808 终端手机号在 wire header 中可能是 BCD 编码。
- 11 位手机号可能出现左侧补零的 raw 形态。
- 业务归一化值应使用 `normalized_value`，例如 `13800001002`。
- 排障时需要区分：
  - wire raw identity。
  - normalized identity。
  - device identity 表中的值。
  - Unknown Device 中记录的 observed identity。

### 4.4 正式设备与 Unknown Device 分流说明

明确两条验收路径：

```text
身份命中正式设备
  -> telemetry 归属 device
  -> 绑定资产后更新 asset_state_snapshots
  -> 地图与资产详情可见

身份未命中
  -> 进入 Unknown Devices
  -> Claim 后成为正式设备
  -> 后续上报走正式设备链路
```

### 4.5 常见故障排查表

至少覆盖：

- 设备连不上 Gateway。
- Gateway 有连接但没有协议消息。
- 有注册但鉴权失败。
- 有定位 ACK 但 Web 地图不更新。
- 正式设备被误认为 Unknown Device。
- Unknown Device Claim 后仍未归属正式设备。
- 设备在线但资产无状态快照。
- 多协议 MDVR 808 / 1078 身份混淆。
- 设备上报坐标偏移或异常坐标。

### 4.6 Demo 验收中心和 smoke 脚本引用整理

不新增复杂 Web 功能，只在文档中明确已有入口：

- Demo 验收中心的“正式设备接入”。
- `/ingestion-diagnostics?keyword=13800001002`。
- `scripts/smoke-formal-device-ingestion-v1.82.sh`。
- Simulator Console `http://localhost:8090`。

如果发现现有文档索引缺失，应补充索引链接。

## 5. 非目标

v1.83 不做：

- 新协议实现。
- 完整 JT/T 808 厂商兼容矩阵。
- JT/T 1078 真实视频流。
- 媒体服务器、转码、播放器。
- Web 大规模 UI 调整。
- 新后台统计系统。
- Kafka / NATS / Prometheus 等重型组件。
- 真实公网部署方案。
- 大规模压测。

## 6. 数据/API/协议影响

本版本原则上是文档和验收流程版本，不新增数据库表，不改变 API 契约，不改变 Gateway 协议实现。

如果在编写或验证过程中发现现有实现缺口，应按以下方式处理：

- 小文档或脚本修正：主线直接完成。
- Gateway / Simulator / codec 缺口：通知 `02 - 网关及模拟器` 专项 worktree 修订。
- 数据模型或 API 契约缺口：回到主线讨论，不直接扩大 v1.83 范围。

## 7. 测试要求

至少执行：

- 检查手册中引用的脚本、路径、端口和页面入口是否真实存在。
- `sh -n scripts/smoke-formal-device-ingestion-v1.82.sh`。
- 如果只改 Markdown，可不重建完整 Docker。
- 如果新增或修改 smoke 脚本，必须在 Docker 环境执行验证。

建议人工验收：

1. 打开真实设备接入手册，按顺序检查是否能理解接入流程。
2. 打开 Demo 验收中心，确认能找到正式设备接入入口。
3. 打开接入诊断，按 `13800001002` 查询。
4. 可选运行 v1.82 smoke，确认手册中的检查项与实际输出一致。

## 8. 文档更新要求

需要更新：

- `docs/operations/README.md`
- `docs/releases/README.md`
- `docs/releases/v1.83/plan.md`

完成实现后新增：

- `docs/releases/v1.83/status.md`

如联调手册形成长期规则，可在后续版本继续补充到 Gateway / Pipeline / Simulator 蓝图，但 v1.83 不强行扩大蓝图改动。

## 9. 任务拆分

### Task 1：输出真实设备接入联调手册

- 新增 `docs/operations/real-device-ingestion-guide-v1.md`。
- 覆盖接入前置、平台建档、设备侧配置、Web 验收、排障路径。

验收：

- 手册能被开发者或交付人员按步骤执行。
- 不依赖聊天记录才能理解。

### Task 2：补充索引与既有入口引用

- 更新 `docs/operations/README.md`。
- 更新 `docs/releases/README.md`。
- 明确 v1.82 smoke 和 Demo 验收中心入口。

验收：

- 从 Operations 入口能找到真实设备接入手册。
- 从 Releases 入口能找到 v1.83 计划和状态。

### Task 3：轻量验证

- 检查文档引用路径存在。
- 运行 `sh -n scripts/smoke-formal-device-ingestion-v1.82.sh`。
- 如不改代码，不做无意义 Docker 重建。

验收：

- 文档路径、脚本路径、端口、页面入口一致。
- 状态文档准确记录验证结果。

## 10. 通过标准

v1.83 通过标准：

- 真实设备接入联调手册已形成。
- 正式设备、Unknown Device、身份规范化、资产状态快照、接入诊断之间的关系表述清晰。
- 开发者知道从 Gateway 日志、接入诊断、设备详情、资产详情、地图和数据库 smoke 分别看什么。
- 文档索引已更新。
- 验证记录写入 `status.md`。
