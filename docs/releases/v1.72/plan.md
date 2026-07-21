# Product Runtime v1.72 系统配置中心第一阶段计划

**状态:** Implemented  
**范围:** Web / Backend API / Data Contract / Demo 验证  
**文档位置:** `docs/releases/v1.72/plan.md`

## 1. 版本目标

v1.72 的目标是建立 OpenFMS 的“系统配置中心第一阶段”，把当前散落在多个页面和后台 seed 中的基础配置能力，收敛到一个清晰、可扩展、但不复杂的配置入口。

v1.72 不追求一次性完成完整配置平台，而是先解决几个现实问题：

- 设备厂商、型号、协议、能力模板目前更多像 demo seed，缺少统一查看和维护入口。
- 地图供应商配置已有页面，但它属于系统配置的一部分，不应长期孤立。
- 资产图标和 marker 规则后续会影响地图、告警、状态表达，需要先形成配置边界。
- 设备接入、诊断、命令、视频、地图都依赖基础参数。如果配置体系不稳定，后续功能会继续散落。

## 2. 背景

OpenFMS 当前已经具备：

- 设备厂商 / 型号 / 能力模板基础数据。
- 设备建档时可以选择型号。
- 地图供应商配置页面。
- 接入诊断中心和设备治理闭环。
- 多地图供应商基础抽象。
- 资产、设备、司机、组织、告警、命令等 Resource Workspace 模式。

但系统配置目前没有统一的产品边界。继续开发下去，如果每个业务页面都临时加配置项，会导致：

- 配置入口分散。
- 后台 seed 与 Web 可维护能力不一致。
- 设备型号能力、命令能力、视频通道、地图能力之间缺少一致的查看方式。
- 后续企业部署时，用户难以理解“系统初始化后应该先配置什么”。

v1.72 应先把“配置中心”作为一个明确模块建立起来。

## 3. 产品定位

系统配置中心面向：

- 平台管理员。
- 实施工程师。
- 企业部署维护人员。

它不是普通车队运营人员的高频页面，也不是业务工作台。它的职责是维护平台运行需要的基础参数。

建议左侧导航名称：

- 中文：`系统配置`
- 英文：`System Settings`
- 路由：`/system-settings`

页面建议采用“配置分区工作台”：

```mermaid
flowchart TD
  A["System Settings"] --> B["Device Catalog"]
  A --> C["Map Providers"]
  A --> D["Asset Marker Rules"]
  A --> E["Dictionary Overview"]
  B --> B1["Vendors"]
  B --> B2["Models"]
  B --> B3["Capabilities"]
```

## 4. 设计原则

### 4.1 先统一入口，再补复杂管理

v1.72 首要价值是形成统一配置入口和清晰信息架构。不是把所有配置都做成完整 CRUD。

### 4.2 配置中心不替代业务页面

设备建档仍在 Devices，地图使用仍在 Map，资产管理仍在 Vehicles / Asset Detail。配置中心只管理基础参数和模板。

### 4.3 P0 保持租户级配置边界

系统配置属于租户级管理能力。P0 只允许 tenant scope 且有配置权限的账号访问写操作。

### 4.4 不引入复杂配置引擎

不做规则引擎、不做插件市场、不做多级审批、不做配置发布流程。先用已有表和 API，必要时做轻量补充。

### 4.5 配置必须能解释业务影响

配置中心不仅展示字段，还要说明这些配置影响哪里：

- 设备型号影响设备建档、接入诊断、命令能力、视频通道。
- 地图供应商影响地图页、轨迹回放、围栏展示。
- marker 规则影响地图资产状态表达。

## 5. 实现范围

### 5.1 新增 System Settings 页面

新增 `/system-settings` 页面，采用配置工作台模式。

页面包含四个分区：

1. Device Catalog：设备厂商、型号、协议、能力模板。
2. Map Providers：地图供应商、默认地图、凭据状态。
3. Asset Marker Rules：资产图标和状态 marker 规则占位。
4. Dictionary Overview：关键字典项概览占位。

P0 以“可查看 + 可跳转 + 少量可编辑”为主。

### 5.2 Device Catalog 管理 MVP

在配置中心内提供 Device Catalog 分区：

- 设备厂商列表。
- 设备型号列表。
- 支持按厂商、协议、设备类型筛选。
- 显示型号能力摘要：
  - 定位能力。
  - 视频能力。
  - 命令能力。
  - 传感器 / IO 能力。
- 支持查看型号详情抽屉。

P0 可以先不做完整创建/编辑。如果当前已有 API 支持写操作不足，则 v1.72 只做只读管理视图，并在计划中明确后续扩展。

### 5.3 Map Providers 收敛入口

当前已有 `/map-settings` 页面。v1.72 不删除旧页面，先做以下处理：

- System Settings 中增加 Map Providers 卡片和入口。
- 可以复用现有 Map Settings 页面作为详情页。
- 左侧导航是否保留单独“地图设置”需要谨慎：
  - P0 可暂时保留，避免破坏用户习惯。
  - 后续稳定后再考虑并入 System Settings。

