# Product Runtime v1.21：设备管理闭环实施计划

日期：2026-07-16

设计依据：[Product Runtime v1.21：设备管理闭环设计](../specs/2026-07-16-product-runtime-v1.21-device-management-design.md)

## 1. 分支

```text
codex/product-runtime-v1.21-device-management
```

建议从最新 `main` 切出。当前 `main` 若存在未推送文档提交，应先由用户决定是否推送远程；本地开发可继续基于当前 `main`。

## 2. 主线

v1.21 聚焦“设备管理闭环”：

- 设备建档表单。
- 设备基础信息编辑。
- 设备身份展示与新增。
- 设备组件基础展示。
- 设备与资产绑定关系展示和基础维护入口。
- Unknown Device Claim 与设备建档表单衔接。

## 3. 不做范围

- 不做设备命令下发。
- 不做固件升级。
- 不做完整 SIM 管理。
- 不做设备批量导入。
- 不做完整视频通道配置。
- 不做多设备资产可信源仲裁。
- 不做地图资产面板实现。
- 不引入新基础设施。

## 4. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-16-product-runtime-v1.21-device-management-design.md`
- `docs/superpowers/plans/2026-07-16-product-runtime-v1.21-device-management.md`
- `docs/README.md`

工作：

1. 明确 v1.21 主线和不做范围。
2. 明确设备建档字段、设备详情分区、身份规则、组件边界。
3. 明确 Unknown Device Claim 与设备建档的衔接方式。
4. 明确 API、权限、scope、自动化测试和手动验收点。

提交：

```text
docs: plan device management v1.21
```

## 5. Task 1：API 契约校准

文件：

- `docs/api-contract-v1.md`
- `web/src/types/index.ts`
- `web/src/api/client.ts`
- `web/src/test/api/client-*.test.ts`

工作：

1. 校准 `DeviceCreateRequest`、`DeviceUpdateRequest`、`DeviceIdentityCreateRequest` 类型。
2. 明确设备建档字段与后端 payload。
3. 明确 Unknown Device Claim New Device 复用设备建档字段。
4. 补齐 client 方法和参数测试。

提交：

```text
docs: define device management contract
```

验收：

- Web 类型与 API 契约一致。
- client 测试覆盖创建设备、更新设备、新增身份、claim new/existing device。

## 6. Task 2：设备建档与编辑 API

文件：

- `internal/api/handler/device.go`
- `internal/api/handler/device_test.go`
- `internal/service/repository/device.go`
- `internal/service/repository/device_test.go`
- 可能涉及 `internal/service/repository/binding.go`

工作：

1. 确认 `POST /api/devices` 可创建正式设备。
2. 支持名称、序列号、型号、协议提示、状态、备注。
3. 支持创建主身份。
4. 可选绑定资产。
5. `PUT /api/devices/{id}` 支持基础信息编辑。
6. 保证档案状态与 runtime online status 分离。

提交：

```text
feat(api): support device profile management
```

验收：

- 身份重复返回稳定错误码。
- 非法状态返回稳定错误码。
- organization scope 不能绑定越权资产。
- tenant scope 可创建未绑定资产的设备。

## 7. Task 3：设备身份与组件 API 补齐

文件：

- `internal/api/handler/device_identity.go` 或现有 device handler。
- `internal/api/handler/device_component.go` 或现有 device handler。
- `internal/service/repository/device_identity.go`
- `internal/service/repository/device_component.go`
- 对应测试。

工作：

1. `GET /devices/{id}/identities` 返回设备身份列表。
2. `POST /devices/{id}/identities` 新增身份。
3. `GET /devices/{id}/components` 返回组件列表。
4. 如已有组件 seed，确保 MDVR/camera/sensor 能展示。
5. P0 可不实现组件编辑，但响应结构应稳定。

提交：

```text
feat(api): expose device identities and components
```

验收：

- 设备详情可拿到 identities。
- 新增身份后后续 unknown/gateway identity matching 不被破坏。
- components 空列表和已有组件都能稳定返回。

## 8. Task 4：Web 设备建档和详情维护

