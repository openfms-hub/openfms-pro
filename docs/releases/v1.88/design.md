# OpenFMS v1.88 遥测正确性与中断边界设计

**状态:** Draft for mainline review  
**日期:** 2026-09-29  
**范围:** v1.88 Task 1；定义遥测、快照、告警和中断边界语义，作为后续实现与测试依据  
**依据:** [v1.88 plan](plan.md)、[baseline review](baseline-review.md)、[Telemetry / Event Pipeline 蓝图](../../telemetry-event-pipeline-blueprint-v1.md)、[Gateway 接入蓝图](../../gateway-ingestion-blueprint-v1.md)、[Qwen 只读路径图](../../process/handoffs/qwen-v188-task1-readonly-map-2026-09-29.md)

## 1. 目标与非目标

本设计回答 v1.88 实现前必须先确定的语义问题：

- 接收时间、上报时间、设备活跃和测量发生时间如何区分。
- 乱序、重复、同时间、未来时间和非法坐标如何处理。
- 历史轨迹、资产快照、设备状态和告警聚合分别采用什么规则。
- Gateway ACK、Redis 发布、Backend 入库和告警持久化如何分开验收。
- 哪些修复可以复用现有 PostgreSQL / Redis，哪些需要另行主线评审。

本版非目标：

- 不引入 Kafka、NATS 或新的通用消息平台。
- 不实现多设备融合仲裁；一个资产仍只显示一次，按当前有效来源规则验证。
- 不承诺零丢失或完整持久重放。
- 不扩展报表、复杂统计或新 Web 页面。

## 2. 当前事实链路

当前代码链路为：

```text
设备 / 模拟器
  -> Gateway Decode
  -> Gateway EncodeAck 写 ACK
  -> Gateway Normalize
  -> Redis Publish telemetry:<deviceID>
  -> Backend telemetry ingest 写 telemetry_observations + snapshots
  -> AlertEngine 独立订阅 telemetry:* 并写 events / alerts
  -> WebSocket 独立订阅 telemetry / alerts
```

关键事实：

- ACK 先于 Redis 发布和 Backend 入库，不能作为持久化成功证据。
- IngestService、AlertEngine、WebSocket 是独立订阅者，没有顺序保证。
- `asset_state_snapshots` 和 `device_state_snapshots` 当前 upsert 没有时间保护。
- `TelemetryObservation.IngestSeq` 当前由 Go 零值保持为 `0`，同设备同时间戳观测会冲突覆盖。
- alert fingerprint 当前只聚合 active / acknowledged 状态，不等于精确报文幂等。

## 3. 时间语义

### 3.1 字段定义

| 概念 | 字段 | 语义 | 使用位置 |
| --- | --- | --- | --- |
| 上报时间 / 测量时间 | `NormalizedTelemetry.Timestamp` / `telemetry_observations.ts` | 设备认为位置或报警发生的时间 | 轨迹排序、资产最新位置、告警发生时间 |
| 接收时间 | `NormalizedTelemetry.ReceivedAt` / `telemetry_observations.received_at` | Gateway 或 backend 收到该报文的时间 | 链路活跃、延迟诊断、中断对账 |
| 资产最新遥测时间 | `asset_state_snapshots.last_telemetry_at` | 当前资产快照对应的测量时间 | 地图当前位置、资产弹窗 |
| 设备最近活跃时间 | `device_state_snapshots.last_seen_at` | 平台最近收到该设备有效上报的时间，优先用 `received_at` | 在线/离线状态、接入活跃度 |

约束：

- `ts` 和 `received_at` 不得混用。
- 缺失 `ts` 时可以 fallback 到 `received_at`，但必须在 `quality` 中标记 `timestamp_fallback=true`。
- `device_state_snapshots.last_seen_at` 表示链路活跃，应使用 `received_at`；历史补报不得把设备活跃时间回退到过去。
- `asset_state_snapshots.last_telemetry_at` 表示测量发生时间，应使用 `ts`，且旧数据不得覆盖新位置。

### 3.2 未来时间容差

本版建议先定义最小容差：

```text
ts <= received_at + 5 minutes => 可信时间
ts > received_at + 5 minutes  => 未来时间异常
```

未来时间异常处理：

- 观测可以保存为历史事实，但 `quality.invalid_time=true`、`quality.rejection_reason="future_timestamp"`。
- 不更新 `asset_state_snapshots` 的位置、速度、方向、里程等当前状态。
- `device_state_snapshots.last_seen_at` 仍可用 `received_at` 反映链路活跃。
- 告警是否生成取决于规则类型；设备上报告警应保留事实，但不得用未来时间污染 active alert 的 `last_seen_at`。

