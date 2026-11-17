WITH seed AS (
    SELECT
        format('v189-%s', lpad(n::text, 2, '0')) AS device_name,
        format('139999900%s', lpad(n::text, 2, '0')) AS terminal_id,
        ('20000000-0000-0000-0001-' || lpad(n::text, 12, '0'))::uuid AS device_id,
        CASE WHEN n % 3 = 1 THEN '30000000-0000-0000-0000-000000000001'::uuid
             WHEN n % 3 = 2 THEN '30000000-0000-0000-0000-000000000002'::uuid
             ELSE '30000000-0000-0000-0000-000000000003'::uuid END AS asset_id
    FROM generate_series(1, 10) AS n
), context AS (
    SELECT
        seed.*,
        tenant.id AS tenant_id,
        asset.org_id,
        model.id AS model_id,
        model.vendor_id
    FROM seed
    JOIN tenants tenant ON tenant.slug = 'default'
    JOIN assets asset ON asset.id = seed.asset_id
    JOIN device_models model ON model.model_code = 'demo-jtt808-tracker'
)
INSERT INTO devices (
    id, tenant_id, org_id, vendor_id, model_id, name, serial_no,
    protocol_hint, status, lifecycle_status, metadata, created_at, updated_at
)
SELECT device_id, tenant_id, org_id, vendor_id, model_id, device_name, terminal_id,
       'jtt808', 'active', 'installed', jsonb_build_object('source', 'v189_sustained_seed'), NOW(), NOW()
FROM context
ON CONFLICT (id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id,
    org_id = EXCLUDED.org_id,
    vendor_id = EXCLUDED.vendor_id,
    model_id = EXCLUDED.model_id,
    name = EXCLUDED.name,
    serial_no = EXCLUDED.serial_no,
    protocol_hint = EXCLUDED.protocol_hint,
    status = EXCLUDED.status,
    lifecycle_status = EXCLUDED.lifecycle_status,
    updated_at = NOW();

WITH seed AS (
    SELECT format('139999900%s', lpad(n::text, 2, '0')) AS terminal_id,
           ('20000000-0000-0000-0001-' || lpad(n::text, 12, '0'))::uuid AS device_id
    FROM generate_series(1, 10) AS n
), context AS (
    SELECT seed.*, tenant.id AS tenant_id
    FROM seed
    JOIN tenants tenant ON tenant.slug = 'default'
)
INSERT INTO device_identities (
    tenant_id, device_id, protocol, identity_type, raw_value, normalized_value,
    status, first_seen_at, last_seen_at, verified_at, metadata, created_at, updated_at
)
SELECT tenant_id, device_id, 'jtt808', 'terminal_id', terminal_id, terminal_id,
       'verified', NOW(), NOW(), NOW(), jsonb_build_object('source', 'v189_sustained_seed'), NOW(), NOW()
FROM context
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE SET device_id = EXCLUDED.device_id, status = 'verified', updated_at = NOW();

WITH seed AS (
    SELECT ('20000000-0000-0000-0001-' || lpad(n::text, 12, '0'))::uuid AS device_id,
           CASE WHEN n % 3 = 1 THEN '30000000-0000-0000-0000-000000000001'::uuid
                WHEN n % 3 = 2 THEN '30000000-0000-0000-0000-000000000002'::uuid
                ELSE '30000000-0000-0000-0000-000000000003'::uuid END AS asset_id
    FROM generate_series(1, 10) AS n
), context AS (
    SELECT seed.*, tenant.id AS tenant_id
    FROM seed
    JOIN tenants tenant ON tenant.slug = 'default'
)
INSERT INTO asset_device_bindings (
    id, tenant_id, asset_id, device_id, binding_role, status, effective_from,
    installed_at, notes, metadata, created_at, updated_at
)
SELECT ('21000000-0000-0000-0000-' || lpad(row_number() OVER (ORDER BY device_id)::text, 12, '0'))::uuid,
       tenant_id, asset_id, device_id, 'auxiliary_tracker', 'active', NOW(), NOW(),
       'v1.89 sustained runtime isolated seed', jsonb_build_object('source', 'v189_sustained_seed'), NOW(), NOW()
FROM context
ON CONFLICT (id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id,
    asset_id = EXCLUDED.asset_id,
    device_id = EXCLUDED.device_id,
    binding_role = EXCLUDED.binding_role,
    status = EXCLUDED.status,
    notes = EXCLUDED.notes,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();
