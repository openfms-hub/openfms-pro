# Product Runtime v1.79 状态

**状态:** 已验收，已合并 main，已推送远程
**主题:** 真实设备联调可观测性
**范围:** Gateway / Simulator / Backend ingestion diagnostics / Web 最小观察入口 / Docker 验证

## 完成内容

- 新增版本化接入诊断事件契约和 Redis `ingestion:diagnostics` 通道。
- Gateway 为已识别连接生成 `connection_id`，记录协议、远端地址、身份候选、协议消息、断开和错误阶段。
- TCP 健康检查等未识别短连接仅输出 DEBUG 日志，避免污染默认 INFO 日志。
- Gateway 在设备 ACK 后发布协议诊断事件，接入诊断不阻塞协议应答。
- 会话 `LastSeen` 随协议帧更新；旧会话被替换后断开不会覆盖新会话状态。
- 新增 `ingestion_link_snapshots` 持久化快照，覆盖：
  - 最近连接 / 断开。
  - 最近协议消息。
  - 最近 Gateway telemetry 发布。
  - 最近 Backend telemetry 入库。
  - 最近远端地址。
  - 最近错误阶段和受限长度摘要。
- Backend 新增诊断事件消费者；只有 telemetry repository 写入成功后才记录 `last_telemetry_written_at`。
- 正式设备和 Unknown Device 均可通过协议身份关联诊断快照。
- `/api/ingestion-diagnostics` 和现有 Web 诊断抽屉增加上述字段，未新增复杂页面。
- Simulator 日志增加虚拟终端 ID、目标地址、上报间隔、消息类型和设备级完成/失败事件。

## 安全边界

- 不保存完整原始协议报文。
- 不记录认证 token、协议密钥或下行命令敏感内容。
- 错误摘要、远端地址、连接 ID 和身份字段在生产端与持久化端均限制长度。
- 握手前尚无身份的连接只通过 Gateway `connection_id` 日志排查，不写入设备诊断快照。

## 验证记录

- Docker 定向 Go 测试：Gateway、Session、Telemetry、Repository、Handler、Backend、Simulator 通过。
- 隔离 TimescaleDB 应用全部迁移，`schema_migrations` 版本为 `42`。
- Repository 集成测试验证连接、协议消息、Gateway 发布、telemetry 入库、错误和断开快照。
- Docker 全量 Go 回归：`./scripts/test-go.sh -count=1` 通过。
- Web 定向测试：`IngestionDiagnostics` 3 项通过。
- Web 全量测试：51 个测试文件、408 项测试通过。
- Web 生产构建通过。
- 隔离 Compose demo 中 Gateway、Backend、Simulator、Redis、TimescaleDB 均健康启动。
- Simulator 日志实际包含终端 ID、目标、间隔和 `message_type` / `message_id`。
- Gateway 日志实际包含 `connection_id`、协议身份和远端地址。
- 正式设备 `13800001002` 的诊断 API 返回全部四个阶段时间和远端地址。
- Unknown Device `13999990001` 的诊断 API 同样返回连接、协议、Gateway 发布和 Backend 入库时间。

## 已知边界

- JT/T 1078 当前仅验证控制信令和 RTP 传输边界，不代表已形成媒体对象或播放链路。
- Redis Pub/Sub 仍是实时事件通道；Backend 停止期间的 Gateway 阶段事件不会补发，Gateway 结构化日志是该场景的排障依据。
- Web 仅作为诊断快照观察入口，未引入复杂时间线、指标系统或新的消息中间件。
