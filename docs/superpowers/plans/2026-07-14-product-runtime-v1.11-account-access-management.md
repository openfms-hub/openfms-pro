# Product Runtime v1.11：账号与访问控制管理 MVP 实施计划

## 1. 目标

在 v1.10 组织管理和组织 scope 基础上，完成账号、角色、权限和数据范围管理闭环：

- 正式 `/accounts`、`/roles`、`/permissions` API。
- 账号生命周期与管理员密码重置。
- 自定义角色和完整权限替换。
- tenant/organization 两类角色 scope 绑定。
- 当前账号、系统角色和最后租户管理员保护。
- 停用或重置密码后旧令牌失效。
- 账号与角色权限 Web 工作台。
- 关键安全变更审计。

设计依据：

- [Product Runtime v1.11：账号与访问控制管理 MVP 设计](../specs/2026-07-14-product-runtime-v1.11-account-access-management-design.md)

## 2. 实施约束

- 使用分支 `codex/product-runtime-v1.11-account-access-management`。
- 文档和用户可见文案优先使用中文，保留必要技术标识。
- 每个 Task 完成验证后独立本地提交。
- 不推送远程，除非用户明确要求。
- 本地没有 Go 环境，Go 格式化、测试和构建全部使用 Docker。
- 不引入独立 IAM 服务、外部策略引擎或消息中间件。
- 不引入 SSO、MFA、邀请邮件、API Token 或委派式组织管理。
- Web 继续复用现有 Resource Workspace 和设计样式，不迁移 UI 框架。
- 新接口只使用目标表，不恢复或双写旧 `users/user_roles` 表。
- `/api/users` 仅作为兼容接口保留，新 Web 只使用 `/api/accounts`。
- 账号、角色和权限管理始终是租户级安全配置，不受顶部全局组织范围收窄。

## 3. 任务顺序

```text
Task 1 契约校准
  -> Task 2 Schema 与认证版本
      -> Task 3 账号仓储和安全规则
          -> Task 4 角色、权限与绑定仓储
              -> Task 5 令牌失效和登录时间
                  -> Task 6 正式管理 API
                      -> Task 7 账号管理工作台
                          -> Task 8 角色权限工作台
                              -> Task 9 Demo、E2E、版本和状态收口
```

该顺序避免 Web 先依赖未稳定的写入语义，也确保密码重置和账号停用在开放 UI 前已经具备真实安全效果。

## 4. Task 1：API 契约校准

### 4.1 工作内容

更新 `docs/api-contract-v1.md`：

- 新增 Accounts、Roles、Permissions 正式章节。
- 明确统一分页、筛选、排序和详情结构。
- 明确账号创建、更新、停用、启用、重置密码。
- 明确角色创建、更新、归档和权限完整替换。
- 明确账号角色绑定完整替换请求。
- 明确 tenant/organization scope 校验。
- 明确 tenant scope 管理边界。
- 明确自锁、系统角色和最后管理员错误码。
- 明确 `/users` 兼容边界和 `/roles` 一步切换分页契约。
- 明确密码和 `auth_version` 不进入普通 API 响应。

### 4.2 验收标准

- 契约与 v1.11 设计一致。
- 不把计划能力写成已经完成的运行时。
- 不包含运行时代码改动。

### 4.3 验证

```bash
git diff --check
```

### 4.4 建议提交

```text
docs: align account access management v1.11 contract
```

## 5. Task 2：Schema 与系统角色规范化

### 5.1 Migration

新增：

```text
migrations/000027_account_access_management.up.sql
migrations/000027_account_access_management.down.sql
```

up migration：

- `accounts.auth_version INTEGER NOT NULL DEFAULT 1`，约束大于 0。
- `roles.status VARCHAR(32) NOT NULL DEFAULT 'active'`，允许 `active/archived`。
- 增加角色状态索引。
- 为 `(tenant_uuid, code)` 增加唯一索引。
- 将默认租户 `admin/operator/viewer` 规范为系统角色。
- 补充系统角色说明。
- 不修改账号、角色和绑定 UUID。
- 不修改密码哈希、现有权限集合或 scope。

down migration：

- 仅回滚本 migration 新增结构和默认系统标记。
- 不物理删除账号、角色、权限或绑定。
- 明确处理已出现 archived 角色时的回滚限制，测试数据库必须可回滚。

### 5.2 集成测试

- 全量 migrations 可从空数据库执行。
- repeated migration runner 不重复。
- 直接 repeated up 稳定。
- down/up 可恢复。
- 默认系统角色标记正确。
- 账号 `auth_version = 1`。
- 现有账号、角色、密码哈希和绑定不变。

### 5.3 Docker 验证

使用独立测试数据库，不直接在 Demo 库验证 down：

