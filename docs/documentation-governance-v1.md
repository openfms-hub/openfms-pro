# OpenFMS 文档治理规范 v1

**状态:** Active  
**范围:** docs 目录分类、文档生命周期、版本计划/状态文档流程、AI Agent 协作规则  

---

## 1. 目标

OpenFMS 已经进入持续产品迭代阶段，文档不能继续只按时间平铺在 `docs/` 根目录。文档治理 v1 的目标是：

- 让新开发者和 AI Agent 能快速判断哪份文档是当前依据。
- 保留历史版本计划和验收记录，但不让它们干扰当前架构判断。
- 明确蓝图、契约、版本计划、运行说明、流程规则和归档资料的边界。
- 后续每个版本按固定流程生成和更新文档。

---

## 2. 文档分类

### 2.1 Blueprints

长期产品和架构蓝图，回答“OpenFMS 长期应如何设计”。

目录入口：[`blueprints/README.md`](blueprints/README.md)

典型内容：

- 数据模型蓝图
- Web 平台蓝图
- Gateway 接入蓝图
- Telemetry / Event Pipeline 蓝图
- 视频与多媒体蓝图
- 地图与 UI 平台抽象蓝图
- 报表中心蓝图
- 资产指令下发框架蓝图
- AI Agent 蓝图

规则：

- 蓝图不是每个版本都新建。
- 当产品定位、架构边界、数据模型、运行机制发生长期变化时更新。
- 版本计划可以引用蓝图，但不能替代蓝图。

### 2.2 Contracts

工程契约，回答“接口、数据、协议、迁移应该长什么样”。

目录入口：[`contracts/README.md`](contracts/README.md)

典型内容：

- API Contract
- 数据模型 Schema
- ERD
- DDL / migration 计划和状态
- 协议抽象
- 具体协议资料

规则：

- Contracts 应尽量稳定、准确、可实现。
- 实现代码与契约不一致时，应同步修正文档或明确标注兼容期。
- 版本计划中涉及 API、DDL、协议行为变化时，应检查是否需要更新 Contracts。

### 2.3 Releases

版本计划、状态、路线图，回答“某个版本做什么、做完了什么、如何验收”。

目录入口：[`releases/README.md`](releases/README.md)

规则：

- 后续新版本优先放入 `docs/releases/vX.YY/plan.md` 和 `docs/releases/vX.YY/status.md`。
- 当前已有 `product-runtime-v1.xx-*.md` 暂保留原路径，通过 release index 归类。
- 每个版本必须包含：
  - 版本目标
  - 实现范围
  - 非目标
  - 验收点
  - 测试要求
  - 实现状态

### 2.4 Operations

运行、部署、测试、联调、排障文档，回答“项目如何跑起来、如何验证、出问题如何查”。

目录入口：[`operations/README.md`](operations/README.md)

典型内容：

- Docker / OrbStack 本地运行
- 测试指南
- 模拟器运行与验收
- 故障排查
- smoke test
- 开发环境说明

规则：

- 面向使用者和开发者，避免只写实现细节。
- 每次 Docker、测试、模拟器或部署方式变化时同步更新。

### 2.5 Process

人和 AI Agent 的协作规则，回答“我们如何规划、开发、验收、提交”。

目录入口：[`process/README.md`](process/README.md)

典型内容：

- 主线产品会话 + 专项 worktree 会话规则
- 版本规划流程
- 手工验收流程
- 本地提交与远程推送规则
- UI / 表单 / Resource Workspace 规则
- 文档更新规则

规则：

- Process 文档是团队协作约束，优先级高于临时口头习惯。
- 如果一次迭代暴露出可复用经验，应沉淀到 Process，而不是只留在聊天记录。

### 2.6 Archive

历史归档，回答“旧资料在哪里，是否还作为当前依据”。

目录入口：[`archive/`](archive/)

规则：

- 不删除有追溯价值的历史资料。
- 已被替代的文档必须明确归档，不作为当前实现依据。
- 归档文档可以用于理解历史背景，但不能覆盖当前 Blueprints / Contracts / Process。

### 2.7 Superpowers Planning Archive

`docs/superpowers/` 是早期 AI 辅助开发形成的 specs/plans 归档区。

规则：

- 保留原路径，避免破坏历史 release 文档和内部相对链接。
- 标记为 Archived / Reference。
- 后续新版本计划不再默认写入该目录。
- 有长期价值的内容应提炼到 Blueprints、Contracts 或 Process。
- 有版本验收价值的内容应提炼到 Releases。

---

## 3. 文档生命周期

| 状态 | 含义 | 使用规则 |
| --- | --- | --- |
| Active | 当前有效 | 可作为设计、开发、验收依据 |
| Draft | 草案 | 可讨论，不能直接作为最终实现依据 |
| Superseded | 已被替代 | 保留历史，但必须链接到替代文档 |
| Archived | 已归档 | 仅作历史参考 |

文档头部建议包含：

```markdown
**状态:** Active
**范围:** ...
**替代:** ...
**被替代:** ...
```

---

## 4. 版本文档标准流程

后续版本按以下流程执行：

```text
1. 讨论并形成共识
2. 判断是否影响长期蓝图或契约
3. 输出 release plan
4. 开发实现，并按可恢复阶段本地提交
5. 自动测试
6. Docker demo 更新
7. 人工验收
8. 更新 release status
9. 本地提交验收收口记录，按当次授权合并 main
10. 用户决定是否推送远程
11. 如有长期规则变化，同步更新 blueprint / contract / process
```

---

## 5. 新版本文档命名规则

从文档治理 v1 生效后，推荐新版本使用目录结构：

```text
docs/releases/
  v1.69/
    plan.md
    status.md
  v1.70/
    plan.md
    status.md
```

如果一个版本包含较大设计，可增加：

```text
docs/releases/v1.70/design.md
docs/releases/v1.70/acceptance.md
```

不再建议继续在 `docs/` 根目录新增 `product-runtime-v1.xx-plan.md`。

---

## 6. 索引规则

- `docs/README.md` 是总入口，只保留分类入口和最关键主文档。
- 分类目录中的 `README.md` 负责列出本类文档。
- 旧文档如果暂不迁移，分类索引可先链接到旧路径。
- 迁移文档路径时，必须同步检查内部相对链接。

---

## 7. 当前迁移策略

本次治理采用“索引先行、路径渐进迁移”：

- 先新增分类目录和分类索引。
- 暂不批量移动旧文档，避免破坏历史链接。
- 暂不批量移动 `docs/superpowers/`，将其作为历史 AI planning archive 保留。
- 后续新文档按新目录写入。
- 旧文档在需要修改时，再按分类逐步迁移。

---

## 8. 平台规则

后续开发中，任何 AI Agent 或开发者都应遵循：

- 讨论形成长期共识后，优先更新 Blueprints 或 Process。
- 接口、数据结构、协议行为变化后，优先检查 Contracts。
- 每个版本完成后，必须更新 Release Status。
- Docker 验收、模拟器验收、人工验收经验，应沉淀到 Operations 或 Process。
- 不把版本流水账写进长期蓝图。
- 不把临时实现细节当作长期架构原则。
