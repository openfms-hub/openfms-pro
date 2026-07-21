# Product Runtime v1.71 接入诊断到设备治理闭环状态

**状态:** Implemented  
**日期:** 2026-07-21  
**范围:** Web / API Contract / Docker Demo 验证

## 已完成

- 接入诊断详情抽屉新增“下一步动作”区域。
- `unknown` 状态可跳转 Unknown Device 治理，并携带 `claim_id`、`return_to`、`return_keyword`。
- `no_telemetry`、`stale`、`command_failed`、`alerting` 等状态提供对应业务页面跳转。
- Unknown Devices 支持从诊断中心带上下文进入 Claim。
- Unknown Claim 成功后显示“返回接入诊断复查”入口，并按协议身份带回 keyword。
- Unknown Claim 弹窗明确显示观测协议身份只读说明。
- Unknown Devices 写操作按钮按 `unknown_device:write` 权限显示。
- 设备详情新增“接入治理摘要”，展示身份数量、主身份、绑定资产、遥测状态、媒体通道和在线状态。
- 设备详情可一键跳回接入诊断中心复查。
- 更新 `VERSION` 为 `v1.71`。
- 更新 `docs/api-contract-v1.md` 中 v1.71 使用约定。

## 验证

- Web：`npm run test:unit -- IngestionDiagnostics UnknownDevices DeviceDetail` 通过。
- Web：`npm run build` 通过。
- Go：`go test ./internal/...` 通过。
- Docker demo 已重新 build 并启动。

## 人工验收建议

1. 左上角版本显示 `v1.71`。
2. 接入诊断详情抽屉中出现“下一步动作”区域。
3. Unknown Device 行可跳转 Unknown Devices，并自动打开 Claim 弹窗。
4. Claim 弹窗显示协议身份只读说明。
5. Claim 成功后可点击“返回接入诊断复查”。
6. 返回诊断中心后 keyword 聚焦到刚治理的协议身份。
7. 设备详情页出现“接入治理摘要”。
8. 设备详情页可跳回接入诊断中心复查。
9. 无 `unknown_device:write` 权限时不显示 Claim / Ignore / Block 写操作入口。
10. Devices、Unknown Devices、Commands、Alerts、Map 既有功能不受影响。

## 非目标确认

- 不在接入诊断中心内嵌完整编辑表单。
- 不做自动 Claim。
- 不做自动资产绑定。
- 不新增核心数据表。
- 不新增协议解析或下行命令能力。