```bash
docker run --rm \
  --network deploy_default \
  -e 'OPENFMS_MIGRATION_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms_v111_migration_test?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  /usr/local/go/bin/go test ./internal/infra/db -run TestRunMigrations -count=1
```

### 5.4 建议提交

```text
feat(db): add account access management schema
```

## 6. Task 3：账号仓储与生命周期规则

### 6.1 目标仓储

- 引入目标 `Account` 领域类型和 `AccountRepository`。
- 旧 `UserRepository` 只保留薄兼容适配，不复制第二套 SQL 写逻辑。
- `Repositories` 同时暴露正式 Accounts 和兼容 Users 边界。
- 所有正式方法使用 tenant UUID，不依赖 legacy slug 作为数据库边界。

### 6.2 列表与详情

支持：

- 数据库分页和总数。
- keyword、status、role、scope_type、organization 过滤。
- allowlist 排序。
- 详情包含角色绑定、范围名称和有效权限摘要。
- 列表和详情永不读取或返回 `password_hash`。
- tenant scope 管理员可查看当前租户的 active、disabled、locked 账号。

### 6.3 创建与更新

创建：

- username 去空格后长度和格式校验。
- username 创建后不可修改。
- 初始密码最少 8 字符。
- email 规范化，空字符串保存为 NULL。
- 默认 locale/timezone 来自租户。
- 初始状态 `active`。
- 可不带角色绑定，保持“可登录但无业务 scope”的既定语义。

更新：

- 只允许 display_name、email、phone、locale、timezone。
- 不允许通过普通更新修改 username、status、tenant_id、password 或 auth_version。

### 6.4 生命周期与密码

- Disable：`active -> disabled`，递增 auth_version。
- Enable：`disabled -> active`，不恢复旧 auth_version。
- locked 账号不通过普通 enable 解锁。
- Reset password：校验新密码、更新 hash、递增 auth_version。
- 当前账号不能停用或使用管理员接口重置自己的密码。
- 跨租户账号统一 Not Found。

### 6.5 管理员保护

实现事务级 `ensureTenantAdministratorRemains`：

- 停用账号后仍至少存在一个有效租户管理员。
- 当前账号保护独立于最后管理员数量。
- 使用行锁或事务内稳定查询，避免并发停用两个管理员都通过检查。

### 6.6 审计

账号写入和对应 audit_log 在同一事务：

- created、updated、disabled、enabled、password_reset。
- 审计 metadata 不包含密码或 hash。

### 6.7 测试

- 分页筛选和排序。
- 跨租户拒绝。
- username/email 冲突。
- username 不可修改。
- 当前账号保护。
- 最后管理员保护。
- auth_version 递增。
- locked 状态边界。
- 审计事务一致性。
- 兼容 UserRepository 回归。

### 6.8 建议提交

```text
feat(repository): add account lifecycle management
```

## 7. Task 4：角色、权限和账号绑定仓储

### 7.1 角色仓储

扩展 Role：

- Description
- IsSystem
- Status
- UpdatedAt
- Permissions
- AccountBindingCount

能力：

- 数据库分页、筛选、排序。
- 详情和权限列表。
- 创建自定义角色。
- 编辑名称和说明。
- 归档无绑定自定义角色。
- 系统角色不可修改、改权限或归档。
- 编码创建后不可修改。

### 7.2 权限字典

- 列出全部权限。
- module、keyword 过滤。
- 稳定按 module/code 排序。
- v1.11 只读，不实现权限定义 CRUD。

### 7.3 完整替换角色权限

`ReplacePermissions` 在事务内：

- 锁定并验证当前租户角色。
- 拒绝系统或 archived 角色。
- 校验每个权限 ID 存在。
- 删除旧集合并插入新集合。
- 去重请求 ID。
- 执行最后租户管理员保护。
- 写 `role.permissions_replaced` 审计。
- 任一校验失败时原集合保持不变。

### 7.4 完整替换账号绑定

`ReplaceAccountRoleBindings` 在事务内：

- 当前操作者不能替换自己的绑定。
- 账号、角色和组织必须属于当前租户。
- 角色必须 active。
- tenant scope 的 scope_id 必须为空。
- organization scope 必须提供 active 组织 ID。
- v1.11 拒绝其它 scope_type。
- 精确去重 role_id + scope_type + scope_id。
- 替换后执行最后租户管理员保护。
- 写 `account.role_bindings_replaced` 审计。

### 7.5 角色归档保护

- 系统角色拒绝。
- 任意 account_roles 引用时拒绝。
- 归档后不进入创建绑定的角色选项。
- 已归档角色不可恢复。
- 写 `role.archived` 审计。

### 7.6 测试

