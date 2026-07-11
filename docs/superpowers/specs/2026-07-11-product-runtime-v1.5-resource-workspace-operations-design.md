# Product Runtime v1.5: Resource Workspace Contract And Operations Baseline Design

## 1. Context

Product Runtime v1.4 introduced the first end-to-end Resource Workspace standardization for assets, devices, alert rules, geofences, and unknown devices. It added the shared `items + pagination` API response shape, reusable Web workspace primitives, and first-batch page migrations.

The remaining gap is operational depth. The pages now look more consistent, but the platform still needs stronger shared behavior for query contracts, filter semantics, sorting, organization-scope narrowing, state handling, and reusable page operations. Without that baseline, later work on maps, alerts, videos, reports, and administration will keep rebuilding similar list and filter behavior page by page.

Product Runtime v1.5 therefore focuses on making Resource Workspace a stable platform capability rather than a one-off UI shell.

## 2. Goal

Build a resource-management baseline that OpenFMS can reuse across current and future operational resources.

The main outcome should be:

- Backend list APIs share predictable query parsing, validation, sorting, pagination, and organization-scope narrowing semantics.
- Web resource pages share a typed filter model, table state model, selection model, drawer shell, and standard loading/empty/error/no-scope states.
- The asset page remains the complete sample implementation.
- Devices, alert rules, geofences, and unknown devices follow the same contract with only resource-specific filters and columns.
- Future capabilities such as saved views, column configuration, export, and bulk operations have clear extension points, but are not fully implemented in v1.5.

## 3. Non-Goals

v1.5 should not become a broad product expansion. It explicitly does not include:

- Full visual redesign of the Web shell.
- Saved views persisted to the database.
- User-customizable columns.
- Complex bulk edit workflows.
- Real export jobs or downloadable files.
- Map provider production enablement.
- Geofence drawing or map editing.
- Full alert detail and alert handling workflow.
- Notification delivery provider integration.
- Gateway protocol expansion or simulator expansion.
- Kafka, NATS, external workflow engines, or other heavy infrastructure.

OpenFMS remains self-hosted and simple by default.

## 4. Chosen Approach

v1.5 uses **Resource Workspace Contract And Operations Baseline** as the product and engineering pattern.

```text
API list contract
  -> parses common query parameters
  -> validates page, page_size, sort, and enum-like filters
  -> applies tenant scope and organization scope
  -> returns items + pagination

Web resource query model
  -> owns keyword, status, organization_id, sort, page, and page_size
  -> keeps URL/search state and request state predictable
  -> sends only allowed filters for the active resource

Resource Workspace UI
  -> renders page header, filters, table, selection, pagination, states, and optional drawer
  -> gives each page the same operational grammar
  -> lets resource-specific pages provide columns, filters, row actions, and drawer content
```

This approach keeps v1.5 close to existing code while improving platform consistency.

## 5. Resource Scope

v1.5 continues the same first-batch resource set from v1.4:

| Resource | v1.5 role | Notes |
|---|---|---|
| Assets | Complete sample page | The strongest implementation of filters, sorting, selection, drawer, and quick actions. |
| Devices | Follower page | Standard filters, sorting, pagination, table state, and optional drawer shell. |
| Alert Rules | Follower page | Preserve alert policy builder behavior while standardizing list operations. |
| Geofences | Follower page | Standard list operations; map drawing remains deferred. |
| Unknown Devices | Follower page | Tenant-governed list with standard status, keyword, sorting, and pagination behavior. |

Alerts and notifications can adopt Resource Workspace primitives later, but v1.5 does not force event-stream resources into the same page model.

## 6. API Contract

### 6.1 Common Query Parameters

First-batch resource list APIs should consistently support these parameters where applicable:

```text
page=1
page_size=20
sort=<field>:<direction>
keyword=<text>
status=<status>
organization_id=<uuid>
```

Resource-specific filters remain allowed. Examples:

```text
asset_type=vehicle
online_status=online
motion_status=moving
has_open_alerts=true
device_type=tracker
protocol=jt808
severity=warning
unknown_status=new
enabled=true
```

Filters that do not apply to a resource should not be accepted silently. The handler should either ignore only empty values or return `400` for unsupported non-empty parameters when strict validation is implemented for that resource.

### 6.2 Pagination