## 4. 坐标与质量语义

### 4.1 有效坐标

有效 WGS84 坐标：

```text
-90 <= lat <= 90
-180 <= lng <= 180
lat/lng 不能同时为 0，除非后续明确支持零岛业务场景
```

异常坐标处理：

- 可以保存观测事实，但 position/display_position 不应进入当前快照。
- `quality.invalid_position=true`，并写入 `quality.rejection_reason`。
- 地图当前位置不得跳转到非法坐标或 `(0,0)`。
- 轨迹查询默认可过滤无效点；排障视图可显示质量原因。

### 4.2 质量字段

本版优先复用 `telemetry_observations.quality JSONB`，不新增质量表。建议质量键：

```json
{
  "source": "telemetry_ingest",
  "timestamp_fallback": false,
  "invalid_time": false,
  "invalid_position": false,
  "snapshot_applied": true,
  "rejection_reason": ""
}
```

## 5. 历史、快照与同时间冲突

### 5.1 历史观测

`telemetry_observations` 是事实表，应尽量保存有效解析后的历史观测。旧位置、乱序位置、异常质量位置都可以保存，但质量必须可读。

同设备同 `ts` 的多条不同观测不应因为 `ingest_seq=0` 静默覆盖。后续实现建议：

- 在写入事务内为 `(tenant_id, device_id, ts)` 分配 `ingest_seq`。
- 如发生并发唯一冲突，重试分配下一序号。
- 这不等于精确报文幂等；精确重放仍需协议报文身份、raw hash 或 canonical event id 支持。

本版优先复用现有 `ingest_seq` 字段，不新增列。若实现证明必须新增协议报文幂等键或唯一索引，需补 migration 和契约评审。

### 5.2 资产快照

`asset_state_snapshots` 只代表当前资产状态，不代表完整历史。

更新规则：

```text
允许更新，当且仅当：
  - 坐标和时间质量可用于当前状态；
  - 当前快照为空，或 incoming.ts > snapshot.last_telemetry_at。

incoming.ts < snapshot.last_telemetry_at:
  - 保存历史观测；
  - 不覆盖资产当前状态。

incoming.ts = snapshot.last_telemetry_at:
  - 默认不覆盖资产快照，避免 Redis/事务顺序造成非确定性；
  - 后续如需覆盖，必须有稳定 tie-breaker，并写入契约。
```

建议 SQL 层实现时间保护，避免应用层读改写并发窗口：

```sql
ON CONFLICT (asset_id) DO UPDATE
SET ...
WHERE asset_state_snapshots.last_telemetry_at IS NULL
   OR EXCLUDED.last_telemetry_at > asset_state_snapshots.last_telemetry_at
```

### 5.3 设备状态

`device_state_snapshots.last_seen_at` 反映设备链路活跃，不跟随历史补报回退。

更新规则：

```text
last_seen_at = max(existing.last_seen_at, incoming.received_at)
online_status 可在收到有效上报后置为 online
state_payload 可记录最新质量摘要，但不应因旧 ts 回退关键状态
```

## 6. 告警与事件语义

### 6.1 设备上报告警

设备上报告警来自 `NormalizedTelemetry.Alarms`，属于协议事实。处理要求：

- 每个 alarm hint 可以生成事件事实。
- active / acknowledged alert 可按 fingerprint 聚合。
- 旧报警重放不得把 active alert 的 `last_seen_at` 回退。
- 关闭后的旧报警重放不得重新打开告警；关闭后新的真实报警可生成新 active alert。

### 6.2 事件幂等

当前 `events` 有 `correlation_id` 字段，但没有强唯一约束。v1.88 设计原则：

- 同一协议报文重试不应重复产生同一业务事件。
- 不使用“坐标相同”作为幂等键。
- 不单独依赖会回绕的协议流水号作为永久唯一键。
- 建议使用组合来源形成幂等输入：tenant、protocol、observed identity、message id、sequence no、event timestamp、alarm type、raw hash 或 canonical event id。

如果后续实现只能从当前 `NormalizedTelemetry` 取得有限字段，应在测试中明确幂等能力边界。需要数据库级强约束时，先评审是否对 `events(tenant_id, correlation_id)` 增加唯一索引或在 repository 层查询去重。

### 6.3 Alert 聚合

当前 alert fingerprint 语义保持：

```text
tenant + asset/device + event_type
```

