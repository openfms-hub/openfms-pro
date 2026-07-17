# OpenFMS Product Runtime v1.36.2 状态记录

## 修复目标

修复 Unknown Device Claim 新设备时，如果同时选择已有资产绑定，保存失败的问题。

## 原因

Claim 新设备时，后端默认把新设备绑定为 `primary_tracker`。如果目标资产已经存在有效的 `primary_tracker` 绑定，会触发 `asset_device_bindings` 的唯一约束，导致 Claim 保存失败。

## 本次修复

- Unknown Device Claim 的可选资产绑定增加 `binding_role`。
- Web 端默认绑定角色改为数据库允许的 `auxiliary_tracker`，避免默认抢占资产主定位设备。
- 后端支持接收 `asset_binding.binding_role`。
- 后端会校验绑定角色，只允许 `primary_tracker` / `video_device` / `fuel_sensor` / `temperature_sensor` / `driver_terminal` / `auxiliary_tracker`。
- 如果用户明确选择 `primary_tracker`，后端会先结束该资产已有的有效主定位绑定，再创建新绑定。
- Claim 创建资产设备绑定时写入 `asset_device_binding.created` 审计记录。

## 手工验收建议

1. 进入 `Unknown Devices`。
2. 选择一条 `new` 状态的未知设备，点击 `Claim`。
3. 选择 `Claim as New Device`。
4. 填写设备名称、型号，并选择一个已有资产。
5. 确认绑定角色默认是 `auxiliary_tracker`。
6. 点击保存，确认不再因为目标资产已有主定位设备而失败。
7. Claim 成功后进入设备详情，确认设备已建档。
