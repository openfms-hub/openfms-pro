# OpenFMS v1.90 状态

**状态:** 自动化验证、隔离长测、共享 deploy 栈更新与交付门禁已完成（VERSION=v1.90）；**浏览器验收已由 WorkBuddy/ego-browser 自动化执行，结论“部分通过”：5 项失败、1 项阻塞，原因待查；2026-12-03 隔离栈复验 6 个失败项均记为通过（部分仅验到 API），12.3 仍阻塞，`deploy` 栈已于 2026-12-03 重建并复验（见“2026-12-03 deploy 栈重建与浏览器复验”），15.1 暂定为产品缺陷（已修复，待 deploy 重建后复验）、12.3 暂定为可接受，v1.90 仍不宣称验收通过**
**更新日期:** 2026-12-03
**已提交基线:** 以 `git log` 为准（Task 5/6 已合并到 main；VERSION 已提升为 v1.90，是否推送见下方记录）
**最新交接:** [重试决策](handoffs/retry-decision-2026-11-26.md) / [故障矩阵](handoffs/fault-matrix-2026-11-26.md) / [smoke 审计](handoffs/smoke-audit-2026-11-26.md)

## 当前结论

- v1.89 已合并并推送：持续运行、Gateway 恢复、数据库恢复和组合业务链路有部分隔离证据，原计划矩阵未全部完成。
- v1.89 遗留的 50 台/2 小时、Redis 故障窗口和浏览器人工验收，列入 v1.90 的优先验收范围。
- v1.88 已将持久交付/重试机制列为独立架构任务；v1.90 先测量再决策，不预先承诺新消息基础设施。

## 任务状态

| 任务 | 状态 | 证据 |
| --- | --- | --- |
| Task 1 交付状态与故障矩阵设计 | 设计草案完成，待审核 | [design.md](design.md)；已完成代码路径核对，尚未执行故障注入 |
| Task 2 隔离脚本与长时参数 | 短时基线与 Redis 重启校准通过；身份隔离与严格计数已修复，待扩展矩阵 | [Task 2 交接](handoffs/task2-interruption-calibration-2026-11-17.md)、[smoke 审计](handoffs/smoke-audit-2026-11-26.md)、`scripts/smoke-v190-interruption.sh` |
| Task 3 中断与恢复实测 | **短窗正式矩阵 7/7 PASS**（1 台/20s）；跨组件叠加与更长窗口待扩展 | [故障矩阵](handoffs/fault-matrix-2026-11-26.md)、[Task 3 交接](handoffs/task3-interruption-calibration-2026-11-17.md) |
| Task 4 最小诊断/重试决策与实现 | **诊断探针已合并；持久重试 no-go（证据不足）** | [重试决策](handoffs/retry-decision-2026-11-26.md)、提交 `0bf1840` |
| Task 5 50 台/2 小时长时运行 | **长测与重复短测通过；已本地合并（`b5c1034`，未推送），待主线人工审核** | [Task 5 交接](handoffs/task5-long-run-2026-11-26.md)；正式 7200s `sent_unique=78100`、`db_delta=78100`、`gap=0`；publish `78100/78100`；结束后 Gateway 连接归零；重复短测 `250/250` gap=0。限制：镜像实际 PGDATA 为 `/home/postgres/pgdata/data`，继承 Compose 卷挂载 `/var/lib/postgresql/data` 未承载本次数据，持久化卷耐久性未被本次运行证明 |
| Task 6 回归、Docker 与收口 | **自动化回归通过；浏览器验收部分通过（5 失败 / 1 阻塞），收口未完成** | [Task 6 交接](handoffs/task6-regression-closeout-2026-11-27.md)、[浏览器验收清单与结果](manual-acceptance-checklist.md)。自动化：gofmt、`go vet`、全量 Go 测试、web lint、单元测试通过（`9056b09` 修复 Reports 竞态后 10/10 轮 408/408）。浏览器验收（2026-11-28，自动化执行，非真人）：失败 2.2、4.5、9.3、9.4、13.3、15.1，阻塞 12.3；原因均待定，见下方“待查项”。共享 deploy 栈已更新，`check-delivery.sh` 在 `9b2c78d` 通过。2026-12-03 隔离栈复验见“2026-12-03 隔离栈复验”一节 |

