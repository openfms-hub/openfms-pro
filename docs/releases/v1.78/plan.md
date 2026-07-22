# Product Runtime v1.78 MapAdapter 能力契约固化计划

**状态:** Planned  
**范围:** Web MapAdapter / Map / Track / Geofence Preview / 文档 / 测试验证  
**文档位置:** `docs/releases/v1.78/plan.md`

## 1. 版本目标

v1.78 的目标是固化 Web 地图能力契约，让地图页、轨迹页、围栏预览都通过统一 MapAdapter 能力边界工作。

本版本重点回答：

> 当未来切换 Google、高德、百度等地图引擎时，哪些地图能力必须保持一致？

## 2. 实现范围

- MapAdapter 增加 capabilities 描述。
- 能力覆盖：
  - marker
  - popup
  - polyline
  - polygon
  - fit bounds
  - navigation controls
  - coordinate correction hint
- Map / Track 页面显示当前 adapter readiness 和渲染模式提示。
- 围栏页面保留地图预览能力边界，不引入完整编辑器。
- 增加 MapAdapter 单元测试。

## 3. 非目标

v1.78 不做：

- 完整围栏绘制编辑器。
- 真实 Google / 高德 / 百度 SDK。
- 地图聚合、热力图、海量点优化。
- UI 大改版。

## 4. 人工验收点

1. 地图页仍能显示资产 marker、popup 和图例。
2. 轨迹页仍能显示轨迹线、起终点和回放 marker。
3. 当前地图供应商为 placeholder 时，页面有明确提示。
4. 切换地图供应商后，地图基础能力不破坏。
