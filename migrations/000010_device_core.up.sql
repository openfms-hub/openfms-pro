DO $$
BEGIN
    IF to_regclass('public.legacy_devices') IS NULL
       AND to_regclass('public.devices') IS NOT NULL
       AND EXISTS (
           SELECT 1
           FROM information_schema.columns
           WHERE table_schema = 'public'
             AND table_name = 'devices'
             AND column_name = 'imei'
       )
    THEN
        ALTER TABLE devices RENAME TO legacy_devices;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS device_vendors (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code       VARCHAR(64) NOT NULL UNIQUE,
    name       VARCHAR(128) NOT NULL,
    website    TEXT,
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO device_vendors (code, name, metadata)
VALUES
    ('demo', 'Demo Devices', jsonb_build_object('source', 'device_core_seed')),
    ('teltonika', 'Teltonika', '{}'::jsonb),
    ('custom', 'Custom', '{}'::jsonb)
ON CONFLICT (code) DO UPDATE
SET
    name = EXCLUDED.name,
    metadata = device_vendors.metadata || EXCLUDED.metadata,
    updated_at = NOW();

CREATE TABLE IF NOT EXISTS device_models (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id           UUID NOT NULL REFERENCES device_vendors(id) ON DELETE CASCADE,
    model_code          VARCHAR(64) NOT NULL,
    name                VARCHAR(128) NOT NULL,
    device_type         VARCHAR(32) NOT NULL
        CHECK (device_type IN ('gps_tracker', 'mdvr', 'dashcam', 'obd', 'sensor', 'mobile_app')),
    supported_protocols JSONB NOT NULL DEFAULT '[]'::jsonb,
    capabilities        JSONB NOT NULL DEFAULT '{}'::jsonb,
    status              VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    metadata            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_device_models_vendor_code UNIQUE (vendor_id, model_code)
);

CREATE INDEX IF NOT EXISTS idx_device_models_device_type ON device_models (device_type);
CREATE INDEX IF NOT EXISTS idx_device_models_status ON device_models (status);

INSERT INTO device_models (
    vendor_id,
    model_code,
    name,
    device_type,
    supported_protocols,
    capabilities,
    metadata
)
SELECT
    v.id,
    model.model_code,
    model.name,
    model.device_type,
    model.supported_protocols,
    model.capabilities,
    jsonb_build_object('source', 'device_core_seed')
FROM (
    VALUES
        (
            'demo',
            'demo-jtt808-tracker',
            'Demo JT/T 808 Tracker',
            'gps_tracker',
            '["jtt808"]'::jsonb,
            '{"positioning":["gps","beidou"],"commands":["position_query","reboot"],"telemetry_fields":["lat","lng","speed","heading","ignition","odometer"]}'::jsonb
        ),
        (
            'teltonika',
            'demo-teltonika-fmb',
            'Demo Teltonika FMB Tracker',
            'gps_tracker',
            '["teltonika_fmb"]'::jsonb,
            '{"positioning":["gps"],"commands":["position_query"],"telemetry_fields":["lat","lng","speed","heading","ignition","odometer"]}'::jsonb
        ),
        (
            'demo',
            'demo-mdvr',
            'Demo MDVR',
            'mdvr',
            '["jtt808","jtt1078"]'::jsonb,
            '{"positioning":["gps","beidou"],"media":{"video":true,"channels":4,"audio":true},"sensors":["fuel","door"],"algorithms":["adas","dms"],"commands":["position_query","take_photo","start_video_stream","stop_video_stream","reboot"]}'::jsonb
        )
) AS model(vendor_code, model_code, name, device_type, supported_protocols, capabilities)
JOIN device_vendors v ON v.code = model.vendor_code
ON CONFLICT (vendor_id, model_code) DO UPDATE
SET
    name = EXCLUDED.name,
    device_type = EXCLUDED.device_type,
    supported_protocols = EXCLUDED.supported_protocols,
    capabilities = EXCLUDED.capabilities,
    updated_at = NOW();

CREATE TABLE IF NOT EXISTS devices (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id           UUID REFERENCES organizations(id) ON DELETE SET NULL,
    vendor_id        UUID REFERENCES device_vendors(id) ON DELETE SET NULL,
    model_id         UUID REFERENCES device_models(id) ON DELETE SET NULL,
    name             VARCHAR(128),
    serial_no        VARCHAR(128),
    protocol_hint    VARCHAR(32),
    status           VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'suspended', 'retired')),
    lifecycle_status VARCHAR(32) NOT NULL DEFAULT 'installed'
        CHECK (lifecycle_status IN ('inventory', 'installed', 'repair', 'lost', 'retired')),
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_devices_tenant_serial
    ON devices (tenant_id, serial_no)
    WHERE serial_no IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_devices_target_tenant_org ON devices (tenant_id, org_id);
