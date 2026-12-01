# v1.91 高德适配器街道级坐标验证交接

**日期:** 2026-12-01　**状态:** 未提交（按总指挥要求）　**范围:** 只验证，未改产品代码
**环境:** 隔离栈 `v191-amap-verify`（Web `http://localhost:28800`），main `b9a9c0d`，系统级高德 Key 由用户经设置页填写。本文不含任何 Key、安全密钥、令牌。
**原始数据与截图:** `/tmp/openfms-v191-verify/street/`

## 结论

1. **转换精度（通过）**：`coordTransform.ts` 的 WGS84→GCJ-02 与高德 JS API 自带 `AMap.convertFrom(type=gps)` 逐点比对，5 个境内点偏差 0.03–4.48 米，均 ≤10 米。
2. **落点（5 个境内地标目视通过）**：用高德 Geocoder 查到的地标坐标（GCJ-02）反算成 WGS84 后经模拟器上报，地图页标记落在天安门广场、外滩、深圳市民中心、成都天府广场、乌鲁木齐人民广场的预期位置。
3. **境外不转换（部分验证）**：东京、纽约经 `coordTransform` 与 `convertFrom` 输出都等于输入（偏差 0）。但高德底图在这两处是空白，**无法目视确认标记落在正确街道，标为“未验证（目视）”**。
4. **百度**：切换后页面回退 OSM（maplibre），横幅提示“浏览器暂不支持，显示 OpenStreetMap 底图”，无报错。
5. **Google**：**未观察到**。设置页“设为默认”失败，提示 Failed to set default provider。

## 一、坐标转换逐点比对（独立参照：AMap.convertFrom）

| 点 | WGS84 输入 (lng, lat) | coordTransform 输出 | convertFrom 输出 | 偏差 |
|---|---|---|---|---|
| 北京 天安门广场 | 116.3849, 39.9061 | 116.391137, 39.907497 | 116.391136, 39.907496 | 0.16 m |
| 上海 外滩/南京东路 | 121.4824, 31.2361 | 121.486894, 31.234136 | 121.486894, 31.234136 | 0.03 m |
| 深圳 福田 市民中心 | 114.0529, 22.5419 | 114.058008, 22.539173 | 114.058008, 22.539174 | 0.08 m |
| 成都 天府广场 | 104.0642, 30.6569 | 104.066704, 30.654476 | 104.066709, 30.65448 | 0.64 m |
| 乌鲁木齐 人民广场 | 87.6089, 43.8251 | 87.611743, 43.826301 | 87.611783, 43.826329 | 4.48 m |
| 东京 涩谷（境外） | 139.7005, 35.6595 | 不变 | 不变 | 0 m |
| 纽约 时代广场（境外） | -73.9856, 40.758 | 不变 | 不变 | 0 m |

- 数据：`convert-compare.json`、`convert-compare-2.json`。第一次调用连续请求时成都起 4 个点返回 error，间隔 2 秒重试后成功，推测为请求过密，未深究。
- 乌鲁木齐偏差最大（4.48 m），仍在目标内；`convertFrom` 本身是服务端结果，精度以高德为准。
- 局限：这些输入坐标是**我凭记忆写的**，不是官方地标真值（见下一节）。

## 二、落点验证与一次自我更正

1. 第一轮用上面的手写 WGS84 点上报，标记落在真实道路上（西长安街、福州路、福田路、南湖东路），但**不在目标地标上**：用高德 Geocoder 查地标，与手写点相距约 335 m–3.6 km（北京 742 m、上海 1086 m、深圳 527 m、成都 335 m、乌鲁木齐 3605 m）。这是输入坐标不准，不是转换偏差，因此第一轮截图 `02-*.png` **不能作为“落在地标上”的证据**。
2. 第二轮：Geocoder 返回地标 GCJ-02 坐标 → `gcj02ToWgs84` 反算 → 以此 WGS84 上报 → 地图页聚焦标记并截图（`03-landmark-*.png`）。反算再正算的回环误差为 0。目视结果：
   - 北京：标记在天安门广场（图上标注“天安门广场”）。
   - 上海：标记在外滩，紧邻美术馆。
   - 深圳：标记在“深圳市民中心”标注处。
   - 成都：标记在天府广场，旁为成都博物馆。
   - 乌鲁木齐：标记在人民广场区域，旁为天山百货。
3. 局限：Geocoder 给的是地标中心点，不是十字路口；目视精度为截图像素级，**没有做米级的像素测距**。反算回环误差为 0 是数学上的，所以它不构成独立的精度证据，独立精度证据只有第一节的 `convertFrom` 比对。

