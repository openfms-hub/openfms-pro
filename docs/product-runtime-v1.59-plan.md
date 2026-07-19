# Product Runtime v1.59 JT/T 1078 直播指令与会话占位 MVP 计划

## 1. 版本目标

v1.59 的目标是先打通“发起直播”的指令链路和会话状态可见性。

本版本不做真实播放器、不做转码、不做公网流媒体服务，只完成：

- 平台标准命令 `start_live_video`。
- 资产详情页可发起直播命令。
- 命令中心可查看直播命令状态。
- 创建 `media_streams` 直播会话占位。
- Gateway / Simulator 场景下可验证 JT/T 1078 指令链路。

## 2. 范围

### 2.1 命令

- 新增平台命令：
  - `start_live_video`
- P0 参数：
  - `channel_id`：协议通道号，默认 `1`。
  - `channel_no`：平台媒体通道号，默认 `CH1`。
  - `av_type`：音视频类型，默认 `2`。
  - `stream_type`：码流类型，默认 `0`。
  - `start_time` / `end_time`：协议编码需要，P0 由后端生成短窗口占位。

### 2.2 会话占位

- 复用 `media_streams` 表。
- 新增必要关联字段：
  - `asset_id`
  - `command_id`
  - `requested_by`
  - `expires_at`
  - `failure_reason`
- 命令创建时创建 `media_streams` 记录，初始状态为 `requested`。
- 命令进入 dispatch 后，session 可转为 `starting`。
- Gateway 写入成功后，session 转为 `active`。
- Gateway 失败后，session 转为 `failed`。

### 2.3 Web

- 资产详情页“资产指令”区域增加“发起直播”入口。
- P0 使用默认 `CH1`，不做复杂通道选择器。
- 命令中心详情抽屉显示直播会话占位：
  - session id
  - channel no
  - status
  - stream url 或 placeholder
  - started / ended / expires
  - failure reason

## 3. 不做事项

- 不做真实视频播放器。
- 不做 HLS/WebRTC/FLV 播放链路。
- 不做视频转码。
- 不做历史录像调阅。
- 不做 stop live video。
- 不做并发观看控制。
- 不做公网流地址签名。
- 不新增复杂 media runtime。

## 4. 验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.59`。
2. 进入沪A1002 资产详情页。
3. “资产指令”区域显示“发起直播”。
4. 点击后命令历史出现 `start_live_video`。
5. 命令中心能筛选和查看 `start_live_video`。
6. 命令详情中能看到 `params/result`。
7. 命令详情中能看到 live stream session 占位。
8. Gateway 日志可看到直播命令 dispatch。
9. 如果 JT/T 1078 simulator 在线，命令最终可变为 `succeeded`，session 可变为 `active`。
10. 审计日志中可看到 `command.create / asset_command`。

## 5. 实施顺序

1. 增加 migration：命令类型、media_streams 字段和状态约束。
2. 增加协议命令类型 `CmdStartLiveVideo`。
3. 增强 JT/T 1078 codec 和 Gateway command mapping。
4. 增强 command repository：available、参数规范化、stream 创建、stream 状态更新。
5. 增强 command API response：返回 live stream 占位。
6. 增强 Web 资产详情和命令中心。
7. 更新文档、`VERSION` 和 status。
8. Docker rebuild 与 smoke。
