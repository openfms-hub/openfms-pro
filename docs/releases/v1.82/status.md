# Product Runtime v1.82 正式设备接入验收闭环状态

**状态:** Implemented  
**分支:** `main`  
**版本:** `v1.82`

## 已完成

- Demo 验收中心新增“正式设备接入”卡片。
- 推荐验收路径新增“验证正式设备接入”步骤，入口指向 `Ingestion Diagnostics` 并带 `13800001002` 关键词。
- 新增正式 JT/T 808 设备 smoke 脚本：`scripts/smoke-formal-device-ingestion-v1.82.sh`。
- 新增专用 simulator 配置：`deploy/simulator/formal-jtt808-demo.yaml`。
- 根目录 `VERSION` 更新为 `v1.82`。
- Docker Compose 中 Simulator Console 默认构建版本更新为 `v1.82`。

## 关键验证结论

v1.82 smoke 使用正式 demo 身份 `13800001002` 通过真实 JT/T 808 wire protocol 接入 Gateway。

验证结果：

- 正式 telemetry 从 `77896` 增长到 `77906`。
- `asset_state_snapshots.last_telemetry_at` 推进。
- `ingestion_link_snapshots.last_telemetry_written_at` 推进。
- 已建档正式 identity 对应的 `unknown_devices.seen_count` 保持 `20`，没有因为正式设备上报而增长。
- asset state 的 `current_device_id` 仍指向当前资产的 active binding。

## 实现说明

本版本没有新增核心表，也没有改 Gateway 协议解析。

实现中确认了一个重要细节：

- JT/T 808 wire header 会将 11 位终端号补为 12 位 BCD，例如 `13800001002` 在 header 中可表现为 `013800001002`。
- OpenFMS 业务侧正式设备接入验收仍以规范化后的 `13800001002` 为主。
- 专用 simulator 配置使用 `seed_identity_type: phone` 与现有 demo 规则保持一致，避免把 wire padding 误判为业务 identity 不一致。

## 验收边界

- v1.82 不处理复杂“多设备融合可信度决策”。
- v1.82 不实现 JT/T 1078 真实媒体流。
- v1.82 不做 Web 大规模 UI 重构。
- v1.82 不引入 Kafka、NATS 或其它重型中间件。
- Simulator Console 仍保持独立开发与联调工具定位，不直接写业务 DB/API。

## 自动验证

- `sh -n scripts/smoke-formal-device-ingestion-v1.82.sh` 通过。
- `npx vitest run src/test/pages/DemoScenarios.test.tsx` 通过。
- `npm run build` 通过。
- `npm run test:unit` 通过，51 个测试文件、408 个用例。
- `docker compose -f deploy/docker-compose.yml --profile demo --profile simulator-console up -d --build frontend simulator simulator-console` 通过。
- `./scripts/smoke-formal-device-ingestion-v1.82.sh` 通过。
- `docker exec deploy-simulator-console-1 wget -q -O - http://127.0.0.1:8090/api/build-info` 返回 `v1.82`。

说明：本版本未修改 Go 源码，因此没有单独增加 Go 单元测试；正式链路由 Docker smoke 覆盖。

## 人工验收建议

1. 打开 OpenFMS Web。
2. 确认版本显示为 `v1.82`。
3. 进入 `Demo 验收`。
4. 确认存在“正式设备接入”卡片。
5. 点击该卡片，确认进入 `接入诊断`，并带有 `13800001002` 搜索关键词。
6. 打开 `http://localhost:8090`，生成 `13800001002` 模拟终端。
7. 连接并开始上报。
8. 在接入诊断中确认该终端显示为正式设备，而不是 unknown device。
9. 在资产详情或地图中确认沪A1002/A1002 的最近位置与状态更新。
10. 在 Unknown Devices 中确认不会因为 `13800001002` 上报而新增未认领记录。

