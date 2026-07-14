# OpenFMS 视频与多媒体蓝图 v1

**版本：** 1.0  
**日期：** 2026-07-14  
**状态：** 平台架构蓝图，供媒体数据模型、告警证据、设备通道、JT/T 1078、存储、直播和后续 Product Runtime 规划使用  

---

## 1. 目的

本文档定义 OpenFMS 视频与多媒体领域的长期边界，回答以下问题：

- 视频、图片、音频和派生预览如何建模。
- 媒体二进制保存在哪里，数据库保存什么。
- 媒体如何引用资产、设备、通道、司机、事件、告警和未来工单。
- MDVR、Dashcam、JT/T 1078、厂商平台和人工上传如何进入统一媒体模型。
- 告警截图、事件视频、历史录像和实时直播如何区分。
- 本地持久化卷与 S3 兼容存储如何共存。
- Web 和 API 如何安全访问媒体，而不暴露内部存储地址。
- 多租户、组织范围、审计、保留和删除如何治理。
- 哪些能力属于当前 P0，哪些延后到 P1/P2。

本文档不替代具体版本的 Design 或 Implementation Plan。Product Runtime v1.8 只实现本蓝图中的“告警媒体证据 MVP”切片。

---

## 2. 平台定位

媒体能力不是一个孤立的视频播放器，而是资产运营证据链的一部分：

```text
设备 / 通道
  -> 抓拍、录像、直播或厂商平台媒体
  -> 媒体对象与存储对象
  -> 关联事件、告警、资产和司机
  -> Web 预览、调查、处置和审计
```

OpenFMS 的媒体架构应同时满足：

- 轻量自托管：默认部署不强制 MinIO、Kafka、NATS 或大型媒体平台。
- 业务可追溯：媒体能解释“谁、何时、在哪个通道、因为什么产生”。
- 存储可替换：业务层不依赖本地路径、S3 bucket 或厂商 URL。
- 权限可继承：媒体不能成为绕过 tenant、organization scope 或资源权限的入口。
- 协议可扩展：JT/T 1078、厂商私有协议、HTTP upload 和第三方平台同步最终进入统一模型。
- 渐进演进：先做截图和事件证据，再做录像检索和直播，不为了未来规模提前引入重基础设施。

---

## 3. 设计原则

### 3.1 元数据与二进制分离

PostgreSQL 保存媒体业务元数据、关系和状态；媒体二进制保存在媒体存储后端。

禁止：

- 将大图片、音视频 BLOB 长期写入 PostgreSQL。
- 将 base64 视频塞入 telemetry、event 或 alert JSON。
- 将对象存储凭据放入 `metadata`。

### 3.2 媒体 ID 是稳定业务引用

Web、告警、事件和外部 API 应引用 `media_id`，而不是引用永久 URL。

底层文件可以从本地磁盘迁移到 S3，但 `media_id` 和业务关系保持不变。

### 3.3 原始媒体不可变

原始上传或设备生成的媒体一旦进入 `ready`，内容应视为不可变事实。缩略图、低码率预览、脱敏版本和 HLS 输出作为派生版本生成，不覆盖原始文件。

### 3.4 来源与业务引用分离

“媒体由哪个设备和通道产生”属于来源事实；“媒体被哪个告警、事件或工单引用”属于业务关系。二者不能长期混为同一组字段。

### 3.5 存储地址不是公共访问地址

`storage_uri`、bucket、object key 和本地路径只供服务端存储适配器使用。浏览器通过受控 API、认证 Blob 请求或短时 signed URL 访问。

### 3.6 直播会话与媒体文件分离

`media_streams` 表示短生命周期直播会话；`media_objects` 表示可持久化、可审计的媒体。直播保存为录像后，才创建媒体对象。

### 3.7 默认架构保持简单

媒体 metadata、告警证据和本地预览可以先在现有 backend 内实现。只有当直播、转码和高并发媒体传输成为真实需求时，才拆分独立 media service。

---

## 4. 媒体分类

