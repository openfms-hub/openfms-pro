# Product Runtime v1.80 Simulator Console P0 状态

**状态:** 已验收，已合并 main，已推送远程
**专项分支:** `codex/product-runtime-v1.80-simulator-console`

## 1. 实现范围

- 新增独立 `simulator-console` Go 服务，默认监听 `8090`。
- Console Web 与 Control API 同源提供，不进入 OpenFMS 主业务导航。
- 支持第一层生成参数：Gateway host、port、协议、测试模板、设备数量和起始终端 ID。
- 支持 7 类测试场景模板：正常在线、未知设备、断线设备、弱网设备、停车熄火、超速行驶、SOS 场景。
- 支持在选中设备详情中修改内置场景、上报间隔、点火状态和 JT/T 808-2019 注册资料。
- 支持从 CSV 加载外部 GPS 路线，应用到单台模拟设备。
- 支持在选中设备详情中查看和修改模拟终端参数表的 OpenFMS demo 子集。
- 支持单设备故障注入 P0：主动断线、停止心跳、停止定位、下一次连接错误鉴权、异常经纬度上报。
- 支持 JT/T 1078 轻量能力模型：MDVR 默认 4 通道配置展示；当前不产生 1078 媒体流。
- 支持生成最多 50 台进程内模拟设备。
- 支持单设备和批量连接、断开、开始上报、停止上报。
- 支持单次位置上报。
- 支持 SOS、超速、定位故障三类 JT/T 808 报警。
- 支持展示注册、鉴权、心跳、位置、报警、ACK、平台命令和错误摘要。
- 新增 SSE 事件流，设备事件环限制为最近 250 条。
- Web Header 显示 Simulator Console 构建信息；`GET /api/build-info` 返回版本、commit 和构建时间。
- Console 静态资源响应使用 `Cache-Control: no-store`，降低浏览器继续使用旧页面的概率。
- 支持平台 `0x8201` 点名定位并返回 `0x0201`。
- 支持平台 `0x8103` 设置上报间隔并返回终端通用应答。
- 支持平台 `0x8104` 查询终端参数并返回 `0x0104`。
- 支持模拟终端参数表：`0x8103` 可更新上报间隔、心跳间隔、TCP 超时、服务器地址、服务器端口和 APN；后续 `0x8104` 可查询到更新后的当前值。
- 支持平台 `0x8106` 指定终端参数查询并返回 `0x0104`，未支持的参数会被忽略。
- 支持平台 `0x8105` 终端控制命令并返回终端通用应答；重启类命令当前只 ACK，不主动断链重连。
- 支持平台 `0x8203` 报警确认命令并返回终端通用应答。
- JT/T 808 全局消息序列生成改为并发安全。

## 2. 架构边界

```text
Browser :8090
  -> Simulator Control API
  -> Simulator Runtime（进程内状态）
  -> JT/T 808 TCP :7611
  -> OpenFMS Gateway
  -> Backend ingestion
```

Simulator Console：

- 不引用 OpenFMS `internal/api`、repository 或业务 service。
- 不连接 PostgreSQL。
- 不连接 Redis。
- 不调用 Backend 业务写 API。
- 不直接构造 telemetry、alert 或 media 业务记录。
- 唯一正式数据入口是 Gateway wire protocol。
- 自动化依赖边界测试禁止 Console 和 Simulator 包引用主 API、业务 service/repository、数据库驱动或 Redis client。

Simulator 可以复用无业务状态的协议模型和 codec；这属于编译期代码复用，不会让 Console 在运行时依赖主 API 服务。

`/api/*` 是 `8090` 上的 Simulator Control API，与 `8080` 上的 OpenFMS Backend API 是两个独立服务，不共享路由和状态。

## 3. Docker 运行

启动完整 OpenFMS 与 Simulator Console：

```bash
docker compose -f deploy/docker-compose.yml --profile simulator-console up -d --build
```

访问地址：

```text
http://localhost:8090
```

