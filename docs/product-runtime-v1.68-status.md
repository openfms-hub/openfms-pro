# Product Runtime v1.68 视频通道与 1078 联调增强 MVP 状态

## 状态

已实现，等待人工验收。

## 实现范围

- 资产详情 API 为绑定设备补充 `media_channels`。
- 资产详情页的资产指令区域支持选择直播通道。
- 无已登记媒体通道时，直播命令保留 `CH1` 协议兜底。
- `start_live_video / stop_live_video` 使用所选通道生成 `channel_no` 与 `channel_id`。
- 直播会话 metadata 增加：
  - `channel_name`
  - `channel_type`
  - `channel_bound`
  - `interop_level`
- 命令中心详情抽屉展示上述直播会话联调信息。

## 非目标

- 未实现真实播放器。
- 未实现流媒体 relay / 转码 / 存储。
- 未新增 1078 命令类型。
- 未引入复杂通道权限。

## 验证

- Go targeted tests：
  - `go test ./internal/api/handler ./internal/service/repository ./internal/gateway/codec/jtt1078 -run "Asset|Command|Media|1078|Live"`
- Go full internal tests：
  - `go test ./internal/...`
- Web unit tests：
  - `npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/Commands.test.tsx`
- Web build：
  - `npm run build`
- Docker demo：
  - `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
  - `curl -fsS http://localhost:8080/ready`

## 人工验收点

1. Web 左上角版本显示为 `v1.68`。
2. 进入沪 A1002 资产详情页。
3. 在“资产指令”区域选择支持直播的执行设备。
4. 可以选择直播通道，例如 `CH1` / `CH2`。
5. 点击“发起直播”后，最近命令历史显示所选通道。
6. 进入命令中心，打开该直播命令详情。
7. 直播会话区域显示通道名称、通道类型、是否已匹配通道和联调层级。

