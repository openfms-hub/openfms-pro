# Product Runtime v1.5 Status

Date: 2026-07-12

## Summary

Product Runtime v1.5 turns the Resource Workspace from a shared list shell into an operations baseline for the first-batch resource pages.

The main outcome is that assets now serve as the complete sample page for resource operations, while devices, alert rules, geofences, and unknown devices follow the same query, pagination, page-size, sort, selection, state, and organization-scope expectations.

## Completed Commits

Current v1.5 task commits available in local git log:

- `1e7a53e docs: design product runtime v1.5 resource workspace`
- `21edc3d docs: plan product runtime v1.5 resource workspace`
- `37765bc feat: add shared resource list query parsing`
- `41035a3 feat: enforce resource organization scope narrowing`
- `daca2a3 feat: align resource list sort validation`
- `18e08c0 feat: add resource workspace query primitives`
- `1c47594 fix: preserve resource error state styling`
- `60f7e37 feat: standardize asset workspace operations`
- `b49c08c fix: keep asset delete refresh query current`
- `11b48be feat: align follower resource workspaces`
- `cf29a63 test: cover follower page size changes`
- `594d0e7 test: cover resource workspace operations e2e`
- `331bbbc test: assert resource page size stability`

## Completed Scope

- Shared backend list-query parsing for `page`, `page_size`, `sort`, `keyword`, `status`, and explicit organization filters.
- Stable list validation error codes: `list.invalid_page`, `list.invalid_page_size`, `list.invalid_sort`, and `list.invalid_filter`.
- Explicit out-of-scope organization filters return `403 scope.out_of_scope`.
- Sort allowlists for assets, devices, alert rules, geofences, and unknown devices.
- First-batch resource list APIs continue to return `items + pagination`.
- Shared Web resource query helpers for URL parsing, serialization, empty-value omission, and page reset behavior.
- Asset Resource Workspace as the complete sample page for operations behavior.
- Devices, Alert Rules, Geofences, and Unknown Devices aligned as follower pages.
- Resource Workspace E2E coverage added for operations behavior in `web/e2e/13-resource-workspace-operations.spec.ts`.
- Version updated to `v1.5`.

## Verification Matrix

| Area | Command | Status |
|---|---|---|
| Backend repository tests | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -count=1` | Pending Task 9 |
| Backend handler tests | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -count=1` | Pending Task 9 |
| Focused Web unit tests | `cd web && npm run test:unit -- src/test/api/client-2.test.ts src/test/version.test.ts src/test/components/resource/query.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx` | Pending Task 9 |
| Web build | `cd web && npm run build` | Pending Task 9 |
| Resource Workspace E2E | `cd web && npm run test:e2e -- 12-resource-workspace.spec.ts 13-resource-workspace-operations.spec.ts` | Pending Task 9 |
| Whitespace check | `git diff --check` | Passed in Task 8 |

Focused implementation commits before Task 8 include backend, Web unit, and E2E coverage, but this status page does not claim Task 9 full verification has passed.

## Docker Manual Acceptance Checklist

Pending Task 10. Manual acceptance must be run in Docker before release completion:

- Docker demo runtime rebuilds successfully.
- Web version display shows `v1.5` and is not serving stale v1.4 assets.
- Asset list loads.
- Asset search for `沪A1002` filters the list.
- Organization filter options stay within the current top scope.
- Asset online, motion, and open-alert filters reset `page` to `1`.
- Pagination works.
- Page size works.
- Row selection shows selected count.
- Clear selection works.
- Inspect drawer opens and closes.
- Detail, track, and map quick actions still navigate correctly.
- Devices page has standard filters, table, pagination, empty state, and selection behavior.
- Alert Rules page keeps Alert Policy Builder behavior and standard list behavior.
- Geofences page has standard filters, table, pagination, and no old table-format issues.
- Unknown Devices page keeps governance actions and standard list behavior.
- No-scope behavior shows no-scope state instead of tenant data or generic empty data where practical.

## Deferred Items

- Task 9 full automated verification.
- Task 10 Docker runtime and developer manual acceptance.
- Saved views, column configuration, advanced filters, export workflow, and bulk domain operations.
- Full alert detail workflow and alert/track/video linkage.
- Geofence map drawing and richer map editing.
- Multimedia, MDVR channel management, event video metadata, ADAS/DMS linkage, and driving behavior analytics.

## Recommended Next Focus

1. Run Task 9 full automated verification and update this status page only with commands that actually passed.
2. Run Task 10 Docker developer manual acceptance and record the results, including any no-scope deferral.
3. After v1.5 acceptance is recorded, choose the next product focus from alert detail workflow, geofence map editing, or multimedia foundations.
