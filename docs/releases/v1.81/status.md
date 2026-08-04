# Product Runtime v1.81 Unknown Device 验收闭环状态

**状态:** Implemented  
**分支:** `main`  
**版本:** `v1.81`

## 已完成

- Demo 验收中心新增“未知设备治理”卡片。
- 推荐验收路径新增“处理未知设备”步骤，入口指向 `Unknown Devices` 的 `new` 状态列表。
- Demo 验收中心接入 Unknown Devices 列表数据，用于显示当前新未知设备数量。
- 根目录 `VERSION` 更新为 `v1.81`。
- Docker Compose 中 Simulator Console 默认构建版本更新为 `v1.81`。

## 验收边界

- v1.81 不新增 Simulator Console 控件，不改变 Simulator Console 独立边界。
- Simulator Console 仍只能通过 JT/T 808 wire protocol 接入 Gateway。
- 本版本不引入新的业务表、消息中间件或 Web 大规模 UI 调整。
- Unknown Device 的 Claim、资产绑定、接入诊断能力复用既有 API 与页面能力；本版本重点是把验收入口标准化。

## 自动验证

- `npx vitest run src/test/pages/DemoScenarios.test.tsx src/test/pages/UnknownDevices.test.tsx` 通过。
- `npm run test:unit` 通过，51 个测试文件、408 个用例。
- `npm run build` 通过。
- `docker compose -f deploy/docker-compose.yml --profile demo --profile simulator-console up -d --build` 通过。
- `curl -fsS http://localhost:8080/ready` 通过。
- `docker exec deploy-simulator-console-1 wget -q -O - http://127.0.0.1:8090/api/build-info` 返回 `v1.81`。
- `docker exec deploy-frontend-1 wget -q -O - http://127.0.0.1/` 可读取前端首页。

说明：`npm run test -- DemoScenarios.test.tsx UnknownDevices.test.tsx` 中 17 个用例通过，但该脚本默认启用全局 coverage 阈值；只跑局部文件时 coverage 总量低于全局阈值，因此不作为本次针对性验证命令。

## 人工验收建议

1. 打开 OpenFMS Web，确认左侧 `Demo 验收` 可进入。
2. 确认版本显示为 `v1.81`。
3. 在 Demo 验收中心看到“未知设备治理”卡片。
4. 点击“未知设备治理”，确认进入 `Unknown Devices` 且默认筛选 `new`。
5. 打开 `http://localhost:8090`，使用 Simulator Console 的 Unknown Device 模板生成并连接设备。
6. 在 Unknown Devices 页面看到该未知设备。
7. 执行 Claim，选择型号并可绑定资产。
8. Claim 后再次上报，确认接入诊断、地图或资产详情能看到正式设备/资产上下文。
9. 查看 Audit Logs，确认 Claim 或绑定操作有记录。
