# OpenFMS Simulator 配置说明

本目录保存 Simulator 的版本化场景配置和固定路线。Simulator 只通过 gateway 协议端口发送设备报文，不直接访问数据库、Redis 或业务 API。

## 运行模式

- `ci-once`：每个启用设备执行一次固定路线，成功后退出；连接、ACK、配置或场景错误返回非零退出码。
- `demo-loop`：按固定身份和固定路线重复演示；可通过 `runtime.max_cycles` 限制轮数，`0` 表示运行到收到停止信号。

两种模式都不随机生成设备、位置或告警。`runtime.time_scale` 只缩放路线点间隔和循环间隔，不改变路线内容。

## 默认身份

核心 demo 使用 JT/T 808 phone `13800001002`。当前 codec 将 11 位号码编码为 12 位 BCD header，gateway frame 的 raw device id 为 `013800001002`；normalize 后的 `ObservedDeviceID` 去除 BCD 填充前导零，提供给 backend ingest 解析为 `13800001002`，最终关联沪A1002 的主定位设备。simulator 不通过数据库或业务 API 绕过 identity resolution。

Gateway smoke 使用 `jtt808-demo.yaml`，只启动 JT/T 808 已知和未知身份。JT/T 1078 的 `860000000002` 仅由独立 `jtt1078-demo.yaml` 或完整 demo 使用；不要让两个 simulator 进程同时以该身份连接同一 Gateway，否则 Gateway 会按单身份会话语义关闭旧连接，旧进程会观察到 EOF。

该关系由配置中的基线字段显式校验：

```yaml
identity:
  terminal_id: "13800001002"
  seed_identity_type: phone
  seed_normalized_value: "13800001002"
```

Teltonika 的 `DEMO-BJ-001` 仅是 seed demo identity，不是真实 numeric IMEI。它保留在独立 `teltonika` profile；真实模式要求 15 位数字 IMEI。

## JT/T 808 场景字段

Task 2 支持 JT/T 808 注册、鉴权、心跳、位置、ACK、固定断线重连、终端告警 bit 和告警解除。路线点可配置：

```yaml
points:
  - lat: 31.2138
    lng: 121.4430
    speed: 58
    heading: 108
    altitude: 9
    ignition: true
    odometer: 12033.1
    fuel_level: 70
    temperature: 25
    satellites: 12
    alarms: [overspeed]
```

`alarms` 目前支持 `sos`、`overspeed`、`vibration`、`power_off`，空数组或不设置表示终端 alarm bit 清零。设备级 `reconnect_after_points` 使用 1-based 路线点序号，在指定点 ACK 成功后断开、等待 `offline_duration`，再重新注册鉴权并继续后续路线。

默认 demo 还包含固定未知 JT/T 808 身份 `13999990001`。它用于 unknown device governance 验收；`demo-loop` 重复运行只增加同一身份的观测，不生成随机未知设备。

## JT/T 1078 / MDVR 控制信令与 RTP transport

`jtt1078-demo.yaml` 是独立的 MDVR smoke。核心 `openfms-demo.yaml` 也包含一个沪A1002 的 JT/T 1078 MDVR 设备，用于支撑 Web 手工验收中的直播命令占位链路。它使用 wire-valid numeric terminal id `860000000002` 建立 JT/T 1078 session，发送 CH1/CH2 的 `0x9102` 实时音视频响应和 `0x9202` 控制响应，并在 CH1 accepted 后发送少量确定性 RTP-over-TCP transport fixture。

该场景只验证 gateway wire decode、normalize 和 ACK：

- `CH1`：request/control accepted，媒体占位状态为 `pending`，发送 3 个短 RTP transport 包。
- `CH2`：request unavailable，control failed，媒体占位状态为 `unavailable`。
- 不写 `media_objects`，不声明视频已存储、可播放或已形成业务事件。

运行：

```text
docker compose -f deploy/docker-compose.yml up -d gateway
./scripts/smoke-jtt1078.sh
```

## 配置校验

最终镜像包含本目录，可在不连接 gateway 的情况下校验：

```text
docker run --rm deploy-simulator:latest \
  -config=/app/deploy/simulator/openfms-demo.yaml \
  -validate-config
```

YAML 使用严格 schema，未知字段、非法 duration、非法坐标、重复 identity、route 与 route_file 同时设置等情况都会失败。

## Docker profiles

```text
docker compose -f deploy/docker-compose.yml --profile demo up simulator
docker compose -f deploy/docker-compose.yml --profile teltonika up simulator-teltonika
```

Gateway smoke 使用同一配置的有限模式：

```text
docker compose -f deploy/docker-compose.yml --profile demo up -d gateway backend
./scripts/smoke-gateway.sh
./scripts/smoke-jtt1078.sh
./scripts/smoke-simulator-v1.sh
```

JT/T 1078/MDVR 当前覆盖控制信令 smoke、短 RTP transport fixture 和媒体占位边界；媒体事件映射、转封装、存储和播放能力仍需后续契约确认。

Compose 也提供有限运行 profile：

```text
docker compose -f deploy/docker-compose.yml --profile simulator-smoke run --rm simulator-smoke-jtt808
docker compose -f deploy/docker-compose.yml --profile simulator-smoke run --rm simulator-smoke-jtt1078
```

其中 `simulator-smoke-jtt808` 和 `simulator-smoke-jtt1078` 使用 `ci-once`，正常完成后退出；人工演示仍使用 `simulator` 的 `demo-loop`。
