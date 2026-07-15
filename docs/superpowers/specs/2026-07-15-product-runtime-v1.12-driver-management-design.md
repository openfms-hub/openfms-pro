# Product Runtime v1.12：人员与司机档案管理 MVP 设计

日期：2026-07-15

## 1. 背景

OpenFMS 已完成资产、设备、轨迹、告警、组织以及账号访问控制闭环。目标数据模型中已经存在 `persons`、`drivers` 和三名 Demo 司机，但 API 和 Web 尚未提供正式管理入口，车辆运营人员无法维护司机档案、证照和组织归属。

v1.12 建立人员/司机档案管理 MVP，v1.13 再完成司机与资产指派。两个版本共同形成第一阶段车辆运营所需的司机管理闭环。

## 2. 产品目标

- 提供正式 `/drivers` 列表、详情和生命周期 API。
- 用一个 Driver 资源聚合人员基础档案和司机执业档案。
- 支持组织 scope、全局组织范围和页面筛选的交集语义。
- 支持创建、编辑、停用、启用和暂停司机。
- 展示驾驶证到期状态和现有资产指派摘要。
- 提供统一 Resource Workspace 和详情抽屉。
- 所有关键变更写入审计日志。

## 3. 不在 v1.12 范围

- 新增、结束或调整司机资产指派。
- 排班、班次、考勤和工时。
- 驾驶行为评分、风险画像和培训记录。
- 身份证、驾驶证图片和附件管理。
- 司机账号自动创建或账号与人员绑定。
- 批量导入导出。
- 通用人员目录和非司机岗位管理 UI。

## 4. 领域边界

### 4.1 Driver 聚合

数据库继续保持职责分离：

```text
persons = 人员基础身份、联系方式、工号、组织归属
drivers = 司机执业身份、驾驶证、准驾类型、执业状态
```

API 和 Web 对车辆运营用户暴露一个 `Driver` 聚合，避免创建人员后还要进入另一页面创建司机。仓储事务同时维护两张表。

### 4.2 标识与状态

- `driver.id` 是正式资源 ID 和 URL ID。
- `person_id` 只作为关联字段返回，不作为第二套页面入口。
- `person.status` 与 `driver.status` 不强制同步。
- v1.12 新建司机时两者均为 active。
- 普通生命周期操作只更新 `driver.status`。
- `driver.status` 允许 `active`、`suspended`、`inactive`。
- inactive 可以重新启用；v1.12 不物理删除人员或司机。

人员未来可能同时承担司机以外的岗位，因此停用司机不应隐式停用人员身份。

## 5. 组织与权限

### 5.1 有效读取范围

司机属于 `persons.org_id` 指向的组织。有效查询范围为：

```text
账号授权组织范围
  ∩ 顶部全局组织范围
  ∩ 页面 organization_id 筛选
```

- tenant scope 可查看租户内全部司机和未归属人员。
- organization scope 只可查看授权组织及其后代。
- 顶部选择租户时使用账号完整授权范围；选择组织时进一步收窄。
- 页面内组织筛选只能选择顶部有效范围的子集。
- 跨租户或范围外详情统一按 Not Found 处理，不泄露存在性。

### 5.2 写入范围

- 读取要求 `person:read`。
- 写入要求 `person:write`。
- tenant scope 可创建和移动到租户内任意 active 组织，也可暂不归属组织。
- organization scope 只可创建或移动到有效范围内 active 组织，不能创建未归属司机。
- 停用、暂停和启用也必须验证司机当前组织在操作者有效范围内。

v1.12 不要求所有司机写操作具备 tenant scope。司机是业务运营资源，应允许未来为组织管理员授予 `person:write` 后在其范围内管理。

## 6. 字段与校验

正式 Driver 响应包含：

- id、person_id、tenant_id、org_id、org_name。
- name、phone、email、employee_no。
- person_status、driver_status。
- license_no、license_class、license_expiry。
- license_status：valid、expiring、expired、missing。
- active_assignment_count、current_assets 只读摘要。
- created_at、updated_at。

规则：

- name 去首尾空格，长度 1 至 128。
- employee_no 可空；非空时租户内唯一，创建后不可通过普通更新修改。
- phone 可空，最长 32。
- email 可空，非空时使用标准邮箱格式；v1.12 不增加唯一约束。
- license_no 可空；非空时租户内唯一，创建后允许修正。
- license_class 可空，统一转为小写 canonical code，例如 b2、a2。
- license_expiry 可空。
- org_id 可空仅限 tenant scope；非空组织必须 active 且属于当前租户和有效范围。

