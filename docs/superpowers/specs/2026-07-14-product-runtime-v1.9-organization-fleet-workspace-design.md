# Product Runtime v1.9: Organization / Fleet Workspace Closure Design

## 1. Context

Product Runtime v1.4 and v1.5 established the Resource Workspace baseline for assets, devices, alert rules, geofences, and unknown devices. Product Runtime v1.6, v1.7, and v1.8 then strengthened alert workflow, single-device asset runtime, and media evidence.

The remaining product gap is the organization and fleet boundary.

OpenFMS has already decided that:

- `organizations` is the target model for tenant organization structure.
- P0 fleet is represented by `organizations.type = fleet`.
- `/api/fleets` is a compatibility wrapper, not the long-term root model.
- Global organization scope is the shared frontend/backend business boundary.
- Page-level organization filters can only narrow the active global organization range.
- Tenant-scope users can see tenant-wide resources, including unassigned assets and unbound devices.
- No effective business scope means the account can log in, but business resources are not visible.

The Web experience still needs to make that model visible and consistent. Fleets currently remain on an older page pattern and are not yet part of the Resource Workspace grammar.

Product Runtime v1.9 therefore focuses on **Organization / Fleet Workspace Closure**.

## 2. Goals

- Make global organization scope a visible and stable Web context.
- Make page-level organization filters subordinate to the active global organization scope.
- Move Fleets into the Resource Workspace pattern.
- Align Fleets with the target `organizations(type=fleet)` model while preserving compatibility where needed.
- Clarify the Web product language: users may see "Fleet", but implementation should converge on organizations.
- Keep this release focused on organization/fleet closure, not full account/role/scope administration.
- Keep the architecture simple and Docker-friendly.

## 3. Non-Goals

v1.9 does not include:

- Full organization CRUD center.
- Drag-and-drop organization tree editing.
- Bulk organization migration.
- Role builder or permission matrix redesign.
- Full RBAC administration rebuild.
- Saved organization views.
- Asset group model implementation.
- MapAdapter implementation.
- Google Maps, AMap, Baidu Maps SDK integration.
- shadcn / Tailwind / Radix UI migration.
- Full visual redesign of the Web shell.

These are valid future directions, but v1.9 should not absorb them.

## 4. Product Semantics

### 4.1 Organization

An organization is a structural business unit inside a tenant. It can represent:

- Company
- Region
- Department
- Project
- Fleet

The organization tree is the foundation for visibility, operational filtering, and future account scope management.

### 4.2 Fleet

For P0, fleet is an organization subtype:

```text
organizations.type = fleet
```

This matches the current commercial fleet focus and keeps the model simple.

However, the blueprint must continue to state that future asset grouping is not equal to organization. A future `asset_groups` capability may represent temporary operational groups, project groups, rule scopes, or analytical cohorts.

### 4.3 Global Organization Scope

Global organization scope is the maximum visible business range for the active Web session.

It answers:

```text
What part of this tenant am I currently operating in?
```

It should affect assets, devices, alerts, geofences, tracks, maps, media, and future reports.

### 4.4 Page-Level Organization Filter

Page-level organization filters narrow the current page within the active global range.

They answer:

```text
Within my active global scope, which child organization or fleet do I want to inspect?
```

They must not expand visibility beyond the global scope.

## 5. Chosen Approach

v1.9 uses this product model:

```text
Top Context Bar
  -> Global Organization Scope Selector
      -> max visible business range

Resource Workspace Pages
  -> Page Organization Filter
      -> subset of active global range

Fleets Page
  -> Resource Workspace over organizations(type=fleet)
      -> compatibility with existing /fleets where needed
```

This keeps the current platform layout and left navigation. It strengthens the meaning of the top organization context without forcing a full administration module.

## 6. Global Organization Scope UX

### 6.1 Display Requirements

The top context bar should clearly show the active organization scope.

Recommended display states:

| State | Display Meaning |
|---|---|
| Tenant-wide | Current account has tenant scope and is viewing all visible tenant resources |
| Organization selected | Current page is operating under a selected organization subtree |
| Multiple roots | Current account has multiple organization scope roots |
| No scope | Current account has no visible business resources |

The selector should use organization names for users, while preserving organization IDs in state and API calls.

### 6.2 Selector Data Source

The selector should use:

```text
GET /api/organization-scope
```

The response already contains:

- `has_tenant_scope`
- `direct_scopes`
- `root_organization_ids`
- `organization_ids`
- `organizations`

v1.9 should not introduce a separate duplicate scope endpoint.

### 6.3 Global Scope State

The Web shell should hold one active global scope state.

Recommended states:

```ts
type ActiveOrganizationScope =
  | { kind: "tenant" }
  | { kind: "organization"; organization_id: string }
  | { kind: "none" }
```

If the account has tenant scope, `tenant` is a valid active scope.

If the account has organization scope only, the default active scope should be the most natural root from `/organization-scope`, not tenant-wide.

If there is no effective scope, pages should show `no_scope` rather than silently falling back to all data.

### 6.4 Persistence

The active global scope can be stored in Web state and optionally persisted in local storage.

Persistence must be defensive:

- If the stored organization is no longer visible, fall back to a valid visible root or `none`.
- If the stored scope was tenant but the user no longer has tenant scope, fall back to a visible root or `none`.
- Never use stale local storage to bypass `/organization-scope`.

### 6.5 URL Behavior

v1.9 does not need to encode global scope in every page URL.

Page-level filters may still appear in URL query state. The global selector remains shell-level context.

Future versions can evaluate URL-addressable global scope if it becomes important for shared links.

## 7. Page-Level Organization Filter Rules

