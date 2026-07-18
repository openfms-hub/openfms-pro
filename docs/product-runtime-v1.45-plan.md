# Product Runtime v1.45 JT/T 808 多报警事件闭环计划

## 1. 定位

v1.45 是《OpenFMS 商用车队运营闭环 v1 规划》的第三个实施版本。

v1.44 已证明 simulator 可以通过 JT/T 808 wire protocol 进入 gateway，并驱动设备身份、telemetry、资产状态、地图和轨迹。v1.45 不应停留在“位置上报可见”，而要把 JT/T 808 terminal alarm 进一步转换为可运营的业务告警。

本版本目标是：

```text
JT/T 808 位置上报携带 alarm flag
-> gateway decode / normalize
-> telemetry sensor_payload 保留 alarm hints
-> alert engine 生成 events / alerts
-> Web 告警列表、详情、地图和资产上下文可验收
-> 告警确认 / 关闭 / 备注 / 审计可用
```

## 2. 核心原则

### 2.1 多报警类型，但不做“全标准兼容”宣称

JT/T 808 标准和厂家扩展包含大量报警位和附加信息。v1.45 只做 demo 可稳定复现、业务价值明确、当前架构能承载的子集。

文档、UI 和脚本中必须使用“OpenFMS 当前兼容子集”表达，不使用“完整支持 JT/T 808 报警”这类表述。

### 2.2 设备报警是线索，业务告警是处置对象

terminal alarm bit 进入平台后，先作为 `alarm hint`。是否生成可处置告警，需要由 alert pipeline 决定。

本版本要明确两层语义：

- `alarm hint`：协议层或设备层线索，例如 SOS bit、超速 bit、断电 bit。
- `event / alert`：业务层记录，可展示、筛选、确认、关闭、备注、审计。

### 2.3 资产仍是运营主体

告警来自设备，但 Web 运营视角应优先落到资产：

- 告警列表展示资产、设备、位置、发生时间。
- 告警详情能进入资产、地图、轨迹。
- 地图上的资产 marker / popup 应体现资产告警态：资产存在 active / acknowledged 等未关闭告警时，以红色告警态区分。
- 同一资产多个设备上报时，不把资产重复展示为多个业务主体。

v1.45 不实现多设备可信源仲裁，但 alert/event 必须保留 `device_id` 与 `asset_id` 上下文。

### 2.4 UI 克制

v1.45 不做新的大型告警工作台重构。已有告警列表、详情、处置能力继续复用。

允许做：

- 告警类型文案补齐。
- 告警来源显示为 `JT/T 808 terminal alarm` 或 `telemetry rule`。
- 告警详情展示 alarm hint 原始上下文。

不做：

- 大规模 UI 框架调整。
- 复杂事件时间线重构。
- 工单系统。
- 通知编排系统。

## 3. 报警类型范围

### 3.1 v1.45 P0 必做

| 报警类型 | JT/T 808 来源 | OpenFMS 类型建议 | 严重级别 | 业务意义 |
| --- | --- | --- | --- | --- |
| 紧急报警 / SOS | terminal alarm bit | `sos` | critical | 需要立即关注 |
| 超速报警 | terminal alarm bit 或速度规则 | `overspeed` | warning | 车辆速度超过阈值或终端主动报警 |
| 主电源断电 | terminal alarm bit | `power_off` | critical | 设备可能被拔电、线路异常或车辆电源异常 |
| 震动 / 异动 | terminal alarm bit 或 demo 扩展 | `vibration` | warning | 车辆异常震动、移动或疑似碰撞/拖动 |

说明：

- 当前 simulator / gateway 已支持 `sos`、`overspeed`、`vibration`、`power_off` 四类 alarm 名称和 bit 映射。
- v1.45 P0 重点是让这四类从 telemetry hint 进入业务 alert/event，并可在 Web 中验收。

### 3.2 v1.45 P1 可做

如果 P0 完成稳定，再补 2-3 类 JT/T 808 常见报警子集：