- 系统角色保护。
- 角色编码冲突。
- 权限完整替换与空集合。
- 非法权限 ID 保持旧集合。
- tenant/organization scope 正常替换。
- 非法 scope 和跨租户引用拒绝。
- inactive 组织和 archived 角色拒绝。
- 当前账号、最后管理员保护。
- 有绑定角色归档拒绝。
- 审计事务一致性。

### 7.7 建议提交

```text
feat(repository): add role permission and scope management
```

## 8. Task 5：认证版本与登录状态

### 8.1 JWT Claims

- Access 和 Refresh claims 增加 `auth_version`。
- 登录签发当前账号 auth_version。
- Refresh 前校验账号 active 且 auth_version 匹配。
- 旧版本令牌在 migration 后没有 claim，应明确拒绝并要求重新登录。

### 8.2 Middleware

- Auth middleware 在验签后读取当前账号认证状态。
- 校验账号存在、active、tenant 一致和 auth_version 一致。
- HTTP API 和 WebSocket 握手使用同一检查。
- disabled、locked、版本不匹配返回稳定 401，不伪装成权限不足。
- 不使用 JWT 中的 roles 作为最终授权依据。

### 8.3 登录时间

- 登录成功后更新 `last_login_at`。
- 更新时间失败应作为登录失败还是非阻断必须固定；v1.11 选择登录事务内更新，失败则不签发令牌。
- 登录响应返回最新 last_login_at。

### 8.4 测试

- 新 claims 签发和解析。
- 无 auth_version 的旧令牌拒绝。
- disable、reset password 后旧 access/refresh token 拒绝。
- enable 后旧令牌仍拒绝，新登录成功。
- locked 账号拒绝。
- WebSocket 握手拒绝失效令牌。
- last_login_at 更新。

### 8.5 建议提交

```text
feat(auth): invalidate sessions on account security changes
```

## 9. Task 6：正式账号与角色管理 API

### 9.1 Handler 拆分

建议文件：

```text
internal/api/handler/account.go
internal/api/handler/role.go
internal/api/handler/permission.go
```

旧 `user_role.go` 只保留 `/users` 兼容职责，避免继续混合三类资源。

### 9.2 路由

实现设计文档中的全部正式 endpoint。

路由权限：

- accounts read：account:read
- accounts write：account:write
- account role bindings read：account:read + role:read
- account role bindings write：account:write + role:write
- roles/permissions read：role:read
- roles write：role:write

Handler 对所有正式 endpoint 继续校验 tenant scope，不能只依赖功能权限。
角色绑定路由必须组合校验两个权限，防止只有账号维护权的操作者授予高权限角色。

### 9.3 请求校验

- 使用严格 JSON decoder，拒绝未知字段和多段 JSON。
- UUID、分页、筛选、排序使用统一解析器。
- password 不写日志或错误详情。
- role bindings 使用完整数组，不接受部分追加动作。
- 返回稳定错误码。

### 9.4 响应

- 列表使用 items + pagination。
- 详情使用目标 account/role 名称。
- 空集合返回 `[]` 而不是 null。
- 不返回 password_hash、auth_version 或敏感 metadata。

### 9.5 兼容回归

- `/users` 仍通过 user:read/user:write 工作。
- `/users` 不支持 scope 管理。
- `/roles` 一步切换正式分页响应，仓库内 E2E 和 client 同步更新。

### 9.6 测试

- 每个 endpoint 正常流程。
- 路由权限矩阵。
- tenant scope 限制。
- 跨租户 404。
- 严格 JSON 和稳定错误码。
- 自锁、最后管理员、系统角色和引用保护。
- 敏感字段不泄露。
- 旧 users 回归。

### 9.7 建议提交

```text
feat(api): add account access management endpoints
```

## 10. Task 7：Web 账号管理工作台

### 10.1 路由和导航

- 新增 `/accounts`。
- 导航名称“账号管理”。
- 仅 account:read 显示入口。
- 页面内部处理权限不足和 tenant scope 缺失。

### 10.2 Resource Workspace

- 关键词、状态、角色、scope 类型、组织筛选。
- 统一分页和 page size 10/20/50/100。
- 表格显示账号、状态、角色、范围、最近登录和更新时间。
- 详情抽屉显示档案、绑定和有效权限摘要。
- URL 使用 `account_id` 保留选中状态。

### 10.3 操作

- 创建账号。
- 编辑档案。
- 停用和启用。
- 管理员重置密码。
- 编辑角色范围绑定。
- 当前账号隐藏危险操作并显示保护原因。
- 缺少 role:write 时仍可按 account:write 维护账号档案和状态，但角色范围编辑器保持只读。

### 10.4 角色范围编辑器

- 可重复绑定行。
- tenant/organization 分段控制。
- organization 使用完整活动组织树。
- 前端去重，但以后端校验为准。
- 保存后刷新账号详情；如果影响其它已登录账号，不强制刷新当前管理员 scope。

### 10.5 测试

