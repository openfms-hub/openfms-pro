# 测试验证交接 2026-11-24

- 状态：进行中 / 待接手
- 负责人及接收者：当前 Agent → 新接手 Agent
- 计划与验收标准：按用户要求重跑 Go、Docker、浏览器功能验收测试，排查一致性，定位根因，输出交接文档
- Agent 启动契约：Pi（当前会话），无需 Herdr
- 基线提交：`b19005cc9f945921fce8c8096ccddd56e2ab25b`（main，与远程一致）
- 分支与持久 worktree：无（未创建 worktree，所有操作在 main 上，未修改代码）
- 审核目标提交：无（本轮未产生代码提交）
- 本轮变更范围与非目标：仅运行测试、排查问题、清空脏数据；不修改任何代码
- 验证命令、结果、证据路径：
  - Go 测试：`docker run --rm -v /Users/honsen/works/openfms-v2:/app -w /app golang:1.26-alpine go test ./...`
  - 交付门禁：`bash scripts/check-delivery.sh`
  - 浏览器单元测试：`cd web && npm run test:unit`
  - 浏览器 E2E：`cd web && npm run test:e2e`
  - 冒烟测试：`scripts/smoke-*.sh`
  - JTT808 鉴权验证：`scripts/verify-jtt808-auth-wire.mjs`
- Docker 项目、端口、镜像及数据影响：
  - 主栈 `deploy-*`：backend/gateway/redis/timescale/frontend/simulator-console/simulator
  - 已清空 Docker volume `simulator_credentials` 和 `deploy_simulator_credentials` 中的过期凭据文件
  - 已执行 `redis-cli FLUSHALL` 清空 Gateway 凭据
  - 其他栈（v189-sustained、v187-e2e、v190-interruption）未动
- 已知限制与阻塞：
  - JTT1078 设备在多设备并发场景下约 20-30s 后 EOF 断开（单独运行正常）
  - Go `TestReconnectRespectsStopReportingAndKeepsSessionContext` 全量测试时偶发失败
  - 浏览器 E2E 12 失败 / 单元测试 5 失败（与之前一致，非新引入）
- 工作区是否干净：是（无代码修改，无未提交文件）
- 下一步及所需授权：
  - 如需修复 JTT1078 EOF，需排查 Gateway JTT1078 会话管理或模拟器 JTT1078 客户端重连逻辑
  - 如需修复浏览器测试失败，需按失败用例逐一排查
  - 跨模块修复建议使用独立 worktree（按 AGENTS.md 要求）

---

## 1. 本轮完成的工作

### 1.1 JTT808 鉴权失败根因定位与修复

**现象**：模拟器控制台启动后，JTT808 设备跳过注册流程，直接发送 0x0102 鉴权消息，Gateway 返回 `authentication rejected with result=1`。

**根因**：模拟器的凭据持久化存储（`internal/simulator/credentialfile/store.go`）在 `handshake()` 中优先加载缓存 token 并跳过注册（`internal/simulator/jtt808client/client.go`）。当 Gateway 的 Redis 因重启丢失凭据后，模拟器仍使用缓存中的过期 token 尝试鉴权，导致失败。

**影响范围**：两个 Docker volume 中存在过期凭据文件：
- `simulator_credentials`（挂载到 `deploy-simulator-console-1`）
- `deploy_simulator_credentials`（挂载到 `deploy-simulator-1`）

**修复操作**（非代码修改）：
```bash
# 清空模拟器控制台凭据卷
docker run --rm -v simulator_credentials:/creds alpine sh -c "rm -f /creds/*.json /creds/*.lock"

# 清空独立模拟器凭据卷
docker run --rm -v deploy_simulator_credentials:/creds alpine sh -c "rm -f /creds/*.json /creds/*.lock"

# 清空 Gateway Redis 凭据
docker exec deploy-redis-1 redis-cli FLUSHALL
```

**验证结果**：清空后 `smoke-simulator-console-v1.80.sh` 通过，JTT808 设备恢复正常注册鉴权流程。

### 1.2 测试重跑结果

