# v1.88 数据链路代码基线核查

**状态:** 开发前核查，尚未执行本版故障复现  
**日期:** 2026-09-10  
**基线:** v1.86 代码，`88e6b61`  
**目的:** 为已批准的 v1.88 Task 1 提供可定位的依据；正式实现前应复核 v1.87 合并后的代码。

## 1. 当前实际链路

```mermaid
flowchart LR
    T[模拟终端] --> G[Gateway 解码与归一化]
    G --> A[协议 ACK]
    G --> R[Redis telemetry 发布]
    R --> I[遥测订阅器]
    R --> E[告警引擎]
    R --> W[WebSocket 推送]
    I --> DB[遥测历史与状态快照事务]
    E --> EV[事件写入]
    E --> AL[告警写入]
    E --> N[告警实时发布]
```

三个订阅器独立运行。因此地图实时消息、告警出现、历史入库不能互相替代验收。ACK 更不能当作持久化成功证据。

## 2. 代码证据与测试需求

| 位置 | 静态核查结果 | v1.88 应验证的情形 |
| --- | --- | --- |
| `internal/gateway/server/server.go` | ACK 在 Normalize 和发布之前执行 | ACK 成功而归一化失败或发布失败，诊断与计数能否区分 |
| `internal/service/telemetry/ingest.go` | 写库失败记录错误后返回；订阅与告警独立 | DB 中断后新数据恢复情况，中断数据是否丢失 |
| `internal/service/repository/telemetry.go` | asset/device 快照 upsert 未限制时间新旧 | T2 后到 T1、并发乱序、首条无快照资产 |
| 同上 | `IngestSeq` 在 NormalizedTelemetry 转换路径中未赋值，默认 0 | 同设备同秒不同有效报文是否覆盖历史；不能简单把现有冲突键称为报文幂等键 |
| 同上 | 缺失 Timestamp 会改为当前时间；设备 last_seen_at 使用 observation.Ts | 历史补报、未来时间、缺失时间如何影响在线与最新位置 |
| `internal/service/alert/engine.go` | 先写事件，再写告警；事件写入失败后仍继续；发布独立于两次写入结果 | 部分写入失败时是否出现有推送无持久告警或重复事件 |
| `internal/service/repository/alert.go` | 活跃 fingerprint 聚合与精确报文去重不同；先查后写；last_seen_at 直接赋值 | 重放报文、并发事件、旧报警覆盖新描述/时间、关闭后重放 |
| `internal/service/ws/hub.go` | 直接订阅 telemetry 与 alerts | 乱序实时消息是否绕过数据库保护而回退地图位置 |

静态核查说明存在待验证路径，不代表这些场景已执行或已修复。v1.88 应保存故障前后的独立计数与结果。

## 3. 实现约束

- 快照 SQL 修复必须与实时地图消费语义一起验收，不能只看数据库最后值。
- 精确报文重试、持续报警聚合、关闭后的新事件是不同语义，不能用同一 fingerprint 粗略替代。
- 需定义规范化事件中报文身份/流水号的传播；不同协议、流水号回绕、同秒多报文不能误合并。
- 不能为了对账通过让模拟器写 DB/Redis，或让 smoke 重建 seed 掩盖失败。
- 核查得到的跨层变更先写入设计，再改代码；如需要持久交付机制，按照路线图单独主线评估。

本文件由主线预先整理。v1.88 尚未进入实现阶段，不改变 v1.87 的范围。
