CREATE TABLE IF NOT EXISTS tenant_map_provider_configs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    provider_id    UUID NOT NULL REFERENCES map_providers(id) ON DELETE CASCADE,
    enabled        BOOLEAN NOT NULL DEFAULT FALSE,
    public_config  JSONB NOT NULL DEFAULT '{}'::jsonb,
    secret_config  JSONB NOT NULL DEFAULT '{}'::jsonb,
    secret_mask    JSONB NOT NULL DEFAULT '{}'::jsonb,
    status         VARCHAR(32) NOT NULL DEFAULT 'not_configured'
        CHECK (status IN ('not_configured', 'configured', 'invalid')),
    updated_by     UUID REFERENCES accounts(id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_tenant_map_provider_configs UNIQUE (tenant_id, provider_id)
);

CREATE INDEX IF NOT EXISTS idx_tenant_map_provider_configs_tenant
    ON tenant_map_provider_configs (tenant_id, enabled, status);

INSERT INTO tenant_map_provider_configs (
    tenant_id,
    provider_id,
    enabled,
    public_config,
    secret_config,
    secret_mask,
    status,
    updated_at
)
SELECT
    tenant.id,
    provider.id,
    provider.code = 'osm',
    '{}'::jsonb,
    '{}'::jsonb,
    '{}'::jsonb,
    CASE WHEN provider.code = 'osm' THEN 'configured' ELSE 'not_configured' END,
    NOW()
FROM tenants tenant
CROSS JOIN map_providers provider
ON CONFLICT (tenant_id, provider_id) DO NOTHING;
