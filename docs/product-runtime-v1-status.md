# OpenFMS Product Runtime v1 Status

**Date:** 2026-07-07
**Branch:** `codex/product-runtime-v1`
**Status:** Verification complete; ready for local branch review and integration decision.

## 1. Scope

Product Runtime v1 moves OpenFMS from a target data model runtime into a usable enterprise asset operations workbench. This phase keeps the current MVP/demo deployment model, but adds target-model product flows across backend, Web, seed data, and E2E coverage.

## 2. Completed Work

| Area | Commit | Result |
|------|--------|--------|
| Workspace UX baseline | `949e807` | Defined Product Runtime v1 workbench IA, UI states, and API field needs. |
| Organization scope API | `b067977` | Added `/organization-scope` as the shared tenant/organization visibility boundary. |
| Target asset detail API | `31d6412` | Added target asset detail runtime API for profile, state, bound devices, and alerts. |
| Asset and device detail pages | `5d28b12` | Added Web detail pages and navigation from vehicle/device lists. |
| Unknown device governance UI | `7b3d8b9` | Added Web governance page for unknown reporting identities. |
| Asset track history | `df08224` | Added asset track API and Web history query page. |
| Alert rule configuration | `d10e76b` | Added alert rule API and Web configuration page. |
| Table action translation fix | `99b3ff2` | Replaced object-valued `common` table headers with `common.action`; Docker demo bundle verified by browser. |
| Verification mock alignment | current Task 8 | Updated alert engine test mock to implement the expanded alert repository interface. |

## 3. Verification Matrix

| Check | Result | Evidence |
|-------|--------|----------|
| Docker demo rebuild | Pass | `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` completed; frontend, backend, gateway, and simulators recreated. |
| Target model seed/runtime counts | Pass | `assets=27`, `devices=31`, `telemetry_observations=13`. |
| Go tests | Pass | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...`. |
| Web unit tests | Pass | `npm run test:unit`: 19 files, 149 tests passed. |
| Web production build | Pass | `npm run build` completed with the existing Vite chunk-size warning. |
| Web E2E tests | Pass | `npm run test:e2e`: 36 Playwright tests passed. |
| Git status after verification | Dirty by expected Task 8 edits | `internal/service/alert/engine_test.go` plus this status/doc update before final commit. |

## 4. Notes From Verification

- The first Go verification run exposed a stale test double in `internal/service/alert/engine_test.go`: `mockTargetAlertRepository` did not implement the alert rule methods added to `repository.AlertRepository`.
- The fix is test-only and keeps business behavior unchanged.
- Web unit tests still emit existing React Router future-flag warnings, jsdom navigation warnings, and `act(...)` warnings in older page tests. They do not fail the suite, but should be cleaned up in a future test quality pass.
- Web build still emits the existing Vite large chunk warning for the single application bundle. This is acceptable for P0, but code splitting should be considered before a production-facing release.

## 5. Remaining Risks

- Organization scope is exposed and reusable, but not yet enforced uniformly across every read/write endpoint.
- Compatibility endpoints remain intentionally present for the MVP/demo Web runtime.
- Coordinate display strategy is covered for current track and state views, but China map-provider correction and selectable coordinate systems still need a dedicated product pass.
- Unknown device claiming is API-capable, but the current Web claim flow still requires explicit IDs and is not yet an operator-friendly guided workflow.
- Alert rule condition editing is JSON-based for P0 and needs typed builders before broader enterprise use.

## 6. Recommended Next Phase

1. Review and merge `codex/product-runtime-v1` into local `main` after the user approves.
2. Push the integrated branch or open a PR when ready for remote review.
3. Start Product Runtime v1.1 with scope enforcement across resource APIs, followed by UX hardening for organization filters, alert rules, unknown device claiming, and coordinate/map provider strategy.