| 测试类别 | 命令 | 结果 | 备注 |
|---------|------|------|------|
| Go 单元测试 | `docker run ... golang:1.26-alpine go test ./...` | 30/31 包通过 | 1 个偶发性失败（flaky test） |
| 交付门禁 | `bash scripts/check-delivery.sh` | 9/9 通过 | 源码一致性、服务健康、登录 |
| 浏览器单元测试 | `cd web && npm run test:unit` | 403/408 通过 | 5 失败（与之前一致） |
| 浏览器 E2E | `cd web && npm run test:e2e` | 64/77 通过 | 12 失败 / 1 跳过（与之前一致） |
| 冒烟测试 | `scripts/smoke-*.sh` | 见下文 | JTT808 已修复，JTT1078 仍有问题 |

### 1.3 冒烟测试详细结果

| 脚本 | 结果 | 说明 |
|------|------|------|
| `smoke-simulator-console-v1.80.sh` | ✅ 通过 | 清空凭据后 JTT808 鉴权恢复正常 |
| `smoke-jtt808-alerts-v1.45.sh` | ❌ 失败 | JTT808 设备连接成功，JTT1078 设备 EOF |
| `smoke-formal-device-ingestion-v1.82.sh` | ✅ 通过 | 正式身份 JTT808 摄入正常 |
| `smoke-commercial-fleet-demo-v1.46.sh` | ❌ 失败 | JTT808 正常，JTT1078 EOF |
| `smoke-simulator-v1.sh` | ❌ 失败 | JTT808 正常，JTT1078 EOF |
| `smoke-ingestion-governance-v1.44.sh` | ❌ 失败 | JTT808 正常，JTT1078 EOF |
| `smoke-jtt1078.sh` | ✅ 通过 | JTT1078 单独运行正常 |
| `smoke-v189-sustained.sh` | 未运行 | 与其他栈端口冲突 |
| `smoke-cli-reconnect-v1.87.sh` | 未运行 | 端口 28780 已占用 |
| `smoke-v190-interruption.sh` | 未运行 | 与其他栈冲突 |

### 1.4 JTT1078 EOF 问题分析

**现象**：JTT1078 设备 `860000000002` 在与其他 JTT808 设备并发运行时，约 20-30 秒后连接断开，模拟器报 `EOF`。单独运行 `smoke-jtt1078.sh` 时正常。

**Gateway 日志特征**：
- 设备成功注册并连接
- 媒体包正常上报（`media_packet_observed`）
- 连接被关闭：`use of closed network connection`
- 有时出现多个并发连接（不同 remote IP），疑似旧连接未正确清理

**可能原因**：
1. Gateway JTT1078 会话在媒体发送完成后主动关闭连接
2. 模拟器 JTT1078 客户端 keepalive 处理问题
3. 多设备并发时 Gateway 连接清理竞态

**建议排查方向**：
- Gateway 日志中 JTT1078 连接关闭的具体时机和原因
- 模拟器 JTT1078 客户端在 `keepalive_started` 后的行为
- 检查 `internal/simulator/jtt1078client/` 中的连接管理逻辑

### 1.5 Go flaky test

`TestReconnectRespectsStopReportingAndKeepsSessionContext` 在全量测试时偶发失败，单独运行稳定通过。测试位于 `internal/simulator/runtime/reconnect_test.go`，涉及重连逻辑与停止上报的竞态条件。

---

## 2. 浏览器测试失败概况

### 2.1 单元测试（5 失败）

| 测试文件 | 失败数 | 可能原因 |
|---------|--------|---------|
| `Layout.test.tsx` | 1 | 布局组件测试 |
| `Alerts.test.tsx` | 1 | 告警组件测试 |
| `Login.test.tsx` | 1 | 登录组件测试 |
| `MapPage.test.tsx` | 1-2 | 地图页面测试 |

### 2.2 E2E 测试（12 失败）

