# OpenFMS 技术架构设计文档

**版本:** 2.0 (当前实现状态)
**日期:** 2026-06-28
**状态:** 基于实际代码的架构文档

---

## 1. 项目概述

OpenFMS 是一个开源商用车队管理系统（Open Source Commercial Fleet Management System），基于 Go + React + TimescaleDB 技术栈，支持 JT/T 808、JT/T 1078、Teltonika FMB 等多种车载协议，提供设备管理、车辆管理、车队管理、实时告警、地理围栏等核心功能。

**设计目标：**

- **私有部署优先。** 单个 `docker compose up` 启动整个平台，支持自托管单租户实例。
- **默认架构保持简单。** OpenFMS 面向大量组织和企业自行下载、部署、备份、升级和排障；默认部署不应依赖 Kafka、NATS、Pulsar、复杂流处理平台或大型云托管服务。
- **规模化能力作为可选扩展。** 同一代码路径应保留多租户、横向扩展和云部署的演进空间，但 Kubernetes、托管消息队列、对象存储集群等只能作为未来大规模部署选项，不是标准自托管依赖。
- **协议可插拔。** 添加新设备协议是自包含的 codec 模块，不是分支。
- **业务可扩展。** 垂直功能（环卫路线、烟草配送等）作为模块注册路由、菜单和权限，不修改核心代码。
- **现代技术栈。** Go 用于网关和服务，React + TypeScript 用于前端，TimescaleDB + PostgreSQL/PostGIS + Redis 用于数据。

---

## 2. 系统拓扑图

```
                    ┌──────────────────────────────────────────────────────────┐
                    │                  车载设备 (真实/模拟)                        │
                    │   GPS 跟踪器 · 4G 行车记录仪 · 4G/5G MDVR                   │
                    └───────┬────────────────┬─────────────────┬───────────────┘
                            │ JT/T 808 (TCP) │ JT/T 1078 (TCP) │ Teltonika FMB (TCP)
                            ▼                ▼                 ▼
                    ┌──────────────────────────────────────────────────────────┐
                    │              协议网关 (Go)                                │
                    │  ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐  │
                    │  │  808 Codec  │  │ 1078 Codec  │  │ Teltonika Codec │  │
                    │  │  :7611      │  │  :1078      │  │  :8201          │  │
                    │  └──────┬──────┘  └──────┬──────┘  └───────┬─────────┘  │
                    │         │   协议注册中心 / 抽象层                        │
                    │         └──────────────┬────────────────────────────────┘
                    │                        │ 标准化事件                      │
                    │         ┌──────────────▼───────────────────────────────┐ │
                    │         │  设备会话管理 + 连接池                          │ │
                    │         │  + 认证                                        │ │
                    │         └──────────────┬───────────────────────────────┘ │
                    └────────────────────────┼────────────────────────────────┘
                                             │ Redis Pub/Sub
                                             ▼
                    ┌──────────────────────────────────────────────────┐
                    │              后端服务 (Go)                        │
                    │  ┌──────────┐ ┌──────────┐ ┌──────────┐         │
                    │  │ Telemetry│ │ Fleet    │ │ Alert    │  ...    │
                    │  │ Service  │ │ Service  │ │ Service  │         │
                    │  └────┬─────┘ └────┬─────┘ └────┬─────┘         │
                    └───────┼────────────┼────────────┼────────────────┘
                            │            │            │
                    ┌───────▼────────────▼────────────▼────────────────┐
                    │              数据层                                │
                    │  TimescaleDB (telemetry) · PostgreSQL/PostGIS    │
                    │  (business data) · Redis (cache/realtime)        │
                    └───────▲────────────▲────────────────────────────┘
                            │            │
                    ┌───────┴────────────┴────────────────────────────┐
                    │              后端 API 网关 (Go)                   │
                    │   REST (CRUD) + WebSocket (实时推送)              │
                    └───────────────────┬─────────────────────────────┘
                                        │ HTTP / WebSocket
                                        ▼
                    ┌──────────────────────────────────────────────────┐
                    │           Web 前端 (React + TS)                  │
                    │   MapLibre GL · Dashboard · Fleet Mgmt · Alerts  │
                    │   ┌─────────────────────────────────────────┐    │
                    │   │      插件 / 模块注册中心                  │    │
                    │   └─────────────────────────────────────────┘    │
                    └──────────────────────────────────────────────────┘
```

