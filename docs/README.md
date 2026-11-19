# OpenFMS Documentation Index

OpenFMS 文档采用分类索引管理。`docs/README.md` 只作为总入口，不再承载全部版本流水。

---

## Primary Entry Points

- [产品说明与当前成熟度](product-overview.md)
- [AI 开发接手指南](process/ai-development-handoff.md)
- [Project Charter](../charter.md)
- [Contributing Guide](../CONTRIBUTING.md)
- [Agent 工作入口](../AGENTS.md)
- [开发环境迁移清单](operations/agent-environment-migration.md)
- [Documentation Governance v1](documentation-governance-v1.md)

---

## Categories

- [Blueprints](blueprints/README.md)
  长期产品和架构蓝图：数据模型、Web、Gateway、Pipeline、视频、多地图、报表、资产指令、AI Agent。

- [Contracts](contracts/README.md)
  工程契约：API、Schema、ERD、DDL、协议抽象、协议资料。

- [Releases](releases/README.md)
  版本计划、状态和路线图：Product Runtime v1.x 的计划、实现状态和验收记录。

- [Operations](operations/README.md)
  运行、部署、测试、模拟器、联调和排障。

- [Process](process/README.md)
  团队和 AI Agent 协作流程、文档治理、提交验收规则、代码规范。

- [Archive](archive/)
  历史资料和已归档 MVP 文档。

- [Superpowers Planning Archive](superpowers/README.md)
  早期 AI 辅助开发形成的 specs/plans 历史归档。

---

## Active Architecture Baseline

- [Data Model Blueprint v1](data-model-blueprint-v1.md)
- [Web Platform Blueprint v1](web-platform-blueprint-v1.md)
- [Gateway Ingestion Blueprint v1](gateway-ingestion-blueprint-v1.md)
- [Telemetry / Event Pipeline Blueprint v1](telemetry-event-pipeline-blueprint-v1.md)
- [Video And Media Blueprint v1](video-media-blueprint-v1.md)
- [Map And UI Platform Blueprint v1](map-ui-platform-blueprint-v1.md)
- [Report Center Blueprint v1](report-center-blueprint-v1.md)
- [Asset Command Blueprint v1](asset-command-blueprint-v1.md)
- [AI Agent Blueprint v1](ai-agent-blueprint-v1.md)
- [Simulator Console Blueprint v1](simulator-console-blueprint-v1.md)

---

## Current Release Line

- Current release documents are indexed in [Releases](releases/README.md).
- New release documents should use:

```text
docs/releases/vX.YY/plan.md
docs/releases/vX.YY/status.md
```

Historical `product-runtime-v1.xx-*.md` files remain in their current paths for link stability and are indexed from the Releases page.
