# Product Runtime v1.30 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.30 聚焦地图运营工作台增强。

本版本目标：

- `VERSION` 更新为 `v1.30`。
- 地图页继续保持组织树 + 资产列表 + 地图 marker 的结构。
- 当前范围资产列表支持关键词搜索。
- 当前范围资产列表支持在线、离线、告警、无位置状态筛选。
- 支持从资产列表聚焦资产后清除聚焦，回到当前范围。
- 保持 marker popup 作为地图上的资产信息入口。

## 2. 边界

v1.30 不做：

- 不做 MapAdapter。
- 不做高德、百度、Google SDK 深度适配。
- 不做围栏绘制。
- 不做轨迹地图重构。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web MapPage tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Docker backend/frontend smoke | 通过 |

验证命令：

```bash
cd web
npm run test:unit -- src/test/pages/MapPage.test.tsx src/test/version.test.ts
npm run build
cd ..
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
docker exec deploy-frontend-1 sh -lc 'grep -o "v1\.30" /usr/share/nginx/html/assets/index-*.js | head -n 5'
```

## 4. 手动验收重点

1. 左上角版本号显示 `v1.30`。
2. 地图页左侧资产列表可按关键字过滤资产。
3. 地图页左侧资产列表可按状态过滤资产。
4. 点击资产列表项可聚焦地图位置。
5. 点击清除聚焦后回到当前范围。
6. 地图 marker 点击后仍显示资产信息弹窗。