### 2.1 组件总结

| 组件 | 语言 | 职责 |
|------|------|------|
| **协议网关** | Go | 接收设备 TCP 连接，解码协议帧，管理会话，向后端发送标准化遥测事件 |
| **后端服务** | Go | 车队 CRUD，遥测数据摄入/持久化，告警，RBAC，轨迹查询，国际化 |
| **后端 API 网关** | Go | 前端 REST API，WebSocket 实时推送，认证中间件 |
| **Web 前端** | React + TS | 实时地图，车队管理，告警，报告，插件 UI |
| **设备模拟器** | Go CLI | 生成 JT/T 808/1078 流量用于开发、演示和 CI |
| **数据层** | — | TimescaleDB（遥测 hypertables），PostgreSQL/PostGIS（业务数据），Redis（设备状态、在线列表、pub/sub） |

---

## 3. 模块边界与依赖方向

依赖规则：**外层依赖内层；内层不依赖外层。** 核心从不导入业务模块；业务模块导入核心接口。

```
┌─────────────────────────────────────────────────────┐
│           业务插件层 (MVP+)                           │
│   sanitation · tobacco-delivery · ride-hail · ...   │
│   每个插件：路由 + 菜单 + 权限 + API                   │
├─────────────────────────────────────────────────────┤
│           应用服务层                                  │
│   FleetService · TelemetryService · AlertService    │
│   UserService · ReportService                       │
├─────────────────────────────────────────────────────┤
│              领域核心层                                │
│   Device · Vehicle · Trip · Geofence · Alert        │
│   Protocol Codec Interface · Plugin Interface        │
├─────────────────────────────────────────────────────┤
│           基础设施层                                  │
│   TimesscaleDB · PostgreSQL · Redis · WebSocket       │
│   Config · Logging · Metrics                         │
└─────────────────────────────────────────────────────┘
```

### 3.1 Go 模块结构（当前实现）

```
openfms/
├── go.mod                          # module github.com/openfms-hub/open-fms
├── cmd/
│   ├── gateway/                    # 协议网关入口
│   ├── backend/                    # 后端服务入口
│   └── simulator/                  # 设备模拟器入口
├── internal/
│   ├── core/                       # 领域核心（实体、接口）
│   │   ├── plugin/                 # 插件接口
│   │   ├── protocol/               # 协议编解码器接口 + 注册中心
│   │   └── tenant/                 # 租户上下文
│   ├── gateway/                    # 协议网关运行时
│   │   ├── server/                 # TCP 监听器，连接池
│   │   ├── session/                # 设备会话管理器
│   │   └── codec/                  # 编解码器实现
│   │       ├── jtt808/             # JT/T 808 协议
│   │       ├── jtt1078/            # JT/T 1078 协议
│   │       └── teltonikafmb/       # Teltonika FMB 协议
│   ├── service/                    # 应用服务
│   │   ├── auth/                   # 认证服务
│   │   ├── alert/                  # 告警引擎
│   │   ├── ws/                     # WebSocket 服务
│   │   └── repository/             # 数据访问层
│   ├── infra/                      # 基础设施适配器
│   │   ├── config/                 # 配置加载
│   │   ├── db/                     # 数据库连接 + 迁移
│   │   ├── redis/                  # Redis 客户端
│   │   └── logging/                # 日志配置
│   └── api/                        # REST + WebSocket API
│       ├── handler/                # HTTP 处理器
│       ├── middleware/             # 中间件
│       └── router/                 # 路由定义
├── web/                            # React + TS 前端
├── deploy/
│   ├── docker-compose.yml
│   └── docker/
├── migrations/                     # 数据库迁移
├── scripts/
├── test/
└── docs/
```

### 3.2 依赖规则

- `cmd/*` 导入 `internal/*` — 反之不成立。
- `internal/service/*` 导入 `internal/core/*` 和 `internal/infra/*`。
- `internal/gateway/codec/*` 导入 `internal/core/protocol`（接口）— 注册中心从不导入具体编解码器；编解码器通过 `init()` 自注册。
- `internal/plugin/*` 仅导入 `internal/core/*`。业务插件位于 `internal/` 之外作为独立的 Go 模块或通过构建标签编译。
- `pkg/*` 不得导入 `internal/*`。

---

## 4. 数据流转图

