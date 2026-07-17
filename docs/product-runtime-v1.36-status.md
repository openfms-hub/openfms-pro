# OpenFMS Product Runtime v1.36 状态记录

## 版本目标

v1.36 完善 Unknown Device 到正式 Device 的治理闭环，让“未知设备认领”为新设备时能按标准设备档案流程补全关键信息，并可选择绑定到已有资产。

## 本版本范围

- Unknown Device Claim 新设备弹窗展示原始身份信息：
  - `Raw Value`
  - `Normalized Value`
  - `Identity Type`
  - 观测次数
- `Raw Value` 使用统一设备身份说明。
- `Serial No` 使用统一设备序列号说明。
- 设备型号、类型、协议继续使用标准设备建档选项。
- 可选资产绑定从手输 `asset_id` 改为资产下拉选择。
- Claim 成功后继续提供设备详情跳转。

## 本版本不做

- 不实现完整设备型号后台管理。
- 不实现复杂 Unknown Device 批量认领。
- 不改变 Unknown Device 数据表结构。
- 不把资产绑定设为必填；真实场景中设备可先建档，后续再绑定资产。

## 自动化验证

| 验证项 | 目标 |
| --- | --- |
| `UnknownDevices.test.tsx` | Claim 新设备时展示身份说明、设备表单和资产下拉 |
| `version.test.ts` | Web 使用构建注入版本 |
| `npm run build` | 前端生产构建通过 |

## 手工验收建议

1. 打开 Web，确认左上角版本为 `v1.36`。
2. 进入 `Unknown Devices / 未知设备` 页面。
3. 点击某条未知设备的 `Claim / 认领`。
4. 确认弹窗中能看到 Raw Value、Normalized Value、Identity Type 和观测次数。
5. 选择 `Claim as New Device / 作为新设备认领`。
6. 确认型号、类型、协议、序列号说明正常。
7. 在 `可选绑定资产` 下拉中选择资产并保存。
8. Claim 成功后，确认可跳转到新设备详情。