| 分类 | 示例 | 是否进入业务媒体域 | 推荐存储 |
|---|---|---|---|
| 产品静态资源 | Logo、图标、默认图片 | 否 | Git + Web build assets |
| 设备抓拍 | 人工抓拍、报警截图 | 是 | media storage |
| 事件视频 | ADAS/DMS 事件前后录像 | 是 | media storage |
| 历史录像 | MDVR 定时录像、录像检索结果 | 是 | media storage 或设备侧索引 |
| 音频 | 对讲录音、设备录音 | 是 | media storage |
| 派生媒体 | 缩略图、预览、脱敏版本 | 是 | media storage |
| 实时流 | JT/T 1078、厂商直播 | 会话域 | media stream runtime |
| 文档证据 | 事故报告、签收单 | 未来可扩展 | media/document storage |
| Demo 媒体 | 合成截图、示例片段 | 仅 demo | repository-owned asset |

产品静态资源不应写入 `media_objects`。业务媒体也不应进入 Web build assets。

---

## 5. 当前实现基线

截至 2026-07-14，仓库已经具备：

- `media_channels`：设备媒体通道。
- `media_objects`：媒体对象及其直接业务关系。
- `media_streams`：直播会话占位模型。
- MDVR demo 的 CH1 / CH2 通道。
- 一条关联 alert、event、asset、device、driver 和 channel 的 demo clip。
- 告警详情中的轻量 `media_hints` 查询。
- `commands` 中 `take_photo`、开始/停止视频等能力方向。
- JT/T 1078 codec 和 gateway 接入边界。

当前仍缺少：

- 正式媒体状态机。
- 通用媒体仓储和 Media API。
- 可插拔存储适配器。
- 原始媒体与派生版本模型。
- 多业务引用关系表。
- 上传会话、校验和、大小、content type 等完整字段。
- 真实录像检索、直播播放和转码运行时。
- 保留、删除、审计与一致性修复流程。

因此当前表结构适合 P0 证据 MVP，但不应被视为完整生产媒体模型。

---

## 6. 领域模型总览

```mermaid
erDiagram
  DEVICES ||--o{ MEDIA_CHANNELS : has
  DEVICE_COMPONENTS o|--o| MEDIA_CHANNELS : describes
  MEDIA_CHANNELS ||--o{ MEDIA_OBJECTS : produces
  MEDIA_OBJECTS ||--o{ MEDIA_VARIANTS : has
  MEDIA_OBJECTS ||--o{ MEDIA_OBJECT_LINKS : referenced_by
  MEDIA_CHANNELS ||--o{ MEDIA_STREAMS : streams
  DEVICES ||--o{ MEDIA_STREAMS : owns
  ASSETS ||--o{ MEDIA_OBJECT_LINKS : links
  EVENTS ||--o{ MEDIA_OBJECT_LINKS : links
  ALERTS ||--o{ MEDIA_OBJECT_LINKS : links
  DRIVERS ||--o{ MEDIA_OBJECT_LINKS : links
```

建议长期核心实体：

| 实体 | 职责 |
|---|---|
| `media_channels` | 描述设备的视频/音频逻辑通道 |
| `media_objects` | 表示一个逻辑媒体事实 |
| `media_variants` | 表示原始、缩略图、预览、转码、脱敏等存储版本 |
| `media_object_links` | 表示媒体与告警、事件、资产、司机、工单等业务引用 |
| `media_streams` | 表示短生命周期直播会话 |
| `media_upload_sessions` | 未来表示上传、分片、补传和完成确认 |
| `commands` | 复用现有命令域发起抓拍、录像和直播控制 |

---

## 7. 媒体通道 `media_channels`

`media_channels` 表示 MDVR、Dashcam 或其他媒体设备的逻辑通道，例如：

- `CH1` 前向摄像头。
- `CH2` 驾驶室摄像头。
- `CH3` 车厢摄像头。
- `A1` 音频通道。

推荐保留现有字段，并逐步扩展：

| 字段 | 说明 |
|---|---|
| `tenant_id` | tenant 边界 |
| `device_id` | 通道所属主设备 |
| `component_id` | 对应 `device_components` |
| `channel_no` | 厂商或协议通道号 |
| `name` | 面向用户的名称 |
| `channel_type` | `front_camera` / `cabin_camera` / `rear_camera` / `cargo_camera` / `audio` |
| `status` | `active` / `inactive` / `faulty` |
| `capabilities` | 支持直播、抓拍、录像、音频、云台等能力 |
| `metadata` | 编码、最大分辨率、厂商扩展 |

