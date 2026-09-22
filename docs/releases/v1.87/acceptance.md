# OpenFMS v1.87 主线验收清单

**状态:** 主线审核与自动验收通过，Docker 已交付；用户人工验收待完成
**日期:** 2026-09-22
**范围:** 专项设计审核、代码验收、Docker 交付及人工体验

## 1. 主线优先核验

| 检查点 | 需要的证据 | 不能作为通过依据的现象 |
| --- | --- | --- |
| 正确/错误鉴权 | 协议应答结果、会话状态、该身份定位写入变化 | 仅看到 `0x8001` 消息 ID |
| 重连恢复 | 已有凭据直接鉴权；Gateway 重启前后记录与上报结果 | 每次重新注册成功 |
| 模拟器重建 | 服务端本地凭据保留，不能进入事件或浏览器 | 页面刷新成功，不代表容器重建成功 |
| 重复注册 | 原子拒绝覆盖，旧凭据及合法连接仍有效 | 只在单连接顺序测试中拒绝 |
| 同号多协议 | 两种协议会话同时存在，按协议下发与退出互不影响 | 两个协议分别单独运行成功 |
| 会话内身份变化 | 在 ACK、LastSeen 更新和发布前拒绝 | 仅拒绝注册/鉴权阶段的不一致 |
| 未完成握手 | 半帧、无数据、只注册、写阻塞在期限内释放 | 仅已鉴权连接有心跳超时 |
| 故障资源边界 | 测试 project、端口、卷、身份均明确隔离 | 使用当前 demo 数据再重置回来 |

## 2. 凭据设计审核

1. 凭据与租户业务授权分离，Unknown Device/Claim 语义不变。
2. TTL、容量、Redis 故障、过期和清空后的行为明确，注册成功前写入凭据记录。
3. 注册原子性覆盖并发请求，认证失败不能覆盖已有凭据或踢掉合法会话。
4. 模拟器的凭据缓存包含网关目标和协议/身份；切换到另一网关不得误用旧凭据。
5. 服务端本地文件以受限权限保存，读写有并发保护，重建所需目录挂载明确。
6. Console 返回 JSON、SSE、收发事件、错误文本和日志均不包含鉴权码；错误鉴权注入不污染缓存。
7. 严格环境不会因默认参数开启匿名注册；配置无效时启动失败可解释。
8. 凭据重置是明确且限定身份的运维操作，不使用全库清空，不提供匿名凭据重置入口。

## 3. 协议与业务回归

- 应答流水号、消息 ID、结果、长度分别校验，采用独立静态负样本。
- JT/T 808 仍准确标明 legacy 部分兼容；808-2019 握手继续明确不支持。
- JT/T 1078/Teltonika 不被错误施加 808 的身份补零和握手规则。
- 相同设备不同协议的在线状态不能被某一连接退出误写为全设备离线；检查事件和快照语义。
- Console、命令行及已有 smoke 的身份/凭据使用方式一致，重复运行 smoke 不因丢失凭据失败。
- `request_location_once`、`set_position_report_interval` 与既有视频控制边界保持可用，命令发送到正确协议会话。
- 对错误鉴权的“无入库”断言使用独占测试身份，排除后台模拟器继续上报导致假失败或假成功。

## 4. 主线交付步骤

1. 读取专项提交及完整 diff，检查是否包含计划外改动。
2. 检查独立样本、失败路径和隔离 smoke 是否覆盖上述风险；按缺口补跑必要测试。
3. 记录审核结论为“通过，可进入人工验收”或“需修订”，给专项明确反馈；代码保持版本分支，用户验收后再合并 main。
4. 测试通过后更新用户原 Docker project 中受影响镜像和版本。明确主线重建路径，避免新建第二套占用相同端口的验收栈。
5. 核对 frontend 版本、Console Build、服务健康及正常模拟上报，保留数据库/Redis 数据。
6. 给用户最小验收步骤与访问地址，更新 `status.md`，如有未通过项目明确列出。

主线当前文件归主线维护；专项负责 `design.md`、实现、测试与 `status.md`。合并后按实际证据填写结果，不由本清单推定完成。

## 5. 审核记录

### 2026-09-10 首次通知核查

- 专项报告 HEAD 为 `90cac6e`，只有路线图基线，工作树干净，无实现交付。
- 主线结论：**不通过，需修订**。该提交不能作为版本完成或人工验收通过的证据。
- 已通知专项继续完成 Task 1-6，先提交设计供主线复核，再交付实现、测试和 Docker 证据。
- 用户正式开发授权保持有效；本次退回不需要用户重复授权。

