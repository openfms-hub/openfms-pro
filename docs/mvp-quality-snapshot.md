# OpenFMS MVP 质量快照 — 接管确认

**日期:** 2026-06-25
**审查方式:** 全量代码审查（环境未安装 Go/Node/Docker，无法实跑构建和测试）
**审查范围:** docker-compose.yml、Dockerfiles、Go 后端/网关全源码、React 前端全源码、测试、文档、CI

---

## 1. 运行状态

### 架构完整性 ✅

Docker Compose 配置结构合理，覆盖全栈 6 个服务：

| 服务 | 镜像/构建 | 端口 | 健康检查 | depends_on |
|------|-----------|------|----------|------------|
| timescale | timescale/timescaledb-ha:pg16 | 5432 | ✅ pg_isready | — |
| redis | redis:7-alpine | 6379 | ✅ redis-cli ping | — |
| gateway | 多阶段 Go 构建 | 7611, 1078, 8201 | — | redis (healthy) |
| backend | 多阶段 Go 构建 | 8080 | — | timescale+redis (healthy) |
| frontend | node→nginx 多阶段 | 80 | — | backend |
| simulator | 多阶段 Go 构建 (profile: dev/demo) | — | — | gateway |

- 所有服务 `restart: unless-stopped` ✅
- 健康检查 + `condition: service_healthy` 依赖链正确 ✅
- Simulator 通过 `--profile demo` 隔离，不污染生产 ✅
- Backend 启动时自动执行 DB 迁移 + 种子数据 ✅
- Nginx 配置：SPA fallback + `/api/` 反向代理（含 WebSocket upgrade）✅

### 未能实跑验证 ⚠️

当前环境未安装 Go、Node.js、Docker，无法实际执行 `docker compose up --build`。以上评估基于配置文件和代码审查。M4 完成报告记录 `go vet`/`go build`/`go test`（111 tests）/`npm run build` 均通过，但本次无法独立复验。

**建议：** 接管后在一台安装了 Docker 的机器上执行首次 `docker compose up --build` 验证。

---

## 2. 已知 Bugs 与问题

### 🔴 P0 — WebSocket 消息类型不匹配（实时地图不工作）

**这是最严重的问题，直接影响 MVP 核心功能。**

后端 WS Hub (`internal/service/ws/hub.go:114`) 发送的消息类型：
```
{"type": "telemetry", ...}    // 遥测
{"type": "alert", ...}        // 告警
{"type": "device_status", ...}// 设备状态
```

前端 `useWebSocket.ts` (第 5 行) 期望的类型：
```typescript
type: 'location' | 'alert' | 'status'
```

前端 `useRealtimePositions` (第 59 行) 检查 `msg.type === 'location'`，但后端发送的是 `"telemetry"`，**永远不会匹配**。

**影响：** 地图页面无法接收实时车辆位置，MVP 的核心展示功能失效。

**修复：** 统一前后端 WS 消息类型。建议后端改为 `"location"` / `"alert"` / `"status"`（或前端改为 `"telemetry"` / `"alert"` / `"device_status"`）。

### 🔴 P0 — Alert 确认 API 路径和方法不匹配

后端路由 (`router.go:92`)：
```go
r.Patch("/{id}/ack", alertH.Acknowledge)
```

前端调用 (`api/client.ts:122`)：
```typescript
return api.put(`/alerts/${id}/acknowledge`)
```

方法（PATCH vs PUT）和路径（`ack` vs `acknowledge`）都不匹配，**告警确认会 404**。

**修复：** 统一为 `PATCH /alerts/{id}/ack` 或 `PUT /alerts/{id}/acknowledge`。

### 🟡 P1 — 权限名称体系不一致

中间件 (`middleware.go:113-120`) 检查的权限名：
```
fleet.view, fleet.manage, device.view, device.manage, user.view, user.manage, ...
```

种子数据 (`000004_seed_data.up.sql:11-27`) 创建的权限名：
```
device:read, device:write, fleet:read, fleet:write, vehicle:read, ...
```

**两套命名完全不一致。** 中间件的 `loadPermissions` 会遍历 `knownPermissions` 列表逐个查询，由于名称不匹配，**admin 用户在中间件层面会加载到零个权限**（除非将来添加 `system.admin` 种子数据，当前种子中也没有）。

**当前影响有限**——因为路由未使用 `RequirePermission()` 做端点级拦截，只做了 `PermissionMiddleware`（加载权限到 context 但不阻断）。但如果后续启用细粒度权限控制，系统会完全失效。

**修复：** 统一权限命名。建议中间件改为从 DB 动态加载用户权限，而非硬编码列表。

### 🟡 P1 — CORS 配置违反规范

`router.go:26-27`：
```go
AllowedOrigins:   []string{"*"},
AllowCredentials: true,
```

CORS 规范不允许 `*` origin 与 `AllowCredentials: true` 同时使用。浏览器会拒绝带凭据的跨域请求。

**修复：** 生产环境使用具体 origin 列表，或设置 `AllowCredentials: false`。

### 🟡 P1 — Geofence geometry 类型不匹配