### 4.1 遥测数据摄入（设备 → 前端）

```
设备
  │ JT/T 808 二进制帧 (TCP)
  ▼
协议网关
  │ 1. 接受连接
  │ 2. 根据端口/头部识别协议
  │ 3. 路由到已注册编解码器
  │ 4. 编解码器解码帧 → NormalizedTelemetry
  │ 5. 会话管理器认证设备 (IMEI → device_id)
  │ 6. 发布 NormalizedTelemetry 到 Redis Pub/Sub 频道
  ▼
后端遥测服务
  │ 7. 订阅 Redis Pub/Sub
  │ 8. 写入 TimescaleDB hypertable (device_id, ts, lat, lng, speed, ...)
  │ 9. 评估告警规则（速度、围栏、离线）
  │ 10. 如果触发告警 → 写入告警行 + 推送到告警频道
  ▼
后端 API 网关
  │ 11. 每个前端客户端的 WebSocket 订阅
  │ 12. 将遥测更新广播到订阅会话
  ▼
Web 前端
  │ 13. WebSocket onmessage → 更新地图标记位置
```

### 4.2 实时推送频道

| 频道 | 用途 | 传输方式 |
|------|------|----------|
| `telemetry:{device_id}` | 实时位置更新 | Redis Pub/Sub → WebSocket |
| `alerts:{tenant_id}` | 告警通知 | Redis Pub/Sub → WebSocket |
| `device:status` | 在线/离线转换 | Redis Pub/Sub → WebSocket |
| `command:{device_id}` | 下行命令到设备 | Redis → 网关（例如设置参数） |

### 4.3 命令流（前端 → 设备）

```
前端 → REST API → 后端 FleetService
  → 将命令入队到 Redis `command:{device_id}`
  → 网关会话管理器拾取
  → 编解码器编码 JT/T 808 命令帧
  → 通过 TCP 发送到设备
  → 设备确认 → 网关发出 ack 事件
```

### 4.4 用户查询流程

```
┌─────────────┐   HTTP GET   ┌─────────────┐   SQL      ┌─────────────┐
│   Web 前端   │─────────────▶│  Backend     │──────────▶│ TimescaleDB │
│  (React)    │              │  (:8080)     │           │             │
│             │              │              │           │             │
│  1. 点击列表 │              │  2. JWT 验证 │           │  3. 查询数据 │
│  页面       │              │  3. 权限检查 │           │  4. 返回结果 │
│             │              │              │           │             │
│  ◀──────────┴──────────────┴──────────────┘           └─────────────┘
│         JSON 响应
└─────────────┘
```

### 4.5 WebSocket 实时推送流程

```
┌─────────────┐              ┌─────────────┐              ┌─────────────┐
│  Gateway     │── 发布 ──────▶│   Redis     │── 订阅 ──────▶│  Backend     │
│              │              │  Pub/Sub    │              │  WS Hub      │
│              │              │             │              │              │
│  telemetry:  │              │  频道       │              │  广播到所有   │
│  {device_id} │              │             │              │  WebSocket    │
│              │              │             │              │  客户端       │
└─────────────┘              └─────────────┘              └─────────────┘
                                                              │
                                                              ▼
┌─────────────┐
│   Web 前端   │── 接收 JSON ──▶ 更新地图标记 / 告警列表
│  (React)    │
└─────────────┘
```

---

## 5. 多租户设计

### 5.1 私有部署（单租户）

- 一个实例 = 一个租户。运行时不需要租户隔离逻辑。
- 每个表包含 `tenant_id` 列，具有默认值，因此同一模式在两种模式下工作而无需代码更改。
- 配置：`OPENFMS_TENANT_MODE=single`，`OPENFMS_TENANT_ID=default`。

### 5.2 云部署（多租户，未来）

- 租户从子域名或认证令牌在 API 网关解析。
- 使用 `tenant_id` 在 PostgreSQL/TimescaleDB 上实施行级安全性 (RLS)。
- 设备到租户的绑定在网关会话认证时强制执行。
- 每租户 Redis 命名空间键 (`tenant:{id}:device:online`)。

### 5.3 租户上下文传播

```go
// internal/core/tenant/context.go
type Context struct {
    TenantID string
    UserID   string
    Roles    []string
}
```

