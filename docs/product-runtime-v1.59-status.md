# Product Runtime v1.59 状态

## 版本定位

v1.59 完成 JT/T 1078 直播指令与会话占位 MVP。该版本的目标是先打通指令和状态链路，让平台能从资产发起“发起直播”命令，并在命令中心看到直播会话占位状态。

本版本不实现真实播放器、转码、公网流地址签名或完整视频运行时。

## 已完成

- 新增 migration：
  - `000036_v159_live_stream_command`
- `asset_commands.command_type` 扩展：
  - `start_live_video`
- `media_streams` 扩展字段：
  - `asset_id`
  - `command_id`
  - `requested_by`
  - `expires_at`
  - `failure_reason`
- `media_streams.status` 扩展为：
  - `requested`
  - `starting`
  - `active`
  - `stopping`
  - `stopped`
  - `failed`
  - `expired`
- demo 数据补充沪A1002 MDVR 的 JT/T 1078 身份：
  - `860000000002`
- 协议层新增独立命令类型：
  - `protocol.CmdStartLiveVideo`
- Gateway command mapping：
  - `start_live_video` -> JT/T 1078 realtime AV request
- Backend command repository 增强：
  - `AvailableForAsset` 返回视频设备的 `start_live_video`。
  - `start_live_video` 使用 JT/T 1078 身份作为协议目标。
  - 创建命令时同步创建 `media_streams` 占位会话。
  - 命令状态更新时同步直播会话状态。
- Command API response 增加：
  - `live_stream`
- Web 资产详情页：
  - “资产指令”区域新增“发起直播”按钮。
  - P0 使用默认 `CH1 / channel_id=1`。
- Web 命令中心：
  - 支持筛选和展示 `start_live_video`。
  - 详情抽屉显示直播会话占位状态。
- `VERSION` 更新为 `v1.59`。

## 当前状态语义

直播命令状态仍由命令中心统一管理：

```text
queued -> dispatching -> succeeded / failed
```

直播会话占位状态由命令状态驱动：

```text
requested -> starting -> active / failed
cancelled -> stopped
```

其中：

- `active` 表示 Gateway 已成功写入 JT/T 1078 下行请求。
- `active` 不表示 Web 已能播放视频。
- `stream_url` 当前可以为空，表示播放器运行时尚未接入。

## 明确不做

- 不做真实视频播放器。
- 不做 HLS、FLV、WebRTC 或 GB28181 播放链路。
- 不做转码服务。
- 不做历史录像调阅。
- 不做停止直播命令。
- 不做直播并发控制。
- 不做公网访问和签名 URL。
- 不引入独立 media-runtime。

## 手工验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.59`。
2. 登录 `admin / admin123`。
3. 启动 JT/T 1078 simulator。
4. 进入沪A1002 资产详情页。
5. “资产指令”区域选择 MDVR 视频设备。
6. 点击“发起直播”。
7. 命令历史出现 `start_live_video`。
8. 进入“命令中心”，可筛选 `start_live_video`。
9. 打开直播命令详情，能看到 params/result。
10. 命令详情中能看到 live stream session，占位状态为 `active` 或明确失败。
11. `Audit Logs` 中能看到 `command.create / asset_command`。

## 验证结果

- `web npm run build`：通过。
- Docker Go 容器内执行 `gofmt`：通过。
- Docker Go 容器内执行目标包测试：通过。
  - `./internal/service/repository`
  - `./internal/api/handler`
  - `./internal/api/router`
  - `./cmd/backend`
  - `./internal/simulator/config`
  - `./internal/simulator/engine`
  - `./cmd/simulator`
  - `./internal/gateway/codec/jtt1078`
  - `./internal/gateway/command`
- Docker demo rebuild：通过，`backend/frontend/gateway/simulator` 已按 v1.59 重新启动。
- API 烟测：通过。
  - 沪A1002 的可用命令包含 `start_live_video`。
  - 可用命令选择设备 `沪A1002 MDVR 主机`。
  - JT/T 1078 协议身份为 `860000000002`。
  - 创建直播命令返回 `201`。
  - 命令详情最终状态为 `succeeded`。
  - `live_stream.status` 更新为 `active`。
  - 命令详情包含 `attempts=1`、`responses=1`。

## 后续建议

- v1.60：补停止直播命令 `stop_live_video` 或进一步定义播放器运行时接入边界。
- 后续视频模块进入真实播放前，需要先确定媒体运行时、流协议、内网/公网访问、鉴权和资源占用策略。
