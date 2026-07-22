# Product Runtime v1.80 Simulator Console P0 计划

**状态:** Planned  
**建议执行方式:** 专项 worktree  
**建议专项会话:** `02-网关及模拟器`  
**范围:** Simulator Console / Simulator Control API / Simulator Runtime / Docker demo  

## 1. 版本目标

v1.80 的目标是建立 OpenFMS Simulator Console 的 P0 可运行基础。

本版本重点回答：

> 开发者是否可以通过一个轻量 Web UI 配置 Gateway、生成模拟设备、启动/停止 JT/T 808 模拟上报，并看到设备与 Gateway 的基础收发过程？

v1.80 不追求复杂仿真，也不追求完整协议覆盖。它的价值是把当前命令行模拟器推进到“可视化、可操作、可验收”的基础形态，为后续真实设备联调、Demo 验收和协议兼容开发提供稳定工具。

## 2. 背景

当前 OpenFMS 已具备：

- Gateway 接入 JT/T 808、JT/T 1078、Teltonika FMB 的基础能力。
- Simulator v1 的命令行和 YAML 场景能力。
- v1.79 的 ingestion diagnostics 接入链路可观测性。
- Web 侧地图、轨迹、告警、命令中心和 Demo 验收入口。

但命令行模拟器对人工体验和联调仍有门槛：

- 修改场景需要编辑 YAML。
- 启停设备和切换场景不够直观。
- 单个模拟设备的收发过程不易观察。
- 命令下发、ACK、报警触发、设备状态变化不容易通过 UI 复现。

因此 v1.80 开始建设独立 Simulator Console，先完成最小闭环。

## 3. 设计依据

本版本应遵循：

- [Simulator Console 蓝图 v1](../../simulator-console-blueprint-v1.md)
- [网关接入层蓝图 v1](../../gateway-ingestion-blueprint-v1.md)
- [Telemetry / Event Pipeline 蓝图 v1](../../telemetry-event-pipeline-blueprint-v1.md)
- [OpenFMS Simulator v1 状态与验收记录](../../openfms-simulator-v1-status.md)
- [Engineering Collaboration Guidelines](../../engineering-collaboration-guidelines.md)

核心原则：

- Simulator Console 只控制模拟设备行为。
- 模拟数据必须通过真实协议进入 Gateway。
- 不直接写 OpenFMS 业务数据库。
- 不直接调用 OpenFMS 业务 API 伪造 telemetry、alert 或 media 数据。
- P0 阶段作为独立开发与联调工具，不并入普通业务 Web 导航。

## 4. 执行判断原则

v1.80 应使用专项 worktree，而不是在主线直接开发。

原因：

- 改动主战场在模拟器和网关联调工具，不是主 Web 业务模块。
- 可能涉及新增独立 Web 服务、HTTP 控制 API、运行态设备管理和 Docker profile。
- 需要在不污染主线 Web 的情况下快速试错。

主线负责：

- 维护计划文档。
- 明确验收边界。
- 审核专项实现。
- 合并通过验收的成果。

专项 worktree 负责：

- Simulator Console 实现。
- Simulator Control API 实现。
- Docker demo 集成。
- 自动化测试和 smoke 验证。

## 5. 实现范围

### 5.1 Simulator Console Web

新增独立轻量 Web UI，P0 布局为：

- 顶部参数区：
  - Gateway Host。
  - Gateway Port。
  - 协议选择。
  - 设备数量。
  - 上报间隔。
  - 场景模板。
  - 生成设备、连接、断开、开始上报、停止上报、清空日志。
- 左侧模拟设备列表：
  - 设备名称。
  - 协议。
  - protocol identity。
  - 连接状态。
  - 上报状态。
  - 最近上报时间。
  - 最近错误。
- 右侧设备详情：
  - 设备状态摘要。
  - 网关到设备日志。
  - 设备到网关日志。
  - 单设备操作按钮。

P0 UI 以清晰可用为主，不做复杂视觉升级。

### 5.2 Simulator Control API

新增模拟器控制 API，服务于 Console Web：

- `GET /health`
- `GET /api/scenarios`
- `POST /api/devices/generate`
- `GET /api/devices`
- `GET /api/devices/{id}`
- `POST /api/devices/{id}/connect`
- `POST /api/devices/{id}/disconnect`
- `POST /api/devices/{id}/start-reporting`
- `POST /api/devices/{id}/stop-reporting`
- `POST /api/devices/{id}/send-location`
- `POST /api/devices/{id}/trigger-alert`
- `GET /api/devices/{id}/events`
- `GET /api/events/stream`

API 返回模拟器自身运行状态，不代表 OpenFMS 业务数据最终已入库。

### 5.3 Simulator Runtime

P0 支持 JT/T 808 设备运行态：

- 按数量生成模拟设备。
- 支持固定 identity 规则。
- 支持连接 Gateway。
- 支持断开和重连。
- 支持周期位置上报。
- 支持单次位置上报。
- 支持至少三类报警触发：
  - SOS。
  - 超速。
  - 定位故障。
