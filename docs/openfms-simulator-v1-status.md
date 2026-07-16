# OpenFMS Simulator v1 状态与验收记录

日期：2026-07-16

当前状态：Simulator v1 主链已通过主线审核，已合并回本地 `main`。

## 1. 范围

Simulator v1 只通过 gateway wire protocol 接入 OpenFMS，不直接写数据库、Redis 或业务 API。

已完成：

- 确定性场景引擎、严格 YAML schema、`ci-once` 与 `demo-loop`。
- JT/T 808 注册、鉴权、心跳、位置、速度、状态、terminal alarm bit、ACK、断线重连。
- 固定未知 JT/T 808 身份治理 smoke。
- JT/T 1078 / MDVR 控制信令 smoke：`0x9102`、`0x9202`、ACK、CH1/CH2 占位状态。
- JT/T 1078 CH1 短 RTP-over-TCP transport fixture：gateway 可观察 packet boundary。
- Docker demo 与 smoke 脚本收口。

未完成且不在 v1 范围内：

- JT/T 1078 音视频解码、转封装、媒体存储和 Web 播放。
- 动态写入 `media_objects`、业务 media event 或 alert evidence。
- Teltonika FMB 真实终端模式；Teltonika 保留为后续 Task 5。

## 2. 默认场景

| 场景 | 配置 | 模式 | 目的 |
|---|---|---|---|
| JT/T 808 demo | `deploy/simulator/openfms-demo.yaml` | `demo-loop` / `ci-once` | 沪A1002 轨迹、速度、告警、断线重连、未知设备 |
| JT/T 1078 smoke | `deploy/simulator/jtt1078-demo.yaml` | `ci-once` | MDVR CH1/CH2 控制信令与媒体占位边界 |
| Teltonika extension | `deploy/simulator/teltonika-demo.yaml` | `demo-loop` | 后续扩展保留，不作为 v1 主验收链 |

## 3. 分层验收结果

### gateway / codec 层

- JT/T 808 alarm bit 可进入 wire payload，并由 gateway codec decode/normalize 为 terminal alarm。
- JT/T 808 ACK、heartbeat、location、disconnect/reconnect 路径通过 Docker gateway smoke。
- JT/T 1078 `0x9102` / `0x9202` 响应可由 gateway decode/normalize，并收到通用 ACK。
- JT/T 1078 CH1 RTP transport packet 可由 gateway decode/normalize，并输出 `boundary=rtp_transport_only_no_media_object`。
- JT/T 1078 CH2 unavailable 媒体占位日志明确输出 `boundary=no_rtp_no_media_object`。

### backend / product 层

- JT/T 808 已知身份 telemetry 写入 `telemetry_observations`，smoke 按运行前后增量验收。
- 固定未知 JT/T 808 身份写入 existing unknown governance 对象，smoke 按 `seen_count` 增量验收。
- terminal alarm 是否进一步形成业务 event/alert 仍依赖现有 alert engine；Simulator 不绕过 pipeline 写业务数据。

### media 层

- CH1：control accepted，placeholder 为 `pending`。
- CH2：request unavailable，control failed，placeholder 为 `unavailable`。
- 当前只接收短 RTP transport fixture，不创建 `media_objects`，不声明动态视频已存储或可播放。

## 4. 验证命令

Go 相关验证均通过 Docker 执行：

```text
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/go test ./... -count=1'
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/go run ./cmd/simulator -config=deploy/simulator/openfms-demo.yaml -validate-config && /usr/local/go/bin/go run ./cmd/simulator -config=deploy/simulator/teltonika-demo.yaml -validate-config && /usr/local/go/bin/go run ./cmd/simulator -config=deploy/simulator/jtt1078-demo.yaml -validate-config'
docker compose -f deploy/docker-compose.yml build gateway simulator
./scripts/smoke-gateway.sh
./scripts/smoke-jtt1078.sh
./scripts/smoke-simulator-v1.sh
```

本次主线合并验收已执行：

- `git merge --no-ff 12a03af47c5b6a574ee59b91fb22a6aae735a4b9 -m "merge: simulator v1"`：成功。
- `git diff --check HEAD~1..HEAD`：通过。
- Docker Go 全量测试与三份 simulator 配置校验：通过。
- `docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway`：通过。
- `docker compose -f deploy/docker-compose.yml build simulator`：通过。
- `./scripts/smoke-simulator-v1.sh`：通过。

live smoke 结果：

- 已知 JT/T 808 设备 telemetry 从 `56` 增至 `66`。
- 固定未知 JT/T 808 设备 `seen_count` 从 `18` 增至 `21`。
- JT/T 1078 CH1 输出 `rtp_packets=3` 与 `boundary=rtp_transport_only_no_media_object`。
- JT/T 1078 CH2 输出 `boundary=no_rtp_no_media_object`。

## 5. Docker 运行方式

人工演示：

```text
docker compose -f deploy/docker-compose.yml --profile demo up simulator
```

CI / gateway smoke：

```text
docker compose -f deploy/docker-compose.yml --profile simulator-smoke run --rm simulator-smoke-jtt808
docker compose -f deploy/docker-compose.yml --profile simulator-smoke run --rm simulator-smoke-jtt1078
./scripts/smoke-simulator-v1.sh
```

`demo-loop` 可重复路线循环，但固定身份、固定场景，不制造随机未知设备或随机噪声。`ci-once` 有限执行并用退出码表示协议或配置错误。

## 6. 审核关注点

- `860000000002` 是 Task 3 的 wire-valid numeric terminal id，仅用于控制信令 smoke；它不替代 seed 中 `MDVR-SH-002` 的业务 identity，也未新增 migration。
- 如果后续需要把 MDVR control response 映射为 media event、alert evidence 或 `media_objects`，应先确认 gateway-to-media 契约，再进入独立任务。
- Teltonika FMB 仍为 Task 5，不阻塞 JT/T 808 与 JT/T 1078/MDVR v1 主链验收。
