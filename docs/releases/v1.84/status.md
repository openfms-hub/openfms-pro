# Product Runtime v1.84 状态

**状态:** 已实现，等待人工验收  
**主题:** 真实设备接入准备状态  
**范围:** Web 接入诊断 / 接入准备状态 / 版本号 / 文档索引  

## 1. 完成内容

- `VERSION` 更新为 `v1.84`。
- 接入诊断列表新增“接入准备”列。
- 接入诊断抽屉新增“接入准备检查”区域。
- 接入准备状态覆盖：
  - 已就绪。
  - 需认领。
  - 未绑定资产。
  - 无遥测。
  - 链路不完整。
  - 最近有错误。
- 接入准备检查项覆盖：
  - 是否正式设备。
  - 是否有协议身份。
  - 是否绑定资产。
  - 是否有 telemetry 入库。
  - 是否有协议 / Gateway / Backend 三阶段链路。
- 更新中英文文案。
- 更新 v1.84-v1.86 计划文档和 Releases 索引。

## 2. 非目标

本版本未做：

- Gateway / Simulator / codec 改动。
- 数据库结构调整。
- API 契约调整。
- 新协议实现。
- Web 大规模 UI 重构。

## 3. 验证记录

- 前端定向测试通过：

```bash
npx vitest run src/test/pages/IngestionDiagnostics.test.tsx src/test/version.test.ts src/test/i18n/i18n.test.ts
```

- 前端生产构建通过：

```bash
npm run build
```

- Web 全量单元测试通过：

```bash
npm run test:unit
```

结果：51 个测试文件、408 项测试通过。

- Docker frontend 已重建并启动：

```bash
docker compose -f deploy/docker-compose.yml up -d --build frontend
docker compose -f deploy/docker-compose.yml ps
```

结果：`backend` healthy，`frontend` running，`gateway` healthy，`redis` healthy，`timescale` healthy，`simulator-console` healthy。

## 4. 人工验收点

建议重点验收：

1. Web 左上角版本号显示 `v1.84`。
2. 打开“接入诊断”，确认列表中出现“接入准备”列。
3. 查看正式设备，例如 `13800001002`，确认准备状态与实际链路一致。
4. 查看 Unknown Device，确认显示“需认领”。
5. 打开诊断抽屉，确认“接入准备检查”区域可读。
6. 对无资产绑定或无 telemetry 的设备，确认状态提示能解释为什么资产地图不会更新。

## 5. 后续

v1.85 将进入 JT/T 808 真实设备联调闭环。若联调暴露 Gateway / Simulator / codec 缺口，应通知 `02 - 网关及模拟器` 专项 worktree 执行。
