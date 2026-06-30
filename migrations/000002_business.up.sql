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
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS roles (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(64) NOT NULL,
    tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS permissions (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(128) UNIQUE NOT NULL,
    description VARCHAR(255),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       UUID REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS geofences (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(128) NOT NULL,
    geometry   geometry NOT NULL,
    tenant_id  VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS alerts (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id      VARCHAR(64) NOT NULL,
    type           VARCHAR(32) NOT NULL,
    severity       VARCHAR(16) NOT NULL DEFAULT 'warning',
    detail         TEXT,
    ts             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged   BOOLEAN NOT NULL DEFAULT FALSE,
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMPTZ,
    tenant_id      VARCHAR(64) NOT NULL DEFAULT 'default',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_alerts_device_id   ON alerts (device_id);
CREATE INDEX IF NOT EXISTS idx_alerts_tenant_id   ON alerts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_alerts_ts          ON alerts (ts);
CREATE INDEX IF NOT EXISTS idx_alerts_acknowledged ON alerts (acknowledged);

CREATE INDEX IF NOT EXISTS idx_devices_tenant_id ON devices (tenant_id);
CREATE INDEX IF NOT EXISTS idx_devices_imei      ON devices (imei);

CREATE INDEX IF NOT EXISTS idx_vehicles_tenant_id ON vehicles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_fleet_id  ON vehicles (fleet_id);

CREATE INDEX IF NOT EXISTS idx_geofences_tenant_id ON geofences (tenant_id);