### 5.4 Asset Marker Rules 占位

资产 marker 规则是后续地图体验的关键，但 v1.72 不做完整规则编辑。

P0 定义并展示规则模型占位：

- asset_type。
- status。
- icon_key。
- color。
- priority。
- description。

如果没有后端表，先以前端静态 demo rules + 文档契约形式表达，不落复杂数据结构。

### 5.5 Dictionary Overview 占位

展示关键字典分组：

- device status。
- device lifecycle。
- asset status。
- asset lifecycle。
- alert severity。
- command status。

P0 只读，说明哪些是系统 canonical 状态，哪些未来允许租户覆盖显示名。

### 5.6 权限与 scope

访问建议：

- 只读：`dictionary:read` 或 `tenant:read`。
- 写配置：`dictionary:write`。
- P0 对写操作要求 tenant scope。

如果账号没有租户级 scope：

- 可以显示只读提示，或直接显示 PermissionDenied。
- 不做默认放权。

## 6. 非目标

v1.72 不做：

- 完整 CMDB。
- 厂商协议插件市场。
- 协议解析插件安装。
- 配置审批流。
- 配置版本发布。
- 资产 marker 复杂规则引擎。
- 地图 SDK 深度集成。
- 设备型号复杂编辑器。
- 多租户配置继承体系。
- Web 大规模 UI 重构。

## 7. 数据 / API / 权限影响

### 7.1 数据模型

优先复用现有表：

- `device_vendors`
- `device_models`
- `map_providers`
- `map_settings`

P0 不强制新增表。

Asset Marker Rules 如果需要持久化，建议后续单独设计表，不在 v1.72 临时硬塞。

### 7.2 API Contract

需要更新 `docs/api-contract-v1.md`：

- 明确 System Settings 页面使用的 API。
- 明确 Device Catalog 的只读契约。
- 明确 Marker Rules 目前为 UI / contract placeholder，后续再持久化。

### 7.3 权限

配置中心应遵循：

- 读：`dictionary:read`
- 写：`dictionary:write`
- 写操作必须 tenant scope

后续如有更细权限，可扩展为：

- `device_catalog:read`
- `device_catalog:write`
- `map_provider:write`
- `marker_rule:write`

P0 不急着拆权限。

## 8. 实施任务拆分

### Task 1：System Settings 页面骨架

- 新增 `/system-settings` 路由。
- 新增左侧导航入口。
- 页面分区展示 Device Catalog、Map Providers、Asset Marker Rules、Dictionary Overview。
- 按权限和 scope 显示只读/可配置状态。

### Task 2：Device Catalog 分区

- 复用 `GET /device-vendors` 和 `GET /device-models`。
- 实现厂商、协议、设备类型筛选。
- 实现型号能力摘要。
- 实现型号详情抽屉。

### Task 3：Map Providers 入口收敛

- System Settings 中展示当前默认地图供应商、凭据状态、渲染模式。
- 提供跳转到现有 `/map-settings` 的入口。
- 不移除现有 Map Settings 导航。

### Task 4：Marker Rules 与 Dictionary Overview 占位

- 展示 P0 marker rule demo model。
- 展示关键 canonical dictionaries 概览。
- 标注哪些后续可配置、哪些是系统状态机。

### Task 5：文档、测试、Docker

- 更新 `VERSION` 为 `v1.72`。
- 更新 `docs/api-contract-v1.md`。
- 创建 `docs/releases/v1.72/status.md`。
- Web 页面测试。
- `npm run build`。
- `go test ./internal/...`。
- Docker demo rebuild。

## 9. 人工验收点

1. 左上角版本显示 `v1.72`。
2. 左侧导航出现“系统配置”。
3. `/system-settings` 能正常打开。
4. Device Catalog 分区能看到设备厂商和型号。
5. 型号能力摘要能显示定位、视频、命令、传感器等能力。
6. 设备型号详情抽屉可打开。
7. Map Providers 分区能看到默认地图和凭据状态，并能跳转 Map Settings。
8. Marker Rules 占位能说明不同资产状态 marker 的基础模型。
9. Dictionary Overview 能看到关键状态字典分组。
10. 非租户级账号不能执行配置写操作。
11. Devices、Map Settings、Ingestion Diagnostics 既有功能不受影响。

## 10. 风险与处理

| 风险 | 处理 |
| --- | --- |
| 配置中心变成大而全系统 | v1.72 只做统一入口和只读/轻量管理 |
| 过早做复杂编辑器 | Device Catalog P0 以查看和解释为主 |
| 与 Map Settings 重复 | 先收敛入口，不急着删除旧页面 |
| Marker Rules 无后端表 | v1.72 明确为占位和契约，不伪装成完整功能 |
| 权限边界不清 | 写操作要求 `dictionary:write` + tenant scope |

## 11. 后续衔接

- v1.73：设备型号与能力模板在命令、媒体、接入诊断中的一致性使用。
- v1.74：资产 marker 规则持久化与地图应用。
- v1.75：真实业务 Demo 场景打磨，围绕接入、定位、告警、命令、视频占位、报表形成端到端演示。
