# OpenFMS Testing Guide

This document describes the testing setup for the OpenFMS web frontend, including how to run tests locally, how to write new tests, and how CI is configured.

## Overview

| Test Type | Framework | Location | Command |
|-----------|-----------|----------|---------|
| Unit / Component | Vitest + React Testing Library | `web/src/test/` | `npm run test:unit` |
| E2E | Playwright | `web/e2e/` | `npm run test:e2e` |
| Coverage | V8 provider via Vitest | — | `npm run test` |

## Prerequisites

- Node.js 20+
- Docker + Docker Compose (for E2E tests, which spin up the full stack)

Install dependencies:

```bash
cd web
npm install
```

For Playwright browsers (first time only):

```bash
npx playwright install --with-deps chromium
```

## Running Tests

### Unit Tests

```bash
# Run all unit tests once
npm run test:unit

# Run in watch mode during development
npm run test:watch

# Run with coverage report
npm run test
```

Coverage report is generated at `web/coverage/index.html`.

### E2E Tests

E2E tests require the full stack running via Docker Compose. The Playwright config will automatically start it.

```bash
# Run all E2E tests (auto-starts Docker stack)
npm run test:e2e

# Run with interactive UI mode (useful for debugging)
npm run test:e2e:ui

# Run a specific test file
npx playwright test e2e/01-login.spec.ts
```

For target data model and Product Runtime v1 verification, start the demo profile so seed v2 and simulators are available:

```bash
docker compose -f ../deploy/docker-compose.yml --profile demo up -d --build
docker compose -f ../deploy/docker-compose.yml exec -T timescale \
  psql -U openfms -d openfms -c "SELECT COUNT(*) FROM telemetry_observations;"
```

The count should be greater than `0`; demo seed v2 provides vehicle assets, an MDVR device with components, geofences, alerts, alert rules, unknown device samples, map settings, and telemetry points used by the E2E assertions.

For a full Product Runtime v1 verification run:

```bash
docker compose -f ../deploy/docker-compose.yml --profile demo up -d --build
docker compose -f ../deploy/docker-compose.yml exec -T timescale \
  psql -U openfms -d openfms -c "SELECT COUNT(*) FROM assets; SELECT COUNT(*) FROM devices; SELECT COUNT(*) FROM telemetry_observations;"
npm run test:unit
npm run build
npm run test:e2e
```

The E2E test suite covers 26 key user-flow files:
1. **Login** — authentication, redirect, logout
2. **Device Detail** — target device fields, identities, components, bound asset, location API
3. **Real-time Map** — map rendering, WebSocket, asset-aware telemetry points, and `/api/map-settings`
4. **Geofence & Alerts** — target geofence fields, alert status, alert acknowledgement
5. **User Roles & Permissions** — admin access, API authorization
6. **Asset And Device Detail** — asset profile, current state, bound devices, open alerts, and device detail navigation
7. **Unknown Device Governance** — unknown reporting identities, status filtering, ignore, block, and guided claim actions
8. **Track History And Alert Rules** — asset track query, track playback controls, plus Alert Policy Builder creation and alert rule update
9. **Scope Enforcement** — tenant, organization, and no-scope Web states for Product Runtime v1.1
10. **Map Settings** — provider listing, renderable/default state, and switching workflow
11. **Notifications** — notification center listing, unread count, mark-read behavior, and alert links
12. **Resource Workspace** — asset workspace selection/drawer behavior and first-batch resource pagination shell
13. **Resource Workspace Operations** — asset operations baseline plus follower page page-size, selection, and query-state behavior
14. **Alert Workflow** — alert Resource Workspace, detail drawer, timeline, and comment disposition workflow
15. **Single-Device Runtime** — asset runtime freshness, bound device runtime, device latest telemetry, focused map/track links, and alert runtime context
16. **Alert Media Evidence** — scoped evidence metadata, authenticated image preview, unavailable fallback, and device CH1/CH2 context
17. **Organization Management** — organization tree lifecycle, global scope selector, and read-only subtree access
18. **Account Access Management** — account, role, permission binding, scope, token invalidation, and system role protection
19. **Driver Management** — driver profile lifecycle, filters, scoped visibility, and asset links
20. **Driver Asset Assignments** — time-bounded driver/asset assignment, conflicts, scope, and bidirectional detail links
21. **Audit Logs** — tenant audit center, auditable action lookup, detail drawer, and no-access behavior
22. **Dashboard Workspace** — default operations dashboard, `/map` navigation, scoped sections, and no-scope state
23. **Platform Layout Organization Tree** — top global organization scope tree and resource page child-scope rule
24. **Dockable Organization Tree** — hide/left/right organization tree docking and persisted dock preference
25. **Dockable Resource Pages** — device, alert, and driver workspace docked organization tree filtering
26. **Global Search** — top global quick search for asset, device, driver, alert, plus scoped no-leak checks