## 2026-11-24 测试验证补充

本轮重跑了 Go、Docker、浏览器全部功能验收测试，发现并修复了一个阻塞性问题：

- **JTT808 鉴权失败**：根因为模拟器凭据缓存（Docker volume）中的过期 token，导致 Gateway Redis 重启后模拟器跳过注册直接鉴权失败。上轮已通过清空凭据卷和 Redis 恢复；**代码级 fallback 已合并**（`da1d77c`，提交 `3d49474`）：仅在缓存 token 收到明确鉴权拒绝时清缓存并重连走完整注册→鉴权；网络/读写错误与显式 AuthToken 失败不触发盲目重注册。验证：client `-count=20`、race `-count=10`、全量 `scripts/test-go.sh` 通过；未跑真实 Redis Compose 集成（TCP fake gateway 已覆盖过期 token→拒绝→重注册→缓存刷新）。
- **JTT1078 EOF**：已定位并修复（`01edfe7` 合并）。根因为 JTT808 smoke 与长期 simulator 共用身份 `860000000002`，Gateway 单身份会话替换关闭旧连接；修复为拆出 `jtt808-demo.yaml`，未改 Gateway 会话语义。隔离验证通过，见 [JTT1078 EOF 修复交接](handoffs/jtt1078-eof-fix-2026-11-24.md)。
- **浏览器测试**：已修复并合并（`881edad`，提交 `5b367fc`）。根因为测试选择器/ARIA/fixture 选择未跟上 UI 演进，非产品回归。本轮实测基线为单元 2 失败（非旧交接所记 5 失败）、E2E 12 失败；修复后隔离栈单元 408/408、E2E 77/77，lint 通过。仅改 `web/` 测试文件。
- **Go flaky test**：已修复并合并（`80e1e18`，提交 `8c30d99`）。根因为 `StopReporting` 取消后旧 report goroutine 仍可能取新 session 发送一次定位（race 实证）；修复为 report loop 与 wire 发送路径增加 context 取消检查，测试改事件驱动等待并保留原断言。验证：目标 `-race -count=100`、runtime 包 `-count=20`/`-race -count=10`、全量 `scripts/test-go.sh` 通过。
- **smoke 身份与计数审计**：已修复并合并（`c799d50`，提交 `b2f6dc5`）。专用 identity `990000190001` + seed 绑定 demo device；拒绝共享 `deploy` 项目与重复身份；发送侧去重 vs DB `COUNT(DISTINCT (device_id,ts,ingest_seq))`，仅 gap=0 判 PASS 并输出失败原因。隔离 6s 基线 gap=0 PASS；Redis 故障场景对账跑通（本次缺口落在上报间未制造 gap）；全量 `test-go.sh` 通过。见 [smoke 审计交接](handoffs/smoke-audit-2026-11-26.md)。
- **Task 3 短窗正式故障矩阵**：已合并（`4006019`，提交 `a0b5510`）。7/7 格 gap=0 PASS：基线×2、Redis×2、Backend、Timescale、Gateway 各一次重启；Gateway 重启后观察到重新注册与新连接。独立 Compose 项目与卷，未动 `deploy`。边界：1 台/20s，不覆盖 ACK 前/PubSub/50 台 2 小时/跨故障叠加。见 [故障矩阵交接](handoffs/fault-matrix-2026-11-26.md)。
- **Task 4 最小诊断与重试决策**：已合并（`8874b7f`，提交 `0bf1840`+`ac4a4cf`）。Redis publish 返回 subscriber count；Gateway 结构化 publish attempt/success/failure 日志；smoke 报告增加 publish gap、zero-subscriber、ACK/Backend 诊断字段并按 traffic 窗口截取日志。**决策：诊断 go；持久重试 no-go**（未稳定复现 publish 失败/零订阅者/持久化缺口；无事件 ID/幂等边界前不引入重试或 Kafka/NATS）。验证：定向+全量 Go、镜像构建、基线与 Redis 两格 smoke（`publish_gap=0`、`subscriber_sum=6/12`）。见 [重试决策交接](handoffs/retry-decision-2026-11-26.md)。

