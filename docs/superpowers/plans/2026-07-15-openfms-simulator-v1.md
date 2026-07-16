# OpenFMS Simulator v1 设计与实施计划

日期：2026-07-15

状态：待主线审核

## 1. 文档目的

本文定义 OpenFMS Simulator v1 的定位、边界、默认身份、场景脚本、配置、Docker 集成、测试策略与分阶段实施任务。

本阶段只形成计划，不修改核心数据模型、主 API 契约、Web 页面、数据库结构或运行时代码。后续若发现必须扩展 gateway、pipeline、media 或 API 契约，应先补充设计提案并等待主线确认。

## 2. 现状基线

### 2.1 已有能力

- `cmd/simulator` 已能建立 TCP 连接并模拟 JT/T 808 注册、鉴权、心跳、位置上报，以及 Teltonika IMEI 握手和 Codec 8 AVL 上报。
- gateway 已监听 JT/T 808 `7611`、JT/T 1078 `1078`、Teltonika FMB `8201`，负责握手、解码、归一化、ACK 和 session 在线状态。
- 归一化 telemetry 经 Redis `telemetry:<device-id>` 发布，由 backend ingest 订阅并写入 `telemetry_observations`，同时更新资产和设备状态快照。
- gateway session 经 Redis `device:status` 发布在线/离线事件；backend 有对应状态消费服务。
- 无法解析到已知身份的 telemetry 会进入 `unknown_devices` 与 `unknown_device_observations`，不会伪造正式设备或直接绑定资产。
- JT/T 808 和 Teltonika codec 均具备告警归一化基础，backend alert engine 可订阅 telemetry；demo 数据中已有告警、围栏、轨迹和媒体证据样例。
- Docker Compose 已通过 `dev`/`demo` profile 启动 JT/T 808 与 Teltonika 两个 simulator 服务。

### 2.2 当前缺口与约束

- Compose 当前使用自动生成身份，未与 demo seed 的固定身份显式对齐，运行结果不具备稳定的资产闭环保证。
- 当前 simulator 的 `alarm-rate` 虽生成 `alarmFlag`，调用的 `EncodeLocationReport` 并未接收该值，因而不能据此宣称已产生 JT/T 808 SOS 告警。
- 当前随机游走和随机速度不可复现，不适合作为稳定 E2E 数据源。
- 配置中的 `route_file` 尚未形成完整加载和校验契约；JSON 中直接使用 `time.Duration` 也不利于人工配置。
- simulator 连接失败后直接退出，缺少设备级重连、退避、离线窗口和确定性生命周期控制。
- JT/T 1078 codec 当前面向音视频控制信令，不等同于可上传、存储和播放媒体。现有 pipeline 没有 simulator 到 `media_objects` 的已确认上行落库契约。
- demo MDVR 的 seed 身份 `MDVR-SH-002` 不是当前 JT/T 808 BCD phone 编码器可发送的数字终端号，不能在 simulator 内静默替换或声称已直接对齐。
- Redis Pub/Sub 是瞬时传输，不提供消息持久化。E2E 启动顺序必须保证 backend subscriber 就绪后再开始有限脚本，或由 simulator 重连/重放可控步骤。

## 3. 定位与边界

### 3.1 定位

Simulator v1 是一个独立、轻量、可自部署的设备行为模拟器。它以真实终端的运行方式，通过 gateway 的公开设备协议端口接入 OpenFMS，用可复现的设备身份和场景驱动平台形成位置、轨迹、状态、告警及未知设备治理数据。

它既服务 Docker demo，也服务 gateway 协议回归和产品 E2E，但不是数据库 seed 生成器、后台 API 测试客户端或完整协议一致性认证工具。

### 3.2 必须遵守的边界

- 只连接 gateway 设备协议端口，不直接访问 PostgreSQL、Redis 或业务 API 来制造业务数据。
- simulator 不读取数据库来发现身份；默认身份作为版本化配置与 seed 明确配套。
- 不在 simulator 内复制资产绑定、告警规则、围栏判定或媒体存储等服务端业务逻辑。
- 不引入 Kafka、NATS、MQTT Broker 等新基础设施；v1 继续使用现有 TCP gateway 与 Redis pipeline。
- 不修改核心数据模型、主 API、Web 或 migration。确有需要时，先提交独立契约提案。
- 不以“日志已发送”替代产品闭环验收；验收必须检查 gateway ACK 和平台最终可见状态。
- 不把媒体占位事件描述为真实视频上传、存储或播放。

