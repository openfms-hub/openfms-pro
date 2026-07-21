# Product Runtime v1.74 资产 Marker 规则持久化与地图应用计划

**状态:** Implemented，待人工验收  
**范围:** Backend API / Database Migration / Web / System Settings / Map / Demo Seed / 测试验证  
**文档位置:** `docs/releases/v1.74/plan.md`

## 1. 版本目标

v1.74 的目标是把 v1.72 中的 Asset Marker Rules 从“静态占位说明”推进到可持久化、可配置、可在实时地图中应用的 MVP。

本版本重点回答一个问题：

> 不同资产类型、不同运行状态、不同告警状态，应如何用统一、可配置、可解释的 marker 样式在地图上表达？

## 2. 背景

OpenFMS 当前已经具备：

- 实时地图资产 marker 与 popup。
- 地图资产面板，可在当前组织范围内筛选、选择和定位资产。
- 告警状态可影响地图 marker 的告警态。
- System Settings 已有 Asset Marker Rules 占位。
- v1.63-v1.65 已建立 MapAdapter 与地图供应商配置的基础链路。

但当前 marker 表达仍存在几个问题：

- marker 颜色和状态表达主要散落在 Web 页面逻辑中。
- System Settings 中的 marker rules 只是静态说明，用户无法调整。
- 后续车辆、船舶、人员、宠物、无人机等多资产类型扩展时，不能继续靠硬编码堆规则。
- 告警、离线、数据陈旧、运行中、停止等状态优先级需要形成统一解释。

v1.74 应建立轻量、明确、可扩展的 marker rule 基础。

## 3. 产品定位

v1.74 不是完整地图可视化平台，也不是复杂规则引擎。

面向用户：

- 平台管理员：配置资产在地图上的基础图标、颜色和状态表达。
- 运营人员：在地图上快速识别告警、离线、运行、停止和数据陈旧资产。
- 实施人员：给不同业务场景配置更直观的 marker 展示。

## 4. 设计原则

### 4.1 资产是地图运营主对象

marker 规则作用于资产，不作用于设备。设备只作为资产位置、状态、告警、媒体和传感器的数据来源。

这继续遵循 OpenFMS 的基本原则：

- 资产在地图上唯一展示。
- 一个资产绑定多个设备时，不应产生多个资产 marker。
- marker 状态由资产级运行上下文聚合后决定。

### 4.2 简单规则优先，不做规则引擎

P0 只支持平台预定义状态槽位：

| 规则类型 | 示例 |
|---|---|
| `alert_active` | 有未关闭告警 |
| `online_moving` | 在线且运行中 |
| `online_stopped` | 在线但停止 |
| `stale` | 数据陈旧 |
| `offline` | 离线 |
| `unknown` | 状态未知 |

不支持用户自定义表达式，例如 `speed > 80 and fuel < 20`。复杂规则后续应进入告警规则或运营视图，不放在 marker rule MVP 中。

### 4.3 优先级必须明确

同一资产可能同时满足多个状态。例如在线车辆也可能有未关闭告警。

P0 优先级建议：

1. `alert_active`
2. `stale`
3. `offline`
4. `online_moving`
5. `online_stopped`
6. `unknown`

优先级可配置，但系统 seed 必须提供合理默认值。

### 4.4 先使用内置 icon_key，不做图片上传

v1.74 不做自定义图片上传和媒体资源管理。

P0 使用内置 `icon_key`：

- `vehicle`
- `truck`
- `bus`
- `van`
- `ship`
- `person`
- `pet`
- `drone`
- `default_asset`

地图实际展示可先使用 CSS marker 或现有图标能力，不强制引入复杂 SVG/图片资源库。

### 4.5 配置中心负责规则维护，地图只负责应用

System Settings 是 marker rule 的管理入口。Map 页面不承担规则编辑，只读取运行时规则并应用。

## 5. 实现范围

### 5.1 数据模型

新增轻量表，建议命名为 `asset_marker_rules`。

建议字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | UUID | 主键 |
| `tenant_id` | UUID | 租户 |
| `asset_type` | text | 资产类型，例如 `vehicle` |
| `state_key` | text | 状态槽位，例如 `alert_active` |
| `icon_key` | text | 内置图标 key |
| `color` | text | marker 主色，建议 hex |
| `priority` | integer | 匹配优先级，数值越小越优先 |
| `label` | text | 显示名 |
| `description` | text | 说明 |
| `enabled` | boolean | 是否启用 |
| `created_at` / `updated_at` | timestamptz | 审计时间 |

约束建议：

- `tenant_id + asset_type + state_key` 唯一。
- `color` P0 做基础格式校验。
- `priority` 为正整数。

### 5.2 API

新增或补充 API：

| Method | Path | 权限 | 说明 |
|---|---|---|---|
| GET | `/asset-marker-rules` | `dictionary:read` | 获取当前租户 marker 规则 |
| PUT | `/asset-marker-rules` | `dictionary:write` | 批量保存当前租户 marker 规则 |

P0 使用批量保存，避免为每条规则做复杂 CRUD 页面。

API 返回应包含：

- 当前租户规则。
- 系统默认规则是否被覆盖。
- 最终生效规则。

### 5.3 Demo Seed

为 OpenFMS Demo 租户提供车辆默认规则：

