# OpenFMS API Documentation

This file is the API documentation entry point.

The current active API contract is:

- [OpenFMS API Contract v1](api-contract-v1.md)

Use `api-contract-v1.md` for all new backend, gateway, and web work. It documents the current P0 runtime envelope, target data model resources, compatibility endpoints, tenant scoping, telemetry, events, alerts, and unknown device governance.

---

## Legacy MVP API

The previous MVP API reference has been archived here:

- [Legacy MVP API Reference](archive/legacy-mvp-api.md)

The archived document is useful for understanding early demo behavior, but it is not the current source of truth.

Some paths from the legacy API still exist as P0 compatibility endpoints, including:

- `/vehicles`
- `/fleets`
- `/devices/{id}/location`
- `/devices/{id}/track`
- `/alerts/{id}/ack`

These paths now read from the target model internally, such as `assets`, `organizations`, `devices`, `asset_device_bindings`, `telemetry_observations`, `events`, and `alerts`.
