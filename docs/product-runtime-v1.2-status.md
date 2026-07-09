# Product Runtime v1.2 Status

Date: 2026-07-08
Branch: `codex/product-runtime-v1.2-planning`

## Summary

Product Runtime v1.2 adds three operator-hardening capabilities on top of the target data model runtime:

- Guided unknown-device claiming for new and existing managed devices.
- Alert Policy Builder for typed business-friendly alert rule creation.
- Map settings and coordinate runtime for raw/display coordinate separation.

The implementation keeps the v1.1 organization-scope boundary intact. Unknown device governance remains tenant-scope only, map settings are readable for the current tenant without requiring business-resource scope, and alert policies remain tenant-level for v1.2.

## Completed Commits

| Task | Commit | Scope |
|------|--------|-------|
| Task 1 | `2569c47` | Guided unknown-device claim backend APIs and repository flows |
| Task 2 | `78feac0` | Guided unknown-device Web claim flow |
| Task 3 | `2999531` | Alert Policy Builder UI, utility, tests, and E2E flow |
| Task 4 | `687729e` | Map settings API, coordinate helper, map/detail/history integration |

## Verification

Latest verification run:

| Command | Result |
|---------|--------|
| `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` | Passed; rebuilt demo stack and refreshed backend route set |
| `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...` | Passed |
| `cd web && npm run test:unit` | Passed: 21 files, 159 tests |
| `cd web && npm run build` | Passed with existing Vite chunk-size warning |
| `cd web && npm run test:e2e -- 03-realtime-map.spec.ts` | Passed: 7 tests |
| `cd web && npm run test:e2e -- 08-track-and-alert-rules.spec.ts` | Passed: 5 tests |
| `git diff --check` | Passed |

Notes:

- The full Web unit suite still emits existing React `act(...)`, React Router future flag, localStorage, and jsdom navigation warnings. These warnings did not fail tests.
- The map E2E initially failed because the running demo backend was older than the new route. Rebuilding the demo stack resolved it.

## Runtime Notes

- `GET /api/map-settings` returns the current tenant map runtime using existing `map_providers`, `map_layers`, and `tenant_map_settings`.
- P0 map runtime falls back to OSM/WGS84 when a configured provider does not expose a renderable `tile_url_template` or `style_url`. This avoids drawing corrected GCJ02 positions over an OSM WGS84 tile layer.
- `selectDisplayPoint` prefers `display_position` when it matches the configured display coordinate system. Raw WGS84 is only used for WGS84 display maps.
- Demo seed includes `UNKNOWN-CLAIM-001` for repeatable guided unknown-device claim testing on fresh databases.
- Alert rules still store typed builder output in existing JSONB `condition` and `metadata` fields.

## Remaining Risks

- Full notification center execution is deferred; builder stores notification intent only.
- Provider credentials, SDK-backed map providers, and commercial tile setup are deferred.
- Organization-scoped alert policies are deferred; v1.2 keeps alert policies tenant-level.
- Rich unknown-device vendor/model suggestions are deferred.
- Coordinate transformation services are not implemented in Web; the runtime consumes backend-provided display coordinates.
- Existing frontend test warnings should be cleaned up in a separate quality pass.

## Recommended Next Phase

Move to Product Runtime v1.3 only after merging v1.2 locally or via PR. Recommended v1.3 focus:

1. Track playback MVP on top of existing track history query results.
2. Visible Web runtime version labeling for demo and test verification.
3. Notification delivery runtime for alert policies.
4. Provider credential management and SDK-backed China map providers, with AMap as the preferred first China provider and Google Maps reserved for overseas scenarios.
5. Organization-scoped alert rule visibility and ownership.
6. Unknown-device model suggestion and bulk governance workflows.
7. Frontend test hygiene for async state warnings.
