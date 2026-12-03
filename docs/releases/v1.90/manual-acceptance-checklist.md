# OpenFMS v1.90 浏览器人工验收清单

**状态:** 已执行（结果列由本次浏览器验收填写）
**验收对象:** 共享 `deploy` 栈，`VERSION=v1.90`，运行构建 `9b2c78d`（页面显示 build 9b2c78d5d596；门禁 `check-delivery.sh` 已于 2026-11-28 在该提交上通过）
**入口:** 前端 `http://localhost`；Simulator Console `http://localhost:8090`
**账号:** `admin` / `admin123`（租户管理员）；范围账号 `east_ops`、`west_ops`、`noscope`，密码均为 `admin123`（见 `docs/testing.md`）
**说明:** 自动化测试（Go、web 单元、E2E）不能替代本清单；本清单只代表本机演示环境，不代表真实设备或固件兼容性。
**截图/导出目录:** `docs/releases/v1.90/acceptance-shots/`

## 填写约定

- 结果只填 `通过` / `失败` / `阻塞`。失败或阻塞必须在备注写现象、页面地址、截图文件名，原因未查明时写“原因待定”，不要推测根因。
- 带 ⚠ 的步骤会写入或改变演示数据，执行前确认可以接受。
- 建议用无痕窗口或先强制刷新（Cmd/Ctrl+Shift+R），避免旧前端缓存。
- 每个页面验收时同时打开浏览器开发者工具 Console，记录红色报错和失败的网络请求（4xx/5xx）。

---

## 0. 前置检查

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 0.1 | 打开 `http://localhost` | 未登录时进入登录页，无白屏 | 通过 | 未登录访问自动重定向 `http://localhost/login`，显示登录表单，无白屏 |
| 0.2 | 终端运行 `docker compose -p deploy -f deploy/docker-compose.yml ps` | backend、gateway、redis、timescale 为 healthy，frontend、simulator 为 Up | 通过 | backend/gateway/redis/timescale healthy；frontend/simulator Up；simulator-console healthy |
| 0.3 | 记录验收浏览器与版本、屏幕分辨率 | 已记录 | 通过 | Ego Lite Chromium（UA: Chrome 158.0.0.0, macOS），视口 1518×747，屏幕 1920×1080，DPR 1.1 |

## 1. 登录与权限

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 1.1 | 用错误密码登录 | 提示用户名或密码错误，不跳转 | 通过 | `/login` 显示 “Invalid username or password”，URL 保持 `/login`；`/api/auth/login` 401 属预期 |
| 1.2 | 用 `admin` / `admin123` 登录 | 进入 Dashboard，左侧导航完整 | 通过 | 进入 `/`，导航含 Dashboard/Map/Devices/Reports/Command Center 等全部入口 |
| 1.3 | 登录后刷新页面 | 仍保持登录 | 通过 | 刷新后 URL 仍为 `/`，localStorage 仍有 access_token |
| 1.4 | 退出登录，再直接访问 `/map` | 被重定向到登录页 | 通过 | 退出后访问 `/map` 重定向 `/login` |
| 1.5 | 用 `noscope` 登录 | 无有效组织范围时不应看到业务数据（不默认放权） | 通过 | `/`、`/map`、`/devices` 均显示 “No visible business scope”，无业务数据；伴随 403（notifications/unread-count、map-settings、asset-marker-rules）及 Console 报错，未默认放权（见 15.1） |
| 1.6 | 用 `east_ops` 登录，查看地图、设备、告警 | 只看到东区范围内的数据 | 通过 | 仅见上海城市配送车队：Dashboard assets=30/devices=8/alerts=36；地图 30 assets、设备 8 条、告警 36 条一致 |
| 1.7 | 用 `west_ops` 登录，对比 1.6 | 只看到西区范围内的数据，与 east_ops 不串 | 通过 | 仅见北京干线运输车队：assets=1/devices=1/alerts=1；与 east_ops 数据不串 |

