# Product Runtime v1.9: Organization / Fleet Workspace Closure Plan

## 1. Objective

Implement the v1.9 organization/fleet closure slice:

- Stabilize global organization scope in the Web shell.
- Make page-level organization filters subordinate to the active global scope.
- Move Fleets into the Resource Workspace pattern.
- Align Fleets with `organizations(type=fleet)` while keeping compatibility where useful.

Design source:

- [Product Runtime v1.9 Organization / Fleet Workspace Closure Design](../specs/2026-07-14-product-runtime-v1.9-organization-fleet-workspace-design.md)

## 2. Constraints

- Keep OpenFMS Docker-first. Local Go is not required.
- Keep architecture simple; do not introduce Kafka, NATS, new infrastructure, or heavy frontend frameworks.
- Do not implement MapAdapter in v1.9.
- Do not migrate to shadcn / Tailwind in v1.9.
- Do not build full organization CRUD or RBAC administration in v1.9.
- Each independent task should be locally committed after verification.

## 3. Task Breakdown

### Task 1: Documentation And Contract Alignment

- Add v1.9 design and plan documents.
- Add the new map/UI abstraction blueprint to the docs index.
- Update relevant status or index docs if needed.
- Verify docs describe v1.9 as planning/design, not completed runtime.

Acceptance:

- Docs are linked from `docs/README.md`.
- No runtime code changes are included in this task.

### Task 2: Organization Scope Shell Baseline

- Review current Web organization scope loading and top shell behavior.
- Introduce or refine a shared organization scope state holder.
- Derive active global scope from `/api/organization-scope`.
- Support tenant, organization, and no-scope states.
- Defensively recover from stale persisted scope if persistence exists.

Acceptance:

- Top shell clearly shows active organization scope.
- Existing pages continue to load.
- Unit tests cover tenant, organization, and no-scope derivation.

### Task 3: Page-Level Scope Narrowing

- Update shared Resource Workspace organization filter behavior.
- Ensure page filters only offer organizations inside the active global scope.
- Ensure stale out-of-scope URL filters surface explicit errors.
- Keep tenant-scope behavior able to show unassigned resources where applicable.

Acceptance:

- Assets page organization filter obeys active global scope.
- Existing follower pages do not regress.
- Tests cover scoped option narrowing and out-of-scope handling.

### Task 4: Organizations/Fleets API Contract Runtime

- Review existing `/api/organizations` and `/api/fleets` behavior.
- Add or align list pagination/filter/sort contract for `organizations(type=fleet)`.
- Keep `/api/fleets` wrapper only where compatibility is still needed.
- Enforce tenant and organization scope for organization/fleet list queries.

Acceptance:

- Fleet list API returns `items + pagination`.
- `page_size=10` works.
- Invalid filter/sort returns stable errors.
- Scope tests pass in Docker.

### Task 5: Fleets Resource Workspace Page

- Rebuild Fleets as a Resource Workspace follower page.
- Add keyword, status, parent organization/global-scope-aware filters where supported.
- Add standard pagination, page size, loading, empty, error, and no-scope states.
- Add lightweight inspect drawer or equivalent detail context if low-risk.
- Add quick action to open assets filtered by fleet when feasible.

Acceptance:

- Fleets visually matches Resource Workspace pages.
- Pagination and page size work.
- Filters stay in URL/query state.
- Drawer/detail context does not reset list state.

### Task 6: Regression, Docker Runtime, And Status

- Run focused backend tests in Docker.
- Run Web unit tests.
- Run Web build.
- Run relevant E2E tests if current suite supports the touched pages.
- Rebuild Docker demo and perform developer manual acceptance.
- Write `docs/product-runtime-v1.9-status.md`.
- Update `VERSION` only when implementation is ready for v1.9 acceptance.

Acceptance:

- Automated verification passes.
- Docker manual acceptance is recorded.
- v1.9 status accurately lists completed scope, non-goals, warnings, and product-owner acceptance status.

## 4. Suggested Branching

Recommended branch:

```text
codex/product-runtime-v1.9-organization-fleet-workspace
```

Task 1 may be committed separately before runtime work starts.

## 5. Manual Acceptance Checklist

- Web shell shows current global organization scope.
- Switching global organization scope changes available page organization filter options.
- Assets page cannot choose organizations outside the active global scope.
- Fleets page uses Resource Workspace layout.
- Fleets page supports page size 10.
- Fleets filter and pagination state survive normal navigation.
- Existing Assets, Devices, Alerts, Geofences, Unknown Devices, Track History, and Map pages remain reachable.
- No-scope behavior is explicit if a no-scope test account/path is available.

## 6. Risks

- Existing `/fleets` compatibility wrapper may hide differences from target `organizations(type=fleet)` contract.
- Organization tree and global scope state can create subtle stale URL/local-storage bugs.
- Asset/fleet count columns may cause inefficient queries if added without care.
- Manual no-scope acceptance may remain hard if demo seed does not include a convenient no-scope account.

## 7. Deferrals

- Full organization CRUD.
- Full RBAC and user scope assignment UI.
- Asset group model.
- Full MapAdapter.
- Interactive geofence drawing.
- shadcn / Tailwind / Radix migration.