端口使用 `${SIMULATOR_CONSOLE_BIND_ADDR:-0.0.0.0}:${SIMULATOR_CONSOLE_PORT:-8090}:8090`，默认支持本机和可信局域网访问。需要只允许本机访问时，可设置 `SIMULATOR_CONSOLE_BIND_ADDR=127.0.0.1`。

现有 CLI Simulator 与 Console 使用相同 terminal ID 时，Gateway 会替换旧连接。人工验收前应停止 CLI Simulator，或使用不同身份。

## 4. API

- `GET /health`
- `GET /api/build-info`
- `GET /api/scenarios`
- `POST /api/devices/generate`
- `GET /api/devices`
- `GET /api/devices/{id}`
- `POST /api/devices/{id}/connect`
- `POST /api/devices/{id}/disconnect`
- `POST /api/devices/{id}/start-reporting`
- `POST /api/devices/{id}/stop-reporting`
- `POST /api/devices/{id}/send-location`
- `POST /api/devices/{id}/trigger-alert`
- `POST /api/devices/{id}/faults`
- `POST /api/devices/{id}/settings`
- `POST /api/devices/{id}/route-csv`
- `GET /api/devices/{id}/events`
- `DELETE /api/events`
- `GET /api/events/stream`

Control API 返回模拟器运行状态，不表示 Backend 最终业务处理结果。

`GET /api/build-info` 用于确认当前浏览器看到的 Simulator Console 是否为最新容器构建。Docker 默认注入 UTC 构建时间；如果需要显示具体 commit，可在 build 时设置 `SIMULATOR_CONSOLE_BUILD_COMMIT`。

`POST /api/devices/{id}/settings` 支持 `terminal_parameters`，当前可设置：

- `interval_seconds`
- `heartbeat_interval`
- `tcp_timeout`
- `server_ip`
- `server_port`
- `apn`

`POST /api/devices/{id}/faults` 支持：

- `disconnect`：主动断开模拟终端 TCP 连接。
- `stop_heartbeat`：保持 TCP 连接但停止终端心跳。
- `stop_positioning`：停止周期定位上报。
- `bad_auth`：下一次连接使用错误鉴权 token；需先断开设备。
- `abnormal_location`：发送一次 `lat=0,lng=0,speed=999` 的异常定位。

CSV 路线最小要求：

- 必填列：`latitude`、`longitude`。
- 建议列：`timestamp`、`speed`、`heading`、`altitude`、`ignition`。
- 可选列：`odometer`、`fuel_level`、`temperature`、`satellites`。
- CSV 仅进入 Simulator 运行态路线，不写 OpenFMS 业务库，也不绕过 Gateway。

## 5. 自动验证

- Docker 全量 Go 回归：`./scripts/test-go.sh -count=1` 通过。
- JT/T 808 client 真实 TCP fixture：注册、鉴权、定位、ACK、`0x8201 -> 0x0201`、`0x8103 -> 0x0001`、`0x8104 -> 0x0104`、`0x8106 -> 0x0104`、`0x8105 -> 0x0001`、`0x8203 -> 0x0001` 通过。
- JT/T 808 codec 可配置注册体 round-trip 测试通过。
- Runtime 与 Control API 覆盖测试模板、故障注入、1078 能力模型、设备设置、终端参数表更新、CSV 路线加载和单设备配置更新。
- Runtime 状态机、周期上报、报警和重生成冲突测试通过。
- Control API handler 测试通过。
- Simulator Control Plane 依赖边界测试通过。
- Console JavaScript 语法检查通过。
- Console Docker 镜像构建通过。
- `simulator-console`、Gateway、Backend、Redis、TimescaleDB 健康检查通过。
- 浏览器桌面与 `390x844` 移动视口检查通过，无横向溢出或控件文字截断。

## 6. 端到端验证结果

测试身份：`13800001002`