详见 [测试验证交接](handoffs/test-verification-2026-11-24.md)。

## 下一步

按顺序推进：1) ~~前置修复~~（已完成）；2) ~~Task 3~~（已完成）；3) ~~Task 4~~（已完成）；4) ~~Task 5~~（已完成并合并）；5) Task 6：自动化回归、版本号、deploy 更新与交付门禁已完成；**浏览器验收已中止（见“2026-11-28 人工验收中止”），失败项已于 2026-12-03 在隔离栈复验（见“2026-12-03 隔离栈复验”），12.3 与 `deploy` 栈完整浏览器验收仍待做；验收造成的演示数据已于 11-28 清理**。

subscriber count ≠ Backend 消费确认；短窗 gap=0 不能证明 ACK 前丢失或 Pub/Sub 完整性。持久重试仅在交接所列触发条件满足时重评。设计草案仍待独立审核。详见 [收敛交接](handoffs/consolidation-2026-11-19.md)。Task 5 在独立栈运行完毕；遗留的 Timescale PGDATA 与 Compose 卷挂载路径不一致问题需单独修复；不提升 VERSION，未推送远程。

## 2026-11-28 补充

- 已推送 `d292eda`（VERSION v1.90）；备份 `deploy` 库后仅重建 frontend/backend/gateway（`--no-deps`，Timescale 未动），`scripts/check-delivery.sh` 通过（`v1.90 d292eda37d84`）。
- **Timescale 卷挂载修复（已完成并迁移）**：根因为 `PGDATA=/home/postgres/pgdata/data` 与旧卷挂载 `/var/lib/postgresql/data` 不一致，数据曾只在容器可写层。`deploy/docker-compose.yml` 已改为挂载 `/home/postgres/pgdata`（`8ff33d3`）。2026-11-28 已对共享 `deploy` 做物理迁移：停 simulator/backend/gateway → 新 dump 与行数快照 → 优雅停 Timescale → 把旧容器 `/home/postgres/pgdata` 拷入 `deploy_pg_data` → 用新挂载重建。迁移前后 63 张表行数逐表一致，TimescaleDB 2.28.1、hypertable 保留，门禁通过。回退材料：`~/openfms-backups/` 下两份 dump 与行数快照，以及本机镜像 `openfms-timescale-premigrate:<时间戳>`（约 7.4GB，确认稳定后可删除）。局限：迁移后尚未在长时间运行后再次 recreate 做持久性复验；Task 5 长测用的是旧挂载，其结论仍不证明卷耐久性。
- 浏览器验收已执行，见下节。

## 2026-11-28 浏览器验收结果与待查项

来源：[manual-acceptance-checklist.md](manual-acceptance-checklist.md)，由 WorkBuddy 通过 ego-browser 自动化执行（非真人），截图在 `acceptance-shots/`。结论：**部分通过**。以下均为现象，**原因待定**，未在运行环境中复现确认。

| 项 | 现象 | 当前线索（未证实） |
| --- | --- | --- |
| 2.2 | Dashboard“离线设备 1”跳 `/devices?status=offline` 后列表为空 | 卡片按 `device_state_snapshots.online_status` 统计，设备列表的 `status` 筛的是设备记录状态，设备列表无 `online_status` 筛选；已决定的修法：给设备列表加 `online_status` 筛选，Dashboard 链接改用它 |
| 4.5 / 13.3 | 地图 Last Seen 35 秒不自动更新；Console 停止模拟终端后主页面仍显示在线 | 待查 WebSocket 链路；13.3 另需排除 `deploy-simulator-1` 与 Console 模拟终端共用身份 |
| 9.3 / 9.4 | 资产页“请求单次定位”“设置上报间隔”显示 UNAVAILABLE | 取决于后端 `AvailableForAsset`，尚未读取；Gateway 分发器支持这两个命令 |
| 15.1 | 地图 `/api/devices/:id/location` 404；`east_ops`/`west_ops` 访问 `map-settings`、`asset-marker-rules` 403；WebSocket 失败 | 403 是否为权限设计待确认 |
| 12.3 | 无未读通知数据，阻塞 | 需造数据后重验 |

