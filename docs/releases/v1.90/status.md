# OpenFMS v1.90 状态

**状态:** 短窗正式故障矩阵已通过；重试决策与 50 台/2 小时长时运行待开始；未完成版本验收
**更新日期:** 2026-11-26
**已提交基线:** `4006019`（合并 Task 3 短窗故障矩阵；VERSION 仍为 v1.89）
**最新交接:** [故障矩阵](handoffs/fault-matrix-2026-11-26.md) / [smoke 审计](handoffs/smoke-audit-2026-11-26.md) / [测试验证交接](handoffs/test-verification-2026-11-24.md)

## 当前结论

- v1.89 已合并并推送：持续运行、Gateway 恢复、数据库恢复和组合业务链路有部分隔离证据，原计划矩阵未全部完成。
- v1.89 遗留的 50 台/2 小时、Redis 故障窗口和浏览器人工验收，列入 v1.90 的优先验收范围。
- v1.88 已将持久交付/重试机制列为独立架构任务；v1.90 先测量再决策，不预先承诺新消息基础设施。

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 交付状态与故障矩阵设计 | 设计草案完成，待审核 | [design.md](design.md)；已完成代码路径核对，尚未执行故障注入 |
| Task 2 隔离脚本与长时参数 | 短时基线与 Redis 重启校准通过；身份隔离与严格计数已修复，待扩展矩阵 | [Task 2 交接](handoffs/task2-interruption-calibration-2026-11-17.md)、[smoke 审计](handoffs/smoke-audit-2026-11-26.md)、`scripts/smoke-v190-interruption.sh` |
| Task 3 中断与恢复实测 | **短窗正式矩阵 7/7 PASS**（1 台/20s）；跨组件叠加与更长窗口待扩展 | [故障矩阵](handoffs/fault-matrix-2026-11-26.md)、[Task 3 交接](handoffs/task3-interruption-calibration-2026-11-17.md) |
| Task 4 最小诊断/重试决策与实现 | 待开始 | 依赖 Task 3 边界（ACK 前/PubSub 未覆盖） |
| Task 5 50 台/2 小时长时运行 | 待开始 | 依赖隔离环境和资源记录；短窗矩阵不能替代 |
| Task 6 回归、Docker 与收口 | 待开始 | 依赖前序任务 |

## 2026-11-24 测试验证补充

本轮重跑了 Go、Docker、浏览器全部功能验收测试，发现并修复了一个阻塞性问题：

- **JTT808 鉴权失败**：根因为模拟器凭据缓存（Docker volume）中的过期 token，导致 Gateway Redis 重启后模拟器跳过注册直接鉴权失败。上轮已通过清空凭据卷和 Redis 恢复；**代码级 fallback 已合并**（`da1d77c`，提交 `3d49474`）：仅在缓存 token 收到明确鉴权拒绝时清缓存并重连走完整注册→鉴权；网络/读写错误与显式 AuthToken 失败不触发盲目重注册。验证：client `-count=20`、race `-count=10`、全量 `scripts/test-go.sh` 通过；未跑真实 Redis Compose 集成（TCP fake gateway 已覆盖过期 token→拒绝→重注册→缓存刷新）。
- **JTT1078 EOF**：已定位并修复（`01edfe7` 合并）。根因为 JTT808 smoke 与长期 simulator 共用身份 `860000000002`，Gateway 单身份会话替换关闭旧连接；修复为拆出 `jtt808-demo.yaml`，未改 Gateway 会话语义。隔离验证通过，见 [JTT1078 EOF 修复交接](handoffs/jtt1078-eof-fix-2026-11-24.md)。
- **浏览器测试**：已修复并合并（`881edad`，提交 `5b367fc`）。根因为测试选择器/ARIA/fixture 选择未跟上 UI 演进，非产品回归。本轮实测基线为单元 2 失败（非旧交接所记 5 失败）、E2E 12 失败；修复后隔离栈单元 408/408、E2E 77/77，lint 通过。仅改 `web/` 测试文件。
- **Go flaky test**：已修复并合并（`80e1e18`，提交 `8c30d99`）。根因为 `StopReporting` 取消后旧 report goroutine 仍可能取新 session 发送一次定位（race 实证）；修复为 report loop 与 wire 发送路径增加 context 取消检查，测试改事件驱动等待并保留原断言。验证：目标 `-race -count=100`、runtime 包 `-count=20`/`-race -count=10`、全量 `scripts/test-go.sh` 通过。
- **smoke 身份与计数审计**：已修复并合并（`c799d50`，提交 `b2f6dc5`）。专用 identity `990000190001` + seed 绑定 demo device；拒绝共享 `deploy` 项目与重复身份；发送侧去重 vs DB `COUNT(DISTINCT (device_id,ts,ingest_seq))`，仅 gap=0 判 PASS 并输出失败原因。隔离 6s 基线 gap=0 PASS；Redis 故障场景对账跑通（本次缺口落在上报间未制造 gap）；全量 `test-go.sh` 通过。见 [smoke 审计交接](handoffs/smoke-audit-2026-11-26.md)。
- **Task 3 短窗正式故障矩阵**：已合并（`4006019`，提交 `a0b5510`）。7/7 格 gap=0 PASS：基线×2、Redis×2、Backend、Timescale、Gateway 各一次重启；Gateway 重启后观察到重新注册与新连接。独立 Compose 项目与卷，未动 `deploy`。边界：1 台/20s，不覆盖 ACK 前/PubSub/50 台 2 小时/跨故障叠加。见 [故障矩阵交接](handoffs/fault-matrix-2026-11-26.md)。

详见 [测试验证交接](handoffs/test-verification-2026-11-24.md)。

## 下一步

按顺序推进：1) ~~前置修复（浏览器/flaky/JTT808/smoke）~~（已完成）；2) ~~Task 3 短窗正式故障矩阵~~（已完成）；3) Task 4 重试/诊断决策（基于矩阵边界）；4) Task 5 50 台/2 小时；5) Task 6 回归收口。

短窗矩阵证明「发送日志 vs DB」在四类单组件重启下 gap=0，但不能证明 ACK 前丢失、Pub/Sub 未投递或长时容量。设计草案仍待独立审核。详见 [收敛交接](handoffs/consolidation-2026-11-19.md)。本轮不启动新实验、不提升 VERSION。
