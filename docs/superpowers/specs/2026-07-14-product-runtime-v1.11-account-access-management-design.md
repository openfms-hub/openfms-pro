# Product Runtime v1.11：账号与访问控制管理 MVP 设计

## 1. 背景

Product Runtime v1.10 已完成组织树管理和组织范围只读边界，但账号、角色和权限仍停留在早期 MVP 状态：

- 数据库已经使用 `accounts`、`roles`、`permissions`、`role_permissions` 和 `account_roles` 目标表。
- 运行时仍主要暴露旧 `/users` API，接口返回裸数组，不符合统一资源契约。
- Web 没有账号管理或角色权限页面。
- 当前角色权限接口只追加权限，不能表达“保存后的完整权限集合”。
- 没有账号角色与 tenant/organization scope 的正式管理接口。
- 账号停用、角色权限变更和范围变更缺少自锁保护与明确审计。

这使 v1.10 的组织树仍需要直接操作数据库才能分配给账号。v1.11 的目标是完成最小但可实际使用的账号、角色、权限和组织范围管理闭环。

## 2. 目标

v1.11 完成以下能力：

1. 提供正式 `/accounts`、`/roles` 和 `/permissions` API。
2. 账号列表、详情、创建、编辑、停用、启用和管理员重置密码。
3. 角色列表、详情、自定义角色创建、编辑和归档/删除保护。
4. 权限按模块分组展示，自定义角色使用完整替换语义保存权限。
5. 为账号配置一个或多个“角色 + 数据范围”绑定。
6. v1.11 数据范围仅开放 `tenant` 和 `organization`。
7. 防止管理员停用自己、修改自己的绑定或移除最后一个租户管理员。
8. 关键账号与权限变更写入 `audit_logs`。
9. Web 提供账号工作台和角色权限工作台。
10. 保留旧 `/users` 兼容接口，但新 Web 不再使用它。
11. 停用账号或重置密码后使既有访问令牌失效，并记录最近成功登录时间。

## 3. 非目标

v1.11 不包括：

- 多租户平台运营后台。
- organization scope 管理员创建或维护下级账号的委派管理。
- `asset_group`、`asset`、`device` scope 的 Web 配置。
- SSO、LDAP、SAML、OIDC、MFA、Passkey。
- 邀请邮件、短信发送、忘记密码和自助注册。
- API Token、服务账号、Webhook 凭证。
- 批量导入、批量授权或审批流。
- 字段级、行级策略编辑器。
- 完整审计日志查询页面。
- 菜单配置驱动或动态路由系统。
- 重新设计整套导航和 UI 框架。

## 4. 核心原则

### 4.1 RBAC 与 Scope 分离

```text
Role -> Permissions -> 能做什么
Account + Role + Scope -> 在哪里做
```

- 角色只定义功能权限，不保存组织范围。
- `account_roles` 表示账号在哪个范围获得哪个角色。
- 同一账号可以有多个绑定，最终权限和可见组织按并集计算。
- 不把组织节点伪装成角色，也不把角色名称编码进组织树。

### 4.2 管理边界固定为 Tenant Scope

账号、角色和权限属于租户级安全配置。v1.11 只有同时满足以下条件的账号可以维护：

- 当前账号具有 tenant scope。
- 账号维护具有 `account:write`。
- 角色维护具有 `role:write`。

organization scope 账号即使拥有同名写权限，也不能维护账号或角色。委派式管理以后单独设计。

### 4.3 全局组织范围不收窄系统配置

顶部全局组织范围用于业务资源上下文，不用于缩小账号、角色和权限列表。tenant scope 管理员进入系统管理页面时始终管理当前租户完整配置，避免切换顶部组织后误以为账号消失。

### 4.4 默认拒绝与不泄露跨租户资源

- 所有账号和角色查询必须带当前 `tenant_id`。
- 跨租户 ID 返回 `404`，不泄露资源存在性。
- 组织 scope 必须属于当前租户且为活动组织。
- 角色必须属于当前租户；权限是平台权限字典，可跨租户复用定义，但不能接受不存在的权限 ID。

