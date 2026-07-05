CREATE TABLE IF NOT EXISTS unknown_devices (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_hint         UUID REFERENCES tenants(id) ON DELETE SET NULL,
    protocol            VARCHAR(32) NOT NULL,
    identity_type       VARCHAR(32) NOT NULL
        CHECK (identity_type IN ('imei', 'terminal_id', 'phone', 'iccid', 'msisdn', 'client_id', 'vendor_device_id', 'unknown')),
    raw_value           VARCHAR(255) NOT NULL,
    normalized_value    VARCHAR(255) NOT NULL,
    first_seen_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    seen_count          BIGINT NOT NULL DEFAULT 1 CHECK (seen_count >= 0),
    status              VARCHAR(32) NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'ignored', 'claimed', 'blocked')),
    claimed_device_id   UUID REFERENCES devices(id) ON DELETE SET NULL,
    claimed_identity_id UUID REFERENCES device_identities(id) ON DELETE SET NULL,
    claimed_by          UUID REFERENCES accounts(id) ON DELETE SET NULL,
    claimed_at          TIMESTAMPTZ,
    metadata            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT unknown_devices_seen_time_check
        CHECK (last_seen_at >= first_seen_at),
    CONSTRAINT unknown_devices_claim_check
        CHECK (
            status <> 'claimed'
            OR (claimed_device_id IS NOT NULL AND claimed_at IS NOT NULL)
        )
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_unknown_devices_tenant_identity
    ON unknown_devices (tenant_hint, protocol, identity_type, normalized_value)
    WHERE tenant_hint IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_unknown_devices_global_identity
    ON unknown_devices (protocol, identity_type, normalized_value)
    WHERE tenant_hint IS NULL;
CREATE INDEX IF NOT EXISTS idx_unknown_devices_lookup
    ON unknown_devices (protocol, identity_type, normalized_value);
CREATE INDEX IF NOT EXISTS idx_unknown_devices_tenant_status_seen
    ON unknown_devices (tenant_hint, status, last_seen_at DESC);
CREATE INDEX IF NOT EXISTS idx_unknown_devices_claimed_device
    ON unknown_devices (claimed_device_id)
    WHERE claimed_device_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS unknown_device_observations (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    unknown_device_id UUID NOT NULL REFERENCES unknown_devices(id) ON DELETE CASCADE,
    received_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    remote_addr       INET,
    gateway_id        VARCHAR(64),
    sample_payload    JSONB NOT NULL DEFAULT '{}'::jsonb,
    raw_message_id    UUID REFERENCES telemetry_raw_messages(id) ON DELETE SET NULL,
    metadata          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_unknown_device_observations_device_received
    ON unknown_device_observations (unknown_device_id, received_at DESC);
CREATE INDEX IF NOT EXISTS idx_unknown_device_observations_raw_message
    ON unknown_device_observations (raw_message_id)
    WHERE raw_message_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_unknown_device_observations_gateway_received
    ON unknown_device_observations (gateway_id, received_at DESC)
    WHERE gateway_id IS NOT NULL;

CREATE OR REPLACE VIEW unknown_device_summary AS
SELECT
    unknown.id,
    unknown.tenant_hint,
    tenant.slug AS tenant_hint_slug,
    unknown.protocol,
    unknown.identity_type,
    unknown.raw_value,
    unknown.normalized_value,
    unknown.first_seen_at,
    unknown.last_seen_at,
    unknown.seen_count,
    unknown.status,
    unknown.claimed_device_id,
    unknown.claimed_identity_id,
    unknown.claimed_by,
    unknown.claimed_at,
    latest_observation.id AS latest_observation_id,
    latest_observation.received_at AS latest_observation_at,
    latest_observation.gateway_id AS latest_gateway_id,
    latest_observation.remote_addr AS latest_remote_addr
FROM unknown_devices unknown
LEFT JOIN tenants tenant ON tenant.id = unknown.tenant_hint
LEFT JOIN LATERAL (
    SELECT observation.id, observation.received_at, observation.gateway_id, observation.remote_addr
    FROM unknown_device_observations observation
    WHERE observation.unknown_device_id = unknown.id
    ORDER BY observation.received_at DESC
    LIMIT 1
) latest_observation ON TRUE;
