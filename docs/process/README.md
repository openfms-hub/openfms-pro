# OpenFMS Process

团队和 AI Agent 协作流程文档入口。

## Active Process Documents

- [Documentation Governance v1](../documentation-governance-v1.md)
- [Engineering Collaboration Guidelines v1](../engineering-collaboration-guidelines.md)
- [多 Agent 协作与交接协议](multi-agent-handoff.md)
- [开发环境迁移清单](../operations/agent-environment-migration.md)
- [Resource Code Convention v1](../resource-code-convention-v1.md)

## Current Rules

- 采用“主线产品会话 + 专项 worktree 会话”协作模式。
- 专项会话完成后必须按固定交付信息通知主线验收；主线只能给出“通过、需修订、暂缓”三类结论，并负责合并和状态文档收口。
- 版本开发先计划、再实现、再测试、再 Docker 更新、再人工验收。
- 开发阶段及时本地提交到专项/版本分支；人工验收、合并 main、远程推送按当次授权分别处理。
- 用户不在电脑前时，已批准范围内的开发、测试和主线/专项审核直接推进；仅真正的决策或系统权限阻塞需要用户，具体规则见工程协作准则 10.1。
- 业务规则和工程经验需要沉淀到 Process，不只停留在聊天记录。
- 后续新版本计划优先使用 `docs/releases/vX.YY/plan.md`。