通道和组件的区别：

- `device_components` 描述设备构成和总线关系。
- `media_channels` 描述媒体采集与播放语义。
- 同一个摄像头组件可以对应一个媒体通道，但两张表不应相互替代。

---

## 8. 逻辑媒体对象 `media_objects`

一条 `media_objects` 记录表示一个逻辑媒体事实，例如“一段 30 秒的前向碰撞事件视频”，而不是单纯表示一个文件路径。

### 8.1 当前 P0 字段

当前表包含：

```text
tenant_id
asset_id
device_id
driver_id
event_id
alert_id
channel_id
media_type
storage_uri
started_at
ended_at
duration_seconds
metadata
created_at
```

v1.8 继续使用这些字段，不为媒体证据 MVP 强制做大迁移。

### 8.2 目标字段

进入真实上传与存储阶段前，建议增加：

| 字段 | 说明 |
|---|---|
| `status` | 媒体生命周期状态 |
| `captured_at` | 设备拍摄时间 |
| `received_at` | 平台收到媒体或媒体通知的时间 |
| `source_device_id` | 来源设备 |
| `source_channel_id` | 来源通道 |
| `source_asset_id` | 拍摄时资产快照 |
| `source_driver_id` | 拍摄时司机快照 |
| `correlation_key` | 设备事件、厂商媒体 ID 或协议流水号 |
| `content_type` | 原始 MIME type |
| `original_filename` | 用户可见原始名称，经过清洗 |
| `size_bytes` | 原始大小 |
| `checksum_sha256` | 完整性校验 |
| `retention_until` | 自动保留截止时间 |
| `legal_hold` | 是否禁止自动删除 |
| `deleted_at` | 逻辑删除时间 |

### 8.3 媒体类型

建议将 `media_type` 收敛为媒体业务类型，而不是文件格式：

- `image`
- `snapshot`
- `video`
- `clip`
- `audio`
- `evidence`
- 未来 `document`

文件格式由 `content_type`、codec 和 variant 描述，例如 `image/jpeg`、`video/mp4`、H.264。

---

## 9. 媒体版本 `media_variants`

一个逻辑媒体可能有多个物理表示：

```text
原始视频
  -> 缩略图
  -> 低码率预览
  -> HLS manifest 与分片
  -> 脱敏版本
```

长期建议增加 `media_variants`，而不是把所有路径塞入 `media_objects.metadata`。

推荐字段：

| 字段 | 说明 |
|---|---|
| `id` | variant ID |
| `tenant_id` | tenant 边界 |
| `media_object_id` | 逻辑媒体 ID |
| `variant_type` | `original` / `thumbnail` / `preview` / `hls` / `redacted` |
| `status` | `pending` / `processing` / `ready` / `failed` / `deleted` |
| `content_type` | MIME type |
| `codec` | H.264、H.265、AAC 等 |
| `width` / `height` | 分辨率 |
| `bitrate` | 码率 |
| `size_bytes` | 文件大小 |
| `checksum_sha256` | 完整性校验 |
| `storage_provider` | `local` / `s3` / `oss` / `cos` |
| `storage_bucket` | bucket，可空 |
| `storage_key` | 内部 object key |
| `created_at` | 创建时间 |

HLS 分片不要求每个 segment 建一行数据库记录。一个 `hls` variant 可指向 manifest 和受控 object prefix。

P0 兼容策略：

- v1.8 仍使用 `media_objects.storage_uri` 和 metadata 中的 demo preview hint。
- P1 引入 `media_variants` 后，`storage_uri` 作为兼容字段逐步迁移。
- API 始终返回稳定 `media_id` 和 preview/content 能力，不向 Web 暴露迁移过程。

---

## 10. 来源与引用关系

### 10.1 来源事实

来源事实回答：

- 哪个设备产生。
- 哪个通道采集。
- 拍摄时属于哪个资产。
- 拍摄时司机是谁。
- 使用哪个协议或厂商媒体 ID。

来源字段属于 `media_objects`，应尽可能在媒体创建时固化，避免后续设备换绑导致历史证据归属变化。