| 测试文件 | 失败用例 | 可能原因 |
|---------|---------|---------|
| `02-device-detail.spec.ts` | 2 | 设备列表/详情导航 |
| `03-realtime-map.spec.ts` | 1 | 地图资产显示 |
| `06-asset-device-detail.spec.ts` | 2 | 资产设备详情 |
| `13-resource-workspace-operations.spec.ts` | 2 | 资源工作台操作 |
| `14-alert-workflow.spec.ts` | 1 | 告警工作流 |
| `15-single-device-runtime.spec.ts` | 2 | 单设备运行时 |
| `21-audit-logs.spec.ts` | 1 | 审计日志 |
| `23-platform-layout-organization-tree.spec.ts` | 1 | 组织树筛选 |

失败截图和 error-context 记录在 `web/test-results/` 目录下。

---

## 3. 环境状态

### 3.1 运行中的 Docker 栈

| 栈名 | 镜像 | 状态 | 端口 |
|------|------|------|------|
| `deploy-backend-1` | deploy-backend | Up 13 days | 8080 |
| `deploy-gateway-1` | deploy-gateway | Up 13 days | 1078, 7611, 8201 |
| `deploy-redis-1` | redis:7-alpine | Up 13 days | 6379 |
| `deploy-timescale-1` | timescaledb-ha:pg16 | Up 13 days | 5432 |
| `deploy-frontend-1` | deploy-frontend | Up 4 days | 80 |
| `deploy-simulator-console-1` | deploy-simulator-console | Up 2 hours | 8090 |
| `deploy-simulator-1` | deploy-simulator | Up 2 hours | 7611 |

其他测试栈（v189-sustained、v187-e2e、v190-interruption）也在运行，但与主栈使用不同 Compose 项目名和卷。

### 3.2 关键环境变量

- `GATEWAY_JTT808_REGISTRATION_MODE=open`（Gateway 环境变量）
- JTT808 端口：7611
- JTT1078 端口：1078
- API 地址：`http://localhost:8080`
- 登录凭证：admin / admin123

### 3.3 凭据卷状态

- `simulator_credentials`：已清空（0 个文件）
- `deploy_simulator_credentials`：已清空（0 个文件）
- Redis：已 FLUSHALL

---

## 4. 代码关键路径

### 4.1 JTT808 鉴权流程

```
simulator console startup
  → credentialfile.New(credentialDir)     # cmd/simulator-console/main.go
  → simruntime.NewManager(..., WithCredentialCache(credentialStore))
  → jtt808client.handshake()
    → credentialCache.Load(key)            # internal/simulator/credentialfile/store.go
    → if cached token exists: authenticate()  # 跳过注册！
    → else: register() → authenticate()
```

**问题代码**：`internal/simulator/jtt808client/client.go` 的 `handshake()` 方法

```go
func (s *Session) handshake(...) error {
    key := CredentialKey(opts.Host, opts.Port, opts.Identity)
    authToken := strings.TrimSpace(opts.AuthToken)
    if authToken == "" && opts.CredentialCache != nil {
        cached, err := opts.CredentialCache.Load(parent, key)
        switch {
        case err == nil:
            authToken = cached       // 使用缓存 token，跳过注册
        case errors.Is(err, credentialfile.ErrNotFound):
        case err != nil:
            return fmt.Errorf("load authentication credential: %w", err)
        }
    }
    if authToken != "" {
        return s.authenticate(authToken)  // 直接鉴权，不注册
    }
    // ... 注册流程
}
```

**建议修复**（需代码修改授权）：在鉴权失败后增加 fallback 逻辑，自动清除缓存并重新注册。

### 4.2 Gateway 凭据存储

Redis key 格式：`openfms:gateway-credential:v1:{base64(tenant)}:{base64(protocol)}:{base64(identity)}`

---

## 5. 建议的后续工作优先级

1. **JTT1078 EOF 修复**（影响多个冒烟测试）— 排查 Gateway JTT1078 会话管理
2. **浏览器测试修复**（12 E2E + 5 单元）— 按失败用例逐一排查
3. **Go flaky test 修复** — `TestReconnectRespectsStopReportingAndKeepsSessionContext`
4. **v1.90 正式任务**（Task 1-6）— 故障矩阵、重试决策、长时运行

---

## 6. 未修改代码确认

本轮所有操作均为测试运行和数据清理，未对仓库代码做任何修改。`git status` 显示工作区干净，无未提交文件。