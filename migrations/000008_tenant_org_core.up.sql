CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS tenants (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug             VARCHAR(64) NOT NULL UNIQUE,
    name             VARCHAR(128) NOT NULL,
    status           VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'suspended', 'archived')),
    default_locale   VARCHAR(16) NOT NULL DEFAULT 'zh-CN',
    default_timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Shanghai',
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO tenants (slug, name, status)
VALUES ('default', 'OpenFMS Demo', 'active')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO tenants (slug, name, status)
SELECT DISTINCT slug, INITCAP(REPLACE(slug, '-', ' ')), 'active'
FROM (
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM users
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM roles
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM devices
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM fleets
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM vehicles
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM geofences
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM alerts
    UNION
    SELECT NULLIF(TRIM(tenant_id), '') AS slug FROM telemetry
) tenant_slugs
WHERE slug IS NOT NULL
ON CONFLICT (slug) DO NOTHING;

CREATE TABLE IF NOT EXISTS organizations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    parent_id  UUID REFERENCES organizations(id) ON DELETE SET NULL,
    name       VARCHAR(128) NOT NULL,
    code       VARCHAR(64) NOT NULL,
    type       VARCHAR(32) NOT NULL
        CHECK (type IN ('company', 'department', 'fleet', 'project', 'region')),
    status     VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'archived')),
    path       TEXT NOT NULL,
    depth      INTEGER NOT NULL DEFAULT 0 CHECK (depth >= 0),
    sort_order INTEGER NOT NULL DEFAULT 0,
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_organizations_tenant_code UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_organizations_tenant_parent ON organizations (tenant_id, parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_tenant_path ON organizations (tenant_id, path);
CREATE INDEX IF NOT EXISTS idx_organizations_tenant_type ON organizations (tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_organizations_tenant_status ON organizations (tenant_id, status);

INSERT INTO organizations (tenant_id, name, code, type, status, path, depth, sort_order, metadata)
SELECT
    t.id,
    t.name,
    'root',
    'company',
    'active',
    '/root',
    0,
    0,
    jsonb_build_object('source', 'tenant_org_core_seed')
FROM tenants t
ON CONFLICT (tenant_id, code) DO NOTHING;

INSERT INTO organizations (
    id,
    tenant_id,
    parent_id,
    name,
    code,
    type,
    status,
    path,
    depth,
    sort_order,
    metadata,
    created_at,
    updated_at
)
SELECT
    f.id,
    t.id,
    root_org.id,
    f.name,
    'fleet-' || REPLACE(f.id::text, '-', ''),
    'fleet',
    'active',
    '/root/fleet-' || REPLACE(f.id::text, '-', ''),
    1,
    0,
    jsonb_build_object(
        'legacy_table', 'fleets',
        'legacy_id', f.id,
        'description', f.description
    ),
    f.created_at,
    f.updated_at
FROM fleets f
JOIN tenants t ON t.slug = f.tenant_id
JOIN organizations root_org ON root_org.tenant_id = t.id AND root_org.code = 'root'
ON CONFLICT (tenant_id, code) DO NOTHING;

ALTER TABLE users ADD COLUMN IF NOT EXISTS tenant_uuid UUID REFERENCES tenants(id);
UPDATE users u
SET tenant_uuid = t.id
FROM tenants t
WHERE t.slug = u.tenant_id
  AND u.tenant_uuid IS NULL;

ALTER TABLE roles ADD COLUMN IF NOT EXISTS code VARCHAR(64);
ALTER TABLE roles ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE roles ADD COLUMN IF NOT EXISTS is_system BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE roles ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE roles ADD COLUMN IF NOT EXISTS tenant_uuid UUID REFERENCES tenants(id);

UPDATE roles r
SET
    code = COALESCE(r.code, r.name),
    tenant_uuid = COALESCE(r.tenant_uuid, t.id),
    updated_at = COALESCE(r.updated_at, NOW())
FROM tenants t
WHERE t.slug = r.tenant_id;

CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid_code ON roles (tenant_uuid, code);
CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid ON roles (tenant_uuid);

ALTER TABLE permissions ADD COLUMN IF NOT EXISTS code VARCHAR(128);
ALTER TABLE permissions ADD COLUMN IF NOT EXISTS module VARCHAR(64);

UPDATE permissions
SET
    code = COALESCE(code, name),
    module = COALESCE(module, SPLIT_PART(name, ':', 1));

CREATE UNIQUE INDEX IF NOT EXISTS uq_permissions_code ON permissions (code) WHERE code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions (module);

INSERT INTO permissions (name, description, code, module)
VALUES
    ('tenant:read', 'Read tenant settings', 'tenant:read', 'tenant'),
    ('organization:read', 'Read organizations', 'organization:read', 'organization'),
    ('organization:write', 'Write organizations', 'organization:write', 'organization'),
    ('asset:read', 'Read assets', 'asset:read', 'asset'),
    ('asset:write', 'Write assets', 'asset:write', 'asset'),
    ('device_identity:read', 'Read device identities', 'device_identity:read', 'device_identity'),
    ('device_identity:write', 'Write device identities', 'device_identity:write', 'device_identity'),
    ('asset_binding:read', 'Read asset device bindings', 'asset_binding:read', 'asset_binding'),
    ('asset_binding:write', 'Write asset device bindings', 'asset_binding:write', 'asset_binding'),
    ('event:read', 'Read events', 'event:read', 'event'),
    ('alert_rule:read', 'Read alert rules', 'alert_rule:read', 'alert_rule'),
    ('alert_rule:write', 'Write alert rules', 'alert_rule:write', 'alert_rule'),
    ('person:read', 'Read persons and drivers', 'person:read', 'person'),
    ('person:write', 'Write persons and drivers', 'person:write', 'person'),
    ('media:read', 'Read media', 'media:read', 'media'),
    ('command:read', 'Read commands', 'command:read', 'command'),
    ('command:write', 'Write commands', 'command:write', 'command'),
    ('unknown_device:read', 'Read unknown devices', 'unknown_device:read', 'unknown_device'),
    ('unknown_device:write', 'Write unknown devices', 'unknown_device:write', 'unknown_device'),
    ('dictionary:read', 'Read dictionaries and settings', 'dictionary:read', 'dictionary'),
    ('dictionary:write', 'Write dictionaries and settings', 'dictionary:write', 'dictionary'),
    ('account:read', 'Read accounts', 'account:read', 'account'),
    ('account:write', 'Write accounts', 'account:write', 'account')
ON CONFLICT (name) DO UPDATE
SET
    code = EXCLUDED.code,
    module = EXCLUDED.module,
    description = COALESCE(permissions.description, EXCLUDED.description);

CREATE TABLE IF NOT EXISTS accounts (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    username      VARCHAR(64) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email         VARCHAR(255),
    phone         VARCHAR(32),
    display_name  VARCHAR(128),
    locale        VARCHAR(16),
    timezone      VARCHAR(64),
    status        VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'disabled', 'locked')),
    last_login_at TIMESTAMPTZ,
    metadata      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_accounts_tenant_username UNIQUE (tenant_id, username)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_accounts_tenant_email
    ON accounts (tenant_id, email)
    WHERE email IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_accounts_tenant_status ON accounts (tenant_id, status);

INSERT INTO accounts (
    id,
    tenant_id,
    username,
    password_hash,
    email,
    display_name,
    locale,
    timezone,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    u.id,
    t.id,
    u.username,
    u.password_hash,
    u.email,
    u.display_name,
    t.default_locale,
    t.default_timezone,
    'active',
    jsonb_build_object('legacy_table', 'users', 'legacy_tenant_id', u.tenant_id),
    u.created_at,
    u.updated_at
FROM users u
JOIN tenants t ON t.slug = u.tenant_id
ON CONFLICT (tenant_id, username) DO UPDATE
SET
    password_hash = EXCLUDED.password_hash,
    email = EXCLUDED.email,
    display_name = EXCLUDED.display_name,
    updated_at = EXCLUDED.updated_at;

CREATE TABLE IF NOT EXISTS account_roles (
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    role_id    UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    scope_type VARCHAR(32) NOT NULL
        CHECK (scope_type IN ('tenant', 'organization', 'asset_group', 'asset', 'device')),
    scope_id   UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_account_roles_scoped
    ON account_roles (tenant_id, account_id, role_id, scope_type, scope_id)
    WHERE scope_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_account_roles_tenant_scope
    ON account_roles (tenant_id, account_id, role_id, scope_type)
    WHERE scope_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_account_roles_tenant_account ON account_roles (tenant_id, account_id);
CREATE INDEX IF NOT EXISTS idx_account_roles_scope ON account_roles (tenant_id, scope_type, scope_id);

INSERT INTO account_roles (tenant_id, account_id, role_id, scope_type, scope_id, created_at)
SELECT
    a.tenant_id,
    a.id,
    ur.role_id,
    'tenant',
    NULL,
    NOW()
FROM user_roles ur
JOIN accounts a ON a.id = ur.user_id
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.code = 'admin'
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS audit_logs (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    actor_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
    action           VARCHAR(128) NOT NULL,
    resource_type    VARCHAR(64) NOT NULL,
    resource_id      UUID,
    occurred_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip_address       INET,
    user_agent       TEXT,
    before_data      JSONB,
    after_data       JSONB,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_occurred ON audit_logs (tenant_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs (tenant_id, resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON audit_logs (tenant_id, actor_account_id, occurred_at DESC);
