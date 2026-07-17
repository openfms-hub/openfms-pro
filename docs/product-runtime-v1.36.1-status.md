# OpenFMS Product Runtime v1.36.1 状态记录

## 修复目标

v1.36.1 是 v1.34-v1.36 的收口修复版本，重点处理人工验收反馈：

- 资产绑定/解绑设备后，`Audit Logs` 中没有审计记录。
- Unknown Device Claim 弹窗中 `Raw Value` 的 Help Hint 持续显示，影响后续操作。
- Unknown Device Claim 保存失败时缺少错误提示，表现为点击 `Save` 无反应。

## 本次修复

- `AuditRepository` 增加写入能力。
- `POST /devices/{id}/asset-binding` 写入 `asset_device_binding.created` 审计记录。
- 绑定设备导致旧绑定结束时，写入 `asset_device_binding.ended` 审计记录。
- `DELETE /devices/{id}/asset-binding` 写入 `asset_device_binding.ended` 审计记录。
- `FieldHint` 点击后主动释放焦点，CSS 不再因 `focus-within` 长时间显示提示浮层。
- Unknown Device Claim 增加错误提示：
  - 缺少必填字段时显示 `claim_required`
  - API 失败时显示 `claim_failed`

## 当前审计覆盖事实

当前项目不是所有业务对象操作都已完整审计。已较明确覆盖：

- 账号：创建、更新、启停、重置密码、角色范围绑定变更。
- 角色：创建、更新、归档、权限替换。
- 司机：创建、更新、启停状态变化。
- 司机资产指派：创建、结束。
- 资产设备绑定：本版本补充绑定、解绑、替换导致的结束记录。

尚未完整统一覆盖，后续需要专门版本补齐：

- 车辆/资产建档、更新、删除。
- 设备建档、更新、删除、身份/组件/媒体通道变更。
- 组织/车队创建、更新、归档。
- Unknown Device 的 Ignore、Block、Claim。
- 告警规则、围栏、地图设置、通知配置等。

## 后续建议

建议单独规划一个版本：`Audit Coverage Baseline`。目标不是零散补点，而是制定统一审计原则：

- 哪些资源必须审计。
- 哪些 action 命名规范。
- before/after/metadata 各记录什么。
- 前端哪些操作完成后应能在 `Audit Logs` 查到。
