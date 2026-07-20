# Product Runtime v1.60 停止直播命令与会话生命周期 MVP 计划

## 目标

v1.60 在 v1.59 `start_live_video` 的基础上补齐直播控制闭环：平台可以从资产发起直播，也可以对当前 active 直播会话发起停止命令，并在命令中心看到同一会话从 `active` 到 `stopped` 的状态变化。

本版本仍不做真实播放器、转码、HLS/FLV/WebRTC、录像检索或公网流地址。

## 范围

### Backend

- 新增平台标准命令：
  - `stop_live_video`
- 扩展 `asset_commands.command_type` 约束。
- `AvailableForAsset` 在存在 active 直播会话时返回 `stop_live_video`。
- 创建 `stop_live_video` 时：
  - 选择具备 JT/T 1078 身份的视频设备。
  - 查找当前 asset/device 下 active 的 `media_streams`。
  - 将该会话标记为 `stopping`。
  - 通过 `stop_command_id` 关联停止命令。
- 命令执行成功后：
  - `stop_live_video` 命令状态进入 `succeeded`。
  - 对应 `media_streams.status` 进入 `stopped`。
  - 写入 `ended_at`。

### Gateway / Protocol

- 新增协议命令类型：
  - `CmdStopLiveVideo`
- Gateway dispatcher 映射：
  - `stop_live_video` -> JT/T 1078 realtime AV control
- JT/T 1078 codec：
  - 使用 `0x9201` 实时音视频传输控制。
  - 默认 P0 参数：
    - `channel_id = 1`
    - `control_type = 0`
    - `stream_type = 0`

### Simulator

- 默认 demo 的沪A1002 MDVR 继续保持 JT/T 1078 session。
- keepalive 期间读取 `0x9201` 下行控制命令。
- 收到停止直播控制命令后打印日志，并返回 `0x9202` 控制响应。

### Web

- 资产详情页：
  - 保留“发起直播”。
  - 当当前执行设备存在 active 直播会话时显示可用“停止直播”。
- 命令中心：
  - command type filter 增加 `stop_live_video`。
  - 详情抽屉显示停止命令 params/result。
  - 停止命令关联同一 live stream session。

## 不做

- 不做真实视频播放。
- 不做直播窗口、播放器控制条、多路视频宫格。
- 不做公网播放地址、鉴权签名、流媒体服务。
- 不做录像保存、录像检索、历史回放。
- 不做复杂并发控制。
- 不做设备侧直播状态持续探测。

## 验收点

1. Web 左上角显示 `v1.60`。
2. 登录 `admin / admin123`。
3. 进入沪A1002 资产详情。
4. 点击“发起直播”，直播命令最终进入 `succeeded`。
5. 命令详情的 live stream session 进入 `active`。
6. 回到沪A1002 资产详情，点击“停止直播”。
7. 命令中心可筛选 `stop_live_video`。
8. 停止命令详情显示：
   - `protocol = jtt1078`
   - `protocol_device_id = 860000000002`
   - params 包含 `channel_id / control_type / stream_type / source_stream_id`
9. 停止命令最终进入 `succeeded`。
10. live stream session 进入 `stopped`，并有 `ended_at`。
11. Audit Logs 中可看到 `command.create / asset_command`。
12. Simulator 日志可看到收到 `stop_live_video` 下行控制命令。