### 10.2 业务引用

业务引用回答媒体后来被哪些资源使用：

- 告警证据。
- 事件证据。
- 资产媒体。
- 司机行为证据。
- 未来事故、工单、报告和导出包。

当前直接 `alert_id/event_id/asset_id/driver_id` 足够支持 P0。

长期建议增加 `media_object_links`。为了保留数据库外键，不建议只使用无约束的 `resource_type + resource_id`。

推荐结构：

```text
id
tenant_id
media_object_id
relation_type
asset_id
device_id
driver_id
event_id
alert_id
work_order_id
created_at
created_by
```

约束：

- 每行只允许一个业务目标字段非空。
- 所有关联资源必须与媒体属于同一 tenant。
- 同一媒体可通过多行 link 关联多个资源。
- `relation_type` 表达 `source`、`evidence`、`attachment`、`thumbnail_for`、`exported_copy` 等语义。

---

## 11. 媒体状态机

建议媒体对象状态：

```mermaid
stateDiagram-v2
  [*] --> pending
  pending --> uploading
  uploading --> verifying
  uploading --> failed
  verifying --> processing
  verifying --> quarantined
  processing --> ready
  processing --> partial
  processing --> failed
  ready --> expired
  ready --> deleted
  partial --> ready
  partial --> expired
  failed --> uploading: retry
  expired --> deleted
```

状态含义：

| 状态 | 说明 |
|---|---|
| `pending` | 已创建 metadata，文件尚未到达 |
| `uploading` | 正在上传或补传 |
| `verifying` | 校验大小、hash、content type |
| `processing` | 生成缩略图、预览或转码 |
| `ready` | 可按权限访问 |
| `partial` | 原始文件或部分 variant 可用 |
| `failed` | 上传、校验或处理失败 |
| `quarantined` | 内容安全检查未通过 |
| `expired` | 已到保留期限，不再对普通用户展示 |
| `deleted` | 逻辑删除完成或等待物理清理 |

媒体对象状态和 variant 状态要分开。原始视频可以 `ready`，而 thumbnail variant 仍然 `failed`。

---

## 12. 时间语义

媒体至少需要区分：

| 时间 | 来源 | 用途 |
|---|---|---|
| `captured_at` | 设备时间 | 告警、轨迹和事件关联 |
| `started_at` / `ended_at` | 媒体时间范围 | 视频片段与录像检索 |
| `received_at` | 服务端时间 | 延迟、补传和运营诊断 |
| `created_at` | 数据库时间 | 审计和记录生命周期 |

设备离线补传时，`captured_at` 与 `received_at` 可能相差数小时或数天。业务关联不得用 `created_at` 替代拍摄时间。

所有持久化时间使用 UTC `TIMESTAMPTZ`。Web 根据用户时区显示。

---

## 13. 存储抽象

### 13.1 统一接口

媒体业务层不直接操作本地路径或厂商 SDK，推荐抽象：

```go
type MediaStorage interface {
    Put(ctx context.Context, request PutRequest) (StoredObject, error)
    Open(ctx context.Context, ref StorageRef) (ReadHandle, error)
    Stat(ctx context.Context, ref StorageRef) (ObjectInfo, error)
    Delete(ctx context.Context, ref StorageRef) error
    SignedURL(ctx context.Context, ref StorageRef, ttl time.Duration) (string, error)
}
```

实现可包括：

- `LocalMediaStorage`
- `S3MediaStorage`
- 未来 `OSSStorage` / `COSStorage`

不要求所有实现都支持 signed URL。本地存储可以通过 backend 受控读取。

### 13.2 默认本地存储

媒体功能启用时，轻量自托管默认可使用持久化卷：

```text
/data/openfms/media
```

推荐 object key：

```text
tenants/{tenant_id}/{yyyy}/{mm}/{dd}/{media_id}/{variant_type}.{ext}
```

规则：

- object key 不使用用户原始文件名。
- 服务端必须阻止路径穿越。
- tenant 目录只是存储组织方式，真正授权仍以数据库 scope 为准。
- 本地文件不能由 nginx 作为公开静态目录直接暴露。

### 13.3 可选 S3 兼容存储

