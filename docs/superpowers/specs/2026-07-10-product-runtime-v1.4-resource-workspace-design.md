# Product Runtime v1.4: Resource Workspace Design

## 1. Context

Product Runtime v1.3 made OpenFMS more useful as a daily operations demo by adding track playback, map provider management, notification records, a playable demo track for `沪A1002`, and build-time Web version injection from the root `VERSION` file.

The next product gap is not a missing single feature. It is platform consistency. Several resource pages work, but assets, devices, alert rules, geofences, unknown devices, notifications, and alerts still present different list layouts, pagination behavior, filtering affordances, empty states, and action patterns.

Product Runtime v1.4 therefore focuses on **Resource Workspace end-to-end standardization**. The goal is to make OpenFMS feel like one coherent operations platform while keeping the self-hosted, simple-by-default architecture intact.

## 2. Goals

- Establish one Resource Workspace pattern for operational resource list pages.
- Standardize Web layout primitives: page header, filters, resource table, status tags, row actions, empty/error/loading states, pagination, and optional drawer.
- Standardize first-batch list API contracts for page/page_size pagination, keyword filtering, status filtering, organization filtering, and sorting.
- Use the asset list as the first sample page, then apply the same pattern to devices, alert rules, geofences, and unknown devices.
- Preserve tenant and organization scope semantics from Product Runtime v1.1.
- Keep v1.4 focused on platform consistency, not a broad visual redesign.

## 3. Non-Goals

- Full UI design system replacement.
- Large navigation rebuild.
- Full report/query builder.
- Full bulk edit workflows such as bulk delete, bulk organization transfer, or bulk device binding.
- Full alert handling redesign.
- Full notification subscription center.
- Full map provider credential management or paid provider SDK integration.
- Gateway protocol expansion, MDVR media streaming, or simulator expansion.

## 4. Chosen Approach

v1.4 uses the **Resource Workspace Pattern**:

```text
Left navigation
  Selects product module.

Top context bar
  Holds organization scope, global asset search, notifications, user/language controls.

Resource page header
  Shows title, result count, primary action, refresh/export entry points.

Page filter bar
  Filters the current resource list within the active top-level scope.

Resource table
  Uses stable columns, status tags, row actions, detail entry points, and consistent density.

Pagination and bulk area
  Shows page controls, page size, selected count, and safe batch actions.

Optional right drawer
  Shows summary, related resources, and quick actions for selected rows.
```

This keeps the existing left-side grouped navigation. It does not move the global module navigation into the resource page. The new standard clarifies responsibilities:

- Left navigation answers: "Which module am I using?"
- Top context answers: "Which organization scope and global asset context am I working in?"
- Page filters answer: "How do I narrow this resource list?"
- Table rows answer: "Which resource should I inspect or act on?"
- Right drawer answers: "Can I inspect this resource quickly without leaving the list?"

## 5. First-Batch Pages

v1.4 standardizes five pages first:

| Page | v1.4 Role | Notes |
|---|---|---|
| Assets | Sample Resource Workspace | First page to implement the complete pattern. |
| Devices | Follower page | Standard list and API contract; drawer optional and deferred. |
| Alert Rules | Follower page | Keep Alert Policy Builder behavior; standardize list shell and pagination. |
| Geofences | Follower page | Standardize table, filters, pagination; map drawing enhancements remain separate. |
| Unknown Devices | Follower page | Tenant-level governance page; standardize list shell and pagination. |

Alerts and Notifications are not first-batch standardization targets because they behave more like event streams and workflow queues. They can adopt the same visual primitives later, but should keep their time-flow and handling semantics explicit.

## 6. Asset List Sample Page

The asset list is the v1.4 sample because it is the most important operational resource and touches organization scope, state snapshots, bound devices, alerts, maps, and tracks.

### 6.1 Page Header

The asset page header should include:

- title: Assets / 资产
- total count under current filters
- primary action: Add Asset / 新增资产
- secondary actions: refresh; export placeholder as a disabled/planned action only

