# v1.88 Task 4 中断边界验证报告

**日期:** 2026-11-16  
**Compose project:** `openfms-v188-task4`  
**Compose 文件:** `test/compose.lifecycle-review.yml`  
**数据卷:** `openfms-v188-task4_pg_data`（未删除）

## 测试方法

- 使用独立 Compose project，未操作用户 `deploy` 栈。
- 每个场景运行同一条 JT/T 808 路线，共 10 个位置点，间隔 2 秒。
- Simulator 只有在收到 Gateway ACK 后才记录 `event=telemetry_sent`，因此该日志可作为 ACK 成功计数。
- PostgreSQL 以 `telemetry_observations` 行数作为持久化计数。
- `ingestion_link_snapshots` 用于核对最后协议报文、Gateway 发布、Telemetry 写入和错误阶段。
- 故障期间不重放、不重建 seed；恢复后只观察新消息是否继续入库。

## 结果

基线运行 10 点成功，观测从 13 增至 23。

| 中断对象 | 故障操作 | ACK/发送 | 观测增加 | 估计未持久化 | 恢复表现 |
| --- | --- | ---: | ---: | ---: | --- |
| Backend | 停止 5 秒后启动 | 10 | 7 | 3 | Backend 恢复后新消息继续入库 |
| Redis | 停止 5 秒后启动 | 10 | 8 | 2 | Gateway 日志出现 `publish telemetry failed`；恢复后新消息继续入库 |
| PostgreSQL | 停止 5 秒，恢复后重启 Backend | 10 | 7 | 3 | Backend 日志出现 `failed to persist telemetry`；恢复后新消息继续入库 |

最终隔离数据库观测总数为 45。中断期间的消息没有持久重放，未持久化数量是本轮故障窗口内的差额，不代表协议发送失败。

## 诊断证据

- Backend 中断：Gateway 仍能接收并 ACK，Redis 已发布的消息在 Backend 未订阅期间丢失。
- Redis 中断：Gateway 出现 `publish telemetry failed`，ACK 仍可能先于发布失败返回。
- PostgreSQL 中断：Backend 出现 `failed to persist telemetry`，同时告警和 ingestion diagnostic 写入也失败；Redis 消息不会等待数据库恢复后自动补回。
- 每个场景结束后 `ingestion_link_snapshots` 均能记录最新连接、协议报文、Gateway 发布和最后 Telemetry 写入时间。

## 结论与后续

- 当前链路是 best-effort：ACK、Redis 发布、Backend 入库和告警持久化可独立成功或失败。
- 三种中断均满足“恢复后新消息继续正常入库”，但故障窗口内数据不会自动补回。
- Task 4 已完成验证；Task 5 需要决定是否为故障窗口引入持久交付或重试机制，不能把当前链路宣称为至少一次持久交付。
- 本报告没有修改消息架构，也没有删除任何数据库或 Docker volume。
