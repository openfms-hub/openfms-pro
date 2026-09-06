# Product Runtime v1.86 状态

**状态:** 已通过主线验收，已合并本地 main

**主题:** JT/T 808 协议兼容测试基线与真实设备接入前加固

**分支:** `codex/v1.86-jtt808-hardening`

**主线验收结论:** 通过，可合并 main

**主线合并提交:** `95c87511af6c85c424911487c2f1df4534b8c3f3`

## 1. 完成内容

- 新增 JT/T 808 兼容性矩阵，统一 `supported`、`partial`、`planned`、`unsupported` 口径。
- 新增 6 个 OpenFMS 自有脱敏静态 golden fixtures，覆盖注册、鉴权、心跳、定位 + 报警、终端 ACK 和 2019 versioned header。
- 新增 fixture 命名、来源、脱敏、归档和不可提交内容规则。
- 修正 JT/T 808 转义映射，非法 / 截断转义现在会返回明确错误。
- 修正消息体属性解析：加密位不再误判为 2019 版本标识；2019 header 使用版本字节和 10 字节 BCD identity。
- 严格校验 header 最小长度、BCD identity、消息体声明长度、尾随字节、checksum 和 BCD 时间。
- 分包和加密帧现在明确拒绝，不会把未重组分片当成完整 telemetry。
- 修正 `0x0001` / `0x8001` 通用应答的字段顺序与 1 字节结果字段。
- 修正 `0x8100` 注册应答消息体，包含原注册流水号、结果和鉴权码。
- legacy 注册与鉴权增加终端 identity 一致性校验；2019 注册握手明确返回 unsupported。

## 2. 兼容结论

OpenFMS 当前是 JT/T 808 **部分兼容**：

- legacy 2011 / 2013 共有 header 形态与 P0 demo 消息：`partial`。
- 2019 versioned header 安全解析：`partial`。
- 2019 注册 / 鉴权握手：`unsupported`。
- 加密、分包重组、补传和厂商私有消息：`unsupported` 或 `planned`。

不得把本版本描述为完整 JT/T 808-2011、2013 或 2019 支持。

## 3. 自动验证

定向 Docker Go 测试：

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine \
  sh -lc '/usr/local/go/bin/go test ./internal/gateway/codec/jtt808'
```

结果：通过。

全量 Docker Go 回归：

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine \
  sh -lc '/usr/local/go/bin/go test ./...'
```

结果：通过，包含 Gateway codec、Simulator JT/T 808 client 和 integration packages。

主线补充验收测试：

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine \
  sh -lc '/usr/local/go/bin/go test ./internal/gateway/codec/jtt808 ./internal/simulator/jtt808client'
```

结果：通过。

Docker Compose 已重建并更新：

```bash
docker compose -f deploy/docker-compose.yml --profile simulator-console \
  up -d --build gateway simulator simulator-console
```

容器结果：`backend` healthy、`gateway` healthy、`redis` healthy、`timescale` healthy、`frontend` running、`simulator-console` healthy、`simulator` running。

端到端 smoke：

```bash
./scripts/smoke-gateway.sh
./scripts/smoke-formal-device-ingestion-v1.82.sh
./scripts/smoke-simulator-console-v1.80.sh
```

结果：全部通过。正式设备 smoke 中 A1002 telemetry 增长 10 条，资产状态与接入诊断时间前进，正式 identity 的 Unknown Device `seen_count` 未增加；Console smoke 中 telemetry 增长 4 条。

## 4. 未完成与非目标

- 本分支没有真实设备或真实厂商报文，未完成 v1.85 的真实设备型号 / 固件验收。
- 未实现完整 2019 注册体、鉴权体、下行应答和握手。
- 未实现分包重组、加密、RSA、批量位置、厂商私有消息或 JT/T 1078 视频流。
- 未增加数据库、API、Web、Kafka、NATS、Prometheus 或重型协议测试平台。

## 5. 主线建议验收点

1. 检查兼容矩阵是否准确限制“部分兼容”的表述。
2. 检查 golden fixtures 是否短小、原创、脱敏且能被数据驱动测试直接读取。
3. 检查 legacy 注册 / 鉴权 / 心跳 / 定位 / 报警 / ACK 是否保持 P0 闭环。
4. 检查 checksum、长度、非法 BCD、非法转义、加密和分包错误是否可解释。
5. 使用真实设备前，按联调手册记录厂商、型号、固件和脱敏样本，并补对应 compatibility note。