- 列表、筛选、分页和抽屉。
- 创建编辑和生命周期。
- 密码字段可达、提交后清空且不回显。
- scope 编辑器与去重。
- API 错误映射。
- 当前账号保护。
- 无权限和无 tenant scope。

### 10.6 建议提交

```text
feat(web): add account management workspace
```

## 11. Task 8：Web 角色权限工作台

### 11.1 路由和导航

- 新增 `/roles`。
- 导航名称“角色权限”。
- 仅 role:read 显示入口。

### 11.2 工作台

- 左侧角色列表、搜索、状态和系统/自定义筛选。
- 右侧角色详情、账号绑定数和权限矩阵。
- URL 使用 `role_id`。
- 权限按 module 分组。
- 支持模块全选/清空和单项 checkbox。

### 11.3 操作

- 创建自定义角色。
- 编辑名称和说明。
- 完整保存权限集合。
- 归档无绑定自定义角色。
- 系统角色显示只读状态。
- 有绑定、系统角色和最后管理员错误明确显示。

### 11.4 测试

- 角色列表和详情。
- 权限模块分组。
- 完整替换而非追加。
- 空权限集合确认。
- 系统角色只读。
- 归档引用保护。
- 无权限和无 tenant scope。

### 11.5 建议提交

```text
feat(web): add role permission workspace
```

## 12. Task 9：Demo、E2E、Docker 与状态收口

### 12.1 Demo 验收数据

- 保留 admin、east_ops、west_ops、noscope 固定身份。
- 系统角色显示稳定名称和说明。
- 如需新增验收账号或自定义角色，使用独立 migration 和固定 UUID。
- 不修改现有密码，除非文档同步说明。
- E2E 创建数据使用 `E2E-ACCOUNT-*`、`E2E-ROLE-*` 前缀并在验收后清理。

### 12.2 E2E 场景

1. 管理员创建自定义只读角色并选择权限。
2. 创建账号并绑定该角色到上海组织。
3. 新账号登录，只看上海业务范围和获授权菜单。
4. 修改为北京组织后，新请求只看北京范围。
5. 停用后旧 token 和新登录均拒绝。
6. 启用后旧 token 仍拒绝，新登录成功。
7. 管理员重置密码后旧 token 失效，新密码登录成功。
8. 管理员不能停用自己或编辑自己的绑定。
9. 系统角色不可修改或归档。
10. 有账号绑定的自定义角色不可归档。

### 12.3 完整回归

```bash
docker run --rm \
  --network deploy_default \
  -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms_v111_test?sslmode=disable' \
  -v /Users/honsen/Documents/works/openfms-v2:/workspace \
  -w /workspace golang:1.26 \
  /usr/local/go/bin/go test ./... -count=1

cd web
npm run test:unit
npm run lint
npm run build
npm run test:e2e -- --reporter=line
```

### 12.4 Docker 验收

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker compose -f deploy/docker-compose.yml --profile demo ps
curl -fsS http://localhost:8080/ready
```

开发者必须使用真实 Chromium 验收：

- v1.11 版本显示。
- 账号和角色工作台桌面布局。
- 完整角色、权限、scope 和登录效果闭环。
- 失效 token 和 WebSocket 拒绝。
- 现有资产、设备、地图、轨迹、告警、围栏、未知设备、组织和车队回归。

### 12.5 版本与文档

- 全部自动化和开发者验收通过后更新 `VERSION` 为 `v1.11`。
- 新增 `docs/product-runtime-v1.11-status.md`。
- 更新 `docs/README.md`。
- 产品负责人手动验收前不得写为人工验收通过。

### 12.6 建议提交

```text
chore: prepare product runtime v1.11 acceptance
```

产品负责人验收结果单独提交：

```text
docs: record product runtime v1.11 acceptance
```

## 13. 手动验收清单

- 左上角显示 `v1.11`。
- 账号管理和角色权限入口按权限显示。
- 创建自定义角色并保存权限矩阵。
- 创建账号并分配 organization scope。
- 新账号实际登录后的菜单和数据范围正确。
- 账号停用、启用和密码重置行为正确。
- 旧 token 在安全变更后失效。
- 当前管理员不能停用自己或修改自己的绑定。
- 系统角色不能编辑、改权限或归档。
- 有账号绑定的角色不能归档。
- 跨租户资源不可见。
- 原有主要业务页面无明显回归。

## 14. 完成定义

- Task 1 至 Task 9 全部完成并独立提交。
- 正式 API、Web 和数据模型语义一致。
- 权限和 scope 变更能在真实登录会话中生效。
- 所有安全保护由服务端执行，不依赖前端隐藏按钮。
- 关键写入均有 audit_logs。
- 全量 Go、Web、E2E 和 Docker 验证通过。
- 状态文档准确记录产品负责人是否实际手动验收。
