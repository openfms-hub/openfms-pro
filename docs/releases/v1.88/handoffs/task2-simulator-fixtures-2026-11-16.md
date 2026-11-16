# v1.88 Task 2 Simulator Fixtures Handoff

**日期:** 2026-11-16  
**分支:** `codex/v1.88-simulator-fixtures`

## 已完成

- `simulatorconfig.Point` 支持可选 `timestamp`，YAML route 可直接指定设备上报时间。
- CSV route 解析会把 RFC3339 时间写入点；时间格式错误的行仍计入 invalid rows。
- CSV 中可解析但越界的坐标会保留并经协议发送，交由 Gateway/Repository 写入质量标记；数值无法解析的行仍跳过。
- JT/T 808、Teltonika AVL 和内部 JT/T 808 client 都使用点上的时间；缺失时间时继续 fallback 到当前 UTC 时间。
- 新增样本 `deploy/simulator/routes/v188-telemetry-correctness.csv`，覆盖乱序、同时间戳多位置、未来时间和非法纬度。

## 验证

Docker Go 验证通过：

```text
go test ./internal/simulator/... ./cmd/simulator
```

覆盖 YAML/CSV 解析、时间透传、route manager 和协议 client 现有回归。

## 尚未完成

- 尚未通过真实 Gateway wire path 验证 ACK、Redis 发布和 Repository 质量字段。
- 尚未完成 v1.88 Task 4 中断与恢复测试。
- 本分支尚未合并 main 或推送远程。