### 6.1 证照状态

以 API 请求当日 UTC 日期计算：

| 状态 | 条件 |
|---|---|
| missing | license_expiry 为空 |
| expired | license_expiry 早于当日 |
| expiring | 到期日处于未来 30 天内，含第 30 天 |
| valid | 到期日超过 30 天 |

证照状态是派生展示字段，不存入数据库，不作为司机生命周期状态替代品。

## 7. API

```text
GET    /api/drivers
POST   /api/drivers
GET    /api/drivers/{id}
PUT    /api/drivers/{id}
DELETE /api/drivers/{id}          # active/suspended -> inactive
POST   /api/drivers/{id}/enable   # inactive/suspended -> active
POST   /api/drivers/{id}/suspend  # active -> suspended
```

### 7.1 列表

统一 `items + pagination`，支持：

- page、page_size、keyword。
- organization_id。
- status：active、suspended、inactive。
- license_status：valid、expiring、expired、missing。
- sort：name、employee_no、license_expiry、created_at、updated_at 的 asc/desc。

keyword 搜索 name、employee_no、phone、email 和 license_no。

### 7.2 创建

创建请求同时包含人员和司机字段。person 与 driver、审计日志必须在同一事务提交。任一唯一约束或 scope 校验失败时不留下孤立 person。

### 7.3 更新

允许修改：org_id、name、phone、email、license_no、license_class、license_expiry。

不允许修改：tenant_id、person_id、employee_no、person_status、driver_status、metadata 和时间戳。状态使用专用生命周期端点。

### 7.4 详情指派摘要

v1.12 可读取已有 `driver_asset_assignments`，返回当前有效指派：

```text
effective_from <= now
AND (effective_to IS NULL OR effective_to > now)
```

只返回当前账号范围内可见资产。v1.12 不提供指派写 API。

## 8. 仓储与事务

新增 `DriverRepository`，所有正式方法使用 tenant UUID 和 `AccountScope`。

写事务顺序：

1. 锁定目标 driver/person（更新时）。
2. 验证租户和有效组织范围。
3. 校验字段和状态转换。
4. 写 persons 与 drivers。
5. 写 `audit_logs`。
6. 提交事务。

审计 action：

- driver.created
- driver.updated
- driver.suspended
- driver.disabled
- driver.enabled

审计数据不包含不必要的 metadata 扩展值。

## 9. Schema 与 Demo

现有表结构已经满足 v1.12，不新增业务列。新增 migration 28 只用于：

- 为默认 Demo operator 角色授予 `person:read`，使 east_ops、west_ops 可验证组织范围内司机只读视图。
- 保持 `person:write` 仅由 admin 默认拥有。
- 不修改三名既有 Demo 人员、司机和指派 UUID。

down migration 只移除本次 Demo operator 新增授权。

## 10. Web

新增“司机”导航和 `/drivers` 页面：

- 统一标题、总数、筛选、分页、状态和错误态。
- 组织筛选从属于顶部全局组织范围。
- 表格展示姓名/工号、组织、司机状态、准驾类型、证照状态和当前资产数。
- 详情抽屉展示人员、证照、组织、状态和现有指派只读摘要。
- 新建/编辑使用可滚动弹窗，关闭和保存按钮始终可达。
- 写按钮同时受 `person:write` 和有效 scope 控制。

v1.12 不为移动端做深度重排，确保桌面浏览器和窄屏基本可用即可。

## 11. 测试与验收

- Migration 重复 up、down/up 和权限精确性。
- 仓储分页、筛选、排序、scope、唯一冲突和事务回滚。
- 证照状态边界日期。
- Handler 权限和范围外拒绝。
- Web 列表、筛选、分页、抽屉、创建编辑和生命周期。
- E2E 验证 admin 管理、east_ops 上海只读、west_ops 北京只读、noscope 无资源。
- 完整 Go、Web、Playwright 和 Docker 回归。

## 12. v1.13 衔接

v1.13 在本版本稳定 Driver 资源上增加司机资产指派：

- 新增、结束和查看历史指派。
- primary、temporary、shift 类型及有效期。
- 同一资产/司机有效期冲突保护。
- 资产详情和司机详情互链。
- 当前司机和当前资产运营上下文。

v1.12 不提前实现这些写入语义，避免档案 CRUD 与时间区间规则在同一版本相互放大风险。
