# Product Runtime v1.63 实现状态

## 版本

- 当前版本：`v1.63`
- 主线目标：MapAdapter 抽象 MVP

## 已实现

- 新增 Web 地图抽象层：
  - `web/src/map/types.ts`
  - `web/src/map/mapLibreAdapter.ts`
- 新增 MapAdapter P0 类型：
  - 地图初始化与销毁。
  - 导航控件。
  - fit bounds。
  - marker 创建、更新位置、更新 popup、删除。
  - polyline 绘制与删除。
  - polygon 绘制与删除预留。
  - resize。
- 将 `MapPage` 的地图初始化、marker、popup、fit bounds 收敛到 `MapLibreAdapter`。
- 将 `TrackHistory` 的地图初始化、轨迹线、起点/终点/当前点/告警点 marker 收敛到 `MapLibreAdapter`。
- 保留 MapLibre 作为当前默认地图引擎。
- 保留现有地图视觉和页面交互，不做地图页 UI 重构。
- 版本号更新为 `v1.63`。

## 边界说明

- 本版本不接入真实 Google Maps。
- 本版本不接入真实高德地图。
- 本版本不接入真实百度地图。
- 本版本不新增 API Key 管理页面。
- 本版本不实现坐标纠偏后台服务。
- `Geofences` 当前没有直接地图绘制代码，本版仅验证页面不回退，不强行接入 adapter。

## 自动验证

已通过：

- `npm run build`
- `npm run test:unit -- src/test/pages/MapPage.test.tsx src/test/pages/TrackHistory.test.tsx src/test/pages/Geofences.test.tsx`

Docker smoke 已通过：

- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `GET http://127.0.0.1:8080/ready` 返回 `ok`。
- 前端构建产物确认包含 `v1.63`。
- Docker 容器状态正常：
  - backend healthy
  - gateway healthy
  - frontend running
  - simulator running

待手工验收：

- 地图页 marker 与 popup。
- 历史轨迹线与回放 marker。

## 手工验收建议

1. 确认 Web 左上角版本号为 `v1.63`。
2. 打开地图页：
   - 地图正常加载。
   - 当前组织范围下资产 marker 正常显示。
   - 点击 marker 可显示资产信息弹窗。
   - 切换顶部全局组织范围后，地图资产范围正确变化。
3. 打开历史轨迹：
   - 选择沪A1002 或其它有轨迹点的资产。
   - 查询轨迹后地图显示轨迹线。
   - 起点、终点、当前回放点正常显示。
   - 播放、暂停、拖动时间轴正常。
4. 打开围栏页面：
   - 页面可正常加载、筛选、分页。
   - 不出现地图相关报错。

## 后续关系

- v1.64 可基于本版抽象继续做地图供应商与 API Key 配置。
- v1.65 可新增 Google / 高德 / 百度 Adapter 或 provider wrapper。
- v1.66 可继续加强轨迹、围栏在多地图供应商下的适配。
