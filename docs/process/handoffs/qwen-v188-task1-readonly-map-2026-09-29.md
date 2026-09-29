# v1.88 Task 1 只读路径梳理交接

**声明：这不是 v1.88 实现交付证据，只是下一步设计/实现前的只读路径图。**

- 状态：审核通过
- 负责人：Qwen（只读梳理）
- 接收者：主协调者 / 下一步实现者
- 计划与验收标准：见 [v1.88 plan Task 1](../../releases/v1.88/plan.md) — 绘制实际遥测、快照、告警写入顺序；补 `design.md`，定义时间语义、去重键/窗口、同时间冲突、未来时间容差、旧报警处理
- 基线提交：`9283e83`（main, ahead of origin/main 1 commit）
- 分支与持久 worktree：当前分支为 main；持久 worktree 为 `/Users/honsen/works/openfms-v2`；本任务未创建独立专项 worktree
- 审核目标提交：不适用（无代码变更）
- 审核目标：确认本文件记录的代码路径与事实准确，推断标注清晰，为后续 design.md 和实现提供可靠基础

## 只读梳理范围

v1.88 plan 列出的主战场路径，逐一确认存在性与核心逻辑：

| 路径 | 存在 | 说明 |
| --- | --- | --- |
| `internal/service/telemetry/` | ✅ | `ingest.go`、`diagnostic_ingest.go`、`ingest_test.go` |
| `internal/service/repository/telemetry.go` | ✅ | 含 `TelemetryRepository` 接口与 `pgTelemetryRepository` 实现 |
| 告警相关 service | ✅ | `internal/service/alert/`（`engine.go`、`rules.go`、`types.go`、`alert_test.go`） |
| `internal/core/protocol/` | ✅ | `types.go`、`codec.go`、`registry.go`、`session.go` |
| `internal/infra/redis/` | ✅ | `client.go`、`credential_integration_test.go` |
| `internal/gateway/server/` | ✅ | `server.go`、`server_test.go` |
| `internal/simulator/` | ✅ | `engine/`、`jtt808client/`、`config/`、`consoleapi/`、`credentialfile/`、`runtime/` |
| `scripts/` | ✅ | 含 `test-go.sh`、多个 smoke 脚本和验证脚本 |

额外确认相关路径：
- `internal/gateway/codec/jtt808/codec.go` — JT/T 808 编解码与位置报告解析
- `internal/gateway/codec/jtt1078/`、`internal/gateway/codec/teltonikafmb/` — 其他协议 codec
- `internal/gateway/session/manager.go` — 会话管理
- `internal/core/ingestiondiag/event.go` — 诊断事件定义
- `migrations/000011_binding_state.up.sql` — `asset_state_snapshots` 与 `device_state_snapshots` 建表
- `migrations/000012_telemetry_observations.up.sql` — `telemetry_observations` 建表
- `migrations/000013_events_alerts.up.sql` — `events` 与 `alerts` 建表

## 发现的主要代码路径

### 1. 端到端数据流：设备 → Gateway → Redis Pub/Sub → Backend

```
设备 TCP 连接
  → internal/gateway/server/server.go handleConnection()
    → Codec.Decode() 解帧
    → Codec.EncodeAck() 写 ACK（先于发布）
    → Codec.Normalize() 产出 NormalizedTelemetry / []AlarmEvent
    → Server.publish()
      → redis.Client.PublishTelemetry()   → channel "telemetry:<deviceID>"
      → redis.Client.PublishAlarm()       → channel "alerts:<tenantID>"
      → redis.Client.PublishDeviceStatus() → channel "device:status"
      → redis.Client.PublishIngestionDiagnostic() → channel "ingestion:diag"
```

**关键顺序事实：**
- ACK 在 `publish()` 之前写入 TCP（`server.go` handleConnection 循环中 EncodeAck → conn.Write → publish）
- `publish()` 中遥测与告警在同一函数调用，遥测先发布、告警紧随；但 `PublishTelemetry` 和 `PublishAlarm` 是独立的 Redis PUBLISH 命令，非原子
- Gateway publish 使用 3 秒超时 context，发布失败只记日志不重试

