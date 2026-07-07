# Product Runtime v1 Task 1: Organization Scope Design

## 1. Purpose

This spec defines the design for Product Runtime v1 Task 1: Organization Scope And Permission Boundary.

OpenFMS has moved from the legacy MVP tables to the target data model. The next product runtime step is to make organization scope a shared boundary between backend and frontend, so enterprise users can operate inside tenant and organization limits instead of seeing all demo data by accident.

This task does not introduce a full authorization engine. It establishes a reusable account scope calculation and exposes it through `/api/organization-scope`. Asset, device, alert, telemetry, and governance APIs will then adopt the same scope model in later Product Runtime v1 tasks.

## 2. Scope

### In Scope

- Resolve the current account's effective business scope inside the current tenant.
- Expose `/api/organization-scope` for frontend navigation, filters, and empty-state handling.
- Support tenant scope, organization scope, and direct resource scope summary fields.
- Expand organization scope to include the organization itself and all descendants.
- Merge multiple scopes by union.
- Return an empty business range for accounts without valid scope.
- Keep all calculations tenant-bound.
- Document the API contract and expected behavior.

### Out Of Scope

- PostgreSQL row-level security.
- A complete RBAC, ABAC, or policy-engine layer.
- Full enforcement for every asset, device, alert, and telemetry query in this task.
- Returning asset, device, alert, or telemetry lists from `/api/organization-scope`.
- Cross-tenant administration.

## 3. Core Semantics

### 3.1 Tenant Boundary

Every scope calculation starts with the authenticated `tenant_id`. No role, scope, organization, asset, device, or other resource may grant access outside that tenant.

`tenant` scope means full visibility inside the current tenant only. It includes:

- All organizations in the tenant.
- All assets, devices, alerts, telemetry, and governance resources in the tenant when those resource APIs adopt the scope model.
- Resources not assigned to an organization, such as unassigned devices or unknown device governance records.

It never means platform-wide visibility.

### 3.2 Organization Inheritance

`organization` scope includes:

- The scoped organization itself.
- Every descendant organization below it.

OpenFMS uses `organizations.path` as a materialized path, so descendant expansion uses tenant-filtered path prefix matching.

### 3.3 Union Semantics

If an account receives multiple scopes, the effective range is the union of all valid scopes.

Example:

- `organization = East Region`
- `organization = Shanghai Project`
- `asset = Vehicle A`

The account can see all valid resources granted through East Region, Shanghai Project, and Vehicle A. One scope does not override another.

### 3.4 No Default Grant

An authenticated account with no valid scope remains logged in, but has no visible business resources.

Examples of invalid scope:

- The account has no active `account_roles`.
- The role is disabled or inactive.
- The scope points to a deleted, inactive, or missing organization.
- The scope points to a resource outside the current tenant.

In these cases `/api/organization-scope` returns a successful empty result. Resource reads return empty results when later scope enforcement is applied. Write operations should return `403` once write enforcement is added.

## 4. Backend Design

### 4.1 Scope Resolver

Create a lightweight reusable scope calculation boundary:

```text
ResolveAccountScope(ctx, tenantID, accountID) -> AccountScope
```

The exact package can follow current backend patterns, but the permission logic should not be scattered across API handlers. The resolver may initially live in the service/repository layer and can later evolve into a dedicated authorization service.

### 4.2 AccountScope Shape

The resolved scope should contain:

```text
TenantID
HasTenantScope
DirectScopes
RootOrganizationIDs
OrganizationIDs
Organizations
AssetGroupIDs
AssetIDs
DeviceIDs
```

P0 must fully resolve tenant and organization scope. Direct `asset_group`, `asset`, and `device` scopes should be preserved in summary fields so later resource APIs can adopt them without changing the `/api/organization-scope` contract.

### 4.3 Resolution Flow

The resolver should:

1. Read active account role assignments for the authenticated account.
2. Filter every lookup by the authenticated tenant.
3. Collect direct scopes from active roles and account-role assignments.
4. If `tenant` scope exists for the current tenant, set `HasTenantScope=true` and load all active organizations in the tenant.
5. For each valid `organization` scope, load the scoped organization and expand descendants with `organizations.path LIKE scoped.path || '%'`.
6. Merge organizations and direct resource scopes by ID.
7. Ignore invalid or cross-tenant scope references without granting fallback access.
8. Return deterministic ordering, preferably by `path` then `name`.

### 4.4 Query Safety

Every query used by the resolver must include explicit `tenant_id` filtering. P0 does not rely on PostgreSQL RLS.

For materialized path matching, the repository should avoid unbounded organization queries. The expected pattern is:

```sql
WHERE tenant_id = $1
  AND path LIKE $2
  AND deleted_at IS NULL
ORDER BY path, name
```

## 5. API Design

### 5.1 Endpoint

```http
GET /api/organization-scope
```

The endpoint uses the current JWT tenant and account context. It returns the standard OpenFMS response envelope.

### 5.2 Success Payload

```json
{
  "data": {
    "tenant_id": "11111111-1111-1111-1111-111111111111",
    "has_tenant_scope": true,
    "direct_scopes": [
      {
        "scope_type": "tenant",
        "scope_id": "11111111-1111-1111-1111-111111111111"
      }
    ],
    "root_organization_ids": [
      "22222222-2222-2222-2222-222222222222"
    ],
    "organization_ids": [
      "22222222-2222-2222-2222-222222222222"
    ],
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
  },
  "request_id": "request-id"
}
```

### 5.3 Empty Scope Payload

No valid scope is not an API error:

```json
{
  "data": {
    "tenant_id": "11111111-1111-1111-1111-111111111111",
    "has_tenant_scope": false,
    "direct_scopes": [],
    "root_organization_ids": [],
    "organization_ids": [],
    "organizations": []
  },
  "request_id": "request-id"
}
```

The frontend should show an empty business range state instead of treating this as a failed request.

## 6. Frontend Usage

The frontend should use `/api/organization-scope` as the standard source for:

- Organization tree navigation.
- Organization filter options.
- Default organization selection.
- Empty business scope messaging.
- Detecting tenant-wide visibility.

The endpoint should not be used as a bulk data endpoint. Assets, devices, alerts, tracks, and governance records remain separate resources.

## 7. Future Resource Enforcement

Later Product Runtime v1 tasks should reuse the same scope resolver:

- Asset APIs filter by tenant and effective organization, asset group, or asset grants.
- Device APIs filter by tenant and effective device grants, or by devices bound to visible assets.
- Alert APIs filter by tenant and visible asset or device context.
- Telemetry APIs filter by tenant and visible asset or device context.
- Unknown device governance remains tenant-visible for tenant scope and can later support device-vendor or organization-bound workflows.

Task 1 should document this as a required development rule, even though it does not retrofit every resource API immediately.

## 8. Testing Strategy

Task 1 implementation should include tests for:

- Tenant scope returns all active tenant organizations.
- Organization scope returns the scoped organization and all descendants.
- Multiple organization scopes are unioned and de-duplicated.
- No valid scope returns an empty business range.
- Missing organization scope references do not grant fallback access.
- Cross-tenant scope references are ignored.
- `/api/organization-scope` returns the standard response envelope.
- Organization path queries remain tenant-filtered.

## 9. Open Decisions

No open decisions remain for Task 1.

Deferred decisions:

- Whether to introduce a dedicated policy engine after MVP completion.
- Whether to enable PostgreSQL RLS in a later hardening phase.
- How direct `asset_group`, `asset`, and `device` scopes are enforced in each resource API.
