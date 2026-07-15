# Product Runtime v1.13 司机与资产指派设计

日期：2026-07-15

## 1. 背景

v1.12 已完成 Driver 聚合资源、司机档案、证照、组织范围和生命周期管理，并只读展示数据库中已有的当前资产指派。平台还不能创建、计划或结束指派，也不能查看完整指派历史。资产详情也缺少当前司机上下文。

v1.13 在既有 `driver_asset_assignments` 表上建立可实际使用的轻量运营闭环。它不建设完整排班系统，不引入消息队列或独立调度服务，时间一致性和并发冲突由 PostgreSQL 保证。

## 2. 本版本目标

- 查看司机或资产相关的完整指派历史。
- 创建 primary、temporary、shift 三类司机资产指派。
- 支持立即生效、回溯生效和未来计划指派。
- 支持设置计划结束时间或结束当前有效指派。
- 防止同一司机或同一资产发生有效时间重叠。
- 司机工作台展示当前资产和指派历史，并可创建、结束指派。
- 资产详情展示当前司机和历史指派，并可回到司机上下文。
- 所有读取、写入、冲突检查和审计遵循 tenant 与 organization scope。

## 3. 非目标

v1.13 不实现：

- 班次模板、循环排班、考勤、工时和休息时长。
- 一辆资产同时配置驾驶员、副驾驶、押运员等多人员岗位。
- 同一司机同时驾驶多辆资产，或同一资产同时存在多名有效司机。
- 自动根据点火、刷卡、DMS 人脸或第三方派单形成指派。
- 指派审批、调度工单、路线任务和薪资结算。
- 指派消息通知、Kafka、NATS 或独立调度微服务。

这些能力未来可在稳定时间区间模型之上增加，不进入本版本。

## 4. 核心语义

### 4.1 指派是时间区间事实

每条指派使用半开区间：

```text
[effective_from, effective_to)
```

- `effective_from` 包含在区间内。
- `effective_to` 不包含在区间内。
- `effective_to = null` 表示没有计划结束时间。
- 相邻区间可以首尾衔接，例如前一条 10:00 结束，后一条 10:00 开始，不视为冲突。

### 4.2 派生状态

指派不新增可变 status 字段，状态按当前时间派生：

```text
upcoming: effective_from > now
current:  effective_from <= now AND (effective_to IS NULL OR effective_to > now)
ended:    effective_to IS NOT NULL AND effective_to <= now
```

这样不会出现 status 与时间区间不一致，也不需要后台定时任务切换状态。

### 4.3 冲突规则

P0 采用清晰的单司机、单资产运行语义：

1. 同一租户内，同一司机的任意两条指派时间区间不得重叠。
2. 同一租户内，同一资产的任意两条指派时间区间不得重叠。
3. 冲突规则不因 assignment_type 不同而放宽。

因此 temporary 或 shift 不是叠加关系，而是对某一时间段指派业务性质的描述。若需要临时替换主司机，应先结束或缩短原区间，再创建临时区间。

该规则符合当前以“一车一司机”为主的 MVP 场景。未来副驾驶或多人岗位应引入明确的 assignment_role，而不是绕过冲突约束。

## 5. 数据库设计

现有表字段满足业务表达：

```text
driver_asset_assignments
  id
  tenant_id
  driver_id
  asset_id
  assignment_type
  effective_from
  effective_to
  metadata
  created_at
  updated_at
```

Migration 29 增加：

1. PostgreSQL `btree_gist` 扩展。
2. 同一 tenant + driver 的时间区间排他约束。
3. 同一 tenant + asset 的时间区间排他约束。
4. 支持状态和历史列表的辅助索引。

建议约束形式：

```sql
EXCLUDE USING gist (
  tenant_id WITH =,
  driver_id WITH =,
  tstzrange(effective_from, COALESCE(effective_to, 'infinity'::timestamptz), '[)') WITH &&
)
```

