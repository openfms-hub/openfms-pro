# OpenFMS

OpenFMS is an open-source IoT asset management platform. The current runnable product is a Docker-based MVP/demo focused on vehicle and fleet scenarios, with a target data model designed for broader asset types such as vehicles, vessels, drones, equipment, people, pets, and other connected assets.

Current milestone: `v0.2.0-target-model-runtime`

---

## Current Status

OpenFMS has moved beyond the original single-tenant fleet-only MVP table model. The current baseline is:

- Empty database + target schema + demo seed v2.
- Old MVP tables such as `vehicles`, `fleets`, `telemetry`, `users`, and `user_roles` have been removed by `000019_drop_legacy_mvp_tables`.
- Runtime code reads and writes the target model: `assets`, `organizations`, `devices`, `device_identities`, `device_components`, `asset_device_bindings`, `telemetry_observations`, `events`, `alerts`, and unknown device governance tables.
- Compatibility API paths such as `/vehicles` and `/fleets` still exist for P0 demo ergonomics, but internally they map to `assets` and `organizations`.
- Docker Compose can run the full demo stack locally.

The next active phase is Product Runtime v1: organization scope, asset/device detail pages, unknown device governance UI, asset track history, alert rule configuration, and coordinate display strategy.

---

## Core Capabilities

Current demo/runtime capabilities:

- Real-time GPS/BeiDou-style location ingestion through protocol gateways.
- JT/T 808, JT/T 1078, and Teltonika FMB protocol support.
- Vehicle assets, fleet organizations, MDVR-style devices, device identities, and device components.
- Telemetry observations stored in TimescaleDB/PostGIS.
- Alerts, events, geofences, and asset/device state snapshots.
- Unknown device governance for unrecognized device identities.
- React web console with map, device, vehicle, fleet, alert, geofence, user, and role pages.
- Docker Compose demo with simulators.

Planned near-term capabilities:

- Organization-scoped permissions.
- Asset and device detail workspaces.
- Unknown device claim/ignore/block workflow in the UI.
- Historical track query by asset.
- Alert rule configuration.
- Coordinate display strategy for WGS84, GCJ-02, BD-09, and map provider integration.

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
- [Development Environment](docs/dev-environment.md)
- [Testing Guide](docs/testing.md)

Current data model and runtime:

- [Data Model Blueprint v1](docs/data-model-blueprint-v1.md)
- [Data Model ERD v1](docs/data-model-erd-v1.md)
- [Data Model Schema v1](docs/data-model-schema-v1.md)
- [DDL Migration Status v1](docs/ddl-migration-status-v1.md)
- [Target Model Runtime Closure v1](docs/target-model-runtime-closure-v1.md)

API and architecture:

- [API Documentation](docs/api.md)
- [API Contract v1](docs/api-contract-v1.md)
- [Architecture](docs/architecture.md)
- [Protocol Abstraction](docs/protocol-abstraction.md)

Next phase:

- [Product Runtime v1 Implementation Plan](docs/superpowers/plans/2026-07-07-product-runtime-v1.md)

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
