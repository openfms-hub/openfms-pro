# Product Runtime v1.46 状态

日期：2026-07-18

## 1. 目标

v1.46 聚焦商用车队 Demo 验收基线，把 v1.43 实时运营地图、v1.44 接入治理和 v1.45 JT/T 808 多报警事件闭环收口成稳定 Docker 演示路径。

目标链路：

```text
Docker 启动 -> admin 登录 -> 组织范围 -> 地图 -> 协议上报 -> 轨迹 -> 告警 -> 处置 -> 审计
```

本版本不扩展新业务模块，重点是让默认 demo 场景可复现、可解释、可验收。

## 2. 本次完成

- `VERSION` 更新为 `v1.46`。
- 固定 v1.46 主验收账号：
  - username: `admin`
  - password: `admin123`
- 固定 v1.46 主验收场景：
  - 租户：`OpenFMS Demo`
  - 组织：上海城市配送车队 / 浦东运营部 / 浦东机场1车队
  - 资产：`沪A1002 / A1002`
  - 主协议：JT/T 808
  - 已知终端身份：`13800001002`
  - 未知终端身份：`13999990001`
- 新增 `scripts/smoke-commercial-fleet-demo-v1.46.sh`，作为商用车队 Demo 组合 smoke：
  - 检查 backend readiness。
  - 检查 `admin / admin123` 登录。
  - 检查 demo 租户、组织、资产、账号、设备身份、司机指派和媒体证据基线。
  - 复用 v1.44 接入治理 smoke。
  - 复用 v1.45 JT/T 808 多报警 smoke。
  - 检查 `A1002` 轨迹点、当前资产状态、多类告警、事件、未知设备治理入口、审计表 readiness。
  - 检查资产业务主体唯一性，不因多个设备绑定重复出现资产。
- 更新 docs 索引，加入 v1.46 计划和状态。

## 3. 保持不变

- 不新增新协议。
- 不做 JT/T 1078 视频上传闭环。
- 不做 MapAdapter 正式实现。
- 不做高德、百度、Google Maps SDK 正式接入。
- 不做通知编排扩展。
- 不做工单系统。
- 不做生产级压测。
- 不做 shadcn、Radix、Tailwind 等 UI 框架迁移。
- 不改变资产是业务主体、设备是数据来源的原则。

## 4. 自动化验证

建议在 Docker 环境执行：

```bash
docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway frontend
./scripts/smoke-commercial-fleet-demo-v1.46.sh
./scripts/smoke-ingestion-governance-v1.44.sh
./scripts/smoke-jtt808-alerts-v1.45.sh
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/go test ./internal/...'
cd web
npm run test:unit
npm run build
```

## 5. 手动验收重点

1. 登录 Web，确认版本号为 `v1.46`。
2. 使用 `admin / admin123` 登录。
3. 选择组织范围：上海城市配送车队或其下级组织。
4. 打开 Dashboard，确认运营数据按 scope 展示。
5. 打开 Map，确认 `沪A1002` 在地图中可见。
6. 点击 `沪A1002` marker，确认 popup 可查看资产信息并跳转资产详情。
7. 运行 simulator 或 v1.46 smoke，确认 `沪A1002` 最后上报时间刷新。
8. 打开 Track History，查询 `沪A1002`，确认有足够轨迹点可回放。
9. 打开 Alerts，确认存在 JT/T 808 多类告警：
   - SOS。
   - 超速。
   - 主电源断电。
   - 震动 / 异动。
10. 打开告警详情，确认资产、设备、位置、事件上下文存在。
11. 对告警执行确认、备注、关闭。
12. 打开 Audit Logs，确认关键处置操作有审计记录。
13. 打开 Unknown Devices，确认固定未知身份可用于治理验收。
14. 打开 Devices，确认已知设备或 Claim 后设备可进入设备详情，并能看到绑定资产。
15. 确认地图、轨迹、告警均按资产展示，不因设备数量重复出现资产。

## 6. 后续建议

v1.47 建议在 v1.46 稳定 Demo 基线上继续推进事件复盘体验，例如：

- 告警详情时间线默认最新优先，并提供最新优先 / 最早优先切换。
- 告警详情中的轨迹、媒体证据和设备上下文进一步收敛成复盘视图。
- 不急于扩展新 CRUD 页面。