v1.88 不默认引入复杂 dedup window，但应修正旧数据覆盖新状态的问题：

- `last_seen_at` 只允许前进。
- 描述、metadata 和 event_id 只在 incoming.ts 不早于现有 `last_seen_at` 时覆盖关键展示字段。
- `dedup_window_seconds` 暂不作为本版必须启用项；如启用，需单独说明关闭后重放、新事件和持续报警的差异。

## 7. 中断边界

本版明确区分三个结果：

| 阶段 | 成功含义 | 不能证明 |
| --- | --- | --- |
| 协议 ACK | Gateway 收到并按协议回复 | Redis 发布成功、Backend 入库成功、告警持久化成功 |
| Redis 发布 | Gateway 将消息发布到 Pub/Sub | 任一订阅者已消费或已持久化 |
| Backend 入库 | IngestService 成功提交 DB 事务 | AlertEngine 已生成事件/告警 |

Task 4 中断测试必须分别记录：

- 设备发送数量。
- Gateway ACK 数量。
- Redis 发布成功/失败。
- telemetry_observations 入库数量。
- asset/device snapshot 更新数量。
- events / alerts 写入数量。
- 恢复后新消息是否继续正常入库。

现有 Redis Pub/Sub 没有持久重放。本版可以量化故障期损失，但不能宣称已补回，除非另行实现持久交付机制。

## 8. 数据库与契约影响

本设计优先复用现有字段：

- `telemetry_observations.received_at`
- `telemetry_observations.ingest_seq`
- `telemetry_observations.quality`
- `telemetry_observations.raw_message_id`
- `asset_state_snapshots.last_telemetry_at`
- `device_state_snapshots.last_seen_at`
- `events.correlation_id`
- `alert_rules.dedup_window_seconds`

预计后续实现不必立即新增表。可能需要的 migration 由 Task 3 实测后决定：

1. 若 repository 层分配 `ingest_seq` 可稳定保存同时间多观测，则无需 DDL。
2. 若需要数据库级事件幂等，评审 `events(tenant_id, correlation_id)` 条件唯一索引。
3. 若需要显式保存质量拒绝原因并高频查询，再评审是否从 JSONB 列化质量字段。

任何 migration 都必须包含向后兼容策略、回滚影响和隔离数据库验证。

## 9. 实现建议分解

### Task 2: Simulator / 样本能力

- 支持指定位置上报时间。
- 支持重复帧、乱序帧、未来时间、非法坐标。
- 支持同一时间戳多条不同位置。
- 所有场景必须经 Gateway wire protocol，不绕过 Backend 写库。

### Task 3: Repository / Pipeline

- 在 `observationFromNormalizedTelemetry` 中明确 `ts`、`received_at` 和质量字段。
- 为同设备同 `ts` 的不同观测分配 `ingest_seq`。
- 资产快照 SQL 增加 `last_telemetry_at` 前进条件。
- 设备快照使用 `received_at` 推进 `last_seen_at`。
- 坐标或时间异常时写质量原因，不污染当前快照。
- 告警聚合避免旧事件回退 `last_seen_at` 和关键展示字段。

### Task 4: 中断测试

- 使用隔离 Compose project，不破坏用户 `deploy` 栈。
- 分别中断 Backend、Redis、PostgreSQL。
- 记录 ACK、发布、入库、告警、恢复后新消息的计数差异。
- 报告明确哪些数据未恢复，不用重建 seed 掩盖丢失。

## 10. 验收场景

自动测试至少覆盖：

1. T2 后发送 T1：历史保留 T1，资产快照保持 T2。
2. 首条上报资产无快照：可创建快照。
3. 同设备同 `ts` 两条不同位置：历史保留两条或明确记录无法保留的限制；不得静默误称幂等。
4. 非法经纬度：观测带质量原因，地图不跳转。
5. 未来时间超过容差：观测带质量原因，不污染当前快照。
6. 设备上报告警重放：active alert 数量不无故增加，event 幂等能力边界清晰。
7. 跨租户/组织：telemetry、snapshots、events、alerts 不越权。
8. Backend/Redis/PostgreSQL 中断：ACK、发布、入库和告警结果分别可见。

## 11. 待主线确认

- `ingest_seq` 是否采用 repository 内分配和唯一冲突重试作为 v1.88 最小方案。
- 未来时间容差是否采用 5 分钟。
- `(0,0)` 是否默认视为无效位置。
- event 幂等是否在本版使用 `correlation_id` 应用层去重，还是增加数据库唯一索引。
- alert `dedup_window_seconds` 是否留待后续版本启用。