- 支持记录 ACK、下行命令和错误摘要。

本版本不要求完整迁移现有 YAML 场景引擎，但不能破坏现有命令行模拟器。

### 5.4 Docker 集成

新增或调整 Docker demo 能力：

- 可通过 profile 启动 Simulator Console。
- Console 可在本机浏览器访问。
- Console 默认连接 Docker 内的 Gateway 服务名。
- 不影响现有 backend、frontend、gateway、simulator smoke。

推荐访问方式可在状态文档中记录，例如：

```text
docker compose -f deploy/docker-compose.yml --profile simulator-console up simulator-console
```

具体服务名和端口由实现阶段确定。

### 5.5 最小验收联动

v1.80 只做最小联动：

- Simulator Console 能产生真实 JT/T 808 上报。
- OpenFMS 接入诊断页能看到对应身份的接入状态。
- OpenFMS 地图或资产详情能看到已知设备位置变化。
- Unknown Device 场景可选，如果实现成本低可纳入；否则放到 v1.81。

## 6. 非目标

v1.80 不做：

- 主 Web 大规模 UI 调整。
- 把 Simulator Console 并入业务导航。
- 完整 JT/T 1078 控制台。
- 视频播放、转码、媒体存储。
- Teltonika 完整可视化。
- 复杂路线编辑器。
- 大规模压力测试。
- 真实设备厂商兼容矩阵。
- 生产级模拟器权限体系。
- 直接写 OpenFMS 业务表或绕过 Gateway 注入数据。

## 7. 数据/API/协议影响

### 7.1 OpenFMS 主业务数据

不新增主业务表。

模拟器运行态数据优先保存在模拟器进程内。后续如需持久化场景模板，应作为 Simulator Console 自身配置，不进入 OpenFMS 核心业务模型。

### 7.2 OpenFMS 主 API

不新增 OpenFMS 业务 API。

如需在主 Web 的 Demo 验收入口增加跳转链接，应另行评估，不作为本版本必须项。

### 7.3 Simulator Control API

新增独立模拟器控制 API，仅服务 Simulator Console。

### 7.4 协议影响

P0 只基于现有 JT/T 808 codec 和 simulator 发送能力扩展控制入口。

不得为 UI 便利创建非真实协议路径。

## 8. 测试要求

Go 验证必须在 Docker 中运行。

至少包含：

- Simulator Control API 单元测试或 handler 测试。
- Simulator Runtime 设备状态转换测试。
- JT/T 808 发送路径不回归。
- 现有 `./scripts/test-go.sh -count=1` 通过。
- Console Web 单元测试或构建验证。
- Docker demo 构建通过。
- 通过 Console 启动模拟设备后，Gateway / Backend 能观察到上报。

## 9. Docker 更新要求

完成 v1.80 后必须更新 Docker 运行环境，确保用户可手工体验。

验收前应确认：

- backend healthy。
- gateway healthy。
- redis healthy。
- timescale healthy。
- frontend running。
- simulator-console running。

如果新增端口，必须在状态文档中记录。

## 10. 人工验收点

1. 打开 Simulator Console 页面。
2. 在顶部参数区填写或确认 Gateway Host、Port、协议、设备数量、上报间隔。
3. 点击生成设备，左侧出现模拟设备列表。
4. 选择一个设备，右侧显示设备详情和空日志。
5. 点击连接，设备状态变为在线或连接成功。
6. 点击开始上报，右侧设备到网关日志持续出现位置上报。
7. 在 OpenFMS Web 地图、资产详情或接入诊断页看到对应数据变化。
8. 触发 SOS、超速、定位故障中的至少一种报警。
9. 在 OpenFMS 告警或接入诊断中看到对应结果。
10. 点击停止上报和断开连接，Console 状态和日志能反映变化。
11. 整个过程中确认数据不是通过直接写库或业务 API 注入。

## 11. 风险与控制

### 11.1 风险：工具复杂度失控

控制方式：

- v1.80 只做 JT/T 808 最小闭环。
- 不做复杂路线编辑器。
- 不做 1078 完整视频。

### 11.2 风险：绕过真实协议

控制方式：

- 验收必须看 Gateway 日志或 ingestion diagnostics。
- 禁止直接写业务库。
- 禁止通过业务 API 伪造 telemetry。

### 11.3 风险：污染主 Web

控制方式：

- 独立服务。
- 主 Web 最多后续提供跳转。
- 不进入普通用户导航。

### 11.4 风险：影响现有命令行模拟器

控制方式：

- 保留现有 YAML / `ci-once` / `demo-loop`。
- 新控制台能力应复用或包裹现有 simulator engine，而不是替换已稳定路径。

## 12. 完成定义

v1.80 完成时应满足：

- 计划范围内代码在专项 worktree 中完成。
- 自动化测试通过。
- Docker demo 可启动 Simulator Console。
- 人工验收点可执行。
- 状态文档记录实现结果、访问地址、测试结果和已知限制。
- 主线审核通过后再合并回 `main`。