| 报警类型 | OpenFMS 类型建议 | 严重级别 | 备注 |
| --- | --- | --- | --- |
| 疲劳驾驶 | `fatigue_driving` | warning | 标准常见报警位，商用车队价值较高 |
| GNSS 模块故障 | `gnss_fault` | warning | 设备健康和定位可靠性相关 |
| GNSS 天线断开 / 短路 | `gnss_antenna_fault` | warning | 设备安装、破坏或线路问题 |
| 终端主电源欠压 | `low_power` | warning | 与断电不同，表示电源状态异常 |

P1 是否纳入实现，以 P0 自动化和 Docker 验收是否顺利为前提。

### 3.3 暂不做

- ADAS / DMS 厂商私有报警完整解析。
- JT/T 808 附件上传。
- 1078 视频与报警附件联动。
- 平台级复杂规则编排。
- 报警升级、转派、工单化。
- 邮件 / SMS / 声音提醒运行时扩展。

## 4. 当前技术现状

### 4.1 已有能力

- `internal/gateway/codec/jtt808` 可以解析位置上报中的 alarm flag。
- 当前已支持 alarm hint：
  - `sos`
  - `overspeed`
  - `vibration`
  - `power_off`
- simulator 路线点可配置 `alarms`。
- telemetry ingest 会把 `tel.Alarms` 写入 `sensor_payload.alarms`。
- alert engine 已有 overspeed rule，但目前主要基于速度阈值，不等同于完整 terminal alarm 消费。
- Web 已有告警列表、详情、处置、审计、地图/资产上下文入口。

### 4.2 缺口

- alert engine 尚未把 `NormalizedTelemetry.Alarms` 作为通用 alarm hint 输入。
- alarm hint 类型目前是 Go enum，落到 JSON 后的业务类型需要稳定映射。
- events / alerts 需要保留 asset context，否则 Web 只能看到设备上下文。
- smoke 脚本需要验证报警从 simulator 上报后能在 alerts 中出现。
- Web i18n 和筛选项需要补齐多报警类型文案。

## 5. 任务拆分

### Task 1：协议报警类型映射收口

执行位置：主线会话；如需要大幅扩展 simulator/gateway，可拆专项 worktree。

内容：

- 明确 `protocol.AlarmType` 到业务 alert type 的映射。
- 为 `sos`、`overspeed`、`power_off`、`vibration` 建立稳定字符串编码。
- 补充单测，确保 JT/T 808 alarm flag decode 后得到预期 alarm hint。
- 更新 `docs/protocols/jtt808/jtt-808-2019.md`，标注当前兼容子集。

验收：

- codec 单测覆盖多 alarm bit。
- simulator README 的 alarm 列表与代码一致。

### Task 2：Simulator 多报警路线

执行位置：主线会话可完成；如场景复杂，拆 simulator worktree。

内容：

- 调整 `deploy/simulator/routes/shanghai-a1002.yaml` 或新增 v1.45 专用 route。
- 在一轮 demo 中稳定产生：
  - 正常点
  - overspeed
  - sos
  - power_off
  - vibration
  - alarm clear
- 保持已知身份仍为 `13800001002`，资产仍为 `A1002`。

验收：

- simulator ci-once 通过 gateway。
- telemetry 中能看到多类 `sensor_payload.alarms`。

### Task 3：Alert Engine 消费 Terminal Alarm Hints

执行位置：主线会话。

内容：

- 新增 `TerminalAlarmRule` 或等价机制。
- 从 `NormalizedTelemetry.Alarms` 生成业务 `Alert`。
- 支持多 alarm hint 同时出现时生成多个 event/alert。
- 建立 fingerprint，避免同一设备同一 alarm 类型在短时间内无限重复堆积。
- alert/event payload 保留：
  - protocol
  - observed_device_id
  - alarm type
  - severity
  - position
  - speed
  - raw alarm hint

验收：

- 单测覆盖 `sos`、`overspeed`、`power_off`、`vibration`。
- 重复上报不会造成不可控重复告警。

