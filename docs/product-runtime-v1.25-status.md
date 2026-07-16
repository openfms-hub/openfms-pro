# Product Runtime v1.25 状态

日期：2026-07-16

## 1. 当前状态

Product Runtime v1.25 完成设备组件与媒体通道管理 MVP。

本阶段目标：

- 在设备详情页支持新增 `device_components`。
- 在设备详情页支持新增 `media_channels`。
- 组件用于描述 MDVR、Dashcam、GPS 主机外接或内置的摄像头、IO、传感器、算法等逻辑部件。
- 媒体通道用于描述视频、截图、事件视频关联的通道语义。
- API 使用设备详情内入口，先不做全局组件/通道管理工作台。

本阶段已完成：

- 新增 `POST /devices/{id}/components`。
- 新增 `POST /devices/{id}/media-channels`。
- 后端创建前复用设备可见性校验，遵循当前账号 scope。
- 设备详情页新增组件表单和媒体通道表单。
- 表单沿用标准化要求：必填字段显示 `*`，复杂字段使用 `?` 提示。
- API 合约补充 v1.25 当前实现入口。

## 2. 边界

v1.25 不做：

- 全局 Device Components 工作台。
- 全局 Media Channels 工作台。
- 组件/媒体通道编辑与删除。
- 通道与真实视频直播能力联动。
- 一个资产多设备可信源仲裁。
- 组件能力模板、自动识别和协议自动映射。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Go repository tests | 通过 |
| Go handler tests | 通过 |
| Web API client tests | 通过 |
| Web DeviceDetail tests | 通过 |
| Web build | 通过 |

## 4. 手动验收重点

1. 打开设备详情页，Components 区域显示新增组件按钮。
2. 新增组件时，`component_type`、`channel_no`、`semantic_type` 为必填。
3. 新增组件保存后，页面刷新并能看到新组件。
4. Media Channels 区域显示新增媒体通道按钮。
5. 新增媒体通道时，`channel_no`、`channel_type` 为必填。
6. 媒体通道可以选择关联当前设备组件。
7. 新增媒体通道保存后，页面刷新并能看到新通道。
8. 当前账号 scope 外设备不能创建组件或媒体通道。