规模化部署可配置：

- AWS S3。
- MinIO。
- 阿里云 OSS。
- 腾讯云 COS。
- 其他 S3-compatible storage。

S3 是可选部署能力，不是 OpenFMS 核心 profile 的强制依赖。

推荐配置方向：

```text
MEDIA_STORAGE_DRIVER=local|s3
MEDIA_LOCAL_ROOT=/data/openfms/media
MEDIA_S3_ENDPOINT=...
MEDIA_S3_BUCKET=...
MEDIA_S3_REGION=...
```

### 13.4 禁止公开内部 URI

禁止将以下内容原样返回给 Web：

- `s3://bucket/key`
- `/data/openfms/media/...`
- `file://...`
- 包含 access key 的 URL
- 厂商永久播放地址

数据库中的 `storage_uri` 只能作为服务端内部兼容定位信息。

---

## 14. 存储与访问策略

### 14.1 小图片和 preview

适合由 backend 校验权限后直接返回：

```text
GET /api/media/{id}/preview
```

响应要求：

- 正确 `Content-Type`。
- `X-Content-Type-Options: nosniff`。
- 私有缓存策略。
- 不返回内部存储信息。

当前 Web 使用 Bearer token，因此图片预览应通过认证 HTTP client 获取 Blob，再使用临时 object URL。普通 `<img src>` 不会自动附加 token。

### 14.2 大文件和视频

本地存储可由 backend 支持受控 Range 请求，但不建议长期由业务 API 代理所有大视频流量。

S3 模式优先：

1. API 校验 tenant、scope 和 permission。
2. 生成短时 signed URL。
3. 浏览器直接从对象存储读取。
4. signed URL 到期后失效。

### 14.3 HLS / WebRTC

- HLS 适合录像和兼容性较好的延迟播放。
- WebRTC 适合低延迟直播。
- JT/T 1078 原始流不能直接假设浏览器可播放。

这些属于 P2 media runtime，不进入 v1.8。

---

## 15. 媒体接入方式

### 15.1 告警先到、媒体后到

ADAS/DMS 常见流程：

```mermaid
sequenceDiagram
  participant D as Device
  participant G as Gateway
  participant B as Backend
  participant M as Media Runtime
  participant S as Storage

  D->>G: 告警消息 + media hint
  G->>B: canonical event
  B->>B: 创建 event / alert
  B->>B: 创建 pending media object
  D->>M: 上传截图或事件视频
  M->>S: 保存媒体内容
  M->>B: 完成通知 + correlation key
  B->>B: 关联 media / event / alert
```

关键字段：

- device identity。
- channel number。
- vendor event ID / media ID。
- capture time。
- protocol sequence / message ID。
- checksum。

关联必须幂等。重复上传通知不能生成重复媒体对象。

### 15.2 媒体先到、告警后到

某些厂商平台可能先上传文件，再通过 webhook 发送业务事件。平台应允许先创建未关联 media object，后续通过 correlation key 建立 event/alert link。

### 15.3 人工上传

未来人工上传流程：

- API 创建 upload session。
- 校验文件类型和大小。
- 本地模式上传至 backend；S3 模式使用短时 presigned upload。
- 上传完成后校验 size、hash 和 MIME。
- 建立业务 link。

人工上传必须记录 actor account 和 audit log。

### 15.4 厂商平台同步

厂商 HTTP API、webhook 和云录像平台视为 media adapter，不得绕过 tenant、device identity、channel 和 media object 模型。

厂商 URL 可能会过期，应尽快转存或记录明确的 external/expired 状态，不能把短期 URL 当成永久证据。

---

## 16. JT/T 1078 与直播边界

### 16.1 Gateway 职责

JT/T 1078 gateway 负责：

- 连接与认证。
- 设备/通道识别。
- 音视频包解析。
- 流 session 识别。
- 基础包转发和连接状态。
- 向上游报告 session event。

Gateway 不负责：

- 长期录像存储。
- 大规模转码。
- HLS/WebRTC 播放服务。
- 录像检索业务。
- 用户和组织权限判断。

### 16.2 Media runtime 职责

未来 media runtime 负责：

