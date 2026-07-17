# OpenFMS Product Runtime v1.36.4 状态记录

## 修复目标

修复 Unknown Device Claim 弹窗顶部 `Raw Value` 帮助提示遮挡内容的问题。

## 原因

Claim 顶部的 `Raw Value` 属于只读上下文信息，不是用户需要填写或选择的字段。该位置靠近弹窗标题，提示浮层打开后容易遮挡标题区和上方内容。

## 本次修复

- 移除 Claim 顶部 `Raw Value` 的字段帮助入口。
- 保留设备型号、类型、序列号、协议、可选资产等可编辑字段的帮助提示。
- 保持 `FieldHint` 的点击关闭、外部点击关闭和 `Esc` 关闭能力。

## 手工验收建议

1. 进入 `Unknown Devices`。
2. 打开任意未知设备的 `Claim` 弹窗。
3. 确认顶部 `Raw Value` 旁边不再显示 `?`。
4. 确认型号、类型、序列号等字段旁边的 `?` 仍可正常打开和关闭。