### 2. 遥测入库路径：Redis → IngestService → Repository

```
redis "telemetry:<deviceID>" 消息
  → internal/service/telemetry/ingest.go IngestService.handleMessage()
    → json.Unmarshal → protocol.NormalizedTelemetry
    → normalizeDeviceID()（可选，依赖 deviceResolver）
    → repository.TelemetryRepository.Insert() → InsertWithTenant()
      → observationFromNormalizedTelemetry()
        → resolveTelemetryDeviceWithIdentity() 解析设备身份
        → 填充 Ts（tel.Timestamp；零值 fallback time.Now()）
        → 填充 ReceivedAt（tel.ReceivedAt；零值 fallback time.Now()）
        → populateObservationContext() 查询 org_id / asset binding
      → InsertObservation() 事务内执行：
        ① INSERT telemetry_observations ON CONFLICT (tenant_id, device_id, ts, ingest_seq) DO UPDATE
        ② INSERT asset_state_snapshots ON CONFLICT (asset_id) DO UPDATE  — 仅当 assetID != nil
        ③ INSERT device_state_snapshots ON CONFLICT (device_id) DO UPDATE
        ④ COMMIT
```

**关键顺序事实：**
- ①②③ 在同一数据库事务内，按顺序执行；任一失败则全部回滚
- `asset_state_snapshots` 的 `ON CONFLICT (asset_id) DO UPDATE` 没有时间条件：**无论 `last_telemetry_at` 新旧，都会被覆盖**
- `device_state_snapshots` 的 `ON CONFLICT (device_id) DO UPDATE` 同样没有时间保护
- `IngestSeq` 在 `observationFromNormalizedTelemetry()` 中从未赋值，Go 零值为 0；**同设备同时间戳的所有观测 ingest_seq 均为 0**，UNIQUE 约束 `(tenant_id, device_id, ts, ingest_seq)` 退化为同设备同时间戳仅保留一条

### 3. 告警产生路径：Redis → AlertEngine → DB + Redis

```
redis "telemetry:<deviceID>" 消息
  → internal/service/alert/engine.go Engine.handleTelemetry()
    → json.Unmarshal → protocol.NormalizedTelemetry
    → 遍历 rules:
      - TerminalAlarmRule.EvaluateMany() — 从 tel.Alarms 字段提取设备上报告警
      - OverspeedRule.Evaluate() — 速度阈值
      - GeofenceRule.Evaluate() — 围栏进出
      - OfflineRule.Evaluate() — 不处理遥测，仅在 EvaluateOffline 时触发
    → prepareAlertContext() 填充 DeviceID / Timestamp / TenantID / 位置等
    → resolveBusinessContext() 解析 tenant / device identity / asset binding
    → persistAndPublish():
      ① eventRepo.Create() → INSERT events
      ② alertRepo.Create() → INSERT alerts（含 fingerprint 去重：同 fingerprint + status=active/acknowledged → UPDATE 而非新建）
      ③ rdb.Publish() → channel "alerts:<tenantID>"
```

**关键顺序事实：**
- AlertEngine 与 IngestService **独立订阅同一 Redis channel `telemetry:*`**，无执行顺序保证
- 告警持久化失败（event 或 alert）只记日志，不影响后续步骤；event 失败后 alert 的 `event_id` 为 nil
- 告警 fingerprint 格式：`<tenantID>:<assetID|deviceID>:<eventType>` — **没有时间窗口去重**，仅按 fingerprint + status 合并
- 设备上报的告警（`tel.Alarms`）经 `TerminalAlarmRule` 处理，同一条遥测的多个告警各自独立生成；**同一 NormalizedTelemetry 重复消费会重复生成告警**，但 repository `alertRepo.Create()` 按 active/acknowledged fingerprint 合并（UPDATE 而非新建）；`eventRepo.Create()` 无此去重，event 可能重复创建，需后续实测确认

