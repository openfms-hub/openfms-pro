# Product Runtime v1.77 地图供应商配置校验增强计划

**状态:** Planned  
**范围:** Backend API / Web Map Settings / System Settings / 测试验证  
**文档位置:** `docs/releases/v1.77/plan.md`

## 1. 版本目标

v1.77 的目标是让 Google、高德、百度等地图供应商配置状态更可解释，避免“配置了但不能用”的灰色状态。

本版本重点回答：

> 某个地图供应商当前为什么可选、为什么不可选、缺少哪些凭据、使用什么渲染模式？

## 2. 实现范围

- 后端返回每个地图供应商的 required secret keys。
- 后端返回配置 readiness：
  - `ready`
  - `missing_credentials`
  - `disabled`
  - `placeholder`
  - `not_renderable`
- Map Settings 页面展示缺失凭据、渲染模式和可选原因。
- System Settings 总览同步显示地图配置 readiness。

## 3. 非目标

v1.77 不做：

- 接入真实 Google / 高德 / 百度 SDK。
- 自动验证 API Key 是否真实有效。
- 坐标纠偏算法重构。
- 地图 UI 大改版。

## 4. 人工验收点

1. Map Settings 中每个供应商能看到 readiness。
2. 未配置 API Key 的 Google / 高德 / 百度不能设为默认，并能看到缺失字段。
3. 配置凭据后 readiness 变为可选或 placeholder。
4. System Settings 能看到默认地图供应商的 readiness 摘要。
