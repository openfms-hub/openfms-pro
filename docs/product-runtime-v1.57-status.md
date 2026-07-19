# Product Runtime v1.57 状态

## 版本定位

v1.57 建立“命令中心 MVP”，把 v1.54 到 v1.56 已经打通的资产指令下发能力，从资产详情页的局部操作，补充为可查询、可筛选、可排查、可审计的统一工作台。

本版本不新增新的设备指令，重点是提升命令运行过程的可见性。

## 已完成

- Web 新增“命令中心”页面：
  - 路由：`/commands`
  - 左侧导航入口：`命令中心`
- 命令列表支持展示：
  - 命令类型
  - 状态
  - 资产
  - 执行设备
  - 协议身份
  - 协议命令
  - 参数摘要
  - 创建时间
- 命令中心遵循统一资源工作台体验：
  - 筛选表单需要点击 `Filter` 才执行查询。
  - 支持 `Reset Filters`。
  - 支持统一分页与 `Page Size`。
- Backend `GET /api/commands` 增强筛选能力：
  - `keyword`
  - `command_type`
  - `status`
  - `asset_id`
  - `device_id`
  - `from`
  - `to`
- `keyword` 支持在以下字段中检索：
  - 资产名称
  - 资产编码
  - 设备名称
  - 协议身份
  - 命令类型
  - 命令 ID
  - 资产 ID
  - 设备 ID
- 命令详情抽屉支持展示：
  - 基础信息
  - 参数 JSON
  - 结果 JSON
  - 下发尝试
  - 回执记录
  - 审计日志入口
  - 资产详情入口
- 修正命令列表 count 查询的 JOIN 逻辑，避免 keyword 过滤引用设备或 identity 字段时分页统计 SQL 出错。
- `VERSION` 更新为 `v1.57`。

## 当前状态语义

v1.57 继续沿用当前 MVP 状态语义：

```text
queued -> dispatching -> succeeded / failed
```

其中 `succeeded` 表示 Gateway 已成功写入下行协议报文。终端是否真正执行业务动作、是否产生新的 telemetry 效果，仍属于后续版本要继续增强的执行确认语义。

## 明确不做

- 不新增第三类设备指令。
- 不做命令重试。
- 不做命令取消。
- 不做命令超时治理。
- 不做批量命令。
- 不做离线可靠队列或 outbox。
- 不引入 Kafka、NATS 等额外消息基础设施。
- 不做审批流。
- 不做视频、围栏等复杂指令。

## 手工验收点

1. Docker rebuild 后 Web 左上角版本显示 `v1.57`。
2. 使用 `admin / admin123` 登录。
3. 左侧导航出现“命令中心”。
4. 进入“命令中心”后能看到历史命令列表。
5. 列表中可看到 `request_location_once` 和 `set_position_report_interval` 类型命令。
6. 使用命令类型筛选，点击 `Filter` 后列表刷新。
7. 使用状态筛选，点击 `Filter` 后列表刷新。
8. 使用关键字筛选资产、设备或协议身份，点击 `Filter` 后列表刷新。
9. 修改 `Page Size` 后分页行为正常。
10. 点击列表行的 `View`，右侧详情抽屉打开。
11. 详情抽屉能看到参数、结果、attempts、responses。
12. 从详情抽屉点击“审计日志”，能跳转到对应命令审计查询。
13. 从详情抽屉点击“查看资产”，能进入资产详情页。
14. 从资产详情页新下发一条命令后，回到命令中心刷新可看到新记录。

## 验证结果

- `web npm run build`：通过。
- Docker Go 容器内执行 `gofmt`：通过。
- Docker Go 容器内执行 `go test ./internal/... ./cmd/...`：通过。
- Docker demo `backend/frontend` rebuild：通过，容器健康。
- `GET /ready`：通过。
- `POST /api/auth/login` 使用 `admin / admin123`：通过。
- `GET /api/commands?page=1&page_size=10&keyword=沪A1002`：通过，返回命令记录与分页。
- `GET /api/commands/{id}`：通过，详情返回 attempts 和 responses。

## 后续建议

- v1.58：命令失败、超时、重试和取消治理。
- v1.59：进入 JT/T 1078 `start_live_video` 直播命令 MVP。
- v1.60：命令中心与真实业务闭环结合，进一步明确设备执行确认、终端回执和 telemetry 效果之间的状态关系。