Resource pages with organization filters must follow:

- Page organization options are derived from the active global scope.
- Tenant-wide active scope can expose all visible organizations and an "Unassigned" option where the resource supports it.
- Organization active scope can expose only that organization and descendants.
- Selecting a page organization outside active global scope is not allowed in the UI.
- If a stale URL contains an out-of-scope `organization_id`, the API should return `403 scope.out_of_scope`.
- The Web should surface that as an explicit boundary error, not as an empty list.

Example:

```text
Global scope = Shanghai Region
Asset page organization filter options:
  - Shanghai Region
  - Shanghai Fleet
  - Pudong Department

Not allowed:
  - Beijing Fleet
```

## 8. Fleets Resource Workspace

### 8.1 Scope

v1.9 should migrate the Fleets page into the Resource Workspace pattern.

The page should query fleet-like organizations:

```text
GET /api/organizations?type=fleet
```

If the existing runtime still requires `/api/fleets` compatibility for parts of the Web, the implementation may keep a wrapper temporarily, but the design source of truth is `organizations(type=fleet)`.

### 8.2 Page Header

Recommended header:

- Title: Fleets / 车队
- Description: concise operational description if existing page patterns support it
- Total count
- Refresh
- Add Fleet action can remain disabled or future-planned if write flow is not in scope

### 8.3 Filters

Recommended filters:

| Filter | Notes |
|---|---|
| Keyword | Fleet code and name |
| Status | Active / inactive if supported |
| Parent organization | Derived from active global scope |
| Type | Fixed to fleet in v1.9; do not expose as a user filter unless useful |
| Page size | Include existing Resource Workspace page sizes, including 10 |

### 8.4 Columns

Recommended columns:

| Column | Contents |
|---|---|
| Fleet | Name and code |
| Parent Organization | Parent display name |
| Status | Active / inactive |
| Path | Compact organization path if useful |
| Assets | Vehicle/asset count when API can provide it cheaply |
| Updated At | Last update time |
| Actions | Inspect, view assets filtered by fleet |

If asset count would create inefficient queries in v1.9, show it only when already available or defer it explicitly.

### 8.5 Drawer

v1.9 can include a lightweight Fleet inspect drawer if it is low-risk.

Recommended drawer sections:

- Fleet summary.
- Parent and path.
- Child organizations if available.
- Linked asset count if available.
- Quick action to open Assets page with this organization filter.

The drawer should not become full organization management.

## 9. API Contract Direction

### 9.1 Organizations List

Target endpoint:

```text
GET /api/organizations
```

Baseline query parameters:

```text
page=1
page_size=20
sort=updated_at:desc
keyword=
status=
type=fleet
parent_id=
```

Response should follow the Resource Workspace list contract:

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

### 9.2 Compatibility

`/api/fleets` can remain as a compatibility endpoint during v1.9 if removing it would create unnecessary churn.

Recommended compatibility behavior:

```text
GET /api/fleets
  -> internally maps to organizations(type=fleet)
```

Long-term product direction:

```text
Web product label: Fleet / 车队
API target model: organizations(type=fleet)
```

### 9.3 Scope Enforcement

Organizations list must respect:

- Tenant boundary.
- Effective account scope.
- Materialized path subtree visibility for organization scope.
- Tenant-scope visibility over all organizations in the tenant.
- `no_scope` as no business visibility.

Explicit out-of-scope filters should return:

```text
403 scope.out_of_scope
```

Invalid filters should return:

```text
400 list.invalid_filter
```

## 10. Web Implementation Direction

### 10.1 Shared Shell

The Web shell should have one organization scope provider or equivalent state holder.

Responsibilities:

- Load `/organization-scope`.
- Derive selectable organization scope options.
- Hold active global scope.
- Provide active scope to resource pages.
- Recover from stale persisted scope.

### 10.2 Resource Pages

Resource pages should consume active global scope and use it to:

- Restrict organization filter options.
- Send effective organization filters where the API expects them.
- Show `no_scope` state consistently.
- Avoid showing page options that exceed the active top-level scope.

### 10.3 Fleets Page

The Fleets page should be implemented as a Resource Workspace follower page.

It should share:

- Query model.
- URL query state for page filters.
- Pagination.
- Page size.
- Loading, empty, error, and no-scope states.
- Selection and clear-selection behavior if shared primitives already provide them.

## 11. Testing And Acceptance

Automated verification should cover:

- Organization scope provider state derivation.
- Tenant-scope default state.
- Organization-scope default state.
- No-scope state.
- Page-level organization options constrained by active global scope.
- Fleets list query parameters and pagination.
- Fleets page page-size option, including 10.
- Out-of-scope organization filter error handling.
- Existing Resource Workspace pages still render and keep their filters.

Docker runtime acceptance should cover:

- Web version display.
- Global organization scope visible in the top shell.
- Assets page filter options obey global scope.
- Fleets page uses Resource Workspace layout.
- Fleets pagination and page size work.
- Opening Fleet inspect or equivalent detail context does not break list state.
- Existing map, alerts, devices, geofences, and unknown devices remain reachable.

## 12. Release Boundary

v1.9 is complete when:

- Global organization scope has a clear Web shell behavior.
- Page-level organization filter rules are enforced in at least the key Resource Workspace pages touched by v1.9.
- Fleets is no longer an outlier old-style list page.
- Documentation clearly states that fleets are `organizations(type=fleet)` in P0.
- Automated tests and Docker manual acceptance pass.

v1.9 should not be considered blocked by:

- Not having full organization CRUD.
- Not having role/scope assignment UI.
- Not having MapAdapter.
- Not having UI framework migration.
