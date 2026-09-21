# OpenFMS v1.87 注册、鉴权与重连设计

**状态:** 主线已复核，按 2026-09-10/12 意见修订
**日期:** 2026-09-10  
**范围:** legacy JT/T 808 注册鉴权、Gateway 会话生命周期及模拟器凭据持久化

## 1. 边界与不变量

本版凭据只证明终端完成了 JT/T 808 接入握手，不代表设备已建档、归属租户、绑定资产或取得业务 API 权限。Unknown Device、Claim、资产绑定、组织和租户授权继续由既有业务链路处理，Gateway 不因鉴权成功直接写业务实体。

仅 JT/T 808 legacy 握手使用本设计的注册、鉴权和 12 位终端手机号规范化。JT/T 1078 和 Teltonika 保持各自 codec 的身份与握手规则，不应用 JT/T 808 补零、BCD 或凭据规则。本版仍不支持 JT/T 808-2019 注册鉴权。

以下安全不变量必须由代码和测试共同保证：

1. Redis 只保存高熵凭据的 SHA-256 摘要，不保存明文。
2. 已有有效凭据的身份不能匿名重复注册、取回或覆盖凭据。
3. Redis 不可用、写入失败、容量不足和配置无效均失败关闭。
4. 认证失败不能重置凭据、踢掉合法会话或触发业务数据副作用。
5. 鉴权后的报文身份必须在 ACK、`Touch`、诊断、规范化、Redis 发布和 `OnEvent` 前匹配当前会话。
6. 同一数字身份的不同协议会话可同时存在；命令只发往请求指定的协议。
7. `device:status` 保持设备聚合在线语义：首个协议会话上线时发布 online，某协议断线时若仍有其他协议会话则不发布 offline，最后一个协议会话退出才发布 offline。

## 2. 组件与接口

共享 `protocol.Codec` 不增加 Redis 或凭据依赖。JT/T 808 codec 增加可注入的窄接口，由 `cmd/gateway` 用 Redis 实现装配；其他 codec 保持无状态构造。

```go
type CredentialStore interface {
    Create(ctx context.Context, scope CredentialScope, digest []byte, ttl time.Duration, capacity int) error
    Lookup(ctx context.Context, scope CredentialScope) ([]byte, error)
    Delete(ctx context.Context, scope CredentialScope) error
}

type CredentialScope struct {
    TenantID string
    Protocol string
    Identity string
}
```

`Create` 的结果区分 `ErrExists`、`ErrCapacity` 和存储故障；`Lookup` 区分不存在与存储故障。codec 生成明文凭据、计算摘要并调用存储，只有 Redis 原子写成功后才发送成功注册应答。比较摘要使用 `crypto/subtle.ConstantTimeCompare`。`Delete` 只供明确的、按租户/协议/规范化身份定位的运维重置使用，不暴露匿名网络重置入口。

JT/T 808 codec 构造参数包括租户、准入模式、凭据 TTL、容量和凭据存储。默认注册表中的无配置 codec 只用于纯编解码测试；Gateway 启动时必须替换为完成校验并注入存储的实例。

## 3. Redis 数据与原子注册

部署租户来自受信配置，不使用终端自报值。键采用版本化且按租户/协议分槽的形式：

```text
记录: openfms:gateway-credential:v1:{<tenant>:jtt808}:<normalized-identity>
索引: openfms:gateway-credential-expiry:v1:{<tenant>:jtt808}
```

记录值为小写十六进制 SHA-256 摘要，设置独立 TTL；过期索引以 Unix 秒为 score。注册由单个 Lua 脚本完成：先删除索引中已过期成员，再检查记录是否存在；存在则返回“已注册”；随后检查索引容量，达到上限则拒绝；最后以 `SET ... NX EX` 写记录并 `ZADD` 索引。记录创建和索引更新在同一 Redis 原子执行中完成；并发同身份请求至多一个成功。若索引残留但记录已提前消失，脚本允许修复该成员后创建。

默认 TTL 为 30 天（`720h`），允许范围 1 小时至 90 天；默认容量为每部署租户、每协议 10,000 条，允许范围 1 至 1,000,000。TTL 到期后旧凭据认证失败。容量是接入防滥用边界，不是业务设备配额。

