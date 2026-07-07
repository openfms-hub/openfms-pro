# OpenFMS Product Runtime v1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在目标数据模型 runtime 已跑通的基础上，补齐 OpenFMS P0 到 P1 的核心产品运行能力，让 demo 从“数据结构可用”推进到“企业用户可试用的资产管理工作台”。

**Architecture:** 本阶段继续以 `assets`、`organizations`、`devices`、`device_identities`、`device_components`、`asset_device_bindings`、`telemetry_observations`、`events`、`alerts` 为核心表。执行策略采用“契约先行 + 垂直薄闭环 + 分流并行”：先校准 API/UX/权限契约，再用资产详情与设备详情形成端到端产品闭环，最后横向扩展未知设备治理、轨迹、告警规则和坐标策略；兼容路径 `/vehicles`、`/fleets` 可以保留，但新增能力应优先沉淀为目标模型语义。

**Tech Stack:** Go 1.26, PostgreSQL 16, TimescaleDB, PostGIS, Redis, chi, React 18, Vite, Vitest, Playwright, Docker Compose.

---

## 1. Current Baseline

截至 2026-07-07，`main` 已完成目标数据模型 runtime 闭环：

- `000008` 到 `000017` 已建立目标 schema 与 demo seed v2。
- `000019_drop_legacy_mvp_tables` 已删除旧 MVP 表和 `roles.tenant_id`。
- Gateway 正式设备写入 `telemetry_observations`，未知设备写入治理表。
- 后端 repository/service/handler 已围绕目标模型运行。
- Web 主要列表页、地图、告警、围栏和账号角色页面已通过 E2E。
- 本地 tag `v0.2.0-target-model-runtime` 标记目标模型 runtime 里程碑。

本计划不重做 DDL Phase A，不保留旧 MVP 数据，不新增长期双写。

---

## 2. Delivery Strategy

Product Runtime v1 不采用“先把网关和模拟器做厚，再补 API/Web”的纯串行方式，也不采用多层完全同步自由开发。每个功能都必须能回答：设备或 seed 数据如何进入目标模型、API 如何读取、Web 如何呈现、测试如何证明闭环可用。

本阶段执行原则：

- **契约先行:** API contract、organization scope、页面信息架构和状态语义先明确，再进入页面和 handler 实现。
- **垂直薄闭环:** 优先打通“资产/设备数据 -> API -> Web 工作台”的最小真实闭环，再扩展更多协议、页面和治理动作。
- **分流并行:** 当契约和第一个闭环稳定后，gateway/模拟器、API/repository、Web 页面、E2E 可以按任务分流开发。
- **目标模型优先:** 新能力围绕 `assets`、`devices`、`telemetry_observations`、`events`、`alerts` 等目标表实现，不再围绕旧 MVP 表补长期兼容。
- **每任务本地提交:** 每个 Task 完成验证后创建一个本地 commit；push 只在用户明确要求时执行。

---

## 3. Product Scope

本阶段目标是企业用户试用 OpenFMS 时最容易感知的七类能力：

1. 组织权限范围：账号看到的数据必须来自自己的租户和组织范围。
2. 资产详情：车辆资产需要有档案、实时状态、绑定设备、告警和轨迹入口。
3. 设备详情：设备需要展示身份、模型、能力、组件、绑定资产和最近 telemetry。
4. 未知设备治理：未知上报设备需要可查看、忽略、阻断、认领为正式设备。
5. 历史轨迹：支持按资产查询时间范围内的位置轨迹。
6. 告警规则配置：支持最小可用的启停、阈值和围栏相关规则配置。
7. 地图与坐标策略：明确 WGS84 存储、display coordinate 输出和中国地图纠偏接入点。

---

## 4. File Structure

### Backend

- Modify: `internal/api/router/router.go`
  - 增加目标资产详情、资产轨迹、告警规则、地图设置 API 路由。

- Create: `internal/api/handler/asset.go`
  - 目标资产 API，不再只通过 `/vehicles` 暴露车辆资产。

- Create: `internal/api/handler/asset_test.go`
  - 覆盖资产详情、资产状态、资产绑定设备、资产轨迹入口。

- Modify: `internal/api/handler/device.go`
  - 扩展设备详情响应，加入 identity/component/capability/bound asset/current telemetry 摘要。

- Create: `internal/api/handler/alert_rule.go`
  - 告警规则列表、创建、更新启停状态。

- Create: `internal/api/handler/alert_rule_test.go`
  - 覆盖规则 CRUD 和 tenant 过滤。