## 5. 数据模型

v1.11 继续使用现有目标表，不引入独立 IAM 服务。

### 5.1 accounts

主要字段：

| 字段 | v1.11 语义 |
|---|---|
| `id` | UUID 内部身份 |
| `tenant_id` | 强制租户边界 |
| `username` | 租户内唯一，创建后不可修改 |
| `password_hash` | 只写，不进入任何 API 响应 |
| `email` / `phone` | 可选联系方式，email 租户内唯一 |
| `display_name` | 展示名称 |
| `locale` / `timezone` | 账号偏好 |
| `status` | `active`、`disabled`、`locked` |
| `last_login_at` | 最近登录时间，只读 |
| `auth_version` | 认证版本，仅用于令牌失效控制，不对普通客户端开放 |
| `metadata` | 扩展属性，不直接开放任意写入 |

v1.11 管理界面只允许 `active <-> disabled`。`locked` 作为认证或安全策略状态保留，本版不提供手工锁定策略编辑器。停用账号或管理员重置密码时递增 `auth_version`，现有 JWT 在下一次请求或 WebSocket 握手时失效；重新启用不会恢复旧令牌。成功登录后更新 `last_login_at`。

### 5.2 roles

角色字段：

| 字段 | v1.11 语义 |
|---|---|
| `id` | UUID |
| `tenant_uuid` | 所属租户 |
| `code` | 租户内唯一，创建后不可修改 |
| `name` | 可编辑展示名称 |
| `description` | 角色用途说明 |
| `is_system` | 系统角色保护标记 |
| `status` | `active`、`archived` |

Migration 应将默认 `admin`、`operator`、`viewer` 标记为系统角色，并补充 `(tenant_uuid, code)` 唯一约束。

系统角色在 v1.11 中只读：不可归档、不可修改编码、名称或权限。管理员可以将系统角色分配给账号。活动自定义角色可编辑名称、描述和权限；归档角色保留历史绑定和审计上下文，但不能再新增绑定或恢复。

### 5.3 permissions / role_permissions

- `permissions` 是平台权限字典，v1.11 只读。
- Web 按 `module` 分组，显示权限代码和说明。
- 自定义角色保存权限使用完整替换语义，不使用追加语义。
- 空权限集合合法，但 UI 必须明确提示该角色不会授予任何功能能力。

### 5.4 account_roles

v1.11 开放：

```text
tenant scope:
  scope_type = tenant
  scope_id = null

organization scope:
  scope_type = organization
  scope_id = organization.id
```

同一账号可配置多个绑定：

```json
[
  { "role_id": "operator-role", "scope_type": "organization", "scope_id": "shanghai-org" },
  { "role_id": "viewer-role", "scope_type": "organization", "scope_id": "beijing-org" }
]
```

账号绑定保存采用完整替换语义，在单个事务内校验并替换全部绑定。

### 5.5 audit_logs

以下动作必须记录：

- `account.created`
- `account.updated`
- `account.disabled`
- `account.enabled`
- `account.password_reset`
- `account.role_bindings_replaced`
- `role.created`
- `role.updated`
- `role.permissions_replaced`
- `role.archived`

审计只记录资源 ID、安全字段摘要和操作者，不记录密码明文或哈希。

## 6. 安全保护

### 6.1 当前账号保护

管理员不能通过管理 API：

- 停用自己。
- 删除自己。
- 替换自己的角色与 scope 绑定。
- 通过管理员重置密码接口重置自己的密码。

个人密码修改以后使用独立“当前账号安全设置”流程，不混入租户管理 API。

### 6.2 最后一个租户管理员保护

定义“有效租户管理员”：

- 账号状态为 `active`。
- 至少有一个 tenant scope 角色绑定。
- 该绑定角色同时授予 `account:write` 和 `role:write`。

以下操作执行后不能使有效租户管理员数量变为 0：

- 停用账号。
- 替换账号角色绑定。
- 归档角色。
- 替换角色权限。

系统 `admin` 角色只读可以显著降低该检查复杂度，但仓储层仍应执行最终数量保护。