## 4. 协议与终端类型优先级

### P0：OpenFMS Demo 场景

`openfms-demo` 是场景 profile，不是新增 wire protocol。它组合既有协议适配器、固定 seed 身份、确定性路线和验收断言，优先保证 `docker compose --profile demo` 启动后产生稳定、可理解的产品闭环。

### P1：JT/T 808 定位终端

v1 的主要实现目标：注册、鉴权、心跳、位置上报、速度/方向/点火等状态、可编码的终端告警、断线重连和服务端 ACK。优先复用 `internal/gateway/codec/jtt808` 的 wire helper，避免 simulator 自建第二套不一致编码器。

### P2：JT/T 1078 / MDVR / Dashcam

v1 先覆盖会话和控制信令可验证性，以及“媒体事件已触发但媒体内容尚不可用”的占位语义。真实 RTP 音视频、录像检索、文件上传、对象存储和播放器不属于 v1。

在主线确认媒体上行事件契约之前，1078 场景只做 gateway 协议 smoke 和清晰日志，不直接制造 `media_objects`，也不承诺 Web 出现新证据。

### P3：Teltonika FMB 后续补充协议

Teltonika 保留在总体计划中，但不作为 Simulator v1 最核心实现压力。待 JT/T 808 与 JT/T 1078/MDVR/Dashcam 主链完成后，再补充 IMEI 握手、Codec 8 AVL、GPS/速度/方向/IO、ACK、断线重连和已支持的 IO 告警。

## 5. 默认 Demo 身份与 Seed 对齐

### 5.1 固定身份矩阵

| 场景角色 | Wire protocol | 默认上行身份 | Seed 对象 | 预期用途 |
|---|---|---|---|---|
| 上海主定位终端 | JT/T 808 | `13800001002` | device `20000000-...-0002`，asset `30000000-...-0002`（沪A1002） | 位置、轨迹、速度、状态和告警主闭环 |
| 上海备用定位终端 | JT/T 808 | `13800001001` | device `20000000-...-0001`，asset `30000000-...-0001`（沪A1001） | 多设备与并发场景 |
| 北京 Teltonika Demo | Teltonika FMB | `DEMO-BJ-001` | device `20000000-...-0003`，asset `30000000-...-0003`（京B2001） | 后续补充协议的产品闭环身份 |
| 未知 JT/T 808 | JT/T 808 | 固定未绑定数字终端号，例如 `13999990001` | 不对应正式 device | 未知设备发现、重复观测和治理闭环 |
| 上海 MDVR | JT/T 808 / JT/T 1078 | seed 为 `MDVR-SH-002` 与 `860000000000002` | device `20000000-...-0004`，绑定沪A1002，CH1/CH2 | 媒体控制和事件占位，需先解决 wire identity 契约 |

注：前三个正式设备源自 legacy demo seed 向目标模型的迁移，拥有 verified identity 和 active primary binding。实施 Task 1 时应以 migration 和 Docker 实测再次锁定 protocol、identity type、normalized value 与 binding，不只依赖本文表格。

`DEMO-BJ-001` 是当前 demo seed identity，不代表真实 Teltonika 终端使用的 numeric IMEI。若后续 Task 5 保留 Teltonika demo，可先用该 identity 验证 OpenFMS 产品闭环；若目标升级为真实终端模拟，必须新增 wire-valid numeric IMEI，并同步 seed、`device_identities` 与验收配置，不能把 demo 字符串身份描述为符合真实 Teltonika IMEI 约束。

### 5.2 MDVR 身份处理原则

`MDVR-SH-002` 含非数字字符，当前 JT/T 808 phone BCD helper 无法编码；`860000000000002` 当前在 seed 中是 `jtt808/imei`，但 gateway session 的 JT/T 808 主键来自 phone header。v1 不应靠模糊匹配解决该差异。

