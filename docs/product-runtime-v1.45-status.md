# Product Runtime v1.45 状态

日期：2026-07-18

## 1. 目标

v1.45 聚焦 JT/T 808 多报警事件闭环。

目标链路：

```text
JT/T 808 alarm flag -> gateway decode -> telemetry alarm hints -> events / alerts -> Web 告警列表 / 详情 / 处置 / 地图告警态
```

本版本不宣称完整支持 JT/T 808 全部报警位，只支持 OpenFMS 当前 demo 子集。

## 2. 本次完成

- `VERSION` 更新为 `v1.45`。
- 新增 JT/T 808 terminal alarm rule，将 telemetry 中的 alarm hints 转成业务 event / alert。
- P0 支持 4 类报警：
  - `sos`
  - `overspeed`
  - `power_off`
  - `vibration`
- alert/event 生成时补齐资产和设备上下文。
- 未关闭的同类型告警按 fingerprint 更新 `last_seen_at`，避免重复上报无限堆积告警。
- simulator `沪A1002` 路线增加 `vibration` 和 `power_off` alarm 点，原有 `overspeed` 和 `sos` 继续保留。
- 地图 marker 根据资产级 open alert 聚合显示红色告警态。
- Web 告警类型筛选和 i18n 补齐 P0 类型。
- 新增 `scripts/smoke-jtt808-alerts-v1.45.sh`。
- 新增事件类型迁移 `000032_v145_jtt808_alert_event_types`。

## 3. 保持不变

- 不做完整工单系统。
- 不做通知编排扩展。
- 不做 ADAS / DMS 厂商私有报警解析。
- 不做 JT/T 808 附件上传。
- 不做 1078 视频与报警附件联动。
- 不改变 gateway 的职责边界；gateway 仍只负责协议解析和标准化输出。

## 4. 自动化验证

建议在 Docker 环境执行：

```bash
docker compose -f deploy/docker-compose.yml up -d --build timescale redis backend gateway frontend
./scripts/smoke-jtt808-alerts-v1.45.sh
./scripts/smoke-ingestion-governance-v1.44.sh
docker run --rm -v "$PWD:/workspace" -w /workspace golang:1.26-alpine sh -lc '/usr/local/go/bin/go test ./internal/...'
```

## 5. 手动验收重点

1. 登录 Web，确认版本号为 `v1.45`。
2. 运行 `./scripts/smoke-jtt808-alerts-v1.45.sh` 或持续 simulator。
3. 打开告警列表，确认 `沪A1002` 出现多类 JT/T 808 告警。
4. 使用告警类型筛选：
   - SOS
   - 超速
   - 主电源断电
   - 震动 / 异动
5. 打开告警详情，确认资产、设备、位置、事件上下文存在。
6. 执行确认、备注、关闭，确认审计日志存在。
7. 打开地图，确认存在未关闭告警的 `沪A1002` marker / popup 使用红色告警态。
8. 关闭相关告警后刷新地图，确认红色告警态消失。

## 6. 后续建议

v1.46 建议进入业务 Demo Seed 与验收基线，把定位、轨迹、未知设备、设备绑定、多报警、告警处置整理成稳定可演示的商用车队场景。
