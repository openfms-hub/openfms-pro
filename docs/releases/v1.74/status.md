# Product Runtime v1.74 Status

**状态:** Implemented，待人工验收  
**主题:** 资产 Marker 规则持久化与地图应用  
**范围:** Backend API / Database Migration / Web / System Settings / Map / Demo Seed / 测试验证

## 完成内容

v1.74 将 System Settings 中原本静态展示的 Asset Marker Rules 升级为租户级运行配置，并让实时地图使用这些规则渲染资产 marker。

- 新增 `asset_marker_rules` 表和默认 demo seed。
- 新增 `GET /asset-marker-rules` 与 `PUT /asset-marker-rules`。
- Marker rules 写入要求 `dictionary:write` 和 tenant-wide scope。
- 批量保存 marker rules 时写入审计日志。
- System Settings 支持查看、编辑、保存和恢复默认规则。
- Map 页面根据资产状态解析 `state_key`，使用规则中的颜色和 icon key 渲染 marker。
- Map 页面新增 marker 图例，解释当前生效规则。
- 地图资产面板中的状态颜色与 marker 规则保持一致。

## 非目标确认

本版本没有引入：

- 自定义图片上传。
- 复杂规则表达式。
- 地图聚合、热力图。
- 多组织规则继承。
- 地图 SDK 深度改造。
- 轨迹 / 围栏地图重构。

## API / 数据影响

- 新增表：`asset_marker_rules`。
- 新增 API：
  - `GET /asset-marker-rules`
  - `PUT /asset-marker-rules`
- 新增审计动作：
  - `asset_marker_rules.replaced`

## 测试结果

- `npm run test:unit -- SystemSettings MapPage`
  - 2 个测试文件通过。
  - 15 条测试通过。
- `npm run build`
  - 前端生产构建通过。
- Docker 内 Go 测试：
  - `go test ./internal/...` 通过。

## 人工验收建议

1. 左上角版本显示 `v1.74`。
2. 打开 System Settings，确认 Asset Marker Rules 是可编辑表格，不再是静态占位卡片。
3. 修改 `alert_active` 或 `offline` 的颜色并保存，刷新后确认仍保留。
4. 打开 Audit Logs，确认保存 marker rules 会写入 `asset_marker_rules.replaced`。
5. 打开 Map，确认地图右下角出现 marker 图例。
6. 地图上有未关闭告警的资产 marker 使用告警规则颜色。
7. 修改规则颜色后刷新地图，确认 marker 与图例使用新颜色。
8. 组织范围切换后，地图仍只按资产唯一展示，不因多设备绑定重复出现。