Task 3 前必须向主线提交以下二选一的最小契约建议并等待确认：

1. seed 为 MDVR 增加一个 wire-valid 的 JT/T terminal identity，并保持现有业务身份；或
2. gateway identity resolution 明确支持以注册体 IMEI 解析 MDVR，并规定 session identity 与 telemetry identity 的优先级。

在确认前，MDVR 默认关闭，只保留显式的 `media-placeholder` 场景说明；不得修改 migration。

### 5.3 身份稳定性

- 默认身份不可按车辆序号临时生成。
- 未知设备身份固定但与所有正式 identity 隔离，保证重复运行累加同一治理对象，而非无限制造新记录。
- 配置启动时检查协议要求，例如 JT/T 808 terminal phone 必须可 BCD 编码；Teltonika demo identity 与真实 numeric IMEI 使用不同校验策略并明确标注模式。
- 日志输出 scenario、device name、protocol 和脱敏后的 identity，便于定位，不输出鉴权密钥全文。

## 6. 场景脚本设计

### 6.1 场景模型

场景由一组设备和按时间排序的 steps 组成。调度使用相对时间和确定性 seed；单设备内部严格有序，不同设备可并发。每一步应有明确的发送结果与可选 ACK 期望。

建议 step 类型：

- `connect`：建立 TCP 连接并完成协议握手。
- `heartbeat`：发送心跳并等待 ACK。
- `location`：发送固定点或路线当前点，可附速度、方向、海拔、点火、里程和传感器值。
- `drive_route`：按采样间隔遍历路线，并按确定性速度曲线插值。
- `alarm_on` / `alarm_off`：通过协议定义的 payload 设置和解除告警。
- `disconnect`：主动断开，用于离线状态验证。
- `pause`：保持连接或保持离线一段时间。
- `reconnect`：按同一身份重新握手并继续场景。
- `media_event_placeholder`：只在已确认 gateway/media 契约后发送；确认前仅记录 skipped reason。
- `stop`：结束设备脚本并按配置决定正常退出或循环。

### 6.2 默认场景

#### 在线、心跳与离线

- 正式设备连接、完成握手并周期心跳，验证 session 在线。
- 主动断线并等待 backend 消费 `device:status`，验证设备离线。
- 使用有限指数退避重连，验证同一身份恢复在线且不产生新设备。
- CI/E2E 使用 `ci-once` 有限脚本；人工演示使用受控的 `demo-loop` 重复路线。

#### 定位轨迹与速度变化

- 上海路线使用固定 WGS84 坐标并穿过/离开 demo 围栏边界；北京路线使用另一组固定坐标。
- 速度曲线包含停止、怠速、加速、巡航、超速和减速，不使用每次运行不同的随机值。
- 每个点具有稳定序号；时间戳默认取运行时，测试模式可用固定基准时间加相对偏移。
- 重复启动通过新的时间窗口形成新轨迹，避免与 `(tenant_id, device_id, ts, ingest_seq)` 冲突。

#### 围栏

- 模拟器只上报坐标，不自行判定进围栏、出围栏或写告警。
- 路线至少包含区外、入界、区内、出界四段，供服务端围栏能力验收。
- 若当前 backend 尚未从实时 telemetry 生成围栏事件，E2E 应标为 pending，并先提交 pipeline 设计提案，不能由 simulator 绕过。

#### 报警

- JT/T 808 优先实现 SOS、超速等现有 codec 能归一化的 alarm bit；Teltonika IO alarm 留到后续补充任务。
- 告警开启持续多个点后显式解除，避免只靠概率触发。
- gateway/codec 层验收：协议编码测试必须证明 alarm bit 真正进入 wire frame，并被 gateway codec Decode/Normalize 为预期 terminal `AlarmEvent`。
- backend/product 层验收：使用现有 alert engine 实测 terminal alarm 或 telemetry 是否产生业务 `event`/`alert`。若 pipeline 有缺口，记录为后端契约问题并提交独立提案，不由 simulator 直接写数据库、Redis 或业务 API 绕过。
- 产品验收必须分别报告“terminal alarm 已归一化”和“业务 event/alert 已生成”，不能把 gateway 日志当作产品闭环。