每个服务方法接收 `tenant.Context`。在单租户模式下，它始终是 `{TenantID: "default"}`。这确保两种模式之间零代码分歧。

---

## 6. 插件 / 模块注册机制

### 6.1 后端插件（Go）

插件是实现 `Plugin` 接口并通过 `init()` 自注册的 Go 模块。

```go
// internal/core/plugin/plugin.go
type Plugin interface {
    Name() string
    Version() string
    Init(registry *Registry) error
    Routes() []RouteDef       // HTTP 路由
    MenuItems() []MenuItemDef // 前端菜单项
    Permissions() []PermissionDef
}

var registry = &Registry{}

func Register(p Plugin) {
    registry.Add(p)
}
```

**示例 — 环卫插件：**

```go
// plugins/sanitation/plugin.go
package sanitation

import "github.com/openfms-hub/open-fms/internal/core/plugin"

func init() {
    plugin.Register(&SanitationPlugin{})
}

type SanitationPlugin struct{}

func (p *SanitationPlugin) Name() string    { return "sanitation" }
func (p *SanitationPlugin) Version() string { return "0.1.0" }

func (p *SanitationPlugin) Init(reg *plugin.Registry) error {
    // 注册路由、处理器、DB 迁移
    return nil
}

func (p *SanitationPlugin) Routes() []plugin.RouteDef {
    return []plugin.RouteDef{
        {Method: "GET", Path: "/api/sanitation/tasks", Handler: "ListTasks"},
    }
}
```

**编译时包含：** 插件通过 Go 构建标签或在 `cmd/backend/main.go` 中导入编译：

```go
import (
    _ "github.com/openfms-hub/open-fms/plugins/sanitation" // 注册
)
```

这使核心保持无业务逻辑，同时允许部署者选择包含哪些插件。

### 6.2 前端插件（React + TS）

前端使用模块联邦 / 动态导入模式：

```typescript
// web/src/plugins/registry.ts
export interface PluginManifest {
  name: string;
  version: string;
  routes: RouteDef[];
  menuItems: MenuItemDef[];
  permissions: string[];
}

const plugins: PluginManifest[] = [];

export function registerPlugin(manifest: PluginManifest) {
  plugins.push(manifest);
}

export function getPlugins() {
  return plugins;
}
```

内置模块（车队、告警、报告、地图）使用相同的注册中心。第三方模块可以作为单独的 npm 包加载，在导入时调用 `registerPlugin()`。

### 6.3 插件发现与契约

| 方面 | 后端 | 前端 |
|------|------|------|
| 注册 | `init()` → `plugin.Register()` | `registerPlugin()` at import |
| 路由 | `RouteDef` (method, path, handler) | `RouteDef` (path, component) |
| 菜单 | `MenuItemDef` (label, icon, path) | 相同 |
| 权限 | `PermissionDef` (name, description) | 在清单中声明 |
| DB 迁移 | 插件拥有其迁移文件 | 不适用 |
| 激活 | 编译时导入 | 构建时或运行时导入 |

---

## 7. 安全与认证

### 7.1 设备认证

- 设备连接到网关 → 发送 JT/T 808 `0x0100` 注册消息。
- 网关将 IMEI 映射到 PostgreSQL 中的 `device` 记录。
- 认证令牌（JT/T 808 `0x0102` 认证）针对存储的凭证进行验证。
- 未注册设备可选择性自动注册到待处理状态（可配置）。

### 7.2 用户认证

- REST API 和 WebSocket 使用 JWT。
- RBAC：角色 → 权限 → 资源。
- API 网关中间件按路由强制执行权限检查。

### 7.3 密钥管理

- 所有密钥通过环境变量（DB 密码、JWT 签名密钥、Redis 密码）。
- `.env.example` 记录所需变量；`.env` 被 gitignore。
- 代码或配置文件中无密钥。

---

## 8. 配置

通过环境变量配置，具有合理的默认值，由 `internal/infra/config` 加载。

```env
# 核心
OPENFMS_ENV=development          # development | production
OPENFMS_TENANT_MODE=single       # single | multi
OPENFMS_TENANT_ID=default
OPENFMS_LOG_LEVEL=info

# 数据库
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=openfms
POSTGRES_USER=openfms
POSTGRES_PASSWORD=changeme
TIMESCALE_HOST=localhost
TIMESCALE_PORT=5433

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# 网关
GATEWAY_JTT808_PORT=7611         # JT/T 808 标准端口
GATEWAY_JTT1078_PORT=1078

# API
API_HTTP_PORT=8080
JWT_SECRET=changeme
```

