# Product Runtime v1.62 设备厂商、型号与能力模板 MVP 计划

## 目标

v1.62 的目标是把 OpenFMS 已有的数据模型能力 `device_vendors`、`device_models`、`device_capabilities` 从“数据库里存在”推进到“产品运行时可管理、可引用、可验证”。

这个版本要解决三个实际问题：

- 新建设备、认领未知设备、编辑设备档案时，型号来源不能继续写死在前端。
- 同一类设备是否支持定位、视频、抓拍、参数设置、直播等能力，需要有清晰的型号级模板。
- 后续真实设备联调时，厂商、型号、协议、能力之间要能形成可追溯的设备档案基础。

## 设计原则

- 资产仍是业务主体，设备是数据来源和命令执行载体。
- 设备类型权威来源仍是 `device_models.device_type`，不在 `devices` 中重复维护。
- 型号级能力是“默认能力模板”，具体设备可通过 `device_capabilities` 做实例级覆盖。
- P0 阶段只做轻量管理，不做复杂 CMDB、不做厂商协议插件市场。
- 能力编码必须稳定，展示文案可国际化。
- Web 表单继续遵循既定表单规范：必填标记、Help Hint、下拉优先、减少自由输入。

## 范围

### Backend

- 增加设备厂商列表 API。
- 增加设备型号列表 API。
- 增加设备型号详情 API。
- 设备型号响应中包含：
  - 厂商信息。
  - 型号编码。
  - 设备类型。
  - 支持协议。
  - 能力模板 `capabilities`。
  - 状态。
- 设备创建、设备编辑、未知设备认领时，继续支持 `model_code`，但前端应从 API 加载型号选项。
- 保持现有 `device_capabilities` 作为具体设备能力覆盖，不在 v1.62 做复杂覆盖编辑。

### Web

#### 设备建档 / 编辑

- 设备表单中的 Model 选项改为从后端 API 获取。
- 选择型号后自动显示或推导：
  - Type。
  - 默认协议或支持协议。
  - 能力摘要。
- 不再依赖前端硬编码 `deviceModelOptions` 作为主来源。
- API 加载失败时，可保留最小兜底选项，避免 demo 完全不可用。

#### Unknown Devices Claim

- Claim 为新设备时，型号下拉改为使用后端型号 API。
- 选择型号后，协议默认值应与型号支持协议保持一致。
- 保持 Claim 流程轻量，不新增复杂能力编辑。

#### 设备详情

- 在设备详情中展示“型号能力摘要”：
  - 定位能力。
  - 视频能力。
  - 媒体通道能力。
  - 远程命令能力。
  - 传感器 / IO 能力。
- 如果设备存在实例级 `device_capabilities`，可在摘要中体现“实例覆盖”；没有覆盖时显示“来自型号模板”。

### Demo Seed / 运行时兜底

- 确认 demo 型号数据可支撑当前场景：
  - JT/T 808 GPS Tracker。
  - JT/T 808 / 1078 MDVR。
  - Teltonika FMB。
- 如现有 seed 能满足，只做校验和轻量补齐。
- 设备建档、未知设备认领、命令可用性判断要能继续正常工作。

## 不做

- 不做完整配置中心。
- 不做设备厂商 CRUD 的完整页面。
- 不做设备型号 CRUD 的完整页面。
- 不做设备能力模板可视化编辑器。
- 不做协议插件管理。
- 不做按厂商差异生成复杂命令映射。
- 不做真实厂商专属适配。
- 不做设备批量导入。

## 验收点

