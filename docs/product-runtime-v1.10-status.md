# Product Runtime v1.10 状态

日期：2026-07-14

## 1. 当前状态

Product Runtime v1.10 的代码实现、自动化验证、Docker Demo 更新和开发者浏览器验收已经完成。

当前状态：**待产品负责人验收**。

## 2. 已完成范围

- 新增正式组织管理 API：列表、创建、详情、更新和归档。
- 组织写操作要求 `organization:write` 权限和 tenant scope，组织范围账号保持只读。
- 默认 Demo `operator` 角色具备 `organization:read`，但不具备 `organization:write`；`east_ops` 和 `west_ops` 可查看各自授权子树。
- 组织管理列表在数据库层执行分页、筛选、排序和租户/组织范围约束。
- 支持创建下级组织、编辑名称和类型、停用、重新启用及归档。
- 根组织不可编辑、停用或归档。
- 停用和归档前检查活动子组织、直属未归档资产和有效账号组织范围引用。
- 启用前检查父组织仍为活动状态，已归档组织不能通过普通更新恢复。
- 组织编码创建后不可修改，租户内编码冲突返回稳定错误码。
- Web 新增组织管理工作区，使用左侧组织树和右侧详情工作台布局。
- 组织树使用 `id + parent_id` 构建，不解析 `path` 推断父子关系。
- 支持组织搜索、URL 选中状态、详情统计、直属子组织和资产/车队快捷入口。
- 组织写入后同步刷新管理树和顶部全局组织范围。
- 全局组织范围刷新支持并发保护、失败保留和 tenant/组织根/none 回退顺序。
- 新增三层 Demo 组织：上海车队下的浦东运营部、北京车队下的顺义运营部。
- 新增无业务引用的生命周期验收组织，供停用、启用和归档体验。
- 保持既有车队 UUID、资产归属及 `/api/fleets` 兼容行为不变。
- `VERSION` 已更新为 `v1.10`，Docker Web 构建自动注入版本号。

## 3. 自动化验证

| 范围 | 结果 |
|---|---|
| 组织仓储与生命周期测试 | 通过 |
| 组织 Handler、路由与权限测试 | 通过 |
| Migration 集成测试 | 通过 |
| Migration SQL 重复 up、down、恢复 up | 通过 |
| 完整 Go Docker 回归 | 通过：`go test ./... -count=1` |
| 完整 Web 单元测试 | 通过：34 个测试文件、299 项测试 |
| Web Lint | 通过 |
| Web 生产构建 | 通过 |
| 完整 Playwright E2E | 通过：55 项测试 |
| Docker Demo 重建 | 通过 |
| `git diff --check` | 通过 |

Migration 验证确认：

- 连续直接执行两次 `000025` up 不产生重复记录。
- down 精确删除 3 条未修改、无引用的 migration 记录。
- 再次 up 可恢复完整 Demo 层级。
- 三辆既有 Demo 资产的 `org_id` 在全过程中保持不变。
- `000026` 重复 up 不产生重复授权，down/up 可删除并恢复 Demo operator 的 `organization:read`。
- `east_ops` 最终只有 `organization:read`，没有 `organization:write`。

## 4. Docker 运行时验收

已完成：

- Backend、Gateway、TimescaleDB 和 Redis 健康。
- Frontend、JT/T 808 Simulator 和 Teltonika Simulator 正常运行。
- `/ready` 返回数据库与 Redis 均为 `ok`。
- 实际 Demo 数据库已更新至 `schema_migrations.version = 26`。
- 管理员 `/api/organization-scope` 返回 tenant scope 和当前租户全部活动组织。
- `east_ops` 的 `/api/organizations` 只返回 `FLEET-SH`、`PD-OPS` 和其下已有组织，不包含北京或租户根范围。
- `east_ops` 直接调用 `POST /api/organizations` 返回 `403 auth.permission_denied`，服务端不依赖 Web 隐藏按钮保证只读边界。
- 组织路径和深度正确：
  - `/root/FLEET-SH/PD-OPS`，深度 2。
  - `/root/FLEET-BJ/SY-OPS`，深度 2。
  - `/root/LIFECYCLE-TEST`，深度 1。
- 左侧副标题正确显示 `v1.10`。

## 5. 开发者验收

组织管理专项场景已在真实 Chromium 中完成并通过：

- 登录管理员账号并打开组织管理工作区。
- 查看根组织、两个车队、两个运营部和生命周期验收组织。
- 验证根组织不显示编辑、停用和归档操作。
- 验证存在活动子组织时，停用和归档均显示对应阻断原因。
- 创建下级组织并确认路径、层级和详情统计。
- 编辑组织名称。
- 验证组织创建和改名后，顶部全局组织范围同步刷新。
- 停用并重新启用无依赖组织。
- 从组织详情进入带 `organization_id` 的资产页面。
- 创建 `fleet` 类型组织后，在车队工作台中可以查询并打开该车队。
- 归档测试组织并确认写操作消失。
- 使用 `east_ops` 验证只能查看上海授权子树，且组织工作台保持只读。
- 在 1280 x 720 桌面视口复核布局，未发现文本或控件重叠。

Codex 内置浏览器控制初始化发生运行时冲突，本机界面控制也未取得 macOS 权限；因此本轮开发者验收使用项目 Playwright 驱动的真实 Chromium 和验收截图完成，没有将不可执行的逐点击 GUI 会话伪报为通过。

## 6. 产品负责人手动验收

状态：**待验收**。

建议重点验证：

- 左上角版本号为 `v1.10`。
- 组织管理页显示正确三层组织树。
- 搜索组织名称或编码。
- 创建和编辑下级组织。
- 使用“生命周期验收组织”验证停用和重新启用。
- 根组织没有编辑、停用或归档入口。
- 有子组织、资产或账号范围引用时，停用/归档显示明确阻断原因。
- 新建 `fleet` 类型组织后可在车队页看到。
- 从组织详情进入资产页时携带正确组织筛选。
- 组织变更后顶部组织范围选择器同步刷新。

## 7. 已知非阻断项

- Vite 仍提示主 Bundle 大于 500 kB，本版本未安排代码拆分。
- 既有 Web 单元测试仍会输出 React Router future flag、部分 `act(...)` 和 jsdom navigation 提示，但测试全部通过。
- E2E 历史运行会在 Demo 中留下部分业务测试数据；本轮创建的组织验收数据已清理，未删除用户已有组织。
- `/api/fleets` 继续作为兼容接口保留，组织管理以 `/api/organizations` 为正式边界。

## 8. 版本边界

v1.10 完成组织管理 MVP，不包括组织拖拽移动、批量操作、账号角色管理、委派式组织管理、独立资产分组或完整 RBAC 管理中心。产品负责人验收通过后，再将本状态更新为“已完成”。