资产使用相同结构，将 driver_id 替换为 asset_id。

`btree_gist` 是 PostgreSQL contrib 扩展，TimescaleDB/PostgreSQL Docker 镜像可直接提供，不引入独立基础设施。

### 5.1 既有数据兼容

- Migration 前检查既有重叠数据；若存在则明确失败，不静默修改历史。
- 当前 Demo 的三条主指派互不冲突，可直接建立约束。
- 不修改既有 assignment、driver、person、asset UUID。
- down migration 只移除本版本约束和索引，不删除 `btree_gist` 扩展，避免影响其他可能使用者。

## 6. 权限与范围

### 6.1 权限

| 操作 | 权限 |
|---|---|
| 查看指派列表、详情和上下文 | `person:read` + `vehicle:read` |
| 创建或结束指派 | `person:write` + `vehicle:write` |

不新增 assignment 专用权限，避免在 MVP 阶段扩大权限模型。后续若调度职责需要独立授权，再迁移为专用权限。

### 6.2 可见范围

一条指派只有在以下条件同时成立时可见：

```text
司机在账号有效组织 scope 内
AND
资产在账号有效业务 scope 内
```

- tenant scope 可查看未归属司机和未归属资产之间的指派。
- organization scope 不可查看未归属司机或未归属资产的指派。
- 账号通过直接 asset scope 可见某资产，但若看不到该司机，仍不能读取关联指派。
- 页面顶部全局组织范围和页面组织筛选继续由 Web 收窄，服务端始终执行账号授权 scope。

### 6.3 写入范围

创建指派时，司机和资产必须：

- 属于当前 tenant。
- 均处于操作者有效 scope。
- driver.status 为 active。
- person.status 为 active。
- asset.status 为 active，且 lifecycle_status 不是 retired。

结束指派时仍重新验证当前司机与资产范围，不能依赖创建时权限。

范围外详情按 404；显式选择范围外司机或资产创建时返回 403 `scope.out_of_scope`。

## 7. API 设计

### 7.1 端点

```text
GET  /api/driver-asset-assignments
POST /api/driver-asset-assignments
GET  /api/driver-asset-assignments/{id}
POST /api/driver-asset-assignments/{id}/end
```

不提供普通 PUT 或 DELETE。已发生的时间事实不可任意覆盖或物理删除；需要调整时结束原指派并创建新指派。

### 7.2 列表参数

- page、page_size。
- driver_id、asset_id。
- organization_id：同时收窄司机与资产组织范围。
- assignment_type：primary、temporary、shift。
- status：current、upcoming、ended。
- from、to：返回与查询时间窗相交的指派。
- sort：effective_from、effective_to、created_at、updated_at 的 asc/desc。

时间窗同样使用半开区间，要求 `to > from`。列表返回统一 `items + pagination`。

### 7.3 创建请求

```json
{
  "driver_id": "driver-uuid",
  "asset_id": "asset-uuid",
  "assignment_type": "primary",
  "effective_from": "2026-07-15T08:00:00+08:00",
  "effective_to": null
}
```

规则：

- effective_from 必填，使用 RFC3339。
- effective_to 可空；非空时必须晚于 effective_from。
- 服务端不接受客户端 tenant_id、status、metadata 或审计字段。
- 创建成功返回 201 和完整指派详情。

### 7.4 结束请求

```json
{
  "effective_to": "2026-07-15T18:00:00+08:00"
}
```

- effective_to 可省略，省略时使用服务端当前时间。
- 结束时间必须晚于 effective_from。
- 结束时间必须早于原计划 effective_to，或原 effective_to 为空。
- 已经结束且结束时间不晚于当前时间的指派不可重复结束。
- 允许为当前指派设置未来结束时间。
- 对未来尚未开始的指派，省略 effective_to 通常早于 effective_from，应返回无效时间；本版本不单独提供取消端点。
- 成功返回更新后的指派详情。

