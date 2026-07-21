# Product Runtime v1.73 Status

**状态:** Implemented，待人工验收  
**主题:** 设备型号与能力模板运行时一致性  
**范围:** Web / Backend API / Device Catalog / Command / Media / Ingestion Diagnostics / Demo 验证

## 完成内容

v1.73 将 `device_models.capabilities` 从“设备目录里可查看的信息”进一步接入到设备详情、资产指令和接入诊断的运行时解释中。

- 设备详情新增“型号能力 + 实例就绪条件”展示。
- 资产详情的资产指令区域新增命令可用性解释。
- 发起直播能力会同时说明型号能力、媒体通道和 CH1 fallback。
- 接入诊断中心新增设备型号、设备类型和型号能力摘要。
- Unknown Device 未认领前明确不展示型号能力，避免误认为平台已识别设备能力。
- System Settings 保持只读 Device Catalog，不新增配置编辑入口。

## API / 数据影响

- 未新增数据库表。
- `GET /ingestion-diagnostics` 正式设备行新增只读字段：
  - `model_code`
  - `device_type`
  - `capability_summary`
- Unknown Device 行上述字段为空或缺省；认领并建档前不参与型号能力判断。

## 测试结果

- `npm run test:unit -- DeviceDetail AssetDetail IngestionDiagnostics SystemSettings`
  - 4 个测试文件通过。
  - 22 条测试通过。
- `npm run build`
  - 前端生产构建通过。
- Docker 内 Go 测试：
  - `go test ./internal/...` 通过。

## 人工验收建议

1. 左上角版本显示 `v1.73`。
2. 打开设备详情，确认能看到型号能力摘要和实例就绪条件。
3. 查看有媒体通道的设备，确认视频能力、媒体通道和运行条件表达一致。
4. 打开资产详情，确认资产指令区域能解释立即定位、设置上报间隔、发起直播/停止直播的可用性。
5. 打开接入诊断中心，确认正式设备行能看到型号与能力上下文。
6. 查看 Unknown Device 行，确认未认领前不显示型号能力。

## 后续事项

- Vendor / Model / Protocol 的完整 CRUD 后续单独规划。
- 设备实例能力覆盖、复杂能力规则引擎、AI 自动诊断不属于 v1.73。
