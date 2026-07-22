# Product Runtime v1.77 Status

**状态:** Implemented  
**主题:** 地图供应商配置校验增强  
**范围:** Backend API / Web / 测试验证

## 完成内容

- 地图供应商 API 返回 `required_secret_keys`、`missing_secret_keys`、`readiness` 和 `readiness_reason`。
- Readiness 覆盖 `ready`、`missing_credentials`、`disabled`、`placeholder`、`not_renderable`。
- Map Settings 展示缺失凭据、渲染模式、配置状态和可用性说明。
- 地图供应商配置弹窗按后端声明的 required secret keys 生成输入项。
- System Settings 地图配置总览同步展示默认供应商 readiness 摘要。

## 验证记录

- `npm run test:unit -- SystemSettings MapSettings mapAdapter`
- `npm run build`
- Docker 内执行 `gofmt` 与 `go test ./internal/...`
- `docker compose -f deploy/docker-compose.yml --profile demo up -d --build backend frontend gateway simulator`
- `curl -fsS http://localhost:8080/ready`

## 人工验收建议

见 [plan.md](plan.md)。