验收造成的演示数据变更：认领设备 `QA-Claim-12345678901`（绑定 E2E-ASG-575225-1）、确认告警 `7c665f19-...`、新建并停用规则 `QA Acceptance Test Rule 20261128`、新建并停用账号 `qa_acceptance_20261128`、2 条直播命令。清理放在重验结束之后。

## 2026-11-28 人工验收中止

- 负责人决定放弃继续人工浏览器验收。v1.90 **不宣称验收通过**：2.2、4.5、9.3、9.4、13.3、15.1 失败，12.3 阻塞，均未复验。
- 已合并的相关修复（`704f3ce`：设备列表 `online_status` 筛选、Dashboard 离线链接、`/api/ws` query-token 鉴权）对应 2.2、15.1 的 WebSocket 部分，尚未重验。
- 9.3/9.4：提交 `077d803` 让资产页“命令设备”默认选能执行定位类命令的设备，并在当前设备不支持时提示切换。验证：AssetDetail 单测 9/9，web 全量单测 411/411，lint 通过；未做浏览器复验。此前清单中“默认选择行为暂不修改”的约定已被该提交取代。
- web `tsc --noEmit` 在 15 个测试文件有类型错误（含 AssetDetail 测试第 126、169 行旧 mock），属测试目录存量问题，未处理。
- 2026-11-28 已执行：从 `8800e15` 重建共享 `deploy` 的 frontend/backend/gateway（`--no-deps`），推送 `main`，`scripts/check-delivery.sh` 通过（`v1.90 8800e159990e`）。
- 2026-11-28 已清理验收造成的演示数据（先备份 `~/openfms-backups/deploy-openfms-pre-demo-cleanup-20261128T170531.dump`，单事务带行数断言）：删除认领设备 `QA-Claim-12345678901` 及其绑定/身份，并把未知设备记录 `12345678901` 还原为 `new`；告警 `7c665f19-...` 还原为 `active` 并删除确认事件；删除测试规则、测试账号（角色绑定级联）、2 条直播命令及其媒体流。审计日志保留。清理后 assets=357、devices=314、alerts=302、asset_commands=34，与验收前快照一致。
- 仍未验证：浏览器验收失败项的修复效果（2.2、4.5、9.3、9.4、13.3、15.1）和 12.3。

## 2026-12-03 隔离栈复验

来源：[recheck-2026-12-03.md](recheck-2026-12-03.md)（提交 `23ef2ea`，本地，未推送）。环境：隔离栈 `v190-recheck`，HEAD `52ddb5d`，Web `http://localhost:28810`，未触碰 `deploy`。数据集与 11-28 不同（4 台设备 / 3 个资产，11-28 为 17 台），所以 2.2、4.5 是“同类问题已消失”，不是原样复现。

| 项 | 复验结果 | 验证方式与限制 |
| --- | --- | --- |
| 2.2 | 通过 | 仅 API：Dashboard 离线卡片链接 `/devices?online_status=offline`，列表 1 台，与 `dashboard/overview` 一致（修复 `b8e88e2`）。页面层未看 |
| 4.5 | 通过 | 浏览器 `/map` 不刷新，沪A1002 Last Seen 17:56:24 → 17:57:02，无 4xx |
| 9.3 / 9.4 | 通过 | 仅 API：`commands/available` 含 `request_location_once`、`set_position_report_interval`。页面按钮未看，命令未实际发送 |
| 13.3 | 通过（范围有限） | 浏览器：模拟器 17:57:12 停止后诊断页 `CONNECTION=offline`。未对照 Simulator Console 页面 |
| 15.1 | 通过 | 浏览器 + API：east_ops 打开 `/map` 共 8 个请求无 4xx/5xx；admin location 4/4 为 200，WebSocket 握手 101 |
| 12.3 | **仍阻塞** | 未在本轮复验，仍缺未读通知数据 |

说明：复验文档结论写“6 项中 5 项通过”，但其表格中 6 个失败项（2.2、4.5、9.3、9.4、13.3、15.1）均为通过，两处口径不一致，这里按表格记录，待复验记录作者确认。

### 复验新发现（已修复并本地提交，待重建 `deploy` 栈后复验）

