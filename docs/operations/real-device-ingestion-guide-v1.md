# OpenFMS 真实设备接入联调手册 v1

**状态:** Active  
**范围:** JT/T 808 真实设备基础接入、正式设备/未知设备分流、接入诊断、资产状态验收  
**适用对象:** 开发者、交付人员、设备联调人员、后续 AI Agent  

## 1. 目标

本手册用于指导一台真实 JT/T 808 车载终端、GPS 设备或 MDVR 通过 OpenFMS Gateway 接入平台，并验证数据是否进入正确的业务链路。

核心验收目标：

```text
真实设备
  -> Gateway TCP 接入
  -> JT/T 808 注册 / 鉴权 / 心跳 / 定位 / 报警
  -> Backend 身份匹配与 telemetry 入库
  -> 正式设备或 Unknown Device 分流
  -> asset_state_snapshots 更新
  -> Web 地图、资产详情、接入诊断、告警可见
```

本手册不用于验证完整 JT/T 808 厂商兼容矩阵，也不用于验证 JT/T 1078 真实视频流。MDVR 场景中，JT/T 808 先作为位置、状态、报警和控制信令的 P0 验收入口。

## 2. 接入前置条件

本地环境以 Docker / OrbStack 为准。

启动或检查 OpenFMS：

```bash
docker compose -f deploy/docker-compose.yml ps
```

最低要求：

- `backend` healthy。
- `gateway` healthy。
- `redis` healthy。
- `timescale` healthy。
- `frontend` running。
- Web 可通过 `http://localhost` 打开。
- Gateway JT/T 808 TCP 端口可达，默认 demo 端口为 `7611`。

如果使用 Simulator Console 辅助对照：

```text
http://localhost:8090
```

Simulator Console 只用于开发、联调和交付验收。它不得绕过 Gateway 直接写 Backend、DB 或 Redis。

## 3. 平台侧建档要求

真实设备接入前，建议先在 OpenFMS 中完成正式设备建档。

最小资料：

- Device：
  - 名称。
  - 厂商。
  - 型号。
  - 类型。
  - 协议提示，如 `jtt808`。
- Device Identity：
  - protocol：`jtt808`。
  - identity type：当前 demo 使用 `terminal_id`。
  - raw value：设备上报的原始身份，可记录设备侧实际配置。
  - normalized value：平台业务归一化身份，例如 `13800001002`。
- Asset Binding：
  - 将设备绑定到资产。
  - 常见角色为 `primary_tracker` 或 `auxiliary_tracker`。

正式设备与 Unknown Device 的判断基准是 `device_identities.normalized_value` 是否命中，而不是设备名称、资产名称或页面上看起来相似的编号。

## 4. 设备侧配置要求

真实 JT/T 808 设备需要配置以下信息：

| 配置项 | 建议说明 |
| --- | --- |
| 服务器地址 | 本机或部署环境可被设备访问的 IP / 域名 |
| 服务器端口 | Gateway JT/T 808 端口，demo 默认为 `7611` |
| 终端手机号 / 终端 ID | 应与平台 `device_identities.normalized_value` 对齐 |
| 鉴权码 / token | 应与 Gateway / Backend 当前支持的鉴权逻辑一致 |
| 心跳间隔 | 建议先使用较短间隔便于联调，例如 30 秒 |
| 位置上报间隔 | 建议先使用较短间隔便于观察，例如 5-30 秒 |
| 车辆标识 / 车牌号 | 用于设备注册资料，不能替代平台资产绑定 |

如果设备在局域网内接入本机 Docker 环境，需要把服务器地址配置为本机局域网 IP，而不是 `localhost`。

## 5. 身份规范化说明

JT/T 808 终端身份在 wire header 中通常使用 BCD 编码。实际排障时要区分以下概念：

| 概念 | 含义 | 示例 |
| --- | --- | --- |
| wire raw identity | 协议头里的原始 BCD 形态或日志中解码出的原始值 | `013800001002` |
| normalized identity | OpenFMS 业务归一化后的身份 | `13800001002` |
| device identity | `device_identities` 中登记的正式设备身份 | `13800001002` |
| unknown observed identity | `unknown_devices` 中记录的未识别身份 | `13999990001` |

11 位终端手机号在协议帧中可能出现左侧补零。排查时不要只看 raw 值是否完全相同，应检查平台归一化后的 `normalized_value` 是否一致。

## 6. 正式设备与 Unknown Device 分流

OpenFMS 接入分流规则：

```text
normalized identity 命中 device_identities
  -> 正式设备链路
  -> telemetry 归属 device
  -> 绑定资产后更新 asset_state_snapshots
  -> 地图、资产详情、接入诊断可见

normalized identity 未命中 device_identities
  -> Unknown Device 链路
  -> Unknown Devices 页面治理
  -> Claim 后创建或关联正式设备
  -> 后续上报进入正式设备链路
```

如果设备应当是正式设备，却进入 Unknown Device，优先检查：

- protocol 是否一致。
- identity type 是否一致。
- normalized value 是否一致。
- identity status 是否未被 `released` 或 `blocked`。
- 设备是否属于当前租户。

## 7. Web 验收路径

### 7.1 接入诊断

路径：

```text
/ingestion-diagnostics?keyword=<终端身份>
```

正式 demo 身份示例：

```text
/ingestion-diagnostics?keyword=13800001002
```

重点查看：

- 最近连接时间。
- 最近协议消息时间。
- 最近 Gateway telemetry 发布时间。
- 最近 Backend telemetry 入库时间。
- 协议。
- observed device id。
- 远端地址。
- 最近错误摘要。

