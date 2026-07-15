# Product Runtime v1.14：审计日志中心 MVP 实施计划

日期：2026-07-15

设计依据：[Product Runtime v1.14：审计日志中心 MVP 设计](../specs/2026-07-15-product-runtime-v1.14-audit-center-design.md)

## 1. 主线

v1.14 建立租户管理员可用的审计日志中心。实现保持 OpenFMS 当前简洁自部署架构：单体 Go API、PostgreSQL、React Resource Workspace、Docker 验证，不引入额外消息队列或搜索服务。

当前分支：

```text
codex/product-runtime-v1.14-audit-center
```

## 2. 版本边界

### 做

- 新增 `audit:read` 权限。
- admin role 默认拥有 `audit:read`。
- 新增 `/api/audit-logs` 和 `/api/audit-logs/{id}`。
- 新增审计日志仓储、Handler、路由和测试。
- 新增 Web 审计日志页面。
- 审计中心要求 tenant scope。
- 更新 API contract，顺带修正 `/organization-scope` 权限描述。
- Docker 验证、E2E、状态文档。

### 不做

- 审计日志写入机制重构。
- 审计日志删除、编辑、导出。
- 组织级审计可见性。
- IP/user agent 自动补写。
- 外部日志系统对接。
- 大规模全文检索。

## 3. Task 0：设计与契约

文件：

- `docs/superpowers/specs/2026-07-15-product-runtime-v1.14-audit-center-design.md`
- `docs/superpowers/plans/2026-07-15-product-runtime-v1.14-audit-center.md`
- `docs/api-contract-v1.md`

工作：

1. 写 v1.14 设计文档。
2. 写 v1.14 实施计划。
3. 在 API Contract 增加审计日志章节。
4. 修正 `/organization-scope` 为“登录即可读取自己的有效 scope”。

提交：

```text
docs: plan audit center v1.14
```

## 4. Task 1：权限与 Demo Seed

文件：

- migrations 新增权限补丁。
- 相关权限测试。

工作：

1. 新增 migration：插入 `audit:read` 权限。
2. 将 `audit:read` 分配给 admin role。
3. 不给 operator/viewer 默认分配。
4. migration down 移除 admin 的该权限和权限定义。

测试：

- migration up/down。
- admin 权限包含 `audit:read`。
- 普通账号不自动获得。

提交：

```text
feat(db): add audit read permission
```

## 5. Task 2：后端审计查询

文件：

- `internal/service/repository/audit.go`
- `internal/service/repository/audit_test.go` 或集成测试。
- `internal/api/handler/audit.go`
- `internal/api/handler/audit_test.go`
- `internal/api/router/router.go`
- `internal/api/router/router_test.go`

工作：

1. 定义 `AuditLog`、`AuditLogListFilter` 和仓储接口。
2. 实现分页列表和详情。
3. join actor account，返回 username/display name。
4. 支持 actor、action、resource_type、resource_id、from/to、keyword、sort。
5. Handler 做 UUID、时间窗、sort 白名单校验。
6. 路由要求 `audit:read`。
7. Handler 要求 tenant scope，否则返回 `scope.tenant_required`。

测试：

- 无权限 403。
- organization scope 403。
- tenant scope 正常读取。
- 各筛选项和排序。
- 跨租户隔离。
- 详情 404。

提交：

```text
feat(api): add audit log endpoints
```

## 6. Task 3：Web 审计日志工作台

文件：

- `web/src/pages/AuditLogs.tsx`
- `web/src/api/client.ts`
- `web/src/types/index.ts`
- `web/src/components/Layout.tsx`
- `web/src/i18n/index.ts`
- `web/src/test/pages/AuditLogs.test.tsx`

工作：

1. 新增 API client。
2. 新增类型。
3. 新增导航入口，受 `audit:read` 控制。
4. 新增 Resource Workspace 页面。
5. 支持 keyword、action、resource_type、from、to 筛选。
6. 详情抽屉展示 JSON。
7. 处理无权限、tenant scope 不足和空状态。

测试：

- admin 可见入口。
- 无权限账号不可见入口。
- 列表和筛选参数正确。
- 抽屉展示 JSON。
- 长 JSON 不撑破布局。

提交：

```text
feat(web): add audit log workspace
```

## 7. Task 4：E2E、Docker 和验收

文件：

- `web/e2e/21-audit-logs.spec.ts`
- `VERSION`
- `docs/product-runtime-v1.14-status.md`
- 可能更新 `docs/testing.md`

工作：

1. 新增 E2E：admin 查看审计日志。
2. 新增 E2E：触发一个临时可审计动作并查询。
3. 新增 E2E：无权限账号没有审计入口或访问被拒。
4. 更新 `VERSION` 为 `v1.14`。
5. Docker 重建并运行。
6. 开发者用真实浏览器视口验收。
7. 更新状态文档。

验证：

```text
go test ./... -count=1
npm run test:unit
npm run lint
npm run build
npm run test:e2e
docker compose -f deploy/docker-compose.yml up -d --build
```

本机无 Go 环境，Go 相关命令均通过 Docker 运行。

提交：

```text
chore: prepare product runtime v1.14 acceptance
```

## 8. 人工验收点

建议验收：

1. 左上角版本号为 `v1.14`。
2. admin 登录后能看到“审计日志”入口。
3. 审计日志列表有数据，分页和筛选可用。
4. 打开详情抽屉可看到 before / after / metadata。
5. 创建或修改一个账号后，可在审计日志中查询到对应动作。
6. `cyh` 若没有 `audit:read`，不显示审计入口。
7. organization scope 账号即使有业务权限，也不能进入租户级审计中心。

## 9. 完成标准

v1.14 只有同时满足以下条件才算完成：

- 设计、计划、API contract、状态文档准确。
- 后端 API 和 Web 页面实现完成。
- 权限、tenant scope、分页、筛选和详情测试通过。
- Docker 运行环境更新。
- 开发者验收完成。
- 每个主要 Task 独立本地提交。
- 不推送远程，等待用户指令。