### 6.3 账号与角色引用保护

- 有任何账号绑定的自定义角色不能归档，必须先移除绑定。
- 已停用账号仍保留绑定和审计历史，重新启用后恢复原有权限。
- `DELETE /roles/{id}` 固定表示将自定义角色更新为 `archived`，不物理删除。

## 7. API 设计

所有列表使用统一结构：

```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

### 7.1 Accounts

```text
GET    /api/accounts
POST   /api/accounts
GET    /api/accounts/{id}
PUT    /api/accounts/{id}
DELETE /api/accounts/{id}             # disabled 语义
POST   /api/accounts/{id}/enable
POST   /api/accounts/{id}/reset-password
GET    /api/accounts/{id}/role-bindings
PUT    /api/accounts/{id}/role-bindings
```

账号列表支持：

- `page`、`page_size`
- `keyword`：username、display_name、email、phone
- `status`
- `role_id`
- `scope_type`
- `organization_id`
- `sort`：username、display_name、created_at、updated_at、last_login_at

账号详情包含角色绑定和聚合后的有效权限摘要，但不返回 `password_hash`。

### 7.2 Roles

```text
GET    /api/roles
POST   /api/roles
GET    /api/roles/{id}
PUT    /api/roles/{id}
DELETE /api/roles/{id}                 # archived 语义
PUT    /api/roles/{id}/permissions
```

角色列表支持：

- `page`、`page_size`
- `keyword`
- `is_system`
- `permission_code`
- `sort`：name、code、created_at、updated_at

角色详情包含权限列表和账号绑定数量。

### 7.3 Permissions

```text
GET /api/permissions
```

支持 `module`、`keyword`，返回稳定代码、模块、名称和说明。权限字典不在 v1.11 Web 中增删改。

### 7.4 权限要求

| Endpoint | 功能权限 | 额外范围 |
|---|---|---|
| 读取账号 | `account:read` | tenant scope |
| 写账号档案与生命周期 | `account:write` | tenant scope |
| 读取账号角色绑定 | `account:read` + `role:read` | tenant scope |
| 替换账号角色绑定 | `account:write` + `role:write` | tenant scope |
| 读取角色/权限 | `role:read` | tenant scope |
| 写角色/权限 | `role:write` | tenant scope |

角色绑定属于提权敏感操作，不能只凭 `account:write` 将高权限角色授予账号。服务端必须同时检查账号和角色两个功能域的写权限。

### 7.5 稳定错误码

稳定错误码：

```text
account.not_found
account.username_conflict
account.email_conflict
account.invalid_status
account.invalid_password
account.self_protected
account.last_tenant_admin
account.tenant_scope_required
account.invalid_role_binding
account.role_out_of_tenant
account.organization_out_of_tenant
account.organization_inactive

