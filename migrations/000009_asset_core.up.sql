CREATE TABLE IF NOT EXISTS asset_types (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code       VARCHAR(64) NOT NULL UNIQUE,
    name       VARCHAR(128) NOT NULL,
    category   VARCHAR(64) NOT NULL
        CHECK (category IN ('mobile', 'fixed', 'wearable', 'vehicle', 'vessel', 'aircraft', 'equipment')),
    icon       VARCHAR(64),
    schema     JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_system  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO asset_types (code, name, category, icon, schema, is_system)
VALUES
    ('vehicle', 'Vehicle', 'vehicle', 'truck', '{}'::jsonb, TRUE),
    ('vessel', 'Vessel', 'vessel', 'ship', '{}'::jsonb, TRUE),
    ('person', 'Person', 'wearable', 'user', '{}'::jsonb, TRUE),
    ('pet', 'Pet', 'wearable', 'paw', '{}'::jsonb, TRUE),
    ('drone', 'Drone', 'aircraft', 'drone', '{}'::jsonb, TRUE),
    ('equipment', 'Equipment', 'equipment', 'box', '{}'::jsonb, TRUE),
    ('container', 'Container', 'mobile', 'container', '{}'::jsonb, TRUE),
    ('trailer', 'Trailer', 'vehicle', 'trailer', '{}'::jsonb, TRUE)
ON CONFLICT (code) DO UPDATE
SET
    name = EXCLUDED.name,
    category = EXCLUDED.category,
    icon = EXCLUDED.icon,
    updated_at = NOW();

CREATE TABLE IF NOT EXISTS assets (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id           UUID REFERENCES organizations(id) ON DELETE SET NULL,
    asset_type_id    UUID NOT NULL REFERENCES asset_types(id),
    name             VARCHAR(128) NOT NULL,
    code             VARCHAR(64) NOT NULL,
    status           VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'archived')),
    lifecycle_status VARCHAR(32) NOT NULL DEFAULT 'operating'
        CHECK (lifecycle_status IN ('pending', 'operating', 'maintenance', 'retired')),
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_assets_tenant_code UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_assets_tenant_org ON assets (tenant_id, org_id);
CREATE INDEX IF NOT EXISTS idx_assets_tenant_type ON assets (tenant_id, asset_type_id);
CREATE INDEX IF NOT EXISTS idx_assets_tenant_status_lifecycle ON assets (tenant_id, status, lifecycle_status);
CREATE INDEX IF NOT EXISTS idx_assets_tenant_created ON assets (tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS vehicle_profiles (
    asset_id            UUID PRIMARY KEY REFERENCES assets(id) ON DELETE CASCADE,
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plate_no            VARCHAR(32),
    vin                 VARCHAR(64),
    brand               VARCHAR(64),
    model               VARCHAR(128),
    color               VARCHAR(32),
    fuel_type           VARCHAR(32),
    engine_no           VARCHAR(64),
    gross_weight_kg     NUMERIC(12, 2),
    rated_load_kg       NUMERIC(12, 2),
    seat_count          INTEGER,
    registration_date   DATE,
    inspection_expiry   DATE,
    insurance_expiry    DATE,
    metadata            JSONB NOT NULL DEFAULT '{}'::jsonb,
    CONSTRAINT vehicle_profiles_seat_count_check CHECK (seat_count IS NULL OR seat_count >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_vehicle_profiles_tenant_plate
    ON vehicle_profiles (tenant_id, plate_no)
    WHERE plate_no IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_vehicle_profiles_tenant_vin
    ON vehicle_profiles (tenant_id, vin)
    WHERE vin IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_vehicle_profiles_inspection_expiry ON vehicle_profiles (tenant_id, inspection_expiry);
CREATE INDEX IF NOT EXISTS idx_vehicle_profiles_insurance_expiry ON vehicle_profiles (tenant_id, insurance_expiry);

CREATE TABLE IF NOT EXISTS asset_groups (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    org_id     UUID REFERENCES organizations(id) ON DELETE SET NULL,
    code       VARCHAR(64) NOT NULL,
    name       VARCHAR(128) NOT NULL,
    group_type VARCHAR(32) NOT NULL
        CHECK (group_type IN ('operational', 'project', 'temporary', 'permission')),
    status     VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_asset_groups_tenant_code UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_asset_groups_tenant_org ON asset_groups (tenant_id, org_id);
CREATE INDEX IF NOT EXISTS idx_asset_groups_tenant_type ON asset_groups (tenant_id, group_type);
CREATE INDEX IF NOT EXISTS idx_asset_groups_tenant_status ON asset_groups (tenant_id, status);

CREATE TABLE IF NOT EXISTS asset_group_memberships (
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    group_id       UUID NOT NULL REFERENCES asset_groups(id) ON DELETE CASCADE,
    asset_id       UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_to   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT asset_group_memberships_time_check
        CHECK (effective_to IS NULL OR effective_to > effective_from)
);

CREATE INDEX IF NOT EXISTS idx_asset_group_memberships_group
    ON asset_group_memberships (tenant_id, group_id, effective_to);
CREATE INDEX IF NOT EXISTS idx_asset_group_memberships_asset
    ON asset_group_memberships (tenant_id, asset_id, effective_to);
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_group_memberships_active
    ON asset_group_memberships (tenant_id, group_id, asset_id)
    WHERE effective_to IS NULL;

INSERT INTO assets (
    id,
    tenant_id,
    org_id,
    asset_type_id,
    name,
    code,
    status,
    lifecycle_status,
    metadata,
    created_at,
    updated_at
)
SELECT
    v.id,
    t.id,
    org.id,
    vehicle_type.id,
    COALESCE(NULLIF(TRIM(v.plate), ''), 'Vehicle ' || LEFT(v.id::text, 8)),
    'vehicle-' || REPLACE(v.id::text, '-', ''),
    'active',
    'operating',
    jsonb_build_object(
        'legacy_table', 'vehicles',
        'legacy_id', v.id,
        'legacy_device_id', v.device_id,
        'legacy_fleet_id', v.fleet_id,
        'legacy_tenant_id', v.tenant_id
    ),
    v.created_at,
    v.updated_at
FROM vehicles v
JOIN tenants t ON t.slug = v.tenant_id
JOIN asset_types vehicle_type ON vehicle_type.code = 'vehicle'
LEFT JOIN organizations org ON org.id = v.fleet_id AND org.tenant_id = t.id AND org.type = 'fleet'
ON CONFLICT (tenant_id, code) DO UPDATE
SET
    org_id = EXCLUDED.org_id,
    name = EXCLUDED.name,
    metadata = EXCLUDED.metadata,
    updated_at = EXCLUDED.updated_at;

INSERT INTO vehicle_profiles (
    asset_id,
    tenant_id,
    plate_no,
    model,
    metadata
)
SELECT
    v.id,
    t.id,
    NULLIF(TRIM(v.plate), ''),
    NULLIF(TRIM(v.model), ''),
    jsonb_build_object('legacy_table', 'vehicles', 'legacy_id', v.id)
FROM vehicles v
JOIN tenants t ON t.slug = v.tenant_id
JOIN assets a ON a.id = v.id AND a.tenant_id = t.id
ON CONFLICT (asset_id) DO UPDATE
SET
    plate_no = EXCLUDED.plate_no,
    model = EXCLUDED.model,
    metadata = EXCLUDED.metadata;