## 2. Dashboard

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 2.1 | 以 `admin` 打开 `/` | 统计卡片和图表正常渲染，无 NaN、无无限加载 | 通过 | Assets/Devices/Alerts/Notifications 卡片与 Work Items、Recent Alerts 均渲染，无 NaN、无无限加载 |
| 2.2 | 点击卡片/入口跳转 | 跳转到对应页面且筛选一致 | 失败 | `/vehicles?online_status=offline`、`/alerts?status=active` 跳转与筛选一致；但卡片 “Offline Devices 1” 跳 `/devices?status=offline` 后列表 Total 0 / “No devices found”，与卡片计数不一致。截图：`2.2-dashboard-offline-devices.png`、`2.2-devices-offline-filter.png`。原因待定 |

## 3. Demo 验收入口（`/demo-scenarios`）

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 3.1 | 打开 Demo 验收入口 | 显示资产、地图、接入诊断、正式接入、未知设备、告警、命令、视频、报表、设置等卡片，各卡片有指标数字 | 通过 | 卡片齐全，指标如 1 assets / 1 positioned assets / 1 diagnostic rows / 8 recent commands / 4 live command records / 4 detail reports / 6 active marker rules |
| 3.2 | 逐个点击每张卡片的动作按钮 | 全部跳转到对应页面，无 404、无空白 | 通过 | 逐一点击 10 个卡片链接，均到达 `/assets/:id`、`/map?asset_id=...`、`/ingestion-diagnostics`、`/unknown-devices?status=new`、`/alerts`、`/commands`、`/reports`、`/system-settings` 等，无 404/空白 |

## 4. 地图（`/map`）

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 4.1 | 打开地图 | 底图加载，显示组织树、资产列表和地图区 | 通过 | OSM 瓦片正常渲染，组织树/资产列表/地图区/标记齐全。截图：`4.1-map-admin.png` |
| 4.2 | 点击组织树节点 | 资产列表和地图标记收窄到该组织及其全部子孙组织 | 通过 | 全租户 32 assets → 上海车队 30 → 浦东运营部 1，含子孙组织收窄正确 |
| 4.3 | 点击资产列表中的一项 | 地图定位到该资产，显示详情/弹窗 | 通过 | 点击 “沪A1002” 出现 Asset Info 弹窗（设备、速度、状态、Marker State、Open Alerts=6） |
| 4.4 | 一个资产绑定多个设备的情况 | 该资产只显示为一个资产，不重复出现 | 通过 | `E2E-ASG-811459-2` 绑定 2 台设备（`12345678905`、`13999990001`），地图资产列表仍只出现 1 次 |
| 4.5 | 等待 30–60 秒观察模拟器上报 | 在线资产位置/状态会更新，无需手动刷新 | 失败 | 模拟器开启上报后，页面停留 35 秒 “沪A1002 Last Seen” 保持 13:20:55 不变；手动刷新后变为 13:21:32，说明后端已更新但页面未自动刷新。页面 `/map`。截图：`4.5-map-no-live-update.png`。原因待定 |
| 4.6 | 缩放、拖动、切换底图（如有） | 操作流畅，标记不丢失 | 通过 | 滚轮缩放与拖动后标记数保持 6 个；页面未提供底图切换控件，该项不适用 |

## 5. 设备、接入诊断、未知设备

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 5.1 | 打开 `/devices`，搜索、翻页、点击一行 | 列表正常，进入 `/devices/:id` 详情页 | 通过 | 列表 17 条；搜索 `13800001002` 需回车后 Total 1；分页 1/2→2/2；点击行进入 `/devices/:id` |
| 5.2 | 设备详情页 | 基本信息、绑定资产、最近状态/遥测显示正常 | 通过 | 详情页展示 Profile/状态/绑定资产、Latest Telemetry、Ingestion Governance、Integration Diagnostics |
| 5.3 | 打开 `/ingestion-diagnostics`，按协议、状态筛选，点击一行 | 列表按筛选变化，右侧抽屉显示诊断详情 | 通过 | 协议 `jtt1078` Total 25→4；状态 Unknown Total 9；点击 View 打开右侧诊断抽屉（身份、连接、最近消息等） |
| 5.4 | 打开 `/unknown-devices` | 列表和状态显示正常 | 通过 | 16 条，NEW/CLAIMED/BLOCKED 状态与 Claim/Ignore/Block 操作显示正常 |
| 5.5 | ⚠ 认领一个未知设备并绑定资产（若有可用数据） | 认领后从未知列表消失，出现在设备列表 | 通过 | ⚠ 认领 `12345678901`，命名 `QA-Claim-12345678901` 并绑定 `E2E-ASG-575225-1`；未知列表状态变 CLAIMED，设备列表 Total 16→17 且出现该设备 |

