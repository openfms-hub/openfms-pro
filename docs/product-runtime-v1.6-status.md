# Product Runtime v1.6 Status

Date: 2026-07-13

## Summary

Product Runtime v1.6 upgrades alerts into a disposition-oriented Resource Workspace.

## Completed Scope

- Alert list uses Resource Workspace pagination, filters, sorting, and organization-scope behavior.
- Alert detail exposes available asset, device, rule, event, media hint, and timeline context.
- Operators can acknowledge, comment, and close alerts.
- Operator actions write `alert_events`.
- `/alerts/{id}/ack` remains compatible while the Web uses `/alerts/{id}/acknowledge`.
- `/alerts?alert_id=...` opens the target alert detail drawer.

## Verification Matrix

| Area | Command | Status |
|---|---|---|
| Backend repository tests | `docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestAlert' -count=1` | Passed: `ok github.com/openfms-hub/open-fms/internal/service/repository 0.307s` |
| Backend handler tests | `docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'TestAlertHandler' -count=1` | Passed: `ok github.com/openfms-hub/open-fms/internal/api/handler 0.004s` |
| Web unit tests | `cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts src/test/version.test.ts` | Passed: 3 files / 60 tests |
| Web build | `cd web && npm run build` | Passed with known Vite chunk-size warning |
| Docker rebuild | `docker compose -f deploy/docker-compose.yml --profile demo up -d --build` | Passed: backend, frontend, gateway, simulator, and simulator-teltonika rebuilt; backend healthy; frontend started |
| Alert workflow E2E | `cd web && npm run test:e2e -- 14-alert-workflow.spec.ts` | Passed: 1 test. Initial pre-rebuild run failed because Playwright reused stale v1.5 Web assets; rebuild resolved it. |
| Developer browser acceptance | In-app browser against `http://localhost/alerts` | Passed: sidebar shows `开源商用车队管理系统 v1.6`; alert workspace loads; page size includes `10`; Chinese filters are correct; detail drawer opens with summary, context, evidence, timeline, comment field, and actions. |
| Product owner manual acceptance | Browser experience of alert detail and filters | Passed: alert detail viewing and filter behavior were manually verified and match expectations. |
| Whitespace check | `git diff --check` | Passed |

## Manual Acceptance Checklist

- Web version shows `v1.6`.
- Alert list loads with standard Resource Workspace layout.
- Page size includes `10`.
- Filters have correct Chinese labels.
- Detail drawer opens from a row.
- Drawer remains usable when scrolled.
- Comment action adds timeline item.
- Acknowledge action updates status and timeline.
- Close action updates status and timeline.
- Notification link `/alerts?alert_id=...` opens the target alert.
- No-scope account cannot see or mutate alerts.

## Notes

- Product Runtime v1.6 remains Docker-first. Local Go is not required for verification.
- The architecture continues to avoid Kafka, NATS, or other heavy infrastructure for this stage.
- The demo database is stateful during local testing. The default tenant's demo alerts may already be `acknowledged` after previous manual or automated checks, so E2E uses any visible alert rather than assuming an `active` alert exists.
