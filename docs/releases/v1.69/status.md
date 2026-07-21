# Product Runtime v1.69 告警与真实设备数据闭环 MVP 状态

**状态:** Ready for Manual Verification  
**版本:** v1.69  
**计划文档:** [plan.md](plan.md)  

## 实现摘要

v1.69 已完成设备协议报警到平台业务告警的轻量闭环：

- JT/T 808 codec 新增 `fatigue_driving`、`positioning_fault` 报警解析。
- Simulator 支持并校验新增报警类型，demo 路线可重复触发多类报警。
- Alert Engine 将终端报警转换为 `events` / `alerts`，并保留来源上下文 metadata。
- Alert Repository 使用已有 `alerts.metadata` 保存协议、上报身份、速度、位置和 raw alarm 信息。
- API 告警响应暴露 `metadata`，供 Web 告警详情查看。
- Web 告警详情新增“来源上下文”展示。
- Web 地图 marker popup 显示未关闭告警数量，并继续保持“地图只展示资产 marker”的原则。
- 设备详情 diagnostics 增加跳转到该设备告警列表的入口。
- `VERSION` 更新为 `v1.69`，Docker 前端构建应显示当前版本。

## 已覆盖报警类型

| 平台类型 | 来源 |
| --- | --- |
| `sos` | JT/T 808 alarm bit `0x01` |
| `overspeed` | JT/T 808 alarm bit `0x02` |
| `fatigue_driving` | JT/T 808 alarm bit `0x04` |
| `positioning_fault` | JT/T 808 alarm bit `0x08` |
| `vibration` | OpenFMS demo 扩展 bit `0x20000000` |
| `power_off` | OpenFMS demo 扩展 bit `0x40000000` |

## 验证结果

已执行：

- `docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/gofmt -w ... && /usr/local/go/bin/go test ./internal/...'`
- `cd web && npm run test:unit -- MapPage Alerts DeviceDetail`
- `cd web && npm run build`
- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `curl -fsS http://localhost:8080/ready`
- `docker exec deploy-timescale-1 psql ... SELECT ... FROM alerts ORDER BY last_seen_at DESC LIMIT 10`

结果：

- Go `./internal/...` 测试通过。
- Web `MapPage`、`Alerts`、`DeviceDetail` 相关测试通过。
- Web 生产构建通过。
- Docker demo 已重建并启动，backend ready check 通过。
- Simulator 日志确认发出 `vibration`、`fatigue_driving`、`overspeed`、`sos`、`power_off`、`positioning_fault`。
- 数据库最近告警确认上述类型已落库，且最新协议告警带有 `source=telemetry`、`protocol=jtt808`、`observed_device_id`、`speed`、`position` metadata。
- Frontend 容器构建产物确认包含 `v1.69`。

备注：

- Web 测试仍有既有 React Router future flag / act warning，不影响本次测试通过。
- Vite 仍提示 bundle chunk 较大，这是既有构建提示，不属于 v1.69 功能回归。
- 当前 Codex 沙箱下 `127.0.0.1:8080` 和 `localhost:80` 曾出现访问限制；`localhost:8080/ready`、Docker 容器状态和容器内构建产物检查均正常。

## 人工验收建议

1. Docker demo 重建后，确认左上角版本显示 `v1.69`。
2. 启动 simulator demo，观察 simulator log 中出现多类 `alarms=[...]`。
3. 打开地图页，确认沪A1002 等有 active 告警资产 marker 为红色。
4. 点击地图 marker，确认 popup 显示资产、设备、状态、未关闭告警数量和告警入口。
5. 打开告警中心，确认能看到由 simulator 协议报警产生的告警。
6. 打开告警详情，确认“来源上下文”包含 source、protocol、observed device id、speed、position。
7. 打开设备详情，确认 diagnostics 区域可以跳转查看该设备告警。
8. 对告警执行确认、备注、关闭，确认处置流程仍正常。

## 非目标确认

本版本未实现：

- 完整通知运行时。
- 真实视频播放或录像回放。
- 复杂规则 DSL。
- 多设备融合优先级策略。
- 告警工单化流程。

这些能力应在真实设备数据稳定接入后继续规划。
