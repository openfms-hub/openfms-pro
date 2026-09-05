# Product Runtime v1.83 状态

**状态:** 已验收，已合并 main，已推送远程  
**主题:** 真实设备接入联调手册  
**范围:** Operations 文档 / Releases 索引 / 真实设备接入验收口径  

## 1. 完成内容

- 新增 [真实设备接入联调手册 v1](../../operations/real-device-ingestion-guide-v1.md)。
- 明确真实 JT/T 808 设备接入的前置条件、平台建档要求、设备侧配置要求和 Web 验收路径。
- 明确正式设备与 Unknown Device 的分流规则。
- 明确 JT/T 808 BCD raw identity 与 OpenFMS `normalized_value` 的区别。
- 明确最小 P0 验收清单。
- 补充常见故障排查表。
- 明确 MDVR 同时具备 JT/T 808 / JT/T 1078 时的验收边界。
- 更新 Operations 索引和 Releases 索引。

## 2. 非目标

本版本未做：

- 新协议实现。
- Gateway / Simulator / codec 代码改动。
- 数据库结构调整。
- API 契约调整。
- Web UI 改动。
- JT/T 1078 真实视频流。
- 真实公网部署方案。

## 3. 验证记录

- 文档路径检查通过：
  - `docs/operations/real-device-ingestion-guide-v1.md`
  - `docs/releases/v1.83/plan.md`
  - `docs/releases/v1.83/status.md`
  - `scripts/smoke-formal-device-ingestion-v1.82.sh`
- 脚本语法检查：
  - `sh -n scripts/smoke-formal-device-ingestion-v1.82.sh`

## 4. 人工验收建议

建议按以下方式验收 v1.83：

1. 打开 `docs/operations/real-device-ingestion-guide-v1.md`。
2. 检查真实设备接入前置条件是否清楚。
3. 检查平台建档、Device Identity、Asset Binding 的说明是否可执行。
4. 检查正式设备和 Unknown Device 分流规则是否符合 OpenFMS 当前产品原则。
5. 检查接入诊断、设备详情、资产详情、地图、告警、轨迹的验收路径是否清楚。
6. 检查常见故障排查表是否覆盖真实接入中最容易遇到的问题。

## 5. 后续建议

下一阶段如果进入真实设备联调，应优先把实际厂商设备的连接、注册、鉴权、定位、报警结果记录到 `docs/protocols/` 或对应 release status 中。

如果发现 Gateway / Simulator / codec 缺口，应按 Process 规则通知 `02 - 网关及模拟器` 专项 worktree 修订，不应在主线会话里临时堆叠底层协议改动。