## 6. 资产：车辆、司机、车队

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 6.1 | 打开 `/vehicles`，进入一个资产详情 `/assets/:id` | 详情包含绑定设备、状态、位置 | 通过 | 车辆 32 条；进入 `/assets/30000000-0000-0000-0000-000000000002` 显示绑定设备 2、Online/moving、位置 121.4593/31.222、当前司机李娜 |
| 6.2 | 打开 `/drivers` | 列表正常，与资产的关联显示正确 | 通过 | 司机 50 条，列表显示组织/状态/证件/当前资产列（当前样例资产数均为 0） |
| 6.3 | 打开 `/fleets` | 列表正常 | 通过 | 车队 23 条，状态/路径/创建时间正常 |

## 7. 轨迹回放（`/tracks`）

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 7.1 | 选择资产和时间范围，点击查询 | 地图出现轨迹线和轨迹点标记 | 通过 | 沪A1002，12:24–13:24 查询得到 252 个点，地图出现轨迹线与点标记 |
| 7.2 | 点击回放，切换回放速度，拖动时间轴 | 回放位置与时间轴同步 | 通过 | Play 后 Point 1→3（1x），切 4x 后至 11；拖动 timeline 到 60% 后 Point 11→152，同步 |
| 7.3 | 选择无数据的时间范围 | 显示空状态提示，不报错 | 通过 | 2026-01-01~01-02 查询显示 Point count 0、“No drawable playback points”、“No track points”，无报错 |

## 8. 告警

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 8.1 | 打开 `/alerts`，使用筛选和组织树 | 列表随筛选和组织范围变化 | 通过 | 全量 41 条；Critical 筛选 16 条；上海车队 36 条；Reset 恢复 41 条 |
| 8.2 | ⚠ 对一条未处理告警执行确认/处理 | 状态变化并保存，刷新后保持 | 通过 | ⚠ 首条 ACTIVE 告警（`7c665f19-...`，Positioning Fault/沪A1002）点击 Acknowledge 后状态 acknowledged，刷新后保持 |
| 8.3 | 打开 `/alert-rules`，查看规则 | 规则列表和范围显示正常 | 通过 | 规则 64 条，类型/严重级别/启用状态/条件 JSON 显示正常 |
| 8.4 | ⚠ 新建并停用一条测试规则（用完删除或停用） | 保存成功，列表更新 | 通过 | ⚠ 新建 `QA Acceptance Test Rule 20261128`（Total 64→65），随后编辑取消 Enabled；刷新后仍为 disabled，按要求停用未删除 |
| 8.5 | 打开 `/geofences` | 围栏列表/地图显示正常 | 通过 | 围栏 81 条；Preview Map 抽屉内地图正常显示 |

## 9. 命令（`/commands`）

命令类型：请求单次定位、设置位置上报间隔、开始直播、停止直播。

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 9.1 | 打开命令中心，按类型、状态、资产、时间筛选 | 列表按条件收窄，清空后恢复 | 通过 | 全量 34 条；类型 `Set report interval` 筛出 3 条；叠加 succeeded 状态筛选生效；Reset 恢复 34 条 |
| 9.2 | 点击一条命令 | 详情显示类型、状态、尝试记录和响应 | 通过 | 抽屉显示 Start live video/SUCCEEDED、Attempts、Responses 与协议参数 |
| 9.3 | ⚠ 对在线设备发送“请求单次定位” | 命令状态推进，设备返回响应，无长时间卡在发送中 | 失败 | ⚠ `/assets/30000000-0000-0000-0000-000000000002` 显示 “UNAVAILABLE — Request location once”，按钮 disabled，无法发送；Console 无报错。截图：`9.3-9.4-command-unavailable.png`。原因待定 |
| 9.4 | ⚠ 发送“设置位置上报间隔” | 状态推进，响应符合预期 | 失败 | ⚠ 同一资产页显示 “UNAVAILABLE — Set report interval”，按钮 disabled，无法发送。截图：`9.3-9.4-command-unavailable.png`。原因待定 |
| 9.5 | ⚠ 发送“开始直播”再“停止直播” | 两条命令都有终态，页面无异常 | 通过 | ⚠ Start live video 13:27:54 SUCCEEDED、Stop live video 13:28:00 SUCCEEDED，页面无异常。截图：`9.5-live-commands.png` |

