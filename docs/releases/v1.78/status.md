# Product Runtime v1.78 Status

**状态:** Implemented  
**主题:** MapAdapter 能力契约固化  
**范围:** Web / 文档 / 测试验证

## 完成内容

- MapAdapter 增加 `getCapabilities()` 能力契约。
- 能力契约覆盖 marker、popup、polyline、polygon、fit bounds、navigation control 和坐标纠偏提示。
- MapLibre adapter 返回当前渲染模式和基础能力。
- Map 页面在 placeholder / fallback 场景下显示运行时提示，保留资产 marker 与 popup。
- Track History 页面在 placeholder / fallback 场景下显示运行时提示，保留轨迹线与回放能力。
- 增加 MapAdapter 单元测试，固化能力契约。

## 验证记录

- `npm run test:unit -- SystemSettings MapSettings mapAdapter`
- `npm run build`
- Docker 内执行 `gofmt` 与 `go test ./internal/...`
- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `curl -fsS http://localhost:8080/ready`

## 人工验收建议

见 [plan.md](plan.md)。
