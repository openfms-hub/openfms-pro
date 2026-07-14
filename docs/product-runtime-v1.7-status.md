# Product Runtime v1.7 Status

Date: 2026-07-14

## Summary

Product Runtime v1.7 closes the single-device asset runtime path across asset detail, device detail, alerts, map focus, and track focus.

## Completed Scope

- Asset detail documents and tests `current_state.runtime`, bound device runtime, and real `open_alerts`.
- Device detail documents and tests `runtime` plus embedded `latest_telemetry`.
- Alert detail documents and tests `asset_runtime` and `device_runtime` context when alerts exist.
- Focused map and track URLs accept `asset_id` and render the expected runtime views.
- Map asset markers open an asset information popup with asset, device, speed, status, last seen, asset detail, and track links.
- Web version is set to `v1.7`.

## Automated Verification

| Area | Command | Status |
|---|---|---|
| Backend focused Docker tests | `docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler -run 'TestBuildRuntimeSummary|TestAsset.*Runtime|TestAssetRepository.*OpenAlert|TestAssetHandler|TestDevice.*Runtime|TestDeviceHandler|TestAlert.*Detail|TestAlertHandlerGetDetail' -count=1` | Passed |
| Web focused unit tests | `cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/version.test.ts` | Passed: 5 files / 18 tests |
| Web build | `cd web && npm run build` | Passed with known Vite chunk-size warning |
| Docker demo rebuild | `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` | Passed |
| Product Runtime v1.7 E2E | `cd web && npm run test:e2e -- 06-asset-device-detail.spec.ts 14-alert-workflow.spec.ts 15-single-device-runtime.spec.ts` | Passed: 7 tests |
| Manual acceptance patch E2E | `cd web && npm run test:e2e -- 15-single-device-runtime.spec.ts -g "operator can inspect asset runtime"` | Passed: marker click opens asset information popup |
| Whitespace check | `git diff --check` | Passed |

## Manual Acceptance Checklist

- Web sidebar version shows `v1.7`.
- Login succeeds as the demo admin user.
- Asset list/detail can find A1002 when present, otherwise another visible asset.
- Asset detail shows current state runtime freshness and bound devices.
- Bound device link opens device detail.
- Device detail shows latest telemetry and runtime freshness.
- Map opens with `/?asset_id=<asset.id>` and renders the map container.
- Clicking the focused map marker opens the asset information popup and shows asset detail plus track links.
- Track history opens with `/tracks?asset_id=<asset.id>` and selects the same asset.
- Alert detail shows asset/device runtime context when demo alerts exist.
- If no demo alerts exist, alert runtime E2E skips only that alert-context check.

## Notes

- Product Runtime v1.7 remains Docker-first. Local Go is not required for Task 6 verification.
- The Docker nginx SPA fallback now keeps React detail routes such as `/assets/:id` available while still caching built static assets with file extensions.
- Manual acceptance feedback renamed runtime labels in the Web UI: `数据年龄` to `数据距今`, and `数据延迟` to `上报延迟`.