For Product Runtime v1.20 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 26-global-search.spec.ts
git diff --check
```

v1.20 重点验证顶部全局快速搜索：`/api/search` 聚合资产、设备、司机、告警四类资源，搜索结果遵守权限和组织 scope，Web 可从顶部搜索框直接跳转到对应详情或上下文页面。

For Product Runtime v1.19 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 24-dockable-organization-tree.spec.ts 25-dockable-resource-pages.spec.ts
git diff --check
```

v1.19 重点验证多资源页可停靠组织树：资产页不回退，设备、告警、司机页接入停靠面板并写入页面内 `organization_id` 筛选；围栏页暂不接入，后续单独整理归属组织与作用范围语义。

For Product Runtime v1.18 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 24-dockable-organization-tree.spec.ts
git diff --check
```

v1.18 重点验证可停靠组织树面板：顶部组织范围仍是全局范围入口，组织树面板支持隐藏、左侧和右侧停靠，资产页面板选择写入页面内 `organization_id` 筛选且不改变顶部全局范围。

For Product Runtime v1.17 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 23-platform-layout-organization-tree.spec.ts
git diff --check
```

v1.17 重点验证平台布局与组织树：顶部全局组织范围使用树形选择，资产工作台使用页面内组织树筛选，页面内组织筛选只能在顶部全局组织范围子集内工作，左侧功能导航保持稳定。

For Product Runtime v1.16 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 22-dashboard.spec.ts
git diff --check
```

v1.16 重点验证 Dashboard 运营入口深化：`/api/dashboard/overview` 返回 `scope_summary`、`metrics`、`work_items` 和 `quick_actions`，指标卡片可带筛选跳转到资源工作台，organization scope 不显示 unknown devices 等 tenant-only 入口。

For Product Runtime v1.15 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-bookworm sh -lc '/usr/local/go/bin/go test ./...'
docker run --rm -v /Users/honsen/Documents/works/openfms-v2/web:/app -v openfms-web-linux-node-modules:/app/node_modules -w /app node:22-alpine sh -lc 'npm run test:unit -- --minWorkers=4 --maxWorkers=4 && npm run lint && npm run build'
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 22-dashboard.spec.ts
git diff --check
```

For Product Runtime v1.14 focused verification, run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26-alpine go test ./internal/api/handler ./internal/api/router ./internal/service/repository -count=1
cd web && npm run test:unit -- src/test/pages/AuditLogs.test.tsx
cd web && npm run lint && npm run build
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 21-audit-logs.spec.ts
git diff --check
```

For Product Runtime v1.8 focused verification, run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/service/media ./internal/api/handler -run 'TestMedia|TestAlert.*MediaEvidence|TestDevice.*MediaChannel' -count=1
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/service/media ./internal/api/handler -count=1
cd web && npm run test:unit -- src/test/components/alert/AlertMediaEvidence.test.tsx src/test/pages/Alerts.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/api/client-2.test.ts src/test/i18n/i18n.test.ts src/test/version.test.ts
cd web && npm run build
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 14-alert-workflow.spec.ts 15-single-device-runtime.spec.ts 16-alert-media-evidence.spec.ts
git diff --check
```

