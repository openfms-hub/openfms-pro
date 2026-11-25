DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM tenants WHERE slug = 'default') THEN
        RAISE EXCEPTION 'default tenant is missing';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM devices WHERE serial_no = 'DEMO-SH-002') THEN
        RAISE EXCEPTION 'demo device DEMO-SH-002 is missing';
    END IF;
END
$$;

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
    tenant.id,
    device.id,
    'jtt808',
    'terminal_id',
    '990000190001',
    '990000190001',
    'verified',
    NOW(),
    NOW(),
    NOW(),
    jsonb_build_object('source', 'v190_interruption_smoke'),
    NOW(),
    NOW()
FROM tenants tenant
JOIN devices device ON device.serial_no = 'DEMO-SH-002'
WHERE tenant.slug = 'default'
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE SET
    device_id = EXCLUDED.device_id,
    status = EXCLUDED.status,
    last_seen_at = EXCLUDED.last_seen_at,
    verified_at = EXCLUDED.verified_at,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();