### 7.5 响应摘要

指派响应包含：

- assignment id、tenant id。
- driver id、person id、司机姓名、工号、司机组织。
- asset id、资产 code、资产显示名称、资产组织。
- assignment_type、派生 status。
- effective_from、effective_to。
- created_at、updated_at。

## 8. 仓储与事务

新增 `DriverAssignmentRepository`：

- ListManagement。
- GetDetail。
- Create。
- End。
- ListCurrentByAsset。
- ListByDriver / ListByAsset 可复用 ListManagement 过滤器，不增加重复 SQL。

创建事务：

1. 锁定并读取 driver/person 与 asset。
2. 验证 tenant、状态和 scope。
3. 插入 assignment，由排他约束执行最终并发冲突保护。
4. 将约束错误映射为 driver 或 asset 时间冲突。
5. 写入 `assignment.created` 审计。
6. 提交事务。

结束事务：

1. 锁定 assignment、driver/person 与 asset。
2. 验证 tenant、scope 和结束时间。
3. 更新 effective_to、updated_at。
4. 由排他约束再次验证时间一致性。
5. 写入 `assignment.ended` 审计。
6. 提交事务。

## 9. Web 设计

### 9.1 司机工作台

沿用 v1.12 `/drivers`，不新增侧栏模块：

- 详情抽屉“当前资产”改为可点击资产链接。
- 新增“指派历史”区域，按 effective_from 倒序分页或加载最近记录。
- 有写权限时显示“指派资产”。
- 当前或计划中的可结束指派显示“结束指派”。
- 指派弹窗选择当前范围内 active、非 retired 资产，选择类型、开始和结束时间。
- 弹窗可滚动，取消和保存按钮始终可达。

### 9.2 资产详情

在既有资产详情增加“司机指派”区块：

- 当前司机姓名、工号、指派类型和生效时间。
- 最近历史指派。
- 司机链接打开 `/drivers?driver_id=<id>` 并自动打开对应抽屉。
- 没有 `person:read` 时不请求、不展示司机区块。

### 9.3 URL 上下文

`/drivers` 新增 `driver_id` URL 参数：

- 服务端列表支持 driver_id 精确过滤。
- Web 加载后自动打开该司机抽屉。
- 参数仍受权限与 scope 保护，范围外不会泄露详情。

## 10. 审计

审计 action：

- `assignment.created`
- `assignment.ended`

before/after 记录 driver_id、asset_id、assignment_type、effective_from、effective_to，不记录无关 metadata。actor 使用当前账号。

## 11. 错误码

```text
assignment.not_found
assignment.invalid_type
assignment.invalid_time
assignment.driver_inactive
assignment.asset_inactive
assignment.driver_time_conflict
assignment.asset_time_conflict
assignment.already_ended
scope.out_of_scope
```

冲突错误使用 409；字段和时间错误使用 400；状态不允许使用 409；范围外显式写入使用 403；不可见详情使用 404。

## 12. 测试与验收

- Migration 全量、重复 up、down/up 和既有数据不变性。
- PostgreSQL 排他约束验证相邻区间允许、重叠区间拒绝和并发写入只成功一条。
- 仓储 tenant/org/none scope、状态、时间窗、分页、排序和审计。
- Handler 严格 JSON、RFC3339、权限与稳定错误码。
- Web 司机历史、资产上下文、互链、弹窗和生命周期。
- E2E：admin 创建和结束指派；east_ops、west_ops 只读各自范围；noscope 无资源。
- 完整 Go、Web、Lint、Build、Playwright、Docker 和开发者真实浏览器验收。

## 13. 验收后的数据清理

E2E 使用 `E2E-ASG-*` 对应的临时司机或资产标识。验收后删除临时 assignment、关联审计和必要的临时人员，固定 Demo 恢复为 3 名司机、3 条主指派。产品负责人统一验收使用固定 Demo 数据，不依赖自动化残留。
