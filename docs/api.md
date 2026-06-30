# OpenFMS API Reference

Base URL: `http://localhost:8080/api` (or `/api` through the frontend nginx proxy)

## Authentication

### POST /auth/login

Login with username/password. Returns JWT tokens.

```json
{
  "username": "admin",
  "password": "admin123"
}
```

Response:
```json
{
  "access_token": "eyJ...",
  "refresh_token": "eyJ...",
  "expires_in": 900,
  "user": {
    "id": "uuid",
    "username": "admin",
    "display_name": "Administrator",
    "email": "admin@openfms.local",
    "roles": ["admin"],
    "permissions": ["device:read", "..."]
  }
}
```

### POST /auth/refresh

Refresh an expired access token.

### GET /auth/me

Get current user info (requires auth).

## WebSocket

### GET /api/ws (WebSocket upgrade)

Connect with JWT token as query parameter:

```
ws://localhost:8080/api/ws?token=<access_token>
```

Messages are JSON with type field:

```json
{"type": "location", "data": {"device_id": "...", "latitude": 39.91, "longitude": 116.40, "speed": 45.2, "heading": 180, "ts": "2026-01-01T00:00:00Z", "status": "online"}}
{"type": "alert", "data": {"id": "uuid", "device_id": "...", "type": "overspeed", "severity": "warning", "detail": "...", "ts": "..."}}
{"type": "status", "data": {"device_id": "...", "online": true, "ts": "..."}}
```

## Health

### GET /health

```json
{"status": "ok"}
```

## Devices

All endpoints require auth + permission.

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/devices | List devices (query: page, page_size, search) |
| POST | /api/devices | Create device |
| GET | /api/devices/{id} | Get device |
| PUT | /api/devices/{id} | Update device |
| DELETE | /api/devices/{id} | Delete device |
| GET | /api/devices/{id}/location | Get latest location |
| GET | /api/devices/{id}/track | Get track history (query: start, end) |
| GET | /api/devices/{id}/stats | Get telemetry stats (query: start, end) |

### Create Device

```json
{
  "imei": "123456789012345",
  "phone": "012345678901",
  "protocol": "jtt808",
  "name": "My Device"
}
```

### Device List (paginated)

Response format:
```json
{
  "data": [{ "id": "uuid", "name": "...", "device_id": "...", "phone": "...", "protocol": "jtt808", "status": "offline", "vehicle_id": null, "tenant_id": "default", "created_at": "...", "updated_at": "..." }],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

## Vehicles

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/vehicles | List vehicles |
| POST | /api/vehicles | Create vehicle |
| GET | /api/vehicles/{id} | Get vehicle |
| PUT | /api/vehicles/{id} | Update vehicle |
| DELETE | /api/vehicles/{id} | Delete vehicle |

### Create Vehicle

```json
{
  "plate": "京A12345",
  "model": "Bus X",
  "brand": "Yutong",
  "color": "white",
  "fleet_id": "uuid-optional"
}
```

## Fleets

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/fleets | List fleets |
| POST | /api/fleets | Create fleet |
| GET | /api/fleets/{id} | Get fleet |
| PUT | /api/fleets/{id} | Update fleet |
| DELETE | /api/fleets/{id} | Delete fleet |

### Create Fleet

```json
{
  "name": "Logistics Fleet",
  "description": "Main delivery fleet"
}
```

## Alerts

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/alerts | List alerts (query: acknowledged, type, severity) |
| PATCH | /api/alerts/{id}/ack | Acknowledge alert |

### Alert Types

| Type | Description | Default Severity |
|------|-------------|-----------------|
| overspeed | Speed exceeds threshold | warning |
| geofence_enter | Vehicle entered geofence | info |
| geofence_exit | Vehicle exited geofence | info |
| offline | Device offline timeout | critical |

## Geofences

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/geofences | List geofences |
| POST | /api/geofences | Create geofence |
| GET | /api/geofences/{id} | Get geofence |
| PUT | /api/geofences/{id} | Update geofence |
| DELETE | /api/geofences/{id} | Delete geofence |

### Create Geofence

```json
{
  "name": "Warehouse Zone",
  "description": "Main warehouse area",
  "geometry": {
    "type": "Polygon",
    "coordinates": [[[116.4, 39.9], [116.41, 39.9], [116.41, 39.91], [116.4, 39.91], [116.4, 39.9]]]
  }
}
```

## Users & Roles

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/users | List users (admin only) |
| POST | /api/users | Create user (admin only) |
| GET | /api/users/{id} | Get user |
| PUT | /api/users/{id} | Update user |
| DELETE | /api/users/{id} | Delete user (admin only) |
| GET | /api/roles | List roles |
| POST | /api/roles | Create role |
| POST | /api/roles/{id}/permissions | Assign permissions to role |

## Error Format

All errors return:

```json
{
  "error": "error_code",
  "message": "Human-readable message"
}
```

Common HTTP status codes:
- 200 — Success
- 201 — Created
- 400 — Bad request
- 401 — Unauthorized (missing/invalid token)
- 403 — Forbidden (insufficient permissions)
- 404 — Not found
- 500 — Internal error