#### MDVR / Dashcam 视频事件占位

- 计划场景包括 ADAS 前向碰撞、DMS 疲劳、CH1 clip 请求和 CH2 snapshot 不可用。
- v1 只表达事件元数据建议：event type、channel、occurred at、position、duration hint、availability=`pending`/`unavailable`。
- 未确认上行契约前不发送伪造业务 JSON，不直接调用 media API，不写 `media_objects`，不依赖公网视频。
- 现有 migration 中的固定媒体证据继续作为 Web demo seed，与 simulator 动态场景严格区分来源。

#### 未知设备

- 固定未知 JT/T 808 身份完成合法握手并上报至少两条位置。
- 预期只更新一个 `unknown_devices` 记录并增加 `seen_count`/observation，不产生正式 device、binding 或 asset telemetry。
- 场景可附一个格式非法身份的负向用例，但该用例只验 gateway 拒绝/日志，不作为未知设备治理正向用例。

## 7. 配置文件结构建议

建议使用 YAML，便于维护场景；CLI 仅用于覆盖连接地址、场景、运行模式和日志级别。配置需版本化并在启动时严格校验未知字段。

```yaml
version: 1
gateway:
  host: gateway
  connect_timeout: 5s
  ack_timeout: 3s
  ports:
    jtt808: 7611
    jtt1078: 1078
    teltonika_fmb: 8201

runtime:
  mode: ci-once              # ci-once | demo-loop
  random_seed: 20260715
  time_scale: 1.0
  shutdown_timeout: 10s
  reconnect:
    enabled: true
    initial_delay: 1s
    max_delay: 10s
    max_attempts: 5

scenarios:
  - name: openfms-demo-shanghai
    enabled: true
    devices:
      - name: sh-a1002-tracker
        protocol: jtt808
        identity:
          terminal_id: "13800001002"
        route: routes/shanghai-demo.yaml
        steps:
          - {type: connect}
          - {type: drive_route, interval: 5s, speed_profile: city-delivery}
          - {type: alarm_on, alarm: overspeed}
          - {type: alarm_off, alarm: overspeed, after: 15s}
          - {type: disconnect}
          - {type: reconnect, after: 10s}

      - name: unknown-jtt808
        protocol: jtt808
        identity:
          terminal_id: "13999990001"
        route: routes/unknown-short.yaml
        steps:
          - {type: connect}
          - {type: drive_route, interval: 5s}
          - {type: stop}
```

建议目录：

```text
cmd/simulator/
internal/simulator/
  config/
  engine/
  protocol/
  scenario/
deploy/simulator/
  openfms-demo.yaml
  routes/
```

实现时保持 `cmd/simulator/main.go` 只负责参数、配置加载、信号和退出码；协议 client、场景调度及路线解析进入 `internal/simulator`。不为了抽象而建立插件框架，先实现 JT/T 808 与 JT/T 1078 适配器，Teltonika 适配器留到 Task 5。

### 7.1 运行模式

#### `ci-once`

- 用于 CI、gateway smoke 和 E2E。
- 每个场景只执行有限 steps，在明确超时内成功退出或失败退出。
- ACK、协议错误、未完成 step 和超时反映到进程退出码，供自动化验收。
- 使用固定身份、固定路线、固定基准或受控运行时时间，不依赖概率触发关键结果。
- 正常退出后不由 Compose 自动重启。

#### `demo-loop`

- 用于人工体验和持续演示，可重复执行同一固定路线和状态周期。
- 始终使用与 seed 对齐的固定身份和稳定场景，不随机制造车辆、未知设备、位置噪声或告警噪声。
- 未知设备只使用一个或有限个固定 identity；循环运行只增加既有 observation/seen count，不无限创建治理对象。
- 每轮保留清晰的开始、结束和冷却窗口，支持优雅停止与设备离线状态演示。
- 场景循环次数可配置；“持续演示”不等于不可控的无限数据增长。

## 8. 协议资料库 `docs/protocols/` 的定位与管理规范

