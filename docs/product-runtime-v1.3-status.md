# Product Runtime v1.3 Status

Date: 2026-07-10
Branch: `main`

## Summary

Product Runtime v1.3 turns the OpenFMS Docker demo into a more practical daily operations workbench for vehicle/asset scenarios.

This phase adds three runtime capabilities:

- Track Playback MVP on top of existing asset track history data.
- Map Provider Management foundation for self-hosted provider visibility and default switching.
- Notification Runtime MVP for database-backed in-app alert notifications.

It also closes two demo verification gaps:

- `沪A1002` now has enough seeded track points for repeatable playback testing.
- Web runtime version display is injected from the root `VERSION` file at build time instead of being hardcoded in i18n text.

The implementation keeps the OpenFMS architecture principle intact: self-hosted first, simple by default, and scalable by extension. It does not add Kafka, NATS, Pulsar, external email/SMS providers, or a large UI redesign.

## Completed Commits

| Task | Commit | Scope |
|------|--------|-------|
| Planning | `7eaa0a2` | Product Runtime v1.3 contract calibration plan |
| Task 1 | `0e5670f` | API, UX, schema, and plan contract calibration |
| Task 2 planning | `2d1ff11` | Track Playback MVP implementation plan |
| Task 2.1 | `f660867` | Track playback state helper and unit coverage |
| Task 2.2 | `4bf42d1` | Track playback map UI, markers, route line, timeline, and current point summary |
| Task 2.3 | `8925993` | Track playback interaction page tests |
| Task 2.4 | `af53c2f` | Track playback E2E coverage |
| Task 3 planning | `49860aa` | Map provider management foundation plan |
| Task 3.1 | `0fd29de` | Map provider runtime listing |
| Task 3.2 | `a4fd4e5` | Default map provider switching |
| Task 3.3 | `9ef1c09` | Web Map Settings page |
| Task 3.4 | `a8a84b4` | Map settings E2E coverage |
| Task 4 planning | `8079396` | Notification runtime MVP plan |
| Task 4.1 | `d2ddcf0` | Notification records migration and repository |
| Task 4.2 | `3b831c7` | Alert notification intent materialization |
| Task 4.3 | `49fe3ca` | Notification API |
| Task 4.4 | `c9f24b6` | Notification Center UI and unread badge polling |
| Task 4.5 | `5142278` | Notification runtime E2E coverage |
| Demo polish | `b4d068e` | v1.3 label update and playable demo track seed |
| Versioning | `a548e04` | Centralized Web runtime version display |
| Versioning | `ff3cd9a` | Build-time Web runtime version injection from `VERSION` |

## Verification

Latest verification after merging `codex/product-runtime-v1.3` back to local `main`:

| Command | Result |
|---------|--------|
| `git status --short --branch` | Passed: `## main...origin/main` |
| `cd web && npm run test:unit -- src/test/version.test.ts src/test/i18n/i18n.test.ts src/test/components/Layout.test.tsx src/test/pages/TrackHistory.test.tsx src/test/pages/MapSettings.test.tsx src/test/pages/Notifications.test.tsx` | Passed: 6 files, 27 tests |
| `cd web && npm run build` | Passed with existing Vite chunk-size warning |
| `docker compose -f deploy/docker-compose.yml --profile demo ps` | Passed: backend/gateway/timescale/redis healthy; frontend and simulators running |

Additional verification completed during v1.3 implementation:

| Area | Result |
|------|--------|
| Notification backend focused tests | Passed |
| Notification Web unit tests | Passed |
| Migration smoke on clean TimescaleDB | Passed |
| Notification E2E | Passed |
| Track playback E2E | Passed |
| Map settings E2E | Passed |
| Docker demo rebuilds | Passed |

Notes:

- Full Web unit tests still emit existing React Router future-flag, jsdom navigation, and localStorage warnings. These warnings did not fail tests.
- Local host `go` is not available in the current desktop shell; Go/backend checks were run through focused tests and Docker-backed migration/runtime verification during the task sequence.
- The Web build continues to emit the existing Vite chunk-size warning. This is not new in v1.3.

## Runtime Notes

- Track playback uses `GET /api/assets/{id}/track` and does not introduce a separate playback endpoint.
- Track playback supports route line, start/end markers, moving marker, play/pause/reset, speed selector, timeline slider, and current point summary.
- Demo asset `沪A1002` has seeded playback data on `2026-07-05`; use `2026-07-05 00:00` to `2026-07-06 00:00` for manual testing.
- Map Settings lists configured providers and allows switching only to renderable providers.
- OSM/WGS84 remains the default no-credential provider.
- AMap, Baidu, Google, and Mapbox-style entries may be visible but disabled when no renderable tile/style URL or SDK integration is configured.
- Notification Center is database-backed through `notification_records`.
- Email/SMS notification flags are stored or represented as intent only; v1.3 does not send external email or SMS.
- The root `VERSION` file is the source for the Web runtime label. Vite injects it during build, including Docker builds.

## Remaining Risks

- Track playback does not yet support trip segmentation, stop detection, speed charts, export, event markers, or video linkage.
- Map provider management does not yet include credential storage, paid SDK setup, or China provider SDK integration.
- Notification runtime is tenant-level and lightweight; per-user subscriptions and real external delivery are deferred.
- Alert rule ownership remains tenant-level; organization-scoped rule visibility/inheritance is deferred.
- Resource list pages are still inconsistent in pagination, layout, and table affordances; Resource List Workspace standardization should be a later Web task.
- Frontend test warning hygiene remains a separate quality pass.

## Recommended Next Phase

Recommended Product Runtime v1.4 focus:

1. Resource List Workspace standardization for assets, devices, alert rules, geofences, unknown devices, notifications, and future resources.
2. Track playback refinement: event markers, alert context, stop/idle hints, and optional right-side detail drawer.
3. Map provider configuration depth: credentials, enabled-state editing, AMap-first China provider path, and safer coordinate correction workflows.
4. Notification preference polish: per-user read state, user-visible sound preference, and clearer email/SMS pending intent.
5. Gateway/API/runtime robustness pass before adding larger protocol or media features.

Product Runtime v1.3 is complete and merged into `main`.
