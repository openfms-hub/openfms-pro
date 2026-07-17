# Product Runtime v1.32 状态

日期：2026-07-17

## 1. 当前状态

Product Runtime v1.32 聚焦 Unknown Device 到 Device 入库流程。

本版本目标：

- `VERSION` 更新为 `v1.32`。
- Unknown Device Claim 新建设备时，设备型号改为标准下拉模板。
- 型号选择自动带出设备类型和默认协议。
- 协议仍允许根据网关观测结果进行调整。
- Claim 成功后继续提供进入设备详情的入口。

## 2. 边界

v1.32 不做：

- 不做完整设备型号库管理。
- 不做批量 Claim。
- 不做协议解析深度扩展。
- 不做网关运行态大屏。

## 3. 自动化验证

计划完成：

| 项目 | 状态 |
|---|---|
| Web UnknownDevices tests | 通过 |
| Web version tests | 通过 |
| Web build | 通过 |
| Docker backend/frontend smoke | 通过 |

验证命令：

```bash
cd web
npm run test:unit -- src/test/pages/UnknownDevices.test.tsx src/test/version.test.ts
npm run build
cd ..
docker compose -f deploy/docker-compose.yml up -d --build backend frontend
curl -fsS http://localhost:8080/ready
docker exec deploy-frontend-1 sh -lc 'grep -o "v1\.32" /usr/share/nginx/html/assets/index-*.js | head -n 5'
```

## 4. 手动验收重点

1. 左上角版本号显示 `v1.32`。
2. Unknown Devices 点击 Claim 后，型号是下拉选择。
3. 选择型号后，设备类型自动变化，协议默认带出。
4. 填写设备名称后可 Claim 为新设备。
5. Claim 成功后可进入设备详情继续完善档案。