For Product Runtime v1.7 focused verification, run:

```bash
cd web && npm run test:unit -- src/test/pages/AssetDetail.test.tsx src/test/pages/DeviceDetail.test.tsx src/test/pages/MapPage.test.tsx src/test/pages/Alerts.test.tsx src/test/version.test.ts
cd web && npm run build
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 15-single-device-runtime.spec.ts
git diff --check
```

Parent final Docker acceptance should run the demo rebuild and Playwright E2E command. Task 6 does not require running Docker Compose locally during implementation.

For Product Runtime v1.6 focused verification, run:

```bash
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'TestAlert' -count=1
docker run --rm --network deploy_default -e 'OPENFMS_TEST_DATABASE_URL=postgres://openfms:changeme@timescale:5432/openfms?sslmode=disable' -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'TestAlertHandler' -count=1
cd web && npm run test:unit -- src/test/pages/Alerts.test.tsx src/test/api/client-2.test.ts src/test/version.test.ts
cd web && npm run build
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 14-alert-workflow.spec.ts
git diff --check
```

For Product Runtime v1.5 focused verification, Task 9 runs:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -count=1
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -count=1
cd web && npm run test:unit -- src/test/api/client-2.test.ts src/test/version.test.ts src/test/components/resource/query.test.ts src/test/components/resource/ResourceWorkspace.test.tsx src/test/components/resource/ResourceTable.test.tsx src/test/components/resource/ResourcePagination.test.tsx src/test/pages/Vehicles.test.tsx src/test/pages/Devices.test.tsx src/test/pages/AlertRules.test.tsx src/test/pages/Geofences.test.tsx src/test/pages/UnknownDevices.test.tsx
cd web && npm run build
cd web && npm run test:e2e -- 12-resource-workspace.spec.ts 13-resource-workspace-operations.spec.ts
git diff --check
```

Task 8 documents these commands but does not run Task 9 full verification.

## Writing Tests

### Unit Tests

Unit tests live in `web/src/test/` mirroring the `src/` structure:

```
src/test/
├── setup.ts                    # Global test setup (jsdom, mocks)
├── utils.tsx                   # Test render helpers (providers wrapper)
├── api/client.test.ts          # API client tests
├── hooks/useAuth.test.tsx      # Auth hook tests
├── hooks/useWebSocket.test.ts  # WebSocket hook tests
├── components/Layout.test.tsx  # Layout component tests
├── pages/Login.test.tsx        # Page component tests
├── pages/Devices.test.tsx
├── pages/Alerts.test.tsx
├── pages/Vehicles.test.tsx
├── pages/Fleets.test.tsx
├── pages/Geofences.test.tsx
├── utils/alertPolicyBuilder.test.ts
├── utils/coordinates.test.ts
├── i18n/i18n.test.ts           # i18n configuration tests
└── plugins/registry.test.ts    # Plugin registry tests
```

#### Example: Testing a Component

```tsx
import { describe, it, expect, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'
import MyComponent from '../../components/MyComponent'

describe('MyComponent', () => {
  it('renders correctly', () => {
    renderWithProviders(<MyComponent />)
    expect(screen.getByText('Hello')).toBeInTheDocument()
  })

  it('handles click', async () => {
    const user = userEvent.setup()
    renderWithProviders(<MyComponent />)
    await user.click(screen.getByRole('button'))
    expect(screen.getByText('Clicked')).toBeInTheDocument()
  })
})
```

#### Testing API Calls

Mock the API client module:

```tsx
vi.mock('../../api/client', () => ({
  getDevices: vi.fn().mockResolvedValue([{ id: '1', name: 'Device1' }]),
  deleteDevice: vi.fn().mockResolvedValue(undefined),
}))
```

#### Testing Hooks

Use `@testing-library/react`'s `renderHook`:

```tsx
import { renderHook } from '@testing-library/react'
import { useAuth } from '../../hooks/useAuth'

it('returns initial state', () => {
  const { result } = renderHook(() => useAuth(), { wrapper: AuthProvider })
  expect(result.current.isAuthenticated).toBe(false)
})
```

### E2E Tests

E2E tests live in `web/e2e/`:

```
web/e2e/
├── 01-login.spec.ts
├── 02-device-detail.spec.ts
├── 03-realtime-map.spec.ts
├── 04-geofence-alerts.spec.ts
├── 05-user-roles.spec.ts
├── 06-asset-device-detail.spec.ts
├── 07-unknown-device-governance.spec.ts
├── 08-track-and-alert-rules.spec.ts
├── 09-scope-enforcement.spec.ts
├── 10-map-settings.spec.ts
├── 11-notifications.spec.ts
├── 12-resource-workspace.spec.ts
├── 13-resource-workspace-operations.spec.ts
├── 14-alert-workflow.spec.ts
├── 15-single-device-runtime.spec.ts
└── 16-alert-media-evidence.spec.ts
```

#### Example: Writing an E2E Test

```ts
import { test, expect } from '@playwright/test'

test('user can do something', async ({ page }) => {
  // Login first
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')

  // Test the feature
  await page.goto('/devices')
  await expect(page.locator('h2')).toBeVisible()
})
```

## CI Integration

The GitHub Actions workflow runs all three test stages:

1. **Unit tests** — `npm run test` (with coverage, fails if < 80%)
2. **E2E tests** — `npm run test:e2e` (starts Docker stack, runs Playwright)
3. **Lint + build** — `npm run lint && npm run build`

CI configuration: `.github/workflows/ci.yml`

## Coverage Targets

| Metric | Target |
|--------|--------|
| Lines | ≥ 80% |
| Functions | ≥ 80% |
| Branches | ≥ 75% |
| Statements | ≥ 80% |
| Critical business logic | 100% |

Coverage is enforced in CI via Vitest thresholds in `vitest.config.ts`.

## Test Data

- **Primary login credentials:** `admin` / `admin123` (tenant admin, seeded by migrations)
- **Scoped demo users:** `east_ops` / `admin123`, `west_ops` / `admin123`, and `noscope` / `admin123`
- **E2E target model data:** `migrations/000017_demo_seed_v2.up.sql`
- **v1.8 media evidence data:** `migrations/000023_demo_media_evidence.up.sql` adds one trusted demo preview and one explicit unavailable evidence record.
- **Demo examples:** vehicle assets, `demo-mdvr`, device components, `telemetry_observations`, active geofences, alerts, map settings, and unknown device samples
- **Guided claim sample:** `UNKNOWN-CLAIM-001` is intended for the v1.2 unknown-device guided claim flow on fresh demo databases.
- **Map settings:** `/api/map-settings` returns tenant map runtime. P0 falls back to OSM/WGS84 when a configured provider has no renderable tile/style URL.
- **Alert Policy Builder:** unit tests cover typed condition construction, dedup window, and notification metadata; E2E covers overspeed policy creation.
- **Live updates:** demo simulator profile can add fresh telemetry while E2E runs
- **Unit test mocks:** Defined per-test in `vi.mock()` calls

The scoped demo users support the Product Runtime v1.1 suite:

- `admin` has tenant scope and can see tenant-wide resources, unassigned/unbound resources, and unknown devices.
- `east_ops` and `west_ops` are organization-scoped operators.
- `noscope` can log in, but has no effective business-resource scope.

## Troubleshooting

### E2E tests fail to connect

Ensure Docker is running and port 80 is not in use:
```bash
docker compose -f deploy/docker-compose.yml down
docker compose -f deploy/docker-compose.yml up --build -d
```

### Coverage threshold failures

Check the coverage report at `web/coverage/index.html` to identify uncovered files.

### WebSocket tests timing out

The WebSocket mock needs proper cleanup. Ensure `afterEach` calls `vi.clearAllMocks()` and restores the original `WebSocket` constructor.
