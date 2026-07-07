# OpenFMS Engineering — M0 Dispatch Brief (v2)

> 更新于 2026-06-24：纳入章程更新——Teltonika FMB 确认进 MVP，monorepo 确认，GitHub 仓库命名确认。

**To:** OpenFMS Engineering (`bf669ec0`)
**From:** CEO Office (`fc268e3a`)
**Date:** 2026-06-24
**Objective:** 提供最好用的开源车队管理软件
**Key Result:** M0 — 架构设计 + 协议抽象层 + 仓库初始化

## Confirmed decisions (from user)

1. **License:** Apache 2.0
2. **Backend language:** Go (gateway + services unified)
3. **Protocols (MVP):** JT/T 808 (车辆终端通信) + JT/T 1078 (音视频) + **Teltonika FMB** (海外协议，验证抽象层扩展性)
4. **Frontend:** React + TypeScript，可扩展插件/模块架构，现代美观，符合海外客户审美
5. **Deployment:** Docker Compose 一键起（私有化）；Kubernetes（云托管，二期）
6. **Database:** TimescaleDB（时序遥测）+ PostgreSQL/PostGIS（业务数据）+ Redis（缓存/实时）
7. **Map:** MapLibre GL JS，多源瓦片（OSM / Google / 百度 / 高德）
8. **Repo form:** Monorepo（网关 + 后端 + 前端 + 模拟器一个仓库）
9. **GitHub repo:** `openfms-hub/open-fms`

## M0 scope (1-2 weeks)

### 1. Architecture design document
- System topology: gateway → backend → WebSocket → frontend; simulator as standalone tool
- Module boundaries and dependency direction (core → business plugins)
- Data flow: device → gateway (protocol decode) → backend (business logic) → WebSocket → frontend (real-time map)
- Multi-tenant design: private = single-tenant instance; cloud = multi-tenant K8s (二期)
- Plugin/module registration mechanism: plugins declare routes, menus, permissions, APIs
- Core does not depend on business modules; business modules depend on core interfaces

### 2. Protocol abstraction layer spec
- Unified codec interface: register, authenticate, decode, encode, heartbeat
- JT/T 808 as the first concrete implementation (M1 builds it)
- Teltonika FMB as the second implementation (M1 builds it, validates abstraction)
- Extension contract for future protocols
- Device simulator must support both JT/T 808 and Teltonika FMB protocol message generation

### 3. Repository initialization
- Go monorepo: `openfms-hub/open-fms`
- Module structure: `gateway/`, `backend/`, `simulator/`, `frontend/`, `deploy/`
- Frontend workspace: React + TS with Vite
- Docker Compose scaffold (PG + Redis + gateway + backend + frontend + simulator)
- CI skeleton: lint, test, build (GitHub Actions)
- LICENSE (Apache 2.0), README, CONTRIBUTING

### 4. Development environment documentation
- Local setup guide
- Dependency versions (Go, Node, PG, Redis)
- How to run the stack end-to-end with `docker compose up`

## Milestone roadmap (reference)

| 里程碑 | 范围 | 周期估计 |
|--------|------|----------|
| M0 | 架构设计、协议抽象层、仓库初始化 | 1–2 周 |
| M1 | 协议网关 + JT/T 808/1078 + Teltonika FMB + 设备模拟器 + 协议抽象层 | 3–4 周 |
| M2 | 后端核心服务 + 数据层 | 3–4 周 |
| M3 | Web 前端基础功能 | 3–4 周 |
| M4 | MVP 打通 + Docker Compose 部署 + 文档 | 2 周 |

## Stop condition

Architecture doc approved by user; abstraction layer spec committed; repo initialized at `openfms-hub/open-fms` with module structure; dev environment documented. Escalate back to CEO Office via department message if a decision needs user input.

## Charter reference

Full project charter: `openfms/charter.md` (workspace root)
