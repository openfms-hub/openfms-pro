# 多 Agent 开发环境迁移清单

**状态:** Active

**更新日期:** 2026-09-23

**范围:** 从 Codex Desktop 接续到 Pi + Codex + OpenCode + Agy（Google Antigravity CLI）+ Herdr；不改变业务代码或运行数据。

## 1. 已完成的准备

- v1.87 已合并并推送，迁移前主线基线为 `c38b931`。接管应检查最新 main，不固定回退到此提交。
- [Agent 入口](../../AGENTS.md)、[协作交接协议](../process/multi-agent-handoff.md) 和本清单提供统一接续规则。
- [v1.87 交接](../releases/v1.87/handoff.md) 保存实现、测试、运行边界；本次合并推送授权不能解释为用户已单独报告人工验收通过。
- v1.88/v1.89 只有规划，见 [路线图](../releases/v1.87-v1.89-roadmap.md)，不能当作已实现。

2026-09-22 本机只读预检结果：

| 项目 | 结果 | 尚未证明的内容 |
| --- | --- | --- |
| Git、Docker、Node | PATH 可找到 | 新终端环境中的版本与兼容性仍需检查 |
| Pi、Codex、OpenCode、agy、Herdr | PATH 均可找到 | 登录、模型调用、规则加载、工具互通尚未验收 |
| Agy 身份 | 用户确认其为 Google Antigravity CLI | 本机 `agy` 启动器与参数映射尚未核对 |
| Docker Compose deploy | backend/gateway/redis/timescale/console healthy；frontend/simulator running | 此次仅检查运行状态，未重跑业务验收 |
| 当前会话 | `HERDR_ENV` 未设置 | 未从 Desktop 控制 Herdr 或启动新 Agent |

## 2. 新环境首次接管

先停止旧任务写入，在仓库根目录运行：

```sh
git status --short --branch
git log -5 --oneline
git worktree list
git fetch origin
git rev-list --left-right --count main...origin/main
docker compose -p deploy -f deploy/docker-compose.yml ps
```

工作区有改动、远程分叉或旧任务仍写入时，先记录并处理所有权，不自动覆盖或 reset。已有数据库和 Redis 保留，不运行 `down -v`。

逐一检查每种工具的官方帮助和实际版本，确认登录/模型访问、项目读写、Docker socket、依赖下载与 Git 权限；不在报告中输出环境变量全集或令牌。现有工具可执行文件存在，不等于当前模型调用已成功。

在每个新 Agent 中首先要求：

> 阅读仓库根目录 AGENTS.md，按链接读取工程协作、文档治理与本次计划。先回复当前分支、任务范围、Go 测试方式、共享 Docker 栈负责人及你准备执行的下一步；暂不修改代码。

核对其回答。Codex 的 AGENTS.md 加载规则可查 [官方文档](https://learn.chatgpt.com/docs/agent-configuration/agents-md)；其它工具分别按安装版本确认。不自动加载时，通过明确启动指令或该工具支持的项目配置引用同一份文件，不复制并长期维护多份规则正文。

Herdr 调度必须在 Herdr 管理的终端内核对 `HERDR_ENV=1`，再从 `herdr --help` 了解本机语法；不从外部会话操控用户当前焦点。此清单不预设各工具都支持自动启动或状态检测。

## 3. 运行和验证入口

在仓库根目录运行 Go 回归：

```sh
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc './scripts/test-go.sh -count=1 -timeout=120s'
```

必要的 Web 验证在 `web` 目录运行 `npm run test:unit`、`npm run build`；交互验收按测试指南准备浏览器和数据再执行，不能将空跑结果当作通过。参考 [测试指南](../testing.md)。

用户运行入口仍为 Web `http://localhost`、Console `http://localhost:8090`。只有集成负责人更新用户栈；专项从自己的 worktree 使用隔离测试环境。凭据与故障恢复说明见 [v1.87 操作说明](../releases/v1.87/operations.md)。

## 4. 首轮演练与通过条件

选择独立文档修订或小型测试任务，不直接安排多个 Agent 并行修改网关核心。

- [ ] 指定一个主协调者、一个实现者及审核者；明确持久 worktree、基线、分支和允许修改范围。
- [ ] 各 Agent 实际读取统一规则，登录与必要工具调用成功。
- [ ] 实现者完成小任务并提交，用交接文件通知主线。
- [ ] 审核者能读取目标提交并给出结论；如需修订，完成反馈往返。
- [ ] 中断后重启实现 Agent，能从 Git/文档恢复，不重复开发、不丢改动。
- [ ] 在新环境成功执行一次针对性 Docker 测试，记录命令、提交和结果；不影响用户栈。
- [ ] 主线独立检查并按授权集成，集中报告结果。

以上是待执行清单，不是已通过记录。演练结果写入 `docs/process/handoffs/`；通过后接续 v1.88，并继续遵守版本计划审批范围。

## 5. 2026-09-23 接管复核

仅记录可验证事实：

- 演练基线时 `main` 与 `origin/main` 均为 `974b81d`。
- 本机版本：Git 2.50.1、Docker 29.4.0、默认 Node 18.20.8。
- 工具版本：Codex 0.152.0、OpenCode 1.18.30、Agy 1.2.7、Herdr 0.9.1。
- Pi 0.86.1 在 `/opt/homebrew/bin/node` 26.7.0 下可启动；在当前默认 Node 18 下直接 `pi --version` 因 `enableCompileCache` 不可用而失败。PATH/Node 兼容仍待修复。
- `HERDR_ENV=1`；OpenCode 已通过 Herdr 完成规则读取、仓库写入和 checkpoint 提交。
- 本轮未完成、也未声称完成 Pi/Agy 模型调用验收。

## 6. 迁移边界

本次只准备仓库文件和只读环境核对；未安装/升级工具、修改全局配置、转移登录凭据或启动跨工具编排。权限提前按必要范围配置，不能用关闭全部保护代替减少例行确认。

同机迁移无需移动项目目录或重建数据库。若改为另一台机器，另行处理未跟踪的本地配置、持久数据备份与恢复、密钥安全传递及端口；仅 clone 仓库不会带走这些内容。
