# Product Runtime v1.62 实现状态

## 版本

- 当前版本：`v1.62`
- 主线目标：设备厂商、型号与能力模板 MVP

## 已实现

- 新增设备目录只读 API：
  - `GET /api/device-vendors`
  - `GET /api/device-models`
  - `GET /api/device-models/{id}`
- 新增后端 `DeviceCatalogRepository`，复用现有 `device_vendors`、`device_models` 数据表。
- 设备新增表单的 Model 下拉改为从后端型号 API 加载。
- 设备编辑表单的 Model 下拉改为从后端型号 API 加载。
- Unknown Devices Claim 新设备时，Model 下拉改为从后端型号 API 加载。
- 选择型号后，Type 与 Protocol 按型号数据联动。
- 设备详情增加“型号能力摘要”，展示厂商、型号、类型、支持协议和能力摘要。
- 保留 Demo fallback 型号，避免 API 异常时阻塞 demo 操作。
- 版本号更新为 `v1.62`。

## 手工反馈修复

- 修复 Add Device 中选择 Teltonika/FMB 型号时仍默认 `terminal_id` 的问题：
  - Teltonika/FMB 默认使用 `imei`。
  - JT/T 808 / 1078 默认使用 `terminal_id`。
  - 其它协议默认使用 `vendor_device_id`。
- 移除 Add Device 表单中数据库不支持的身份类型选项：
  - `terminal_phone`
  - `serial_no`
- 后端增加设备身份类型白名单校验，非法身份类型返回 `device.invalid_request`。
- 后端增加设备身份冲突错误映射，重复身份返回 `device.identity_conflict`，不再泛化为 500。
- Add Device 与 Unknown Device Claim 的前端错误提示改为优先显示后端业务错误码对应文案。

## 边界说明

- 本版本不做设备厂商/型号 CRUD 页面。
- 本版本不做能力模板可视化编辑器。
- 本版本不做协议插件机制或插件市场。
- 本版本不做实例级设备能力覆盖编辑；`device_capabilities` 后续再产品化。

## 自动验证

已通过：

- Docker Go 镜像执行 `gofmt`。
- Docker Go 镜像执行针对性测试：
  - `./internal/service/repository`
  - `./internal/api/handler`
  - `./internal/api/router`
- `web` 执行 `npm run build`。

- Docker demo rebuild：
  - `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- Backend ready：
  - `GET http://localhost:8080/ready`
- API smoke：
  - `GET /api/device-models?status=active` 可返回 demo 型号：
    - `demo-jtt808-tracker`
    - `demo-mdvr`
    - `demo-teltonika-fmb`
  - 设备详情 diagnostics 仍可返回 `preferred_protocol` 与 `protocol_identity`。
- Web：
  - 左上角版本号可从构建产物确认包含 `v1.62`。
  - `npm run test:unit -- src/test/pages/Devices.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/UnknownDevices.test.tsx` 通过。
- 手工反馈修复后补充验证：
  - Add Device API smoke：Teltonika/FMB + `imei` + Bound Asset 返回 `201 Created`。
  - 重复设备身份返回 `409 device.identity_conflict`。
  - Unknown Device Claim synthetic smoke 返回 `200 OK`。
  - 临时 smoke 数据已清理。

## 手工验收建议

1. 登录 `admin / admin123`。
2. 确认 Web 左上角版本号为 `v1.62`。
3. 打开设备新增表单：
   - Model 下拉可见 demo 型号。
   - 选择不同 Model，Type / Protocol 会联动。
4. 打开沪A1002 MDVR 设备详情：
   - 可看到“型号能力摘要”。
   - 可看到视频直播、媒体通道、远程命令等能力标签。
   - v1.61 的“联调诊断”仍正常显示。
5. 打开 Unknown Devices，Claim 为新设备：
   - Model 下拉可正常选择。
   - Protocol 会随 Model 联动。
   - 保存失败时仍有明确错误提示。

## 后续关系

- v1.68 视频通道与 1078 联调增强可复用型号能力判断视频能力。
- v1.69 告警闭环可复用设备类型和能力模板判断告警适用性。
