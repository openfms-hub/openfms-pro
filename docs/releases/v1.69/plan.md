# Product Runtime v1.69 告警与真实设备数据闭环 MVP 计划

**状态:** Draft  
**范围:** 模拟器/真实设备协议报警进入平台后的事件、告警、地图、详情和诊断闭环  
**文档位置:** `docs/releases/v1.69/plan.md`  

---

## 1. 版本目标

v1.69 的目标是打通一条更接近真实业务的告警链路：

```text
模拟器或真实设备
  -> Gateway 协议接入
  -> 协议报警解析
  -> backend ingestion / pipeline
  -> event / alert
  -> asset state / map marker
  -> alert detail
  -> 资产、设备、协议、位置、通道上下文可见
```

这个版本不再只看“告警列表能不能打开”，而是验证 OpenFMS 是否能把设备侧上报的报警转换为可运营、可处置、可追踪的业务告警。

---

## 2. 背景

OpenFMS 当前已经具备：

- 资产、设备、组织、人员、告警、命令、媒体通道等基础模型。
- JT/T 808 / 1078 的基础接入和命令下行能力。
- 模拟器可模拟位置上报和部分命令响应。
- Web 端已有地图、告警中心、资产详情、设备详情、命令中心。
- v1.45 已做 JT/T 808 多报警事件闭环的 Web 和 demo 基础。
- v1.61 已加强真实设备联调可观测性。
- v1.68 已补齐视频通道和 1078 直播命令上下文。

但当前还缺一个核心产品能力：

> 设备真实上报告警后，用户是否能在 Web 上快速看到“哪个资产、哪个设备、什么报警、发生在哪里、是否影响地图状态、后续如何处置”。

v1.69 应围绕这个闭环补齐缺口。

---

## 3. 设计原则

### 3.1 不绕过 Gateway

模拟器必须像真实设备一样，通过协议接入 Gateway。除 seed/fixture 外，不允许直接调用内部 API 或直接写库来伪造告警。

### 3.2 告警来自设备事实，但不等于设备字段直出

协议报警位、ADAS/DMS 事件、设备状态异常先进入标准 event / alert hint，再由 backend 转换为平台告警。

### 3.3 保留来源上下文

每条告警至少应能追溯：

- asset
- device
- protocol
- protocol identity
- gateway received time
- device event time
- position
- raw/alarm hint
- related media hint 或 media channel hint

### 3.4 地图只展示资产，不展示重复设备

告警会影响资产 marker 状态，例如红色高亮，但一个资产绑定多个设备时，地图上仍只出现一个资产 marker。

### 3.5 MVP 保持轻量

不引入 Kafka、NATS、复杂流计算或完整通知运行时。P0 继续基于当前 Docker demo、PostgreSQL、Redis 和已有 backend ingestion 能力演进。

---

## 4. 实现范围

### 4.1 协议报警输入增强

目标：

- 明确 JT/T 808 报警标志位到平台告警类型的基础映射。
- 模拟器支持稳定触发多类报警上报。
- Gateway / codec 保留报警解析结果，使 backend 可消费。

P0 报警类型建议：

| 协议来源 | 平台类型 | 说明 |
| --- | --- | --- |
| JT/T 808 超速报警 | `overspeed` | 已有基础，继续作为主验收场景 |
| JT/T 808 疲劳驾驶 | `fatigue_driving` | 商用车常见监管报警 |
| JT/T 808 紧急报警 | `sos` | 需要高优先级展示 |
| JT/T 808 GNSS 模块异常或定位异常 | `positioning_fault` | 用于设备诊断与状态解释 |
| JT/T 808 车辆非法点火/位移类事件 | `abnormal_motion` | 可作为 demo 拓展场景 |

### 4.2 Pipeline 告警生成闭环

目标：

- 设备上报 alarm hint 后，backend 生成或更新 `events` / `alerts`。
- 同一资产、同一设备、同一报警类型的重复上报应尽量更新 active alert，而不是无限新增重复告警。
- alert payload 保留协议来源和解析上下文。
- alert position 使用设备上报位置，并与资产当前显示位置保持一致。

### 4.3 Web 地图告警态增强

目标：

- 有 active 告警的资产 marker 显示红色或高优先级告警态。
- marker popup 显示最近 active 告警摘要。
- 点击告警入口可跳转到告警详情或告警列表筛选。
- 不新增设备 marker，不造成一个资产多个点。

### 4.4 告警详情上下文增强

目标：

- 告警详情显示更完整的来源信息：
  - 资产
  - 设备
  - 协议
  - 协议身份
  - 报警来源
  - 发生位置
  - 发生时间 / 接收时间
  - 关联通道或媒体 hint
- 如果告警来自视频设备或包含通道 hint，显示视频通道占位信息。
- 保持现有确认、关闭、备注处置流程。

### 4.5 设备详情诊断联动

目标：

- 设备详情 diagnostics 中能看到最近报警摘要。
- 设备详情可跳转到该设备相关告警。
- 帮助真实设备联调时判断“设备上报了什么报警，平台是否识别”。

### 4.6 模拟器验收场景

目标：

