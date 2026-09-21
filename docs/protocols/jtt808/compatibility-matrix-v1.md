# OpenFMS JT/T 808 兼容性矩阵 v1

**状态:** Active

**实现基线:** Product Runtime v1.87 候选实现；整版交付状态见 [v1.87 状态](../../releases/v1.87/status.md)

**兼容结论:** 部分兼容；不得表述为完整支持 JT/T 808-2011、2013 或 2019

## 1. 状态定义

| 状态 | 含义 |
| --- | --- |
| `supported` | 有明确实现边界，并有静态 fixture 或自动化回归覆盖 |
| `partial` | 仅覆盖 OpenFMS 当前 P0 子集，仍有字段、版本或厂商差异未实现 |
| `planned` | 已识别需求和边界，但当前没有可用实现 |
| `unsupported` | 当前明确拒绝或不处理，不能用于验收 |

## 2. 版本与帧层兼容

| 能力 | 2011 / 2013 legacy header | 2019 versioned header | 状态与说明 |
| --- | --- | --- | --- |
| `0x7e` 帧边界 | 支持 | 支持 | `supported`；连续空帧会跳过 |
| `0x7d 0x01` / `0x7d 0x02` 转义 | 支持 | 支持 | `supported`；非法或截断转义会拒绝 |
| XOR checksum | 支持 | 支持 | `supported` |
| 消息体长度校验 | 支持 | 支持 | `supported`；声明长度必须与帧内实际长度完全一致 |
| 终端手机号 / ID | 6 字节、12 位 BCD | 10 字节、20 位 BCD | `supported`；非法 BCD nibble 会拒绝 |
| 协议版本标识 | 不适用 | 解析 1 字节版本号 | `partial`；仅用于安全识别和诊断 |
| 加密消息 | 不支持 | 不支持 | `unsupported`；返回明确 encryption type 错误 |
| 分包消息 | 不支持 | 不支持 | `planned`；当前识别分包元数据后明确拒绝，不会把单个分片当完整消息处理 |
| 分包重组 / 补传 | 不支持 | 不支持 | `planned` |

说明：legacy header 解码可承载 2011 / 2013 共有的 P0 消息头形态，但 OpenFMS 尚未逐字段解析并区分两个版本的注册体差异。因此版本兼容状态仍是 `partial`。

## 3. P0 消息兼容

| 消息 | 方向 | 状态 | 当前边界 |
| --- | --- | --- | --- |
| `0x0100` 终端注册 | 终端 -> 平台 | `partial` | legacy header 可握手；身份取 header BCD；注册体只作为 opaque payload 接收，不声明完整字段兼容 |
| `0x8100` 注册应答 | 平台 -> 终端 | `partial` | 显式开放注册时返回随机凭据；Redis 摘要写入成功后应答；重复注册返回终端已注册，不取回或覆盖旧凭据；2019 握手不支持 |
| `0x0102` 终端鉴权 | 终端 -> 平台 | `partial` | 校验 Redis 凭据摘要及注册/鉴权身份；支持已有凭据直接鉴权；错误、过期凭据和存储故障不放行 |
| `0x0002` 心跳 | 终端 -> 平台 | `supported` | decode、空 payload、平台通用应答有 fixture / 回归 |
| `0x0200` 位置信息汇报 | 终端 -> 平台 | `partial` | 基础位置、时间、速度、方向、点火和当前已映射附加项 |
| `0x0201` 位置查询应答 | 终端 -> 平台 | `partial` | 复用当前基础位置解析；查询应答附加语义未完整解析 |
| `0x0001` 终端通用应答 | 终端 -> 平台 | `supported` | 应答流水号、应答消息 ID、1 字节结果解析已覆盖 |
| `0x8001` 平台通用应答 | 平台 -> 终端 | `supported` | legacy 心跳、定位、位置查询应答 ACK 字段顺序和结果宽度有回归；2019 应答编码未支持 |

## 4. 定位与报警字段

| 字段 / 报警 | 状态 | 说明 |
| --- | --- | --- |
| 经纬度、海拔、速度、方向 | `supported` | 归一化为 `NormalizedTelemetry` 基础字段 |
| BCD 时间 | `supported` | 校验 BCD nibble、时分秒和真实日历日期 |
| 点火状态 | `supported` | 当前映射状态位 bit 0 |
| SOS、超速、疲劳驾驶、定位故障 | `partial` | 按当前 bit 映射生成 alarm hint；最终业务告警由 Pipeline 决定 |
| 震动 / 异动、主电源断电 | `partial` | OpenFMS demo 扩展映射，真实厂商 bit 需单独确认 |
| 里程、油量、温度、卫星数 | `partial` | 仅覆盖当前实现的附加项 ID 和长度 |
| 厂商私有附加项 / 报警 | `planned` | 必须按厂商 compatibility note 和脱敏 fixture 增量接入 |

## 5. Golden Fixture 基线

静态 fixtures 位于：

```text
internal/gateway/codec/jtt808/testdata/golden/
```

当前覆盖：注册、鉴权（含转义）、心跳、位置 + 报警、终端通用 ACK、2019 versioned header。样本均为 OpenFMS 自有合成报文，不包含标准原文或真实设备秘密。

命名、脱敏、来源和归档规则见同目录 `README.md`。数据驱动回归位于 `internal/gateway/codec/jtt808/golden_test.go`。

## 6. 明确缺口

- 没有真实厂商报文样本，尚未完成设备型号 / 固件级兼容验收。
- 2019 注册体、鉴权体、下行应答和完整握手未实现；versioned 注册会返回明确 unsupported 错误。
- 未实现加密、分包重组、补传、RSA、批量位置和多媒体消息。
- legacy 注册体未按 2011 / 2013 逐字段解析，当前只依赖 header identity 建立 demo session。
- 协议凭据不等于设备所有权、租户授权或正式建档；开放 demo 注册不能作为公网身份认证方案。
- Redis 凭据有有效期，数据丢失后旧凭据不能继续使用；本版不改变 Redis 持久化策略。模拟器凭据保存在独立命名卷，不能用清空业务 Redis 恢复单台设备。
- 厂商私有附加项和报警位必须有合法来源、脱敏样本和独立回归后才能加入矩阵。
