# Product Runtime v1.44 状态

日期：2026-07-18

## 1. 目标

v1.44 聚焦接入治理 Demo 闭环，验证 OpenFMS 可以把协议上报链路串到资产业务视角：

```text
Simulator -> Gateway -> Identity Resolution -> Device / Unknown Device -> Asset Binding -> Telemetry -> Asset State -> Map / Track
```

本版本不扩展地图 UI，不重构 Unknown Devices / Devices 页面，不引入复杂消息中间件。

## 2. 本次完成

- `VERSION` 更新为 `v1.44`。
- 固定 v1.44 主验收协议为 JT/T 808。
- 固定已知 demo 终端为 `13800001002`，对齐资产 `沪A1002` / `A1002`。
- 固定未知 demo 终端为 `13999990001`，用于 Unknown Devices 治理验收。
- 明确 simulator 只能通过 gateway wire protocol 接入，不能直接写 DB、Redis 或业务 API。
- 新增 `000031_v144_demo_ingestion_binding` 数据修复迁移，保证 demo 主链中 `13800001002` 主定位设备 active 绑定到 `A1002`。
- 新增 `scripts/smoke-ingestion-governance-v1.44.sh`，在现有 gateway smoke 基础上追加业务闭环断言：
  - demo 资产 `A1002` 唯一存在。
  - `A1002` 存在可匹配的 JT/T 808 正式设备身份。
  - 已知设备协议上报后，`telemetry_observations` 按资产增加轨迹点。
  - 已知设备协议上报后，`asset_state_snapshots.last_telemetry_at` 被刷新。
  - 当前资产状态的 `current_device_id` 必须来自该资产的 active binding。
  - 未知设备未 Claim 时，协议上报后 Unknown Device `seen_count` 增加。
  - 未知设备已 Claim 时，协议上报后正式设备 telemetry 增加。
  - 运营视图原则保持资产唯一，不因设备绑定关系重复生成资产主体。
- v1.44 计划文档已加入 docs 索引。

## 3. 保持不变

- 不修改 DDL。
- 不新增 Kafka、NATS 或其它重型基础设施。
- 不做多设备可信源仲裁。
- 不改变地图页资产列表的信息密度。
- 不把设备当成地图和轨迹的业务主体。
- 不把 JT/T 1078 媒体入库或视频播放纳入本版本验收。
- 不把 Teltonika 作为本版本主验收协议。

## 4. 自动化验证

建议在 Docker 环境中执行：

```bash
docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway frontend
./scripts/smoke-ingestion-governance-v1.44.sh
```

如需同时验证 simulator v1 的媒体控制边界，可继续执行：

```bash
./scripts/smoke-simulator-v1.sh
```

## 5. 手动验收重点

1. 登录 Web，确认左上角版本号为 `v1.44`。
2. 进入地图页，选择包含 `沪A1002` 的组织范围。
3. 确认地图上 `沪A1002` 只出现一次，不因绑定多个设备重复出现。
4. 点击 `沪A1002` marker，确认 popup 可显示资产信息。
5. 进入历史轨迹，查询当前时间附近的数据，确认 simulator 上报后有新轨迹点。
6. 进入 Unknown Devices，确认固定未知 JT/T 808 身份 `13999990001` 或其 BCD raw 形态 `013999990001` 可被治理。
7. 对该 Unknown Device 执行 Claim，确认保存失败时有明确错误，保存成功后生成正式设备。
8. 从设备详情或设备列表确认 Claim 后设备可绑定资产。
9. 绑定资产后再次运行 simulator smoke，确认资产状态和轨迹仍按资产聚合。

## 6. 后续建议

v1.45 可以进入告警事件业务闭环，建议选择一个可复现告警类型，例如超速：

```text
设备上报 -> 事件解析 -> alert/event 入库 -> 告警列表 -> 告警详情 -> 告警处置
```

继续保持原则：真实业务闭环优先，UI 只承载必要操作和反馈。