Pagination keeps the v1.4 payload:

```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

Rules:

- `page` defaults to `1`.
- `page` must be positive.
- `page_size` defaults to `20`.
- `page_size` must be positive.
- `page_size` is capped at `100`.
- Empty result sets return `200` with `items: []` and `total: 0`.

### 6.3 Sorting

Each resource must define an allowlist of sortable fields. Sort syntax is:

```text
field:asc
field:desc
```

Rules:

- Unknown sort fields return `400`.
- Unknown sort directions return `400`.
- Missing sort uses the resource default.
- The API must not interpolate raw sort strings directly into SQL.

Recommended defaults:

| Resource | Default sort |
|---|---|
| Assets | `last_seen_at:desc` |
| Devices | `updated_at:desc` or `last_seen_at:desc` when available |
| Alert Rules | `updated_at:desc` |
| Geofences | `updated_at:desc` |
| Unknown Devices | `last_seen_at:desc` |

### 6.4 Keyword Search

Keyword search is resource-specific but should follow common user expectations:

| Resource | Keyword should search |
|---|---|
| Assets | asset code, asset name, plate number |
| Devices | device name, serial number, normalized identity, raw identity |
| Alert Rules | rule name, rule type |
| Geofences | geofence name, geofence code |
| Unknown Devices | raw identity, normalized identity, protocol |

Keyword matching can remain simple SQL `ILIKE` in v1.5. Full-text indexes and advanced search are deferred.

### 6.5 Organization Scope

The top organization scope remains the maximum business boundary for the current workflow. Page-level organization filters can only narrow that boundary.

Rules:

- Tenant-scope users may query tenant-wide resources, including unassigned assets, unbound devices, and unknown devices where supported.
- Organization-scope users may query only resources attached to their visible organization set.
- Page `organization_id` must be inside the effective top scope.
- A page `organization_id` outside the effective top scope returns `403` because it is an explicit boundary violation.
- No effective scope remains a valid login state, but business resource lists should show `no_scope` rather than data.

### 6.6 Error Shape

v1.5 should keep the existing API envelope and error shape:

```json
{
  "error": {
    "code": "resource.invalid_sort",
    "message": "Invalid sort field"
  },
  "request_id": "request-id"
}
```

Recommended common error codes:

```text
list.invalid_page
list.invalid_page_size
list.invalid_sort
list.invalid_filter
scope.no_scope
scope.out_of_scope
```

Resource-specific codes remain allowed when they are more helpful.

## 7. Web Contract

### 7.1 Resource Query Model

Web should treat each list page as a typed resource query:

```ts
type ResourceQuery = {
  page: number;
  pageSize: number;
  sort?: string;
  keyword?: string;
  status?: string;
  organizationId?: string;
  filters?: Record<string, string | boolean | number | undefined>;
};
```

This type is conceptual; implementation can use existing TypeScript patterns. The important requirement is that pages no longer each invent their own ad hoc query shape.

### 7.2 URL And Local State

v1.5 should make page behavior predictable:

- `page`, `page_size`, `sort`, `keyword`, `status`, and `organization_id` should be representable in URL search params for first-batch resource pages when practical.
- Changing filters resets `page` to `1`.
- Changing page size resets `page` to `1`.
- Refresh keeps the active query.
- Drawer selection should not break pagination or filters.

If URL persistence is too broad for all pages in one pass, the asset page should implement the complete behavior first and follower pages should adopt the shared query helpers.

### 7.3 Standard Page States

Resource Workspace must provide consistent state surfaces:

| State | Meaning |
|---|---|
| `loading` | Initial or refetching state. |
| `empty` | Request succeeded but no records match current filters. |
| `error` | Request failed or validation failed. |
| `no_scope` | User can log in but has no effective business scope. |
| `unauthorized` | User lacks permission for this resource. |
| `partial` | Main list is available but optional side data is missing. |

The page should distinguish `empty` from `no_scope`; they are different operational meanings.

### 7.4 Selection And Bulk Bar

v1.5 should keep bulk actions conservative:

- Row selection should be stable within the current page.
- Selected count should be visible.
- Clear selection should be available.
- Bulk operation slots can exist as disabled or planned actions.
- Real destructive bulk actions are deferred.

This gives users a consistent interaction pattern without adding risky data-changing workflows.

### 7.5 Drawer Shell

The asset drawer remains the complete sample. v1.5 should also make the drawer shell reusable:

- Header with resource name, status, and close action.
- Summary section.
- Related resources section.
- Quick action section.
- Error or partial-data display when drawer details are incomplete.

Follower pages may reserve drawer integration without fully implementing detailed business content.

## 8. Asset Page Sample

The asset page is the reference implementation for v1.5.

Required behavior:

- Use the shared query model.
- Support organization narrowing within the top scope.
- Support keyword search.
- Support asset type, online status, motion status, and open-alert filters where backend data exists.
- Support sort by allow-listed fields.
- Reset page on filter changes.
- Show total count and current page range.
- Support row selection and clear selection.
- Keep the quick inspection drawer.
- Provide quick actions for detail, track, and map locate when available.

The asset page should be treated as the example future resource pages copy from.

## 9. Follower Page Expectations

Follower pages do not need to match every asset-page feature, but they should use the same page grammar.

### 9.1 Devices

Expected filters:

- keyword
- status
- protocol
- device type or model where available
- organization or bound-asset organization where supported

Expected sort fields:

- `updated_at`
- `created_at`
- `last_seen_at` where available
- `name`

### 9.2 Alert Rules

Expected filters:

- keyword
- enabled state
- severity
- rule type

Expected sort fields:

- `updated_at`
- `created_at`
- `name`

The alert policy builder remains in scope only as an existing capability. v1.5 should not expand it into a full rule engine UI.

### 9.3 Geofences

Expected filters:

- keyword
- status where available
- organization scope where supported

Expected sort fields:

- `updated_at`
- `created_at`
- `name`

Drawing and geometry editing are deferred.

### 9.4 Unknown Devices

Expected filters:

- keyword
- status
- protocol

Expected sort fields:

- `last_seen_at`
- `first_seen_at`
- `observation_count`

Unknown devices remain tenant-governed in P0. Tenant-scope users can see them; organization-scope visibility should stay conservative unless a later governance permission model says otherwise.

## 10. Testing Strategy

v1.5 should strengthen tests at the contract boundary.

Backend tests:

- query parsing defaults and validation
- invalid page and page size behavior
- invalid sort field and direction behavior
- per-resource sort allowlist
- organization ID inside scope
- organization ID outside scope
- empty result response shape

Web unit tests:

- shared query helper behavior
- filter changes reset page
- page size changes reset page
- Resource Workspace state rendering
- selection and clear selection
- drawer shell rendering
- asset page sample behavior
- follower page pagination and filter behavior

E2E tests:

- asset workspace query, filter, sort, selection, drawer, and pagination path
- follower pages expose consistent filters, tables, pagination, and empty-state behavior
- organization-scope narrowing does not cross the top scope

Verification should remain focused and fast. Full Docker demo verification can be used before merging.

## 11. Documentation Updates

v1.5 should update:

- `docs/api-contract-v1.md`: list query validation, sort allowlists, error codes, and scope behavior.
- `docs/web-platform-blueprint-v1.md`: Resource Workspace operations baseline and follower page expectations.
- `docs/product-workspace-ux-baseline-v1.md`: standard page states and query behavior if needed.
- `docs/product-runtime-v1.5-status.md`: final delivery summary after implementation.
- `docs/testing.md`: new focused test commands after implementation.

## 12. Open Decisions

These decisions are intentionally fixed for v1.5:

- The v1.5 primary theme is Resource Workspace contract and operations baseline.
- The first-batch resource set remains assets, devices, alert rules, geofences, and unknown devices.
- Asset page is the complete sample page.
- Follower pages follow the same grammar but do not need full drawer content.
- Page organization filters must be a subset of the top organization scope.
- Explicit out-of-scope organization IDs should return `403`.
- Heavy infrastructure and broad product expansion remain out of scope.

## 13. Success Criteria

v1.5 is successful when:

- First-batch resource APIs share consistent pagination, sorting, filtering, and validation behavior.
- Web first-batch resource pages share one Resource Workspace interaction model.
- Users can predict how search, filters, sorting, pagination, selection, and drawer behavior works across resource pages.
- Organization-scope narrowing is enforced consistently.
- Tests cover the contract and sample page behavior.
- Documentation matches the implemented runtime.
