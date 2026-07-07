# OpenFMS

**Open-source IoT asset management platform.**
Real-time GPS/BeiDou tracking, alerts, device identity governance, and fleet-oriented asset management for a Docker-runnable MVP/demo.

## Architecture

```
Devices (JT/T 808 / JT/T 1078 / Teltonika FMB)
        │ TCP
        ▼
   Protocol Gateway  ─── Redis Pub/Sub ─── Backend Services
        │                                      │
        │                            ┌─────────┼─────────┐
        │                            │         │         │
        │                         TimescaleDB  Redis   WebSocket
        │                            │         │         │
        └────────────────────────────────────────────────┘
                                                     │
                                                     ▼
                                            Web Frontend (React + MapLibre GL)
```

## Quick Start

```bash
# 1. Clone
git clone https://github.com/openfms-hub/openfms-pro.git
cd openfms-pro

# 2. Start the full stack
docker compose -f deploy/docker-compose.yml up --build -d

# 3. Open the web console
open http://localhost
```

**That's it.** The backend auto-runs database migrations and seeds the admin account plus target data model demo data on first start.

**Login:** `admin` / `admin123` (default admin credentials)

### See vehicles on the map

To launch simulated vehicles that appear on the map:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d simulator simulator-teltonika
```

This starts 8 simulated vehicles (5 JT/T 808 + 3 Teltonika FMB) sending location reports every 5 seconds. Open http://localhost to see them moving in real-time.

### Gateway smoke test

To verify the gateway-to-backend chain with one JT/T 808 demo device:

```bash
./scripts/smoke-gateway.sh
```

The script runs a short simulator session, checks telemetry ingestion, validates final device status, and fails if recent backend/gateway logs contain key errors.

## Stop

```bash
docker compose -f deploy/docker-compose.yml down
```

Add `-v` to remove volumes (wipes all data):
```bash
docker compose -f deploy/docker-compose.yml down -v
```

## Services

| Service | Port | Description |
|---------|------|-------------|
| Frontend | 80 | Web console (React + MapLibre GL) |
| Backend API | 8080 | REST + WebSocket |
| Gateway (JT/T 808) | 7611 | Vehicle protocol TCP ingress |
| Gateway (JT/T 1078) | 1078 | Audio/video protocol TCP ingress |
| Gateway (Teltonika FMB) | 8201 | Teltonika protocol TCP ingress |
| TimescaleDB | 5432 | Business data + telemetry time-series |
| Redis | 6379 | Cache + pub/sub + device state |

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Gateway | Go 1.26 |
| Backend | Go 1.26 (Chi, pgx, go-redis) |
| Frontend | React 18 + TypeScript + Vite |
| Map | MapLibre GL JS |
| Database | TimescaleDB + PostgreSQL + PostGIS |
| Cache | Redis 7 |
| Auth | JWT (HS256) + bcrypt + RBAC |
| Deploy | Docker Compose |

## Documentation

- [Documentation Index](docs/README.md) — Active docs and historical archive
- [Project Charter](charter.md) — Current product direction and development baseline
- [Architecture](docs/architecture.md) — System design, data flow, multi-tenant
- [Protocol Abstraction](docs/protocol-abstraction.md) — Codec interface and implementations
- [API Documentation](docs/api.md) — API documentation entry point
- [API Contract v1](docs/api-contract-v1.md) — Current target model API contract
- [Development Setup](docs/dev-environment.md) — Local development guide
- [Contributing](CONTRIBUTING.md) — How to contribute

## Development

See the [Development Environment Guide](docs/dev-environment.md) for running services locally without Docker:

```bash
# Start dependencies
docker compose -f deploy/docker-compose.yml up -d timescale redis

# Run backend
go run ./cmd/backend

# Run gateway
go run ./cmd/gateway

# Run simulator
go run ./cmd/simulator -vehicles=3

# Run frontend (separate terminal)
cd web && npm install && npm run dev
```

## License

Apache 2.0 — See [LICENSE](LICENSE).