1. east_ops 打开 Map Settings 页面无 Providers：`/api/map-providers` 需要 `dictionary:read`，east_ops 返回 403；页面把 `map-settings` 与 `map-providers` 放在同一个 `Promise.all`，一个失败整页清空，只显示通用 Error；侧边栏入口对所有用户可见。修复：`MapSettings.tsx` 改用 `Promise.allSettled`，providers 返回 403 时保留 settings 并显示“没有查看地图供应商的权限”，其他失败仍显示通用 Error；侧边栏 Map Settings 入口加 `dictionary:read` 权限过滤。验证：web 全量单测 59 文件 / 511 条通过，lint 通过。
2. 供应商 `credential_status` 不一致：隔离库里 amap/baidu/google 密钥掩码已配置，但 `tenant_map_provider_configs.status` 为 `not_configured`，Set Default 不可点；密钥疑似绕过页面写入，来源不明；后端 `ListProviders` 在 status 非空时直接信任库里的值。修复：新增 `resolveMapProviderCredentialStatus`，由密钥掩码推导状态，仅保留显式 `invalid`；`ListProviders` 与 `loadProviderConfig` 都改用它。验证：gofmt、`go vet` 干净；在隔离栈 `v190-recheck` 数据库上 repository、handler 两个包全部通过（含 2 个新增用例，未覆盖 Google 在页面上点 Set Default 的真实操作）。

### 复验对隔离栈的改动

- 把 amap/baidu/google 三行 `status` 改为 `configured`（仅限掩码显示必需密钥已配置）。
- 多次重启 `v190-recheck-simulator-1`（`openfms-demo` 循环只跑 3 个周期就退出，之后设备被判离线）。默认供应商已恢复为 Amap。

### 验收结论（2026-12-03）

- v1.90 **仍不宣称验收通过**。
- 已有证据：自动化回归通过；11-28 浏览器验收的 6 个失败项在隔离栈复验均记为通过，其中 2.2、9.3/9.4 仅验到 API，13.3 范围有限。
- 缺口：12.3 阻塞；`deploy` 栈镜像为 11-28 构建，早于地图修复，未复验；Google SDK 实际加载与渲染未验证；两个新发现的修复尚未部署到 `deploy` 栈，也未在浏览器里复验。
- 放行前需要：1) 重建 `deploy` 栈部署上面两个修复，并做完整浏览器验收（含 east_ops 打开 Map Settings 的复验）；2) 造未读通知数据验证 12.3；3) 补测 2.2、9.3/9.4 的页面层表现。
- 仍未做：推送 `main`（本地领先 `origin/main` 1 个提交 `23ef2ea`）。

## 2026-12-03 deploy 栈重建与浏览器复验

**环境与方式：** 从 `03f9533`（main，已推送）重建共享 `deploy` 栈的 frontend、backend、gateway（`--no-deps`，Timescale、Redis 未动）。页面显示 `v1.90 · build 03f95334e64b`；`scripts/check-delivery.sh` 通过（需临时移走未跟踪的 `test/compose.v190-recheck.yml` 才满足工作树干净检查，已移回）。重建前备份：`~/openfms-backups/deploy-openfms-pre-v190-recheck-20261203T201302.dump`。重建期间 simulator 因 gateway 暂不可解析而连接失败，随后自动重启一次。浏览器验收由 ego-browser 自动化执行，非真人。`simulator-console` 未重建，仍是 v1.87（`4832059`）。

