# Product Runtime v1.21 状态

日期：2026-07-16

## 1. 当前状态

Product Runtime v1.21 进入实现阶段，主线为设备管理闭环。

本阶段已完成：

- `VERSION` 更新为 `v1.21`。
- 设备建档 API 接受设备档案字段、主身份和可选绑定资产。
- 设备更新 API 支持名称、序列号、型号编码、协议提示、档案状态和生命周期状态。
- 新增 `/devices/{id}/identities` 设备身份列表和新增身份接口。
- 新增 `/devices/{id}/components` 设备组件列表接口。
- Web 设备列表增加“添加设备”表单。
- Web 设备详情支持编辑 Profile 和新增设备身份。
- Add Device 和设备详情 Profile 的型号改为下拉选择；设备 Type 由型号推导，不再要求用户手工判断。
- 设备表单补充 Serial No、Model、Type、Raw Value 的帮助说明，并对必填项增加显式 `*` 标识。
- 设备表单字段说明改为 label 旁 `?` 提示，减少表单正文干扰。
- 设备详情支持对已有设备绑定或更换资产；后端会先结束冲突的 active primary binding，再建立新的绑定关系。
- 设备删除仍采用退役软删除；默认设备列表隐藏 `retired` 设备，显式筛选 `Status=retired` 时可查看。
- Unknown Device Claim New Device 表单补充设备档案字段，Claim 成功后提供进入设备详情的入口。

## 2. 边界

v1.21 不做：

- 设备命令下发。
- 固件升级。
- 完整 SIM 管理。
- 设备批量导入。
- 完整视频通道配置。
- 多设备资产可信源仲裁。
- 地图资产面板实现。

## 3. 自动化验证

已完成：

| 项目 | 状态 |
|---|---|
| Go gofmt | 通过 |
| Go handler/repository tests | 通过 |
| Web API client tests | 通过 |
| Web build | 通过 |

已完成：

- Docker compose 重建并启动 backend/frontend。
- `/ready` 健康检查通过。
- `admin / admin123` 登录通过。
- API 烟测通过：创建设备、新增设备身份、读取设备组件。
- API 烟测通过：创建设备后调用 `/devices/{id}/asset-binding` 绑定到 A1002，并返回 `bound_asset`。
- API 烟测通过：创建设备后删除，默认列表不再返回该 retired 设备；显式 `status=retired` 可查到。

待完成：

- 产品负责人手动验收。

## 4. 手动验收重点

1. 左上角版本号显示 `v1.21`。
2. 设备列表点击“添加设备”，填写名称、协议、主身份后保存成功。
3. 可选绑定资产后，设备详情显示绑定资产。
4. 设备详情点击编辑，可修改名称、序列号、型号、协议、状态、生命周期。
5. 设备详情 Profile 中可为已有设备绑定或更换资产；保存后 Bound Asset 区域刷新。
6. 设备详情点击新增身份，可新增非重复身份。
7. Unknown Devices 中 Claim New Device，可填写设备档案字段并认领成功。
8. Claim 成功后页面显示进入设备详情的入口。
9. 资产、地图、轨迹、告警、Dashboard、全局搜索基础功能不回退。