## 10. 报表（`/reports`）

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 10.1 | 逐个打开 4 种报表类型 | 均能生成并显示数据或明确的空状态 | 通过 | Operations Overview + Asset/Device/Alert/Driver Detail Report 均可打开并显示数据，无 404/空白 |
| 10.2 | 使用组织树和时间筛选 | 结果随筛选变化 | 通过 | 组织切到上海后 Operations Overview Assets 32→30；时间范围 Last 24h→Last 7d，Range 同步变为 2026-11-21~11-28 |
| 10.3 | 导出（如页面提供） | 下载文件可打开，内容与页面一致 | 通过 | Asset Detail Report 点击 Export CSV，下载 `openfms-assets-report.csv`（20 行含表头），字段与页面列一致；保存为 `10.3-asset-report.csv` |

## 11. 组织、账号、角色

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 11.1 | 打开 `/organizations` | 组织树显示完整 | 通过 | 28 个组织，根节点与北京/上海/深圳/生命周期验收组织树完整 |
| 11.2 | 打开 `/accounts`、`/roles` | 列表和权限显示正常 | 通过 | 账号 41 条（测试账号创建后 42）、角色 19 条，状态/角色/数据范围/权限数显示正常 |
| 11.3 | ⚠ 新建测试账号并赋予角色，用它登录 | 能登录，且权限范围符合角色；验收后停用该账号 | 通过 | ⚠ 新建 `qa_acceptance_20261128`，绑定 operator + 北京干线运输车队；登录成功（数据范围北京 1 asset，导航无 Command Center/System Settings/Audit Logs）；验收后已 Disable |

## 12. 设置、通知、审计

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 12.1 | 打开 `/system-settings` | 字典等设置显示正常 | 通过 | 厂商/模型/默认地图/标记规则显示正常 |
| 12.2 | 打开 `/map-settings` | 地图提供方、图层、标记规则显示正常 | 通过 | OSM/Amap/Baidu/Google/Mapbox 提供方、坐标系、渲染模式、凭据状态显示正常 |
| 12.3 | 打开 `/notifications`，标记已读 | 左侧未读徽标数字同步减少 | 阻塞 | 全租户范围仅 1 条已读通知，未读数 0，无未读徽标；触发模拟器 SOS 后仍未产生未读通知，无法验证标记已读与徽标递减。页面 `/notifications`。原因待定 |
| 12.4 | 打开 `/audit-logs`，找到本次验收中 ⚠ 操作的记录 | 记录存在，操作人、时间、对象正确 | 通过 | 找到 `unknown_device.claimed` + `asset_device_binding.created`（13:23:47）、`command.create`×2（13:27/13:28）、`account.created`/`role_bindings_replaced`/`account.disabled`（13:29–13:31），操作人 Administrator，对象 ID 正确 |

## 13. Simulator Console（`http://localhost:8090`）

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 13.1 | 打开 Console | 页面加载，无报错 | 通过 | 页面加载、Console 在线；刷新时曾出现一次 404 资源报错（原因待定），后续刷新未复现 |
| 13.2 | 查看设备/场景/连接状态 | 与 `docker ps` 中 simulator 在运行一致 | 通过 | `docker ps` simulator Up；Console 显示 1 台模拟终端、场景 `正常在线车辆`/shanghai-loop、连接 gateway:7611 状态一致 |
| 13.3 | ⚠ 启停一个演示场景（若提供） | 状态变化，主页面对应设备在线状态随之变化 | 失败 | ⚠ 启动“全部上报/全部连接”后 Console 变为 在线/上报中，主页面刷新后 Last Seen 前进；停止上报并断开后 Console 变为 已断开/已停止，但 `/ingestion-diagnostics?keyword=13800001002` 刷新后仍显示 connection=online、Last Seen 继续前进。截图：`13.3-simulator-stopped.png`、`13.3-main-still-online.png`。原因待定 |

