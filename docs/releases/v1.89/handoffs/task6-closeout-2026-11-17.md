# v1.89 Task 6 收口交接

**日期:** 2026-11-17  
**提交:** `320ccc3` 至本次收口提交

## 收口内容

- 根目录 `VERSION` 更新为 `v1.89`。
- `deploy/docker-compose.yml` 的 Simulator Console 默认构建版本更新为 `v1.89`。
- Simulator Console Docker 镜像已在隔离环境构建成功，构建参数注入 `-X main.buildVersion=v1.89`。
- 隔离 Compose 配置校验通过；所有持续运行和恢复验证均使用独立 project 与 volume。

## 当前验收边界

Task 1-5 已有独立交接记录。10 台/30 分钟持续运行、Gateway 单次重启恢复、Timescale pre/post restore、Console 命令/轨迹/告警链路均有本机证据。50 台/2 小时矩阵、Redis 故障窗口恢复和浏览器人工地图验收仍未执行，不能外推为生产容量或完整灾备结论。
