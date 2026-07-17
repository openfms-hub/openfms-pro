# Product Runtime v1.28 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.28 计划聚焦司机与资产分配工作台。

计划目标：

- `VERSION` 更新为 `v1.28`。
- 司机创建/编辑表单对齐资产、设备表单规范。
- 司机详情工作台增强，清楚展示 Profile、当前资产和历史分配。
- 资产分配和结束分配体验优化。
- 资产详情到司机上下文的链接保持稳定。

## 2. 边界

v1.28 不做：

- 不做排班。
- 不做考勤。
- 不做驾驶行为评分。
- 不做司机 App 或移动端。
- 不做复杂多人协作驾驶模型。
- 不做报表统计。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web Drivers tests | 通过 |
| Web AssetDetail regression tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Docker backend/frontend smoke | 通过 |

验证命令：

```bash
cd web
npm run test:unit -- src/test/pages/Drivers.test.tsx src/test/pages/AssetDetail.test.tsx src/test/version.test.ts
npm run build
cd ..
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
docker exec deploy-frontend-1 sh -lc 'grep -o "v1\.28" /usr/share/nginx/html/assets/index-*.js | head -n 5'
```

## 4. 手动验收重点

1. 左上角版本号显示 `v1.28`。
2. 司机列表组织树筛选不回退。
3. 司机创建/编辑表单显示必填 `*` 和字段帮助 `?`。
4. 司机详情可看到 Profile、当前资产、历史分配。
5. 新建资产分配后，当前资产刷新。
6. 结束当前分配后，当前资产刷新。
7. 资产详情中的当前司机链接仍能进入司机上下文。
