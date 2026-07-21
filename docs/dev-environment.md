# OpenFMS — Development Environment Guide

## Prerequisites

| Dependency | Version | Notes |
|-----------|---------|-------|
| Go | 1.26+ | Gateway, backend, simulator |
| Node.js | 20+ | Frontend (Vite + React) |
| Docker | 24+ | Docker Compose for full stack |
| Docker Compose | v2+ | `docker compose` (plugin form) |
| TimescaleDB | 2.17+ (pg16) | Business data + telemetry time-series (PostgreSQL compatible) |
| Redis | 7+ | Cache, pub/sub, device state |

## Local Development Setup

### 1. Clone and configure

```bash
git clone https://github.com/openfms-hub/openfms-pro.git
cd openfms-pro
cp .env.example .env
# Edit .env with your local passwords/secrets
```

### 2. Run the full stack with Docker Compose

```bash
docker compose -f deploy/docker-compose.yml --profile demo up --build -d
```

This starts:
- TimescaleDB (PostgreSQL compatible, port 5432)
- Redis (port 6379)
- Protocol Gateway (ports 7611, 1078, 8201)
- Backend API (port 8080)
- Web Frontend (port 80)
- Demo simulators for JT/T 808 and Teltonika FMB telemetry

To run without simulators:
```bash
docker compose -f deploy/docker-compose.yml up --build -d
```

Verify:
```bash
curl http://localhost:8080/health
# → {"status":"ok"}

docker compose -f deploy/docker-compose.yml exec -T timescale \
  psql -U openfms -d openfms -c "SELECT COUNT(*) FROM assets; SELECT COUNT(*) FROM devices; SELECT COUNT(*) FROM telemetry_observations;"
# counts should be greater than 0 after demo seed v2
```

Open http://localhost in your browser. Login with the default tenant admin: `admin` / `admin123`.

Demo seed v2 drives the target data model pages: vehicle assets, fleets as organizations, an MDVR device with components, telemetry observations, geofences, alerts, media/event samples, map settings, and unknown device governance samples. The guided unknown-device claim E2E flow uses `UNKNOWN-CLAIM-001` on fresh demo databases.

Map settings are available at `GET /api/map-settings`. In P0, the runtime falls back to OSM/WGS84 if a configured provider does not expose a renderable tile URL or style URL; this avoids drawing China-corrected coordinates over the wrong base map.

Product Runtime v1.3 adds track playback, map provider management, and a lightweight in-app notification runtime. For manual track playback testing, select `沪A1002` and query `2026-07-05 00:00` through `2026-07-06 00:00`; demo seed data provides enough points for playback. The Web runtime label is injected from the root `VERSION` file during Vite/Docker builds.

Additional Product Runtime v1.1 scoped demo users:

| Username | Password | Scope |
|----------|----------|-------|
| `east_ops` | `admin123` | Organization-scoped operator for East operations. |
| `west_ops` | `admin123` | Organization-scoped operator for West operations. |
| `noscope` | `admin123` | Login-only user with no effective business-resource scope. |

### 3. Run services individually (for development)

Start infrastructure containers:
```bash
docker compose -f deploy/docker-compose.yml up -d timescale redis
```

#### Gateway

```bash
go run ./cmd/gateway
```
Listens on:
- `:7611` — JT/T 808
- `:1078` — JT/T 1078
- `:8201` — Teltonika FMB

#### Backend

```bash
go run ./cmd/backend
```
Listens on `:8080`. Endpoints: `/health`, `/metrics`.

#### Frontend (dev server)

```bash
cd web
npm install
npm run dev
```
Vite dev server on `:5173`. API requests proxy to `localhost:8080`.

#### Device Simulator

```bash
# JT/T 808
go run ./cmd/simulator -host localhost -port 7611 -protocol jtt808 -vehicles 5

# Teltonika FMB
go run ./cmd/simulator -host localhost -port 8201 -protocol teltonika -vehicles 3
```

### 4. Run tests