- Create: `internal/api/handler/organization_scope.go`
  - 输出当前账号可见组织范围和组织树。

- Create: `internal/api/handler/organization_scope_test.go`
  - 覆盖 materialized path 权限范围查询。

- Modify: `internal/service/repository/asset.go`
  - 增加资产详情、资产实时状态、资产轨迹查询。

- Modify: `internal/service/repository/organization.go`
  - 增加组织树、path 前缀范围查询、账号组织范围查询。

- Modify: `internal/service/repository/alert.go`
  - 增加告警规则 CRUD repository 方法。

- Modify: `internal/service/repository/telemetry.go`
  - 增加按 `asset_id` 查询历史轨迹，并返回 `position/display_position`。

- Create: `internal/service/geospatial/coordinate.go`
  - 坐标输出策略：P0 默认 WGS84 passthrough，预留 GCJ-02/BD-09 provider 接口。

- Create: `internal/service/geospatial/coordinate_test.go`
  - 覆盖 WGS84 passthrough 和 provider 选择。

### Web

- Create: `docs/product-workspace-ux-baseline-v1.md`
  - 定义 Product Runtime v1 工作台信息架构、页面结构、基础 UI 状态和 API 字段需求。

- Modify: `web/src/api/client.ts`
  - 增加 assets、asset track、alert rules、unknown device claim、organization scope API helper。

- Modify: `web/src/types/index.ts`
  - 增加 `AssetDetail`、`AssetState`、`AssetTrackPoint`、`AlertRule`、`UnknownDevice`、`OrganizationNode`。

- Create: `web/src/pages/AssetDetail.tsx`
  - 车辆资产详情页：档案、状态、设备绑定、组件、告警、轨迹入口。

- Create: `web/src/pages/DeviceDetail.tsx`
  - 设备详情页：身份、模型、能力、组件、绑定资产、最新状态。

- Create: `web/src/pages/UnknownDevices.tsx`
  - 未知设备治理页：列表、状态动作、认领入口。

- Create: `web/src/pages/AlertRules.tsx`
  - 告警规则配置页：列表、启停、基础阈值编辑。

- Create: `web/src/pages/TrackHistory.tsx`
  - 历史轨迹页：资产选择、时间范围、轨迹点列表和地图入口。

- Modify: `web/src/App.tsx`
  - 增加新页面路由。

- Modify: `web/src/components/Layout.tsx`
  - 增加导航项，保持现有工作台风格。

- Create: `web/src/test/pages/AssetDetail.test.tsx`
- Create: `web/src/test/pages/DeviceDetail.test.tsx`
- Create: `web/src/test/pages/UnknownDevices.test.tsx`
- Create: `web/src/test/pages/AlertRules.test.tsx`
- Create: `web/src/test/pages/TrackHistory.test.tsx`

### E2E

- Create: `web/e2e/06-asset-device-detail.spec.ts`
- Create: `web/e2e/07-unknown-device-governance.spec.ts`
- Create: `web/e2e/08-track-and-alert-rules.spec.ts`

### Docs

- Created: `docs/superpowers/specs/2026-07-07-organization-scope-design.md`
  - 已确认的组织 scope 设计共识，是 Task 1 的输入规格。

- Modify: `docs/api-contract-v1.md`
  - 补目标资源 API：`/assets`、`/assets/{id}/track`、`/alert-rules`、`/organization-scope`。

- Create: `docs/product-runtime-v1-status.md`
  - 记录每个 task 的提交、验证命令和剩余风险。

---

## 5. Implementation Tasks

### Task 0.5: Product Workspace UX Baseline

**Files:**

- Create: `docs/product-workspace-ux-baseline-v1.md`
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Write the workspace information architecture**

Create `docs/product-workspace-ux-baseline-v1.md` with this structure:

```markdown
# OpenFMS Product Workspace UX Baseline v1

## 1. Purpose

Product Runtime v1 uses a workbench-style UI for fleet and IoT asset operations. This document defines the P0 page map, workflows, state handling, and API field needs before implementation of new pages.

## 2. Primary Users

- Fleet operations user: monitors assets, tracks, alerts, and current status.
- Device operations user: checks devices, identities, components, and unknown-device governance.
- Tenant administrator: manages organization scope, rules, and operational configuration.

## 3. Page Map

- Dashboard: operational summary and shortcuts.
- Map: live asset position and alert context.
- Assets: asset list and filters.
- Asset Detail: profile, current state, bound devices, open alerts, track entry.
- Devices: device list and filters.
- Device Detail: model, identities, components, bound asset, latest telemetry.
- Unknown Devices: observe, ignore, block, and claim unknown reporting identities.
- Track History: asset selector, time range, track point table, map entry.
- Alert Rules: rule list, enabled state, severity, condition JSON editor for P0.
- Accounts And Roles: existing account and role management.

## 4. Common UI States

- loading: show a compact skeleton or spinner inside the active content region.
- empty: explain that no records match the current filter.
- error: show request failure and retry affordance.
- no_scope: show that the account has no visible business scope.
- unauthorized: show permission denial without exposing hidden resource details.

## 5. Layout Rules

- Keep the application as an operational workbench, not a landing page.
- Use dense but readable tables for lists.
- Use detail pages with clear sections or tabs instead of oversized cards.
- Keep map/list and asset/alert context close together.
- Prefer target model names: asset, device, organization, telemetry, event, alert.

## 6. API Field Needs

- Organization scope: `tenant_id`, `has_tenant_scope`, `direct_scopes`, `root_organization_ids`, `organization_ids`, `organizations`.
- Asset detail: asset profile, current state, bound devices, open alerts, track link context.
- Device detail: model, identities, components, bound asset, latest telemetry summary.
- Unknown devices: protocol, identity type, raw value, normalized value, status, first seen, last seen, observation count.
- Track history: observed time, position, display position, speed, heading, ignition, quality.
- Alert rules: name, type, severity, enabled, condition JSON, scope summary.
```

- [ ] **Step 2: Add API contract note**

In `docs/api-contract-v1.md`, add a short note near the target resource contract introduction:

```markdown
Product Runtime v1 Web pages follow `docs/product-workspace-ux-baseline-v1.md`. When API response shapes change, update both the API contract and the UX baseline field needs so backend and Web stay aligned.
```

- [ ] **Step 3: Review for UI/API consistency**

Run:

```bash
rg -n "organization-scope|Asset Detail|Device Detail|Unknown Devices|Track History|Alert Rules" docs/product-workspace-ux-baseline-v1.md docs/api-contract-v1.md
git diff --check
```

Expected:

- The UX baseline mentions all Product Runtime v1 pages.
- `docs/api-contract-v1.md` points readers to the UX baseline.
- `git diff --check` exits successfully.

- [ ] **Step 4: Commit**

Run:

```bash
git add docs/product-workspace-ux-baseline-v1.md docs/api-contract-v1.md
git commit -m "docs: add product workspace ux baseline"
```

### Task 1: Organization Scope And Permission Boundary

**Files:**

- Read: `docs/superpowers/specs/2026-07-07-organization-scope-design.md`
- Modify: `internal/service/repository/organization.go`
- Modify: `internal/service/repository/organization_test.go`
- Create: `internal/api/handler/organization_scope.go`
- Create: `internal/api/handler/organization_scope_test.go`
- Modify: `internal/api/router/router.go`
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Re-read the accepted scope design**

Before editing code, read:

```bash
sed -n '1,260p' docs/superpowers/specs/2026-07-07-organization-scope-design.md
```

Implementation must preserve these semantics:

- Every scope is bounded by authenticated `tenant_id`.
- `tenant` scope means full visibility inside the current tenant, including unassigned resources.
- `organization` scope includes itself and all descendants.
- Multiple scopes are unioned.
- No valid scope returns an empty business range, not default access.
- `/api/organization-scope` returns organization scope plus summary fields; it does not return asset, device, alert, or telemetry lists.

- [ ] **Step 2: Add repository tests for materialized path expansion**

Add tests to `internal/service/repository/organization_test.go`:

```go
func TestOrganizationRepositoryListByPathPrefix(t *testing.T) {
	db := newTestDB(t)
	repo := NewOrganizationRepository(db)
	ctx := context.Background()

	got, err := repo.ListByPathPrefix(ctx, "11111111-1111-1111-1111-111111111111", "/root/fleet-east/")
	if err != nil {
		t.Fatalf("ListByPathPrefix returned error: %v", err)
	}
	if len(got) == 0 {
		t.Fatalf("expected scoped organizations, got none")
	}
	for _, org := range got {
		if !strings.HasPrefix(org.Path, "/root/fleet-east/") {
			t.Fatalf("organization %s escaped scope path: %s", org.ID, org.Path)
		}
	}
}
```

Also add a cross-tenant assertion:

