# Product Runtime v1.60 状态

## 版本定位

v1.60 完成停止直播命令与直播会话生命周期 MVP。该版本把 v1.59 的“发起直播”扩展为“发起 + 停止”的最小控制闭环。

## 已完成

- 新增 migration：
  - `000037_v160_stop_live_stream_command`
- `asset_commands.command_type` 扩展：
  - `stop_live_video`
- `media_streams` 增加：
  - `stop_command_id`
- 协议层新增：
  - `protocol.CmdStopLiveVideo`
- Gateway command mapping：
  - `stop_live_video` -> JT/T 1078 realtime AV control
- JT/T 1078 codec：
  - `stop_live_video` 编码为 `0x9201`
- Backend command repository：
  - active 直播会话存在时返回 `stop_live_video`。
  - 创建停止命令时将会话标记为 `stopping`。
  - 停止命令成功后将会话标记为 `stopped`。
  - start/stop 命令都可关联同一 live stream session。
- Simulator：
  - demo MDVR keepalive 期间读取 `0x9201`。
  - 收到停止直播命令后打印日志并返回 `0x9202`。
- Web：
  - 资产详情页增加“停止直播”入口。
  - 命令中心支持 `stop_live_video` 筛选和展示。
- `VERSION` 更新为 `v1.60`。

## 当前状态语义

发起直播：

```text
start_live_video succeeded -> media_streams active
```

停止直播：

```text
stop_live_video dispatching -> media_streams stopping
stop_live_video succeeded -> media_streams stopped
stop_live_video failed / timeout -> media_streams failed
```

其中 `succeeded` 仍表示 Gateway 已成功写入下行报文，不表示真实播放器或终端完整业务确认已经完成。

## 明确不做

- 不做真实播放器。
- 不做 HLS、FLV、WebRTC 或 GB28181。
- 不做转码服务。
- 不做历史录像调阅。
- 不做直播并发治理。
- 不做公网访问和签名 URL。
- 不引入独立 media-runtime。

## 手工验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.60`。
2. 登录 `admin / admin123`。
3. 进入沪A1002 资产详情。
4. 点击“发起直播”。
5. 命令中心确认 `start_live_video` 最终 `succeeded`，live stream session 为 `active`。
6. 回到沪A1002 资产详情，点击“停止直播”。
7. 命令中心可筛选 `stop_live_video`。
8. 打开停止命令详情，确认协议身份为 `860000000002`。
9. 停止命令最终为 `succeeded`。
10. live stream session 为 `stopped`，并有 `ended_at`。
11. Audit Logs 中可看到 `command.create / asset_command`。
12. Simulator 日志可看到 `jtt1078 downlink received command=stop_live_video`。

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
- Docker demo rebuild：通过，`backend/frontend/gateway/simulator` 已按 v1.60 重新启动。
- API 烟测：通过。
  - 沪A1002 可用命令包含 `start_live_video` 和 `stop_live_video`。
  - MDVR 视频设备不再暴露 808 定位类命令。
  - `start_live_video` 最终 `succeeded`，live stream session 进入 `active`。
  - `stop_live_video` 最终 `succeeded`，live stream session 进入 `stopped`。
  - start/stop 协议身份均为 `860000000002`。
  - stop params 包含 `channel_id / channel_no / control_type / stream_type / source_stream_id`。
  - stop 命令详情包含 `attempts=1`、`responses=1`。
- Simulator 日志确认：通过。
  - 可看到 `jtt1078 downlink received command=stop_live_video`。