`docs/protocols/` 用于沉淀 OpenFMS 自己形成的协议兼容知识，而不是标准原文或厂商资料的镜像。资料范围包括：

- JT/T 808、JT/T 1078、Teltonika FMB 及厂家扩展的 OpenFMS 兼容说明。
- OpenFMS 实际使用的字段摘要、identity 规则和 normalized model 映射。
- 自有或经许可的短小报文样例、hex fixture、预期 decode 结果和测试说明。
- gateway、simulator、pipeline 的实现备注、版本差异、已知缺口和决策记录。

管理要求：

- 不直接大段复制受版权保护的标准原文、目录、完整字段表或厂商资料。
- 标准文件和受限厂商文档应通过合法渠道保存于仓库外；仓库只提交 OpenFMS compatibility notes。
- 每份兼容说明必须标注对应标准版本、实现状态、代码位置、支持子集和未支持范围。
- 厂商私有扩展按 vendor 建独立目录，不将私有行为误写为行业标准行为。
- 报文样例必须注明来源类型：OpenFMS 自建、脱敏实测或经许可引用；不得包含设备密钥、真实车牌或个人信息。
- 协议实现变更时同步更新 compatibility notes 与 round-trip fixture，避免文档声称范围大于代码。

当前文件：

- `docs/protocols/jtt808/jtt-808-2019.md`：JT/T 808-2019 OpenFMS 兼容摘要与实现备注。
- `docs/protocols/jtt1078/jtt-1078-2016.md`：JT/T 1078-2016 OpenFMS 兼容摘要、控制信令及媒体边界说明。

两份文件应保持 compatibility notes 风格，不保存标准正文转写。

## 9. Docker Demo 集成

- 保留 simulator 为可选 profile，不影响默认生产式 stack。
- 将多个随机 simulator 服务收敛为一个场景驱动服务，或共享同一配置启动不同 scenario；优先选择一个容器管理多设备，降低 demo 运维复杂度。
- Compose 明确区分 `ci-once` 与 `demo-loop` command/profile，避免 CI 脚本不退出或人工 demo 只运行一次。
- 配置以只读 volume 挂载或随镜像复制，Compose command 指定 `--config` 和 `--scenario openfms-demo`。
- simulator 必须等待 gateway 端口可连接；为避免 Redis Pub/Sub 丢失开场 telemetry，推荐同时等待 backend `/ready`，但不得通过 ready API 写数据。
- `ci-once` 的 `restart` 使用 `no` 或 `on-failure`，正常退出后不重跑；`demo-loop` 可显式使用 `unless-stopped`，但场景自身仍受固定身份、固定路线和数据增长约束。
- 提供独立 `simulator-smoke` profile 或脚本，方便 CI 运行有限场景并按退出码判断协议成功。
- 所有 Go build/test 均通过 Docker 执行，文档不假设宿主机安装 Go。

## 10. 测试策略

### 10.1 单元测试

- 配置默认值、严格解析、duration、身份格式和互斥字段校验。
- 场景 step 排序、相对时间、time scale、取消、有限循环和确定性随机源。
- 路线插值、速度 profile、边界点、空路线和时间戳生成。
- TCP 重连退避、ACK timeout、正常停机和设备级失败隔离。
- 敏感身份日志脱敏与错误退出码。

### 10.2 协议编码测试

- 使用 `net.Pipe` 或字节 golden fixture 验证完整握手、ACK 和消息序列。
- simulator 编码结果必须能由对应 gateway codec Decode/Normalize，形成 round-trip contract test。
- JT/T 808 覆盖转义、校验和、BCD phone、心跳、位置、alarm bit 和解除告警。
- JT/T 1078 覆盖现有控制信令；不以任意 RTP 字节替代真实协议测试。
- Teltonika 的 IMEI 握手、Codec 8 CRC、record count、GPS 与 IO alarm 测试进入 Task 5，不作为 v1 核心门禁。
- 修复 `alarm-rate` 缺口后增加回归，确保配置的告警不再只存在于 simulator 日志。

### 10.3 Docker Gateway Smoke

