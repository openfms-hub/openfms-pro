# v1.91 高德适配器其他页面浏览器验收交接（2026-12-01）

范围：隔离栈 `v191-amap-verify`（127.0.0.1:28800），main HEAD b9a9c0d。只做验证，未改产品代码，未提交。
证据目录：`/tmp/openfms-v191-verify/pages/`。本文不含 Key、安全密钥或令牌。

## 使用地图运行时的页面（grep web/src）
`MapPage.tsx`、`TrackHistory.tsx`、`Geofences.tsx`（另有 `adapterFactory.ts`、`mapRuntime.ts`、`useMapRuntime.ts`）。
只有这三页调用地图运行时。告警详情、资产工作台、仪表盘没有直接引用；先前浏览器探测的逐页结果已丢失，故这些页面的页面级结论标为“未复核”。

## 结果
| 页面 | 结论 | 证据 |
|---|---|---|
| /map | 通过（有一项偶发待观察） | map-initial / map-marker-click / map-zoom-in / map-zoom-out / map-org-bj / map-org-sh / map-reload-round1-3 |
| 轨迹页 | 通过（带数据问题） | tracks-query / tracks-playback / tracks-after-reload(-query) |
| 电子围栏页 | 多边形预览通过；圆形未验证 | geofences-preview-sh / geofences-preview-bj |
| 告警详情 / 资产工作台 / 仪表盘 | 未复核（grep 未发现地图调用） | — |

### /map
- 3 个标记，点击标记弹出 Asset Info 面板（资产、设备、速度、状态、Marker State、Last Seen、链接），截图见 map-marker-click.png。
- 连续 8 次刷新（先到首页再进 /map 3 次，直接 reload 5 次）均正常：3 个标记，无控制台报错，接口 200。
- 模拟器重启后 WebSocket 收到 `location` 与 `status` 帧；之前约 40 秒无帧，是因为模拟器当时没发数据。
- 组织树过滤（BJ / SH / 根）已操作并截图，但标记数量的数值结果丢失，未复核；请以 map-org-*.png 为准。
- 聚合：未验证。
- 偶发问题：一次直接 reload `/map` 后约 35 秒内页面显示 3 个资产但无标记，切换组织树后才出现。之后 8 次刷新均未复现。记为“偶发一次，待观察”，无截图。

### 轨迹页
- 查询返回 51 个点：折线、起点（红）、当前点（蓝）正常，回放 1→4 推进，暂停后保持不变，无控制台报错。
- 容器与画布尺寸正常（1166×340），刷新后页面不自动查询（预期）。
- 问题：另一次查询返回 90 个点，其中含超出范围的坐标（例如经度 4220.98）。适配器把这些点纳入 fitBounds，视野被拉到大西洋，折线挤在右边缘（tracks-after-reload-query.png）。判断为数据脏点加缺少坐标校验，不是高德 SDK 故障。`/tmp` 里未保存坏点计数；复现需再取该资产近 1 小时轨迹。建议：轨迹/标记入口对经纬度范围校验并过滤。

### 电子围栏页
- 上海、北京两个多边形预览均在高德底图上正确显示，底部标注 `amap · native · gcj02`。
- 圆形围栏：创建表单有 circle 类型，但预览代码只解析 POLYGON WKT。圆形预览的实际表现未验证（没有圆形数据，也未创建）。

## 供应商回退
- 默认供应商切到百度后，/map、/tracks、/geofences 均回退 OSM（MapLibre），无白屏，无控制台报错，页面有“暂不支持”提示，没有发出任何高德请求。截图 fallback-baidu-*.png。
- Google 未单独测试（未验证），预期同百度路径。

## 无效 Key（仅浏览器端替换响应中的 sdk.key，库内设置未改）
- /map、/tracks：回退 OSM，并显示“The map SDK failed to load, so the OpenStreetMap basemap is shown instead.”，无控制台报错，仅请求 webapi.amap.com（200）。
- /geofences 预览：回退 OSM，显示 `amap · fallback · gcj02`，无报错。
- 结论：无效 Key 在这三页**实际会回退**，与 design 中“未实现”的标注不一致，建议总指挥核对 design 文字。注意：这里只覆盖了 SDK 加载失败的路径，运行期服务端鉴权失败（Key 加载成功但 /_AMapService 返回非 200）未覆盖。

## 设置已恢复
- 原设置备份：`/tmp/openfms-v191-verify/backup/map-settings-original.json`（权限 600，含敏感值，勿入库）。接口只返回掩码 Key，故未改动真实 Key。
- 切百度后用 finally 切回高德；无效 Key 测试后重新读取：`provider=amap`、`sdk=amap_js`，/map 有 1 个高德容器、3 个标记。
- 无效 Key 的脚本注入已移除。

## 其他观察
- 侧栏显示 `v1.90 · build b9a9c0d`，而本次验收对象为 v1.91：请核对 VERSION 与构建注入。
- 一次早期输出的脱敏漏掉了 `service_host` 里的短期令牌，未写入本文或任何文件；建议不要引用该次终端输出。
- OSM 瓦片证书错误属环境问题，未计为缺陷。

## 未验证项
聚合行为、圆形围栏预览、Google 供应商、告警/资产/仪表盘页的页面级结论、/_AMapService 状态码在每页的完整分布（只确认 /map 重载时接口均 200）、组织过滤后的具体标记数。
