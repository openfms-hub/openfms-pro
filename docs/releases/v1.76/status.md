# Product Runtime v1.76 Status

**状态:** Implemented  
**主题:** 设备目录可维护配置  
**范围:** Backend API / Database Migration / Web / Audit Logs / 测试验证

## 完成内容

- 新增 `000041_v176_device_catalog_management` migration，为设备厂商补充启停状态与查询索引。
- 设备厂商支持新增、编辑、启停，写操作要求 `dictionary:write`。
- 设备型号支持新增、编辑、启停，覆盖厂商、型号编码、型号名称、设备类型、支持协议、能力模板 JSON 和状态。
- 设备目录写操作写入 Audit Logs，动作包括 `device_vendor.created`、`device_vendor.updated`、`device_model.created`、`device_model.updated`。
- System Settings 增加设备目录维护入口，保留型号详情查看能力。
- Add Device / Claim Unknown Device 继续复用统一设备型号目录。

## 验证记录

- `npm run test:unit -- SystemSettings MapSettings mapAdapter`
- `npm run build`
- Docker 内执行 `gofmt` 与 `go test ./internal/...`
- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `curl -fsS http://localhost:8080/ready`

## 人工验收建议

见 [plan.md](plan.md)。