| state_key | icon_key | color | priority |
|---|---|---|---|
| `alert_active` | `vehicle` | `#dc2626` | 10 |
| `stale` | `vehicle` | `#f59e0b` | 20 |
| `offline` | `vehicle` | `#64748b` | 30 |
| `online_moving` | `vehicle` | `#16a34a` | 40 |
| `online_stopped` | `vehicle` | `#2563eb` | 50 |
| `unknown` | `vehicle` | `#475569` | 60 |

### 5.4 System Settings 编辑 MVP

在 System Settings 的 Asset Marker Rules 分区中：

- 展示规则列表。
- 支持修改：
  - `icon_key`
  - `color`
  - `priority`
  - `enabled`
  - `label`
  - `description`
- 提供保存按钮。
- 提供恢复默认值按钮。
- 无 `dictionary:write` 权限时只读展示。

页面不做：

- 规则新增任意状态。
- 自定义表达式。
- 图片上传。
- 多组织 override。

### 5.5 地图应用

Map 页面读取 marker rules 后：

- 根据资产运行上下文解析 `state_key`。
- 找到对应 marker rule。
- 使用 rule 的 `icon_key` 和 `color` 渲染 marker。
- Popup 中显示当前 marker 状态 label。
- 地图资产面板中的资产状态颜色与 marker 保持一致。

状态解析 P0 输入来源：

- `open_alert_count` 或当前资产告警状态。
- asset state snapshot 的在线 / 离线 / stale。
- speed 或 runtime 状态判断 moving / stopped。

### 5.6 图例

地图页增加轻量图例：

- 显示当前生效 marker rules。
- 只展示启用规则。
- 点击或查看图例不改变地图筛选。

图例作用是解释 marker，不应变成新的筛选面板。

## 6. 非目标

v1.74 不做：

- 图片上传和自定义图标资源库。
- 复杂 marker 规则表达式。
- 地图聚合。
- 热力图。
- 线路 / 任务 / 风险名单样式。
- 多组织规则继承。
- 跨租户共享规则模板。
- 地图 SDK 深度改造。
- 对轨迹回放 marker 做完整重构。
- 对围栏绘制能力做增强。

## 7. 数据 / API / 权限影响

### 7.1 数据影响

- 新增 `asset_marker_rules` 表。
- 新增 demo seed。
- 不修改 `assets`、`devices`、`asset_state_snapshots` 主结构。

### 7.2 API 影响

新增 marker rules API 后，需要更新 `docs/api-contract-v1.md`。

建议响应示例：

```json
{
  "data": [
    {
      "id": "rule-uuid",
      "asset_type": "vehicle",
      "state_key": "alert_active",
      "icon_key": "vehicle",
      "color": "#dc2626",
      "priority": 10,
      "label": "Active alert",
      "description": "Asset has open alerts",
      "enabled": true
    }
  ]
}
```

### 7.3 权限

沿用：

- 读取：`dictionary:read`
- 写入：`dictionary:write`

P0 写入要求 tenant-wide scope。组织 scoped 用户只读。

## 8. 实施任务拆分

### Task 1：数据迁移与 seed

- 新增 `asset_marker_rules` 表。
- 增加默认 demo marker rules。
- 补充迁移测试或 Docker migration 验证。

### Task 2：Backend API

- 实现 `GET /asset-marker-rules`。
- 实现 `PUT /asset-marker-rules`。
- 做字段校验、权限校验和租户隔离。
- 写入审计日志。

### Task 3：System Settings 编辑

- 将静态 marker rules 替换为 API 数据。
- 增加最小编辑表单。
- 支持保存和恢复默认。
- 保持只读权限状态。

### Task 4：Map 页面应用规则

- Map 页面加载 marker rules。
- 抽出资产状态到 `state_key` 的解析函数。
- marker 和资产面板统一使用 rule color / label。
- 增加轻量图例。

### Task 5：测试与 Docker 验证

- Backend repository / handler 测试。
- Web 单测覆盖 System Settings 与 Map marker rule 应用。
- `npm run build`。
- Docker 内 `go test ./internal/...`。
- Docker demo rebuild。

## 9. 人工验收点

1. 左上角版本显示 `v1.74`。
2. System Settings 中 Asset Marker Rules 不再只是静态占位，而是可查看当前租户规则。
3. 有写权限账号可以修改车辆告警 / 离线 / 运行等状态颜色并保存。
4. 刷新页面后 marker rules 仍保留。
5. 地图上有未关闭告警的资产 marker 使用告警规则颜色。
6. 地图上离线、运行、停止、数据陈旧资产使用对应规则颜色。
7. 地图资产面板中的状态表达与地图 marker 一致。
8. 地图图例能解释当前 marker 状态颜色。
9. 无写权限账号只能查看规则，不能保存。
10. 设备绑定多个设备时，地图仍只显示一个资产 marker。

## 10. 风险与处理

| 风险 | 处理 |
|---|---|
| 规则编辑过度复杂 | P0 只允许编辑内置状态槽位 |
| marker 状态与资产列表状态不一致 | 抽出统一 `state_key` 解析函数 |
| 用户误以为可上传自定义图标 | 文案明确 v1.74 使用内置 icon_key |
| 规则影响地图性能 | 规则数量很小，前端本地 map 查找即可 |
| 后续多资产类型扩展困难 | 表中保留 `asset_type`，但 P0 seed 先覆盖 vehicle |

## 11. 后续衔接

- v1.75：真实业务 Demo 场景打磨，围绕接入、定位、告警、命令、视频占位、报表形成端到端演示路径。
- 后续地图版本：资产聚合、保存视图、路线 / 任务 / 风险名单 marker 表达。
- 后续配置版本：自定义图标资源库与租户级主题配置。
