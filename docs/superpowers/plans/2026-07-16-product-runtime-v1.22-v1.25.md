# Product Runtime v1.22-v1.25 连续实施计划

设计依据：[Product Runtime v1.22-v1.25：资源建档与运营工作台连续深化设计](../specs/2026-07-16-product-runtime-v1.22-v1.25-design.md)

## 1. 执行方式

- 当前工作分支：`codex/product-runtime-v1.22-v1.25`
- 每个版本完成后独立本地提交。
- 全部版本完成后统一执行 Docker 验证和 smoke。
- 不推远程，等待产品负责人手动验收后再决定合并/推送。

## 2. v1.22：资产建档与资产档案表单标准化

任务：

1. 整理 `Vehicles.tsx` 新增/编辑表单。
2. 引入 `FieldHint` 和 `requiredLabel`。
3. 表单字段最小集：车牌/名称、编码、组织/车队、品牌、型号、颜色、状态、生命周期。
4. 保存后刷新列表和抽屉。
5. 补 Web 单测。
6. 更新 `docs/product-runtime-v1.22-status.md`。

验收：

- 新增资产可保存并出现在资产列表。
- 编辑资产可修改档案字段。
- 必填 `*` 和 `?` 提示符合 v1.21 表单规范。
- Reset Filters 后 archived 不默认出现，显式状态筛选可查。

## 3. v1.23：地图资产面板基础版

任务：

1. 在 `MapPage.tsx` 增加选中资产状态。
2. 点击 marker 时打开右侧资产面板。
3. 面板展示资产、设备、速度、状态、最后上报、详情和轨迹入口。
4. 整理地图状态文案。
5. 补 Web 单测或组件级测试。
6. 更新 `docs/product-runtime-v1.23-status.md`。

验收：

- 地图 marker popup 保持可用。
- 点击 marker 后右侧面板显示资产上下文。
- 面板详情/轨迹入口可跳转。

## 4. v1.24：组织/车队工作台轻量深化

任务：

1. Fleets 页面接入 `ResourceWorkspaceDockLayout` 和 `DockableOrganizationTreePanel`。
2. 保持页面内组织筛选与顶部全局组织范围的从属关系。
3. 统一筛选、空状态和详情抽屉文案。
4. 补 Web 单测。
5. 更新 `docs/product-runtime-v1.24-status.md`。

验收：

- Fleets 页面可使用可停靠组织树筛选。
- Reset Filters 清除页面内组织筛选。
- 不破坏组织范围权限语义。

## 5. v1.25：设备组件与视频通道管理基础版

任务：

1. Repository 增加创建设备组件能力。
2. Repository/API 增加创建媒体通道能力。
3. Router 增加 `POST /devices/{id}/components` 和 `POST /devices/{id}/media-channels`。
4. Device Detail 增加新增组件和新增媒体通道表单。
5. 表单使用必填 `*`、`?` 提示和枚举下拉。
6. 补 Go handler/repository 测试、Web client/page 测试。
7. 更新 `docs/api-contract-v1.md` 和 `docs/product-runtime-v1.25-status.md`。

验收：

- 设备详情可新增 camera/sensor/IO 等组件。
- 设备详情可新增媒体通道，并可选择关联组件。
- 新增后详情页立即刷新。
- 既有媒体证据和设备详情展示不回退。

## 6. 统一验证

计划执行：

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/gofmt -w ... && /usr/local/go/bin/go test ./internal/api/handler ./internal/service/repository'
cd web && npm run test:unit -- ...
cd web && npm run build
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
```

最终输出：

- 每个版本的本地提交 hash。
- 自动化测试结果。
- Docker smoke 结果。
- 产品负责人手动验收清单。