```bash
# Go
go vet ./...
./scripts/test-go.sh -v

# Go in the pinned container used by Product Runtime v1 verification
docker run --rm -v "$PWD":/workspace -w /workspace golang:1.26-alpine sh -lc './scripts/test-go.sh'

# Frontend unit tests
cd web
npm run test:unit

# Frontend unit tests with coverage
npm run test

# E2E tests (requires Docker stack running)
npm run test:e2e

# Frontend build
npm run build
```

Product Runtime verification status is recorded in:

- `docs/product-runtime-v1-status.md`
- `docs/product-runtime-v1.1-status.md`
- `docs/product-runtime-v1.2-status.md`
- `docs/product-runtime-v1.3-status.md`
- `docs/product-runtime-v1.4-status.md`

## Project Structure

```
openfms-pro/
├── cmd/
│   ├── gateway/         # Protocol gateway entry point
│   ├── backend/         # Backend API + WebSocket entry point
│   └── simulator/       # Device simulator CLI
├── internal/
│   ├── core/            # Domain core (entities, interfaces)
│   │   ├── protocol/    # Codec interface + registry + types
│   │   ├── plugin/      # Plugin registration interface
│   │   └── tenant/      # Tenant context
│   ├── gateway/
│   │   ├── server/      # TCP listener + connection handler
│   │   ├── session/     # Device session manager
│   │   └── codec/       # Protocol codec implementations
│   │       ├── jtt808/
│   │       ├── jtt1078/
│   │       └── teltonikafmb/
│   ├── service/         # Application services (fleet, telemetry, alert, ...)
│   ├── infra/           # Infrastructure (config, logging, DB adapters)
│   ├── api/             # REST handlers, middleware, WebSocket
│   └── plugin/          # Plugin host
├── web/                 # React + TS frontend
│   └── src/
│       ├── pages/       # Route pages
│       └── plugins/     # Plugin registry
├── deploy/
│   ├── docker-compose.yml
│   └── docker/          # Dockerfiles + nginx config
├── docs/
│   ├── README.md
│   ├── documentation-governance-v1.md
│   ├── blueprints/     # Long-term product and architecture blueprints
│   ├── contracts/      # API, data model, DDL, and protocol contracts
│   ├── releases/       # Release plans, status files, and roadmaps
│   ├── operations/     # Runtime, testing, simulator, and troubleshooting docs
│   ├── process/        # Human and AI Agent collaboration rules
│   └── archive/        # Historical documents
├── .github/workflows/   # CI
├── .env.example
├── go.mod
└── LICENSE
```

## Adding a New Protocol Codec

1. Create `internal/gateway/codec/<protocol-name>/codec.go`
2. Implement the `protocol.Codec` interface (see `docs/protocol-abstraction.md`)
3. Self-register via `init()` calling `protocol.Register(&Codec{})`
4. Add blank import in `cmd/gateway/main.go`
5. Add port to `deploy/docker-compose.yml`
6. Write unit tests with real protocol captures in the codec-local `internal/gateway/codec/<protocol-name>/testdata/` directory when binary fixtures are needed.

No gateway core changes needed — the codec is a drop-in.

## CI

GitHub Actions (`.github/workflows/ci.yml`) runs on every push/PR:
- **Go**: `go vet`, `go build`, `go test`
- **Frontend**: `npm run lint`, `npm run build`
- **Docker**: `docker compose config` validation

## Environment Variables

See `.env.example` for all configuration options. Key variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENFMS_ENV` | development | Environment mode |
| `OPENFMS_TENANT_MODE` | single | `single` or `multi` |
| `GATEWAY_JTT808_PORT` | 7611 | JT/T 808 TCP port |
| `GATEWAY_JTT1078_PORT` | 1078 | JT/T 1078 TCP port |
| `GATEWAY_TELTONIKA_PORT` | 8201 | Teltonika FMB TCP port |
| `API_HTTP_PORT` | 8080 | Backend API port |
| `JWT_SECRET` | changeme | JWT signing key (change in production) |