### 2026-09-10 设计复核与独立失败基线

- 已审阅专项 `df50157` 设计，要求修订：保留 808 注册结果码标准含义；不改造用户 Redis 持久化；共享凭据文件加入跨进程保护；客户端不硬编码 43 字节凭据；限定跨协议在线聚合的当前边界。
- 结果码参考 [交通运输部公开协议附件表 8](https://xxgk.mot.gov.cn/2020/jigou/ysfws/202006/P020241212582302654708.pdf)：不能把车辆已注册解释为通用内部失败。
- 主线新增 `scripts/verify-jtt808-auth-wire.mjs`，仅使用 Node 内置 TCP/Buffer 独立构造报文，不复用项目 codec。
- 在隔离 `openfms-v187-mainprobe` project 使用当前 `deploy-gateway:latest` 镜像及独立 Redis，无业务数据库、无用户运行栈写入。
- 失败基线：终端 `13908246414` 注册后发送故意错误的凭据，网关仍返回成功；脚本以 `unexpected ACK result` 失败退出。证明该场景能检出旧行为，尚未证明 v1.87 修复通过。
- 脚本输出不包含凭据；每次默认采用新的合成身份，测试不清空 Redis。
- 旧代码基线的 Docker Go 定向回归 `go test ./internal/gateway/... ./internal/simulator/...` 全部通过。与新增 wire probe 的预期失败结合，说明旧测试尚未覆盖错误鉴权拒绝；不能把该回归结果当作新版通过。
- 主线隔离 probe 容器测试后已停止，用户原 `deploy-*` 栈未变更。

修复后在新镜像运行同一脚本，要求全部场景通过。运行示例（网络名按隔离栈设置）：

```sh
docker run --rm --network openfms-v187-mainprobe_default \
  -e JTT808_PROBE_HOST=gateway -e JTT808_PROBE_PORT=7611 \
  -v "$PWD/scripts/verify-jtt808-auth-wire.mjs:/probe.mjs:ro" \
  node:22-alpine node /probe.mjs
```

### 2026-09-12 候选镜像独立复核

- 候选镜像：`openfms-gateway:v1.87-candidate`，镜像标识前缀 `e832784ae908`；专项报告完整 manifest 为 `sha256:e832784ae9086040dbe2c33b353c8028c1fb2a5fb6d383e83fe784f445e6fbc8`。
- 主线使用独立 `openfms-v187-mainprobe` project、独立 Redis 和测试身份 `13902075461` 重跑上述 wire probe。
- 六项通过：注册后错误鉴权拒绝、正确鉴权、错误连接不驱逐合法会话、重复注册不泄露/替换凭据、直接鉴权重连、会话内身份变化拒绝。
- 专项此时实现尚未提交，HEAD 仍是设计提交 `df50157`，工作树存在代码变更；该镜像通过不代表最终提交验证通过。

主线新增并发复现发现：`session.Manager` 在释放会话锁后发布状态，旧连接的 offline 发布延迟时，新连接可能先发布 online，随后旧 offline 覆盖新状态。

独立测试通过 Go overlay 挂载至 session 包，在旧 offline 发布阶段设置屏障，再注册新连接并放行旧发布。Docker 结果：

```text
TestMainlineReconnectStatusPublicationOrder: FAIL
live reconnected session exists but last published status is offline: [true true false]
```

主线结论：**不通过，需修订**。已通知专项增加正式并发回归，修复状态发布顺序；不得用跨设备全局锁长时间等待 Redis 的方式制造新的阻塞。客户端应答身份检查、并发首次注册的缓存行为也需补齐。专项继续完成 Simulator/Console smoke、状态文档和实现提交，主线收到修订后再次复核。

本次未更新用户 `deploy-*` 运行栈，未合并 main，未推送远程。

### 2026-09-20 工作树恢复预审

专项报告临时工作树被清理，正在重建。主线实测 HEAD 为 `df50157`，存在未提交实现及新增 `internal/core/credential/`，尚无最终实现提交。

主线在 Docker 对恢复中的 Gateway、配置、Redis、Simulator 和命令入口执行 `go test -run '^$'` 编译检查。结果失败：`internal/gateway/codec/jtt808/golden_test.go:154` 仍以两个参数调用已改为四参数的 `buildRegistrationAck`。其余包显示 `no tests to run` 仅表示编译检查结果，不是功能回归通过。

预审修订清单：

| 优先级 | 发现 | 必须处理 |
| --- | --- | --- |
| P1 | 实现、模拟器缓存和回归测试尚未恢复完整，当前编译失败 | 完整恢复并提交，对新提交重跑全量及端到端验证 |
| P2 | `session.Manager` 的 `statusVersion` 与 `statusLocks` 按历史身份累积，没有回收路径 | 有界或安全回收，覆盖大量身份接入/退出和并发同身份；防止删除锁造成两把锁或版本 ABA |
| P2 | 凭据容量配置复用宽松 `envInt`，非法字符串回退默认值而不报错 | 仅对新增配置严格校验，补非法、溢出及空值测试 |
| P2 | `design.md` 恢复为旧稿，仍包含已被主线否决的 Redis 持久化、结果码重定义及凭据长度限制 | 恢复已审定规则，更新真实状态，不重复等待既有设计批准 |

主线结论：**不通过，需修订**。已通知专项继续执行；此次仅为恢复预审，不复用 9 月 12 日镜像通过记录认定当前源码通过。

主线承担此前使用 `/private/tmp` 安排长期开发的责任，已更新工程协作准则，要求专项先保存本地阶段提交，再迁移到持久工作树目录。目标路径为 `/Users/honsen/Documents/works/openfms-v2-worktrees/v187-gateway-lifecycle`，实际迁移完成前仍以专项确认的现有目录为准。不得覆盖既有目录，不得在专项写入时由主线并行搬移。

本轮仅运行编译检查，未启动或更新用户 Docker 服务，未合并 main，未推送远程。主线等待新的实现提交、clean 状态、镜像摘要及对应复跑证据后进入正式验收。

### 2026-09-20 持久工作树迁移核验

- `git worktree list` 已确认专项路径为 `/Users/honsen/Documents/works/openfms-v2-worktrees/v187-gateway-lifecycle`，旧临时路径不再作为该分支工作树。
- 分支为 `codex/v1.87-gateway-lifecycle`，HEAD 为 `11eb9bc WIP: checkpoint v1.87 lifecycle recovery`，主线检查时工作树 clean。
- 该提交保存了当前恢复成果，完成防丢失措施，不代表实现完成或测试通过。
- 前次预审修订项保持待完成；专项继续在持久目录恢复实现、修订并分阶段提交。正式验收仍需新的完整交付与对应验证证据。

### 2026-09-21 主线重新验证

- Gateway 基线 `105d805`，模拟器新提交 `a6ab047`。本次镜像构建时工作树仍有模拟器改动，不作为最终 clean 提交交付证据。
- Docker 定向回归：session、server、config、Simulator 各包通过；JT/T 808 包失败。`TestHandshakeWithPipe` 未注入凭据仓库而读取注册 ACK 超时；`TestHandshakeRejectsAuthenticationIdentityMismatch` 同样未迁移并导致 180 秒包超时。已退回专项修复，不能将编译通过或选择性测试等同于全包通过。
- 新镜像 `openfms-gateway:v187-review-105d805`，manifest list `sha256:a163db3e31e505196b230774342f4acbe528828ed45d6fd31ac0296706107900`。
- 独立 project `openfms-v187-mainreview`：八项 wire probe 全通过，测试身份 `13986018587`。覆盖静默握手期限、半帧握手期限、错误鉴权拒绝、正确鉴权、失败连接不驱逐合法连接、重复注册不泄露或替换凭据、直接鉴权重连、会话内身份切换拒绝。
- 验收配置已保存为 `test/compose.gateway-auth-review.yml`；使用独立 Redis、网络，无业务 DB，无宿主端口。复跑时通过 `GATEWAY_REVIEW_IMAGE` 指定待验镜像，先 `up -d --wait redis gateway`，再 `run --rm probe`。测试后已停止隔离栈，用户 `deploy-*` 未改动。
- 对 `a6ab047` 代码审核退回三项：客户端仍硬编码注册凭据为 43 字节 base64；并发注册重拨后握手失败未关闭当前连接；CLI 路线循环不再采用 `0x8103` 更新后的 Session 上报间隔。专项负责修复及回归。

当前结论：**需修订，尚不可交人工验收**。优先修复已发现回归并完成 Task 5/6，不扩展版本范围。主线未合并 main、未推送。

主线追加真实 Redis 验证：`internal/infra/redis/credential_integration_test.go` 在独立 Redis 中通过，覆盖 24 个并发注册竞争仅一个成功且摘要不被覆盖、容量上限、租户/协议隔离、定点删除释放容量、TTL 到期与容量回收。通过 `OPENFMS_TEST_CREDENTIAL_REDIS_ADDR` 显式启用；未配置时跳过，不连接默认业务 Redis，不执行全库清理。

### 2026-09-21 第二轮修订复核

- 专项 `2fb677b` 修复旧握手 fixtures、动态凭据限制、重拨失败连接清理和 CLI 间隔更新，并补充 Server 期限/身份变化零副作用测试。
- 主线独立执行 Docker `./scripts/test-go.sh -count=1 -timeout=120s` 全量通过。此命令不替代需要显式环境变量启用的外部数据库集成验证。
- 主线已将 `a6ab047` 和 `2fb677b` 合入 `codex/v1.87-lifecycle-review`，未合入 `main`。
- 剩余：有限退避自动恢复、隔离 CLI/Console/Gateway 重启 smoke、最终版本文档与镜像、主线用户 Docker 更新。尚未标记整版完成。

### 2026-09-22 隔离业务链路验证

- 主线对合入的第二轮修订执行 server/session/client/credentialfile `-race -count=10`，全部通过。
- 独立业务栈 `openfms-v187-e2e`（`test/compose.lifecycle-review.yml`）启动并通过健康检查。原有 `smoke-gateway.sh` 通过：正式身份定位从 0 增至 10，Unknown seen_count 从 0 增至 3，Unknown 正式遥测仍为 0；途中断线重连和 JT/T 1078 控制信令/保活通过。
- `smoke-simulator-console-v1.80.sh` 通过：Console 复用 CLI 的凭据，正式身份定位从 10 增至 14。
- 隔离 Console 容器 `--force-recreate` 后，`scripts/verify-simulator-lifecycle.mjs prepare` 通过：事件出现直接 `0x0102`，不出现 `0x0100`，持续发送定位。
- 同脚本 `fault` 模式通过：错误鉴权产生失败，无定位发送且没有重复鉴权重试；关闭故障后原凭据恢复有效并成功定位。
- 以上针对第二轮实现，不代替尚未交付的自动重连代码验证。`recovered` 模式已准备，待新候选镜像运行时重启隔离 Gateway 后执行。
- 主线已准备 VERSION v1.87、兼容矩阵及 `operations.md`，尚未更新用户运行栈。当前仍不能标记整版交付完成。

### 2026-09-22 最终交付

- 主线接手专项未完成的重连草稿，提交 `0514025`：有限退避、连接代次校验、主动断开/停止上报保护、成功会话上下文保留；提交 `4832059` 修正并发注册重拨失败的空连接清理。专项 `d887c59` WIP 不合入。
- 上述最终运行时代码的全量 Go 回归通过；runtime/CLI/client 新增回归的 race 10 轮通过。专项只读复核主线两笔修复，无阻断项。
- 新候选实际重启隔离 Gateway 后，`verify-simulator-lifecycle.mjs recovered` 通过，自动恢复后持续上报；随后 `fault` 模式通过。
- `sh scripts/smoke-cli-reconnect-v1.87.sh` 在第一条上报后自动重启隔离 Gateway，CLI 恢复后发送完全部 10 个点并正常退出。
- 用户原 `deploy` project 已更新 Gateway、Simulator、Simulator Console、Frontend；Backend/Redis/TimescaleDB 运行实例与数据保留。未执行全库清理或删除卷。
- 实际浏览器验收：`admin` 正常登录，Web 显示 v1.87；地图沪A1002最后上报为 2026-09-22 11:25:26，聚焦后资产弹窗正常；Console 显示构建提交 4832059。
- Console `/api/build-info` 返回 version=v1.87、commit=4832059、time=2026-09-22T03:21:56Z。
- 独立主线测试栈及旧专项 smoke 容器已停止，保留测试卷；用户 deploy 栈继续运行。

用户运行镜像（manifest list）：

| 服务 | SHA256 |
| --- | --- |
| Gateway | `c5c19f564286f5254ab241dd6289d90f74e8f1940c6e6e4948de0f6027519735` |
| Simulator | `4d96cb296c991f855c3fee9b3ffb07b9dcc98f3b1af22b9e44a8bbced7196c0e` |
| Simulator Console | `c9d5026ecae75c6f3d43748b5c7f7685343d25ddd7db3422f44eb482baf772f8` |
| Frontend | `9bf488c69937a913b98a74c49cfe2495774b94b85f466077df8ce12aee1c4da6` |

**最终主线结论：通过，可进行用户人工验收。** 当前保留审核分支，未合并 main、未推送远程；人工验收不是由自动测试代签。