| 项 | 结果 | 依据 |
| --- | --- | --- |
| 2.2 | 通过 | Dashboard Offline Devices 卡片为 2，跳转 `/devices?online_status=offline` 后列表 Total 2，与卡片一致（11-28 为 Total 0） |
| 4.5 | 通过 | `/map` 不刷新页面，模拟器 20:26:09 开始上报后 Last Seen 每 5 秒前进、滞后约 3 秒，至 20:26:57 一轮结束。模拟器约每 10 分钟上报一轮，两轮之间 Last Seen 不动（20:16:42 至 20:24 无变化）属预期，11-28 的失败应为观察窗口落在两轮之间 |
| 9.3 / 9.4 | 通过（条件：终端在线） | 终端离线时 `commands/available` 只返回直播命令，页面两个按钮 disabled；后端 `AvailableForAsset` 只对在线设备暴露命令。终端在线窗口内默认执行设备为 沪A-1002 终端，“请求单次定位” 20:36:49 SUCCEEDED，“设置上报间隔”（10s，未改实际间隔）20:36:55 SUCCEEDED。11-28 的失败原因是当时终端离线，不是 `077d803` 的问题 |
| 13.3 | 通过（范围有限） | 模拟器 20:37:28 最后一次上报后，诊断页 `13800001002` 为 `CONNECTION=offline`，Last Seen 停在 20:37:28。未操作 Simulator Console：它是 v1.87 旧镜像，且终端身份与 `deploy-simulator-1` 相同，会抢占网关会话 |
| 15.1 | **暂定：产品缺陷（已在 main 修复，待 deploy 重建后复验）** | admin 与 east_ops 打开 `/map` 仅剩 1 个 404：`/api/devices/a58fcf85…/location`，设备 `13999990001` 有 1979 条位置遥测（2026-07-18 至 07-21），但在 `device_identities` 里没有任何身份记录；`GetLocation` 经 IMEI 反查设备失败而返回 `telemetry.not_found`，列表接口按 device_id 统计 `latest_telemetry_at`，所以前端的跳过逻辑未触发（此前写的“设备无位置遥测”是错误判断）。库内共 29 台设备有遥测但无身份记录。11-28 的 east_ops 403 未再出现；admin 22 个页面扫描只有这一处失败请求。未单独检查 WebSocket 握手（4.5 的实时更新正常），west_ops、noscope 未测。该 404 经负责人 2026-12-03 暂定为产品缺陷；修复提交 `bda8c31`：`GetLocation` 改按 device_id 查询（新增 `GetLatestByDeviceID`），仓储测试已覆盖无身份记录的设备，handler 本身无单测，待 `deploy` 栈重建后在浏览器复验 |
| 12.3 | **暂定：可接受** | admin 租户原本没有未读通知（表里 26 条 pending 属其他 E2E 租户）。插入 1 条 QA 通知后：未读接口为 1，侧边栏徽标为 1；点 Mark Read 后卡片立刻变 read，接口未读数立刻为 0，侧边栏徽标 30 秒后才消失（`Layout.tsx` 每 30 秒轮询，`Notifications.tsx` 标记已读后不通知 Layout）。预期是“徽标同步减少”，负责人 2026-12-03 暂定为可接受（徽标最长滞后 30 秒）。QA 通知已删除 |

**两个新修复（`de2d474`、`f450198`）的浏览器复验：**

- east_ops 打开 `/map-settings`：`map-settings` 200、`map-providers` 403，页面保留当前设置并显示“You do not have permission to view map providers.”，无通用 Error，侧边栏无该入口。截图：`acceptance-shots/12.2-east-ops-map-settings-forbidden.png`。
- admin 打开 `/map-settings`：5 张供应商卡片，两个接口均 200；Google 显示 Configured（`****5322`）、Set Default 可点，Amap/Baidu/Mapbox 缺密钥显示 Not configured、Set Default 灰掉。**未点** Google 的 Set Default（会改共享栈默认底图），Google SDK 实际加载与渲染未验证。

**admin 22 个页面只读扫描**（含 `/map-settings`、`/notifications`、`/audit-logs`）：除 `/map` 的上述 404 外，无 4xx/5xx、无加载卡住、无 NaN。

**本轮对共享栈的写入：** 新增 2 条命令记录（`request_location_once`、`set_position_report_interval`，均 SUCCEEDED），其审计日志保留，是否清理待定；插入并删除 2 条 QA 通知，admin 租户通知记录回到原来的 1 条。

**观察到的其他问题（均未修复）：**

1. 通知的产生条件：`materializeAlertNotifications` 要求告警带 `rule_id`，而引擎生成的告警没有设置 `rule_id`；非测试代码里没有找到写入 `rule_id` 的位置（grep 结果，未做完整调用链审查）。admin 租户里的 6 条 active/acknowledged 告警均无 `rule_id`、无通知记录。若属实，`deploy` 栈上没有自然产生通知的路径。
2. `simulator-console` 镜像为 v1.87，未随 v1.90 重建。