### 6.2 Filters

Asset filters should include:

- organization: scoped subset selector
- keyword: asset code, asset name, plate number
- asset type: `vehicle` in P0, extensible to `ship`, `person`, `pet`, `drone`, and other asset types
- online status: `online`, `offline`, `unknown`
- motion status: `moving`, `stopped`, `idle`, `unknown`
- alert state: has open alerts / no open alerts

### 6.3 Table Columns

Recommended asset columns:

| Column | Contents |
|---|---|
| Asset | name and code |
| Type | vehicle or future asset type |
| Organization | organization/fleet display |
| Online Status | status tag |
| Motion Status | status tag |
| Latest Position / Last Seen | compact current-state summary |
| Bound Devices | count and primary positioning device if available |
| Open Alerts | count and highest severity if available |
| Actions | detail, track, locate on map |

### 6.4 Sorting

Supported sortable fields for the sample page:

- `last_seen_at`
- `created_at`
- `name`

Default sort:

```text
last_seen_at:desc
```

This favors daily operations because recently active assets appear first.

### 6.5 Right Drawer Sample

The asset page should implement the first right-drawer sample in v1.4. The drawer should show:

- asset summary: name, code, type, organization
- current status: online status, motion status, last seen time, speed
- position summary: raw/display coordinate summary and locate-on-map action
- bound device summary: device count and primary positioning device
- open alert summary: count, highest severity, link to alert list
- quick links: detail, track, map locate

The drawer should not replace the full asset detail page. It is a quick inspection surface.

## 7. API List Contract

v1.4 should standardize the first-batch resource list APIs around ordinary page pagination. Cursor pagination is intentionally deferred for telemetry streams, alert events, notification streams, and other append-heavy data.

### 7.1 Query Parameters

Baseline list parameters:

```text
page=1
page_size=20
keyword=
status=
organization_id=
sort=last_seen_at:desc
```

Resource-specific filters are allowed, but should follow predictable names. Examples:

```text
asset_type=vehicle
online_status=online
motion_status=moving
has_open_alerts=true
device_type=tracker
protocol=jt808
severity=warning
unknown_status=new
```

### 7.2 Response Shape

Standard response:

```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 128,
    "total_pages": 7
  }
}
```

`items` contains resource-specific list rows. `pagination.total` is the total count under the active scope and filters.

### 7.3 Validation

API handlers should normalize and validate:

- `page` defaults to `1` and must be positive.
- `page_size` defaults to `20`.
- `page_size` should be capped, recommended maximum `100`.
- `sort` must be allow-listed per resource.
- unknown filter values should return `400` when they are invalid enum-like inputs.
- filters that produce no matches should return `200` with empty `items`.

### 7.4 Backward Compatibility

Because OpenFMS is still an MVP/demo product, v1.4 does not need to preserve every old ad hoc list response indefinitely. However, changes should be coordinated per page:

- update API contract first
- update repository and handler
- update Web client type
- update page implementation
- update unit/E2E tests

If an existing page or test still depends on an old shape during rollout, support a short in-process adapter in the Web client rather than adding long-term duplicate endpoints.

## 8. Scope And Visibility Rules

The Product Runtime v1.1 scope model remains the boundary for v1.4.

### 8.1 Top Scope And Page Scope

The top organization scope is the maximum business boundary for the current user workflow.

The page organization filter can only narrow that boundary:

- If the top scope is Shanghai Branch, the asset page can filter Shanghai Branch and its descendants.
- If the top scope is all visible organizations, the page can filter any visible organization.
- If the top scope is Fleet A, the page cannot filter Fleet B.
- No effective scope remains a valid login state with no visible business resources.

### 8.2 Tenant Scope

Tenant-scope users can see tenant-wide resources, including unassigned or unbound resources when the resource type supports that concept.

Examples:

- unassigned assets can appear under an "Unassigned" filter
- devices not bound to assets can appear under an "Unbound" filter
- unknown devices remain tenant-governed in P0