- 用 Docker 构建 gateway 与 simulator，不使用本地 Go。
- 启动 Redis、gateway、backend 后运行一次有限场景。
- 断言 simulator 收到握手/telemetry ACK，gateway 无 decode/normalize error，进程在超时内正常退出。
- v1 核心覆盖一个已知 JT/T 808、一个未知 JT/T 808，以及一个 JT/T 1078/MDVR 控制信令 smoke；Teltonika smoke 作为后续扩展门禁。
- smoke 失败时保留 simulator、gateway 和 backend 日志，便于定位 wire、pipeline 或 identity resolution 层。

### 10.4 E2E 验收数据稳定性

- 使用固定身份、固定路线、固定 step 数和确定性速度，不以概率作为必需断言。
- 验收前记录数据库/API 基线数量，验收后按 identity 与本次时间窗口查询增量，避免依赖全库绝对计数。
- 必须最终验证：正式资产 latest state 更新、轨迹点按时间递增、gateway/codec 层 terminal alarm 被归一化、离线/重连状态变化、未知身份仅形成一个治理对象。
- backend/product 告警单独断言业务 event/alert；若现有 alert engine 实测未闭环，则记录缺口并停止在 gateway 边界，不伪造验收数据。
- 媒体仅在契约确认并实现后加入动态 E2E；此前只验证 1078 gateway smoke 和现有 seed evidence 不被破坏。
- 测试等待使用有截止时间的轮询，不使用固定长 sleep。
- 重复执行不要求清空 demo 数据库，且不得生成无限多个未知身份。

建议 Docker 验证命令形式：

```text
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine go test ./internal/simulator/... ./internal/gateway/codec/... -count=1
docker compose -f deploy/docker-compose.yml --profile simulator-smoke up --build --abort-on-container-exit --exit-code-from simulator
```

具体镜像版本应与仓库当时的 Go module/CI 基线一致。

## 11. 分阶段任务拆解

### Task 1：身份基线、配置与确定性场景引擎

目标：先让 simulator 的输入和运行结果可审计、可复现。

工作：

1. 用 migration 与 Docker 数据库实测确认正式/未知 identity 矩阵和 active binding。
2. 定义 v1 YAML schema、严格校验、CLI override 和示例配置。
3. 将配置、场景调度、路线和 lifecycle 从 `main.go` 拆入 `internal/simulator`。
4. 实现固定路线、速度 profile、有限脚本、取消和退出码。
5. 修正 Compose 默认身份与 seed 不一致，以及有限模式的 restart 行为。

验收：配置单测通过；同一 scenario 连续运行发送相同 step 序列；正式身份可解析到预期资产，未知身份不冲突。

### Task 2：JT/T 808 完整 Demo 闭环

目标：完成 v1 最重要的真实设备接入路径。

工作：

1. 完成连接、注册、鉴权、心跳、位置、ACK、断开和重连状态机。
2. 扩展或复用 codec helper，真实编码速度变化、点火/里程/传感器和 alarm bit。
3. 实现上海路线、围栏穿越点、确定性 SOS/超速及解除场景。
4. 加入固定未知设备场景。
5. 建立 codec round-trip 与 Docker gateway smoke。

验收：沪A1002 资产位置、轨迹和状态形成稳定闭环；terminal alarm 在 gateway/codec 层被正确 Decode/Normalize；backend/product event/alert 以 alert engine 实测结果单独报告；未知设备 seen count 增长；不直接写 DB/API。

注意：若围栏实时事件链仍未实现，只验坐标路线并提交独立 pipeline 提案，不扩大本 Task 修改范围。

### Task 3：JT/T 1078 / MDVR / Dashcam 控制信令与媒体事件占位边界

目标：完成 v1 第二条主协议路径，在不伪造媒体能力的前提下验证 MDVR/Dashcam 控制信令和事件边界。

工作：

1. 先提交 MDVR wire identity 与 gateway/media 上行事件契约提案，等待主线确认。
2. 在获批边界内完善 `0x9101`/`0x9102`、`0x9201`/`0x9202` 控制信令、ACK、channel 和重连场景。
3. 为 CH1/CH2、ADAS/DMS 设计 accepted、pending、unavailable、failed 等真实占位状态。
4. 建立 1078 codec round-trip 和独立 Docker gateway smoke。
5. 未获批的 RTP、媒体持久化和产品 event 映射保持 skipped，并输出可诊断原因。

