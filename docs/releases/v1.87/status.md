# OpenFMS v1.87 状态

**状态:** 主线预审不通过，专项修订与完整恢复中
**用户授权:** 2026-09-10，按 v1.87-v1.89 路线图开始正式工作  
**主线准备分支:** `codex/v1.87-lifecycle-review`  
**专项分支:** `codex/v1.87-gateway-lifecycle`
**持久工作树:** `/Users/honsen/Documents/works/openfms-v2-worktrees/v187-gateway-lifecycle`
**当前提交:** `a6ab047`（Simulator 共享凭据与严格握手）；之前检查点 `11eb9bc`、状态生命周期修订 `105d805`
**当前阶段:** v1.87 范围冻结，恢复模拟器凭据链路并补齐验证

| 任务 | 状态 | 说明 |
| --- | --- | --- |
| Task 1 接入设计 | 已按主线意见修订 | 不改 Redis 持久策略；采用标准结果码、绝对握手期限、原始目标缓存键和每条目跨进程锁 |
| Task 2 握手与凭据 | 实现恢复中 | Redis 摘要凭据和 Gateway 握手已恢复；协议与 Redis 测试仍需补齐 |
| Task 3 会话隔离与期限 | 定向修订通过 | 协议隔离、身份约束和期限已恢复；状态发布竞态采用有界 identity state，编译和 race 10 轮通过 |
| Task 4 模拟器链路 | 已恢复并阶段提交 | `a6ab047`：凭据文件、动态注册、直接鉴权、CLI/Console 共享缓存及并发首连均通过测试 |
| Task 5 协议及端到端验证 | 待重跑 | 清理前旧结果不作为新证据；需全量、race、Redis、顺序回归、wire probe 和隔离 smoke |
| Task 6 文档与 Docker 交付 | 待完成 | 需更新 VERSION、兼容矩阵、运维指南、状态，重建三镜像；用户 Docker 由主线统一更新 |

## 当前证据

- 主线全目标编译检查已通过，预审发现的 `buildRegistrationAck` 旧签名已修复。
- `internal/infra/config`、`internal/gateway/session`、`internal/gateway/codec/jtt808` 定向测试通过。
- `internal/gateway/session` race 测试 10 轮通过，包含阻塞 offline 后重连顺序和 1000 身份 churn 回收。
- 模拟器凭据文件、动态注册/鉴权、直接鉴权、`bad_auth` 不覆盖缓存和 runtime 定向测试通过；并发首连指定路径使用 credential create 屏障后 10 轮通过。模拟器全套功能测试通过，credentialfile/jtt808client/runtime race 3 轮通过。

## 剩余与阻塞

当前没有等待用户批准的操作，也没有需要用户决策的技术阻塞。此前实际权限操作为 WIP 本地提交和 `git worktree move`，均已批准并完成；系统后续若要求新权限仍按工具审批。尚需完成：Gateway/Redis/Server 正反测试、全量 Go/vet、独立 wire probe、隔离 CLI/Console/Gateway 重启 smoke、版本与操作文档、三镜像按最终提交重建及摘要记录。清理前的镜像与测试结果仅供回归参考，不作为本次正式验收证据。

本地用户 Docker 栈保持原验收版本。专项不 push、不合并 main、不更新用户 `deploy-*`；最终由主线统一交付人工验收。真实设备型号/固件验收仍未完成。
