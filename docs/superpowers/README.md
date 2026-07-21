# OpenFMS Superpowers Planning Archive

**状态:** Archived / Reference  
**范围:** 早期使用 Superpowers 工作流生成的 specs 和 plans  

---

## 1. 定位

`docs/superpowers/` 保存早期 AI 辅助开发过程中形成的详细设计和实施计划。它们对理解历史决策、任务拆分和实现路径有价值，但不再作为当前 OpenFMS 的主文档入口。

当前有效文档入口应优先使用：

- [Documentation Index](../README.md)
- [Blueprints](../blueprints/README.md)
- [Contracts](../contracts/README.md)
- [Releases](../releases/README.md)
- [Process](../process/README.md)

---

## 2. 内容分类

- [`specs/`](specs/)：历史设计说明、业务规则讨论结果和 UI / API / runtime 设计草案。
- [`plans/`](plans/)：历史实施计划、任务拆分、测试计划和提交节奏。

---

## 3. 使用规则

- 可以用于追溯“某个功能为什么这样设计”。
- 可以用于理解 v1.1-v1.28 左右的早期实现背景。
- 不能直接覆盖当前 Blueprints、Contracts、Releases 或 Process。
- 如果历史文档中的规则仍然有效，应迁移或总结到当前分类文档中。
- 后续新版本不再默认写入 `docs/superpowers/`。

---

## 4. 后续治理策略

本目录暂不批量移动，原因是：

- 文件之间存在大量相对引用。
- 旧版本 release/status 文档仍引用其中部分设计和计划。
- 保留路径稳定有利于历史追溯。

后续如需清理，可按版本段逐步处理：

1. 先确认该历史 spec/plan 是否已被 Blueprint、Contract 或 Release 文档吸收。
2. 已吸收的文档可在本 README 中标记为 superseded。
3. 未吸收但仍有价值的内容，应提炼到对应分类文档。
4. 不直接删除有决策价值的历史资料。

