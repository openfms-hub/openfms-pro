# v1.87 工作环境迁移交接

**日期：** 2026-09-22
**状态：** 开发、主线审核、自动验收及 Docker 交付完成；已按用户指令合并本地 main 并获远程推送授权，用户人工验收结果待确认。

**交付补记（2026-09-22）：** 已推送远程 main，并核对远程与本地一致为 `c38b931`。跨工具接管另见 [开发环境迁移清单](../../operations/agent-environment-migration.md)；以最新主线为接续入口。

## 接续位置

| 项目 | 当前值 |
| --- | --- |
| 主线工作目录 | `/Users/honsen/Documents/works/openfms-v2` |
| 当前分支 | `main`，已快进合并 `codex/v1.87-lifecycle-review` |
| 最终运行时代码提交 | `4832059`；后续提交为测试/文档收口 |
| 当前用户运行栈 | Compose project `deploy`，配置 `deploy/docker-compose.yml` |
| Web / Console | `http://localhost` / `http://localhost:8090` |
| 专項工作目录 | `/Users/honsen/Documents/works/openfms-v2-worktrees/v187-gateway-lifecycle` |
| 专项分支 | `codex/v1.87-gateway-lifecycle` |

专项已暂停编辑。主线已合入专项至 `2fb677b`，后续主线实现以审核分支为准。专项 `d887c59` 是未完成的自动重连 WIP，不可再直接合入；其思路由主线修订为 `0514025`，并由专项只读复核。

## 新环境首先读取

1. `docs/engineering-collaboration-guidelines.md`：主线/专项职责、批准边界和用户离线时的执行规则。
2. `docs/documentation-governance-v1.md`：文档目录与更新标准。
3. 本版 `status.md`、`acceptance.md`、`operations.md`：实际完成证据、镜像、剩余人工验收及复跑命令。
4. `docs/releases/v1.87-v1.89-roadmap.md`：后续方向，不能把已规划解释为已实现。

## 接管前核对

```sh
git status --short --branch
git log -8 --oneline
git worktree list
docker compose -p deploy -f deploy/docker-compose.yml ps
```

不依赖 Desktop 会话历史重建任务。迁移到 Herdr、Pi 或 Codex CLI 后，仍沿用同一 Git 仓库、独立 worktree 与主线审核流程；不让多个 Agent 同时编辑同一工作目录。切换前确认旧任务停止编辑，保留本地阶段提交。具体新工具安装、模型配置与权限配置尚未执行，不在本版交付中声称已迁移完成。

本机没有 Go 环境，继续在 Docker 中验证。不要重置数据库、Redis 或删除用户 volume 来“恢复环境”。模拟器仅通过设备协议接入 Gateway。

## 下一步

- 用户按 status.md 做三项短验收。
- 本地 main 已包含 v1.87；用户于 2026-09-22 明确授权本轮远程推送。
- 迁移接管时核对本地 HEAD 与远程 main，避免使用旧审核分支或专项 WIP 继续开发。
- 再接续 v1.88；不用重复实现本版已完成内容。
