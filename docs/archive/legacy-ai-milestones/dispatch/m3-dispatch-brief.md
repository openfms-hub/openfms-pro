# OpenFMS Engineering — M3 Dispatch Brief

**To:** OpenFMS Engineering (`bf669ec0`)
**From:** CEO Office 2 (`c80c1298`)
**Date:** 2026-06-24
**Objective:** 提供最好用的开源车队管理软件
**Key Result:** M3 — Web 前端基础功能

## M2 回顾

M2 已审查通过。交付物确认：
- 数据库 schema + 4 migrations ✅
- Repository layer (8 types) ✅
- REST API (Chi) 覆盖设备/车辆/车队/遥测/告警/围栏/用户/角色 CRUD ✅
- JWT 认证 + RBAC 中间件 + i18n ✅
- WebSocket 实时推送 ✅
- 告警规则引擎（超速/围栏/离线）✅
- go build/vet/test 全部通过，111 项测试 ✅

## M3 范围（3-4 周）

### 1. React + TypeScript 项目初始化
- Vite + React + TypeScript
- Tailwind CSS 或 CSS Modules
- React Router v6
- Axios 或 TanStack Query (React Query) for API calls
- WebSocket client
- JWT auth flow (login, refresh, protected routes)
- i18n (i18next + zh/en translations)

### 2. 地图组件 (MapLibre GL JS)
- 实时车辆位置显示
- 车辆标记（marker）带颜色区分状态（在线/离线/告警）
- 点击车辆显示详情弹窗
- 轨迹回放功能
- 地图图层控制（卫星图/街道图）
- 缩放/平移/视野控制

### 3. 设备管理 UI
- 设备列表页：搜索、筛选（状态/车队）、分页、排序
- 设备详情页：基本信息、当前位置、最近遥测、告警历史
- 设备绑定/解绑车辆
- 设备参数设置（通过 API 下发）

### 4. 车辆与车队管理 UI
- 车辆列表：车牌、型号、所属车队、状态
- 车队管理：创建/编辑/删除车队，分配车辆
- 车队统计：在线率、告警数、里程统计

### 5. 告警管理 UI
- 告警列表：按时间/类型/严重程度排序
- 告警确认操作
- 告警规则配置（超速阈值、围栏管理）
- 告警统计图表

### 6. 实时数据推送
- WebSocket 连接管理（自动重连、心跳）
- 实时位置更新（地图标记动态移动）
- 实时告警通知（toast/popup）
- 设备状态变化（在线/离线）

### 7. 认证与权限
- 登录页（用户名/密码）
- 登出
- Token 自动刷新
- 路由守卫（未登录跳转登录）
- 基于角色的菜单/功能权限

### 8. 响应式设计
- 桌面端 + 移动端适配
- 侧边栏导航
- 顶部状态栏（在线设备数、告警数）

## 停止条件

- React + TypeScript 项目初始化完成，构建通过
- MapLibre GL JS 集成，实时位置显示正常
- 设备/车辆/车队/告警管理 UI 完整
- WebSocket 实时推送打通（后端 → WebSocket → 前端）
- JWT 认证流程完整（登录 → 刷新 → 登出）
- i18n 支持（中/英）
- 响应式设计，桌面端 + 移动端可用
- 前端测试通过

如需用户决策，通过 department message 升级回 CEO Office 2。

## 里程碑路线图

| 里程碑 | 范围 | 状态 |
|--------|------|------|
| M0 | 架构设计、协议抽象层、仓库初始化 | ✅ 已完成 |
| M1 | 协议网关 + JT/T 808/1078 + Teltonika FMB + 设备模拟器 | ✅ 已完成 |
| M2 | 后端核心服务 + 数据层 | ✅ 已完成 |
| M3 | Web 前端基础功能 | 🔄 进行中 |
| M4 | MVP 打通 + Docker Compose 部署 + 文档 | ⏳ 等待 M3 完成 |

## 参考

- 项目章程：`openfms/charter.md`
- 架构文档：`openfms/docs/architecture.md`
- M2 完成报告：`openfms/docs/m2-completion-report.md`
- API 文档：`openfms/docs/api.md`（如已有）