**未覆盖：** 清单其余条目（1.x 登录与权限、3、5–8、10、11、14 等）本轮未逐条重跑，只复验了失败/阻塞项、两个新修复，并对 admin 做了 22 页错误扫描；west_ops、noscope 未测。

**结论：** v1.90 仍不宣称验收通过。2.2、4.5、9.3/9.4 在 `deploy` 栈通过，13.3 通过但范围有限，15.1 暂定为产品缺陷（已修复，待 deploy 重建后复验）、12.3 暂定为可接受，清单其余条目未重跑。本提交为仅文档提交，运行中的 `deploy` 前端仍是 `03f95334e64b`，之后 `check-delivery.sh` 的 commit 比对会因 HEAD 前移而不一致，需要时再重建。

## 2026-12-03 deploy 栈 15.1 修复复验（`bf4dfcb`）

**环境与方式：** `deploy` 栈 frontend、backend、gateway 容器为 2026-12-03 21:58（北京时间）创建，页面显示 `v1.90 · build bf4dfcbac924`，与 `main` HEAD 一致，包含 `bda8c31`。浏览器验收由 ego-browser 自动化执行，非真人。本轮没有对共享栈写入数据，只做读取和登录。

| 项 | 结果 | 依据 |
| --- | --- | --- |
| 15.1 | 通过 | 打开 `/map` 停留约 12 秒：admin 6 个 `/api/devices/:id/location` 请求全部 200；east_ops 4 个全部 200；west_ops 1 个 200；noscope 无位置请求。四个账号均无 4xx。此前返回 404 的设备 `a58fcf85…`（手机号 13999990001，有遥测、无身份记录）现在返回 200 |
| 2.2 | 通过 | Dashboard “Offline Devices” 卡片为 4，点击跳转 `/devices?online_status=offline`，列表 Total 4，一致 |
| 页面扫描 | 通过 | admin 22 个页面（含 `/map-settings`、`/notifications`、`/audit-logs`）无 4xx/5xx、无 NaN |

**说明：**

- 同一手机号 13999990001 还对应另一台设备 `0d4321f3…`（粤-A3001，MDVR），其 `latest_telemetry` 为 null、`freshness_reason=telemetry_missing`，直接请求位置接口返回 404，属预期（确实没有位置遥测），不是同类缺陷。`/map` 页面没有请求它。
- 本轮只验证了 15.1 的 404 部分。WebSocket 握手没有单独检查（未读取 WebSocket 帧）。
- 本轮没有重跑 9.3/9.4、12.3 的页面层表现，也没有重跑清单其余条目；Google SDK 实际加载与渲染仍未验证。

**结论：** 15.1 的修复已部署并在 `deploy` 栈复验通过。v1.90 仍不宣称验收通过，剩余缺口见上一节“未覆盖”。

## 2026-12-03 noscope 访问 `/devices` 的 `/api/device-models` 403（已定因，留待后续版本修复）

**现象：** 在 `deploy` 栈用 `noscope` 账号打开 `/devices`，控制台出现 1 个 `GET /api/device-models` 403。11-28 的清单未记录过这一项。

**原因：**

- `noscope` 账号存在且为 active，但 `account_roles` 中 0 行，没有任何角色，因此没有 `device:read` 等权限。`east_ops`、`west_ops` 是 `operator` 角色（组织范围），持有 `device:read`。
- 后端 `GET /device-models` 要求 `device:read`（`internal/api/router/router.go`），对 `noscope` 返回 403 符合权限设计。
- `web/src/pages/Devices.tsx` 的设备列表和资产请求都有 `hasBusinessScope` 守卫，所以没有发出请求、没有 403；设备模型请求挂载时无条件发出，没有该守卫，因此留下这个 403。

**影响与判定：**

- 轻微前端缺陷，不泄露数据，不阻塞 v1.90。请求失败时页面使用 `fallbackDeviceModels` 并设置 `modelLoadFailed`，代码中对应 `device.model_fallback_notice` 提示；该提示是否真的显示未在浏览器中确认。
- 与 15.1 无关，不要混在一起记录。