CREATE INDEX IF NOT EXISTS idx_devices_target_tenant_model ON devices (tenant_id, model_id);
CREATE INDEX IF NOT EXISTS idx_devices_target_tenant_status ON devices (tenant_id, status, lifecycle_status);
CREATE INDEX IF NOT EXISTS idx_devices_target_tenant_protocol ON devices (tenant_id, protocol_hint);

INSERT INTO devices (
    id,
    tenant_id,
    org_id,
    vendor_id,
    model_id,
    name,
    serial_no,
    protocol_hint,
    status,
    lifecycle_status,
    metadata,
    created_at,
    updated_at
)
SELECT
    ld.id,
    t.id,
    asset_org.org_id,
    model_vendor.id,
    model.id,
    ld.name,
    NULLIF(TRIM(ld.imei), ''),
    protocol_map.protocol_code,
    'active',
    'installed',
    jsonb_build_object(
        'legacy_table', 'legacy_devices',
        'legacy_id', ld.id,
        'legacy_imei', ld.imei,
        'legacy_phone', ld.phone,
        'legacy_protocol', ld.protocol,
        'legacy_status', ld.status,
        'legacy_tenant_id', ld.tenant_id
    ),
    ld.created_at,
    ld.updated_at
FROM legacy_devices ld
JOIN tenants t ON t.slug = ld.tenant_id
CROSS JOIN LATERAL (
    SELECT CASE
        WHEN ld.protocol = 'teltonika' THEN 'teltonika_fmb'
        WHEN ld.protocol IS NULL OR TRIM(ld.protocol) = '' THEN 'jtt808'
        ELSE ld.protocol
    END AS protocol_code
) protocol_map
JOIN device_models model ON model.model_code = CASE
    WHEN protocol_map.protocol_code = 'teltonika_fmb' THEN 'demo-teltonika-fmb'
    ELSE 'demo-jtt808-tracker'
