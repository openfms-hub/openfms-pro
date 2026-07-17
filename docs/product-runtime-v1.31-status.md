# Product Runtime v1.31 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.31 聚焦告警处置工作台增强。

本版本目标：

- `VERSION` 更新为 `v1.31`。
- 告警详情继续作为处置与复盘入口。
- 告警详情补齐资产、设备、轨迹、地图、规则上下文入口。
- 修正告警详情“查看地图”入口，统一进入 `/map?asset_id=...`。
- 保持确认、关闭、备注和时间线处置闭环。

## 2. 边界

v1.31 不做：

- 不做完整工单系统。
- 不做邮件/SMS 真实发送。
- 不重构告警规则引擎。
- 不做告警地图页重构。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web Alerts tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Docker backend/frontend smoke | 通过 |

验证命令：

```bash
cd web
npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/version.test.ts
npm run build
cd ..
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
docker exec deploy-frontend-1 sh -lc 'grep -o "v1\.31" /usr/share/nginx/html/assets/index-*.js | head -n 5'
```

## 4. 手动验收重点

1. 左上角版本号显示 `v1.31`。
2. 打开告警详情后可看到资产、设备、轨迹、地图、规则入口。
3. 查看地图入口进入 `/map?asset_id=...`，不是 Dashboard。
4. 告警备注、确认、关闭操作仍可执行。
5. 告警媒体证据仍能显示。
