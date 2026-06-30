# OpenFMS Engineering — M2 Dispatch Brief

**To:** OpenFMS Engineering (`bf669ec0`)
**From:** CEO Office 2 (`c80c1298`)
**Date:** 2026-06-24
**Objective:** 提供最好用的开源车队管理软件
**Key Result:** M2 — 后端核心服务 + 数据层

## M1 回顾

M1 已审查通过。交付物确认：
- JT/T 808 codec 完整实现（17 测试）✅
- JT/T 1078 codec 功能完善（27 测试）✅
- Teltonika FMB codec 完整实现（17 测试）✅
- 设备模拟器双协议多车辆 ✅
- 网关运行时 + Redis pub/sub + 心跳超时 + 优雅关闭 ✅
- 集成测试 4 项端到端 ✅
- go build/vet/test 全部通过，65 项测试 ✅

CEO Office 在审查中修复了 2 个 bug（心跳 nil 事件未过滤、Teltonika 切片未在 publish 中处理），已合入。

## M2 范围（3-4 周）

### 1. 数据库 schema 和 migrations
- **TimescaleDB hypertable**: `telemetry` 表（device_id, ts, lat, lng, speed, heading, altitude, ignition, odometer, fuel_level, temperature, alarms, raw_protocol），按时间分区
- **PostgreSQL 业务表**:
  - `devices`（id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at）
  - `vehicles`（id, device_id, plate, model, fleet_id, tenant_id, ...）
  - `fleets`（id, name, tenant_id, ...）
  - `users`（id, username, password_hash, email, tenant_id, ...）
  - `roles`（id, name, tenant_id, ...）
  - `permissions`（id, name, ...）
  - `role_permissions`（role_id, permission_id）
  - `user_roles`（user_id, role_id）
  - `geofences`（id, name, geometry (PostGIS), tenant_id, ...）
  - `alerts`（id, device_id, type, severity, detail, ts, acknowledged, tenant_id, ...）
- Migration 工具：golang-migrate 或 goose
- 种子数据：默认管理员、默认角色权限

### 2. 后端 API 服务（Go）
- **REST API 框架**: Chi 或 Gin（推荐 Chi，轻量、标准库兼容）
- **设备管理**: CRUD devices, 绑定/解绑车辆
- **车辆管理**: CRUD vehicles, fleet 分组
- **车队管理**: CRUD fleets
- **遥测查询**: 
  - 最新位置：`GET /api/devices/:id/location`
  - 轨迹回放：`GET /api/devices/:id/track?from=...&to=...`（TimescaleDB 时间范围查询）
  - 统计：`GET /api/devices/:id/stats?from=...&to=...`（里程、在线率、告警数）
- **告警**:
  - 列表：`GET /api/alerts?status=...&device_id=...`
  - 确认：`PATCH /api/alerts/:id/ack`
  - 告警规则引擎：超速（speed > threshold）、围栏进出（PostGIS ST_Contains）、离线（heartbeat timeout）
- **地理围栏**: CRUD geofences, PostGIS 空间查询
- **用户/角色/权限**: CRUD users, roles, permission assignment
- **i18n**: 后端错误消息支持多语言（中/英），通过 Accept-Language header

### 3. 认证与授权
- **JWT 认证**: 登录 `POST /api/auth/login` → 返回 access token + refresh token
- **Token 刷新**: `POST /api/auth/refresh`
- **RBAC 中间件**: 路由级权限检查，基于 role → permissions
- **密码安全**: bcrypt
- **多租户**: 请求上下文注入 tenant_id，数据查询自动过滤

### 4. WebSocket 实时推送
- **WebSocket 端点**: `GET /api/ws`（JWT 鉴权）
- **订阅机制**: 客户端订阅设备遥测 `{"action":"subscribe","device_id":"..."}` 
- **推送内容**: 实时位置更新、告警通知、设备上下线
- **Redis 订阅**: backend 订阅 `telemetry:{device_id}`、`alerts:{tenant_id}`、`device:status` channel，转发给 WebSocket 客户端
- **连接管理**: 心跳保活、断线重连、按 tenant 隔离

### 5. 告警规则引擎
- 订阅 Redis `telemetry:{device_id}` channel
- 规则类型：
  - 超速：speed > configured_threshold → 生成告警
  - 围栏进出：PostGIS 判断设备是否进出 geofence → 生成告警
  - 离线：heartbeat 超时 → 生成离线告警
- 告警写入 `alerts` 表 + 推送 Redis `alerts:{tenant_id}`
- 规则可配置（per device / per fleet）

### 6. 测试
- 单元测试：service 层逻辑、告警规则、JWT 生成/验证
- 集成测试：API 端到端（使用 testcontainers PG + Redis）
- 测试覆盖核心路径：登录 → CRUD → 遥测查询 → 告警 → WebSocket

## 停止条件

- 数据库 schema + migrations 就位，种子数据可初始化
- REST API 覆盖设备/车辆/车队/遥测/告警/围栏/用户/角色的 CRUD + 查询
- JWT 认证 + RBAC 中间件工作
- WebSocket 实时推送打通（Redis → WS → 客户端）
- 告警规则引擎（超速、围栏、离线）工作
- go build/vet/test 全部通过
- 集成测试覆盖核心 API 路径

如需用户决策，通过 department message 升级回 CEO Office 2。

## 里程碑路线图（参考）

| 里程碑 | 范围 | 周期估计 |
|--------|------|----------|
| M0 | 架构设计、协议抽象层、仓库初始化 | ✅ 已完成 |
| M1 | 协议网关 + JT/T 808/1078 + Teltonika FMB + 设备模拟器 | ✅ 已完成 |
| M2 | 后端核心服务 + 数据层 | 3–4 周 |
| M3 | Web 前端基础功能 | 3–4 周 |
| M4 | MVP 打通 + Docker Compose 部署 + 文档 | 2 周 |

## 参考

- 项目章程：`openfms/charter.md`
- 架构文档：`openfms/docs/architecture.md`
- M1 完成报告：`openfms/docs/m1-completion-report.md`
