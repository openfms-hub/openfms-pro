# OpenFMS Releases

版本计划、状态和路线图入口。后续新版本优先使用 `docs/releases/vX.YY/plan.md` 和 `docs/releases/vX.YY/status.md`。

## 当前执行路线

- [v1.87-v1.89 无实物设备阶段路线图](v1.87-v1.89-roadmap.md)：当前无真实设备，先完善接入生命周期、遥测正确性、持续运行与恢复能力。
- [v1.87 注册、鉴权与重连生命周期计划](v1.87/plan.md) / [状态](v1.87/status.md) / [迁移交接](v1.87/handoff.md)：已合并并推送；自动验证不替代人工验收。
- [v1.88 遥测正确性与中断边界计划](v1.88/plan.md) / [状态](v1.88/status.md) / [设计](v1.88/design.md)：实现及隔离中断测试已合并并推送；确认 best-effort 交付缺口。
- [v1.89 持续运行与恢复验收计划](v1.89/plan.md) / [状态](v1.89/status.md)：已合并并推送，VERSION 为 v1.89；10 台/30 分钟及部分恢复场景有证据，50 台/2 小时与浏览器人工验收未完成。
- [v1.90 中断交付与运行可观测性计划](v1.90/plan.md) / [状态](v1.90/status.md)：短窗故障矩阵 7/7 gap=0、Task 4 诊断探针/重试决策（持久重试 no-go）、Task 5 的 50 台/2 小时长测（78100/78100，gap=0）与 Task 6 自动化回归已合并，VERSION 为 v1.90；共享 deploy 栈已更新且交付门禁通过；浏览器验收（自动化执行）部分通过，5 项失败、1 项阻塞，原因待查，见 [v1.90 状态](v1.90/status.md)。长测限制：Timescale 实际 PGDATA 与 Compose 卷挂载路径不一致，卷耐久性未被证明。前置修复均已合并；见 [收敛交接](v1.90/handoffs/consolidation-2026-11-19.md)、[故障矩阵交接](v1.90/handoffs/fault-matrix-2026-11-26.md)、[smoke 审计交接](v1.90/handoffs/smoke-audit-2026-11-26.md) 与 [重试决策交接](v1.90/handoffs/retry-decision-2026-11-26.md)。
- [v1.91 多地图支持计划（高德、百度、Google）](v1.91/plan.md) / [状态](v1.91/status.md)：Task 2–7 已合并并推送；高德、百度用真实 Key 验证，Google 真实 Key 部分验证（SDK、底图、标记、弹窗）；轨迹线、围栏、缩放待人工验收；design 主线审核有条件通过，收口阻塞项见 plan 第 10 节。
- [v1.92 地图凭据安全与数据遗留收尾计划草案](v1.92/plan.md)：草案待审核；承接 `secret_config` 加密、`display_position` 退出评估、轨迹脏点来源排查三项。

v1.85 真实设备型号/固件验收仍未完成；模拟测试和 v1.86 协议加固不能替代该项验收。

## Current Runtime Sequence

现有历史版本文档暂保留在 `docs/` 根目录，通过本索引归类。

