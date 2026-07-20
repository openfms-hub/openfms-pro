# Product Runtime v1.61 实现状态

## 版本

- 当前版本：`v1.61`
- 主线目标：真实设备联调可观测性 MVP

## 已实现

- 设备详情 API 增加 `diagnostics` 摘要字段。
- 设备详情 Web 增加“联调诊断”区域。
- 命令中心详情明确展示“平台设备ID”和“协议身份”。
- Gateway 连接、解析、媒体包、命令下发日志补充结构化 `event` 字段。
- 版本号更新为 `v1.61`。

## 验收建议

1. 登录 `admin / admin123`。
2. 确认 Web 左上角版本号为 `v1.61`。
3. 打开设备详情，确认可以看到“联调诊断”区域。
4. 对沪A1002 下发“立即定位”或“发起直播”后，打开命令中心详情：
   - 平台设备ID存在。
   - 协议身份存在。
   - 协议、协议命令、状态、失败原因展示清晰。
5. 查看 Docker gateway 日志，确认关键日志包含 `event`、`protocol`、`protocol_device_id`、`command_id` 等字段。

## 自动验证

已通过：

- Docker Go 镜像执行 `gofmt`。
- Docker Go 镜像执行针对性测试：
  - `./internal/service/repository`
  - `./internal/api/handler`
  - `./internal/gateway/server`
  - `./internal/gateway/command`
  - `./internal/simulator/...`
  - `./cmd/simulator`
- `web` 执行 `npm run build`。
- Docker demo 执行 `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`。
- Backend ready smoke 通过。
- 设备详情 API smoke 通过，已确认 `diagnostics` 返回。
- Gateway / Simulator Docker logs smoke 通过，已确认关键日志包含 `event`、`protocol`、`protocol_device_id`。
- Frontend smoke 通过，已确认前端产物包含 `v1.61`。

## 后续关系

- v1.62 可在此基础上继续建设设备厂商、型号、能力模板。
- v1.68 / v1.69 可复用本版本的诊断字段，排查 1078 视频与真实告警联调问题。