1. Web 左上角显示 `v1.62`。
2. 登录 `admin / admin123`。
3. 打开设备新增表单，Model 下拉来自后端 API，不再只依赖前端硬编码。
4. 选择不同 Model 后，Type / Protocol 能自动联动或显示合理默认值。
5. 打开设备详情，可看到型号能力摘要。
6. 打开沪A1002 MDVR 设备详情，可看到其具备视频 / 直播相关能力摘要。
7. Unknown Devices Claim 为新设备时，Model 下拉可正常选择 demo 型号。
8. Claim 保存流程不被破坏。
9. v1.61 的设备联调诊断区域仍正常显示。
10. v1.60 / v1.59 的直播开始、停止命令可用性不被破坏。

## 具体实现任务

### Task 1：Backend 增加设备厂商与型号读取能力

- 在 repository 增加 DeviceVendor / DeviceModel 读取结构。
- 增加列表查询：
  - 按状态筛选。
  - 按设备类型筛选。
  - 按协议筛选。
  - 按关键词搜索。
- 暂不做分页也可以接受；如果实现分页，应遵循现有 Resource Workspace 契约。

### Task 2：API 增加型号查询端点

建议端点：

- `GET /api/device-vendors`
- `GET /api/device-models`
- `GET /api/device-models/{id}`

响应示例：

```json
{
  "id": "uuid",
  "vendor": {
    "id": "uuid",
    "code": "openfms-demo",
    "name": "OpenFMS Demo"
  },
  "model_code": "demo-mdvr",
  "name": "Demo MDVR",
  "device_type": "mdvr",
  "supported_protocols": ["jtt808", "jtt1078"],
  "capabilities": {
    "position": true,
    "video_live": true,
    "video_event": true,
    "remote_command": true
  },
  "status": "active"
}
```

### Task 3：Web API Client 与类型

- 增加 `DeviceVendor`、`DeviceModel` 类型。
- 增加 `getDeviceModels()` / `getDeviceVendors()` API client。
- 统一前端对 `capabilities` 的类型处理，保持 JSON 容错。

### Task 4：设备建档 / 编辑表单接入型号 API

- 移除或降级当前前端硬编码型号选项。
- Model 下拉从 API 加载。
- 选择 Model 后显示 Type。
- Protocol 默认选择型号支持协议中的首个或当前设备 `protocol_hint`。
- 如果 API 失败，展示错误或使用 demo fallback，但要避免静默错配。

### Task 5：Unknown Devices Claim 接入型号 API

- Claim 新设备时复用设备型号选项。
- 根据型号联动 `protocol_hint`。
- 保留 raw identity / protocol identity 的既有校验逻辑。

### Task 6：设备详情展示型号能力摘要

- 设备详情 API 或 Web 端通过型号 API 获取能力模板。
- 展示能力摘要时明确：
  - 来源：型号模板。
  - 如果后续设备实例覆盖存在，可扩展为“实例覆盖”。
- v1.62 可先显示型号模板，不强制完成实例覆盖 UI。

### Task 7：版本、文档与验证

- 更新 `VERSION` 为 `v1.62`。
- 新增 `docs/product-runtime-v1.62-status.md`。
- 更新 `docs/README.md` 索引。
- Docker-first 验证。

## 自动验证建议

- Go：
  - `gofmt`
  - `go test ./internal/service/repository ./internal/api/handler ./internal/api/router`
- Web：
  - `npm run build`
  - 相关页面测试，如已有测试基础则补充：
    - Devices 表单型号加载。
    - DeviceDetail 能力摘要。
    - UnknownDevices Claim 型号选择。
- Docker：
  - `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- API smoke：
  - 登录 `admin / admin123`。
  - 调用 `GET /api/device-models`。
  - 调用设备详情，确认不影响 diagnostics。

## 后续关系

- v1.63 MapAdapter 抽象不直接依赖本版本，但会受设备类型和资产图标规则影响。
- v1.67 资产图标与 marker 规则可复用 `device_models.device_type` 与能力摘要作为辅助上下文。
- v1.68 视频通道与 1078 联调增强会依赖型号能力判断视频相关能力。
- v1.69 告警与真实设备数据闭环会依赖设备类型、协议、能力模板判断告警适用性。

