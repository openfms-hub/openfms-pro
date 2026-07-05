CREATE TABLE IF NOT EXISTS asset_device_bindings (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_id         UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    device_id        UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    binding_role     VARCHAR(32) NOT NULL
        CHECK (binding_role IN ('primary_tracker', 'video_device', 'fuel_sensor', 'temperature_sensor', 'driver_terminal', 'auxiliary_tracker')),
    status           VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'ended', 'cancelled')),
    effective_from   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to     TIMESTAMPTZ,
    installed_at     TIMESTAMPTZ,
    removed_at       TIMESTAMPTZ,
    installed_by     UUID REFERENCES accounts(id) ON DELETE SET NULL,
    removed_by       UUID REFERENCES accounts(id) ON DELETE SET NULL,
    notes            TEXT,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT asset_device_bindings_time_check
        CHECK (effective_to IS NULL OR effective_to > effective_from)
);

CREATE INDEX IF NOT EXISTS idx_asset_device_bindings_asset
    ON asset_device_bindings (tenant_id, asset_id, effective_from DESC);
CREATE INDEX IF NOT EXISTS idx_asset_device_bindings_device
    ON asset_device_bindings (tenant_id, device_id, effective_from DESC);
CREATE INDEX IF NOT EXISTS idx_asset_device_bindings_status
    ON asset_device_bindings (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_device_bindings_active_primary_asset
    ON asset_device_bindings (tenant_id, asset_id, binding_role)
    WHERE status = 'active' AND binding_role = 'primary_tracker';
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_device_bindings_active_primary_device
    ON asset_device_bindings (tenant_id, device_id, binding_role)
    WHERE status = 'active' AND binding_role = 'primary_tracker';

INSERT INTO asset_device_bindings (
    tenant_id,
    asset_id,
    device_id,
    binding_role,
    status,
    effective_from,
    installed_at,
    notes,
    metadata,
    created_at,
    updated_at
)
SELECT
    a.tenant_id,
    a.id,
    d.id,
    'primary_tracker',
    'active',
    LEAST(v.created_at, d.created_at),
    v.created_at,
    'Backfilled from legacy vehicles.device_id',
    jsonb_build_object(
        'legacy_table', 'vehicles',
        'legacy_vehicle_id', v.id,
        'legacy_device_id', v.device_id
    ),
    v.created_at,
    v.updated_at
FROM vehicles v
JOIN assets a ON a.id = v.id
JOIN devices d ON d.id = v.device_id
WHERE v.device_id IS NOT NULL
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS asset_state_snapshots (
    asset_id              UUID PRIMARY KEY REFERENCES assets(id) ON DELETE CASCADE,
    tenant_id             UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    last_telemetry_at     TIMESTAMPTZ,
    last_position         geometry(Point, 4326),
    coord_system          VARCHAR(16),
    display_position      geometry(Point, 4326),
    display_coord_system  VARCHAR(16),
    speed                 DOUBLE PRECISION,
    heading               DOUBLE PRECISION,
    altitude              DOUBLE PRECISION,
    online_status         VARCHAR(16) NOT NULL DEFAULT 'unknown'
        CHECK (online_status IN ('online', 'offline', 'unknown')),
    motion_status         VARCHAR(16) NOT NULL DEFAULT 'unknown'
        CHECK (motion_status IN ('moving', 'stopped', 'idle', 'unknown')),
    ignition              BOOLEAN,
    fuel_level            DOUBLE PRECISION,
    battery_level         DOUBLE PRECISION,
    odometer              DOUBLE PRECISION,
    current_device_id     UUID REFERENCES devices(id) ON DELETE SET NULL,
    sensor_state          JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_asset_state_snapshots_tenant_online
    ON asset_state_snapshots (tenant_id, online_status);
CREATE INDEX IF NOT EXISTS idx_asset_state_snapshots_tenant_updated
    ON asset_state_snapshots (tenant_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_asset_state_snapshots_position
    ON asset_state_snapshots USING GIST (last_position);
CREATE INDEX IF NOT EXISTS idx_asset_state_snapshots_display_position
    ON asset_state_snapshots USING GIST (display_position);

CREATE TABLE IF NOT EXISTS device_state_snapshots (
    device_id        UUID PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    online_status    VARCHAR(16) NOT NULL DEFAULT 'unknown'
        CHECK (online_status IN ('online', 'offline', 'unknown')),
    last_seen_at     TIMESTAMPTZ,
    last_session_id  UUID REFERENCES device_sessions(id) ON DELETE SET NULL,
    signal_strength  INTEGER,
    battery_level    DOUBLE PRECISION,
    firmware_version VARCHAR(64),
    network_type     VARCHAR(32),
    ip_address       INET,
    state_payload    JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_device_state_snapshots_tenant_online
    ON device_state_snapshots (tenant_id, online_status);
CREATE INDEX IF NOT EXISTS idx_device_state_snapshots_tenant_seen
    ON device_state_snapshots (tenant_id, last_seen_at DESC);

INSERT INTO asset_state_snapshots (
    asset_id,
    tenant_id,
    last_telemetry_at,
    last_position,
    coord_system,
    speed,
    heading,
    altitude,
    online_status,
    motion_status,
    ignition,
    fuel_level,
    odometer,
    current_device_id,
    sensor_state,
    updated_at
)
SELECT DISTINCT ON (a.id)
    a.id,
    a.tenant_id,
    tel.ts,
    ST_SetSRID(ST_MakePoint(tel.lng, tel.lat), 4326),
    'wgs84',
    tel.speed,
    tel.heading,
    tel.altitude,
    CASE
        WHEN tel.ts >= NOW() - INTERVAL '10 minutes' THEN 'online'
        ELSE 'offline'
    END,
    CASE
        WHEN COALESCE(tel.speed, 0) > 5 THEN 'moving'
        WHEN tel.ignition IS TRUE THEN 'idle'
        ELSE 'stopped'
    END,
    tel.ignition,
    tel.fuel_level,
    tel.odometer,
    d.id,
    jsonb_strip_nulls(jsonb_build_object(
        'temperature', tel.temperature,
        'satellites', tel.satellites,
        'alarms', tel.alarms,
        'source', 'legacy_telemetry'
    )),
    NOW()
FROM assets a
JOIN asset_device_bindings adb
  ON adb.asset_id = a.id
 AND adb.tenant_id = a.tenant_id
 AND adb.status = 'active'
 AND adb.binding_role = 'primary_tracker'
JOIN devices d ON d.id = adb.device_id
JOIN legacy_devices ld ON ld.id = d.id
LEFT JOIN telemetry tel
  ON tel.tenant_id = (SELECT slug FROM tenants WHERE id = a.tenant_id)
 AND tel.device_id = ld.imei
WHERE tel.ts IS NOT NULL
ORDER BY a.id, tel.ts DESC
ON CONFLICT (asset_id) DO UPDATE
SET
    last_telemetry_at = EXCLUDED.last_telemetry_at,
    last_position = EXCLUDED.last_position,
    coord_system = EXCLUDED.coord_system,
    speed = EXCLUDED.speed,
    heading = EXCLUDED.heading,
    altitude = EXCLUDED.altitude,
    online_status = EXCLUDED.online_status,
    motion_status = EXCLUDED.motion_status,
    ignition = EXCLUDED.ignition,
    fuel_level = EXCLUDED.fuel_level,
    odometer = EXCLUDED.odometer,
    current_device_id = EXCLUDED.current_device_id,
    sensor_state = EXCLUDED.sensor_state,
    updated_at = EXCLUDED.updated_at;

INSERT INTO asset_state_snapshots (
    asset_id,
    tenant_id,
    online_status,
    motion_status,
    current_device_id,
    sensor_state,
    updated_at
)
SELECT
    a.id,
    a.tenant_id,
    'unknown',
    'unknown',
    adb.device_id,
    jsonb_build_object('source', 'binding_state_fallback'),
    NOW()
FROM assets a
LEFT JOIN asset_device_bindings adb
  ON adb.asset_id = a.id
 AND adb.tenant_id = a.tenant_id
 AND adb.status = 'active'
 AND adb.binding_role = 'primary_tracker'
WHERE NOT EXISTS (
    SELECT 1 FROM asset_state_snapshots s WHERE s.asset_id = a.id
)
ON CONFLICT (asset_id) DO NOTHING;

INSERT INTO device_state_snapshots (
    device_id,
    tenant_id,
    online_status,
    last_seen_at,
    state_payload,
    updated_at
)
SELECT DISTINCT ON (d.id)
    d.id,
    d.tenant_id,
    CASE
        WHEN tel.ts >= NOW() - INTERVAL '10 minutes' THEN 'online'
        WHEN tel.ts IS NOT NULL THEN 'offline'
        WHEN ld.status = 'online' THEN 'online'
        WHEN ld.status = 'offline' THEN 'offline'
        ELSE 'unknown'
    END,
    tel.ts,
    jsonb_strip_nulls(jsonb_build_object(
        'legacy_status', ld.status,
        'legacy_imei', ld.imei,
        'legacy_phone', ld.phone,
        'source', CASE WHEN tel.ts IS NULL THEN 'legacy_devices' ELSE 'legacy_telemetry' END
    )),
    NOW()
FROM devices d
JOIN legacy_devices ld ON ld.id = d.id
LEFT JOIN telemetry tel
  ON tel.tenant_id = (SELECT slug FROM tenants WHERE id = d.tenant_id)
 AND tel.device_id = ld.imei
ORDER BY d.id, tel.ts DESC NULLS LAST
ON CONFLICT (device_id) DO UPDATE
SET
    online_status = EXCLUDED.online_status,
    last_seen_at = EXCLUDED.last_seen_at,
    state_payload = EXCLUDED.state_payload,
    updated_at = EXCLUDED.updated_at;
