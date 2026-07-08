# OpenFMS Product Runtime v1.1 Status

**Date:** 2026-07-08
**Branch:** `codex/product-runtime-v1.1-scope-design`
**Status:** Verification complete; local branch is ready for user review and integration decision.

## 1. Scope

Product Runtime v1.1 applies the tenant and organization visibility model to OpenFMS resource APIs and the Web workbench. This phase keeps the MVP/demo deployment model, but promotes `/organization-scope` into the shared boundary used by backend repository filters and frontend empty/permission states.

The agreed behavior is:

- Tenant scope can see tenant business resources, unassigned assets, unbound devices, unknown devices, and tenant-level configuration such as current P0 geofences and alert rules.
- Organization scope can see resources in authorized organizations and descendants, plus directly scoped assets/devices where present.
- Organization scope cannot see unknown devices or tenant-wide configuration in v1.1.
- Accounts with no effective scope can log in, but business resources are intentionally hidden.
- Existing route permission middleware still runs before scope enforcement.

## 2. Completed Work

| Area | Commit | Result |
|------|--------|--------|
| Implementation plan | `d19679d` | Recorded the v1.1 scope enforcement implementation plan. |
| Effective scope helpers | `b192a45` | Added reusable scope helper methods for tenant, organization, asset, device, unknown-device, and tenant-configuration visibility. |
| Unknown-device scope correction | `631f19a` | Kept unknown device visibility tenant-only. |
| Scope allowance tests | `a9535fb` | Covered account scope allowance flags. |
| Asset/device enforcement | `c7ac372` | Applied scope filtering to asset and device resources. |
| Direct asset/device scope fixes | `fb439a3`, `dbca25f`, `7a0203a` | Preserved allowed bound-asset/device details while hiding out-of-scope details. |
| Operations resource enforcement | `1e23159` | Applied scope filtering to telemetry, alerts, geofences, alert rules, and unknown devices. |
| Seed/test alignment | `4570c21`, `408f02b` | Fixed scoped seed parameters and updated the alert engine mock repository. |
| Web scope states | `8e6bef2` | Added organization-scope API client support, scoped page states, Vehicles org filtering, WebSocket no-scope guard, and scoped Playwright E2E coverage. |

## 3. Verification Matrix

| Check | Result | Evidence |
|-------|--------|----------|
| Docker demo rebuild | Pass | `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` completed; backend, gateway, frontend, and simulators rebuilt/recreated. |
| Scoped E2E smoke | Pass | `npm run test:e2e -- 09-scope-enforcement.spec.ts`: 3 Playwright tests passed. |
| Go tests | Pass | `docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./...`. |
| Web unit tests | Pass | `npm run test:unit`: 19 test files, 154 tests passed. |
| Web production build | Pass | `npm run build` completed with the existing Vite large-chunk warning. |
| Web E2E tests | Pass | `npm run test:e2e`: 39 Playwright tests passed. |
| Whitespace check | Pass | `git diff --check`. |
| Git status before docs edits | Pass | `git status --short --branch`: clean working tree on `codex/product-runtime-v1.1-scope-design`. |

## 4. Demo Accounts

Demo seed v2 now includes these accounts for scope verification:

| Username | Password | Intended scope |
|----------|----------|----------------|
| `admin` | `admin123` | Tenant admin; can see tenant-wide resources and unknown devices. |
| `east_ops` | `admin123` | Organization-scoped operator for the East operations scope. |
| `west_ops` | `admin123` | Organization-scoped operator for the West operations scope. |
| `noscope` | `admin123` | Login-only account with no effective business scope. |

For reused Docker database volumes where migration `000017_demo_seed_v2` was already recorded before these accounts existed, replay the idempotent seed:

```bash
docker exec -i deploy-timescale-1 psql -U openfms -d openfms -v ON_ERROR_STOP=1 < migrations/000017_demo_seed_v2.up.sql
```

## 5. Notes From Verification

- Route permission middleware remains the first gate. For example, an organization operator without `unknown_device:read` receives permission denial before unknown-device scope filtering is evaluated.
- Web tests verify tenant, organization, and no-scope UX states rather than relying on direct API calls for accounts that intentionally lack route permissions.
- Web unit tests still emit existing React `act(...)`, React Router future-flag, jsdom navigation, and i18next test warnings. The suite exits successfully, but these warnings are a useful future cleanup target.
- Web build still emits the existing Vite large-chunk warning for the single app bundle. This is acceptable for the current MVP/demo, but should be addressed before production packaging.

## 6. Remaining Risks

- Organization-owned geofences are deferred; current P0 geofences are tenant-level configuration.
- Organization-scoped alert rules are deferred; current P0 alert rules are tenant-level configuration.
- Map provider, coordinate-system selection, and China coordinate correction strategy still need a dedicated product/runtime pass.
- Gateway protocol expansion and richer multi-vendor ingestion normalization are still pending.
- Unknown-device claiming is present at the API/data level, but a guided operator workflow still needs product design.

## 7. Recommended Next Phase

Start Product Runtime v1.1 hardening by choosing one of two paths:

1. Merge this branch locally into `main`, then continue with focused UX/API polish on a fresh branch.
2. Keep this branch open for review, then start the next phase after the user confirms integration timing.

Recommended next engineering focus: Web/API polish around organization filters, unknown-device claiming workflow, alert-rule authoring UX, and coordinate/map provider strategy.
