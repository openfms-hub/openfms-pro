# OpenFMS Simulator 配置说明

本目录保存 Simulator 的版本化场景配置和固定路线。Simulator 只通过 gateway 协议端口发送设备报文，不直接访问数据库、Redis 或业务 API。

## 运行模式

- `ci-once`：每个启用设备执行一次固定路线，成功后退出；连接、ACK、配置或场景错误返回非零退出码。
- `demo-loop`：按固定身份和固定路线重复演示；可通过 `runtime.max_cycles` 限制轮数，`0` 表示运行到收到停止信号。

两种模式都不随机生成设备、位置或告警。`runtime.time_scale` 只缩放路线点间隔和循环间隔，不改变路线内容。

## 默认身份

核心 demo 使用 JT/T 808 phone `13800001002`。当前 codec 将 11 位号码编码为 12 位 BCD header，gateway 观察值为 `013800001002`；backend 按 `phone` identity 去除前导零后命中 seed 的 `13800001002`，最终关联沪A1002 的主定位设备。

该关系由配置中的基线字段显式校验：

```yaml
identity:
  terminal_id: "13800001002"
  seed_identity_type: phone
  seed_normalized_value: "13800001002"
```

Teltonika 的 `DEMO-BJ-001` 仅是 seed demo identity，不是真实 numeric IMEI。它保留在独立 `teltonika` profile；真实模式要求 15 位数字 IMEI。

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

Task 1 只提供确定性场景引擎基础。JT/T 808 告警与完整状态、JT/T 1078/MDVR 控制信令和媒体事件不在本阶段实现范围内。