文件：

- `web/src/pages/Devices.tsx`
- `web/src/pages/DeviceDetail.tsx`
- `web/src/components/devices/*`
- `web/src/App.css`
- `web/src/i18n/index.ts`
- `web/src/test/*`

工作：

1. 设备列表增加“创建设备”操作。
2. 新增设备表单，字段遵循设计文档。
3. 设备详情 Profile 支持编辑。
4. 设备详情 Identities 支持新增身份。
5. 设备详情 Binding 和 Components 展示清晰。
6. 表单体验遵循 v1.15 之后的 Filter/Form 行为，不逐字符触发远程操作。

提交：

```text
feat(web): add device profile management
```

验收：

- admin 可创建设备。
- 创建设备后进入设备详情。
- 编辑设备后详情更新。
- 新增身份后身份列表更新。
- 错误提示不吞掉后端错误。

## 9. Task 5：Unknown Device Claim 衔接

文件：

- `internal/api/handler/unknown_device.go`
- `internal/service/repository/unknown_device.go`
- `web/src/pages/UnknownDevices.tsx`
- `web/src/components/devices/*`
- 对应测试。

工作：

1. Claim New Device 表单复用设备建档字段。
2. 自动带入 unknown device 的协议、身份类型和身份值。
3. Claim Existing Device 支持选择已有设备并新增身份。
4. Claim 成功后提供进入设备详情的入口。
5. 保留 Ignore、Block 的原有行为。

提交：

```text
feat(web): connect unknown device claim to device profiles
```

验收：

- Unknown Device Claim New Device 生成正式设备。
- 生成设备带有正确 identity。
- Claim Existing Device 不创建重复设备，只新增身份。
- Claim 后未知设备状态变为 claimed。

## 10. Task 6：Demo Seed 与 Docker 验证

文件：

- `internal/infra/db/seed.go` 或现有 seed 文件。
- `deploy/compose.yaml` 如需调整。
- `docs/testing.md`
- `docs/product-runtime-v1.21-status.md`

工作：

1. 确认 demo 中至少有一台设备包含多个 identities 或 components。
2. 确认 Unknown Device demo 数据可用于 Claim 验收。
3. 更新版本显示为 `v1.21`。
4. 写 v1.21 状态文档。
5. 在 Docker 中完成自动化验证和手动验收准备。

提交：

```text
chore: prepare product runtime v1.21 acceptance
```

## 11. 自动化验证

本地无 Go 环境时，Go 验证必须通过 Docker 执行。

建议命令：

```text
docker compose build
docker compose up -d
docker compose ps
docker compose exec backend go test ./...
docker compose exec frontend npm test -- --run
```

如项目当前 frontend 容器不包含测试命令，则使用既有 Web 测试方式或 `npm` Docker 命令。

## 12. 手动验收点

1. 左上角版本号显示 `v1.21`。
2. admin 登录后打开设备列表。
3. 点击创建设备，填写名称、序列号、协议、主身份，保存成功。
4. 新设备详情页可打开，Profile 内容正确。
5. 编辑设备名称或备注后，刷新仍保持。
6. 新增一个非重复身份，列表更新。
7. 尝试新增重复身份，看到明确错误。
8. 设备详情可看到绑定资产区域和组件区域。
9. 打开 Unknown Devices，Claim New Device 后进入设备详情。
10. Claim Existing Device 后，该设备 identities 增加对应身份。
11. organization scope 用户不能看到越权设备，也不能进入 tenant-only Unknown Devices。
12. 地图、资产详情、轨迹、告警、Dashboard、全局搜索基础回归正常。

## 13. 完成定义

v1.21 完成时应满足：

- 设备可以从 Web 正常创建和维护。
- Unknown Device Claim 后设备档案可继续补全。
- 设备身份从隐藏兼容字段升级为可见、可维护资源。
- 组件至少可展示，为 MDVR/传感器/视频通道后续增强打基础。
- 所有新增能力遵守 tenant、scope、RBAC。
- Docker runtime 下通过自动化验证和开发者手动验收。

