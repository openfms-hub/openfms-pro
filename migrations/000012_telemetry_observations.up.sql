CREATE TABLE IF NOT EXISTS telemetry_raw_messages (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID REFERENCES tenants(id) ON DELETE SET NULL,
    device_id            UUID REFERENCES devices(id) ON DELETE SET NULL,
    identity_id          UUID REFERENCES device_identities(id) ON DELETE SET NULL,
    protocol             VARCHAR(32) NOT NULL,
    observed_device_id   VARCHAR(255),
    received_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    payload_uri          TEXT,
    payload_hash         VARCHAR(128),
    payload_size_bytes   BIGINT CHECK (payload_size_bytes IS NULL OR payload_size_bytes >= 0),
    payload_content_type VARCHAR(128),
    payload_inline_bytes BYTEA,
    payload_json         JSONB,
    parse_status         VARCHAR(32) NOT NULL DEFAULT 'parsed'
        CHECK (parse_status IN ('parsed', 'failed', 'ignored')),
    error_message        TEXT,
    metadata             JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_telemetry_raw_messages_tenant_device_received
    ON telemetry_raw_messages (tenant_id, device_id, received_at DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_raw_messages_protocol_observed_received
    ON telemetry_raw_messages (protocol, observed_device_id, received_at DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_raw_messages_parse_status_received
    ON telemetry_raw_messages (parse_status, received_at DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_raw_messages_payload_hash
    ON telemetry_raw_messages (payload_hash);

CREATE TABLE IF NOT EXISTS telemetry_observations (
    tenant_id            UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id               UUID REFERENCES organizations(id) ON DELETE SET NULL,
    asset_id             UUID REFERENCES assets(id) ON DELETE SET NULL,
    device_id            UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    identity_id          UUID REFERENCES device_identities(id) ON DELETE SET NULL,
    asset_type           VARCHAR(64),
    device_type          VARCHAR(32),
    protocol             VARCHAR(32) NOT NULL,
    observed_device_id   VARCHAR(255) NOT NULL,
    ts                   TIMESTAMPTZ NOT NULL,
    received_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ingest_seq           INTEGER NOT NULL DEFAULT 0 CHECK (ingest_seq >= 0),
    observation_id       UUID NOT NULL DEFAULT gen_random_uuid(),
    position             geometry(Point, 4326),
    coord_system         VARCHAR(16) NOT NULL DEFAULT 'wgs84',
    display_position     geometry(Point, 4326),
    display_coord_system VARCHAR(16),
    lat                  DOUBLE PRECISION,
    lng                  DOUBLE PRECISION,
    altitude             DOUBLE PRECISION,
    speed                DOUBLE PRECISION,
    heading              DOUBLE PRECISION,
    accuracy             DOUBLE PRECISION,
    satellites           INTEGER,
    ignition             BOOLEAN,
    odometer             DOUBLE PRECISION,
    fuel_level           DOUBLE PRECISION,
    battery_level        DOUBLE PRECISION,
    sensor_payload       JSONB NOT NULL DEFAULT '{}'::jsonb,
    quality              JSONB NOT NULL DEFAULT '{}'::jsonb,
    raw_message_id       UUID REFERENCES telemetry_raw_messages(id) ON DELETE SET NULL
);

SELECT create_hypertable(
    'telemetry_observations',
    'ts',
    chunk_time_interval => INTERVAL '1 day',
    if_not_exists => TRUE
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_telemetry_observations_device_ts_seq
    ON telemetry_observations (tenant_id, device_id, ts, ingest_seq);
CREATE UNIQUE INDEX IF NOT EXISTS uq_telemetry_observations_observation_ref
    ON telemetry_observations (tenant_id, observation_id, ts);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_asset_ts
    ON telemetry_observations (tenant_id, asset_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_device_ts
    ON telemetry_observations (tenant_id, device_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_org_ts
    ON telemetry_observations (tenant_id, org_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_asset_type_ts
    ON telemetry_observations (tenant_id, asset_type, ts DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_device_type_ts
    ON telemetry_observations (tenant_id, device_type, ts DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_position
    ON telemetry_observations USING GIST (position);
CREATE INDEX IF NOT EXISTS idx_telemetry_observations_display_position
    ON telemetry_observations USING GIST (display_position);

WITH legacy_observations AS (
    SELECT
        tenant.id AS tenant_id,
        asset_context.org_id,
        asset_context.asset_id,
        device.id AS device_id,
        identity.id AS identity_id,
        asset_type.code AS asset_type,
        device_model.device_type,
        COALESCE(device.protocol_hint, NULLIF(TRIM(tel.raw_protocol), ''), 'unknown') AS protocol,
        tel.device_id AS observed_device_id,
        tel.ts,
        NOW() AS received_at,
        ROW_NUMBER() OVER (
            PARTITION BY tenant.id, device.id, tel.ts
            ORDER BY tel.ts, tel.device_id
        ) - 1 AS ingest_seq,
        ST_SetSRID(ST_MakePoint(tel.lng, tel.lat), 4326) AS position,
        'wgs84' AS coord_system,
        tel.lat,
        tel.lng,
        tel.altitude,
        tel.speed,
        tel.heading,
        tel.satellites,
        tel.ignition,
        tel.odometer,
        tel.fuel_level,
        jsonb_strip_nulls(jsonb_build_object(
            'temperature', tel.temperature,
            'alarms', tel.alarms,
            'legacy_raw_protocol', tel.raw_protocol
        )) AS sensor_payload,
        jsonb_strip_nulls(jsonb_build_object(
            'source', 'legacy_telemetry',
            'valid', TRUE,
            'satellites', tel.satellites
        )) AS quality
    FROM telemetry tel
    JOIN tenants tenant ON tenant.slug = tel.tenant_id
    JOIN legacy_devices legacy_device
      ON legacy_device.tenant_id = tel.tenant_id
     AND legacy_device.imei = tel.device_id
    JOIN devices device
      ON device.id = legacy_device.id
     AND device.tenant_id = tenant.id
    LEFT JOIN device_models device_model ON device_model.id = device.model_id
    LEFT JOIN device_identities identity
      ON identity.tenant_id = tenant.id
     AND identity.device_id = device.id
     AND identity.protocol = device.protocol_hint
     AND identity.identity_type = 'imei'
     AND identity.normalized_value = tel.device_id
    LEFT JOIN LATERAL (
        SELECT
            binding.asset_id,
            asset.org_id,
            asset.asset_type_id
        FROM asset_device_bindings binding
        JOIN assets asset
          ON asset.id = binding.asset_id
         AND asset.tenant_id = binding.tenant_id
        WHERE binding.tenant_id = tenant.id
          AND binding.device_id = device.id
          AND binding.status = 'active'
        ORDER BY
            CASE
                WHEN binding.effective_from <= tel.ts
                 AND (binding.effective_to IS NULL OR binding.effective_to > tel.ts)
                THEN 0
                ELSE 1
            END,
            binding.effective_from DESC
        LIMIT 1
    ) asset_context ON TRUE
    LEFT JOIN asset_types asset_type ON asset_type.id = asset_context.asset_type_id
)
INSERT INTO telemetry_observations (
    tenant_id,
    org_id,
    asset_id,
    device_id,
    identity_id,
    asset_type,
    device_type,
    protocol,
    observed_device_id,
    ts,
    received_at,
    ingest_seq,
    position,
    coord_system,
    lat,
    lng,
    altitude,
    speed,
    heading,
    satellites,
    ignition,
    odometer,
    fuel_level,
    sensor_payload,
    quality
)
SELECT
    tenant_id,
    org_id,
    asset_id,
    device_id,
    identity_id,
    asset_type,
    device_type,
    protocol,
    observed_device_id,
    ts,
    received_at,
    ingest_seq,
    position,
    coord_system,
    lat,
    lng,
    altitude,
    speed,
    heading,
    satellites,
    ignition,
    odometer,
    fuel_level,
    sensor_payload,
    quality
FROM legacy_observations
ON CONFLICT (tenant_id, device_id, ts, ingest_seq) DO UPDATE
SET
    org_id = EXCLUDED.org_id,
    asset_id = EXCLUDED.asset_id,
    identity_id = EXCLUDED.identity_id,
    asset_type = EXCLUDED.asset_type,
    device_type = EXCLUDED.device_type,
    protocol = EXCLUDED.protocol,
    observed_device_id = EXCLUDED.observed_device_id,
    received_at = EXCLUDED.received_at,
    position = EXCLUDED.position,
    coord_system = EXCLUDED.coord_system,
    lat = EXCLUDED.lat,
    lng = EXCLUDED.lng,
    altitude = EXCLUDED.altitude,
    speed = EXCLUDED.speed,
    heading = EXCLUDED.heading,
    satellites = EXCLUDED.satellites,
    ignition = EXCLUDED.ignition,
    odometer = EXCLUDED.odometer,
    fuel_level = EXCLUDED.fuel_level,
    sensor_payload = EXCLUDED.sensor_payload,
    quality = EXCLUDED.quality;