### 4. 协议层时间语义

**JT/T 808 codec** (`internal/gateway/codec/jtt808/codec.go`)：
- `parseLocationReport()` 从帧体 BCD 时间戳解析 `ts`，赋给 `NormalizedTelemetry.Timestamp`
- `NormalizedTelemetry.ReceivedAt` 在 codec 中赋为 `time.Now()`
- `Frame.ReceivedAt` 在 `Decode()` 中赋为 `time.Now()`
- 告警标志 `alarmFlag` 按 JT/T 808 bit 位解析为 `[]protocol.AlarmEvent`

**推断：** 代码会验证 BCD 字节格式和日历日期（`parseBCDTime` 检查 nibble 范围和 `time.Date` 回算），但未见未来时间容差或业务可信时间检查。异常 BCD 直接返回 parse error 整帧丢弃。

### 5. 快照更新无时间保护（核心缺口）

`asset_state_snapshots` upsert 逻辑（`telemetry.go` InsertObservation）：
- `ON CONFLICT (asset_id) DO UPDATE` 无条件覆盖 `last_telemetry_at`、`last_position`、`speed` 等全部字段
- `last_telemetry_at` 直接取 `observation.Ts`，不与当前值比较
- **推断：** 乱序到达的旧位置会覆盖较新的资产快照，这是 v1.88 plan 指出的 "快照 upsert 缺少上报时间新旧条件" 的具体代码位置

`device_state_snapshots` upsert 同理：`last_seen_at` 无条件取 `observation.Ts`。

### 6. IngestSeq 零值问题

- `TelemetryObservation.IngestSeq` 类型为 `int`，Go 默认零值 0
- `observationFromNormalizedTelemetry()` 未对 `IngestSeq` 赋值
- UNIQUE 索引 `uq_telemetry_observations_device_ts_seq` 为 `(tenant_id, device_id, ts, ingest_seq)`
- **推断：** 同设备同时间戳多条观测（例如同一秒内多帧位置）会冲突，`ON CONFLICT DO UPDATE` 导致只保留最后入库的一条，且 ingest_seq 永远为 0

### 7. 模拟器侧

`internal/simulator/jtt808client/client.go`：
- `SendLocation()` 使用 `time.Now().UTC()` 作为位置报告时间，不支持发送历史位置或指定时间
- `alarmFlag()` 按 alarm 名称映射为 JT/T 808 bit 位
- 无乱序帧、重复帧、未来时间的测试能力

`internal/simulator/engine/engine.go`：
- 循环执行场景，每设备并发执行；无帧间延迟控制（由 config Runtime 控制 cycle delay）

## 需要主协调者进一步确认的问题

1. **IngestSeq 设计意图**：当前代码中 IngestSeq 始终为 0，UNIQUE 索引形同虚设。这是遗留缺陷还是有意简化？v1.88 是否需要引入真正的 ingest 序号？
2. **快照时间保护策略**：`asset_state_snapshots` 和 `device_state_snapshots` 的 upsert 需要在 SQL 层加 `WHERE` 条件（如 `AND EXCLUDED.last_telemetry_at > asset_state_snapshots.last_telemetry_at`），还是在应用层做读取比较？前者更原子但需修改 SQL；后者有并发窗口。
3. **告警去重窗口**：当前 fingerprint 去重只在 `status IN ('active', 'acknowledged')` 范围内合并，无时间窗口。v1.88 是否需要加 dedup window（如 AlertRule.DedupWindowSeconds 字段已存在但未被使用）？
4. **同时间冲突规则**：当两条遥测的 `ts` 完全相同时，`ON CONFLICT DO UPDATE` 会用后者覆盖前者，但"后者"的顺序取决于 Redis Pub/Sub 消费顺序和事务提交时序，不确定。是否需要在 conflict 处理中加入确定性规则？
5. **异常坐标处理**：`NormalizedTelemetry.Latitude/Longitude` 无合法性验证（如 0,0 或超出范围），异常坐标直接写入观测和快照。是否在 codec 层或 repository 层加质量判定？
6. **未来时间容差**：当前无任何代码检查 `ts` 是否远在未来。是否需要定义容差（如 > N 秒视为无效）？
7. **TerminalAlarmRule 与设备上报告警**：同一条遥测被 IngestService 和 AlertEngine 各消费一次，设备告警由 AlertEngine 单独写入 alerts 表。如果 AlertEngine 消费失败，遥测已入库但告警丢失。此行为是否可接受？

