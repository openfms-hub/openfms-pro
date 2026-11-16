# v1.89 Task 1 隔离运行基础交接

**日期:** 2026-11-16  
**基线:** `67d672b`  
**专项 worktree:** `v189-sustained-runtime`

## 已确定的隔离边界

- Compose project 使用 `openfms-v189-*` 命名，不复用用户 `deploy` project。
- PostgreSQL 和 Simulator credentials 使用专项命名卷；正常验收只停止服务，不执行 `down -v`。
- Simulator 只通过 Gateway wire protocol 发送，计数来自 Simulator 日志、Gateway 日志、接入诊断和 PostgreSQL 查询。
- 每次报告记录提交、镜像、设备数、时长、定位间隔、主机/OrbStack 资源和故障窗口。

## 运行矩阵

| 等级 | 设备数 | 定位间隔 | 时长 | 目的 |
| --- | ---: | ---: | ---: | --- |
| 校准 | 1 | 5 秒 | 10 分钟 | 连通、发送/入库计数和资源基线 |
| 并发 | 10 | 5 秒 | 30 分钟 | 并发上报与查询/命令组合 |
| 上限探索 | 50 | 5 秒 | 2 小时 | 当前 Console 上限内的趋势观察 |

矩阵属于待执行目标。缩短时长或减少设备数只能作为降级实测，不能标记为原矩阵通过。

## 当前结果

已实现 `scripts/smoke-v189-sustained.sh` 和单设备配置 `deploy/simulator/v189-calibration.yaml`。30 秒校准实测通过：发送 7 条、数据库持久化增加 7 条；运行结束后 Simulator 容器停止并清理。该结果只证明校准脚本和单设备短时链路可用，不代表 10 台/30 分钟或 50 台/2 小时矩阵通过。