### 8.3 Organization Scope

Organization-scope users see only resources attached to their visible organization set. They do not see unassigned tenant-level resources by default.

Examples:

- unassigned assets are hidden
- unbound devices are hidden unless later governance permissions explicitly allow them
- unknown-device governance is hidden in P0

## 9. Bulk Actions

v1.4 should reserve the component model for row selection and bulk action bars, but keep actual bulk operations conservative.

Recommended v1.4 behavior:

- Resource table component supports selection state.
- Asset list shows multi-select UI as the sample selection pattern.
- Safe lightweight actions include refresh state and an export placeholder.
- Do not implement bulk delete.
- Do not implement bulk organization transfer.
- Do not implement bulk device binding.

This creates the UI grammar without creating high-risk data operations too early.

## 10. Web Components

Recommended shared primitives:

- `ResourceWorkspace`
- `ResourcePageHeader`
- `ResourceFilterBar`
- `ResourceTable`
- `ResourceStatusTag`
- `ResourcePagination`
- `ResourceBulkBar`
- `ResourceDrawer`
- `ResourceEmptyState`
- `ResourceErrorState`

These components should be small and composable. They should not own resource-specific data fetching. Pages keep resource-specific query state and pass rows, columns, filters, loading states, and callbacks into shared primitives.

## 11. Error, Empty, And Loading States

All first-batch pages should present consistent states:

- loading: stable table skeleton or compact loading state that does not shift layout heavily
- empty after filters: explain that no resources match current filters and offer reset filters
- no scope: show no visible business resources, matching Product Runtime v1.1 semantics
- permission denied: avoid leaking whether out-of-scope resources exist
- API error: show retry action and preserve current filters

## 12. Testing Strategy

### 12.1 Backend

Focused handler/repository tests should cover:

- default pagination
- page_size cap
- keyword filtering
- organization scope filtering
- tenant visibility of unassigned/unbound resources where applicable
- organization-scope exclusion of unassigned/unbound resources
- sort allow-list validation

### 12.2 Web Unit Tests

Web unit tests should cover:

- Resource Workspace primitives
- asset list query parameter construction
- pagination state changes
- filter reset
- no-scope display
- asset drawer open/close and quick links

### 12.3 E2E

E2E should cover:

- asset list standard workspace behavior as the sample
- device list pagination/filter smoke
- alert rules list pagination/filter smoke
- geofence list pagination/filter smoke
- unknown devices list pagination/filter smoke
- organization-scope user cannot see unassigned tenant resources

## 13. Implementation Phasing

Recommended v1.4 task breakdown:

1. Contract calibration:
   - update API contract
   - update Web platform blueprint notes
   - define shared pagination/filter types
2. Shared Web primitives:
   - build Resource Workspace components with tests
3. Asset sample end-to-end:
   - backend list contract
   - Web page
   - asset drawer sample
   - E2E
4. Follower pages:
   - devices
   - alert rules
   - geofences
   - unknown devices
5. Verification and status:
   - focused unit tests
   - Web build
   - E2E smoke
   - Docker demo check
   - v1.4 status document

## 14. Open Items

The design intentionally leaves these items for later phases:

- full advanced saved views
- persistent organization tree side panel
- complete design system theming
- alert/notification queue-style workspace
- telemetry cursor pagination
- bulk data mutation workflows
- export implementation

## 15. Acceptance Criteria

Product Runtime v1.4 is complete when:

- the asset list is implemented as the sample Resource Workspace page
- devices, alert rules, geofences, and unknown devices follow the same workspace shell
- first-batch list APIs return `items + pagination`
- page/page_size, keyword, organization_id, status-like filters, and allow-listed sort are supported where applicable
- tenant and organization scope rules are preserved
- unassigned/unbound resource visibility matches the tenant/organization rules in this design
- right drawer capability exists, with the asset drawer implemented as the sample
- high-risk bulk mutation actions are not introduced
- tests cover the new list contract and Web resource workspace behavior
