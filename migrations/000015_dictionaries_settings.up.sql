CREATE TABLE IF NOT EXISTS dictionaries (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID REFERENCES tenants(id) ON DELETE CASCADE,
    code        VARCHAR(64) NOT NULL,
    name        VARCHAR(128) NOT NULL,
    description TEXT,
    is_system   BOOLEAN NOT NULL DEFAULT FALSE,
    metadata    JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_dictionaries_system_code
    ON dictionaries (code)
    WHERE tenant_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_dictionaries_tenant_code
    ON dictionaries (tenant_id, code)
    WHERE tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_dictionaries_tenant
    ON dictionaries (tenant_id);

CREATE TABLE IF NOT EXISTS dictionary_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID REFERENCES tenants(id) ON DELETE CASCADE,
    dictionary_code VARCHAR(64) NOT NULL,
    code            VARCHAR(64) NOT NULL,
    canonical_code  VARCHAR(64),
    label           VARCHAR(128) NOT NULL,
    color           VARCHAR(32),
    icon            VARCHAR(64),
    sort_order      INTEGER NOT NULL DEFAULT 0,
    enabled         BOOLEAN NOT NULL DEFAULT TRUE,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_dictionary_items_system_code
    ON dictionary_items (dictionary_code, code)
    WHERE tenant_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_dictionary_items_tenant_code
    ON dictionary_items (tenant_id, dictionary_code, code)
    WHERE tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_dictionary_items_canonical
    ON dictionary_items (dictionary_code, canonical_code);
CREATE INDEX IF NOT EXISTS idx_dictionary_items_enabled_order
    ON dictionary_items (dictionary_code, enabled, sort_order);

CREATE TABLE IF NOT EXISTS translations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID REFERENCES tenants(id) ON DELETE CASCADE,
    locale        VARCHAR(16) NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id   UUID,
    resource_code VARCHAR(128),
    field         VARCHAR(64) NOT NULL,
    text          TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT translations_resource_check
        CHECK (resource_id IS NOT NULL OR resource_code IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_translations_tenant_resource_id
    ON translations (tenant_id, locale, resource_type, resource_id, field)
    WHERE tenant_id IS NOT NULL AND resource_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_translations_system_resource_id
    ON translations (locale, resource_type, resource_id, field)
    WHERE tenant_id IS NULL AND resource_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_translations_tenant_resource_code
    ON translations (tenant_id, locale, resource_type, resource_code, field)
    WHERE tenant_id IS NOT NULL AND resource_code IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_translations_system_resource_code
    ON translations (locale, resource_type, resource_code, field)
    WHERE tenant_id IS NULL AND resource_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_translations_lookup
    ON translations (tenant_id, locale, resource_type, resource_code);

CREATE TABLE IF NOT EXISTS unit_preferences (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    account_id       UUID REFERENCES accounts(id) ON DELETE CASCADE,
    distance_unit    VARCHAR(32) NOT NULL DEFAULT 'km'
        CHECK (distance_unit IN ('km', 'mile', 'nautical_mile')),
    speed_unit       VARCHAR(32) NOT NULL DEFAULT 'km_h'
        CHECK (speed_unit IN ('km_h', 'mph', 'knot')),
    volume_unit      VARCHAR(32) NOT NULL DEFAULT 'liter'
        CHECK (volume_unit IN ('liter', 'gallon')),
    temperature_unit VARCHAR(32) NOT NULL DEFAULT 'celsius'
        CHECK (temperature_unit IN ('celsius', 'fahrenheit')),
    length_unit      VARCHAR(32) NOT NULL DEFAULT 'meter'
        CHECK (length_unit IN ('meter', 'feet')),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_unit_preferences_tenant_default
    ON unit_preferences (tenant_id)
    WHERE account_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_unit_preferences_tenant_account
    ON unit_preferences (tenant_id, account_id)
    WHERE account_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS map_providers (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                 VARCHAR(64) NOT NULL UNIQUE,
    name                 VARCHAR(128) NOT NULL,
    default_coord_system VARCHAR(16) NOT NULL
        CHECK (default_coord_system IN ('wgs84', 'gcj02', 'bd09')),
    metadata             JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS map_layers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id  UUID NOT NULL REFERENCES map_providers(id) ON DELETE CASCADE,
    code         VARCHAR(64) NOT NULL,
    name         VARCHAR(128) NOT NULL,
    layer_type   VARCHAR(32) NOT NULL
        CHECK (layer_type IN ('tile', 'wms', 'wmts', 'vector')),
    url_template TEXT,
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_map_layers_provider_code UNIQUE (provider_id, code)
);

CREATE INDEX IF NOT EXISTS idx_map_layers_provider
    ON map_layers (provider_id);

CREATE TABLE IF NOT EXISTS tenant_map_settings (
    tenant_id             UUID PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    default_provider_id   UUID REFERENCES map_providers(id) ON DELETE SET NULL,
    default_layer_id      UUID REFERENCES map_layers(id) ON DELETE SET NULL,
    display_coord_system  VARCHAR(16) NOT NULL
        CHECK (display_coord_system IN ('wgs84', 'gcj02', 'bd09')),
    settings              JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO dictionaries (tenant_id, code, name, description, is_system, metadata)
VALUES
    (NULL, 'asset_status', 'Asset Status', 'Display dictionary for asset status codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'asset_lifecycle_status', 'Asset Lifecycle Status', 'Display dictionary for asset lifecycle status codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'device_status', 'Device Status', 'Display dictionary for device status codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'device_lifecycle_status', 'Device Lifecycle Status', 'Display dictionary for device lifecycle status codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'alert_severity', 'Alert Severity', 'Display dictionary for alert severity codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'alert_status', 'Alert Status', 'Display dictionary for alert status codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'command_status', 'Command Status', 'Display dictionary for command status codes', TRUE, '{"state_machine":true}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'Vehicle Fuel Type', 'Vehicle fuel or energy type', TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'Driver License Class', 'Driver license class', TRUE, '{}'::jsonb),
    (NULL, 'map_provider', 'Map Provider', 'Supported map providers', TRUE, '{}'::jsonb),
    (NULL, 'language', 'Language', 'Supported UI languages', TRUE, '{}'::jsonb),
    (NULL, 'unit_system', 'Unit System', 'Supported unit systems', TRUE, '{}'::jsonb)
ON CONFLICT (code)
WHERE tenant_id IS NULL
DO UPDATE
SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    is_system = EXCLUDED.is_system,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO dictionary_items (
    tenant_id,
    dictionary_code,
    code,
    canonical_code,
    label,
    color,
    icon,
    sort_order,
    enabled,
    metadata
)
VALUES
    (NULL, 'asset_status', 'active', 'active', 'Active', '#16a34a', 'circle-check', 10, TRUE, '{}'::jsonb),
    (NULL, 'asset_status', 'inactive', 'inactive', 'Inactive', '#64748b', 'circle-pause', 20, TRUE, '{}'::jsonb),
    (NULL, 'asset_status', 'archived', 'archived', 'Archived', '#71717a', 'archive', 30, TRUE, '{}'::jsonb),
    (NULL, 'asset_lifecycle_status', 'pending', 'pending', 'Pending', '#f59e0b', 'clock', 10, TRUE, '{}'::jsonb),
    (NULL, 'asset_lifecycle_status', 'operating', 'operating', 'Operating', '#16a34a', 'play', 20, TRUE, '{}'::jsonb),
    (NULL, 'asset_lifecycle_status', 'maintenance', 'maintenance', 'Maintenance', '#f97316', 'wrench', 30, TRUE, '{}'::jsonb),
    (NULL, 'asset_lifecycle_status', 'retired', 'retired', 'Retired', '#71717a', 'archive', 40, TRUE, '{}'::jsonb),
    (NULL, 'device_status', 'active', 'active', 'Active', '#16a34a', 'circle-check', 10, TRUE, '{}'::jsonb),
    (NULL, 'device_status', 'inactive', 'inactive', 'Inactive', '#64748b', 'circle-pause', 20, TRUE, '{}'::jsonb),
    (NULL, 'device_status', 'suspended', 'suspended', 'Suspended', '#f97316', 'ban', 30, TRUE, '{}'::jsonb),
    (NULL, 'device_status', 'retired', 'retired', 'Retired', '#71717a', 'archive', 40, TRUE, '{}'::jsonb),
    (NULL, 'device_lifecycle_status', 'inventory', 'inventory', 'Inventory', '#0ea5e9', 'package', 10, TRUE, '{}'::jsonb),
    (NULL, 'device_lifecycle_status', 'installed', 'installed', 'Installed', '#16a34a', 'check', 20, TRUE, '{}'::jsonb),
    (NULL, 'device_lifecycle_status', 'repair', 'repair', 'Repair', '#f97316', 'wrench', 30, TRUE, '{}'::jsonb),
    (NULL, 'device_lifecycle_status', 'lost', 'lost', 'Lost', '#dc2626', 'circle-alert', 40, TRUE, '{}'::jsonb),
    (NULL, 'device_lifecycle_status', 'retired', 'retired', 'Retired', '#71717a', 'archive', 50, TRUE, '{}'::jsonb),
    (NULL, 'alert_severity', 'info', 'info', 'Info', '#0ea5e9', 'info', 10, TRUE, '{}'::jsonb),
    (NULL, 'alert_severity', 'warning', 'warning', 'Warning', '#f59e0b', 'triangle-alert', 20, TRUE, '{}'::jsonb),
    (NULL, 'alert_severity', 'critical', 'critical', 'Critical', '#dc2626', 'octagon-alert', 30, TRUE, '{}'::jsonb),
    (NULL, 'alert_status', 'active', 'active', 'Active', '#dc2626', 'bell-ring', 10, TRUE, '{}'::jsonb),
    (NULL, 'alert_status', 'acknowledged', 'acknowledged', 'Acknowledged', '#f59e0b', 'bell-check', 20, TRUE, '{}'::jsonb),
    (NULL, 'alert_status', 'cleared', 'cleared', 'Cleared', '#16a34a', 'circle-check', 30, TRUE, '{}'::jsonb),
    (NULL, 'alert_status', 'suppressed', 'suppressed', 'Suppressed', '#64748b', 'bell-off', 40, TRUE, '{}'::jsonb),
    (NULL, 'alert_status', 'closed', 'closed', 'Closed', '#71717a', 'lock', 50, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'created', 'created', 'Created', '#64748b', 'plus-circle', 10, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'queued', 'queued', 'Queued', '#0ea5e9', 'list', 20, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'sent', 'sent', 'Sent', '#2563eb', 'send', 30, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'acknowledged', 'acknowledged', 'Acknowledged', '#16a34a', 'check-check', 40, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'failed', 'failed', 'Failed', '#dc2626', 'x-circle', 50, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'expired', 'expired', 'Expired', '#f97316', 'timer-off', 60, TRUE, '{}'::jsonb),
    (NULL, 'command_status', 'cancelled', 'cancelled', 'Cancelled', '#71717a', 'ban', 70, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'gasoline', 'gasoline', 'Gasoline', '#f59e0b', 'fuel', 10, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'diesel', 'diesel', 'Diesel', '#a16207', 'fuel', 20, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'electric', 'electric', 'Electric', '#16a34a', 'battery-charging', 30, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'hybrid', 'hybrid', 'Hybrid', '#0ea5e9', 'leaf', 40, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'hydrogen', 'hydrogen', 'Hydrogen', '#06b6d4', 'atom', 50, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'cng', 'cng', 'CNG', '#84cc16', 'fuel', 60, TRUE, '{}'::jsonb),
    (NULL, 'vehicle_fuel_type', 'lng', 'lng', 'LNG', '#22c55e', 'fuel', 70, TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'a1', 'a1', 'A1', NULL, NULL, 10, TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'a2', 'a2', 'A2', NULL, NULL, 20, TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'b1', 'b1', 'B1', NULL, NULL, 30, TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'b2', 'b2', 'B2', NULL, NULL, 40, TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'c1', 'c1', 'C1', NULL, NULL, 50, TRUE, '{}'::jsonb),
    (NULL, 'driver_license_class', 'c2', 'c2', 'C2', NULL, NULL, 60, TRUE, '{}'::jsonb),
    (NULL, 'map_provider', 'osm', 'osm', 'OpenStreetMap', '#16a34a', 'map', 10, TRUE, '{}'::jsonb),
    (NULL, 'map_provider', 'amap', 'amap', 'Amap', '#2563eb', 'map', 20, TRUE, '{"coord_system":"gcj02"}'::jsonb),
    (NULL, 'map_provider', 'baidu', 'baidu', 'Baidu Maps', '#dc2626', 'map', 30, TRUE, '{"coord_system":"bd09"}'::jsonb),
    (NULL, 'language', 'zh-CN', 'zh-CN', '简体中文', NULL, NULL, 10, TRUE, '{}'::jsonb),
    (NULL, 'language', 'en-US', 'en-US', 'English', NULL, NULL, 20, TRUE, '{}'::jsonb),
    (NULL, 'unit_system', 'metric', 'metric', 'Metric', NULL, NULL, 10, TRUE, '{"distance":"km","speed":"km_h","volume":"liter","temperature":"celsius","length":"meter"}'::jsonb),
    (NULL, 'unit_system', 'imperial', 'imperial', 'Imperial', NULL, NULL, 20, TRUE, '{"distance":"mile","speed":"mph","volume":"gallon","temperature":"fahrenheit","length":"feet"}'::jsonb),
    (NULL, 'unit_system', 'nautical', 'nautical', 'Nautical', NULL, NULL, 30, TRUE, '{"distance":"nautical_mile","speed":"knot","volume":"liter","temperature":"celsius","length":"meter"}'::jsonb)
ON CONFLICT (dictionary_code, code)
WHERE tenant_id IS NULL
DO UPDATE
SET
    canonical_code = EXCLUDED.canonical_code,
    label = EXCLUDED.label,
    color = EXCLUDED.color,
    icon = EXCLUDED.icon,
    sort_order = EXCLUDED.sort_order,
    enabled = EXCLUDED.enabled,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO translations (tenant_id, locale, resource_type, resource_code, field, text)
VALUES
    (NULL, 'zh-CN', 'dictionary', 'asset_status', 'name', '资产状态'),
    (NULL, 'zh-CN', 'dictionary', 'device_status', 'name', '设备状态'),
    (NULL, 'zh-CN', 'dictionary', 'alert_severity', 'name', '告警等级'),
    (NULL, 'zh-CN', 'dictionary', 'vehicle_fuel_type', 'name', '车辆燃料类型'),
    (NULL, 'zh-CN', 'dictionary', 'driver_license_class', 'name', '驾驶证准驾类型'),
    (NULL, 'zh-CN', 'dictionary_item', 'asset_status.active', 'label', '启用'),
    (NULL, 'zh-CN', 'dictionary_item', 'asset_status.inactive', 'label', '停用'),
    (NULL, 'zh-CN', 'dictionary_item', 'asset_status.archived', 'label', '归档'),
    (NULL, 'zh-CN', 'dictionary_item', 'device_status.active', 'label', '启用'),
    (NULL, 'zh-CN', 'dictionary_item', 'device_status.inactive', 'label', '停用'),
    (NULL, 'zh-CN', 'dictionary_item', 'device_status.suspended', 'label', '暂停'),
    (NULL, 'zh-CN', 'dictionary_item', 'device_status.retired', 'label', '退役'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_severity.info', 'label', '提示'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_severity.warning', 'label', '警告'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_severity.critical', 'label', '严重'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_status.active', 'label', '处理中'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_status.acknowledged', 'label', '已确认'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_status.cleared', 'label', '已清除'),
    (NULL, 'zh-CN', 'dictionary_item', 'alert_status.closed', 'label', '已关闭')
ON CONFLICT (locale, resource_type, resource_code, field)
WHERE tenant_id IS NULL AND resource_code IS NOT NULL
DO UPDATE
SET
    text = EXCLUDED.text,
    updated_at = NOW();

INSERT INTO map_providers (code, name, default_coord_system, metadata)
VALUES
    ('osm', 'OpenStreetMap', 'wgs84', '{"global":true}'::jsonb),
    ('amap', 'Amap', 'gcj02', '{"region":"CN","requires_coord_transform":true}'::jsonb),
    ('baidu', 'Baidu Maps', 'bd09', '{"region":"CN","requires_coord_transform":true}'::jsonb),
    ('mapbox', 'Mapbox', 'wgs84', '{"global":true}'::jsonb),
    ('google', 'Google Maps', 'wgs84', '{"global":true}'::jsonb)
ON CONFLICT (code) DO UPDATE
SET
    name = EXCLUDED.name,
    default_coord_system = EXCLUDED.default_coord_system,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO map_layers (provider_id, code, name, layer_type, url_template, metadata)
SELECT provider.id, layer.code, layer.name, layer.layer_type, layer.url_template, layer.metadata
FROM map_providers provider
JOIN (
    VALUES
        ('osm', 'standard', 'OSM Standard', 'tile', 'https://tile.openstreetmap.org/{z}/{x}/{y}.png', '{"attribution":"OpenStreetMap contributors"}'::jsonb),
        ('amap', 'standard', 'Amap Standard', 'tile', NULL, '{"requires_provider_sdk":true}'::jsonb),
        ('amap', 'satellite', 'Amap Satellite', 'tile', NULL, '{"requires_provider_sdk":true}'::jsonb),
        ('baidu', 'standard', 'Baidu Standard', 'tile', NULL, '{"requires_provider_sdk":true}'::jsonb),
        ('mapbox', 'streets', 'Mapbox Streets', 'vector', NULL, '{"requires_access_token":true}'::jsonb),
        ('google', 'roadmap', 'Google Roadmap', 'tile', NULL, '{"requires_api_key":true}'::jsonb)
) AS layer(provider_code, code, name, layer_type, url_template, metadata)
  ON provider.code = layer.provider_code
ON CONFLICT (provider_id, code) DO UPDATE
SET
    name = EXCLUDED.name,
    layer_type = EXCLUDED.layer_type,
    url_template = EXCLUDED.url_template,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO unit_preferences (
    tenant_id,
    distance_unit,
    speed_unit,
    volume_unit,
    temperature_unit,
    length_unit,
    updated_at
)
SELECT
    tenant.id,
    'km',
    'km_h',
    'liter',
    'celsius',
    'meter',
    NOW()
FROM tenants tenant
ON CONFLICT (tenant_id)
WHERE account_id IS NULL
DO UPDATE
SET
    distance_unit = EXCLUDED.distance_unit,
    speed_unit = EXCLUDED.speed_unit,
    volume_unit = EXCLUDED.volume_unit,
    temperature_unit = EXCLUDED.temperature_unit,
    length_unit = EXCLUDED.length_unit,
    updated_at = NOW();

WITH default_map AS (
    SELECT
        provider.id AS provider_id,
        layer.id AS layer_id,
        provider.default_coord_system
    FROM map_providers provider
    LEFT JOIN map_layers layer
      ON layer.provider_id = provider.id
     AND layer.code = 'standard'
    WHERE provider.code = 'amap'
    LIMIT 1
)
INSERT INTO tenant_map_settings (
    tenant_id,
    default_provider_id,
    default_layer_id,
    display_coord_system,
    settings,
    updated_at
)
SELECT
    tenant.id,
    default_map.provider_id,
    default_map.layer_id,
    default_map.default_coord_system,
    jsonb_build_object('source', 'dictionaries_settings_seed'),
    NOW()
FROM tenants tenant
CROSS JOIN default_map
ON CONFLICT (tenant_id) DO UPDATE
SET
    default_provider_id = EXCLUDED.default_provider_id,
    default_layer_id = EXCLUDED.default_layer_id,
    display_coord_system = EXCLUDED.display_coord_system,
    settings = tenant_map_settings.settings || EXCLUDED.settings,
    updated_at = NOW();