四阶段时间都更新，说明连接、协议解析、Gateway 发布、Backend 入库链路基本贯通。

### 7.2 设备详情

重点查看：

- 协议身份是否存在。
- 设备是否绑定资产。
- 最近遥测上下文是否更新。
- 设备能力是否与型号匹配。
- 接入诊断摘要是否指向当前设备身份。

### 7.3 资产详情

重点查看：

- 绑定设备列表。
- 最近上报时间。
- 当前状态。
- 指令区域是否能看到可执行能力。
- 轨迹、告警、地图入口是否能关联当前资产。

### 7.4 地图

重点查看：

- 当前组织范围下是否能看到资产 marker。
- 点击 marker 是否显示资产 popup。
- 资产最后位置是否随新上报变化。
- 告警资产 marker 是否按当前规则高亮。

### 7.5 告警

触发 SOS、超速、定位故障等基础报警后，重点查看：

- 告警是否生成。
- 告警是否关联资产与设备。
- 告警详情是否展示发生时间、地点、状态、处置入口。

### 7.6 历史轨迹

重点查看：

- 当前资产是否有轨迹点。
- 查询时间范围是否包含设备实际上报时间。
- 轨迹点是否按时间顺序可回放。

## 8. 最小验收清单

真实设备 P0 接入通过标准：

1. Gateway 能看到 TCP 连接。
2. Gateway 能识别 JT/T 808 协议帧。
3. Gateway 能解析注册或鉴权身份。
4. 心跳收到平台 ACK。
5. 定位包收到平台 ACK。
6. 正式设备身份命中 `device_identities`，或未知身份进入 Unknown Devices。
7. `telemetry_observations` 增长。
8. `asset_state_snapshots.last_telemetry_at` 更新。
9. 接入诊断显示最近连接、协议消息、Gateway 发布、Backend 入库时间。
10. Web 地图能看到绑定资产最后位置。

如果这 10 项无法全部满足，不应宣称真实设备接入闭环已完成。

## 9. 辅助 smoke 验证

正式 demo 设备 smoke：

```bash
sh -n scripts/smoke-formal-device-ingestion-v1.82.sh
```

如果 Docker 服务已运行，可执行完整 smoke：

```bash
./scripts/smoke-formal-device-ingestion-v1.82.sh
```

该脚本验证：

- 正式 JT/T 808 identity 与资产绑定存在。
- telemetry 增长。
- asset state snapshot 前进。
- ingestion diagnostics 前进。
- 正式身份不会误增 Unknown Device `seen_count`。

脚本只用于验收结果断言，不代表真实设备一定具备完整厂商协议兼容性。

## 10. 常见故障排查表

| 现象 | 优先检查 | 说明 |
| --- | --- | --- |
| 设备连不上 Gateway | 服务器 IP、端口、防火墙、Docker 端口映射、设备 APN/网络 | 局域网接入不能把服务器地址配置为设备自身的 `localhost` |
| Gateway 有连接但无协议消息 | 设备协议、端口、报文编码、厂商私有加密/封装 | 设备可能不是 JT/T 808，或走了厂商私有协议 |
| 有注册但鉴权失败 | 鉴权码、终端 ID、注册应答、设备重连逻辑 | 先确认设备是否拿到平台下发的鉴权结果 |
| 定位有 ACK 但地图不更新 | identity 是否命中正式设备、资产绑定、组织范围、`asset_state_snapshots` | 地图展示资产，不直接展示多个设备源 |
| 正式设备进入 Unknown Device | protocol、identity type、normalized value、identity status、tenant | 最常见是 BCD 补零或 identity type 不一致 |
| Claim 后仍未归属正式设备 | Claim 是否保存成功、identity 是否 active、设备是否继续使用同一身份上报 | Claim 只改变后续匹配，历史未必立即重写 |
| 设备在线但资产无状态快照 | 是否绑定资产、绑定状态是否 active、telemetry 是否有有效位置 | 无资产绑定时设备可在线，但资产位置不会更新 |
| 多协议 MDVR 身份混淆 | 808 身份、1078 身份、命令协议身份是否分别登记 | 同一 MDVR 可同时支持 808/1078，不能只看默认 protocol_hint |
| 坐标明显偏移 | 坐标系、GCJ-02/WGS84、设备经纬度倍率、异常经纬度 | 中国地图展示后续要考虑纠偏治理 |
| 接入诊断无更新 | Gateway 日志、Redis、Backend 消费者、DB 写入错误 | 诊断是结果观察，不替代 Gateway 原始排障日志 |

## 11. JT/T 1078 与视频边界

很多 MDVR 同时支持 JT/T 808 和 JT/T 1078：

- JT/T 808：定位、状态、报警、参数、基础下行命令。
- JT/T 1078：音视频资源、直播、历史视频调阅相关能力。

当前 OpenFMS 真实设备 P0 接入应先验收 JT/T 808 注册、鉴权、心跳、定位、报警闭环。1078 当前只应按能力模型、通道配置、直播命令占位和控制信令边界验收，不能按完整视频流播放验收。

## 12. 联调记录建议

每次真实设备联调建议记录：

- 设备厂商、型号、固件版本。
- SIM 卡运营商和网络环境。
- 设备侧服务器地址和端口。
- 终端 ID / 手机号。
- OpenFMS `device_id`、`asset_id`、identity 配置。
- 首次连接时间。
- 首次心跳 ACK 时间。
- 首次定位入库时间。
- 是否进入 Unknown Device。
- 是否更新地图。
- 发现的问题和最终处理方式。

后续如形成某厂商固定兼容经验，应沉淀到 `docs/protocols/` 或 Gateway / Simulator 专项文档，不只保留在聊天记录中。
