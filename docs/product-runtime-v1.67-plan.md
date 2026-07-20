# Product Runtime v1.67 资产图标与 Marker 规则 MVP 计划

## 背景

OpenFMS 的定位是多形态 IoT 资产管理平台，地图 marker 不能长期只是一颗颜色点。v1.67 的目标不是做完整图标配置中心，而是先建立资产 marker 的规则入口。

## 目标

- 将地图 marker 的颜色、标签、状态从散落样式中收敛为规则函数。
- marker DOM 输出稳定的 `data-asset-type` 和 `data-status`。
- 当前先用轻量文本标签表达资产类型：
  - Vehicle: `V`
  - Truck: `T`
  - Bus: `B`
  - Ship: `S`
  - Drone: `D`
  - Person / Pet: `P`
- 告警资产仍以红色高亮。
- 后续可接入配置中心，替换为自定义图标或图片资源。

## 非目标

- 不做完整资产图标配置中心。
- 不做图标上传。
- 不做按租户自定义 marker 规则。
- 不引入第三方图标库或大规模 UI 改版。

## 验收点

- 地图页 marker 仍正常显示。
- 告警资产 marker 红色高亮。
- 车辆资产 marker 显示 `V` 标签。
- marker DOM 有稳定的 `data-asset-type` / `data-status`，便于后续规则扩展。
