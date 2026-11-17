# v1.89 Task 5 组合业务验证交接

**日期:** 2026-11-17  
**基线:** `320ccc3`  
**Compose project:** `openfms-v189-sustained`

## 验证结果

- 隔离 Simulator Console smoke 通过，JT/T 808 定位消息和 `0x8001` ACK 均出现。
- 持续上报期间执行 `send-location` 单次定位，Console 返回成功。
- 执行 `settings` 将上报间隔改为 4 秒并关闭点火，Console 状态反映新参数。
- 执行 `trigger-alert` 触发 overspeed；Backend `events` 写入事件，`/api/alerts?limit=20` 返回 active overspeed 告警。
- 通过隔离 Backend API 查询资产轨迹，返回 849 个轨迹点。
- 测试结束后停止 Console、Backend、Gateway、Redis 和 Timescale，volume 保留。

## 边界

本次验证证明持续上报期间的命令、轨迹和告警业务链路可用；没有覆盖浏览器人工地图渲染，也没有验证跨进程 Redis 故障窗口。告警业务结果以 Backend API 和数据库事件为准，Console 事件仅作为协议侧证据。
