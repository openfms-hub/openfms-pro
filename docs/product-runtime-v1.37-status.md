# OpenFMS Product Runtime v1.37 状态记录

## 目标

建立 P0 资源操作的审计覆盖基线，让资产、设备、组织、车队和未知设备治理的关键变更可在 `Audit Logs` 中追踪。

## 本次完成

- 资产/车辆：
  - `/vehicles` 创建写入 `asset.created`。
  - `/vehicles/{id}` 更新写入 `asset.updated`。
  - `/vehicles/{id}` 删除/归档写入 `asset.archived`。
- 车队旧兼容接口：
  - `/fleets` 创建写入 `fleet.created`。
  - `/fleets/{id}` 更新写入 `fleet.updated`。
  - `/fleets/{id}` 删除/归档写入 `fleet.archived`。
- 组织：
  - `/organizations` 创建写入 `organization.created`。
  - `/organizations/{id}` 更新写入 `organization.updated`。
  - `/organizations/{id}` 删除/归档写入 `organization.archived`。
- 设备：
  - `/devices` 创建写入 `device.created`。
  - `/devices/{id}` 更新写入 `device.updated`。
  - `/devices/{id}/identities` 创建写入 `device_identity.created`。
  - `/devices/{id}/components` 创建写入 `device_component.created`。
  - 创建设备时同时绑定资产，写入 `asset_device_binding.created`。
- 未知设备治理：
  - Ignore 写入 `unknown_device.ignored`。
  - Block 写入 `unknown_device.blocked`。
  - Claim 写入 `unknown_device.claimed`。
  - Claim 后绑定资产写入 `asset_device_binding.created`。

## 已有覆盖确认

以下能力在本版本前已经具备 repository 层审计，本次未重复写入：

- 账号创建、更新、禁用、启用、重置密码。
- 账号角色/范围绑定替换。
- 角色创建、更新、归档、权限替换。
- 司机创建、更新、禁用、启用。
- 司机资产分配创建、结束。
- 设备与资产绑定/解绑。

## 设计原则

- 审计写入不阻断主业务。主业务成功后，审计失败不影响用户操作结果。
- 审计记录不写入密码等敏感明文。
- action 命名采用稳定资源语义，例如 `asset.updated`、`device_identity.created`、`unknown_device.ignored`。
- `before_data` / `after_data` 只记录关键字段，避免把完整对象无选择地写入审计日志。

## 验收建议

1. 打开 Web，确认左上角版本为 `v1.37`。
2. 新建设备，进入 `Audit Logs`，筛选 `device.created`。
3. 更新设备 Profile，筛选 `device.updated`。
4. 新增设备身份，筛选 `device_identity.created`。
5. 创建或更新车辆资产，筛选 `asset.created` / `asset.updated`。
6. 对 Unknown Device 执行 Ignore 或 Block，筛选 `unknown_device.ignored` / `unknown_device.blocked`。
7. Claim Unknown Device，筛选 `unknown_device.claimed`。
8. 检查审计详情中包含 actor、action、resource type、resource id、时间和关键 before/after 数据。
