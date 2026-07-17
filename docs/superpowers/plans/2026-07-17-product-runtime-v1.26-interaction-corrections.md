# Product Runtime v1.26 实施计划：版本显示、地图页与组织筛选修正

设计依据：[Product Runtime v1.26：版本显示、地图页与组织筛选修正设计](../specs/2026-07-17-product-runtime-v1.26-interaction-corrections-design.md)

## 1. 执行方式

- 建议新建分支：`codex/product-runtime-v1.26-interaction-corrections`
- v1.26 完成后独立本地提交。
- 不推远程，等待人工验收后再合并/推送。
- 本阶段是修正体验和交互规则，不扩大到新功能模块。

## 2. Task 1：版本号显示修正

任务：

1. 检查根目录 `VERSION`、Web 构建注入逻辑和页面显示逻辑。
2. 将当前显示版本修正为 `v1.26`。
3. 确认 Docker Web build 后仍显示 `v1.26`。
4. 在状态文档或验收清单中加入版本号检查项。

验收：

- Web 左上角副标题显示当前版本。
- 中英文环境均能显示版本。
- 不再出现 v1.21 这类旧版本残留。

## 3. Task 2：地图页交互修正

任务：

1. 移除 v1.23 新增的右侧资产上下文面板。
2. 保留 marker 点击后的轻量 Asset Info popup。
3. 在地图页增加页面级组织树入口，复用现有 Dockable Organization Tree 机制。
4. 在地图页展示当前组织范围下的资产列表。
5. 点击资产列表项后，地图聚焦到对应资产最后位置点。
6. 若资产没有位置，列表中显示明确状态，不触发无效地图聚焦。
7. 补充 `MapPage` 测试。

验收：

- 地图页没有重复右侧资产上下文面板。
- marker popup 正常。
- 组织树筛选影响地图 marker 和资产列表。
- 点击资产列表项可聚焦地图。

## 4. Task 3：Fleets 页面组织筛选去重

任务：

1. Fleets 页面已有组织树时，移除 Filter 区域中的 Organization。
2. Reset Filters 只重置关键字、状态、类型等非组织筛选。
3. 页面组织范围只由顶部全局范围 + 页面组织树决定。
4. 补充 `Fleets` 测试，验证 Filter 中不出现 Organization。

验收：

- Fleets 左/右组织树正常。
- Filter 区域不再出现 Organization。
- 点击组织树仍能筛选 Fleets 数据。
- Reset Filters 不破坏当前顶部全局组织范围。

## 5. Task 4：统一规则文档化

任务：

1. 在 Web 平台功能蓝图或 Resource Workspace 相关文档中补充规则：
   - 页面组织树与 Filter Organization 互斥。
   - 顶部全局组织范围是最大范围。
   - 页面组织树是页面内子范围。
   - Filter 区域只保留非组织维度筛选。
2. 更新 v1.26 状态文档。

验收：

- 后续页面是否保留 Organization Filter 有明确判断标准。
- 地图页、Fleets 页与蓝图规则一致。

## 6. 自动化验证

计划执行：

```bash
cd web
npm run test:unit -- src/test/pages/MapPage.test.tsx src/test/pages/Fleets.test.tsx
npm run build
```

Docker 验证：

```bash
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
```

## 7. 人工验收清单

1. 登录 Web，确认左上角版本号显示 `v1.26`。
2. 打开地图页，确认没有右侧重复资产上下文面板。
3. 点击地图 marker，确认轻量 Asset Info popup 正常。
4. 在地图页使用组织树选择组织节点，确认地图资产点和资产列表随之变化。
5. 点击资产列表中的资产，确认地图聚焦到该资产最后位置。
6. 打开 Fleets 页面，确认组织树正常。
7. 打开 Fleets Filter，确认没有 Organization 筛选项。
