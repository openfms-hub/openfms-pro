# Product Runtime v1.48 状态

日期：2026-07-18

## 1. 目标

v1.48 聚焦告警与轨迹复盘联动，让运营人员从告警详情进入告警发生前后时间窗口的轨迹查询。

本版本不做复杂事故复盘工作台，不做视频与轨迹同步播放，不做里程统计和轨迹导出。

## 2. 本次完成

- `VERSION` 更新为 `v1.48`。
- 告警详情的“查看轨迹”入口携带复盘上下文：
  - `asset_id`
  - `alert_id`
  - `alert_time`
  - `alert_type`
- Track History 支持告警复盘 URL 参数初始化。
- Track History 在告警复盘模式下：
  - 默认使用告警前 10 分钟、后 10 分钟作为查询窗口。
  - 自动查询轨迹。
  - 显示告警复盘上下文提示。
  - 提供返回告警详情入口。
  - 在轨迹地图上用告警标记突出告警附近点。
- API 契约补充 `/tracks` Web 复盘路由参数说明；后端 `GET /assets/{id}/track` 仍只接收 `from` 和 `to`。

## 3. 保持不变

- 不改变后端轨迹 API。
- 不改变轨迹点排序规则，仍按时间正序用于回放。
- 不改变地图引擎。
- 不改变资产为业务主体、设备为数据来源的原则。

## 4. 自动化验证

已执行：

```bash
cd web
npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/pages/TrackHistory.test.tsx src/test/i18n/i18n.test.ts
npm run build
```

通过结果：

```text
Targeted unit test：3 files / 26 tests passed
Web production build：passed
```

## 5. 手动验收重点

1. 登录 Web，确认版本号为 `v1.48`。
2. 打开 Alerts，进入任意告警详情。
3. 点击“查看轨迹”。
4. 确认 Track History 自动选择对应资产。
5. 确认时间窗口为告警发生前 10 分钟、后 10 分钟。
6. 确认轨迹自动查询。
7. 确认页面显示告警复盘上下文和“返回告警”入口。
8. 有轨迹点时，地图上可见轨迹和告警附近点标记。
9. 无轨迹点时，空状态明确显示当前窗口暂无可回放轨迹点。