---

## 9. 可观测性

| 信号 | 工具 | 说明 |
|------|------|------|
| 日志 | Go `slog`（结构化 JSON） | 输出到 stdout；Docker 捕获 |
| 指标 | Prometheus | 每个服务的 `/metrics` 端点 |
| 追踪 | OpenTelemetry | 网关 → 后端 → DB span 传播 |

当前阶段：结构化日志和基本的 Prometheus 指标端点。完整的追踪和仪表盘在后续里程碑。

---

## 10. 部署架构

### 10.1 私有部署（Docker Compose）

```yaml
services:
  timescale:     # TimescaleDB (PostgreSQL + PostGIS)
  redis:         # Redis
  gateway:       # 协议网关
  backend:       # 后端服务 + API
  frontend:      # 前端 (nginx 静态)
  simulator:     # 设备模拟器 (可选，仅 dev)
```

单个 `docker compose up` 启动完整技术栈。`.env` 文件提供配置。

### 10.2 规模化部署（可选，未来）

下面的部署方式适用于吞吐量、租户规模或高可用要求明显超过默认 Docker Compose 部署的场景。它是可选增强，不是 OpenFMS 标准自托管安装的前置条件。

- 每个服务的 Helm chart。
- 网关：`Deployment` + `Service`（LoadBalancer，暴露 TCP 端口）。
- 后端：`Deployment` + `Service`（ClusterIP）。
- 数据层：托管 PostgreSQL（RDS），托管 Redis（ElastiCache）。
- Ingress：NGINX Ingress 用于 REST/WebSocket；TCP 负载均衡器用于设备协议。
- 多租户：每租户命名空间隔离或基于 RLS 的共享集群。

---

## 11. 测试策略

| 级别 | 范围 | 工具 |
|------|------|------|
| 单元测试 | 编解码器编码/解码，领域逻辑，告警规则 | Go `testing` |
| 集成测试 | 服务 → DB，网关 → Redis，API → 服务 | Go `testing` + testcontainers |
| 端到端测试 | 模拟器 → 网关 → 后端 → WebSocket | Go 测试套件 |
| 前端测试 | 组件渲染，交互 | Vitest + Testing Library |

当前阶段：CI 骨架运行 `go vet`，`go test`，`npm run lint`，`npm run build`。

---

## 12. 技术栈清单

### 12.1 后端

| 组件 | 技术 | 版本 |
|------|------|------|
| 语言 | Go | 1.26 |
| Web 框架 | Chi Router | v5 |
| 认证 | JWT (HS256) | 自实现 |
| 密码加密 | bcrypt | golang.org/x/crypto |
| 数据库驱动 | pgx | v5 |
| Redis 客户端 | go-redis | v9 |
| 日志 | log/slog | 标准库 |
| 配置 | 环境变量 | 自实现 |

### 12.2 前端

| 组件 | 技术 | 版本 |
|------|------|------|
| 语言 | TypeScript | 5.x |
| 框架 | React | 18 |
| 构建工具 | Vite | 5.4 |
| 路由 | React Router | v6 |
| HTTP 客户端 | Axios | 1.x |
| 状态管理 | React Query | @tanstack |
| 地图 | MapLibre GL | 4.x |
| 国际化 | i18next | 24.x |
| 部署 | Nginx | Alpine |

### 12.3 基础设施

| 组件 | 技术 | 版本 |
|------|------|------|
| 数据库 | TimescaleDB | pg16 |
| 消息中间件 | Redis | 7-alpine |
| 容器化 | Docker Compose | v5 |
| 地理空间 | PostGIS | 3.x |
| 时序扩展 | TimescaleDB | 2.x |

---

## 13. API 接口概览

