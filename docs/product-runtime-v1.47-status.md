# Product Runtime v1.47 状态

日期：2026-07-18

## 1. 目标

v1.47 聚焦告警复盘体验增强，把告警详情从“可查看、可处置”推进到“可按时间线复盘”。

本版本不扩展新协议、不做工单系统、不做通知运行时、不做 UI 框架迁移。核心是让运营人员打开告警详情后，可以更清楚地查看摘要、上下文、证据、处置动作和时间线。

## 2. 本次完成

- `VERSION` 更新为 `v1.47`。
- 告警详情时间线增加排序控制：
  - 默认最新优先。
  - 可切换为最早优先。
  - 可再切回最新优先。
- 时间线排序在前端本地完成，后端 `/alerts/{id}/events` 暂不新增排序参数。
- 告警类型标签补齐：
  - SOS。
  - 超速。
  - 主电源断电。
  - 震动 / 异动。
  - 围栏驶入 / 驶出。
  - 离线。
  - ADAS / DMS 预警。
- 补充告警页单测：
  - 告警详情默认最新优先。
  - 切换最早优先后顺序变化。
  - 告警详情既有资产、设备、轨迹、地图、媒体证据入口不回退。
- 补充 i18n 测试，覆盖告警类型与时间线排序文案。

## 3. 保持不变

- 不改 gateway 协议解析。
- 不改 simulator 默认路线。
- 不改变 v1.46 商用车队 Demo 验收基线。
- 不改变资产为业务主体、设备为数据来源的原则。
- 不引入新中间件。
- 不做 shadcn、Radix、Tailwind 等 UI 框架迁移。

## 4. 自动化验证

已执行：

```bash
cd web
npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/i18n/i18n.test.ts
npm run build
docker compose -f deploy/docker-compose.yml up -d --build frontend
./scripts/smoke-commercial-fleet-demo-v1.46.sh
```

通过结果：

```text
告警页与 i18n targeted unit test：2 files / 20 tests passed
Web production build：passed
Docker frontend rebuild：passed
v1.46 commercial fleet demo smoke：passed
```

说明：v1.47 未改 backend，v1.46 smoke 仍作为商用车队 Demo 基线回归脚本。

## 5. 手动验收重点

1. 登录 Web，确认版本号为 `v1.47`。
2. 打开 Alerts，选择任意已有告警进入详情。
3. 确认告警详情时间线默认“最新优先”。
4. 点击“最早优先”，确认时间线顺序变化。
5. 再点击“最新优先”，确认最新事件回到顶部。
6. 对告警执行确认、备注或关闭，确认新事件进入时间线并按当前顺序显示。
7. 确认告警详情中的资产、设备、轨迹、地图、媒体证据、审计入口仍可用。
8. 确认告警列表中 SOS、超速、主电源断电、震动 / 异动等类型不显示裸 code。

## 6. 后续建议

v1.48 可以继续围绕真实商用车队业务闭环推进，优先级建议高于继续细抠 CRUD：

- 轨迹复盘与告警联动：从告警直接带时间窗口进入轨迹查询。
- 地图告警态与复盘入口：地图 marker/popup 更明确地进入告警上下文。
- 运营报表 MVP：围绕里程、告警、在线率、司机/资产工作量形成最小可用报表。

当告警时间线进入分页或长列表后，再升级 API 契约，增加服务端排序参数。
