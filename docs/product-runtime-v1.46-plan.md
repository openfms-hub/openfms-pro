# Product Runtime v1.46 商用车队 Demo 验收基线计划

## 1. 定位

v1.46 是《OpenFMS 商用车队运营闭环 v1 规划》的阶段收口版本。

v1.43 已完成实时运营地图闭环，v1.44 已完成接入治理 Demo 闭环，v1.45 已完成 JT/T 808 多报警事件闭环。v1.46 不继续扩展新功能点，而是把这些能力整理成一条稳定、可复现、可解释的 Docker 默认演示基线。

本版本在主线会话执行，不拆专项 worktree。

原因：

- 主要目标是验收场景、seed、脚本、文档和现有链路一致性。
- 不新增新协议、不做网关重构、不做数据库重大结构变更。
- 需要保持产品口径、手动验收口径和 Docker 验证口径一致。

## 2. 核心目标

v1.46 要回答一个问题：

> 一个新开发者或潜在用户，能否在 Docker 环境中按一份文档稳定体验 OpenFMS 的商用车队业务闭环？

具体目标：

1. 固定默认 demo 租户、组织、资产、设备、司机、未知设备、轨迹、告警和媒体证据。
2. 固定验收账号、权限和组织范围。
3. 固定模拟器触发路径和 smoke 验证路径。
4. 固定 Web 手动验收路径。
5. 确保 Docker 一键启动后，用户不需要猜测“哪个资产有轨迹、哪个设备会上报、哪个告警可查看”。
6. 明确哪些数据来自 seed，哪些数据来自 simulator 运行。
7. 形成 v1.46 状态文档，作为后续 v1.47+ 业务迭代的稳定基线。

## 3. Demo 主场景

默认主场景继续使用当前已验收资产：

```text
租户：OpenFMS Demo
组织：上海城市配送车队 / 浦东运营部 / 浦东机场1车队
资产：沪A1002 / A1002
主协议：JT/T 808
已知终端身份：13800001002
未知终端身份：13999990001
```

业务链路：

```mermaid
flowchart LR
  A["Docker 启动"] --> B["Demo Seed"]
  B --> C["登录 Web"]
  C --> D["选择组织范围"]
  D --> E["地图查看沪A1002"]
  E --> F["运行 JT/T 808 simulator"]
  F --> G["刷新资产当前位置和轨迹"]
  G --> H["触发多类告警"]
  H --> I["告警列表和详情"]
  I --> J["确认 / 备注 / 关闭"]
  J --> K["审计日志追溯"]
```

## 4. 范围

### 4.1 做

- 更新 `VERSION` 为 `v1.46`。
- 复查 demo seed 与迁移后数据是否满足 v1.46 验收：
  - demo 租户存在。
  - demo 组织树存在。
  - `A1002 / 沪A1002` 存在且归属正确组织。
  - `13800001002` 正式设备身份存在并 active 绑定到 `A1002`。
  - `13999990001` 可进入 Unknown Devices 治理链路。
  - `A1002` 有足够轨迹点用于回放。
  - 告警数据可由 simulator / smoke 触发。
  - 至少存在媒体证据或明确媒体占位，用于告警详情解释。
- 新增或整理一份 v1.46 手动验收清单。
- 新增或整理一条 v1.46 smoke 脚本，把 v1.44 和 v1.45 的关键断言串起来。
- 检查 Web 中关键入口：
  - Dashboard。
  - Map。
  - Assets。
  - Track History。
  - Alerts。
  - Unknown Devices。
  - Devices。
  - Audit Logs。
- 检查时间线 / 日志排序规则是否影响告警详情首屏体验：
  - 默认最新优先。
  - 如改动很小，可在 v1.46 顺手实现告警详情时间线排序切换。
  - 如牵涉范围变大，则只记录为 v1.47 候选。
- Docker rebuild 并完成开发者自验。

### 4.2 不做

- 不新增新协议。
- 不做 JT/T 1078 视频上传闭环。
- 不做高德、百度、Google Maps SDK 正式接入。
- 不做 MapAdapter 正式实现。
- 不做通知编排扩展。
- 不做工单系统。
- 不做生产级压测和容量规划。
- 不做 shadcn、Radix、Tailwind 等 UI 框架迁移。
- 不做大规模 CRUD 优化。
- 不改变资产是业务主体、设备是数据来源的基本原则。

## 5. 数据与验收口径

### 5.1 Seed 数据

Seed 负责提供稳定的“静态基线”：

- 租户。
- 组织树。
- 账号、角色和权限。
- 资产档案。
- 设备档案。
- 设备身份。
- 资产与设备绑定。
- 司机档案和司机资产指派。
- 基础地图供应商配置。
- 可解释的媒体证据或媒体占位。

### 5.2 Simulator 数据

Simulator 负责提供“动态业务事实”：

- 位置上报。
- 轨迹点增长。
- 资产当前位置刷新。
- 多类 JT/T 808 terminal alarm。
- 已知设备链路。
- 未知设备链路。