凭据由 `crypto/rand` 生成 32 字节并以无填充 base64url 编码，共 43 个 ASCII 字符。明文只存在于首次成功注册应答和模拟器本地受限文件中，不进入日志、诊断、SSE、Console JSON、浏览器状态或测试输出。

## 4. 配置与准入

新增 Gateway 配置：

| 变量 | 取值与默认 | 校验 |
| --- | --- | --- |
| `GATEWAY_JTT808_REGISTRATION_MODE` | `disabled`（默认）或 `open` | 其他值启动失败 |
| `GATEWAY_JTT808_CREDENTIAL_TTL` | `720h` | 解析失败或超出 1h..2160h 启动失败 |
| `GATEWAY_JTT808_CREDENTIAL_CAPACITY` | `10000` | 超出 1..1000000 启动失败 |
| `GATEWAY_HANDSHAKE_TIMEOUT` | `5s` | 超出 1s..30s 启动失败 |

`production`、`prod`、`staging` 严格环境禁止 `open`，配置后 Gateway 启动失败并指出变量。development/demo 也不会静默开放注册，必须显式设置 `open`。`disabled` 仍允许已有凭据直接鉴权，但拒绝新注册。

Compose demo 显式配置 `open`。本版不修改 Redis AOF 或 Redis 持久卷策略；Gateway 进程重启且现有 Redis 实例仍保留记录时可直接鉴权，但 Redis 数据丢失后的恢复不在本版承诺范围内。

## 5. 握手与结果语义

握手接受两条入口：

1. 首帧 `0x0100`：仅在准入模式为 `open` 时创建新凭据，成功回 `0x8100` 后继续等待同身份 `0x0102`；已有记录拒绝，绝不返回原凭据。
2. 首帧 `0x0102`：查找既有摘要并直接鉴权，成功后建立会话，无需重新注册。

注册应答 `0x8100` 校验并使用终端注册流水号，结果定义为：

| 结果 | 本版含义 | 凭据体 |
| --- | --- | --- |
| `0` | 成功 | 32 个随机字节的无填充 base64url 凭据，当前编码长度为 43 字节 |
| `1` | 车辆已被注册 | 空 |
| `2` | 数据库中无该车辆 | 空 |
| `3` | 终端已被注册 | 空；匿名重复终端注册使用此结果 |
| `4` | 数据库中无该终端 | 空 |

结果码含义遵循 JT/T 808 注册应答表。本版只在可明确表达的重复终端场景发送结果 `3`；准入关闭、容量不足、Redis/内部错误直接断开连接，不借用标准结果码表达内部故障。认证使用 `0x8001` 对 `0x0102` 应答：结果 `0` 成功，`1` 失败。模拟器必须分别校验应答消息 ID、应答流水号、被应答消息 ID、结果值、消息体长度和成功注册时的 base64url 凭据结构；错误、空或过期凭据不得进入在线状态。wire 失败应答不暴露“身份不存在”和“摘要不匹配”的区别。

Gateway 在调用 handshake 前计算一个绝对截止时间，并同时设置 socket 读写期限；Redis context 使用同一个截止时间，不因注册、写应答或鉴权阶段切换而重新计时。成功后清除握手期限并切换为正常心跳读期限。无数据、半帧、只注册不鉴权和对端不读应答都必须在总期限内关闭。仅协议有标准失败表达且连接仍可写时发送负应答；内部容量、存储和上下文错误直接关闭并记录不含凭据的原因。

## 6. 会话、身份和命令

会话键为 `(protocol, normalized identity)`。`session.Manager` 的注册、获取、触达和注销均使用协议加身份；只有同协议同身份的新合法连接才替换旧连接。失败握手发生在注册会话之前，不能影响已有连接。

每个 codec 负责自己的身份规范化。JT/T 808 在握手和后续帧比较时使用同一个 legacy 规范化函数；不得以该函数处理 JT/T 1078 或 Teltonika 身份。鉴权后收到空身份可按既有 framing 明确拒绝，非空且不匹配立即终止连接，不发送成功 ACK，也不触发任何诊断消息或数据更新。

