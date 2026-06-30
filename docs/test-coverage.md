# OpenFMS Test Coverage Report

## Current State (M5)

### Unit Tests

| Module | Files | Tests | Coverage |
|--------|-------|-------|----------|
| API Client (`src/api/client.ts`) | 1 | ~15 | >90% |
| Auth Hook (`src/hooks/useAuth.tsx`) | 1 | ~7 | >90% |
| WebSocket Hook (`src/hooks/useWebSocket.ts`) | 1 | ~8 | >85% |
| Layout Component (`src/components/Layout.tsx`) | 1 | ~6 | >90% |
| Login Page (`src/pages/Login.tsx`) | 1 | ~5 | >90% |
| Devices Page (`src/pages/Devices.tsx`) | 1 | ~6 | >85% |
| Alerts Page (`src/pages/Alerts.tsx`) | 1 | ~5 | >85% |
| Vehicles Page (`src/pages/Vehicles.tsx`) | 1 | ~7 | >85% |
| Fleets Page (`src/pages/Fleets.tsx`) | 1 | ~6 | >85% |
| Geofences Page (`src/pages/Geofences.tsx`) | 1 | ~5 | >85% |
| i18n Configuration (`src/i18n/index.ts`) | 1 | ~6 | >90% |
| Plugin Registry (`src/plugins/registry.ts`) | 1 | ~6 | >95% |
| **Total** | **12** | **~82** | **>80%** |

### E2E Tests

| Flow | Test File | Test Count |
|------|-----------|------------|
| User Login | `01-login.spec.ts` | 4 |
| Device Detail | `02-device-detail.spec.ts` | 4 |
| Real-time Map | `03-realtime-map.spec.ts` | 5 |
| Geofence & Alerts | `04-geofence-alerts.spec.ts` | 5 |
| User Roles & Permissions | `05-user-roles.spec.ts` | 5 |
| **Total** | **5 files** | **23** |

### Excluded from Coverage

- `src/main.tsx` — Entry point, no testable logic
- `src/plugins/registry.ts` — Covered separately
- Type definition files (`*.d.ts`)
- Test utility files (`src/test/**`)

## Coverage Targets

| Metric | Target | Enforced By |
|--------|--------|-------------|
| Lines | ≥ 80% | `vitest.config.ts` thresholds |
| Functions | ≥ 80% | `vitest.config.ts` thresholds |
| Branches | ≥ 75% | `vitest.config.ts` thresholds |
| Statements | ≥ 80% | `vitest.config.ts` thresholds |
| Critical business logic | 100% | Code review |

## Improvement Roadmap

### Post-M5

1. **MapPage.tsx** — Currently hard to test due to MapLibre GL side effects. Consider extracting map logic into a testable hook.
2. **MapView.tsx / Fleet.tsx** — Placeholder components, low value in testing until implemented.
3. **Integration tests** — Add tests that verify API client + React Query integration with mock server.
4. **Visual regression** — Consider adding Playwright screenshot comparisons for key pages.

## Running Coverage

```bash
cd web
npm run test          # Runs all unit tests + generates coverage report
open coverage/index.html  # View detailed coverage report
```

Coverage is also reported in CI as an LCOV file for integration with code coverage services.
