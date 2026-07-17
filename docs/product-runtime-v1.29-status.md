# Product Runtime v1.29 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.29 聚焦组织/车队管理完善。

本版本目标：

- `VERSION` 更新为 `v1.29`。
- 组织详情页继续作为组织树与组织档案的主工作台。
- 组织详情补齐同组织范围下的资产、设备、司机、地图入口。
- 车队抽屉补齐资产、设备、司机、地图入口。
- 继续保持：如果页面已使用组织树筛选，则 Filter 区域不重复出现 Organization。

## 2. 边界

v1.29 不做：

- 不新增组织聚合统计 API。
- 不做资产分组替代组织。
- 不做组织树大规模懒加载。
- 不做跨租户组织管理。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web Organizations tests | 通过 |
| Web Fleets tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Docker backend/frontend smoke | 通过 |

验证命令：

```bash
cd web
npm run test:unit -- src/test/pages/Organizations.test.tsx src/test/pages/Fleets.test.tsx src/test/version.test.ts
npm run build
cd ..
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
docker exec deploy-frontend-1 sh -lc 'grep -o "v1\.29" /usr/share/nginx/html/assets/index-*.js | head -n 5'
```

## 4. 手动验收重点

1. 左上角版本号显示 `v1.29`。
2. 组织管理页选择任意组织后，可看到资产、设备、司机、地图入口。
3. 车队页打开车队详情后，可看到资产、设备、司机、地图入口。
4. 车队页仍支持组织树筛选。
5. 车队页 Filter 区域不出现重复 Organization 筛选。