```go
func TestOrganizationRepositoryListByPathPrefixFiltersTenant(t *testing.T) {
	db := newTestDB(t)
	repo := NewOrganizationRepository(db)
	ctx := context.Background()

	got, err := repo.ListByPathPrefix(ctx, "22222222-2222-2222-2222-222222222222", "/root/fleet-east/")
	if err != nil {
		t.Fatalf("ListByPathPrefix returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no cross-tenant organizations, got %d", len(got))
	}
}
```

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestOrganizationRepositoryListByPathPrefix -count=1
```

Expected before implementation: FAIL with missing method.

- [ ] **Step 3: Implement organization query helpers**

Add these methods to `internal/service/repository/organization.go`:

```go
func (r OrganizationRepository) ListAll(ctx context.Context, tenantID string) ([]Organization, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, parent_id, code, name, type, path, status, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1::uuid
		  AND deleted_at IS NULL
		ORDER BY path, name
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanOrganizations(rows)
}

func (r OrganizationRepository) ListByPathPrefix(ctx context.Context, tenantID string, pathPrefix string) ([]Organization, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, parent_id, code, name, type, path, status, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1::uuid
		  AND path LIKE $2
		  AND deleted_at IS NULL
		ORDER BY path, name
	`, tenantID, pathPrefix+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanOrganizations(rows)
}
```

If the existing file uses a different scan helper name, reuse the local helper instead of adding a second scanner.

- [ ] **Step 4: Add scope resolver types and tests**

Create or extend a focused repository/service file following the existing package structure. The resolver must expose this shape:

```go
type DirectScope struct {
	ScopeType string `json:"scope_type"`
	ScopeID   string `json:"scope_id"`
}

type AccountScope struct {
	TenantID            string         `json:"tenant_id"`
	HasTenantScope      bool           `json:"has_tenant_scope"`
	DirectScopes        []DirectScope  `json:"direct_scopes"`
	RootOrganizationIDs []string       `json:"root_organization_ids"`
	OrganizationIDs     []string       `json:"organization_ids"`
	Organizations       []Organization `json:"organizations"`
	AssetGroupIDs       []string       `json:"asset_group_ids,omitempty"`
	AssetIDs            []string       `json:"asset_ids,omitempty"`
	DeviceIDs           []string       `json:"device_ids,omitempty"`
}

func (r OrganizationRepository) ResolveAccountScope(ctx context.Context, tenantID string, accountID string) (*AccountScope, error)
```

Add tests that cover:

```go
func TestOrganizationRepositoryResolveAccountScopeTenantScope(t *testing.T) {}
func TestOrganizationRepositoryResolveAccountScopeOrganizationDescendants(t *testing.T) {}
func TestOrganizationRepositoryResolveAccountScopeUnionsOrganizations(t *testing.T) {}
func TestOrganizationRepositoryResolveAccountScopeEmptyWithoutValidScope(t *testing.T) {}
func TestOrganizationRepositoryResolveAccountScopeIgnoresCrossTenantScope(t *testing.T) {}
```

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestOrganizationRepositoryResolveAccountScope -count=1
```

Expected before implementation: FAIL with missing method or failing assertions.

- [ ] **Step 5: Implement `ResolveAccountScope`**

Implement the resolver so it:

- Reads active account role assignments for `accountID`.
- Filters every role, account-role, and scope lookup by `tenantID`.
- Marks `HasTenantScope=true` if a valid `tenant` scope points to the authenticated tenant.
- Loads all tenant organizations when tenant scope exists.
- Expands valid organization scopes by `path` prefix.
- Merges and de-duplicates organizations and direct resource IDs.
- Ignores invalid, inactive, missing, or cross-tenant scopes without granting fallback access.
- Orders organizations by `path` then `name`.

The SQL must never rely on client-supplied tenant values other than the authenticated `tenantID` argument.

- [ ] **Step 6: Add `/organization-scope` handler**

Create `internal/api/handler/organization_scope.go` with a handler that:

- Reads tenant id and account id from auth claims.
- Calls `ResolveAccountScope`.
- Returns current visible organization nodes and scope summary fields.
- Uses explicit tenant filtering through the resolver.
- Uses the existing response envelope.

Response payload:

```json
{
  "tenant_id": "11111111-1111-1111-1111-111111111111",
  "has_tenant_scope": true,
  "direct_scopes": [
    {
      "scope_type": "tenant",
      "scope_id": "11111111-1111-1111-1111-111111111111"
    }
  ],
  "root_organization_ids": ["22222222-2222-2222-2222-222222222222"],
  "organization_ids": ["22222222-2222-2222-2222-222222222222"],
  "organizations": [
    {
      "id": "22222222-2222-2222-2222-222222222222",
      "parent_id": null,
      "code": "root",
      "name": "Default Tenant",
      "type": "company",
      "path": "/root/",
      "status": "active"
    }
  ]
}
```

Empty scope returns `200` with empty arrays:

```json
{
  "tenant_id": "11111111-1111-1111-1111-111111111111",
  "has_tenant_scope": false,
  "direct_scopes": [],
  "root_organization_ids": [],
  "organization_ids": [],
  "organizations": []
}
```

- [ ] **Step 7: Add handler tests**

Create `internal/api/handler/organization_scope_test.go` covering:

```go
func TestOrganizationScopeHandlerReturnsScopeSummary(t *testing.T) {}
func TestOrganizationScopeHandlerReturnsEmptyScope(t *testing.T) {}
func TestOrganizationScopeHandlerUsesEnvelope(t *testing.T) {}
```

Assertions must check JSON paths:

```text
data.tenant_id
data.has_tenant_scope
data.direct_scopes
data.root_organization_ids
data.organization_ids
data.organizations
request_id
```

- [ ] **Step 8: Register route**

Modify `internal/api/router/router.go`:

```go
scopeH := handler.NewOrganizationScopeHandler(deps.Repos, deps.Msgs)
r.With(auth.RequirePermission("organization:read")).
	Get("/organization-scope", scopeH.Get)
```

- [ ] **Step 9: Update API contract**

Modify `docs/api-contract-v1.md` so `/organization-scope` documents:

- Tenant-bound scope calculation.
- Tenant scope full visibility inside the current tenant.
- Organization scope descendant inheritance.
- Union semantics.
- Empty scope response.
- The response payload fields shown in this task.

- [ ] **Step 10: Verify and commit**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler ./internal/api/router
git diff --check
git add internal/service/repository/organization.go internal/service/repository/organization_test.go internal/api/handler/organization_scope.go internal/api/handler/organization_scope_test.go internal/api/router/router.go docs/api-contract-v1.md
git commit -m "feat: add organization scope API"
```

### Task 2: Target Asset Detail API

**Files:**

- Create: `internal/api/handler/asset.go`
- Create: `internal/api/handler/asset_test.go`
- Modify: `internal/service/repository/asset.go`
- Modify: `internal/service/repository/telemetry.go`
- Modify: `internal/api/router/router.go`
- Modify: `docs/api-contract-v1.md`

- [ ] **Step 1: Add asset detail tests**

Create tests in `internal/api/handler/asset_test.go` for:

- `GET /api/assets` returns vehicle assets from `assets`.
- `GET /api/assets/{id}` returns profile, current state, bound devices.
- `GET /api/assets/{id}/track` returns ordered telemetry points.

Minimal test assertion:

```go
func TestAssetHandlerGetDetail(t *testing.T) {
	router := newAuthenticatedTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/assets/demo-asset-id", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	assertJSONPath(t, rec.Body.Bytes(), "data.asset.id", "demo-asset-id")
	assertJSONPathExists(t, rec.Body.Bytes(), "data.current_state")
	assertJSONPathExists(t, rec.Body.Bytes(), "data.bound_devices")
}
```

- [ ] **Step 2: Add repository detail method**

Add an `AssetDetail` DTO in `internal/service/repository/asset.go`:

```go
type AssetDetail struct {
	Asset        Asset
	Vehicle      *VehicleProfile
	CurrentState *AssetStateSnapshot
	BoundDevices []BoundDeviceSummary
}
```

Implement:

```go
func (r AssetRepository) GetDetail(ctx context.Context, tenantID string, assetID string) (*AssetDetail, error)
```

The SQL must filter by `assets.tenant_id = $1::uuid` and `assets.id = $2::uuid`.

- [ ] **Step 3: Add target asset routes**

Modify `internal/api/router/router.go`:

```go
assetH := handler.NewAssetHandler(deps.Repos, deps.Msgs)
r.Route("/assets", func(r chi.Router) {
	r.With(auth.RequirePermission("vehicle:read")).Get("/", assetH.List)
	r.With(auth.RequirePermission("vehicle:read")).Get("/{id}", assetH.Get)
	r.With(auth.RequirePermission("telemetry:read")).Get("/{id}/track", assetH.GetTrack)
})
```

- [ ] **Step 4: Verify and commit**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler ./internal/api/router
git diff --check
git add internal/api/handler/asset.go internal/api/handler/asset_test.go internal/service/repository/asset.go internal/service/repository/telemetry.go internal/api/router/router.go docs/api-contract-v1.md
git commit -m "feat: add target asset detail API"
```

### Task 3: Asset And Device Detail Pages

**Files:**

- Modify: `web/src/api/client.ts`
- Modify: `web/src/types/index.ts`
- Create: `web/src/pages/AssetDetail.tsx`
- Create: `web/src/pages/DeviceDetail.tsx`
- Modify: `web/src/pages/Vehicles.tsx`
- Modify: `web/src/pages/Devices.tsx`
- Modify: `web/src/App.tsx`
- Create: `web/src/test/pages/AssetDetail.test.tsx`
- Create: `web/src/test/pages/DeviceDetail.test.tsx`
- Create: `web/e2e/06-asset-device-detail.spec.ts`

- [ ] **Step 1: Add Web API types**

Add these interfaces to `web/src/types/index.ts`:

```ts
export interface AssetDetail {
  asset: VehicleAsset
  current_state?: AssetState | null
  bound_devices: Device[]
  open_alerts: Alert[]
}

export interface AssetState {
  asset_id: string
  status: string
  last_seen_at?: string
  latitude?: number
  longitude?: number
  speed?: number
  heading?: number
  display_position?: GeoPosition | null
}
```

- [ ] **Step 2: Add Web API helpers**

Add to `web/src/api/client.ts`:

```ts
export function getAssetDetail(id: string) {
  return api.get<any, { data: { data: AssetDetail } }>(`/assets/${id}`).then(r => r.data.data)
}

export function getAssetTrack(id: string, params?: { from?: string; to?: string }) {
  return api.get<any, { data: { data: TelemetryObservation[] } }>(`/assets/${id}/track`, { params }).then(r => r.data.data)
}
```

- [ ] **Step 3: Create detail pages**

`AssetDetail.tsx` must show:

- Asset name/code/plate.
- Current status and last seen.
- Bound devices table.
- Recent/open alerts.
- Link to track history with selected asset id.

`DeviceDetail.tsx` must show:

- Device name, model, protocol hint, status.
- Identities table.
- Components table.
- Bound asset summary.
- Latest telemetry summary.

- [ ] **Step 4: Add navigation from list pages**

Modify `web/src/pages/Vehicles.tsx` and `web/src/pages/Devices.tsx` so clicking an id/name opens the corresponding detail route.

- [ ] **Step 5: Verify and commit**

Run:

```bash
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git diff --check
git add web/src/api/client.ts web/src/types/index.ts web/src/pages/AssetDetail.tsx web/src/pages/DeviceDetail.tsx web/src/pages/Vehicles.tsx web/src/pages/Devices.tsx web/src/App.tsx web/src/test/pages/AssetDetail.test.tsx web/src/test/pages/DeviceDetail.test.tsx web/e2e/06-asset-device-detail.spec.ts
git commit -m "feat: add asset and device detail pages"
```

### Task 4: Unknown Device Governance UI

**Files:**

- Modify: `web/src/api/client.ts`
- Modify: `web/src/types/index.ts`
- Create: `web/src/pages/UnknownDevices.tsx`
- Modify: `web/src/App.tsx`
- Modify: `web/src/components/Layout.tsx`
- Create: `web/src/test/pages/UnknownDevices.test.tsx`
- Create: `web/e2e/07-unknown-device-governance.spec.ts`

- [ ] **Step 1: Add types and API helpers**

Add:

```ts
export interface UnknownDevice {
  id: string
  protocol: string
  identity_type: string
  raw_value: string
  normalized_value?: string
  status: string
  first_seen_at: string
  last_seen_at: string
  observation_count: number
}
```

Add helpers:

```ts
export function getUnknownDevices() {
  return api.get<any, { data: { data: UnknownDevice[] } }>('/unknown-devices').then(r => r.data.data)
}
export function ignoreUnknownDevice(id: string) {
  return api.post(`/unknown-devices/${id}/ignore`).then(extractData)
}
export function blockUnknownDevice(id: string) {
  return api.post(`/unknown-devices/${id}/block`).then(extractData)
}
export function claimUnknownDevice(id: string, data: { device_id: string; model_code?: string; name?: string }) {
  return api.post(`/unknown-devices/${id}/claim`, data).then(extractData)
}
```

- [ ] **Step 2: Build governance page**

`UnknownDevices.tsx` must provide:

- Status filter.
- Table with protocol, raw value, normalized value, first/last seen, count.
- Ignore and block actions.
- Claim modal with device id, model code, name.

- [ ] **Step 3: Verify and commit**

Run:

```bash
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git diff --check
git add web/src/api/client.ts web/src/types/index.ts web/src/pages/UnknownDevices.tsx web/src/App.tsx web/src/components/Layout.tsx web/src/test/pages/UnknownDevices.test.tsx web/e2e/07-unknown-device-governance.spec.ts
git commit -m "feat: add unknown device governance page"
```

### Task 5: Track History By Asset

**Files:**

- Modify: `internal/service/repository/telemetry.go`
- Modify: `internal/api/handler/asset.go`
- Modify: `web/src/api/client.ts`
- Create: `web/src/pages/TrackHistory.tsx`
- Create: `web/src/test/pages/TrackHistory.test.tsx`
- Create: `web/e2e/08-track-and-alert-rules.spec.ts`

- [ ] **Step 1: Add repository tests for asset track**

Add a test that asserts:

- Track query filters by tenant id and asset id.
- Track points are ordered by timestamp ascending.
- Response contains `position` and `display_position` when present.

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run TestTelemetryRepositoryListAssetTrack -count=1
```

- [ ] **Step 2: Implement `ListAssetTrack`**

Add to `TelemetryRepository`:

```go
func (r TelemetryRepository) ListAssetTrack(ctx context.Context, tenantID string, assetID string, from time.Time, to time.Time) ([]TelemetryObservation, error)
```

SQL constraints:

```sql
WHERE tenant_id = $1::uuid
  AND asset_id = $2::uuid
  AND observed_at >= $3
  AND observed_at <= $4
ORDER BY observed_at ASC
LIMIT 5000
```

- [ ] **Step 3: Build track page**

`TrackHistory.tsx` must include:

- Asset selector.
- From/to datetime inputs.
- Query button.
- Track point count.
- Table of timestamp, speed, heading, latitude, longitude, coord system.
- Link back to asset detail.

- [ ] **Step 4: Verify and commit**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git diff --check
git add internal/service/repository/telemetry.go internal/api/handler/asset.go web/src/api/client.ts web/src/pages/TrackHistory.tsx web/src/test/pages/TrackHistory.test.tsx web/e2e/08-track-and-alert-rules.spec.ts
git commit -m "feat: add asset track history"
```

### Task 6: Alert Rule Configuration

**Files:**

- Create: `internal/api/handler/alert_rule.go`
- Create: `internal/api/handler/alert_rule_test.go`
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/api/router/router.go`
- Modify: `web/src/api/client.ts`
- Modify: `web/src/types/index.ts`
- Create: `web/src/pages/AlertRules.tsx`
- Create: `web/src/test/pages/AlertRules.test.tsx`

- [ ] **Step 1: Add backend rule tests**

Tests must cover:

- `GET /api/alert-rules` returns tenant scoped rules.
- `POST /api/alert-rules` creates a disabled rule by default unless `enabled=true`.
- `PUT /api/alert-rules/{id}` updates name, severity, condition JSON and enabled state.

- [ ] **Step 2: Implement repository methods**

Add methods:

```go
func (r AlertRepository) ListRules(ctx context.Context, tenantID string) ([]AlertRule, error)
func (r AlertRepository) CreateRule(ctx context.Context, tenantID string, input AlertRuleInput) (*AlertRule, error)
func (r AlertRepository) UpdateRule(ctx context.Context, tenantID string, id string, input AlertRuleInput) (*AlertRule, error)
```

Use `alert_rules.tenant_id = $1::uuid` in every query.

- [ ] **Step 3: Add Web page**

`AlertRules.tsx` must support:

- Rule table.
- Enabled toggle.
- Name, type, severity.
- JSON condition editor as textarea for P1.
- Save action.

- [ ] **Step 4: Verify and commit**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler ./internal/api/router
cd web && npm run test:unit
cd web && npm run build
git diff --check
git add internal/api/handler/alert_rule.go internal/api/handler/alert_rule_test.go internal/service/repository/alert.go internal/api/router/router.go web/src/api/client.ts web/src/types/index.ts web/src/pages/AlertRules.tsx web/src/test/pages/AlertRules.test.tsx
git commit -m "feat: add alert rule configuration"
```

### Task 7: Coordinate Display Strategy

**Files:**

- Create: `internal/service/geospatial/coordinate.go`
- Create: `internal/service/geospatial/coordinate_test.go`
- Modify: `internal/service/repository/telemetry.go`
- Modify: `docs/api-contract-v1.md`
- Modify: `docs/data-model-schema-v1.md`

- [ ] **Step 1: Add coordinate service tests**

Create tests:

```go
func TestCoordinateServiceWGS84Passthrough(t *testing.T) {
	svc := NewCoordinateService(CoordinateConfig{Provider: "wgs84"})
	got, err := svc.ToDisplay(context.Background(), GeoPoint{Latitude: 31.2304, Longitude: 121.4737})
	if err != nil {
		t.Fatalf("ToDisplay returned error: %v", err)
	}
	if got.CoordSystem != "WGS84" {
		t.Fatalf("expected WGS84, got %s", got.CoordSystem)
	}
}
```

- [ ] **Step 2: Implement service**

Create:

```go
type GeoPoint struct {
	Latitude    float64
	Longitude   float64
	CoordSystem string
}

type CoordinateService struct {
	provider string
}

func (s CoordinateService) ToDisplay(ctx context.Context, p GeoPoint) (GeoPoint, error)
```

P0 behavior:

- `wgs84`: passthrough.
- `gcj02` and `bd09`: return a clear `ErrCoordinateProviderNotConfigured`.

- [ ] **Step 3: Document API behavior**

Document that storage remains `geometry(Point,4326)` and API returns:

```json
{
  "position": { "latitude": 31.2304, "longitude": 121.4737, "coord_system": "WGS84" },
  "display_position": { "latitude": 31.2304, "longitude": 121.4737, "coord_system": "WGS84" }
}
```

- [ ] **Step 4: Verify and commit**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/geospatial ./internal/service/repository
git diff --check
git add internal/service/geospatial/coordinate.go internal/service/geospatial/coordinate_test.go internal/service/repository/telemetry.go docs/api-contract-v1.md docs/data-model-schema-v1.md
git commit -m "feat: add coordinate display strategy"
```

### Task 8: Product Runtime Verification And Status

**Files:**

- Create: `docs/product-runtime-v1-status.md`
- Modify: `docs/testing.md`
- Modify: `docs/dev-environment.md`

- [ ] **Step 1: Run full verification matrix**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
docker exec deploy-timescale-1 psql -U openfms -d openfms -c "SELECT COUNT(*) FROM assets; SELECT COUNT(*) FROM devices; SELECT COUNT(*) FROM telemetry_observations;"
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...
cd web && npm run test:unit
cd web && npm run build
cd web && npm run test:e2e
git status --short --branch
```

Expected:

- Go tests pass.
- Web unit tests pass.
- Web build pass.
- Playwright E2E pass.
- Worktree clean.

- [ ] **Step 2: Write status document**

Create `docs/product-runtime-v1-status.md` with:

- Completed task list and commit ids.
- Verification command results.
- Remaining risks.
- Recommended next phase.

- [ ] **Step 3: Commit**

Run:

```bash
git diff --check
git add docs/product-runtime-v1-status.md docs/testing.md docs/dev-environment.md
git commit -m "docs: record product runtime status"
```

---

## 6. Acceptance Criteria

This stage is complete when:

- `docs/product-workspace-ux-baseline-v1.md` defines the Product Runtime v1 workbench page map, UI states, and API field needs.
- `/api/organization-scope` returns tenant-scoped organization visibility plus scope summary fields: `tenant_id`, `has_tenant_scope`, `direct_scopes`, `root_organization_ids`, `organization_ids`, and `organizations`.
- Organization scope supports tenant boundary, organization descendant inheritance, union semantics, and empty-scope behavior.
- `/api/assets` and `/api/assets/{id}` expose target asset detail without relying on old MVP tables.
- Web has usable asset detail and device detail pages.
- Web has usable unknown device governance page.
- Asset track history can be queried by time range.
- Alert rules can be listed and edited from API and Web.
- Coordinate display behavior is documented and covered by tests.
- Full verification matrix passes on Docker demo stack.

---

## 7. Execution Recommendation

Recommended execution order:

1. Task 0.5: Product Workspace UX Baseline
2. Task 1: Organization Scope And Permission Boundary
3. Task 2: Target Asset Detail API
4. Task 3: Asset And Device Detail Pages
5. Task 4: Unknown Device Governance UI
6. Task 5: Track History By Asset
7. Task 6: Alert Rule Configuration
8. Task 7: Coordinate Display Strategy
9. Task 8: Product Runtime Verification And Status

Each task should end with one local commit. Push only after the user confirms.
