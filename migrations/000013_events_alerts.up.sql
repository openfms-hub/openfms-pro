CREATE TABLE IF NOT EXISTS event_types (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code             VARCHAR(64) NOT NULL UNIQUE,
    name             VARCHAR(128) NOT NULL,
    category         VARCHAR(64) NOT NULL
        CHECK (category IN ('device', 'driving', 'geofence', 'media', 'asset', 'system')),
    default_severity VARCHAR(16) NOT NULL DEFAULT 'info'
        CHECK (default_severity IN ('info', 'warning', 'critical')),
    is_system        BOOLEAN NOT NULL DEFAULT TRUE,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO event_types (code, name, category, default_severity, is_system, metadata)
VALUES
    ('overspeed', 'Overspeed', 'driving', 'warning', TRUE, '{}'::jsonb),
    ('offline', 'Device Offline', 'device', 'critical', TRUE, '{}'::jsonb),
    ('geofence_enter', 'Geofence Enter', 'geofence', 'info', TRUE, '{}'::jsonb),
    ('geofence_exit', 'Geofence Exit', 'geofence', 'info', TRUE, '{}'::jsonb),
    ('harsh_brake', 'Harsh Brake', 'driving', 'warning', TRUE, '{}'::jsonb),
    ('harsh_acceleration', 'Harsh Acceleration', 'driving', 'warning', TRUE, '{}'::jsonb),
    ('fatigue_driving', 'Fatigue Driving', 'driving', 'critical', TRUE, '{}'::jsonb),
    ('adas_warning', 'ADAS Warning', 'driving', 'warning', TRUE, '{}'::jsonb),
    ('dms_warning', 'DMS Warning', 'driving', 'warning', TRUE, '{}'::jsonb),
    ('fuel_abnormal', 'Fuel Abnormal', 'device', 'warning', TRUE, '{}'::jsonb),
    ('door_open', 'Door Open', 'device', 'warning', TRUE, '{}'::jsonb),
    ('device_fault', 'Device Fault', 'device', 'warning', TRUE, '{}'::jsonb)
ON CONFLICT (code) DO UPDATE
SET
    name = EXCLUDED.name,
    category = EXCLUDED.category,
    default_severity = EXCLUDED.default_severity,
    updated_at = NOW();

CREATE TABLE IF NOT EXISTS events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_id       UUID REFERENCES assets(id) ON DELETE SET NULL,
    device_id      UUID REFERENCES devices(id) ON DELETE SET NULL,
    driver_id      UUID,
    event_type     VARCHAR(64) NOT NULL REFERENCES event_types(code),
    severity       VARCHAR(16) NOT NULL
        CHECK (severity IN ('info', 'warning', 'critical')),
    ts             TIMESTAMPTZ NOT NULL,
    source         VARCHAR(32) NOT NULL
        CHECK (source IN ('telemetry', 'device', 'rule', 'user', 'system', 'legacy')),
    position       geometry(Point, 4326),
    coord_system   VARCHAR(16),
    payload        JSONB NOT NULL DEFAULT '{}'::jsonb,
    correlation_id UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_events_tenant_ts
    ON events (tenant_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_events_tenant_asset_ts
    ON events (tenant_id, asset_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_events_tenant_device_ts
    ON events (tenant_id, device_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_events_tenant_type_ts
    ON events (tenant_id, event_type, ts DESC);
CREATE INDEX IF NOT EXISTS idx_events_tenant_correlation
    ON events (tenant_id, correlation_id);
CREATE INDEX IF NOT EXISTS idx_events_position
    ON events USING GIST (position);

DO $$
BEGIN
    IF to_regclass('public.legacy_alerts') IS NULL
       AND to_regclass('public.alerts') IS NOT NULL
       AND EXISTS (
           SELECT 1
           FROM information_schema.columns
           WHERE table_schema = 'public'
             AND table_name = 'alerts'
             AND column_name = 'acknowledged'
       )
    THEN
        ALTER TABLE alerts RENAME TO legacy_alerts;
    END IF;
END $$;

INSERT INTO event_types (code, name, category, default_severity, is_system, metadata)
SELECT DISTINCT
    legacy.type,
    INITCAP(REPLACE(legacy.type, '_', ' ')),
    'device',
    CASE
        WHEN legacy.severity IN ('info', 'warning', 'critical') THEN legacy.severity
        WHEN legacy.severity IN ('high', 'urgent', 'fatal') THEN 'critical'
        ELSE 'warning'
    END,
    FALSE,
    jsonb_build_object('source', 'legacy_alerts')
FROM legacy_alerts legacy
WHERE NULLIF(TRIM(legacy.type), '') IS NOT NULL
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS alert_rules (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    code                 VARCHAR(64),
    name                 VARCHAR(128) NOT NULL,
    type                 VARCHAR(64) NOT NULL,
    severity             VARCHAR(16) NOT NULL
        CHECK (severity IN ('info', 'warning', 'critical')),
    enabled              BOOLEAN NOT NULL DEFAULT TRUE,
    condition            JSONB NOT NULL DEFAULT '{}'::jsonb,
    schedule             JSONB NOT NULL DEFAULT '{}'::jsonb,
    dedup_window_seconds INTEGER NOT NULL DEFAULT 300 CHECK (dedup_window_seconds >= 0),
    metadata             JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_alert_rules_tenant_code
    ON alert_rules (tenant_id, code)
    WHERE code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_alert_rules_tenant_enabled_type
    ON alert_rules (tenant_id, enabled, type);

CREATE TABLE IF NOT EXISTS alert_rule_scopes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    rule_id             UUID NOT NULL REFERENCES alert_rules(id) ON DELETE CASCADE,
    scope_type          VARCHAR(32) NOT NULL
        CHECK (scope_type IN ('tenant', 'organization', 'asset_group', 'asset', 'asset_type', 'device', 'route', 'geofence')),
    scope_id            UUID,
    include_descendants BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_alert_rule_scopes_rule
    ON alert_rule_scopes (tenant_id, rule_id);
CREATE INDEX IF NOT EXISTS idx_alert_rule_scopes_scope
    ON alert_rule_scopes (tenant_id, scope_type, scope_id);

INSERT INTO alert_rules (
    tenant_id,
    code,
    name,
    type,
    severity,
    enabled,
    condition,
    metadata
)
SELECT
    tenant.id,
    seed.code,
    seed.name,
    seed.type,
    seed.severity,
    TRUE,
    seed.condition,
    jsonb_build_object('source', 'events_alerts_seed')
FROM tenants tenant
CROSS JOIN (
    VALUES
        ('overspeed_default', 'Default Overspeed Rule', 'overspeed', 'warning', '{"speed_kph_gt":120}'::jsonb),
        ('offline_default', 'Default Offline Rule', 'offline', 'critical', '{"offline_minutes_gt":30}'::jsonb)
) AS seed(code, name, type, severity, condition)
ON CONFLICT (tenant_id, code)
WHERE code IS NOT NULL
DO UPDATE
SET
    name = EXCLUDED.name,
    type = EXCLUDED.type,
    severity = EXCLUDED.severity,
    condition = EXCLUDED.condition,
    updated_at = NOW();

INSERT INTO alert_rule_scopes (tenant_id, rule_id, scope_type, scope_id, include_descendants)
SELECT
    rule.tenant_id,
    rule.id,
    'tenant',
    NULL,
    TRUE
FROM alert_rules rule
WHERE rule.code IN ('overspeed_default', 'offline_default')
  AND NOT EXISTS (
      SELECT 1
      FROM alert_rule_scopes scope
      WHERE scope.tenant_id = rule.tenant_id
        AND scope.rule_id = rule.id
        AND scope.scope_type = 'tenant'
        AND scope.scope_id IS NULL
  );

CREATE TABLE IF NOT EXISTS alerts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_id        UUID REFERENCES assets(id) ON DELETE SET NULL,
    device_id       UUID REFERENCES devices(id) ON DELETE SET NULL,
    driver_id       UUID,
    rule_id         UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
    event_id        UUID REFERENCES events(id) ON DELETE SET NULL,
    type            VARCHAR(64) NOT NULL,
    severity        VARCHAR(16) NOT NULL
        CHECK (severity IN ('info', 'warning', 'critical')),
    status          VARCHAR(32) NOT NULL
        CHECK (status IN ('active', 'acknowledged', 'cleared', 'suppressed', 'closed')),
    fingerprint     VARCHAR(255) NOT NULL,
    title           VARCHAR(255) NOT NULL,
    description     TEXT,
    triggered_at    TIMESTAMPTZ NOT NULL,
    last_seen_at    TIMESTAMPTZ NOT NULL,
    acknowledged_at TIMESTAMPTZ,
    acknowledged_by UUID REFERENCES accounts(id) ON DELETE SET NULL,
    cleared_at      TIMESTAMPTZ,
    cleared_by      UUID REFERENCES accounts(id) ON DELETE SET NULL,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_alerts_tenant_status_severity_seen
    ON alerts (tenant_id, status, severity, last_seen_at DESC);
CREATE INDEX IF NOT EXISTS idx_alerts_tenant_asset_triggered
    ON alerts (tenant_id, asset_id, triggered_at DESC);
CREATE INDEX IF NOT EXISTS idx_alerts_tenant_device_triggered
    ON alerts (tenant_id, device_id, triggered_at DESC);
CREATE INDEX IF NOT EXISTS idx_alerts_tenant_fingerprint_status
    ON alerts (tenant_id, fingerprint, status);

CREATE TABLE IF NOT EXISTS alert_events (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    alert_id         UUID NOT NULL REFERENCES alerts(id) ON DELETE CASCADE,
    event_type       VARCHAR(32) NOT NULL
        CHECK (event_type IN ('triggered', 'repeated', 'acknowledged', 'escalated', 'suppressed', 'cleared', 'closed', 'commented')),
    actor_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
    occurred_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    payload          JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_alert_events_tenant_alert_occurred
    ON alert_events (tenant_id, alert_id, occurred_at ASC);

WITH legacy_context AS (
    SELECT
        legacy.id,
        tenant.id AS tenant_id,
        asset_context.asset_id,
        asset_context.org_id,
        device.id AS device_id,
        telemetry_context.position,
        telemetry_context.coord_system,
        rule.id AS rule_id,
        legacy.type,
        CASE
            WHEN legacy.severity IN ('info', 'warning', 'critical') THEN legacy.severity
            WHEN legacy.severity IN ('high', 'urgent', 'fatal') THEN 'critical'
            ELSE 'warning'
        END AS severity,
        legacy.detail,
        legacy.ts,
        legacy.acknowledged,
        account.id AS acknowledged_by,
        legacy.acknowledged_at,
        legacy.created_at,
        legacy.device_id AS observed_device_id,
        legacy.tenant_id AS legacy_tenant_id
    FROM legacy_alerts legacy
    JOIN tenants tenant ON tenant.slug = legacy.tenant_id
    LEFT JOIN legacy_devices legacy_device
      ON legacy_device.tenant_id = legacy.tenant_id
     AND legacy_device.imei = legacy.device_id
    LEFT JOIN devices device
      ON device.id = legacy_device.id
     AND device.tenant_id = tenant.id
    LEFT JOIN LATERAL (
        SELECT
            binding.asset_id,
            asset.org_id
        FROM asset_device_bindings binding
        JOIN assets asset
          ON asset.id = binding.asset_id
         AND asset.tenant_id = binding.tenant_id
        WHERE binding.tenant_id = tenant.id
          AND binding.device_id = device.id
          AND binding.status = 'active'
        ORDER BY
            CASE
                WHEN binding.effective_from <= legacy.ts
                 AND (binding.effective_to IS NULL OR binding.effective_to > legacy.ts)
                THEN 0
                ELSE 1
            END,
            binding.effective_from DESC
        LIMIT 1
    ) asset_context ON TRUE
    LEFT JOIN LATERAL (
        SELECT
            obs.position,
            obs.coord_system
        FROM telemetry_observations obs
        WHERE obs.tenant_id = tenant.id
          AND obs.device_id = device.id
          AND obs.ts BETWEEN legacy.ts - INTERVAL '15 minutes' AND legacy.ts + INTERVAL '15 minutes'
        ORDER BY ABS(EXTRACT(EPOCH FROM (obs.ts - legacy.ts))) ASC
        LIMIT 1
    ) telemetry_context ON TRUE
    LEFT JOIN alert_rules rule
      ON rule.tenant_id = tenant.id
     AND rule.code = CASE
         WHEN legacy.type = 'offline' THEN 'offline_default'
         WHEN legacy.type = 'overspeed' THEN 'overspeed_default'
         ELSE NULL
     END
    LEFT JOIN accounts account ON account.id = legacy.acknowledged_by AND account.tenant_id = tenant.id
)
INSERT INTO events (
    id,
    tenant_id,
    asset_id,
    device_id,
    event_type,
    severity,
    ts,
    source,
    position,
    coord_system,
    payload,
    correlation_id,
    created_at
)
SELECT
    id,
    tenant_id,
    asset_id,
    device_id,
    type,
    severity,
    ts,
    'legacy',
    position,
    coord_system,
    jsonb_strip_nulls(jsonb_build_object(
        'detail', detail,
        'legacy_table', 'legacy_alerts',
        'legacy_id', id,
        'legacy_device_id', observed_device_id,
        'legacy_tenant_id', legacy_tenant_id
    )),
    id,
    created_at
FROM legacy_context
ON CONFLICT (id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    asset_id = EXCLUDED.asset_id,
    device_id = EXCLUDED.device_id,
    event_type = EXCLUDED.event_type,
    severity = EXCLUDED.severity,
    ts = EXCLUDED.ts,
    source = EXCLUDED.source,
    position = EXCLUDED.position,
    coord_system = EXCLUDED.coord_system,
    payload = EXCLUDED.payload,
    correlation_id = EXCLUDED.correlation_id;

WITH legacy_context AS (
    SELECT
        legacy.id,
        tenant.id AS tenant_id,
        asset_context.asset_id,
        device.id AS device_id,
        rule.id AS rule_id,
        legacy.type,
        CASE
            WHEN legacy.severity IN ('info', 'warning', 'critical') THEN legacy.severity
            WHEN legacy.severity IN ('high', 'urgent', 'fatal') THEN 'critical'
            ELSE 'warning'
        END AS severity,
        legacy.detail,
        legacy.ts,
        legacy.acknowledged,
        account.id AS acknowledged_by,
        legacy.acknowledged_at,
        legacy.created_at,
        legacy.device_id AS observed_device_id,
        legacy.tenant_id AS legacy_tenant_id
    FROM legacy_alerts legacy
    JOIN tenants tenant ON tenant.slug = legacy.tenant_id
    LEFT JOIN legacy_devices legacy_device
      ON legacy_device.tenant_id = legacy.tenant_id
     AND legacy_device.imei = legacy.device_id
    LEFT JOIN devices device
      ON device.id = legacy_device.id
     AND device.tenant_id = tenant.id
    LEFT JOIN LATERAL (
        SELECT binding.asset_id
        FROM asset_device_bindings binding
        WHERE binding.tenant_id = tenant.id
          AND binding.device_id = device.id
          AND binding.status = 'active'
        ORDER BY
            CASE
                WHEN binding.effective_from <= legacy.ts
                 AND (binding.effective_to IS NULL OR binding.effective_to > legacy.ts)
                THEN 0
                ELSE 1
            END,
            binding.effective_from DESC
        LIMIT 1
    ) asset_context ON TRUE
    LEFT JOIN alert_rules rule
      ON rule.tenant_id = tenant.id
     AND rule.code = CASE
         WHEN legacy.type = 'offline' THEN 'offline_default'
         WHEN legacy.type = 'overspeed' THEN 'overspeed_default'
         ELSE NULL
     END
    LEFT JOIN accounts account ON account.id = legacy.acknowledged_by AND account.tenant_id = tenant.id
)
INSERT INTO alerts (
    id,
    tenant_id,
    asset_id,
    device_id,
    rule_id,
    event_id,
    type,
    severity,
    status,
    fingerprint,
    title,
    description,
    triggered_at,
    last_seen_at,
    acknowledged_at,
    acknowledged_by,
    metadata,
    created_at,
    updated_at
)
SELECT
    id,
    tenant_id,
    asset_id,
    device_id,
    rule_id,
    id,
    type,
    severity,
    CASE WHEN acknowledged THEN 'acknowledged' ELSE 'active' END,
    CONCAT_WS(':', tenant_id::text, COALESCE(device_id::text, observed_device_id), type),
    CASE
        WHEN type = 'overspeed' THEN 'Overspeed'
        WHEN type = 'offline' THEN 'Device Offline'
        ELSE INITCAP(REPLACE(type, '_', ' '))
    END,
    detail,
    ts,
    COALESCE(acknowledged_at, ts),
    acknowledged_at,
    acknowledged_by,
    jsonb_strip_nulls(jsonb_build_object(
        'legacy_table', 'legacy_alerts',
        'legacy_id', id,
        'legacy_device_id', observed_device_id,
        'legacy_tenant_id', legacy_tenant_id
    )),
    created_at,
    NOW()
FROM legacy_context
ON CONFLICT (id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    asset_id = EXCLUDED.asset_id,
    device_id = EXCLUDED.device_id,
    rule_id = EXCLUDED.rule_id,
    event_id = EXCLUDED.event_id,
    type = EXCLUDED.type,
    severity = EXCLUDED.severity,
    status = EXCLUDED.status,
    fingerprint = EXCLUDED.fingerprint,
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    triggered_at = EXCLUDED.triggered_at,
    last_seen_at = EXCLUDED.last_seen_at,
    acknowledged_at = EXCLUDED.acknowledged_at,
    acknowledged_by = EXCLUDED.acknowledged_by,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO alert_events (tenant_id, alert_id, event_type, occurred_at, payload)
SELECT
    alert.tenant_id,
    alert.id,
    'triggered',
    alert.triggered_at,
    jsonb_build_object('source', 'legacy_alerts_backfill')
FROM alerts alert
WHERE alert.metadata ->> 'legacy_table' = 'legacy_alerts'
  AND NOT EXISTS (
      SELECT 1
      FROM alert_events event
      WHERE event.tenant_id = alert.tenant_id
        AND event.alert_id = alert.id
        AND event.event_type = 'triggered'
  );

INSERT INTO alert_events (tenant_id, alert_id, event_type, actor_account_id, occurred_at, payload)
SELECT
    alert.tenant_id,
    alert.id,
    'acknowledged',
    alert.acknowledged_by,
    alert.acknowledged_at,
    jsonb_build_object('source', 'legacy_alerts_backfill')
FROM alerts alert
WHERE alert.metadata ->> 'legacy_table' = 'legacy_alerts'
  AND alert.acknowledged_at IS NOT NULL
  AND NOT EXISTS (
      SELECT 1
      FROM alert_events event
      WHERE event.tenant_id = alert.tenant_id
        AND event.alert_id = alert.id
        AND event.event_type = 'acknowledged'
  );
