# Product Runtime v1.4 Status

Date: 2026-07-11

## Summary

Product Runtime v1.4 standardizes the first batch of OpenFMS resource list pages around a shared Resource Workspace pattern and a shared paginated API contract.

The main outcome is that assets, devices, alert rules, geofences, and unknown devices now share the same list grammar: page title, filter bar, table, pagination, empty/permission states, and page-level API query shape.

## Completed Commits

- `dbc7a0d feat: add shared resource pagination contract`
- `778c307 feat: add paginated asset workspace API`
- `f387bfa feat: add resource workspace web primitives`
- `3bc4197 feat: standardize asset resource workspace`
- `386dee8 feat: add paginated resource list APIs`
- `6cd031f feat: add paginated web resource helpers`
- `2fe77cd feat: standardize first-batch resource pages`

## Completed Scope

- Backend shared pagination types and list response helper.
- Paginated backend list APIs for assets, devices, alert rules, geofences, and unknown devices.
- Web client helpers returning `items + pagination`.
- Shared Web Resource Workspace primitives.
- Asset page as the sample Resource Workspace implementation.
- Device, alert rule, geofence, and unknown-device pages migrated to the same Resource Workspace grammar.
- E2E resource workspace coverage added for asset selection/drawer behavior and follower page pagination shells.
- Existing E2E API list readers updated to accept both legacy array payloads and v1.4 paginated payloads.

## Verification Matrix

| Area | Command | Status |
|---|---|---|
| Backend repository tests | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -count=1` | Passed |
| Backend handler tests | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -count=1` | Passed |
| Web follower page tests | `npm run test:unit -- src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx` | Passed |
| Web focused regression | `npm run test:unit -- src/test/api/client-2.test.ts src/test/version.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx` | Passed |
| Web build | `npm run build` | Passed with existing Vite chunk-size warning |
| Resource Workspace E2E | `npm run test:e2e -- 12-resource-workspace.spec.ts` | Passed |
| Whitespace check | `git diff --check` | Passed |

## Runtime Notes

- The standard list response payload is:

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

- The payload still lives inside the existing API envelope as `data`.
- First-batch resource pages call paginated helpers directly.
- Older Web consumers can still use array-returning adapters where migration has not happened.
- E2E helpers normalize list payloads so tests can read both legacy arrays and v1.4 paginated responses.

## Deferred Items

- Full visual redesign of the Web shell.
- Saved views, column configuration, bulk operations, and export workflow.
- Map-provider production rollout beyond the existing settings foundation.
- Geofence drawing/map editing.
- Track replay enhancements such as stop points, alert markers, and speed charts.
- Complete alert detail workflow and track/video linkage.
- Full video and multimedia module.

## Recommended Next Focus

1. Finish Task 7 verification and merge v1.4 back to local `main`.
2. Decide whether v1.5 should prioritize Resource Workspace depth, map/geofence capabilities, or alert-detail workflow.
3. Keep architecture simple by default: no external queues, notification delivery providers, or heavy workflow engines unless a concrete runtime need appears.