命令分发器已先选择协议 Server，`Server.SendCommand` 必须用 `Codec.Name()` 和设备身份取得会话，防止同号设备的命令发往另一协议。

聚合在线状态按身份的活跃协议会话计数：从 0 变 1 发布 online，从 1 变 0 发布 offline，1 以上的协议增减不发布状态。相同协议的合法替换不产生 offline/online 抖动；旧连接退出因实例不再是当前值而被忽略。该规则匹配现有只有 `device_id/online` 的 `device:status` 消费契约。

## 7. 模拟器凭据与重连

Console runtime 与命令行模拟器共用 JT/T 808 client 的严格握手逻辑：有缓存凭据时先直接鉴权；失败后报告错误且不自动注册。无缓存时按配置执行首次注册并原子保存返回凭据，随后鉴权。Gateway 重启且 Redis 完整时客户端使用原凭据有限退避重连。

Simulator Console 和命令行模拟器在服务端共享凭据目录，默认 `/var/lib/openfms-simulator/credentials`，目录通过 Compose 命名卷持久化。缓存键使用调用者原样提供的 `host:port + protocol + identity`，不做主机别名解析或规范化，防止不同调用目标或同号协议误用。每个键使用独立记录与独立跨进程 `flock` 锁；文件权限为 `0600`、父目录 `0700`，更新采用同目录临时文件、`fsync`、`rename`。损坏文件失败关闭并给出可解释错误，不把内容返回浏览器。

命令行模拟器通过同一存储实现使用可配置文件路径；容器运行时挂载同一受限目录。`bad_auth` 只在本次连接复制合法凭据后替换为瞬态错误值，绝不写回缓存。旧凭据被拒绝时不自动删除或匿名重注册；操作者先执行限定身份的凭据重置，再删除对应本地缓存项并重新注册。

## 8. 重置、故障与可观测性

凭据重置必须同时明确租户、协议和规范化身份。运维操作调用 `CredentialStore.Delete` 或文档中的精确单键命令，并记录操作者、目标和时间；禁止 `FLUSHDB`、通配删除和认证失败自动重置。本版不新增面向终端或匿名用户的重置 API。

Redis 不可用时 Gateway 启动连接失败沿用现状；运行中 Lookup、Register 或 Delete 失败均拒绝相应操作。注册成功应答写失败时凭据记录可能已创建，但不会泄露；后续只能显式重置，不能再次匿名注册取回。

日志和诊断只记录连接 ID、协议、规范化身份、阶段和分类错误，不记录明文凭据或摘要。Console 事件使用 `registration_rejected`、`authentication_failed`、`credential_missing` 等稳定分类，不包含服务端存储细节。

## 9. 验证与交付

协议单测使用手工固定的静态十六进制样本，至少覆盖成功注册应答、失败结果、错误流水号、错误被应答消息 ID、截断体和错误凭据。成功凭据校验其 base64url 解码为 32 字节随机值，不把当前 43 字节编码长度当作未来凭据格式的唯一安全条件。不可由待测 codec 在运行时生成所有期望帧。

Gateway/Manager 单测覆盖直接鉴权、并发重复注册、Redis 故障、握手读写超时、鉴权后身份变化在所有副作用前拒绝、同号多协议共存、合法替换和聚合在线状态。race 测试覆盖 Manager 与凭据文件并发访问。

隔离 smoke 使用独立 Compose project、端口、Redis/PostgreSQL、命名卷和专属身份；不停止或重建用户现有 `deploy-*` 栈，不清数据库/Redis，不删除持久卷。错误鉴权“无入库”使用没有后台模拟器的独占身份。既有 smoke 重复执行时显式管理自己的凭据，不能靠覆盖注册恢复。

交付前运行 Docker Go 全量测试、Gateway smoke、正式设备接入 smoke、Console smoke 和新增生命周期 smoke。`VERSION` 更新为 `v1.87`，更新兼容矩阵、运维指南与状态记录。没有真实硬件，本版最终状态必须保留“真实设备型号/固件验收未完成”。
