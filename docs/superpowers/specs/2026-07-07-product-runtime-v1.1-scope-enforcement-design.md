# Product Runtime v1.1: Organization Scope Enforcement Design

## 1. Purpose

Product Runtime v1 made OpenFMS usable as a target-model workbench: assets, devices, detail pages, track history, alert rules, unknown device governance, and Docker demo verification now run on the target schema.

Product Runtime v1.1 hardens the next enterprise boundary: the organization and tenant scope returned by `/organization-scope` must become the effective data-access boundary for core resource APIs and the Web workbench.

The goal is not to add more screens first. The goal is to ensure that existing screens and APIs only expose resources the current account can see inside the current tenant.

## 2. Scope

### In Scope

- Standardize a reusable effective scope object for backend API and repository reads.
- Apply tenant and organization scope enforcement to core resource APIs.
- Preserve the existing `/organization-scope` API as the frontend scope source.
- Add necessary Web states and filters so the workbench reflects the enforced scope.
- Add test/demo data for multiple organizations and scoped accounts.
- Add unit and E2E coverage proving scope behavior.

### Out Of Scope

- PostgreSQL row-level security.
- Full policy engine, ABAC, or advanced RBAC administration UI.
- Gateway protocol expansion.
- Simulator scenario scripting beyond what is needed for scope verification.
- Map provider selection, China coordinate correction, or route planning.
- Alert rule visual builders.
- Full unknown-device organization inference.

## 3. Core Semantics

### 3.1 Tenant Boundary

Every resource query remains bounded by the authenticated token tenant. No account scope can grant cross-tenant access.

If a resource references a tenant different from the current token tenant, it is invisible regardless of role, ID, or direct scope.

### 3.2 Tenant Scope

`tenant` scope means full visibility inside the current tenant.

Tenant-scoped accounts can see:

- All active organizations in the tenant.
- All tenant assets and devices.
- Resources not assigned to an organization.
- Devices not bound to assets.
- Unknown device governance data.
- Alert rules, geofences, alerts, and telemetry records in the tenant.

Tenant scope never means platform-wide visibility.

### 3.3 Organization Scope

`organization` scope means the scoped organization and all descendants.

Resource visibility is granted when the resource is assigned to one of the effective organization IDs, or is reachable through a visible asset/device relationship defined by the specific resource policy.

Organization-scoped accounts do not see unassigned assets, unassigned devices, or unknown devices by default.

### 3.4 Union Semantics

Multiple scopes are merged by union. A user with East Region and Shanghai Project scopes can see resources from both ranges.

Direct `asset`, `device`, and future `asset_group` scopes should remain part of the effective scope object even if v1.1 focuses primarily on tenant and organization enforcement.

### 3.5 Empty Scope

An account with no valid effective business scope can remain logged in.

List reads return empty arrays. Detail reads return `404` to avoid revealing whether a resource exists outside the account scope. Write operations return `403`.

## 4. Effective Scope Model

Backend resource APIs should use a single effective scope shape instead of re-implementing permission logic in handlers.

```text
EffectiveScope
  tenant_id
  has_tenant_scope
  organization_ids
  root_organization_ids
  asset_ids
  device_ids
  allow_unassigned_resources
  allow_unknown_devices
  direct_scopes
```

Recommended semantics:

- `allow_unassigned_resources = has_tenant_scope`
- `allow_unknown_devices = has_tenant_scope`
- `organization_ids` includes descendants for organization scopes.
- `asset_ids` and `device_ids` include direct grants and can later include asset-group expansion.

The resolver should remain deterministic and tenant-filtered. Invalid or cross-tenant scope references are ignored without fallback grants.

## 5. Backend Enforcement Design

### 5.1 Resolver Boundary

The current organization scope implementation should be promoted into a reusable resolver service or repository boundary used by resource handlers.

Handlers should call the resolver once per request family and pass the effective scope into repository query methods.

Example shape:

```text
ResolveEffectiveScope(ctx, tenantID, accountID) -> EffectiveScope
```

### 5.2 Repository Query Pattern

Repository methods should accept scope-aware filters instead of accepting only `tenant_id`.

Example:

```text
ListAssets(ctx, filter, scope)
GetAsset(ctx, id, scope)
ListDevices(ctx, filter, scope)
GetAssetTrack(ctx, assetID, range, scope)
```

Every scoped query must include:

- current tenant filter
- effective organization/resource condition
- explicit behavior for empty scope
- deterministic ordering

### 5.3 Resource Policies