**后续（负责人决定本版本不修，留待后续版本）：** 给 `Devices.tsx` 的设备模型请求加 `hasBusinessScope` 守卫，补一个前端测试。其他页面是否有同类无守卫请求，未排查。

## 2026-12-03 deploy 栈只读复验：4.2、4.3、3.2、6.1、7.x、10.x

**环境与方式：** `deploy` 栈，页面 build `bf4dfcbac924`，ego-browser 自动化执行，非真人。本轮只读，未写入业务数据；10.3 的 CSV 通过拦截浏览器生成的 Blob 核对，未确认文件落盘。

| 项 | 结果 | 依据 |
| --- | --- | --- |
| 3.2 | 通过 | Demo Readiness（`/demo-scenarios`）10 个不重复目标路径均可打开，无 4xx/5xx |
| 4.2 | 通过 | 聚焦上海车队后资产 32→30，再聚焦浦东运营部降为 1 |
| 4.3 | 通过 | 点选沪A1002 弹出信息窗，含 Asset Detail/Track/Alerts 入口 |
| 6.1 | 通过 | 从弹窗进入资产详情，无失败请求 |
| 7.1 | 通过 | 沪A1002 近 1 小时 54 个点，接口 200 |
| 7.2 | 通过 | 播放、4x（下拉框）、拖动时间轴、重置均正常 |
| 7.3 | 通过 | 2026-01-01~01-02 显示 Point count 0 与空状态，无报错 |
| 10.1 | 通过 | 5 种报表均可打开；Overview 的 Alert Types/Top Alert Assets 显示 “No report data” |
| 10.2 | 通过（有说明） | 组织筛选 32→30；时间范围切换后 Range 变化，汇总数字不变 |
| 10.3 | 通过（有说明） | Asset Detail 导出 21 行（表头+20 行），与当前页一致 |

**说明：**

- 「Clear focus」只清除地图资产聚焦，不清组织筛选（`MapPage.tsx` 中绑定 `fitAllPositions`），这是设计行为；清组织筛选用组织树的 “All tenant organizations”。
- 10.2：后端 Assets/Online/Offline/Alerting/Open Alerts 为当前快照，不受时间范围影响；New/Closed Alerts、Reporting Assets 等受影响。当前三档数值相同，推断是近 7 天无新告警、仅 2 个资产上报；该推断未查库验证。
- 10.3：前端导出的是当前页数据（20 行），不是全量；是否符合预期待负责人确认。其他三种报表的导出行为只推断同理，未验证。
- 本轮未覆盖：带 ⚠ 的写入步骤，以及清单其余未重跑条目。

## 2026-12-04 9.3、9.4、13.3 改为人工验收（依赖模拟器上报窗口）

**现象：** 在 `deploy` 栈打开沪A1002 资产页，「Request location once」「Set report interval」按钮为 disabled，状态 UNAVAILABLE，只有 MDVR 主机的开始/停止直播可用。

**原因（已查清，非缺陷）：**

- 后端 `AvailableForAsset`（`internal/service/repository/command.go`）要求设备绑定有效，且 `device_state_snapshots.online_status = 'online'`。
- 「沪A-1002 终端」（primary_tracker）当时快照为 `offline`（更新于 2026-12-04 01:27:22 UTC），MDVR 主机为 `online`，所以接口只返回 MDVR 的直播命令。
- 模拟器按轮集中上报，两轮之间终端会掉成 offline，此时定位类命令按钮不可用属预期。每轮间隔约 10 分钟，是从日志推测，未核对配置。
- `077d803` 的默认选择逻辑没有问题：下拉框只在可用命令的设备数大于 1 时渲染，终端不在线时只剩 1 台设备，页面只显示文字。

**决定：** 负责人决定 9.3、9.4、13.3 这类依赖在线状态的验收不再由自动化执行，后续人工在上报窗口内验证。12-03 20:36 终端执行「Set report interval 10s」SUCCEEDED 是窗口内的一条通过证据。

**仍未执行：** 带 ⚠ 的写入步骤 5.5、8.2、8.4、9.5、11.3、12.4，12.3 仍阻塞。
