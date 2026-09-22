# v1.87 接入生命周期操作说明

本说明对应 v1.87 候选实现。是否已更新用户 Docker、是否允许人工验收，以 [状态](status.md) 和 [主线验收记录](acceptance.md) 为准。

## 凭据与重连

- 新 JT/T 808 终端在明确开放注册的 demo 环境获取随机凭据；网关在 Redis 中只保存摘要。
- Simulator CLI 与 Console 共用 `simulator_credentials` 命名卷。缓存按网关地址、端口、协议和终端身份区分；使用不同主机别名会被视为不同目标。
- 已有凭据优先直接鉴权，不通过重复注册取回凭据。容器重建时保留命名卷，不能使用 `down -v` 作为常规重启方式。
- 默认凭据有效期 720 小时，容量每租户/协议 10000 个；握手期限默认 5 秒。
- Gateway 重启且 Redis 记录仍在时，可复用凭据。Redis 数据丢失或凭据过期后，旧凭据失败是预期行为，不代表自动恢复能绕过鉴权。
- 模拟器错误鉴权注入不会覆盖正常缓存。关闭故障后仍使用原缓存。

## 配置

| 参数 | 默认值 | 边界 |
| --- | --- | --- |
| `GATEWAY_JTT808_REGISTRATION_MODE` | `disabled` | Compose demo 显式为 `open`；prod/production/staging 拒绝 open |
| `GATEWAY_JTT808_CREDENTIAL_TTL` | `720h` | 1 至 2160 小时 |
| `GATEWAY_JTT808_CREDENTIAL_CAPACITY` | `10000` | 1 至 1000000；非整数启动失败 |
| `GATEWAY_HANDSHAKE_TIMEOUT` | `5s` | 1 至 30 秒，覆盖握手读写及凭据查询 |
| `SIMULATOR_CREDENTIAL_DIR` | `/var/lib/openfms-simulator/credentials` | 服务端目录；不对浏览器返回凭据 |

## 失败处理

1. 鉴权失败：先检查是否开启错误鉴权注入，以及是否改变了网关地址、端口或身份。不要记录或分享鉴权码。
2. 已注册但本地无凭据：确认是否丢失模拟器命名卷。匿名重复注册不会取回原凭据；不要通过不断换身份掩盖正式设备问题。
3. Redis 不可用：先恢复 Redis，再重试；网关不会降级为无鉴权接入。
4. 确需重置某身份：先停止该测试终端，核对部署租户、协议、规范化身份及目标缓存条目，再由维护人员通过凭据 Store 的定点删除语义处理服务端记录和本地对应缓存。当前无匿名重置 HTTP 接口或通用运维 CLI，不应手工猜测 Redis key，也不能清空整个数据库。

## 主线复跑入口

### CLI 与 Console 切换

同一终端身份不要同时在 CLI 与 Console 中保持在线，否则两个已鉴权连接会互相替换。使用 Console 手动测试已有 demo 身份前，在项目根目录执行：

```sh
docker compose -p deploy -f deploy/docker-compose.yml stop simulator
```

Console 断开该身份后，恢复 demo CLI：

```sh
docker compose -p deploy -f deploy/docker-compose.yml start simulator
```

Console 的设备列表仍为进程内数据，容器重建后需重新生成列表；持久保留的是协议凭据，不是整套 UI 场景。正常连接中断后最多按 250ms、500ms、1s、2s、4s 尝试恢复；次数耗尽后显示错误，用户主动断开不自动恢复。

### 隔离验收

- `test/compose.gateway-auth-review.yml`：独立网络与 Redis，八项 wire probe。须通过 `GATEWAY_REVIEW_IMAGE` 指定候选镜像。
- `test/compose.lifecycle-review.yml`：独立业务测试栈，project 使用 `openfms-v187-e2e`；Backend 为本机 28780，Console 为本机 28790，不占用用户正式测试端口。
- `internal/infra/redis/credential_integration_test.go`：设置 `OPENFMS_TEST_CREDENTIAL_REDIS_ADDR` 指向独立 Redis 后执行。
- `scripts/verify-simulator-lifecycle.mjs`：`prepare` 验证缓存直接鉴权，重启隔离 Gateway 后用 `recovered` 验证持续上报，`fault` 验证错误鉴权及恢复。仅用于独立测试 Console，会生成/操作测试设备列表。
- `sh scripts/smoke-cli-reconnect-v1.87.sh`：固定独立 project，自动在 CLI 上报途中重启 Gateway，并断言路线完成。

这些合成测试不能替代真实设备型号、固件与厂商协议验收；808-2019 握手和真实 1078 媒体流不在本版范围。