- 接收 gateway 转发的媒体流。
- 解复用和必要的转封装。
- 生成 HLS/WebRTC/其他浏览器播放输出。
- 截图。
- 录像与事件片段。
- 播放会话鉴权。
- 流量和资源限制。

### 16.3 不使用 Redis 传输媒体字节

Redis 可保存：

- session registry。
- gateway instance。
- playback token。
- 短时状态。

Redis 不应承载视频包、HLS segment 或大媒体 payload。

### 16.4 模块化到独立服务的演进

P0/P1：

- metadata、证据 API 和本地 preview 位于现有 backend 模块中。

P2：

- 出现真实直播、转码和并发录像需求后，再拆分 `media-runtime`。
- 核心 backend 继续负责业务关系、权限、命令和审计。
- media-runtime 负责重媒体处理，不成为业务数据主库。

---

## 17. 实时流 `media_streams`

`media_streams` 表示直播会话，不表示永久录像。

建议目标字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` | tenant 边界 |
| `device_id` / `channel_id` | 来源 |
| `requested_by` | 请求账号 |
| `protocol` | JT/T 1078、vendor、WebRTC 等 |
| `gateway_id` | 当前 gateway instance |
| `status` | `requested` / `starting` / `active` / `stopping` / `stopped` / `failed` / `expired` |
| `started_at` / `ended_at` | 生命周期 |
| `expires_at` | 自动关闭时间 |
| `failure_code` | 失败原因 |
| `metadata` | 厂商或协议扩展 |

`stream_url` 不应是永久公开地址。API 应返回临时 playback descriptor 或 token。

并发控制应按 tenant、account、device 和 channel 限制，避免一个用户无限开启设备直播。

---

## 18. 指令与媒体协同

媒体操作复用现有 `commands`：

- `take_photo`
- `start_video_stream`
- `stop_video_stream`
- `start_recording`
- `stop_recording`
- `query_recordings`
- `request_event_clip`

命令只表示设备控制流程。命令响应中可返回 vendor media ID、session ID 或 pending media ID，但不能把整个媒体内容写入 command response JSON。

推荐关系：

```text
command
  -> command attempt
  -> device response
  -> media stream 或 media object
```

---

## 19. API 资源边界

### P0 / v1.8

```text
GET /api/alerts/{id}
  -> media_evidence

GET /api/media/{id}
GET /api/media/{id}/preview

GET /api/devices/{id}
  -> media_channels
```

### P1

```text
GET /api/media?asset_id=&device_id=&event_id=&alert_id=&from=&to=
GET /api/media/{id}/content
POST /api/media/uploads
POST /api/media/uploads/{id}/complete
```

### P2

```text
POST /api/media-streams
GET /api/media-streams/{id}
DELETE /api/media-streams/{id}
GET /api/devices/{id}/recordings
POST /api/devices/{id}/recording-requests
```

所有 API 返回稳定 media ID 和能力 descriptor，不返回永久内部 URL。

---

## 20. 多租户、组织范围与权限

### 20.1 Tenant 隔离

- 每个媒体 metadata、variant、link、stream 和 upload session 必须有 `tenant_id`。
- 所有 join 同时校验 tenant。
- object key 使用 tenant 前缀，但前缀不能替代数据库授权。
- 不做跨 tenant 物理文件复用。

### 20.2 Organization scope

媒体可见性继承权威业务父资源：

- 关联 asset 的组织范围。
- 关联 device 的显式 device scope 或绑定资产组织。
- 关联 alert/event 的可见 asset/device。
- tenant scope 可见当前 tenant 内符合权限的未归属媒体。
- 无有效业务 scope 时不可见。

知道 media UUID 不代表拥有访问权限。未授权和不存在使用非泄露式 not found。

### 20.3 权限演进

v1.8：

- 告警证据沿用 `alert:read`。
- 设备通道沿用 `device:read`。

P1 独立媒体中心出现后引入：

- `media:read`
- `media:write`
- `media:download`
- `media:delete`
- `stream:read`
- `stream:control`

下载原始视频可以比查看缩略图要求更高权限。

### 20.4 Signed URL 风险

signed URL 在有效期内可能被转发，因此：

- TTL 应短。
- 只对已授权请求生成。
- 生成行为写 audit log。
- 高敏感媒体可继续由 backend proxy，而不签发直链。

---

## 21. 内容安全

媒体上传和读取必须防止：

- 路径穿越。
- MIME 欺骗。
- 超大文件耗尽磁盘。
- 任意 URL fetch 引发 SSRF。
- 恶意压缩包或伪装文件。
- 视频解析器漏洞。
- 公共 bucket 泄露。

推荐控制：

- 文件大小上限。
- 扩展名、MIME 与 magic bytes 联合检查。
- 用户文件名只用于展示，经过清洗。
- 上传到隔离临时区，校验后转入 ready 区。
- 人工上传未来接入恶意文件扫描。
- 图片响应设置 `nosniff`。
- 不允许通过数据库 URI 读取任意本地文件或远程地址。

设备可信不等于媒体内容天然安全，尤其是第三方平台同步和人工上传。

---

## 22. 保留、删除与 Legal Hold

媒体成本主要由保留周期决定。建议租户策略支持：

| 类型 | 示例默认值 |
|---|---|
| 普通抓拍 | 30 天 |
| 普通事件视频 | 90 天 |
| 严重告警证据 | 365 天 |
| 事故/工单证据 | legal hold，禁止自动删除 |

策略优先级建议：

```text
legal hold
  > 单媒体覆盖
  > 告警严重级别策略
  > 媒体类型策略
  > tenant 默认策略
  > 平台默认策略
