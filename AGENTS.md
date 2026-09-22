# OpenFMS Agent 入口

本文件适用于本仓库的规划、实现、审核与交付任务。以用户当前明确授权和工具系统权限为准；仓库规则不能绕过系统审批。

## 开始工作

1. 核对当前目录、`git status --short --branch`、`git log -5 --oneline`，不要覆盖未提交改动。
2. 阅读 [工程协作准则](docs/engineering-collaboration-guidelines.md)、[文档治理规范](docs/documentation-governance-v1.md)。
3. 从 [版本索引](docs/releases/README.md) 找到本次任务的 plan/status，再按范围读取 [蓝图](docs/blueprints/README.md) 和 [契约](docs/contracts/README.md)。历史归档不是当前开发指令。
4. 多 Agent 工作先读 [协作与交接协议](docs/process/multi-agent-handoff.md)。更换工具时先读 [开发环境迁移清单](docs/operations/agent-environment-migration.md)。

## 产品与架构边界

- OpenFMS 是多设备融合的资产管理平台。一个资产可绑定多个设备；设备是数据来源，不能因此把一个资产重复展示为多个资产。
- 默认组织筛选是节点自身及全部子孙组织；页面筛选只能收窄全局范围。无有效 scope 不默认放权，任何业务查询都必须隔离 tenant。
- 模拟器只通过设备 wire protocol 接入 Gateway，不调用 Backend 业务写 API，不直接写业务数据库或 Redis。
- 保持自部署架构简单。未经设计确认，不增加 Kafka/NATS 等基础设施，不扩大到无业务目标的 CRUD 或 UI 重构。
- 协议、模拟器、网关及跨模块大任务优先独立持久 worktree；小修复可在任务分支处理。主线统一审核和集成。

## 实现与验证

- 沿用现有代码模式，保护用户改动；不擅自 reset、删库或删除 volume。
- 本机不依赖本地 Go。Go 格式化、测试与构建使用 Docker；测试入口是 `scripts/test-go.sh`，它本身需要容器内 Go 环境。
- Web 验证脚本见 `web/package.json`；涉及交互时实际浏览器体验，不能用 build 成功替代验收。
- 实现任务交付前按计划完成针对性测试、必要回归和 Docker 更新；只改文档时检查链接和内容，无需重建镜像。
- 共享用户栈 `deploy` 由集成负责人更新；专项使用独立 Compose 项目、端口、卷和镜像标识。
- 用户离线不阻止已授权范围内的实现、测试、修复和阶段提交；真正权限阻塞记录原因并继续不依赖该权限的工作。

## 文档与交付

- 新文档优先中文，保留必要技术术语；版本任务写入 `docs/releases/vX.YY/`，长期规则更新 Process/Blueprints/Contracts。
- 版本号以根目录 `VERSION` 为依据，按既有构建流程注入；不另设显示版本。
- 每个可恢复阶段本地提交。交付写清提交、验证、限制和下一步，不能把计划或旧测试当作本次已完成证据。
- 人工验收、主线审核、合并 main、远程推送分别记录，按当次授权执行；沉默不代表通过。
- Agent 之间交付用仓库文件与提交，不依赖聊天或终端历史。不得将密码、令牌、真实设备鉴权凭据写入 Git。