| Resource | List Behavior | Detail Behavior | Write Behavior |
|----------|---------------|-----------------|----------------|
| Assets | Tenant scope sees all tenant assets; organization scope sees assets assigned to effective orgs; no scope returns empty. | Out of scope returns `404`. | Out of scope returns `403`. |
| Devices | Tenant scope sees all tenant devices; organization scope sees devices bound to visible assets plus direct device scopes. | Out of scope returns `404`. | Out of scope returns `403`. |
| Telemetry / Track | Must require visible asset or visible device context. | Out of scope returns `404`. | Ingest path remains gateway-owned and tenant/device identity based. |
| Alerts | Visible when linked asset or device is visible; tenant scope sees tenant alerts. | Out of scope returns `404`. | Acknowledge outside scope returns `403`. |
| Geofences | v1.1 keeps geofence management tenant-level. Tenant scope sees all tenant geofences; organization scope does not manage tenant-wide geofences. | Out of scope returns `404`. | Organization users cannot modify tenant-wide geofences. |
| Alert Rules | v1.1 keeps alert rule management tenant-level. Tenant scope sees all tenant rules; organization scope does not manage tenant-wide rules. | Out of scope returns `404`. | Organization users cannot modify tenant-wide rules. |
| Unknown Devices | Tenant scope sees governance data; organization scope sees empty by default. | Organization scope returns `404`. | Organization scope returns `403`. |

### 5.4 Compatibility Endpoints

Compatibility endpoints can remain, but they must call the same scoped repositories.

Examples:

- `/vehicles` continues to be an asset view.
- `/fleets` continues to map to organizations.
- `/devices/{id}/location` remains demo-friendly, but must check device or bound asset visibility.

## 6. Web Scope UX

The Web app should treat `/organization-scope` as the source of scope state.

Required UX:

- Load effective organization scope after login.
- Show `no_scope` state when the account has no business scope.
- Show an organization filter where data is affected by organization selection.
- Apply selected organization filters to asset list, map, alerts, and track entry points when supported by APIs.
- Treat `404` on detail pages as "not found or not accessible".
- Treat `403` on write actions as permission denied.

Web v1.1 should not attempt a full account/role administration redesign.

## 7. Demo And Test Data

v1.1 needs deterministic multi-organization data. The data should support:

- Tenant admin account with tenant scope.
- East organization account.
- West organization account.
- No-scope account.
- Assets in East, East child org, and West.
- Devices bound to visible and non-visible assets.
- Geofences and alerts with scoped contexts.
- Unknown device samples visible only to tenant scope.

The data can live in seed v2 extensions or test fixtures. If demo seed is changed, E2E should rely on stable IDs or stable labels.

## 8. Testing Strategy

### Backend Tests

- Tenant scope returns all scoped resource lists.
- Organization scope returns only resources in the organization and descendants.
- Sibling organization resources are hidden.
- No-scope accounts receive empty lists.
- Detail reads outside scope return `404`.
- Writes outside scope return `403`.
- Unknown devices are visible for tenant scope and hidden for organization scope.
- Compatibility endpoints apply the same scope rules.

### Web Tests

- No-scope account sees a business-scope empty state.
- Organization-scoped account only sees its visible assets/devices.
- Detail navigation cannot open out-of-scope resources.
- Alert, track, and unknown device pages reflect enforced scope.

### E2E Tests

Add a scoped-account E2E suite:

- Admin sees all demo assets.
- East user sees East assets and not West assets.
- West user sees West assets and not East assets.
- No-scope user can log in but sees no business resources.
- Direct API calls for out-of-scope asset/device/track return expected errors.

## 9. Task Breakdown

### Task 1: Effective Scope Resolver And Test Data

- Refactor or wrap current organization scope resolver as a reusable backend boundary.
- Add deterministic scoped demo/test accounts and organizations.
- Add backend resolver tests.

### Task 2: Asset, Device, And Telemetry Enforcement

- Apply scope to asset list/detail.
- Apply scope to device list/detail/location.
- Apply scope to asset track queries.
- Add repository, handler, and E2E tests.

### Task 3: Alert, Geofence, And Alert Rule Enforcement

- Apply scope to alert list/acknowledge.
- Keep geofence management tenant-level for v1.1; defer organization-owned geofence management to a later phase.
- Apply scope to alert rule list/create/update.
- Keep alert rule configuration tenant-level for v1.1; defer organization-scoped alert rules to a later phase.

### Task 4: Unknown Device Policy And Web Scope UX

- Enforce unknown device tenant-scope visibility.
- Add no-scope and permission states to Web.
- Add organization filter UX where resource APIs support it.

### Task 5: Verification And Status

- Run Docker demo rebuild.
- Run Go tests, Web unit tests, Web build, and E2E tests.
- Write `docs/product-runtime-v1.1-status.md`.

## 10. Decisions And Open Questions

Decisions:

1. Alert rule management remains tenant-level in v1.1; organization-scoped alert rules are deferred.
2. Tenant-scoped users can see devices not bound to assets.
3. Organization-scoped users do not see unassigned or unbound devices by default in v1.1.
4. Geofence management remains tenant-level in v1.1; organization-owned geofences are deferred.

## 11. Acceptance Criteria

Product Runtime v1.1 is complete when:

- Core resource APIs apply tenant and organization scope consistently.
- Empty-scope behavior is implemented for list reads.
- Out-of-scope detail and write behavior is deterministic.
- Web exposes no-scope and permission states.
- E2E proves at least tenant admin, East org, West org, and no-scope account behavior.
- Existing Product Runtime v1 flows still pass.