Legacy MVP API 文档（现已归档为 `docs/archive/legacy-mvp-api.md`）和前端类型定义 `geometry: any`（预期 GeoJSON 对象），但后端 handler (`alert_geofence.go:89-90`) 将 `geometry` 解码为 `string`。

**影响：** 前端发送 GeoJSON 对象时后端无法正确解析。

### 🟢 P2 — 代码质量问题（不影响运行）

- `cmd/backend/main.go:99-109` — 手写 `itoa()` 函数而非使用 `strconv.Itoa`（功能正确但不必要）
- `cmd/backend/adapters.go:92` — `var _ uuid.UUID` 无用代码（uuid 已在函数内使用）
- `internal/gateway/server/server.go:83` — `err == io.EOF` 应使用 `errors.Is(err, io.EOF)`

### 未发现的问题 ✅

- 代码中无 TODO/FIXME/HACK 标记
- 协议编解码层（JT/T 808、JT/T 1078、Teltonika FMB）代码完整，有充分测试
- 数据库迁移逻辑正确（事务 + 版本追踪）
- JWT 认证流程完整（access + refresh token）
- Redis pub/sub 数据流正确：gateway → telemetry:* / alerts:* → backend WS hub → frontend

---

## 3. 测试覆盖

### Go 后端 ✅

| 测试文件 | 测试函数数 | 覆盖范围 |
|----------|-----------|----------|
| `internal/gateway/codec/jtt808/codec_test.go` | 17 | JT/T 808 编解码 |
| `internal/gateway/codec/jtt1078/codec_test.go` | 28 | JT/T 1078 编解码 |
| `internal/gateway/codec/teltonikafmb/codec_test.go` | 17 | Teltonika FMB 编解码 |
| `internal/service/alert/alert_test.go` | 15 | 告警规则引擎 |
| `internal/service/auth/auth_test.go` | 36 | JWT + 认证逻辑 |
| `test/integration/integration_test.go` | 4 | 协议端到端流程 |
| **合计** | **117** | |

**覆盖分析：**
- 协议编解码层：覆盖充分 ✅
- 认证/JWT：覆盖充分 ✅
- 告警引擎：覆盖充分 ✅
- API handlers：**无测试** ⚠️
- Repository 层：**无测试** ⚠️
- WebSocket hub：**无测试** ⚠️
- 配置/迁移：**无测试** ⚠️

M4 报告记录 111 tests pass（117 含 helper 函数），但本次无法独立复验。

### 前端 ❌

- `package.json` 中无测试框架（无 jest/vitest）
- 0 个前端测试
- CI 只跑 `npm run lint` + `npm run build`，不跑测试

### CI ✅

GitHub Actions (`.github/workflows/ci.yml`) 三阶段：
- Go: `go vet` → `go build` → `go test -v`
- Frontend: `npm run lint` → `npm run build`
- Docker: `docker compose config` 校验

---

## 4. 文档完整性

| 文档 | 状态 | 备注 |
|------|------|------|
| README.md | ✅ | 快速开始、架构图、端口表、技术栈、开发指南 |
| docs/api.md | ✅ | API 文档入口，当前活跃契约指向 `docs/api-contract-v1.md` |
| docs/archive/legacy-mvp-api.md | ✅ | 旧 MVP API 参考归档 |
| docs/architecture.md | ✅ | 21KB，系统设计文档 |
| docs/protocol-abstraction.md | ✅ | 23KB，协议编解码设计 |
| docs/dev-environment.md | ✅ | 本地开发指南、项目结构、添加新协议指南 |
| CONTRIBUTING.md | ✅ | 代码规范、提交规范、PR 流程 |
| .env.example | ✅ | 所有环境变量已文档化 |
| LICENSE | ✅ | Apache 2.0 |
| M0-M5 历史归档 | ✅ | 旧 AI 里程碑文档已归档到 `docs/archive/legacy-ai-milestones/` |
| CI 工作流 | ✅ | GitHub Actions 配置 |

**缺失文档（非 blocker）：**
- CHANGELOG / 版本发布说明
- 安全加固指南（生产部署安全清单）
- 性能基准 / 容量规划

---

## 总结

### 可接管状态：条件性就绪

MVP 代码结构完整，架构设计合理，协议层和认证层质量高，文档齐全。但存在 **2 个 P0 级 bug** 会导致核心功能（实时地图、告警确认）失效，应在接管后优先修复。

### Quick-Fix 优先级

| 优先级 | 问题 | 修复工作量 |
|--------|------|-----------|
| P0 | WS 消息类型不匹配（telemetry→location, device_status→status） | ~30min |
| P0 | Alert 确认 API 方法/路径不匹配 | ~15min |
| P1 | 权限命名不一致 | ~1h |
| P1 | CORS `*` + credentials 冲突 | ~5min |
| P1 | Geofence geometry 类型不匹配 | ~30min |
| P2 | 代码质量问题 | ~30min |

### 建议接管后行动计划

1. **立即修复 2 个 P0 bug**（预计 1 小时）
2. **修复 P1 bug**（预计 2 小时）
3. **在装有 Docker 的机器上执行首次全栈验证**
4. **补充 API handler 和 repository 层测试**
5. **添加前端测试框架（Vitest）**
6. **推进 post-MVP 功能**