- [Product Runtime v1 Status](../product-runtime-v1-status.md)
- [Product Runtime v1.1 Status](../product-runtime-v1.1-status.md)
- [Product Runtime v1.2 Plan](../product-runtime-v1.2-plan.md) / [Status](../product-runtime-v1.2-status.md)
- [Product Runtime v1.3 Plan](../product-runtime-v1.3-plan.md) / [Status](../product-runtime-v1.3-status.md)
- [Product Runtime v1.4 Status](../product-runtime-v1.4-status.md)
- [Product Runtime v1.5 Status](../product-runtime-v1.5-status.md)
- [Product Runtime v1.6 Status](../product-runtime-v1.6-status.md)
- [Product Runtime v1.7 Status](../product-runtime-v1.7-status.md)
- [Product Runtime v1.8 Status](../product-runtime-v1.8-status.md)
- [Product Runtime v1.9 Status](../product-runtime-v1.9-status.md)
- [Product Runtime v1.10 Status](../product-runtime-v1.10-status.md)
- [Product Runtime v1.11 Status](../product-runtime-v1.11-status.md)
- [Product Runtime v1.12 Status](../product-runtime-v1.12-status.md)
- [Product Runtime v1.13 Status](../product-runtime-v1.13-status.md)
- [Product Runtime v1.14 Status](../product-runtime-v1.14-status.md)
- [Product Runtime v1.15 Status](../product-runtime-v1.15-status.md)
- [Product Runtime v1.16 Status](../product-runtime-v1.16-status.md)
- [Product Runtime v1.17 Status](../product-runtime-v1.17-status.md)
- [Product Runtime v1.18 Status](../product-runtime-v1.18-status.md)
- [Product Runtime v1.19 Status](../product-runtime-v1.19-status.md)
- [Product Runtime v1.20 Status](../product-runtime-v1.20-status.md)
- [Product Runtime v1.21 Status](../product-runtime-v1.21-status.md)
- [Product Runtime v1.22 Status](../product-runtime-v1.22-status.md)
- [Product Runtime v1.23 Status](../product-runtime-v1.23-status.md)
- [Product Runtime v1.24 Status](../product-runtime-v1.24-status.md)
- [Product Runtime v1.25 Status](../product-runtime-v1.25-status.md)
- [Product Runtime v1.26 Status](../product-runtime-v1.26-status.md)
- [Product Runtime v1.27 Status](../product-runtime-v1.27-status.md)
- [Product Runtime v1.28-v1.32 Roadmap](../product-runtime-v1.28-v1.32-roadmap.md)
- [Product Runtime v1.28 Status](../product-runtime-v1.28-status.md)
- [Product Runtime v1.29 Status](../product-runtime-v1.29-status.md)
- [Product Runtime v1.30 Status](../product-runtime-v1.30-status.md)
- [Product Runtime v1.31 Status](../product-runtime-v1.31-status.md)
- [Product Runtime v1.32 Status](../product-runtime-v1.32-status.md)
- [Product Runtime v1.33 Status](../product-runtime-v1.33-status.md)
- [Product Runtime v1.34 Status](../product-runtime-v1.34-status.md)
- [Product Runtime v1.35 Status](../product-runtime-v1.35-status.md)
- [Product Runtime v1.36 Status](../product-runtime-v1.36-status.md)
- [Product Runtime v1.36.1 Status](../product-runtime-v1.36.1-status.md)
- [Product Runtime v1.36.2 Status](../product-runtime-v1.36.2-status.md)
- [Product Runtime v1.36.3 Status](../product-runtime-v1.36.3-status.md)
- [Product Runtime v1.36.4 Status](../product-runtime-v1.36.4-status.md)
- [Product Runtime v1.37 Status](../product-runtime-v1.37-status.md)
- [Product Runtime v1.38 Status](../product-runtime-v1.38-status.md)
- [Product Runtime v1.39 Status](../product-runtime-v1.39-status.md)
- [Product Runtime v1.40 Status](../product-runtime-v1.40-status.md)
- [Product Runtime v1.41 Status](../product-runtime-v1.41-status.md)
- [Product Runtime v1.42 Status](../product-runtime-v1.42-status.md)
- [Product Runtime v1.43 Plan](../product-runtime-v1.43-plan.md) / [Status](../product-runtime-v1.43-status.md)
- [Product Runtime v1.44 Plan](../product-runtime-v1.44-plan.md) / [Status](../product-runtime-v1.44-status.md)
- [Product Runtime v1.45 Plan](../product-runtime-v1.45-plan.md) / [Status](../product-runtime-v1.45-status.md)
- [Product Runtime v1.46 Plan](../product-runtime-v1.46-plan.md) / [Status](../product-runtime-v1.46-status.md)
- [Product Runtime v1.47 Plan](../product-runtime-v1.47-plan.md) / [Status](../product-runtime-v1.47-status.md)
- [Product Runtime v1.48-v1.50 Roadmap](../product-runtime-v1.48-v1.50-roadmap.md)
- [Product Runtime v1.48 Status](../product-runtime-v1.48-status.md)
- [Product Runtime v1.49 Status](../product-runtime-v1.49-status.md)
- [Product Runtime v1.50 Status](../product-runtime-v1.50-status.md)
- [Product Runtime v1.51-v1.53 Roadmap](../product-runtime-v1.51-v1.53-roadmap.md)
- [Product Runtime v1.51 Status](../product-runtime-v1.51-status.md)
- [Product Runtime v1.52 Status](../product-runtime-v1.52-status.md)
- [Product Runtime v1.53 Status](../product-runtime-v1.53-status.md)
- [Product Runtime v1.54 Plan](../product-runtime-v1.54-plan.md) / [Status](../product-runtime-v1.54-status.md)
- [Product Runtime v1.55 Plan](../product-runtime-v1.55-plan.md) / [Status](../product-runtime-v1.55-status.md)
- [Product Runtime v1.56 Plan](../product-runtime-v1.56-plan.md) / [Status](../product-runtime-v1.56-status.md)
- [Product Runtime v1.57 Plan](../product-runtime-v1.57-plan.md) / [Status](../product-runtime-v1.57-status.md)
- [Product Runtime v1.58 Plan](../product-runtime-v1.58-plan.md) / [Status](../product-runtime-v1.58-status.md)
- [Product Runtime v1.59 Plan](../product-runtime-v1.59-plan.md) / [Status](../product-runtime-v1.59-status.md)
- [Product Runtime v1.60 Plan](../product-runtime-v1.60-plan.md) / [Status](../product-runtime-v1.60-status.md)
- [Product Runtime v1.61 Plan](../product-runtime-v1.61-plan.md) / [Status](../product-runtime-v1.61-status.md)
- [Product Runtime v1.62 Plan](../product-runtime-v1.62-plan.md) / [Status](../product-runtime-v1.62-status.md)
- [Product Runtime v1.63 Plan](../product-runtime-v1.63-plan.md) / [Status](../product-runtime-v1.63-status.md)
- [Product Runtime v1.64 Plan](../product-runtime-v1.64-plan.md) / [Status](../product-runtime-v1.64-status.md)
- [Product Runtime v1.65 Plan](../product-runtime-v1.65-plan.md) / [Status](../product-runtime-v1.65-status.md)
- [Product Runtime v1.66 Plan](../product-runtime-v1.66-plan.md) / [Status](../product-runtime-v1.66-status.md)
- [Product Runtime v1.67 Plan](../product-runtime-v1.67-plan.md) / [Status](../product-runtime-v1.67-status.md)
- [Product Runtime v1.68 Plan](../product-runtime-v1.68-plan.md) / [Status](../product-runtime-v1.68-status.md)
- [Product Runtime v1.69 Plan](v1.69/plan.md) / [Status](v1.69/status.md)
- [Product Runtime v1.70 Plan](v1.70/plan.md) / [Status](v1.70/status.md)
- [Product Runtime v1.71 Plan](v1.71/plan.md) / [Status](v1.71/status.md)
- [Product Runtime v1.72 Plan](v1.72/plan.md) / [Status](v1.72/status.md)
- [Product Runtime v1.73 Plan](v1.73/plan.md) / [Status](v1.73/status.md)
- [Product Runtime v1.74 Plan](v1.74/plan.md) / [Status](v1.74/status.md)
- [Product Runtime v1.75 Plan](v1.75/plan.md) / [Status](v1.75/status.md)
- [Product Runtime v1.76 Plan](v1.76/plan.md) / [Status](v1.76/status.md)
- [Product Runtime v1.77 Plan](v1.77/plan.md) / [Status](v1.77/status.md)
- [Product Runtime v1.78 Plan](v1.78/plan.md) / [Status](v1.78/status.md)
- [Product Runtime v1.79 Plan](v1.79/plan.md) / [Status](v1.79/status.md)
- [Product Runtime v1.80 Plan](v1.80/plan.md)
- [Product Runtime v1.81 Plan](v1.81/plan.md) / [Status](v1.81/status.md)
- [Product Runtime v1.82 Plan](v1.82/plan.md) / [Status](v1.82/status.md)
- [Product Runtime v1.83 Plan](v1.83/plan.md) / [Status](v1.83/status.md)
- [Product Runtime v1.84 Plan](v1.84/plan.md) / [Status](v1.84/status.md)
- [Product Runtime v1.85 Plan](v1.85/plan.md)
- [Product Runtime v1.86 Plan](v1.86/plan.md) / [Status](v1.86/status.md)

