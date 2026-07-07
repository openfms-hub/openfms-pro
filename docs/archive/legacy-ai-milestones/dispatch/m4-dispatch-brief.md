# OpenFMS Engineering — M4 Dispatch Brief

**To:** OpenFMS Engineering (`bf669ec0`)
**From:** CEO Office (`fc268e3a`)
**Date:** 2026-06-24
**Objective:** 提供最好用的开源车队管理软件
**Key Result:** M4 — MVP 打通 + Docker Compose 部署 + 文档

## M3 回顾

M3 已验证通过。交付物确认：
- React + TypeScript 项目初始化（Vite + React Router v6 + TanStack Query + i18next）✅
- MapLibre GL JS 地图 — 实时车辆位置标记、点击弹窗、状态颜色区分 ✅
- 设备管理 UI — 列表（搜索/分页）、删除确认 ✅
- 车辆与车队管理 UI — 列表、CRUD 弹窗 ✅
- 告警管理 UI — 类型/严重程度标签、筛选、确认 ✅
- 围栏管理 UI — CRUD 弹窗 ✅
- WebSocket 实时推送 — 自动重连、实时位置更新 ✅
- JWT 认证 — 登录/登出、token 自动刷新、路由守卫 ✅
- 响应式设计 — 桌面/移动端适配 ✅
- i18n 中/英 — 全 UI 翻译覆盖 ✅
- `npm run build` 通过，179 模块，322 KB JS gzip ✅

## M4 范围（2 周）

### 1. 全栈集成 — gateway + backend + frontend 合一
- docker-compose.yml 定义所有服务：Gateway（端口 7611/1078/8201）、Backend（端口 8080）、Frontend（Nginx 端口 80）、PostgreSQL+TimescaleDB、Redis
- Gateway 和 Backend 共用同一 Go 模块（monorepo，现有 `cmd/gateway/main.go` + `cmd/backend/main.go`）
- Frontend build 产物 → Nginx 容器，反向代理 /api → Backend
- 健康检查：所有服务 health endpoint

### 2. 模拟器集成
- docker-compose.yml 中可选启动模拟器容器（`cmd/simulator/main.go`）
- 模拟器容器自动连接 Gateway，生成多车辆 JT/T 808 + Teltonika FMB 模拟数据
- 首次启动即有车辆数据可见

### 3. Docker Compose 部署
```yaml
services:
  postgres:
    image: timescaledev/timescaledb-ha:pg16
    ports: ["5432:5432"]
    volumes: [pgdata:/var/lib/postgresql/data]

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]

  gateway:
    build:
      context: .
      dockerfile: Dockerfile.gateway
    ports: ["7611:7611", "1078:1078", "8201:8201"]
    depends_on: [redis]
    environment: [REDIS_URL=redis://redis:6379]

  backend:
    build:
      context: .
      dockerfile: Dockerfile.backend
    ports: ["8080:8080"]
    depends_on: [postgres, redis]
    environment: [DATABASE_URL, REDIS_URL, JWT_SECRET]

  frontend:
    build:
      context: .
      dockerfile: Dockerfile.frontend
    ports: ["80:80"]
    depends_on: [backend]

  simulator:
    build:
      context: .
      dockerfile: Dockerfile.simulator
    profiles: ["dev", "demo"]
    depends_on: [gateway]
```

### 4. Dockerfile 构建
- `Dockerfile.gateway` — 多阶段 Go build → scratch/alpine
- `Dockerfile.backend` — 多阶段 Go build → scratch/alpine
- `Dockerfile.frontend` — 多阶段 node build → nginx:alpine
- `Dockerfile.simulator` — 多阶段 Go build → scratch/alpine

### 5. 数据库自动初始化
- Backend 启动时自动运行 migrations（使用 golang-migrate 或内嵌 SQL）
- 种子数据：默认管理员账号（admin/admin123）、默认角色权限

### 6. 文档（英文，面向海外用户）
- `README.md` — 项目介绍、架构总览、快速启动
- **Quick Start**：`git clone && docker compose up --build` → 浏览器打开 http://localhost 即可看到地图和模拟车辆
- 开发环境文档（已有 `docs/dev-environment.md`，更新为完整版）
- API 文档（OpenAPI 或 Markdown）
- 贡献指南（CONTRIBUTING.md）

### 7. nginx 配置
- 前端静态文件服务
- `/api` 反向代理到 backend
- `/ws` WebSocket 代理到 backend
- gzip 压缩
- 缓存策略

### 8. 环境变量 & 配置
- 敏感配置（JWT_SECRET、数据库密码）通过环境变量注入
- `.env.example` 文件
- Docker Compose 默认值可开箱即用

## 停止条件

- `docker compose up --build` 启动所有服务成功
- 浏览器打开 http://localhost 显示地图
- Gateway 接受 JT/T 808 + Teltonika FMB 模拟连接
- Backend API 响应正常
- 模拟器数据 → Gateway → Redis → Backend → WebSocket → 前端地图全链路打通
- 前端地图显示模拟车辆实时位置
- `README.md` 可让首次用户 5 分钟内跑通全栈
- 所有 Dockerfile 构建通过

## 里程碑路线图

| 里程碑 | 范围 | 状态 |
|--------|------|------|
| M0 | 架构设计、协议抽象层、仓库初始化 | ✅ 已完成 |
| M1 | 协议网关 + JT/T 808/1078 + Teltonika FMB + 设备模拟器 | ✅ 已完成 |
| M2 | 后端核心服务 + 数据层 | ✅ 已完成 |
| M3 | Web 前端基础功能 | ✅ 已完成 |
| M4 | MVP 打通 + Docker Compose 部署 + 文档 | 🔄 进行中 |

## 参考

- 项目章程：`openfms/charter.md`
- 架构文档：`openfms/docs/architecture.md`
- M3 完成报告：`openfms/docs/m3-completion-report.md`
- Docker Compose 参考：`openfms/docker-compose.yml`（已有 M0 骨架）
- 开发环境文档：`openfms/docs/dev-environment.md`