### Task 4：Alert / Event 资产上下文补齐

执行位置：主线会话。

内容：

- 生成 event/alert 时尽量补齐 `asset_id`。
- 告警列表和详情继续按组织 scope 过滤。
- 告警详情展示关联资产、设备、位置和 telemetry 发生时间。
- 地图 popup / 资产详情进入相关告警保持可用。
- 地图 marker / popup 根据资产级未关闭告警显示红色告警态；判断依据是资产 open alert 聚合，不是设备数量。

验收：

- Web 告警列表能按类型筛选多类报警。
- 告警详情能看到资产 `沪A1002`、设备和位置上下文。
- 地图中产生报警的 `沪A1002` marker / popup 能以红色告警态区分；关闭告警后不再显示为告警态。

### Task 5：Web 多报警类型轻量适配

执行位置：主线会话。

内容：

- 补齐 i18n：
  - SOS
  - 超速
  - 主电源断电
  - 震动 / 异动
  - P1 类型如纳入则一起补齐
- 告警类型筛选下拉支持本版本类型。
- 告警规则 Builder 不做复杂化；如需展示 terminal alarm 类型，只做最小选项。

验收：

- 告警列表不会出现裸 code 影响人工体验。
- Filter 仍遵循 v1.15 后确认的“输入后点击应用”体验，不恢复逐字符过滤。

### Task 6：Docker Smoke 与状态文档

执行位置：主线会话。

内容：

- 新增 `scripts/smoke-jtt808-alerts-v1.45.sh`。
- smoke 验证：
  - simulator 上报多报警。
  - telemetry alarm hints 存在。
  - events 增加。
  - alerts 增加。
  - 至少 `sos`、`overspeed`、`power_off`、`vibration` 可查询。
  - 告警关联 `A1002`。
- 更新 `VERSION` 为 `v1.45`。
- 新增 `product-runtime-v1.45-status.md`。

建议验证：

```bash
docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway frontend
./scripts/smoke-jtt808-alerts-v1.45.sh
./scripts/smoke-ingestion-governance-v1.44.sh
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/go test ./internal/...'
```

## 6. 手动验收建议

1. 登录 Web，确认版本号为 `v1.45`。
2. 运行 v1.45 多报警 smoke 或持续 simulator。
3. 打开告警列表，确认出现多类 JT/T 808 报警。
4. 使用告警类型筛选：
   - SOS
   - 超速
   - 主电源断电
   - 震动 / 异动
5. 打开告警详情，确认展示：
   - 告警类型
   - 发生时间
   - 资产 `沪A1002`
   - 设备
   - 位置
   - 关联 telemetry / event 上下文
6. 执行确认、备注、关闭，确认审计日志存在。
7. 从地图 marker popup 或资产详情进入相关告警，确认上下文一致。
8. 在地图中确认有未关闭告警的资产 marker / popup 使用红色告警态。
9. 关闭相关告警后刷新地图，确认该资产不再显示红色告警态。
10. 再次运行 simulator，确认不会生成不可控重复告警。

## 7. 风险与控制

| 风险 | 控制方式 |
| --- | --- |
| JT/T 808 报警位很多，容易误称完整支持 | 文档明确“当前兼容子集” |
| 多 alarm hint 同时上报导致重复告警过多 | fingerprint 和短窗口去重 |
| alert 缺 asset_id，Web 无法形成资产运营视角 | alert/event 生成时补资产上下文 |
| UI 为多报警类型过度扩展 | 只补类型文案、筛选和详情上下文 |
| 当前 demo 数据被人工操作改变 | smoke 使用固定身份和资产，并做前置断言 |

## 8. 后续版本

v1.45 完成后，v1.46 可进入业务 Demo Seed 与验收基线，把定位、轨迹、未知设备、设备绑定、多报警、告警处置整理成一个稳定可演示的商用车队场景。

ADAS / DMS、视频附件、1078 媒体证据联动建议放到更后续版本，在告警基础闭环稳定后再展开。
