# Product Runtime v1.20：全局快速搜索实施计划

日期：2026-07-16

设计依据：[Product Runtime v1.20：全局快速搜索设计](../specs/2026-07-16-product-runtime-v1.20-global-search-design.md)

## 1. 分支

```text
codex/product-runtime-v1.20-global-search
```

v1.20 从 v1.19 完成点切出。由于 v1.20 依赖 v1.19 的顶部工作台和多资源页能力，若 v1.19 尚未合并 main，应先在当前 v1.19 完成分支上继续。

## 2. 主线

v1.20 聚焦“全局快速搜索基础版”：

- 新增 `/api/search` 轻量聚合搜索接口。
- 支持资产、设备、司机、告警四类资源。
- 顶部运营上下文栏新增全局搜索组件。
- 搜索结果可直接跳转到对应资源详情或上下文页面。
- 搜索结果遵守权限、租户和顶部全局组织范围。

## 3. 不做范围

- 不引入 Elasticsearch、Meilisearch、Typesense。
- 不做拼音搜索。
- 不做高级搜索页面。
- 不做搜索历史。
- 不做媒体搜索。
- 不做组织搜索。
- 不做跨租户搜索。
- 不新增 search index 表。
- 不新增后台索引任务。

## 4. Task 0：设计与计划

文件：

- `docs/superpowers/specs/2026-07-16-product-runtime-v1.20-global-search-design.md`
- `docs/superpowers/plans/2026-07-16-product-runtime-v1.20-global-search.md`

工作：

1. 明确 v1.20 主线和不做范围。
2. 明确搜索类型、字段和跳转路径。
3. 明确 API 契约、权限和 scope 规则。
4. 明确 Web 交互和验收点。

提交：

```text
docs: plan global search v1.20
```

## 5. Task 1：API 契约与类型

文件：

- `docs/api-contract-v1.md`
- `web/src/types/index.ts`
- `web/src/api/client.ts`
- `web/src/test/api/client-2.test.ts`

工作：

1. 在 API 文档中新增全局搜索章节。
2. 定义 `GlobalSearchResult`、`GlobalSearchResponse`。
3. 新增 `searchGlobal(params)` client 方法。
4. 覆盖 client 参数传递测试。

提交：

```text
docs: define global search contract
```

## 6. Task 2：Search API 后端实现

文件：

- `internal/api/handler/search.go`
- `internal/api/handler/search_test.go`
- `internal/api/router/router.go`
- `internal/service/repository/search.go`
- `internal/service/repository/search_test.go`
- 可能涉及 `internal/service/repository/repository.go`

工作：

1. 新增 `GET /api/search`。
2. 校验 `q`、`limit`、`types`。
3. 根据当前账号权限决定可搜索类型。
4. 搜索资产、设备、司机、告警。
5. 应用租户和 account scope。
6. 返回统一结果结构。

提交：

```text
feat(api): add scoped global search
```

验收：

- `q` 少于 2 个字符返回 `search.query_too_short`。
- 未知 type 返回 `search.invalid_type`。
- 无权限类型不返回结果。
- organization scope 不能看到越权资源。
- tenant scope 不跨租户。

## 7. Task 3：Web 全局搜索组件

文件：

- `web/src/components/search/GlobalSearch.tsx`
- `web/src/components/search/index.ts`
- `web/src/components/Layout.tsx`
- `web/src/App.css`
- `web/src/i18n/index.ts`
- `web/src/test/components/search/GlobalSearch.test.tsx`
- `web/src/test/components/Layout.test.tsx`

工作：

1. 顶部 context-bar 加入全局搜索。
2. 输入至少 2 个字符后 debounce 300ms 调用 API。
3. 展示 loading、empty、error、results。
4. 支持点击跳转。
5. 支持 `Enter` 打开第一个结果，`Esc` 关闭。
6. 跳转后清空搜索框和结果面板。

提交：

```text
feat(web): add global search in platform header
```

验收：

- 顶部搜索框显示稳定。
- 不逐字符即时请求，使用 debounce。
- 搜索结果面板不遮挡组织范围关键控件。
- 结果点击跳转正确。

## 8. Task 4：资源跳转闭环

文件：

- `web/src/components/search/GlobalSearch.tsx`
- `web/e2e/26-global-search.spec.ts`
- 视情况微调资源页面 deep link。

工作：

1. 资产结果跳 `/assets/{id}`。
2. 设备结果跳 `/devices/{id}`。
3. 司机结果跳 `/drivers?driver_id={id}`。
4. 告警结果跳 `/alerts?alert_id={id}`。
5. 验证目标页已有 deep link 行为可用。

提交：

```text
test(e2e): cover global search navigation
```

验收：

- 搜索资产进入资产详情。
- 搜索设备进入设备详情。
- 搜索司机打开司机上下文。
- 搜索告警打开告警详情抽屉。

## 9. Task 5：版本、Docker 和验收收口

文件：

- `VERSION`
- `docs/product-runtime-v1.20-status.md`
- `docs/testing.md`

验证命令：

```text
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 26-global-search.spec.ts
git diff --check
```

提交：

```text
chore: prepare product runtime v1.20 acceptance
```

## 10. 手动验收点

- 左上角版本号为 `v1.20`。
- 顶部出现全局搜索框。
- 搜索 `沪A1002` 能找到资产并进入资产详情。
- 搜索设备名称、序列号或设备身份能进入设备详情。
- 搜索司机姓名能进入司机上下文。
- 搜索告警标题能打开告警详情。
- 切换顶部组织范围后，搜索结果随 scope 变化。
- organization scope 用户看不到越权结果。
- 输入少于 2 个字符不发起搜索。
- 无结果、加载中、错误状态正常。

## 11. 完成定义

v1.20 完成时应满足：

- `/api/search` 可用。
- 搜索结果遵守权限和 scope。
- 顶部全局搜索组件可用。
- 资产、设备、司机、告警跳转闭环可用。
- Docker demo 可运行。
- 自动化测试和人工验收通过。