## 14. v1.90 专项：迁移后数据与版本

| 编号 | 步骤 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 14.1 | 查看设备、资产、告警、命令的历史数据 | 历史数据完整（迁移前行数快照：assets=357，devices=314，alerts=302，alert_events=164，asset_commands=34，仅供参考，验收期间模拟器会继续新增数据） | 通过 | DB 实测 assets=357、devices=315（314+本次认领 1）、alerts=302、alert_events=165（164+本次确认 1）、asset_commands=36（34+本次直播命令 2），迁移数据完整 |
| 14.2 | 查看 2026-11-28 迁移之前的轨迹 | 历史轨迹可查询 | 通过 | `/tracks` 查询 2026-11-27 00:00~2026-11-28 00:00 得 1411 个点，时间从 2026-11-27 00:03:13 起 |
| 14.3 | 页面或页脚如显示版本号 | 为 `v1.90`（页面不显示则标“不适用”） | 通过 | 页面显示 “Commercial Fleet Platform v1.90 · build 9b2c78d5d596”；当前 HEAD `9b2c78d`（清单标注的 `5ea3a2f` 之后仅一个 docs-only 提交） |

## 15. 通用检查（每个页面都留意）

| 编号 | 检查项 | 预期 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 15.1 | 浏览器 Console 报错 | 无红色报错、无持续失败的请求 | 失败 | `/map` 多个 `/api/devices/:id/location` 404；`east_ops`/`west_ops` 403（`/api/map-settings`、`/api/asset-marker-rules`）；`noscope` 403（`/api/notifications/unread-count`）；曾出现 WebSocket 连接失败（原因待定）；Simulator Console 一次 404。错误密码 401 属预期。截图：`4.5-map-no-live-update.png` |
| 15.2 | 加载、空数据、错误三种状态 | 有明确提示，不长时间转圈 | 通过 | Loading/空数据（No devices found、No alerts、No track points、No notifications）/错误（错误密码、无范围 403）均有明确提示 |
| 15.3 | 中英文切换（如提供） | 无缺失文案和乱码 | 不适用 | 页面未提供语言切换入口 |
| 15.4 | 缩小窗口到常见笔记本宽度 | 布局不错位，关键按钮可点 | 通过 | 1366×768 模拟（CSS 1242×698）下布局无错位，Add Device 可点击并打开弹窗；顶部右侧按钮文字略有截断。截图：`15.4-1280x720.png` |
| 15.5 | 刷新、前进后退 | 筛选条件和路由状态合理恢复 | 通过 | 设备搜索词写入 URL keyword；后退/刷新恢复 keyword 与筛选结果（1 行），前进返回 `/vehicles` |

---

## 重验注意事项（2026-11-28 复测后补充）

以下是复测中发现的、会影响判断的前提，重验时先按此执行。

- **9.3 / 9.4（定位、上报间隔命令）：** 资产页“命令设备”下拉原先默认选中能发起直播的设备（MDVR 视频设备），而接口 `commands/available` 把定位类命令挂在终端设备下，据此**推断**这是两个按钮 UNAVAILABLE 的原因（该推断未在浏览器中验证）。提交 `077d803` 已把默认选择改为优先选能执行定位类命令的设备，并在当前设备不支持某指令时提示切换到对应设备；前端单测与 lint 通过，**未做浏览器复验**，9.3/9.4 仍记为失败。
- **4.5 / 13.3（实时更新、模拟器联动）：** `deploy-simulator-1` 不是持续上报，而是约每 10 分钟集中上报一轮（每轮约 48 秒）。“等待 30–60 秒”可能正好落在两轮之间。重验前先用 `docker logs --tail 3 deploy-simulator-1` 确认当前正在上报，或在两轮开始时间点观察。Console 的终端默认也使用身份 `13800001002`，与 `deploy-simulator-1` 相同，停掉 Console 终端不会让该资产离线。
- **15.1（Console 报错）：** 地图页对没有遥测的设备请求 `/api/devices/:id/location` 会得到 404；`east_ops`/`west_ops` 所属角色没有 `dictionary:read`，访问 `map-settings`、`asset-marker-rules` 返回 403。这两类是否算缺陷待产品判断；WebSocket 失败已在分支 `codex/v1.90-device-online-filter` 修复，需部署后重验。
- **2.2：** 修复在同一分支，需部署后重验：Dashboard 离线设备卡片数应与 `/devices?online_status=offline` 列表总数一致。
- **12.3：** 需要先造一条未读通知。

