# Product Runtime v1.28：司机与资产分配工作台实施计划

日期：2026-07-17

设计依据：[Product Runtime v1.28：司机与资产分配工作台设计](../specs/2026-07-17-product-runtime-v1.28-driver-workspace-design.md)

## Task 1：版本与状态文档

- 更新 `VERSION` 为 `v1.28`。
- 新增 `docs/product-runtime-v1.28-status.md`。
- 记录范围、边界、自动化验证和手动验收点。

## Task 2：司机表单标准化

- 对 Drivers 页面创建/编辑表单补充必填 `*`。
- 对工号、组织、证照有效期等字段补充 `?` 字段帮助。
- 保持文本筛选提交式体验，不回退到逐字符请求。

## Task 3：司机详情工作台增强

- 优化司机抽屉或详情区域的结构：
  - Profile
  - 当前资产
  - 最近分配历史
  - 操作按钮
- 保持当前 `/drivers?driver_id={id}` 上下文入口。
- 资产链接进入 `/assets/{asset_id}`。

## Task 4：资产分配体验优化

- 新建分配时资产候选更清楚。
- 冲突和失败错误显示业务含义。
- 新建/结束分配后刷新司机详情和历史。

## Task 5：测试与 Docker 验证

- 更新 Drivers 单元测试。
- 补充资产详情到司机上下文的回归测试。
- 运行 Web 定向测试和 build。
- 如涉及后端变更，使用 Docker Go 测试。
- Docker rebuild backend/frontend，并做 `/ready` smoke。

## 边界

- 不做排班、考勤、驾驶行为评分。
- 不做独立司机移动端。
- 不做复杂多人协作驾驶模型。
- 不做报表统计。
