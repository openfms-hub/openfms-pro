# 多 Agent 指定模型启动演练

- 状态：审核通过
- 负责人及接收者：Codex 主协调者负责启动验证、记录与审核；接收者为后续多 Agent 协调者、实现者和审核者。
- 计划与验收标准：验证 Herdr 启动不同 agent kind 时，可以通过 `--` 后的原生 CLI 参数指定模型或推理强度；记录 argv 事实和无法证明的边界。
- 基线提交：`b104798 docs: record qwen model selection rehearsal`
- 分支与持久 worktree：`main`；持久 worktree 为 `/Users/honsen/works/openfms-v2`。
- 审核目标提交：本 handoff 文件本身，主协调者审核后本地提交。
- 本轮变更范围与非目标：只记录启动演练事实；不修改业务代码、不运行 Docker、不运行测试、不变更数据库/Redis/Compose。

## 启动结果

| Agent | Herdr name | 指定模型/强度 | 启动命令要点 | Herdr argv 事实 | 结论 |
| --- | --- | --- | --- | --- | --- |
| Codex | `codex_sol_check` | `gpt-6-sol` | `herdr agent start ... --kind codex ... -- --model gpt-6-sol` | `["codex","--model","gpt-6-sol"]` | 模型参数已传给 Codex CLI |
| Pi | `pi_codexgw_gpt6_check` | provider `codex-gw`，model `gpt-6`，`medium` | `herdr agent start ... --kind pi ... -- --provider codex-gw --model gpt-6 --thinking medium` | `["pi","--provider","codex-gw","--model","gpt-6","--thinking","medium"]` | provider、模型与 thinking 参数已传给 Pi CLI |
| Qwen | `qwen37_map` | `qwen3.7-plus` | 已在 `qwen-model-start-rehearsal-2026-09-29.md` 记录 | `["qwen","--model","qwen3.7-plus"]` | 模型参数已传给 Qwen CLI |
| OpenCode | `opencode_mimo_check` | `opencode/mimo-v2.6-flash-free` | `herdr agent start ... --kind opencode ... -- --model opencode/mimo-v2.6-flash-free` | `["opencode","--model","opencode/mimo-v2.6-flash-free"]` | 免费 MiMo 模型参数已传给 OpenCode CLI |
| Agy | `agy_gemini_check` | `gemini-3.8-flash-medium`，`medium` | `herdr agent start ... --kind agy ... -- --model gemini-3.8-flash-medium --effort medium` | `["agy","--model","gemini-3.8-flash-medium","--effort","medium"]` | 模型与 effort 参数已传给 Agy CLI |

## 环境发现

- `qwen --help` 支持 `--model`；Herdr 启动 Qwen 时应显式传 `-- --model <model>`。
- `codex --help` 支持 `--model`；Herdr 启动 Codex 时应显式传 `-- --model <model>`。
- `opencode --help` 支持 `--model provider/model`；本机可列出 `opencode/longcat-2.5-preview-free`、`opencode/mimo-v2.6-flash-free`、`opencode/muse-spark-1.3-contributor-free` 等免费模型；当前偏好使用 `opencode/mimo-v2.6-flash-free`。
- `agy --help` 支持 `--model` 与 `--effort`；本机 `agy models` 可列出 `gemini-3.8-flash-medium` 等模型。
- 裸跑 `pi --help` 时当前 shell 默认 `node` 为 v18.20.8，会因缺少 `node:module.enableCompileCache` 失败；注入 Node 26 PATH 后可正常显示帮助。
- Herdr `pi` integration 本轮能正常启动，并返回 `pi --provider codex-gw --model gpt-6 --thinking medium` argv。后续若在非 Herdr shell 中使用 Pi，应确认 PATH 优先使用 Node 26。

## 更正记录

- 原始演练曾用 `pi --model openai/gpt-6-sol --thinking medium` 启动 Pi；用户确认 Pi 的模型提供者应为 `codex-gw`。曾补充启动 `pi_codexgw_check`，但该记录中的 `gpt-6-sol` 已被下方二次更正取代。
- 原始演练曾用 `opencode/longcat-2.5-preview-free` 启动 OpenCode；用户确认 OpenCode 免费模型偏好为 MiMo。已补充启动 `opencode_mimo_check` 并以 `opencode/mimo-v2.6-flash-free` 为后续默认偏好。
- 二次更正：用户确认 `codex-gw` provider 支持列表中没有 `gpt-6-sol`，应使用 `gpt-6`。已补充启动 `pi_codexgw_gpt6_check` 并以 `--provider codex-gw --model gpt-6 --thinking medium` 为 Pi 后续契约。

## 证据路径

- Qwen 单项演练：`docs/process/handoffs/qwen-model-start-rehearsal-2026-09-29.md`
- Herdr CLI 返回的 argv 已由主协调者在本轮记录；该记录证明参数传递到本地 CLI 进程，不等同于供应商侧模型路由审计。

## 已知限制

- 本轮没有让各 agent 执行工程任务，只验证启动参数传递与 interactive ready 状态。
- Herdr argv 证据不能证明远端供应商实际使用的模型；如需外部审计，应查看供应商日志、响应元数据或 CLI 调试日志。
- OpenCode/Agy 的模型列表探测需要访问各自日志目录或本地服务能力；本轮仅记录可用模型与启动参数，不改变仓库业务状态。
- 本轮未关闭新建 pane；保留现场以便后续人工观察或继续演练。

## 下一步及所需授权

1. 将各 Agent 的推荐角色、模型、启动命令、权限边界写入 `docs/process/agent-role-matrix.md`。
2. 后续正式派发任务前，主协调者必须记录 agent kind、实际模型、推理强度和 Herdr argv。
3. 未确认模型的 agent 产出只能作为参考，不能作为实现、审核或验收依据。
4. 若需要证明远端实际模型路由，另行授权读取对应 CLI 日志或供应商侧元数据。