Simulator 不应直接写数据库、Redis 或业务 API。

### 5.3 Smoke 数据

Smoke 脚本负责断言：

- backend ready。
- gateway 可接入。
- known device 上报后 telemetry 增长。
- asset state 刷新。
- `A1002` 地图和轨迹所需数据存在。
- unknown device seen count 可增长。
- 多类告警可生成。
- 告警关联资产和设备。
- 资产运营视图不因多个设备重复出现资产。

## 6. 任务拆分

### Task 1：v1.46 设计与验收口径收口

执行位置：主线会话。

内容：

- 新增本计划文档。
- 更新 docs 索引。
- 明确 v1.46 不扩展新业务模块，只做 Demo 验收基线。
- 明确手动验收主资产、主设备、主组织和主协议。

输出：

- `docs/product-runtime-v1.46-plan.md`

### Task 2：Demo 数据基线复查与轻量修正

执行位置：主线会话。

内容：

- 检查 migrations 和 seed 后的 demo 数据。
- 修正明显不利于验收的 demo 数据问题。
- 避免引入难以解释的大量假数据。
- 确保 `A1002` 是 v1.46 主验收资产。

验收：

- Docker 启动后，固定账号能看到固定组织范围。
- `A1002` 可在 Map、Assets、Track History、Alerts 中形成闭环。

### Task 3：v1.46 Smoke 脚本

执行位置：主线会话。

内容：

- 新增 `scripts/smoke-commercial-fleet-demo-v1.46.sh` 或等价脚本。
- 复用 v1.44 / v1.45 已有 smoke 能力，避免重复造脚本逻辑。
- 输出清晰阶段日志：
  - environment。
  - known device ingestion。
  - unknown device governance。
  - asset state。
  - track points。
  - alerts。
  - audit-ready context。

验收：

- 脚本在 Docker 环境下可重复执行。
- 失败时输出明确错误原因。

### Task 4：Web 手动验收路径校准

执行位置：主线会话。

内容：

- 确认关键页面入口和跳转稳定：
  - Map marker popup。
  - Asset Profile。
  - Track History。
  - Alert Detail。
  - Unknown Device Claim。
  - Device Profile。
  - Audit Logs。
- 修复阻断手动验收的小问题。
- 不做额外信息堆叠和过度 UI 设计。

验收：

- 用户按 v1.46 清单可完成一次完整业务演示。
- 页面版本号显示 `v1.46`。

### Task 5：状态文档与 Docker 自验

执行位置：主线会话。

内容：

- 新增 `docs/product-runtime-v1.46-status.md`。
- 记录完成范围、未做范围、自动化验证和手动验收点。
- Docker rebuild：
  - timescale。
  - redis。
  - backend。
  - gateway。
  - frontend。
  - simulator / simulator smoke。
- 执行 Go 测试、Web 单元测试和 v1.46 smoke。

建议验证命令：

```bash
docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway frontend
./scripts/smoke-commercial-fleet-demo-v1.46.sh
./scripts/smoke-ingestion-governance-v1.44.sh
./scripts/smoke-jtt808-alerts-v1.45.sh
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/go test ./internal/...'
cd web
npm run test:unit
npm run build
```

## 7. 手动验收清单

1. 登录 Web，确认版本号为 `v1.46`。
2. 选择组织范围：上海城市配送车队或其下级组织。
3. 打开 Dashboard，确认运营数据能按 scope 展示。
4. 打开 Map，确认 `沪A1002` 在地图中可见。
5. 点击 `沪A1002` marker，确认 popup 可查看资产信息并跳转资产详情。
6. 运行 simulator 或 v1.46 smoke，确认 `沪A1002` 最后上报时间刷新。
7. 打开 Track History，查询 `沪A1002`，确认有足够轨迹点可回放。
8. 打开 Alerts，确认存在 JT/T 808 多类告警：
   - SOS。
   - 超速。
   - 主电源断电。
   - 震动 / 异动。
9. 打开告警详情，确认资产、设备、位置、事件上下文存在。
10. 对告警执行确认、备注、关闭。
11. 打开 Audit Logs，确认关键处置操作有审计记录。
12. 打开 Unknown Devices，确认固定未知身份可用于治理验收。
13. 打开 Devices，确认 Claim 或已知设备可进入设备详情，并能看到绑定资产。
14. 确认地图、轨迹、告警均按资产展示，不因设备数量重复出现资产。

## 8. 成功标准

v1.46 完成后，OpenFMS 应具备一条清晰的商用车队 Demo 主线：

```text
Docker 启动 -> 登录 -> 组织范围 -> 地图 -> 协议上报 -> 轨迹 -> 告警 -> 处置 -> 审计
```

后续 v1.47+ 再在这条稳定基线上扩展：

- 告警详情时间线排序切换。
- 更完整的事件复盘视图。
- 地图运营中心增强。
- 报表和运营统计。
- 通知运行时闭环。
- 视频 / 多媒体与报警附件联动。
