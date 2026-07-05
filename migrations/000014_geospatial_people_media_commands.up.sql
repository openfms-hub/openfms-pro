DO $$
BEGIN
    IF to_regclass('public.legacy_geofences') IS NULL
       AND to_regclass('public.geofences') IS NOT NULL
       AND EXISTS (
           SELECT 1
           FROM information_schema.columns
           WHERE table_schema = 'public'
             AND table_name = 'geofences'
             AND column_name = 'tenant_id'
             AND data_type = 'character varying'
       )
    THEN
        ALTER TABLE geofences RENAME TO legacy_geofences;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS geofences (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id        UUID REFERENCES organizations(id) ON DELETE SET NULL,
    name          VARCHAR(128) NOT NULL,
    type          VARCHAR(32) NOT NULL DEFAULT 'polygon'
        CHECK (type IN ('circle', 'polygon', 'polyline', 'corridor')),
    geometry      geometry(Geometry, 4326) NOT NULL,
    radius_meters DOUBLE PRECISION CHECK (radius_meters IS NULL OR radius_meters >= 0),
    status        VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    metadata      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_geofences_tenant_status
    ON geofences (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_geofences_tenant_org
    ON geofences (tenant_id, org_id);
CREATE INDEX IF NOT EXISTS idx_geofences_geometry
    ON geofences USING GIST (geometry);

CREATE TABLE IF NOT EXISTS geofence_scopes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    geofence_id         UUID NOT NULL REFERENCES geofences(id) ON DELETE CASCADE,
    scope_type          VARCHAR(32) NOT NULL
        CHECK (scope_type IN ('organization', 'asset_group', 'asset', 'asset_type', 'route')),
    scope_id            UUID NOT NULL,
    include_descendants BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_geofence_scopes_scope
    ON geofence_scopes (tenant_id, scope_type, scope_id);
CREATE INDEX IF NOT EXISTS idx_geofence_scopes_geofence
    ON geofence_scopes (tenant_id, geofence_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_geofence_scopes_geofence_scope
    ON geofence_scopes (tenant_id, geofence_id, scope_type, scope_id);

CREATE TABLE IF NOT EXISTS places (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id       UUID REFERENCES organizations(id) ON DELETE SET NULL,
    name         VARCHAR(128) NOT NULL,
    place_type   VARCHAR(64),
    position     geometry(Point, 4326) NOT NULL,
    coord_system VARCHAR(16) NOT NULL DEFAULT 'wgs84',
    address      TEXT,
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_places_tenant_type
    ON places (tenant_id, place_type);
CREATE INDEX IF NOT EXISTS idx_places_tenant_org
    ON places (tenant_id, org_id);
CREATE INDEX IF NOT EXISTS idx_places_position
    ON places USING GIST (position);

CREATE TABLE IF NOT EXISTS persons (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id      UUID REFERENCES organizations(id) ON DELETE SET NULL,
    name        VARCHAR(128) NOT NULL,
    phone       VARCHAR(32),
    email       VARCHAR(255),
    employee_no VARCHAR(64),
    status      VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    metadata    JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_persons_tenant_employee_no
    ON persons (tenant_id, employee_no)
    WHERE employee_no IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_persons_tenant_org
    ON persons (tenant_id, org_id);
CREATE INDEX IF NOT EXISTS idx_persons_tenant_status
    ON persons (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_persons_tenant_phone
    ON persons (tenant_id, phone)
    WHERE phone IS NOT NULL;

CREATE TABLE IF NOT EXISTS drivers (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    person_id      UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    license_no     VARCHAR(64),
    license_class  VARCHAR(32),
    license_expiry DATE,
    status         VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'suspended', 'inactive')),
    metadata       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_drivers_tenant_person UNIQUE (tenant_id, person_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_drivers_tenant_license_no
    ON drivers (tenant_id, license_no)
    WHERE license_no IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_drivers_tenant_status
    ON drivers (tenant_id, status);

CREATE TABLE IF NOT EXISTS driver_asset_assignments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    asset_id        UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    assignment_type VARCHAR(32) NOT NULL
        CHECK (assignment_type IN ('primary', 'temporary', 'shift')),
    effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to    TIMESTAMPTZ,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT driver_asset_assignments_time_check
        CHECK (effective_to IS NULL OR effective_to > effective_from)
);

CREATE INDEX IF NOT EXISTS idx_driver_asset_assignments_asset
    ON driver_asset_assignments (tenant_id, asset_id, effective_from DESC);
CREATE INDEX IF NOT EXISTS idx_driver_asset_assignments_driver
    ON driver_asset_assignments (tenant_id, driver_id, effective_from DESC);

CREATE TABLE IF NOT EXISTS media_channels (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    device_id    UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    component_id UUID REFERENCES device_components(id) ON DELETE SET NULL,
    channel_no   VARCHAR(32) NOT NULL,
    name         VARCHAR(128),
    channel_type VARCHAR(64) NOT NULL,
    status       VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'faulty')),
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_media_channels_device_channel UNIQUE (tenant_id, device_id, channel_no)
);

CREATE INDEX IF NOT EXISTS idx_media_channels_device_status
    ON media_channels (tenant_id, device_id, status);
CREATE INDEX IF NOT EXISTS idx_media_channels_component
    ON media_channels (tenant_id, component_id)
    WHERE component_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS media_objects (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_id         UUID REFERENCES assets(id) ON DELETE SET NULL,
    device_id        UUID REFERENCES devices(id) ON DELETE SET NULL,
    driver_id        UUID REFERENCES drivers(id) ON DELETE SET NULL,
    event_id         UUID REFERENCES events(id) ON DELETE SET NULL,
    alert_id         UUID REFERENCES alerts(id) ON DELETE SET NULL,
    channel_id       UUID REFERENCES media_channels(id) ON DELETE SET NULL,
    media_type       VARCHAR(32) NOT NULL
        CHECK (media_type IN ('image', 'video', 'audio', 'snapshot', 'clip', 'evidence')),
    storage_uri      TEXT NOT NULL,
    started_at       TIMESTAMPTZ,
    ended_at         TIMESTAMPTZ,
    duration_seconds DOUBLE PRECISION CHECK (duration_seconds IS NULL OR duration_seconds >= 0),
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT media_objects_time_check
        CHECK (ended_at IS NULL OR started_at IS NULL OR ended_at >= started_at)
);

CREATE INDEX IF NOT EXISTS idx_media_objects_asset_started
    ON media_objects (tenant_id, asset_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_media_objects_event
    ON media_objects (tenant_id, event_id);
CREATE INDEX IF NOT EXISTS idx_media_objects_alert
    ON media_objects (tenant_id, alert_id);
CREATE INDEX IF NOT EXISTS idx_media_objects_device_started
    ON media_objects (tenant_id, device_id, started_at DESC);

CREATE TABLE IF NOT EXISTS media_streams (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    device_id   UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    channel_id  UUID REFERENCES media_channels(id) ON DELETE SET NULL,
    stream_url  TEXT,
    status      VARCHAR(32) NOT NULL DEFAULT 'starting'
        CHECK (status IN ('starting', 'active', 'stopped', 'failed')),
    started_at  TIMESTAMPTZ,
    ended_at    TIMESTAMPTZ,
    metadata    JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT media_streams_time_check
        CHECK (ended_at IS NULL OR started_at IS NULL OR ended_at >= started_at)
);

CREATE INDEX IF NOT EXISTS idx_media_streams_device_status
    ON media_streams (tenant_id, device_id, status);
CREATE INDEX IF NOT EXISTS idx_media_streams_channel_status
    ON media_streams (tenant_id, channel_id, status);

CREATE TABLE IF NOT EXISTS commands (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    device_id    UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    asset_id     UUID REFERENCES assets(id) ON DELETE SET NULL,
    command_type VARCHAR(64) NOT NULL,
    payload      JSONB NOT NULL DEFAULT '{}'::jsonb,
    status       VARCHAR(32) NOT NULL DEFAULT 'created'
        CHECK (status IN ('created', 'queued', 'sent', 'acknowledged', 'failed', 'expired', 'cancelled')),
    requested_by UUID REFERENCES accounts(id) ON DELETE SET NULL,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at   TIMESTAMPTZ,
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT commands_expiry_check
        CHECK (expires_at IS NULL OR expires_at > requested_at)
);

CREATE INDEX IF NOT EXISTS idx_commands_device_requested
    ON commands (tenant_id, device_id, requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_commands_status_requested
    ON commands (tenant_id, status, requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_commands_requested_by
    ON commands (tenant_id, requested_by, requested_at DESC);

CREATE TABLE IF NOT EXISTS command_attempts (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    command_id    UUID NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
    attempt_no    INTEGER NOT NULL CHECK (attempt_no > 0),
    protocol      VARCHAR(32) NOT NULL,
    payload       JSONB NOT NULL DEFAULT '{}'::jsonb,
    status        VARCHAR(32) NOT NULL
        CHECK (status IN ('sent', 'failed', 'timeout')),
    sent_at       TIMESTAMPTZ,
    error_message TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_command_attempts_command_attempt UNIQUE (tenant_id, command_id, attempt_no)
);

CREATE INDEX IF NOT EXISTS idx_command_attempts_command
    ON command_attempts (tenant_id, command_id, attempt_no);

CREATE TABLE IF NOT EXISTS command_responses (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    command_id    UUID NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
    attempt_id    UUID REFERENCES command_attempts(id) ON DELETE SET NULL,
    response_type VARCHAR(32) NOT NULL
        CHECK (response_type IN ('ack', 'result', 'error')),
    payload       JSONB NOT NULL DEFAULT '{}'::jsonb,
    received_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_command_responses_command_received
    ON command_responses (tenant_id, command_id, received_at);
CREATE INDEX IF NOT EXISTS idx_command_responses_attempt
    ON command_responses (tenant_id, attempt_id)
    WHERE attempt_id IS NOT NULL;

ALTER TABLE events
    ADD CONSTRAINT fk_events_driver
    FOREIGN KEY (driver_id) REFERENCES drivers(id) ON DELETE SET NULL;

ALTER TABLE alerts
    ADD CONSTRAINT fk_alerts_driver
    FOREIGN KEY (driver_id) REFERENCES drivers(id) ON DELETE SET NULL;

INSERT INTO geofences (
    id,
    tenant_id,
    org_id,
    name,
    type,
    geometry,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    legacy.id,
    tenant.id,
    root_org.id,
    legacy.name,
    CASE
        WHEN GeometryType(legacy.geometry) IN ('POLYGON', 'MULTIPOLYGON') THEN 'polygon'
        WHEN GeometryType(legacy.geometry) IN ('LINESTRING', 'MULTILINESTRING') THEN 'polyline'
        ELSE 'polygon'
    END,
    ST_SetSRID(legacy.geometry, 4326),
    'active',
    jsonb_build_object(
        'legacy_table', 'legacy_geofences',
        'legacy_id', legacy.id,
        'legacy_tenant_id', legacy.tenant_id
    ),
    legacy.created_at,
    legacy.updated_at
FROM legacy_geofences legacy
JOIN tenants tenant ON tenant.slug = legacy.tenant_id
LEFT JOIN organizations root_org
  ON root_org.tenant_id = tenant.id
 AND root_org.code = 'root'
ON CONFLICT (id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    org_id = EXCLUDED.org_id,
    name = EXCLUDED.name,
    type = EXCLUDED.type,
    geometry = EXCLUDED.geometry,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = EXCLUDED.updated_at;

INSERT INTO geofence_scopes (
    tenant_id,
    geofence_id,
    scope_type,
    scope_id,
    include_descendants
)
SELECT
    geofence.tenant_id,
    geofence.id,
    'organization',
    geofence.org_id,
    TRUE
FROM geofences geofence
WHERE geofence.org_id IS NOT NULL
  AND geofence.metadata ->> 'legacy_table' = 'legacy_geofences'
ON CONFLICT (tenant_id, geofence_id, scope_type, scope_id) DO NOTHING;