- 提供可重复触发报警的 simulator 场景。
- 至少能稳定触发：
  - overspeed
  - fatigue_driving 或 sos
  - positioning_fault 或 abnormal_motion
- Docker demo 重启后仍可按说明验收。

---

## 5. 非目标

v1.69 不做：

- 完整通知运行时。
- 邮件、SMS、Web Push、声音提醒策略。
- 复杂规则引擎或规则 DSL。
- ADAS/DMS 视频算法识别。
- 真实视频播放、录像回放、流媒体转码。
- 多设备融合优先级完整策略。
- 复杂告警升级、工单化流程。
- 大规模流处理架构。

这些能力应在真实数据闭环稳定后继续规划。

---

## 6. 数据 / API / 协议影响

### 6.1 数据模型

优先复用现有表：

- `events`
- `alerts`
- `alert_events`
- `telemetry_observations`
- `asset_state_snapshots`
- `device_state_snapshots`
- `media_channels`
- `media_objects`

如现有字段无法表达协议报警上下文，优先使用已有 JSON metadata/payload 字段；只有确实影响查询或长期契约时才新增 migration。

### 6.2 API

可能涉及：

- 告警详情响应增加来源上下文字段。
- 地图资产接口增加 active alert 摘要或最近告警状态。
- 设备详情 diagnostics 增加最近告警摘要。

如 API 响应字段新增，需要同步更新 `docs/contracts/README.md` 指向的 API Contract。

### 6.3 协议

JT/T 808 codec / Gateway 应明确报警位解析结果。Protocol 层只输出协议事实，不直接决定业务处置。

---

## 7. 实施任务拆分

### Task 1：现状审计与缺口确认

- 梳理当前 JT/T 808 报警解析能力。
- 梳理 simulator 当前可触发的报警类型。
- 梳理 backend ingestion 当前如何生成 alerts。
- 输出最小改动清单，避免重复实现已有能力。

### Task 2：协议报警标准化

- 补齐或整理 JT/T 808 报警位到平台 alarm hint 的映射。
- 保留 protocol、message id、alarm flags、raw alarm names。
- 增加 codec / gateway 相关测试。

### Task 3：Pipeline 生成告警

- 将 alarm hint 转成 event / alert。
- 避免重复 active alert 泛滥。
- 保留 asset/device/protocol/position/source metadata。
- 增加 repository/service 测试。

### Task 4：Simulator 报警场景

- 增加可重复报警场景配置。
- Docker logs 可确认模拟器发出了指定报警。
- Gateway logs 可确认收到并解析。

### Task 5：Web 告警上下文

- 地图 marker 告警态和 popup 摘要。
- 告警详情来源上下文。
- 设备详情最近告警摘要或入口。
- 保持 UI 克制，不扩大页面重构。

### Task 6：验证与文档

- 补 `docs/releases/v1.69/status.md`。
- 更新必要 API Contract 或 Operations 文档。
- Docker demo 重建。
- 给出人工验收步骤。

---

## 8. 测试要求

### Go

- JT/T 808 codec alarm parsing tests。
- Gateway / command / simulator 相关单元测试。
- Backend ingestion / alert repository tests。
- `go test ./internal/...` 必须通过。

### Web

- MapPage active alert marker / popup 测试。
- Alerts detail source context 测试。
- DeviceDetail diagnostics alert context 测试。
- `npm run test:unit` 相关页面测试通过。
- `npm run build` 通过。

### Docker

- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `curl -fsS http://localhost:8080/ready`
- simulator logs 可看到报警发送。
- gateway/backend logs 可辅助确认解析和落库。

---

## 9. 人工验收点

1. Web 左上角版本显示为 `v1.69`。
2. Docker demo 启动后，模拟器可触发至少 2 类设备报警。
3. 地图页中，对应资产 marker 显示 active alert 告警态。
4. 点击 marker popup，可看到最近告警摘要。
5. 告警中心出现由模拟器/协议报警生成的告警。
6. 告警详情显示资产、设备、协议身份、位置、时间、来源 metadata。
7. 告警详情仍支持确认、备注、关闭。
8. 设备详情能看到最近告警摘要或跳转入口。
9. 多设备绑定资产场景下，地图仍只显示资产 marker，不重复显示设备 marker。

---

## 10. 风险与约束

| 风险 | 处理 |
| --- | --- |
| 现有报警链路已部分实现，容易重复造轮子 | 先做 Task 1 审计，再编码 |
| 告警类型映射过度扩张 | P0 只选 3-5 类常见报警 |
| 模拟器为了验收绕过 Gateway | 明确禁止，必须按协议接入 |
| 地图 UI 过度设计 | 只增强 marker 告警态和 popup 摘要 |
| 告警重复生成太多 | P0 做同资产/设备/类型 active alert 合并 |
| 真实视频不可播放影响验收 | v1.69 只验证通道和媒体 hint，不验证播放器 |

---

## 11. 后续版本衔接

- v1.70：设备接入诊断中心 MVP。
- v1.71：Unknown Device 到正式资产运营闭环增强。
- v1.72：系统配置中心第一阶段。
- v1.73：真实业务 Demo 场景打磨。

