# Product Runtime v1.72 系统配置中心第一阶段状态

**状态:** Implemented  
**范围:** Web / API Contract / Release Docs / Docker Demo

## 实现摘要

v1.72 建立了系统配置中心第一阶段，新增 `/system-settings` 作为统一配置入口。

已完成：

- 左侧导航新增“系统配置”入口。
- System Settings 页面展示配置概览。
- Device Catalog 分区复用设备厂商、型号、协议、能力模板 API，支持按厂商、协议、设备类型筛选。
- 设备型号详情抽屉展示型号编码、厂商、类型、协议与能力 JSON。
- Map Providers 分区收敛现有地图供应商状态，并跳转到 `/map-settings`。
- Asset Marker Rules 以静态规则方式展示 P0 契约。
- Dictionary Overview 展示关键 canonical 状态字典分组。
- 写配置能力按 `dictionary:write + tenant scope` 展示，只读用户不放权。

## 未实现

- 不做设备型号完整编辑器。
- 不做资产 marker rule 持久化。
- 不做字典项 CRUD。
- 不做配置审批、发布、版本化。
- 不调整现有 `/map-settings` 独立页面。

## 验证记录

- `npm run test:unit -- SystemSettings`
- `npm run build`
- Docker demo rebuild
- `GET /ready`

## 人工验收点

1. 左上角版本显示 `v1.72`。
2. 左侧导航出现“系统配置”。
3. `/system-settings` 能打开。
4. Device Catalog 能看到厂商、型号、支持协议和能力摘要。
5. 型号详情抽屉能打开并显示能力 JSON。
6. Map Providers 能看到默认地图和凭据状态，并可跳转地图设置。
7. Marker Rules 显示车辆在线、离线、告警、数据陈旧状态规则。
8. Dictionary Overview 显示关键 canonical 字典分组。
9. 非 tenant scope 账号只能看到只读提示。
