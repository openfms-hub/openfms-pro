# v1.89 Task 3 Gateway/Pipeline 恢复交接

**日期:** 2026-11-17  
**基线:** `987d528`  
**Compose project:** `openfms-v189-sustained`

## 验证结果

在 10 台 JT/T 808 设备持续上报期间执行一次 Gateway 容器重启。重启前连接已建立；Gateway 重启造成连接结束，模拟器随后重新连接，日志确认 10 台设备全部出现新的 `device connected` 事件。重启后服务保持 healthy，Backend、Redis、Timescale 没有被重启。

测试窗口数据库写入 250 条 `telemetry_observations`，时间范围为 `2026-11-17T12:38:32Z` 至 `2026-11-17T12:40:24Z`。Gateway 重启窗口没有发现 panic、fatal 或持续错误。模拟器结束时出现 10 条 `device_failed ... context canceled`，发生在主动停止容器之后，归类为正常收尾信号。

结束采样：Gateway `0.00% CPU / 7.85 MiB`，Backend `0.14% / 13.39 MiB`，Timescale `0.03% / 92.39 MiB`，Redis `1.12% / 5.48 MiB`。隔离服务随后已停止，`openfms-v189-sustained_pg_data` 保留。

## 结论与限制

- Gateway 单次重启后的 JT/T 808 接入恢复通过，10/10 设备重新连接。
- 本次是短时恢复演练，不代表长时间资源稳定性或生产容量。
- `device_sessions` 仍未提供本次连接的持久化记录；连接释放证据来自 Gateway 连接结束日志、模拟器停止和容器状态。
- 资源目前为采样点，Task 3 后续若要形成趋势结论，需要重复采样或增加脚本化采集。