| 路径 | 方法 | 说明 | 认证 |
|------|------|------|------|
| `/api/auth/login` | POST | 用户登录 | 否 |
| `/api/auth/refresh` | POST | 刷新令牌 | 否 |
| `/api/auth/me` | GET | 当前用户信息 | 是 |
| `/api/devices` | GET/POST | 设备列表/创建 | 是 |
| `/api/devices/{id}` | GET/PUT/DELETE | 设备详情/更新/删除 | 是 |
| `/api/devices/{id}/location` | GET | 设备最新位置 | 是 |
| `/api/devices/{id}/track` | GET | 设备轨迹 | 是 |
| `/api/devices/{id}/stats` | GET | 设备统计 | 是 |
| `/api/vehicles` | GET/POST | 车辆列表/创建 | 是 |
| `/api/vehicles/{id}` | GET/PUT/DELETE | 车辆详情/更新/删除 | 是 |
| `/api/fleets` | GET/POST | 车队列表/创建 | 是 |
| `/api/fleets/{id}` | GET/PUT/DELETE | 车队详情/更新/删除 | 是 |
| `/api/alerts` | GET | 告警列表 | 是 |
| `/api/alerts/{id}/ack` | PATCH | 确认告警 | 是 |
| `/api/geofences` | GET/POST | 围栏列表/创建 | 是 |
| `/api/geofences/{id}` | GET/PUT/DELETE | 围栏详情/更新/删除 | 是 |
| `/api/users` | GET/POST | 用户列表/创建 | 是 |
| `/api/users/{id}` | DELETE | 删除用户 | 是 |
| `/api/roles` | GET/POST | 角色列表/创建 | 是 |
| `/api/roles/{id}/permissions` | POST | 分配权限 | 是 |
| `/api/ws` | WebSocket | 实时数据推送 | 是 |

---

## 14. 项目状态

| 模块 | 状态 | 说明 |
|------|------|------|
| 数据库迁移 | ✅ 完成 | 4 个迁移文件，支持初始化/业务表/时序表/种子数据 |
| 认证系统 | ✅ 完成 | JWT 登录/刷新/权限验证 |
| REST API | ✅ 完成 | 设备/车辆/车队/告警/围栏/用户/角色 CRUD |
| WebSocket | ✅ 完成 | 实时位置推送，Redis 订阅 |
| 告警引擎 | ✅ 完成 | 超速规则，可扩展 |
| 协议网关 | ✅ 完成 | JT/T 808、JT/T 1078 协议支持 |
| Teltonika FMB | ⚠️ 部分 | 协议解析完成，模拟器消息格式需调试 |
| 前端页面 | ✅ 完成 | 地图/设备/车辆/车队/告警/围栏页面 |
| 地图显示 | ✅ 完成 | OpenStreetMap 瓦片，中心北京 |
| 模拟器 | ✅ 完成 | JT/T 808 5 车模拟，每 5 秒上报 |
| 国际化 | ✅ 完成 | 中文/英文双语支持 |

---

## 15. 待改进项

1. **Teltonika FMB 模拟器**：消息格式与网关解析不匹配，需调试 trailer 字节位置
2. **模拟数据单调**：当前模拟器只生成随机位置，缺乏真实路线模拟
3. **前端 i18n 错误**：部分页面使用 `t('common')` 而非 `t('common.action')`，已修复
4. **地图实时数据**：WebSocket 推送的设备位置未在地图上实时显示（需前端消费 Redis 消息）
5. **告警规则扩展**：当前只有超速规则，需增加围栏进出、离线等规则
6. **前端数据展示**：部分列表页面数据显示不完整，需调试 API 响应格式

---

## 16. 关键设计决策

### 16.1 协议网关独立部署

Gateway 作为独立服务，专门处理车载设备的 TCP 连接和协议解析。这样做的好处是：
- 协议解析逻辑与业务逻辑解耦
- 可以独立扩展以应对大量设备连接
- 支持多种协议并行监听不同端口

### 16.2 Redis Pub/Sub 实时推送

Gateway 将标准化后的数据发布到 Redis，Backend 订阅 Redis 频道并推送到 WebSocket 客户端。这种设计实现了：
- Gateway 与 Backend 解耦
- 支持多实例 Gateway 和 Backend
- 实时性高，延迟低

### 16.3 TimescaleDB 时序存储

使用 TimescaleDB 存储轨迹数据，利用其 hypertable 特性：
- 自动按时间分区
- 查询性能优于普通 PostgreSQL
- 支持连续聚合和自动压缩

### 16.4 PostGIS 地理围栏

使用 PostGIS 扩展存储地理围栏数据：
- 支持空间索引查询
- 可快速判断设备是否在围栏内
- 支持复杂多边形围栏

---

*文档版本: v2.0*
*生成日期: 2026-06-28*
