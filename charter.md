# OpenFMS Project Charter

**Status:** Active project governance document
**Repository:** `openfms-hub/openfms-pro`
**Current milestone:** `v0.2.0-target-model-runtime`
**Updated:** 2026-07-07

OpenFMS is an extensible IoT asset management platform. The current runnable product is a Docker-based MVP/demo, and the data model has been redesigned around multi-tenant asset management rather than the original single-tenant fleet-only tables.

---

## 1. Product Direction

OpenFMS aims to become a modern, extensible platform for managing many forms of IoT-connected assets.

The first product stage focuses on vehicle and fleet management:

- Real-time GPS/BeiDou position monitoring
- Historical track query
- Alarm and event management
- Device and device identity management
- Asset profiles and vehicle profiles
- Driver and account management
- Role and permission management
- Organization and tenant scoping
- Multi-language, multi-unit, and multi-map support

Future stages should support additional asset types such as vessels, pets, people, drones, equipment, and other mobile or fixed IoT assets.

---

## 2. Product Principles

1. **Asset-first model**
   Vehicles are one asset type, not the whole system boundary. New functionality should prefer `assets`, `organizations`, `devices`, `device_identities`, `asset_device_bindings`, `telemetry_observations`, `events`, and `alerts` as the core model.

2. **Protocol and vendor extensibility**
   Device protocols are integrated through gateway codecs and normalized telemetry. JT/T 808, JT/T 1078, and Teltonika FMB are the current demo protocols.

3. **Private deployment first**
   The product should remain easy to run with Docker Compose. Enterprise and cloud deployment concerns can evolve later without breaking the local demo or making the standard self-hosted deployment heavy.

4. **Self-hosted first, simple by default**
   OpenFMS is intended for many organizations and enterprises to download, deploy, operate, and upgrade themselves. Default architecture must stay understandable and lightweight. PostgreSQL/TimescaleDB/PostGIS, Redis, the Go services, the Web console, gateway, and simulators should remain enough for the standard Docker deployment. Heavy infrastructure such as Kafka, NATS, Pulsar, distributed stream processors, or clustered object storage must be optional scale-out enhancements, not default dependencies.

5. **Multi-tenant design, simple runtime**
   Schema and APIs should keep tenant boundaries explicit. P0 runtime may use repository-level tenant filtering before introducing stricter RLS policies.

6. **Operational usability**
   Features should map to real asset operations: location, tracks, alerts, geofences, driver behavior, mileage, fuel, MDVR/video, unknown device governance, and account/permission control.

7. **Current demo data can be reset**
   This repository is still an MVP/demo. Old MVP table data is not treated as production history. The current baseline is empty DB + target schema + demo seed v2.

---

## 3. Current Architecture Baseline

The current baseline is documented in:

- [Data Model Blueprint v1](docs/data-model-blueprint-v1.md)
- [Data Model ERD v1](docs/data-model-erd-v1.md)
- [Data Model Schema v1](docs/data-model-schema-v1.md)
- [DDL Migration Status v1](docs/ddl-migration-status-v1.md)
- [Target Model Runtime Closure v1](docs/target-model-runtime-closure-v1.md)
- [Product Runtime v1 Plan](docs/superpowers/plans/2026-07-07-product-runtime-v1.md)

Runtime components:

- Go protocol gateway
- Go backend API and WebSocket service
- PostgreSQL/TimescaleDB/PostGIS
- Redis
- React + TypeScript web console
- Docker Compose demo stack
- Device simulators for demo telemetry

---

## 4. Active Development Priorities

The next phase is Product Runtime v1:

1. Organization scope and permission boundaries
2. Target asset detail API
3. Asset and device detail pages
4. Unknown device governance UI
5. Track history by asset
6. Alert rule configuration
7. Coordinate display strategy for map providers
8. Product runtime verification and status documentation

Each task should be implemented with tests and committed locally before moving to the next task.

---

## 5. Historical Notes

The original M0-M5 AI-generated milestone briefs and completion reports are archived under:

- `docs/archive/legacy-ai-milestones/dispatch/`
- `docs/archive/legacy-ai-milestones/completion/`

Those documents are useful as historical context only. They predate the target data model migration and should not be treated as the current source of truth.