role.not_found
role.code_conflict
role.system_protected
role.in_use
role.last_tenant_admin
role.invalid_permission
role.tenant_scope_required
```

## 8. Web 设计

### 8.1 导航

继续使用现有侧边栏，不做大规模分组重构。新增：

- 账号管理
- 角色权限

入口仅在当前账号具有对应 read 权限时显示。路由本身仍需处理无权限状态，不能只依赖隐藏菜单。

### 8.2 账号工作台

采用统一 Resource Workspace：

- 顶部：标题、总数、创建账号、刷新。
- 筛选：关键词、状态、角色、scope 类型、组织。
- 表格：账号、状态、角色摘要、范围摘要、最近登录、更新时间。
- 右侧详情：档案、状态、角色与范围绑定、有效权限摘要、审计时间。
- 操作：编辑、停用、启用、重置密码、配置角色范围。
- 只有同时具有 `account:write` 和 `role:write` 时显示并允许保存角色范围绑定。

角色范围编辑器使用可重复行：

```text
[角色选择] [tenant / organization] [组织选择] [移除]
```

选择 tenant 时不显示组织；选择 organization 时必须选择活动组织。相同绑定不能重复。

### 8.3 角色权限工作台

- 左侧角色列表和搜索。
- 右侧角色详情与权限矩阵。
- 权限按 module 分组，每组使用 checkbox。
- 系统角色显示“系统角色，只读”。
- 自定义角色可编辑名称、说明和权限。
- 保存权限时发送完整权限 ID 集合。

### 8.4 状态与错误

必须覆盖：

- 加载、空数据、错误、无权限。
- tenant scope 缺失。
- 重复用户名、email、角色编码。
- 当前账号保护。
- 最后一个租户管理员保护。
- 角色仍被账号绑定。
- 组织已停用或不属于当前租户。

## 9. 兼容边界

- `/api/users` 在 v1.11 保留，继续映射 `accounts` 目标表。
- 新 Web 只调用 `/api/accounts`。
- `/api/users` 不扩展角色 scope、统一分页或新的安全管理能力。
- 旧 `user:read/user:write` 只保护兼容接口。
- 新账号接口使用 `account:read/account:write`。
- `/api/roles` 在 v1.11 一步切换为正式分页契约，仓库内旧调用和测试同步升级，不保留裸数组与分页双语义。

## 10. Migration 设计

新增 migration：

```text
000027_account_access_management
```

职责：

- 规范默认系统角色的 `code`、`description`、`is_system`。
- 为 `(tenant_uuid, code)` 增加唯一约束或唯一索引。
- 为角色增加 `status` 字段和状态索引，现有角色迁移为 `active`。
- 为账号增加 `auth_version`，现有账号初始化为 1。
- 不修改现有账号 UUID、角色 UUID、密码哈希和 scope 绑定。
- up/down 可在隔离数据库验证。

## 11. 测试策略

### 11.1 Repository

- 租户分页和筛选。
- 跨租户账号、角色和组织拒绝。
- 用户名、email、角色编码冲突。
- 完整替换角色权限。
- 完整替换账号角色绑定。
- tenant/organization scope 校验。
- 系统角色保护。
- 当前账号保护。
- 最后一个租户管理员保护。
- 事务失败不留下部分绑定。
- 审计日志与业务写入同事务。

### 11.2 API

- 路由权限。
- tenant scope 写入限制。
- 严格 JSON 字段校验。
- 稳定错误码。
- 密码哈希不出现在响应或日志。
- 停用账号和重置密码后旧 JWT 失效。
- 成功登录更新 `last_login_at`。
- 列表统一分页。

### 11.3 Web

- 账号筛选、分页、详情和表单。
- 停用、启用、重置密码。
- 角色 scope 编辑器。
- 权限矩阵完整替换。
- 系统角色只读。
- 自锁与最后管理员错误提示。
- 无权限和无 tenant scope 状态。

### 11.4 E2E

- 创建自定义角色并配置权限。
- 创建账号并配置 organization scope。
- 新账号登录后只看到授权组织业务资源。
- tenant scope 角色可见租户业务资源。
- 停用账号后不能登录，重新启用后恢复。
- 停用账号或重置密码后，旧访问令牌不能继续调用 API 或建立 WebSocket。
- 管理员不能停用自己或移除自己的绑定。
- 测试数据使用可识别前缀并在验收后清理。

## 12. 验收标准

v1.11 完成必须满足：

- 管理员可以通过 Web 完成账号、角色、权限和组织范围配置。
- 新账号登录后的功能权限和组织可见范围与配置一致。
- 账号和角色写入严格限制在当前租户。
- organization scope 账号不能进入租户级安全配置写流程。
- 系统角色、自身账号和最后一个租户管理员受到保护。
- 所有关键变更有审计记录。
- 旧 `/users` 调用保持兼容。
- 自动化、Docker 和开发者浏览器验收全部通过。
- 状态文档在产品负责人确认前不得写成人工验收通过。

## 13. 结论

v1.11 应优先完成账号与访问控制管理，而不是继续增加独立业务页面。v1.10 已经建立组织结构，v1.11 将角色权限和组织 scope 接入正式管理流程后，OpenFMS 的多组织权限骨架才真正可由企业管理员自行配置。该闭环完成后，再进入字典、审计日志、司机或报表等 P1 模块会更稳。