验收：MDVR 控制信令可在 wire 层稳定收发，媒体占位状态不被描述为已上传/可播放；simulator 不直接写 DB/API。

### Task 4：Docker Demo、E2E、文档与验收收口

目标：将 JT/T 808 与 JT/T 1078/MDVR 主链收敛为简单、稳定、可重复验收的 Simulator v1。

工作：

1. 收敛 Compose profile、health/readiness、日志和退出码。
2. 落实 `ci-once` 与 `demo-loop` 两种运行模式及各自 restart 策略。
3. 编写 JT/T 808、未知设备和 JT/T 1078 Docker smoke 与端到端验收脚本。
4. 分层报告 gateway/codec terminal alarm 与 backend/product event/alert 的验收结果。
5. 更新 simulator 使用文档、`docs/protocols/` compatibility notes、已知限制与验收报告。

验收：`--profile demo` 自部署简单且结果稳定；核心闭环可重复验收；媒体能力的 available/pending/unavailable 语义真实准确；完整 Go 验证只通过 Docker 执行。

### Task 5：Teltonika FMB 后续扩展

目标：在 v1 主链稳定后补充 Teltonika FMB，不阻塞 JT/T 808 与 JT/T 1078/MDVR 交付。

工作：

1. 明确 demo compatibility 与真实 numeric IMEI 两种身份模式。
2. 将现有 Teltonika 编码移入协议 client，补齐 CRC、record ACK 和错误处理。
3. 支持 Codec 8 GPS、速度、方向、点火及现有 codec 可识别的 IO alarm。
4. 增加协议 round-trip、重连、Docker smoke 和并发设备隔离测试。
5. 若采用真实终端模式，先同步提出 seed/identity 变更并等待主线确认。

验收：demo 模式可用 `DEMO-BJ-001` 形成产品闭环；真实终端模式必须使用 wire-valid numeric IMEI，且两者在配置与文档中不混淆。

## 12. 主线审核事项

后续编码前请主线确认：

1. 默认正式 JT/T 808 闭环采用 `13800001002` 对齐沪A1002 primary tracker，而 `MDVR-SH-002` 暂不作为可发送 phone identity。
2. 固定未知身份采用未占用的数字 terminal id，并允许重复运行累计同一 unknown device。
3. MDVR 采用新增 wire-valid identity，还是扩展 gateway 以注册体 IMEI 为身份解析依据。
4. v1 媒体是否只做 1078 control smoke，还是允许新增最小 gateway-to-media 事件契约；任何选择均不由 simulator 直接写数据库/API。
5. 围栏实时事件若尚未闭环，是否另立 pipeline Task，而不纳入 simulator 模块修改。
6. Teltonika 保持 Task 5 后续扩展；若启用真实终端模拟，另行确认 numeric IMEI 与 seed/identity 调整。

## 13. 完成定义

Simulator v1 完成时应满足：

- 默认 Docker demo 使用与 seed 对齐的固定身份和确定性场景。
- JT/T 808 通过真实 gateway wire protocol 形成资产 telemetry 闭环，JT/T 1078/MDVR 控制信令达到已确认边界。
- 在线/离线、心跳、轨迹、速度变化、terminal alarm Normalize 和未知设备均可稳定重复验收。
- backend/product event/alert 单独实测并如实报告，pipeline 缺口不由 simulator 绕过。
- JT/T 1078 / media 的实现和产品文案不超过已确认契约。
- `ci-once` 可有限执行并以退出码验收；`demo-loop` 可稳定循环且不制造无限 identity 或随机噪声。
- simulator 不依赖数据库、业务 API 或重型消息设施。
- 单元测试、协议 round-trip、Docker gateway smoke 和 E2E 数据稳定性测试均通过。
- 所有 Go 相关验证均可在无本地 Go 环境下通过 Docker 完成。
- Teltonika FMB 作为 Task 5 后续扩展，不阻塞 Simulator v1 核心完成定义。