## 三、境外点

东京、纽约（`02-tokyo.png`、`02-newyork.png`）：标记与弹窗正常显示，底图空白。原因未查明；高德 JS API 在境外是否提供底图**未验证**。因此“标记落在正确位置”**未用底图验证**，仅有数值证据（转换不变、`convertFrom` 同样返回原值）。

## 四、百度、Google 切换后的页面表现

在地图设置页逐个“设为默认”，打开 `/map` 观察，结束后已切回高德。数据：`provider-switch.json`、`04-provider-baidu.png`。

- **百度**：接口 `provider=baidu`、`display_coord_system=bd09`、`sdk.kind=bmapgl`；页面使用 maplibre（2 个 maplibre 节点、0 个 `.amap-container`），横幅为 “This map provider is not supported in the browser yet, so the OpenStreetMap basemap is shown instead.: baidu / fallback”。标记 3 个仍显示。符合“回退 OSM、有提示、无报错”。OSM 瓦片能否加载**未检查**（本机访问 OSM 被劫持，属环境问题）。
- **Google**：点击“设为默认”后设置页出现 “Failed to set default provider”，页面还含 “No credential configured”“Missing credentials: Access Token”字样，默认供应商保持高德。**这些提示属于哪张供应商卡片我没有确认**；用户称 Google Key 已填，此处是否与此矛盾**未查明**。Google 的页面表现**未验证**。
- 切换第一次的脚本把 Google 步骤的数据误记成了百度（接口仍是 baidu），`provider-switch.json` 里的 `google` 段**无效**，不要引用。
- 高德已恢复：接口 `provider=amap`、`display_coord_system=gcj02`、`sdk.kind=amap_js`，页面有 1 个 `.amap-container`、3 个标记、无横幅。

## 五、发现的问题

1. **接口字段与实际渲染不一致**：高德为默认且已用 `amap_js` 渲染时，`/map-settings` 仍返回 `adapter_kind=maplibre_raster`、`render_mode=placeholder`、`runtime_warning=map_provider.placeholder_rendering`。设置页也显示“Render Mode: Placeholder / Readiness: Placeholder”。前端实际走高德，用户在设置页看到的状态会误导。未确认这是否为预期（本任务不改代码）。
2. **Google 设为默认失败**，原因未查明（见上）。
3. 页面左上角仍显示 `v1.90`，`status.md` 也写明本版不改 `VERSION`，非缺陷，仅提示。
4. 高德瓦片：地图页在 5 个境内城市均正常出图（POI 与路网），可认为高德瓦片加载正常；境外空白见第三节。

## 六、对隔离栈做过的改动

- 常驻 simulator 容器 `v191-amap-verify-simulator-1` 曾被暂停两次，**已重新启动**。
- 用一次性容器（同一镜像、同一凭据卷）经 JT/T 808 wire protocol 以身份 `13800001002` 上报位置，设备“沪A-1002 终端”的最新位置曾被改为各验证点，随后被常驻 simulator 的上海路线覆盖。隔离栈库里因此多了这些验证点的遥测记录，未直接写库。
- 临时把默认地图供应商改为百度，Google 尝试失败，最终恢复为高德。
- 未碰 `deploy` 栈，未删库/卷，未提交、合并、推送。

## 七、未验证项

- 东京、纽约标记的目视位置（底图空白）。
- Google 的任何页面表现；Google 设为默认失败的原因。
- 百度回退时 OSM 瓦片是否加载。
- 十字路口级的米级目视精度（只有地标级）。
- Key 无效时的回退行为（本轮 Key 有效，未测）。
- 高德代理路径白名单是否覆盖所有真实 SDK 流量（本轮未抓包审计）。

## 文件清单（`/tmp/openfms-v191-verify/street/`）

- `convert-compare.json`、`convert-compare-2.json`：转换比对
- `geocoder-landmarks.json`、`landmark-inputs.json`：地标与反算输入
- `00-map-initial.png`、`01-beijing-focus.png`：初始地图与第一次聚焦
- `02-{shanghai,shenzhen,chengdu,urumqi,tokyo,newyork}.png`：第一轮（手写坐标）
- `03-landmark-{beijing,shanghai,shenzhen,chengdu,urumqi}.png`：第二轮（地标坐标反算）
- `04-provider-{baidu,google,amap-restored}.png`、`provider-switch.json`：供应商切换（`google` 段无效）
- 脚本与路线：`*.mjs`、`sim/`
