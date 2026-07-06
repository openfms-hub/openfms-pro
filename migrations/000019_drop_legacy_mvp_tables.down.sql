-- Development-only rollback shell.
--
-- This migration intentionally does not restore dropped legacy MVP data.
-- It only recreates empty compatibility tables so older local experiments can
-- be replayed manually if needed.

DROP INDEX IF EXISTS uq_roles_tenant_uuid_code;
DROP INDEX IF EXISTS idx_roles_tenant_uuid;

ALTER TABLE roles
    ADD COLUMN IF NOT EXISTS tenant_id VARCHAR(64);

UPDATE roles role
SET tenant_id = COALESCE(tenant.slug, 'default')
FROM tenants tenant
WHERE role.tenant_uuid = tenant.id
  AND role.tenant_id IS NULL;

UPDATE roles
SET tenant_id = 'default'
WHERE tenant_id IS NULL;

ALTER TABLE roles
    ALTER COLUMN tenant_id SET DEFAULT 'default';

CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid_code
    ON roles (tenant_uuid, code);

CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid
    ON roles (tenant_uuid);

CREATE TABLE IF NOT EXISTS devices (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    imei       VARCHAR(32) UNIQUE NOT NULL,
    phone      VARCHAR(20),
    protocol   VARCHAR(32) NOT NULL DEFAULT 'jtt808',
    name       VARCHAR(128),
    status     VARCHAR(16) NOT NULL DEFAULT 'offline',
    tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fleets (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(128) NOT NULL,
    description TEXT,
    tenant_id   VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS vehicles (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id  UUID REFERENCES devices(id) ON DELETE SET NULL,
    plate      VARCHAR(32),
    model      VARCHAR(128),
    fleet_id   UUID REFERENCES fleets(id) ON DELETE SET NULL,
    tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username      VARCHAR(64) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email         VARCHAR(255),
    display_name  VARCHAR(128),
    tenant_id     VARCHAR(64) NOT NULL DEFAULT 'default',
    tenant_uuid   UUID REFERENCES tenants(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS telemetry (
    device_id    VARCHAR(64) NOT NULL,
    ts           TIMESTAMPTZ NOT NULL,
    lat          DOUBLE PRECISION NOT NULL,
    lng          DOUBLE PRECISION NOT NULL,
    speed        DOUBLE PRECISION,
    heading      DOUBLE PRECISION,
    altitude     DOUBLE PRECISION,
    ignition     BOOLEAN,
    odometer     DOUBLE PRECISION,
    fuel_level   DOUBLE PRECISION,
    temperature  DOUBLE PRECISION,
    satellites   INTEGER,
    alarms       TEXT[],
    raw_protocol VARCHAR(32),
    tenant_id    VARCHAR(64) NOT NULL DEFAULT 'default'
);

SELECT create_hypertable('telemetry', 'ts', if_not_exists => TRUE);

CREATE TABLE IF NOT EXISTS legacy_devices (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    imei       VARCHAR(32) UNIQUE NOT NULL,
    phone      VARCHAR(20),
    protocol   VARCHAR(32) NOT NULL DEFAULT 'jtt808',
    name       VARCHAR(128),
    status     VARCHAR(16) NOT NULL DEFAULT 'offline',
    tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS legacy_alerts (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id       VARCHAR(64) NOT NULL,
    type            VARCHAR(32) NOT NULL,
    severity        VARCHAR(16) NOT NULL DEFAULT 'warning',
    detail          TEXT,
    ts              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged    BOOLEAN NOT NULL DEFAULT FALSE,
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMPTZ,
    tenant_id       VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS legacy_geofences (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(128) NOT NULL,
    geometry   geometry NOT NULL,
    tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
