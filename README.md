# OpenFMS

OpenFMS is an open-source IoT asset management platform. The current runnable product is a Docker-based MVP/demo focused on vehicle and fleet scenarios, with a target data model designed for broader asset types such as vehicles, vessels, drones, equipment, people, pets, and other connected assets.

Current version: `v1.89` (see `VERSION`). v1.90 has partial calibration work and is not a completed release.

Start here: [产品说明与当前成熟度（中文）](docs/product-overview.md) · [AI 开发接手指南（中文）](docs/process/ai-development-handoff.md) · [版本状态](docs/releases/README.md).

---

## Current Status

OpenFMS has moved beyond the original single-tenant fleet-only MVP table model. The current baseline is:

- Empty database + target schema + demo seed v2.
- Old MVP tables such as `vehicles`, `fleets`, `telemetry`, `users`, and `user_roles` have been removed by `000019_drop_legacy_mvp_tables`.
- Runtime code reads and writes the target model: `assets`, `organizations`, `devices`, `device_identities`, `device_components`, `asset_device_bindings`, `telemetry_observations`, `events`, `alerts`, and unknown device governance tables.
- Compatibility API paths such as `/vehicles` and `/fleets` still exist for P0 demo ergonomics, but internally they map to `assets` and `organizations`.
- Docker Compose can run the full demo stack locally.

Organization scope, asset/device workspaces, unknown-device governance, asset tracks, alert rules and map settings now have implementations. Their individual acceptance limits are recorded in release status documents; UI presence is not evidence of complete production readiness.

---

## Core Capabilities

Current demo/runtime capabilities:

- Real-time GPS/BeiDou-style location ingestion through protocol gateways.
- JT/T 808, JT/T 1078, and Teltonika FMB protocol paths within the tested scope; vendor/model/firmware acceptance remains pending.
- Vehicle assets, fleet organizations, MDVR-style devices, device identities, and device components.
- Telemetry observations stored in TimescaleDB/PostGIS.
- Alerts, events, geofences, and asset/device state snapshots.
- Unknown device governance for unrecognized device identities.
- React web console with map, device, vehicle, fleet, alert, geofence, user, and role pages.
- Docker Compose demo with simulators.

Additional implemented surfaces (acceptance varies by release):

- Organization-scoped permissions.
- Asset and device detail workspaces.
- Unknown device claim/ignore/block workflow in the UI.
- Historical track query by asset.
- Alert rule configuration.
- Coordinate display strategy for WGS84, GCJ-02, BD-09, and map provider integration.

Current priorities are interruption delivery accounting, recovery evidence, longer sustained runs and browser/real-device acceptance. The pipeline remains best-effort; protocol acknowledgement does not guarantee database persistence. See the [current consolidation](docs/releases/v1.90/handoffs/consolidation-2026-11-19.md).

---

## Quick Start

```bash
git clone https://github.com/openfms-hub/openfms-pro.git
cd openfms-pro
docker compose -f deploy/docker-compose.yml --profile demo up --build -d
```

Open the web console:

```bash
open http://localhost
```

Default login:

```text
admin / admin123
```

The backend runs migrations automatically on startup. Demo seed v2 creates tenant, organization, vehicle assets, MDVR device data, components, telemetry, geofences, alerts, and unknown device samples.

### Stop

```bash
docker compose -f deploy/docker-compose.yml down
```

Remove volumes and reset all local data:

```bash
docker compose -f deploy/docker-compose.yml down -v
```

---

## Architecture

```text
Devices and simulators
JT/T 808 | JT/T 1078 | Teltonika FMB
        |
        v
Protocol Gateway  --->  Redis Pub/Sub  --->  Backend API + WebSocket
        |                                      |
        |                                      v
        |                              TimescaleDB/PostGIS
        |                                      |
        v                                      v
Normalized telemetry                  React Web Console
```

Core data model:

```text
tenants
  -> organizations
  -> accounts / roles
  -> assets
       -> vehicle_profiles
       -> asset_device_bindings
  -> devices
       -> device_models
       -> device_identities
       -> device_components
  -> telemetry_observations
  -> events / alerts
  -> geofences
  -> unknown_devices
```

---

## Services

| Service | Port | Description |
|---|---:|---|
| Frontend | 80 | React web console |
| Backend API | 8080 | REST API and WebSocket |
| Gateway JT/T 808 | 7611 | Vehicle protocol TCP ingress |
| Gateway JT/T 1078 | 1078 | Audio/video protocol TCP ingress |
| Gateway Teltonika FMB | 8201 | Teltonika protocol TCP ingress |
| TimescaleDB/PostGIS | 5432 | Business data and telemetry time-series |
| Redis | 6379 | Cache, pub/sub, and device state |

---

## Development

Start infrastructure only:

```bash
docker compose -f deploy/docker-compose.yml up -d timescale redis
```

Run services locally:

```bash
go run ./cmd/backend
go run ./cmd/gateway
go run ./cmd/simulator -vehicles=3
```

Run the frontend dev server:

```bash
cd web
npm install
npm run dev
```

Gateway smoke test:

```bash
./scripts/smoke-gateway.sh
```

---

## Verification

Go tests:

```bash
docker run --rm -v "$PWD":/workspace -w /workspace golang:1.26-alpine sh -lc './scripts/test-go.sh'
```

Frontend unit tests and build:

```bash
cd web
npm run test:unit
npm run build
```

End-to-end tests:

```bash
cd web
npm run test:e2e
```

The latest target model runtime verification recorded:

- Go tests passed.
- Web unit tests passed: `14 files / 132 tests`.
- Web build passed.
- Playwright E2E passed: `24 passed`.

---

## Documentation

Start here:

- [Documentation Index](docs/README.md)
- [Project Charter](charter.md)
- [Contributing Guide](CONTRIBUTING.md)
- [Documentation Governance v1](docs/documentation-governance-v1.md)

Document categories:

- [Blueprints](docs/blueprints/README.md)
- [Contracts](docs/contracts/README.md)
- [Releases](docs/releases/README.md)
- [Operations](docs/operations/README.md)
- [Process](docs/process/README.md)

Historical documents:

- [Legacy AI Milestones Archive](docs/archive/legacy-ai-milestones/README.md)
- [Legacy MVP API Reference](docs/archive/legacy-mvp-api.md)

---

## Repository Notes

The GitHub repository is `openfms-hub/openfms-pro`.

The Go module path is still `github.com/openfms-hub/open-fms`. Do not rename module imports casually; treat module path migration as a separate planned task if it becomes necessary.

---

## License

Apache 2.0. See [LICENSE](LICENSE).
