# Product Runtime v1.79 真实设备联调可观测性计划

**状态:** Implemented
**建议执行方式:** 专项 worktree  
**建议专项会话:** `05 - 模拟器与网关联调`  
**范围:** Gateway / Simulator / Backend 接入链路 / Docker 验证  

## 1. 版本目标

v1.79 的目标是为后续真实 JT/T 808、JT/T 1078 设备联调建立最小可观测闭环。

本版本重点回答：

> 当模拟器或真实设备连到 Gateway 后，开发者如何判断连接是否建立、协议是否解析、身份是否识别、数据是否进入后台？

## 2. 背景

OpenFMS 已经具备 Web 资源工作台、设备目录、命令中心、地图、轨迹和告警等基础能力。但真实设备接入问题通常不发生在 Web 表单，而发生在：

- TCP 连接是否建立。
- 协议帧是否被正确识别。
- 设备身份是否解析出来。
- 是否命中正式设备或 unknown device。
- telemetry 是否进入 Redis / Backend / DB。
- 失败时是否能定位在哪一层。

因此 v1.79 应优先完善底层接入链路的可观测性，而不是继续做 Web CRUD 细节。

## 3. 执行判断原则

v1.79 是否需要专项 worktree，取决于实际改动范围，而不是版本号或页面名称。

如果本版本只做 Web 接入诊断页字段展示，应回到主线 `main` 直接完成，不需要专项 worktree。

本计划选择专项 worktree 的原因是：v1.79 的主战场必须是底层接入链路，核心改动应发生在以下范围：

- `cmd/simulator/`
- `internal/simulator/`
- `cmd/gateway/`
- `internal/gateway/`
- `internal/service/telemetry/`
- `internal/service/repository/ingestion_diagnostics.go`
- 必要的 Backend API 或数据结构

Web 只能作为观察窗口，用于消费和展示底层诊断结果；不得把本版本做成“Web 页面包装底层问题”的优化任务。

## 4. 实现范围

- Gateway 接入链路增强：
  - 连接建立 / 断开。
  - 协议类型。
  - 远端地址。
  - 设备身份候选。
  - 解析成功 / 失败原因。
- Simulator 场景和日志增强：
  - 虚拟终端 ID。
  - 连接目标。
  - 上报间隔。
  - 已发送报文类型。
  - 收到下行命令摘要。
- Backend 接入诊断数据增强：
  - 最近连接时间。
  - 最近协议消息时间。
  - 最近 telemetry 写入时间。
  - 最近错误摘要。
- Web 最小观察入口：
  - 仅在必要时消费 Backend 已有诊断数据。
  - 不新增复杂页面，不做大 UI 重构。
- Docker demo 验证：
  - 启动 demo 后，模拟器能产生可观察日志。
  - Web 的接入诊断页能看到对应设备链路状态。

## 5. 非目标

v1.79 不做：

- 新增复杂 Web 页面。
- 以 Web 表格、筛选、布局为主的功能优化。
- 引入 Kafka、NATS 或新的消息中间件。
- 完整协议插件市场。
- 完整 1078 视频流播放。
- 复杂性能指标系统。
- 大规模真实设备兼容矩阵。

## 6. 工作边界

本版本优先在专项 worktree 中完成。

主线 `main` 负责：

- 维护本计划。
- 审核实现是否符合产品方向。
- 最终合并。
- Docker 验收。

专项 worktree 负责：

- Gateway / Simulator / Backend 接入链路实现。
- 必要测试。
- 必要文档更新。

## 7. 测试要求

- Docker 内 Go 测试通过。
- Gateway / Simulator 定向测试通过。
- Docker demo 可启动。
- 能通过日志或 API 证明模拟器数据被 Gateway 接收并进入 Backend。

## 8. 人工验收点

1. 启动 Docker demo。
2. 查看 simulator 日志，能看到虚拟终端持续上报。
3. 查看 gateway 日志，能看到连接、协议和设备身份。
4. 查看 backend 或接入诊断页面，能看到最近上报时间。
5. 对已绑定资产的模拟设备，地图或设备详情能看到最新数据变化。
6. 故意停止 simulator 后，日志和诊断状态能反映链路中断。
