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
| Backend repository tests | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -count=1` | Passed |
| Backend handler tests | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -count=1` | Passed |
| Focused Web unit tests | `cd web && npm run test:unit -- src/test/api/client-2.test.ts src/test/version.test.ts src/test/components/resource/query.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx` | Passed, 11 files / 123 tests |
| Web build | `cd web && npm run build` | Passed with existing Vite chunk-size warning |
| Resource Workspace E2E | `cd web && npm run test:e2e -- 12-resource-workspace.spec.ts 13-resource-workspace-operations.spec.ts` | Passed, 4 tests |
| Whitespace check | `git diff --check` | Passed |

Task 9 full automated verification passed on 2026-07-12. Go verification is intentionally run inside Docker because the local development environment does not require a host Go toolchain.

## Manual Acceptance Feedback Fixes

The first Docker manual acceptance pass found four issues:

- Asset detail for `沪A1002` showed duplicate bound-device rows while the list count showed `2`.
- Resource Workspace page-size options were missing `10`.
- Devices, Alert Rules, Geofences, and Unknown Devices reused generic filter labels.
- Alert Rule Builder opened in a modal that was too tall to operate comfortably.

These fixes are implemented locally and the Docker demo runtime has been rebuilt. API smoke verification confirms `沪A1002` now reports `bound_device_count = 2`, `detail_bound_devices = 2`, and `unique_device_ids = 2`. Manual acceptance remains pending until the rebuilt Web UI is checked in the browser.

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

- Task 10 Docker runtime and developer manual acceptance.
- Saved views, column configuration, advanced filters, export workflow, and bulk domain operations.
- Full alert detail workflow and alert/track/video linkage.
- Geofence map drawing and richer map editing.
- Multimedia, MDVR channel management, event video metadata, ADAS/DMS linkage, and driving behavior analytics.

## Recommended Next Focus

1. Run Task 10 Docker developer manual acceptance and record the results, including any no-scope deferral.
2. After v1.5 acceptance is recorded, choose the next product focus from alert detail workflow, geofence map editing, or multimedia foundations.