## New Release Structure

```text
docs/releases/
  v1.69/
    plan.md
    status.md
  v1.70/
    plan.md
    status.md
  v1.71/
    plan.md
    status.md
  v1.72/
    plan.md
    status.md
  v1.73/
    plan.md
    status.md
  v1.74/
    plan.md
    status.md
  v1.75/
    plan.md
    status.md
  v1.76/
    plan.md
    status.md
  v1.77/
    plan.md
    status.md
  v1.78/
    plan.md
    status.md
  v1.79/
    plan.md
    status.md
  v1.80/
    plan.md
    status.md
  v1.81/
    plan.md
    status.md
  v1.82/
    plan.md
    status.md
  v1.83/
    plan.md
    status.md
  v1.84/
    plan.md
    status.md
  v1.85/
    plan.md
    status.md
  v1.86/
    plan.md
    status.md
```

## Release Document Checklist

- 版本目标
- 背景和问题
- 实现范围
- 非目标
- 数据/API/协议影响
- 测试要求
- Docker 更新要求
- 人工验收点
- 实际实现状态

## Demo Acceptance Center Rule

`Demo 验收中心` 的产品定位是 **开发与交付验收入口**。

后续版本可以增强它的场景验收、前置条件检查、失败定位、排查入口和自动化 smoke test 结果展示；但不应把它作为普通业务 CRUD 模块扩展，也不应替代 Dashboard、资产工作台、命令中心或报表中心。

## Historical Detailed Plans

早期 v1.1-v1.28 左右的部分详细设计和实施计划保留在 [Superpowers Planning Archive](../superpowers/README.md)。

这些文档只作为历史参考；后续新版本计划应写入 `docs/releases/vX.YY/`。
