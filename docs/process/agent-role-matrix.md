# 多 Agent 角色矩阵

**状态:** Active  
**范围:** Codex、Pi、Qwen、OpenCode、Agy 在 Herdr 下的默认角色、模型启动契约与权限边界  
**依据:** [多 Agent 协作与交接协议](multi-agent-handoff.md)、[开发环境迁移清单](../operations/agent-environment-migration.md)

## 1. 目标

本文件把多 Agent 演练结果固化为长期协作规则，避免更换机器、终端、Herdr session 或模型配置后丢失默认分工。

本文件只定义默认角色和启动契约；具体版本任务仍以 `docs/releases/vX.YY/plan.md`、`status.md` 和专项 handoff 为准。

## 2. 默认角色

| 工具 | 默认定位 | 推荐模型 / 参数 | 适合任务 | 禁区与限制 |
| --- | --- | --- | --- | --- |
| Codex | 主力、主协调、核心实现、最终审核 | `gpt-6-sol` 或当次指定 GPT 模型 | 版本边界判断、核心代码实现、主线审核、提交收口、复杂故障分析 | 不应同时让多个 Codex 写同一目录；高风险合并、Docker 更新和推送仍按用户授权执行 |
| Pi | 小巧灵活的副手、快速第二视角 | provider `codex-gw`，model `gpt-6`，`--thinking medium` | 轻量复核、方案第二意见、短任务分析、文档一致性检查 | 不作为唯一最终审核；非 Herdr shell 使用前确认 Node 26 PATH |
| Qwen | 稳定清单执行者、只读梳理者 | `qwen3.7-plus` | 代码路径图、测试矩阵、文档整理、只读事实梳理 | 不独立决定架构和合并；必须区分事实与推断 |
| OpenCode | 低成本边缘任务工位 | `opencode/mimo-v2.6-flash-free` | 简单文档、格式整理、低风险探索、可丢弃草稿 | 不承担核心 Gateway/Simulator/Telemetry 实现；输出必须经 Codex 或 Pi 审核 |
| Agy | 备用 Agent、特定场景验证 | `gemini-3.8-flash-medium --effort medium` 或当次指定模型 | 备用复核、Google Antigravity CLI 相关探索、低风险对照验证 | 不默认参与主线；启动和模型列表可能需要本地日志/语言服务权限 |

## 3. Herdr 启动契约

正式派发任务前，主协调者必须记录 agent kind、模型、provider、thinking/effort 和 Herdr `argv`。未确认模型的 agent 产出只能作为参考，不能作为实现、审核或验收依据。

默认启动示例：

```sh
herdr agent start codex_main --kind codex --pane <pane-id> -- --model gpt-6-sol
herdr agent start pi_reviewer --kind pi --pane <pane-id> -- --provider codex-gw --model gpt-6 --thinking medium
herdr agent start qwen_map --kind qwen --pane <pane-id> -- --model qwen3.7-plus
herdr agent start opencode_mimo --kind opencode --pane <pane-id> -- --model opencode/mimo-v2.6-flash-free
herdr agent start agy_check --kind agy --pane <pane-id> -- --model gemini-3.8-flash-medium --effort medium
```

Herdr 返回的 `argv` 只能证明参数传递到本地 CLI 进程，不等同于供应商侧模型路由审计。如需证明远端实际模型，必须另行查看 CLI 调试日志、供应商日志或响应元数据。

## 4. 派发规则

- 初期保持一个主协调者、一个实现者，按需增加审核者。
- 主协调者默认使用 Codex；跨模块设计、合并判断和状态收口不得交给低成本 Agent 单独完成。
- Qwen 和 OpenCode 优先接收窄范围、低风险、输出格式明确的任务。
- Pi 适合做快速复核和第二视角，不替代主协调者的最终判断。
- Agy 默认备用；只有任务明确需要或用户指定时才纳入组合。
- 一个工作目录同一时刻只有一个写入者；只读梳理可以在主线目录完成，代码实现优先使用专项分支或持久 worktree。

## 5. 交付要求

每个 Agent 的交付必须落到仓库文件、提交或明确测试证据中，不能依赖聊天或终端历史。

实现者或只读梳理者的 handoff 至少说明：

- 实际启动模型、provider、thinking/effort 和 Herdr `argv`。
- 本轮范围与非目标。
- 修改文件、证据路径或只读梳理路径。
- Docker、数据库、Redis、Compose 影响。
- 已知限制、推断与事实的区分。
- 工作区是否干净。
- 下一步及所需授权。

## 6. 当前演练证据

- [组合 A 小任务演练](handoffs/combo-a-rehearsal-2026-09-29.md)
- [Qwen v1.88 Task 1 只读路径梳理](handoffs/qwen-v188-task1-readonly-map-2026-09-29.md)
- [Qwen 指定模型启动演练](handoffs/qwen-model-start-rehearsal-2026-09-29.md)
- [多 Agent 指定模型启动演练](handoffs/agent-model-start-matrix-2026-09-29.md)
