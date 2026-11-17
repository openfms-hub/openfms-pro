# v1.89 Task 2 持续运行交接

**日期:** 2026-11-17  
**基线:** `05c99fa` 加本次测试夹具变更  
**Compose project:** `openfms-v189-sustained`  
**数据库 volume:** `openfms-v189-sustained_pg_data`（已保留）

## 正式矩阵

| 项目 | 结果 |
| --- | --- |
| 设备数 | 10 |
| 协议 | JT/T 808 |
| 定位间隔 | 5 秒 |
| 目标时长 | 30 分钟 |
| 实际时长 | 1800 秒 |
| 开始时间 | `2026-11-17T11:46:18Z` |
| Simulator 发送 | 3910 |
| PostgreSQL 持久化增量 | 3910 |
| 每台设备持久化 | 404（10 台一致） |
| 失败/差额 | 0 / 0 |

设备身份为 `13999990001` 至 `13999990010`，通过 `scripts/seed-v189-sustained.sql` 在隔离数据库中预置为 verified 身份和 auxiliary tracker 绑定。Simulator 仍只通过 Gateway JT/T 808 wire protocol 发送，没有直接写业务数据库或 Redis。

## 资源与恢复

结束采样：Gateway `2.36% CPU / 10.31 MiB`，Backend `0.25% / 18.11 MiB`，Timescale `0.02% / 72.22 MiB`，Redis `1.07% / 5.95 MiB`。四个服务在运行期间均保持 healthy；结束后已执行 `docker compose stop`，没有删除 volume。

首次运行因身份未预置，Backend 按治理规则将 10 台设备视为 unknown，数据库增量为 0；补充隔离种子后，60 秒复核为发送 130、入库 130，随后正式矩阵通过。该失败窗口保留为夹具缺口记录，不计入正式矩阵差额。

`device_sessions` 没有记录本次运行会话，因此连接释放证据来自 Gateway 的 device disconnected / connection ended 日志和容器停止结果；后续 Task 3 应补充会话计数或明确其持久化边界。

## 限制

- 该结果是本机隔离 Docker 环境的工程验收证据，不外推生产容量。
- 当前只完成 10 台/30 分钟矩阵；50 台/2 小时仍未执行。
- 资源为结束时采样，尚未形成完整时间序列。
