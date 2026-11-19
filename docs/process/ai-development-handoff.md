# OpenFMS AI 开发接手指南

**状态:** Active

**更新日期:** 2026-11-19
**用途:** 无需依赖聊天历史即可接管；路径与运行状态是本机快照，新环境必须重查。

## 先建立共同认识

先读 [产品说明](../product-overview.md)。当前 VERSION 是 v1.89，main 已包含部分 v1.90 设计和测试校准；版本号、已合并代码和完成验收是不同概念。不要从版本号推断整个平台成熟度，不要直接开始新版本或重构。

按顺序读取：

1. [AGENTS.md](../../AGENTS.md)、[工程协作准则](../engineering-collaboration-guidelines.md)、[文档治理](../documentation-governance-v1.md)。
2. [协作交接协议](multi-agent-handoff.md)、[环境迁移清单](../operations/agent-environment-migration.md)。Agy 指 Google Antigravity CLI；Pi 启动须显式指定合适的 Node 版本，不能依赖机器默认 PATH。
3. [版本索引](../releases/README.md)、[v1.89 状态](../releases/v1.89/status.md)、[v1.90 状态](../releases/v1.90/status.md)、[本次收敛记录](../releases/v1.90/handoffs/consolidation-2026-11-19.md)。
4. 按任务读 [蓝图索引](../blueprints/README.md)、[契约索引](../contracts/README.md)，再读对应实现和测试。蓝图描述长期方向，不能作为完成证明。

## 架构与代码入口

设备或模拟器经 wire protocol 进入 Gateway，经 Redis Pub/Sub 到 Backend，持久化到 PostgreSQL/TimescaleDB/PostGIS，再通过 API/WebSocket 服务 React Web。当前是 best-effort 链路，ACK 不等于业务数据已提交。

| 位置 | 职责 |
| --- | --- |
| `cmd/gateway/`、`internal/gateway/` | 协议解析、会话、鉴权与上下行 |
| `cmd/simulator/`、`internal/simulator/` | 设备模拟；只走协议接入，不直接写 DB、Redis 或业务 API |
| `cmd/`、`internal/service/` | 服务启动、业务逻辑、Repository；具体入口按代码检索 |
| `web/src/App.tsx`、`web/src/` | 页面路由与 Web 交互 |
| `migrations/` | 数据库迁移 |
| `deploy/` | Compose、镜像与模拟配置 |
| `scripts/` | 回归、smoke、备份恢复与版本验收入口 |

所有业务查询隔离 tenant；组织筛选默认节点自身加全部子孙，页面范围只能收窄全局范围。一个资产可绑定多个设备，不能重复显示为多个资产。保持自部署架构简单，不擅加 Kafka/NATS 等设施。

## 本机状态与验证

主仓库在 `/Users/honsen/works/openfms-v2` 的 main；当前会话工作树 `/Users/honsen/.codex/worktrees/v189-sustained-runtime/openfms-v2` 是 detached `6800563`，落后于主仓库，不要误当最新代码继续实现。先核对 `pwd`、`git status --short --branch`、`git log -5 --oneline`、`git worktree list` 及远程分支。旧 worktree 全部保留，是否有新改动需逐一核对，不能批量删除。

本机不依赖本地 Go。按环境清单用 Docker 执行 `scripts/test-go.sh`；Web 脚本查看 `web/package.json`，交互必须浏览器验收。共享 `deploy` 栈由集成负责人更新，专项使用独立 Compose 项目、端口、卷和镜像。不得删库、删 volume 或覆盖用户改动。Git 同步不包含本地数据库、密钥和未跟踪配置。交付前必须执行 [交付前运行一致性检查](../operations/delivery-gate.md)，确认源码、远程、运行 bundle 和用户登录入口是同一提交。

截至本次快照，名称含 openfms 的测试容器均为停止状态，本次没有启动或更新用户运行栈。网络访问曾在沙箱中因本地代理失败，授权的沙箱外 GitHub 访问成功；接手仍须实测，不修改全局配置绕过审批。

## 下一位 AI 应先处理什么

1. 审计 `scripts/smoke-v190-interruption.sh`：排除残留模拟器、并发同身份发送，明确启动就绪、故障起止、恢复判定与清理；报告绑定实际提交和是否 dirty，持久保存必要证据。现有 `PASS` 仅是 sent 和 DB delta 大于零，不能用于数据完整性验收。
2. 独立审核 `v1.90/design.md`。TCP write 不等于设备实际收到 ACK；诊断存储是快照而非逐事件日志；未知设备处理返回 nil 不一定表示 telemetry 已提交；多记录协议的 frame/event 单位不同；当前 NormalizedTelemetry 缺少统一关联 ID。不能把不同口径的计数直接相减作为丢失量。
3. 入口可信后执行正式故障矩阵，记录 ACK、发布、消费和提交的可证明边界。窗口化 DB 统计不能排除同身份并发污染，既有异常计数根因未定。
4. 基于证据决定是否需要重试/补偿，设计需覆盖 ACK 持久化边界、幂等、队列上限、过期与失败顺序，再实现最小方案。不要用单次重连掩盖数据丢失。
5. 补 50 台/2 小时、浏览器人工验收及具备条件后的真实设备验收。v1.89 恢复脚本守卫只检查部分表、seed 事务性与 YAML 解析假设仍有改进空间；v1.88 Repository 全包真实 DB 测试曾有数据/约束问题，需复核，不默认全部通过。

继续采用主线协调、专项持久 worktree、独立审核。完成实现、测试、人工验收、审核、合并与推送分别记录；历史测试不能代替新提交验证。

## 可直接交给新 AI 的启动指令

> 你接管 OpenFMS。先读 AGENTS.md 和 docs/process/ai-development-handoff.md，再读 docs/product-overview.md、版本索引及 v1.89/v1.90 status。核对主仓库、当前工作树、未提交改动、远程差异及 Docker 状态。当前 VERSION v1.89，v1.90 仅部分校准，不得报告已完成。先提交真实状态、证据缺口与一个范围明确的下一任务，再按已有授权推进；不要重复开发已完成能力。Go 全用 Docker，不删库或 volume，不覆盖用户改动，不凭蓝图或旧测试认定功能已验收。业务底层任务使用独立持久 worktree，并安排独立审核。不要未经设计改变交付语义或增加基础设施。