```

删除流程：

1. 标记 `deleted_at`，停止普通访问。
2. 创建物理删除任务。
3. 删除所有 variants。
4. 记录结果和失败重试。
5. 保留必要 audit record，不保留敏感存储路径。

不建议在业务请求中同步删除大量视频文件。

---

## 23. 完整性、幂等与修复

### 23.1 幂等键

设备补传和厂商 webhook 可能重复。建议按以下组合生成或保存 `correlation_key`：

```text
tenant + device identity + channel + vendor media id
```

没有 vendor media ID 时可使用：

```text
tenant + device + channel + captured_at + sequence + checksum
```

### 23.2 一致性检查

后台 reconciliation 应检查：

- metadata 存在但文件不存在。
- 文件存在但没有 metadata。
- checksum 不匹配。
- 长期停留在 pending/uploading/processing。
- 已过 retention 但未清理。
- variant ready 但 parent 不存在。
- link 指向已删除或跨 tenant 资源。

这些任务可以使用 PostgreSQL job table 和轻量 worker，不要求引入消息总线。

### 23.3 备份一致性

备份必须同时覆盖：

- PostgreSQL metadata 和业务关系。
- 本地媒体 volume 或对象存储 bucket。
- 存储配置和加密密钥。

只恢复数据库而不恢复媒体内容，会产生大量不可用 evidence；只恢复文件而不恢复数据库，则无法授权和检索。

---

## 24. 可观测性与运营指标

建议指标：

- 每 tenant 媒体数量与字节数。
- 按 media type、status、storage provider 的数量。
- 上传成功率、失败率和平均耗时。
- pending/processing backlog。
- preview 命中率与失败率。
- signed URL 生成次数。
- 直播 active session 数。
- 每设备/通道直播失败率。
- 存储剩余容量。
- retention 删除量和失败量。
- orphan / missing object 数。

日志不得打印 access key、signed URL 完整 query 或敏感本地路径。

---

## 25. Web 产品形态

媒体能力应逐步进入现有工作流，而不是一开始建设孤立视频中心。

### P0

- 告警详情：媒体证据。
- 设备详情：媒体通道。
- 资产详情：最近证据摘要可选。

### P1

- 资产媒体时间线。
- 事件视频详情。
- 图片与视频预览。
- 媒体筛选和下载。
- 轨迹点、告警点与媒体联动。

### P2

- 独立视频与多媒体中心。
- 多通道实时预览。
- 录像检索和回放。
- HLS/WebRTC 播放。
- 证据导出包和 legal hold 管理。

所有 UI 必须区分：

- loading。
- empty。
- pending。
- processing。
- ready。
- unavailable。
- unsupported。
- failed。
- expired。
- permission denied。

破损图片不能作为业务状态表达。

---

## 26. 部署模式

### 26.1 Core profile

- 媒体 metadata 可用。
- 告警可显示 evidence 是否存在。
- 不要求媒体存储服务。
- 不支持真实大文件上传和直播。

### 26.2 Media local profile

- backend + 本地持久化 media volume。
- 支持图片、小视频、preview 和下载。
- 适合单机或小规模部署。

### 26.3 Media object-storage profile

- backend + S3-compatible storage。
- 支持 signed URL、大文件和横向扩展。
- 对象存储由企业选择，不绑定 MinIO。

### 26.4 Media streaming profile

- 增加 media-runtime。
- 支持 JT/T 1078、转封装、HLS/WebRTC 和录像。
- 只在真实直播需求出现后启用。

部署 profile 允许能力递增，但不能让核心资产、设备、告警功能依赖 streaming profile 才能运行。

---

## 27. 版本路线

### Product Runtime v1.8

- Rich alert media evidence。
- 受控 metadata / preview API。
- 一个仓库内置 JPEG demo preview。
- 一个 unavailable evidence 降级场景。
- 设备详情 media channels。
- 保留 `media_hints` 兼容。
- 不引入正式本地存储 adapter。

### P1 / 后续版本

- `media_objects.status` 和完整时间字段。
- `media_variants`。
- 本地持久化 storage adapter。
- 图片/短视频上传。
- 资产媒体时间线。
- retention 基础策略。
- 媒体审计和 reconciliation。
- 可选 S3 adapter。

### P2

- `media_object_links` 完整业务引用。
- 录像检索。
- JT/T 1078 media-runtime。
- HLS/WebRTC。
- 转码和脱敏。
- 独立权限和媒体中心。
- legal hold 与证据导出。

### 暂不承诺

- 默认 Kubernetes。
- 默认 Kafka/NATS。
- 默认安装 MinIO。
- 为技术完整性提前建设大规模视频云。

---

## 28. 与其他蓝图的边界

| 文档 | 负责内容 |
|---|---|
| 数据模型蓝图 | 资产、设备、事件、告警和媒体实体关系 |
| 网关接入层蓝图 | 协议接入、JT/T 1078 包、通道和 session hint |
| Telemetry/Event Pipeline 蓝图 | 事件如何产生 media hint 和 pending media object |
| 视频与多媒体蓝图 | 媒体对象、存储、引用、预览、直播、保留和权限 |
| Web 平台蓝图 | 用户如何在告警、设备、资产、轨迹和视频中心使用媒体 |
| Product Runtime v1.8 | 告警证据 MVP 的具体版本实现 |

边界原则：

- Gateway 负责接入和协议，不承担完整媒体业务。
- Backend 负责业务关系、权限、命令、metadata 和审计。
- Storage 负责持久化字节，不理解告警和组织权限。
- Media runtime 未来负责重媒体处理，不成为业务数据主库。
- Web 只通过 Media API 和稳定 media ID 使用媒体。

---

## 29. 已确认决策

1. PostgreSQL 不保存大媒体二进制。
2. Web 不直接使用 `storage_uri`。
3. 默认部署不强制对象存储或媒体服务器。
4. 本地 volume 是轻量媒体部署的默认候选。
5. S3-compatible storage 是可选扩展。
6. 原始媒体不可变，派生内容单独建 variant。
7. 来源事实与业务引用长期拆分。
8. 直播 session 与媒体文件分开。
9. Redis 不传输媒体字节。
10. JT/T 1078 gateway 不承担长期转码和录像业务。
11. v1.8 只做告警证据 MVP，不建设完整视频平台。
12. 重媒体服务只在真实需求和规模出现后拆分。

---

## 30. 结论

OpenFMS 的视频与多媒体能力应围绕“稳定媒体 ID、受控存储、清晰来源、业务证据链和可替换运行时”展开。

推荐演进路径：

```text
告警媒体证据
  -> 设备媒体通道
  -> 本地媒体存储与上传
  -> 资产媒体时间线
  -> S3 与保留治理
  -> 录像检索
  -> JT/T 1078 直播与独立 media-runtime
```

这个顺序既能满足 MDVR、Dashcam、ADAS/DMS 的真实业务需求，也能保持 OpenFMS 对自托管用户足够简单。
