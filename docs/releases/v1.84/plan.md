# Product Runtime v1.84 真实设备接入准备状态计划

**状态:** Planned  
**执行方式:** 主线产品会话  
**范围:** Web 接入诊断 / Demo 验收口径 / 版本状态 / 文档  

## 1. 版本目标

v1.84 的目标是把 v1.83 手册中的“真实设备接入前置检查”映射到产品界面，先让接入诊断中心更直接回答：

- 这是正式设备还是未知设备？
- 是否已有协议身份？
- 是否绑定资产？
- 是否已有 telemetry 入库？
- Gateway 到 Backend 的四阶段链路是否完整？
- 下一步应该去设备档案、未知设备治理、资产详情还是命令中心？

本版本不做 Gateway / Simulator / codec 底层改动。

## 2. 背景

v1.79-v1.82 已打通接入诊断、Simulator Console、Unknown Device 治理和正式设备 smoke。v1.83 已形成真实设备接入手册。

但真实联调时，用户不应只看原始字段判断问题。v1.84 需要在现有接入诊断页面增加“接入准备状态”，把常见判断规则显式化。

## 3. 实现范围

- 在接入诊断列表增加“接入准备”列。
- 在诊断抽屉增加“接入准备检查”区域。
- 状态至少覆盖：
  - `ready`：正式设备、已绑定资产、已有 telemetry，链路可用。
  - `unknown_device`：未知设备，需 Claim。
  - `missing_asset_binding`：正式设备未绑定资产，设备数据不能形成资产位置。
  - `missing_telemetry`：正式设备存在，但尚无 telemetry 入库。
  - `link_incomplete`：协议消息、Gateway publish、Backend write 四阶段不完整。
  - `has_error`：最近接入错误晚于最近 telemetry 写入。
- 更新中英文 i18n。
- 更新 v1.84 状态文档和 Releases 索引。
- 更新 `VERSION` 为 `v1.84`，并重建 Docker frontend 供手工验收。

## 4. 非目标

- 不新增数据库表。
- 不改变 API 契约。
- 不实现新协议。
- 不修改 Gateway / Simulator。
- 不做 Web 视觉大改。

## 5. 验收点

1. Web 左上角显示 `v1.84`。
2. 接入诊断列表出现“接入准备”列。
3. 正式设备且链路完整时显示就绪状态。
4. Unknown Device 显示需认领状态，并能进入 Unknown Devices 治理。
5. 正式设备无资产绑定时，明确提示不能更新资产位置。
6. 诊断抽屉中能看到接入准备检查说明。

## 6. 测试要求

- `npx vitest run src/test/pages/IngestionDiagnostics.test.tsx`
- `npx vitest run src/test/version.test.ts src/test/i18n/i18n.test.ts`
- `npm run build`
- Docker rebuild frontend。

