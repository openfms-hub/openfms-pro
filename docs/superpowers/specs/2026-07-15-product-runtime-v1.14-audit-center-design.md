# Product Runtime v1.14：审计日志中心 MVP 设计

日期：2026-07-15

## 1. 背景

v1.11 到 v1.13 已经完成账号、角色、权限、组织 scope、司机档案以及司机资产指派。这些能力会改变系统状态，并且后端已经在关键事务中写入 `audit_logs`。

当前缺口是：管理员无法在 Web 中查询这些审计记录，也无法快速回答“谁在什么时候改了什么”。这会影响企业部署后的责任追溯、权限治理、问题排查和人工验收。

v1.14 的目标不是建设完整安全运营平台，而是把现有审计事实开放成一个可用、可筛选、可追溯的审计日志中心。

## 2. 目标

v1.14 完成以下能力：

1. 新增审计日志分页 API。
2. 新增审计日志详情 API。
3. 支持按操作人、动作、资源类型、资源 ID、时间范围和关键词查询。
4. Web 新增“审计日志”工作台，采用现有 Resource Workspace 模式。
5. 详情抽屉展示 before / after / metadata 摘要。
6. 默认 admin 具备审计读取权限，普通业务账号默认不具备。
7. 审计查询只在当前租户内生效，不跨 tenant。
8. `/organization-scope` 文档校准为“已登录即可读取自己的有效 scope”，不再要求 `organization:read`。

## 3. 非目标

v1.14 不包括：

- 审计日志删除、编辑、归档或恢复。
- 审计日志导出、订阅、Webhook 或外部 SIEM 对接。
- 异常行为检测、风险评分或安全告警。
- 审计保留策略配置。
- 大规模全文检索服务。
- 引入 Kafka、NATS、Elasticsearch、OpenSearch 等额外基础设施。
- 对所有历史动作补写审计。

## 4. 权限语义

新增权限：

```text
audit:read
```

语义：

- `audit:read` 允许读取当前租户内审计日志。
- 审计日志是安全治理资源，不受顶部全局组织范围收窄。
- 只有 tenant scope 账号可以读取审计日志。
- organization scope 账号即使拥有 `audit:read`，也返回 `403 scope.tenant_required`。

理由：

- 审计日志会暴露账号、角色、权限、组织和跨资源操作上下文。
- P0 阶段先保持租户管理员视角，避免半成品组织级审计造成误解。
- 未来可以扩展 organization-scoped audit，但需要定义资源归属、actor 归属和跨组织动作的可见性。

## 5. API 设计

### 5.1 GET /api/audit-logs

权限：

```text
audit:read
tenant scope
```

查询参数：

| 参数 | 类型 | 说明 |
|---|---|---|
| `page` | int | 默认 1 |
| `page_size` | int | 默认 20 |
| `actor_account_id` | UUID | 操作账号 |
| `action` | string | 精确动作，例如 `account.created` |
| `resource_type` | string | 资源类型，例如 `account` |
| `resource_id` | UUID | 资源 ID |
| `from` | RFC3339 | 起始时间，必须与 `to` 同时出现 |
| `to` | RFC3339 | 结束时间，必须晚于 `from` |
| `keyword` | string | 匹配 action、resource_type、actor username/display name |
| `sort` | string | 白名单排序 |

排序白名单：

```text
occurred_at:desc
occurred_at:asc
action:asc
action:desc
resource_type:asc
resource_type:desc
```

Response:

```json
{
  "data": {
    "items": [
      {
        "id": "audit-id",
        "tenant_id": "tenant-id",
        "actor_account_id": "account-id",
        "actor_username": "admin",
        "actor_display_name": "Admin",
        "action": "assignment.created",
        "resource_type": "driver_asset_assignment",
        "resource_id": "resource-id",
        "occurred_at": "2026-07-15T08:00:00Z",
        "ip_address": null,
        "user_agent": "",
        "before_data": null,
        "after_data": {
          "driver_id": "driver-id",
          "asset_id": "asset-id"
        },
        "metadata": {}
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 1,
      "total_pages": 1
    }
  },
  "request_id": "request-id"
}
```

### 5.2 GET /api/audit-logs/{id}

权限：

```text
audit:read
tenant scope
```

返回单条审计日志完整详情。

## 6. 数据模型

继续使用现有 `audit_logs`：

| 字段 | v1.14 语义 |
|---|---|
| `tenant_id` | 当前租户边界 |
| `actor_account_id` | 操作账号，可为空 |
| `action` | 稳定动作编码 |
| `resource_type` | 资源类型编码 |
| `resource_id` | 资源 ID |
| `occurred_at` | 操作发生时间 |
| `before_data` | 变更前摘要 |
| `after_data` | 变更后摘要 |
| `metadata` | 补充上下文 |

v1.14 不改表结构。若后续需要 IP、user agent 自动写入，可另起版本补写审计上下文。

## 7. Web 设计

新增导航：

```text
系统管理 / 审计日志
```

当前侧栏没有二级分组，因此 v1.14 先新增一级入口“审计日志”。

页面采用 Resource Workspace：

- 标题：审计日志
- 表格列：
  - 时间
  - 操作人
  - 动作
  - 资源类型
  - 资源 ID
  - 操作
- 筛选：
  - keyword
  - action
  - resource_type
  - from
  - to
  - page size
- 详情抽屉：
  - 基本信息
  - 操作人
  - 资源信息
  - before JSON
  - after JSON
  - metadata JSON

交互原则：

- JSON 展示应使用等宽字体和可换行布局，不能撑破抽屉。
- 无权限时不显示导航入口。
- tenant scope 不足时显示权限或范围错误，不默认放权。
- 不提供编辑、删除、导出按钮。

## 8. Demo 数据和权限

v1.14 需要新增或校准：

- `permissions` 中新增 `audit:read`。
- admin role 默认拥有 `audit:read`。
- operator/viewer 不默认拥有 `audit:read`。
- 现有 v1.11 到 v1.13 操作产生的审计日志可作为 Demo 数据。

## 9. 测试要求

后端：

- 权限测试：无 `audit:read` 返回 403。
- scope 测试：organization scope + `audit:read` 返回 tenant scope required。
- 列表筛选：actor、action、resource_type、resource_id、时间窗、keyword。
- 排序和分页。
- 详情读取。
- 跨租户不可见。

前端：

- admin 能看到审计日志入口和列表。
- 筛选参数正确传递。
- 详情抽屉展示 before / after / metadata。
- 无 `audit:read` 不显示入口。

E2E：

- admin 登录后打开审计日志。
- 创建一个临时可审计动作，能在审计中心查询到。
- 普通账号无审计入口或访问被拒绝。
- E2E 临时数据清理。

## 10. 验收标准

v1.14 完成必须满足：

- 审计日志 API 和 Web 页面可用。
- admin 可以查询账号、角色、司机和指派相关审计记录。
- cyh 这类业务账号若未被授予 `audit:read`，不会看到审计入口。
- organization scope 账号不能读取租户级审计中心。
- Docker 环境可运行并通过 Go/Web/E2E 验证。
- 中文设计、计划、状态和 API contract 保持准确。

## 11. 后续方向

后续版本可以继续扩展：

- 审计日志导出。
- 组织级审计可见性。
- 审计保留策略。
- 审计事件订阅。
- 安全异常检测。
- 操作差异高亮。
