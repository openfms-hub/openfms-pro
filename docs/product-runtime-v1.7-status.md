# Product Runtime v1.7 Status

Date: 2026-07-14

## Summary

Product Runtime v1.7 closes the single-device asset runtime path across asset detail, device detail, alerts, map focus, and track focus.

## Completed Scope

- Asset detail documents and tests `current_state.runtime`, bound device runtime, and real `open_alerts`.
- Device detail documents and tests `runtime` plus embedded `latest_telemetry`.
- Alert detail documents and tests `asset_runtime` and `device_runtime` context when alerts exist.
- Focused map and track URLs accept `asset_id` and render the expected runtime views.
- Web version is set to `v1.7`.

## Automated Verification

| Area | Command | Status |
|---|---|---|
| Web focused unit tests | `cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/version.test.ts` | Passed: 5 files / 18 tests |
| Web build | `cd web && npm run build` | Passed with known Vite chunk-size warning |
| Single-device runtime E2E | `cd web && npm run test:e2e -- 15-single-device-runtime.spec.ts` | Pending; requires Docker demo stack |
| Docker demo rebuild | `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` | Pending; parent final acceptance |
| Whitespace check | `git diff --check` | Passed |

## Manual Acceptance Checklist

- Web sidebar version shows `v1.7`.
- Login succeeds as the demo admin user.
- Asset list/detail can find A1002 when present, otherwise another visible asset.
- Asset detail shows current state runtime freshness and bound devices.
- Bound device link opens device detail.
- Device detail shows latest telemetry and runtime freshness.
- Map opens with `/?asset_id=<asset.id>` and renders the map container.
- Track history opens with `/tracks?asset_id=<asset.id>` and selects the same asset.
- Alert detail shows asset/device runtime context when demo alerts exist.
- If no demo alerts exist, alert runtime E2E skips only that alert-context check.

## Notes

- Product Runtime v1.7 remains Docker-first. Local Go is not required for Task 6 verification.
- Task 6 intentionally does not run Docker Compose; the parent workflow owns final Docker acceptance.
