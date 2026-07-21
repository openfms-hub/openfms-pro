CREATE TABLE IF NOT EXISTS asset_marker_rules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_type  VARCHAR(64) NOT NULL DEFAULT 'vehicle',
    state_key   VARCHAR(64) NOT NULL,
    icon_key    VARCHAR(64) NOT NULL DEFAULT 'vehicle',
    color       VARCHAR(16) NOT NULL,
    priority    INTEGER NOT NULL CHECK (priority > 0),
    label       VARCHAR(128) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    enabled     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_asset_marker_rules_tenant_type_state UNIQUE (tenant_id, asset_type, state_key),
    CONSTRAINT chk_asset_marker_rules_state_key CHECK (state_key IN ('alert_active', 'stale', 'offline', 'online_moving', 'online_stopped', 'unknown')),
    CONSTRAINT chk_asset_marker_rules_color CHECK (color ~ '^#[0-9A-Fa-f]{6}$')
);

CREATE INDEX IF NOT EXISTS idx_asset_marker_rules_tenant_priority
    ON asset_marker_rules (tenant_id, asset_type, enabled, priority);

INSERT INTO asset_marker_rules (tenant_id, asset_type, state_key, icon_key, color, priority, label, description, enabled)
SELECT
    tenant.id,
    rule.asset_type,
    rule.state_key,
    rule.icon_key,
    rule.color,
    rule.priority,
    rule.label,
    rule.description,
    TRUE
FROM tenants tenant
CROSS JOIN (
    VALUES
        ('vehicle', 'alert_active', 'vehicle', '#dc2626', 10, 'Active alert', 'Asset has open alerts'),
        ('vehicle', 'stale', 'vehicle', '#f59e0b', 20, 'Data stale', 'Asset telemetry is stale'),
        ('vehicle', 'offline', 'vehicle', '#64748b', 30, 'Offline', 'Asset is offline'),
        ('vehicle', 'online_moving', 'vehicle', '#16a34a', 40, 'Moving', 'Asset is online and moving'),
        ('vehicle', 'online_stopped', 'vehicle', '#2563eb', 50, 'Stopped', 'Asset is online but stopped'),
        ('vehicle', 'unknown', 'vehicle', '#475569', 60, 'Unknown', 'Asset state is unknown')
) AS rule(asset_type, state_key, icon_key, color, priority, label, description)
ON CONFLICT (tenant_id, asset_type, state_key) DO NOTHING;