---

## 验收结论（由验收人填写）

- 验收人：WorkBuddy 自动化浏览器验收（ego-browser）
- 日期：2026-11-28
- 浏览器：Ego Lite Chromium（Chrome 158.0.0.0, macOS），视口 1518×747，屏幕 1920×1080，DPR 1.1
- 总体结论：部分通过
- 失败与阻塞项汇总：
  - 失败 2.2：Dashboard “Offline Devices 1” 跳转 `/devices?status=offline` 后列表 0 条，与卡片计数不一致。
  - 失败 4.5：模拟器上报期间地图 Last Seen 35 秒未变化，刷新后才更新（页面未自动刷新）。
  - 失败 9.3 / 9.4：请求单次定位、设置上报间隔均显示 UNAVAILABLE、按钮 disabled，无法发送。
  - 失败 13.3：模拟器停止上报并断开后，主页面仍显示在线、Last Seen 继续前进。
  - 失败 15.1：地图 404、范围账号 403、WebSocket 连接失败等 Console/网络报错。
  - 阻塞 12.3：无未读通知数据，无法验证标记已读与未读徽标递减。
- 需后续处理的问题：
  1. 核查 Dashboard 离线设备计数与 `/devices?status=offline` 筛选口径（2.2）。
  2. 核查地图实时更新链路（WebSocket / 轮询），修复在线资产状态与位置不自动刷新（4.5、13.3、15.1）。
  3. 核查资产命令运行时为何未暴露 `request_location_once` 与 `set_report_interval`（9.3、9.4）。
  4. 修复地图对无位置设备请求 `/api/devices/:id/location` 返回 404 的前端调用（15.1）。
  5. 补充未读通知测试数据后重验 12.3。
  6. ⚠ 本次演示数据变更：认领设备 `QA-Claim-12345678901`（绑定 E2E-ASG-575225-1）、确认告警 `7c665f19-...`、新建并停用规则 `QA Acceptance Test Rule 20261128`、新建并停用账号 `qa_acceptance_20261128`、发送 2 条直播命令；如需恢复初始演示数据请按上述对象清理。

---

## 验收中止说明（2026-11-28）

负责人决定放弃继续人工浏览器验收。上表结果为中止前自动化浏览器验收的最终记录，**不代表通过**：2.2、4.5、9.3、9.4、13.3、15.1 失败，12.3 阻塞，均未复验；演示数据变更未清理。

---

## 复验补充（2026-12-03）

以上 2026-11-28 记录保持原样。2026-12-03 在隔离栈 `v190-recheck` 对 2.2、4.5、9.3、9.4、13.3、15.1 做了复验，均记为通过（2.2、9.3/9.4 仅验到 API，13.3 范围有限），12.3 未复验仍阻塞；验收造成的演示数据已于 2026-11-28 清理。`deploy` 栈未复验，**v1.90 仍不宣称验收通过**。详见 [recheck-2026-12-03.md](recheck-2026-12-03.md) 与 [status.md](status.md)。

---

## deploy 栈复验补充（2026-12-03）

11-28 与上方隔离栈补充保持原样。2026-12-03 从 `03f9533` 重建 `deploy` 栈后，2.2、4.5、9.3、9.4 复验通过（9.3/9.4 以终端在线为前提），13.3 通过但范围有限，15.1 暂定为产品缺陷（已修复，待 deploy 重建后复验）、12.3 暂定为可接受，清单其余条目未重跑，**v1.90 仍不宣称验收通过**。逐项依据见 [status.md](status.md) 的“2026-12-03 deploy 栈重建与浏览器复验”。