END
JOIN device_vendors model_vendor ON model_vendor.id = model.vendor_id
LEFT JOIN LATERAL (
    SELECT a.org_id
    FROM vehicles v
    JOIN assets a ON a.id = v.id AND a.tenant_id = t.id
    WHERE v.device_id = ld.id
    ORDER BY v.updated_at DESC
    LIMIT 1
) asset_org ON TRUE
ON CONFLICT (id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    org_id = EXCLUDED.org_id,
    vendor_id = EXCLUDED.vendor_id,
    model_id = EXCLUDED.model_id,
    name = EXCLUDED.name,
    serial_no = EXCLUDED.serial_no,
    protocol_hint = EXCLUDED.protocol_hint,
    status = EXCLUDED.status,
    lifecycle_status = EXCLUDED.lifecycle_status,
    metadata = EXCLUDED.metadata,
    updated_at = EXCLUDED.updated_at;

CREATE TABLE IF NOT EXISTS device_identities (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID REFERENCES tenants(id) ON DELETE CASCADE,
    device_id        UUID REFERENCES devices(id) ON DELETE CASCADE,
    protocol         VARCHAR(32) NOT NULL,
    identity_type    VARCHAR(32) NOT NULL
        CHECK (identity_type IN ('imei', 'terminal_id', 'phone', 'iccid', 'msisdn', 'client_id', 'vendor_device_id')),
    raw_value        VARCHAR(255) NOT NULL,
    normalized_value VARCHAR(255) NOT NULL,
    status           VARCHAR(32) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('unknown', 'pending', 'verified', 'released', 'blocked')),
    first_seen_at    TIMESTAMPTZ,
    last_seen_at     TIMESTAMPTZ,
    verified_at      TIMESTAMPTZ,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_device_identities_tenant_identity
    ON device_identities (tenant_id, protocol, identity_type, normalized_value)
    WHERE tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_device_identities_lookup
    ON device_identities (protocol, identity_type, normalized_value);
CREATE INDEX IF NOT EXISTS idx_device_identities_tenant_device
    ON device_identities (tenant_id, device_id);
CREATE INDEX IF NOT EXISTS idx_device_identities_tenant_status_seen
    ON device_identities (tenant_id, status, last_seen_at DESC);

INSERT INTO device_identities (
    tenant_id,
    device_id,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    status,
    first_seen_at,
    last_seen_at,
    verified_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    d.tenant_id,
    d.id,
    d.protocol_hint,
    'imei',
    TRIM(ld.imei),
    TRIM(ld.imei),
    'verified',
    ld.created_at,
    ld.updated_at,
    NOW(),
    jsonb_build_object('legacy_table', 'legacy_devices', 'legacy_field', 'imei'),
    ld.created_at,
    ld.updated_at
FROM legacy_devices ld
JOIN devices d ON d.id = ld.id
WHERE NULLIF(TRIM(ld.imei), '') IS NOT NULL
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE
SET
    device_id = EXCLUDED.device_id,
    status = 'verified',
    last_seen_at = EXCLUDED.last_seen_at,
    verified_at = COALESCE(device_identities.verified_at, EXCLUDED.verified_at),
    updated_at = EXCLUDED.updated_at;

INSERT INTO device_identities (
    tenant_id,
    device_id,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    status,
    first_seen_at,
    last_seen_at,
    verified_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    d.tenant_id,
    d.id,
    d.protocol_hint,
    'phone',
    TRIM(ld.phone),
    CASE
        WHEN LENGTH(TRIM(ld.phone)) > 1 THEN LTRIM(TRIM(ld.phone), '0')
        ELSE TRIM(ld.phone)
    END,
    'verified',
    ld.created_at,
    ld.updated_at,
    NOW(),
    jsonb_build_object('legacy_table', 'legacy_devices', 'legacy_field', 'phone'),
    ld.created_at,
    ld.updated_at
FROM legacy_devices ld
JOIN devices d ON d.id = ld.id
WHERE NULLIF(TRIM(ld.phone), '') IS NOT NULL
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE
SET
    device_id = EXCLUDED.device_id,
    status = 'verified',
    last_seen_at = EXCLUDED.last_seen_at,
    verified_at = COALESCE(device_identities.verified_at, EXCLUDED.verified_at),
    updated_at = EXCLUDED.updated_at;

INSERT INTO device_identities (
    tenant_id,
    device_id,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    status,
    first_seen_at,
    last_seen_at,
    verified_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    d.tenant_id,
    d.id,
    d.protocol_hint,
    'terminal_id',
    TRIM(ld.phone),
    TRIM(ld.phone),
    'verified',
    ld.created_at,
    ld.updated_at,
    NOW(),
    jsonb_build_object('legacy_table', 'legacy_devices', 'legacy_field', 'phone', 'note', 'JT/T terminal id preserves leading zeroes'),
    ld.created_at,
    ld.updated_at
FROM legacy_devices ld
JOIN devices d ON d.id = ld.id
WHERE d.protocol_hint IN ('jtt808', 'jtt1078')
  AND NULLIF(TRIM(ld.phone), '') IS NOT NULL
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE
SET
    device_id = EXCLUDED.device_id,
    status = 'verified',
    last_seen_at = EXCLUDED.last_seen_at,
    verified_at = COALESCE(device_identities.verified_at, EXCLUDED.verified_at),
    updated_at = EXCLUDED.updated_at;

CREATE TABLE IF NOT EXISTS device_capabilities (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    device_id       UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    capability_code VARCHAR(64) NOT NULL,
    enabled         BOOLEAN NOT NULL DEFAULT TRUE,
    source          VARCHAR(32) NOT NULL
        CHECK (source IN ('model', 'manual', 'detected', 'license')),
    config          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_device_capabilities_device_code UNIQUE (tenant_id, device_id, capability_code)
);

INSERT INTO device_capabilities (tenant_id, device_id, capability_code, enabled, source, config)
SELECT tenant_id, id, 'gps', TRUE, 'model', '{}'::jsonb FROM devices
ON CONFLICT (tenant_id, device_id, capability_code) DO NOTHING;

INSERT INTO device_capabilities (tenant_id, device_id, capability_code, enabled, source, config)
SELECT tenant_id, id, 'beidou', TRUE, 'model', '{}'::jsonb
FROM devices
WHERE protocol_hint = 'jtt808'
ON CONFLICT (tenant_id, device_id, capability_code) DO NOTHING;

CREATE TABLE IF NOT EXISTS device_components (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    device_id      UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    component_type VARCHAR(32) NOT NULL
        CHECK (component_type IN ('media_channel', 'io_channel', 'sensor_channel', 'can_channel', 'algorithm')),
    channel_no     VARCHAR(32) NOT NULL,
    name           VARCHAR(128),
    semantic_type  VARCHAR(64) NOT NULL,
    bus_type       VARCHAR(32),
    direction      VARCHAR(16) CHECK (direction IS NULL OR direction IN ('input', 'output')),
    unit           VARCHAR(32),
    calibration    JSONB NOT NULL DEFAULT '{}'::jsonb,
    status         VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'faulty')),
    metadata       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_device_components_channel UNIQUE (tenant_id, device_id, component_type, channel_no)
);

CREATE INDEX IF NOT EXISTS idx_device_components_semantic ON device_components (tenant_id, device_id, semantic_type);
CREATE INDEX IF NOT EXISTS idx_device_components_status ON device_components (tenant_id, status);

CREATE TABLE IF NOT EXISTS device_sessions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID REFERENCES tenants(id) ON DELETE SET NULL,
    device_id         UUID REFERENCES devices(id) ON DELETE SET NULL,
    identity_id       UUID REFERENCES device_identities(id) ON DELETE SET NULL,
    protocol          VARCHAR(32) NOT NULL,
    gateway_id        VARCHAR(64),
    remote_addr       INET,
    connected_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    disconnected_at   TIMESTAMPTZ,
    disconnect_reason TEXT,
    last_heartbeat_at TIMESTAMPTZ,
    metadata          JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_device_sessions_tenant_device_connected
    ON device_sessions (tenant_id, device_id, connected_at DESC);
CREATE INDEX IF NOT EXISTS idx_device_sessions_protocol_connected
    ON device_sessions (protocol, connected_at DESC);
CREATE INDEX IF NOT EXISTS idx_device_sessions_identity_connected
    ON device_sessions (identity_id, connected_at DESC);

CREATE TABLE IF NOT EXISTS sims (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    iccid      VARCHAR(32) NOT NULL,
    msisdn     VARCHAR(32),
    operator   VARCHAR(64),
    status     VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'suspended', 'cancelled')),
    data_plan  JSONB NOT NULL DEFAULT '{}'::jsonb,
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_sims_tenant_iccid ON sims (tenant_id, iccid);
CREATE UNIQUE INDEX IF NOT EXISTS uq_sims_tenant_msisdn
    ON sims (tenant_id, msisdn)
    WHERE msisdn IS NOT NULL;

CREATE TABLE IF NOT EXISTS device_sim_bindings (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sim_id         UUID NOT NULL REFERENCES sims(id) ON DELETE CASCADE,
    device_id      UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    status         VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'ended', 'cancelled')),
    effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to   TIMESTAMPTZ,
    metadata       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT device_sim_bindings_time_check
        CHECK (effective_to IS NULL OR effective_to > effective_from)
);

CREATE INDEX IF NOT EXISTS idx_device_sim_bindings_device
    ON device_sim_bindings (tenant_id, device_id, effective_to);
CREATE INDEX IF NOT EXISTS idx_device_sim_bindings_sim
    ON device_sim_bindings (tenant_id, sim_id, effective_to);