## Docker / 数据影响

- 本次只读梳理未运行 Docker、未启动容器、未执行测试
- 本次只读梳理未实施 DDL；若后续设计决定调整 ingest_seq、质量字段或快照策略，可能需要 migration/契约评审
- 修改 `asset_state_snapshots` upsert 条件属非破坏性变更，可向后兼容；但需测试已有数据的迁移安全性

## 已知限制

- 未读取 `internal/gateway/codec/jtt1078/` 和 `internal/gateway/codec/teltonikafmb/` 的完整 Normalize 逻辑，仅确认文件存在
- 未检查 `internal/service/repository/telemetry_test.go` 的测试覆盖范围
- 未验证 Redis Pub/Sub 在连接断开后的行为（v1.88 Task 4 范围）
- IngestSeq 的赋值逻辑可能有其他入口（如 API 层或迁移脚本中的默认值 0），仅确认 `observationFromNormalizedTelemetry` 中未赋值

## 工作区状态

- 当前分支：main，ahead of origin/main 1 commit（`9283e83`）
- 实现者交付时工作区不干净，新增本 handoff 文件未跟踪
- 无独立 worktree（本任务在主仓库目录完成只读梳理）

## 下一步及所需授权

1. **主协调者审阅本文件**：确认事实与推断的准确性，回答"需要确认的问题"
2. **编写 `design.md`**：基于本路径图，在 `docs/releases/v1.88/` 下撰写设计文档，定义时间语义、去重键/窗口、同时间冲突、未来时间容差、旧报警处理
3. **确认 IngestSeq 方案**：决定是保持 0 值并在文档中声明"同设备同时间戳仅保留一条"，还是引入真正序号
4. **确认快照时间保护方案**：决定 SQL 层 vs 应用层策略
5. **确认告警去重窗口是否启用**：`alert_rules.dedup_window_seconds` 字段已存在但未使用
6. **后续实现需独立 worktree**：按 AGENTS.md 和 multi-agent-handoff 协议执行

## 审核修订记录

根据主协调者抽样核对，修订以下 6 处表述：

1. **分支与持久 worktree**：原文"无"不准确；改为"当前分支为 main；持久 worktree 为 `/Users/honsen/works/openfms-v2`；本任务未创建独立专项 worktree"
2. **工作区状态**：原文"无未提交改动"不准确；新增的 handoff 文件本身即为未跟踪文件；改为"实现者交付时工作区不干净，新增本 handoff 文件未跟踪"
3. **DDL 变更判断**：原文"确认 v1.88 plan 中 Task 1 不涉及 DDL 变更"过早；改为"本次只读梳理未实施 DDL；若后续设计决定调整 ingest_seq、质量字段或快照策略，可能需要 migration/契约评审"
4. **BCD 时间验证**：原文"当前 codec 对 BCD 时间没有有效性验证"不精确；改为"代码会验证 BCD 字节格式和日历日期，但未见未来时间容差或业务可信时间检查"
5. **告警重复消费**：补充限定 — `alertRepo.Create()` 按 fingerprint 合并，但 `eventRepo.Create()` 无此去重，event 可能重复创建，需后续实测确认
6. 本段审核修订记录为新增

## 主协调者审核结论

审核通过。Qwen 按只读范围完成 v1.88 Task 1 代码路径梳理，并根据反馈修正了 worktree、工作区、DDL、BCD 时间验证和告警重复消费等边界表述。该文件可作为后续 `docs/releases/v1.88/design.md` 的输入之一，但仍不是 v1.88 实现、测试或人工验收证据。