- Console 完成 `0x0100` 注册、`0x8100` 应答、`0x0102` 鉴权和 `0x8001` 应答。
- 周期上报持续产生 `0x0200`，Console 收到并展示对应 `0x8001` ACK。
- 最终 smoke 中 `telemetry_observations` 从 `8968` 增至 `8972`。
- SOS、超速、定位故障均通过 wire protocol 进入 Backend `events`，时间分别为：
  - `2026-07-22 15:07:41 UTC`
  - `2026-07-22 15:07:43 UTC`
  - `2026-07-22 15:07:46 UTC`

## 6.1 局域网人工验收结果

验收日期：`2026-07-23`

- 局域网其它电脑可正常打开 Simulator Console。
- 在局域网浏览器中模拟 1 台 JT/T 808 终端，连接 Gateway 成功，Console 可观察到注册和应答。
- 在 OpenFMS Web 中可认领该设备，并绑定到指定资产、司机和车队。
- 在 Simulator Console 中触发 SOS、超速、定位故障和单次定位后，OpenFMS Web Map 可正常显示对应位置和状态。
- 人工未操作时，模拟设备心跳机制正常持续工作。

## 7. 非目标与限制

- 不支持 JT/T 1078 媒体流 Console；设备模型只展示 MDVR 的 `JT/T 808-2019 + JT/T 1078` 轻量能力和通道配置占位。
- 不支持 Teltonika Console。
- JT/T 808 `0x0100` 支持配置省域、市县域、制造商、终端型号/编号、车牌颜色和车辆标识，但当前仍属于 OpenFMS demo profile；消息头、鉴权体和 2019 版完整字段长度仍需 golden tests，不能据此声明完整 JT/T 808-2019 兼容。
- 不做复杂路线编辑器。
- 不做压力测试。
- 不做生产级认证和权限；服务默认仅用于本机或内网开发验收。
- 不持久化设备和事件，容器重启后运行态清空。
- 不展示完整原始二进制 payload。
- Console 只确认协议发送、接收和 ACK；业务入库结果仍通过 OpenFMS 接入诊断、地图、轨迹和告警页面验收。
- 当前新增命令测试覆盖“Gateway 下发、模拟设备收到、模拟设备响应、Console 可观测”的基础闭环；终端参数表只覆盖 OpenFMS demo 常用参数，尚不声明完整 JT/T 808 参数表、终端控制副作用或报警确认业务状态闭环。

## 8. 人工验收

1. 停止可能使用相同身份的 CLI Simulator。
2. 启动 `simulator-console` profile。
3. 本机打开 `http://localhost:8090`，或在同一局域网打开 `http://<电脑局域网IP>:8090`。
4. 确认默认目标为 `gateway:7611`，选择测试模板并生成一台设备。
5. 在设备详情中确认或修改场景、上报间隔、点火状态、JT/T 808-2019 注册资料和终端参数。
6. 可选：上传包含 `latitude`、`longitude` 的 CSV 路线，确认路线点数和范围摘要。
7. 点击连接，确认注册和鉴权双向记录出现。
8. 点击开始上报，确认 `0x0200` 与 `0x8001` 持续出现。
9. 打开 OpenFMS Web，认领该设备，并绑定到指定资产、司机和车队。
10. 打开 OpenFMS 接入诊断或地图，确认身份与位置更新。
11. 分别触发 SOS、超速、定位故障和单次定位，确认协议 ACK、Backend 事件和 Web Map 显示。
12. 在故障注入区分别验证主动断线、停止心跳、停止定位、错误鉴权和异常经纬度；业务侧结果以 Gateway 诊断、设备在线状态、地图和事件页面为准。
13. 人工不操作一段时间，确认正常模板下模拟设备心跳仍正常。
14. 点击停止上报和断开，确认运行状态正确收口。

普通位置/报警链路验收无需填写注册扩展资料。进行真实厂家兼容或注册字段验收时，仍需使用合法取得的标准、厂家资料和 golden fixture 核对完整 `0x0100` 字节布局。
