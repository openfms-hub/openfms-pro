WITH demo AS (
    SELECT
        asset.tenant_id,
        asset.id AS asset_id,
        device.id AS device_id
    FROM assets asset
    JOIN devices device ON device.id = '20000000-0000-0000-0000-000000000002'
     AND device.tenant_id = asset.tenant_id
    WHERE asset.id = '30000000-0000-0000-0000-000000000002'
)
UPDATE asset_device_bindings binding
SET
    status = 'ended',
    effective_to = COALESCE(binding.effective_to, NOW()),
    removed_at = COALESCE(binding.removed_at, NOW()),
    notes = CONCAT_WS(E'\n', NULLIF(binding.notes, ''), 'Ended by v1.44 demo ingestion binding repair.'),
    metadata = binding.metadata || jsonb_build_object('v1_44_demo_repair', TRUE),
    updated_at = NOW()
FROM demo
WHERE binding.tenant_id = demo.tenant_id
  AND binding.status = 'active'
  AND binding.binding_role = 'primary_tracker'
  AND (binding.asset_id = demo.asset_id OR binding.device_id = demo.device_id)
  AND NOT (binding.asset_id = demo.asset_id AND binding.device_id = demo.device_id);

WITH demo AS (
    SELECT
        asset.tenant_id,
        asset.id AS asset_id,
        device.id AS device_id
    FROM assets asset
    JOIN devices device ON device.id = '20000000-0000-0000-0000-000000000002'
     AND device.tenant_id = asset.tenant_id
    WHERE asset.id = '30000000-0000-0000-0000-000000000002'
)
UPDATE asset_device_bindings binding
SET
    status = 'active',
    effective_to = NULL,
    removed_at = NULL,
    binding_role = 'primary_tracker',
    notes = CONCAT_WS(E'\n', NULLIF(binding.notes, ''), 'Activated by v1.44 demo ingestion binding repair.'),
    metadata = binding.metadata || jsonb_build_object('v1_44_demo_repair', TRUE),
    updated_at = NOW()
FROM demo
WHERE binding.tenant_id = demo.tenant_id
  AND binding.asset_id = demo.asset_id
  AND binding.device_id = demo.device_id
  AND binding.binding_role = 'primary_tracker';

INSERT INTO asset_device_bindings (
    id,
    tenant_id,
    asset_id,
    device_id,
    binding_role,
    status,
    effective_from,
    installed_at,
    notes,
    metadata,
    created_at,
    updated_at
)
SELECT
    '63000000-0000-0000-0000-000000000002'::uuid,
    demo.tenant_id,
    demo.asset_id,
    demo.device_id,
    'primary_tracker',
    'active',
    '2026-07-05 09:00:00+08'::timestamptz,
    '2026-07-05 09:00:00+08'::timestamptz,
    'v1.44 demo ingestion primary tracker binding for A1002.',
    jsonb_build_object('source', 'v1_44_demo_repair'),
    NOW(),
    NOW()
FROM (
    SELECT
        asset.tenant_id,
        asset.id AS asset_id,
        device.id AS device_id
    FROM assets asset
    JOIN devices device ON device.id = '20000000-0000-0000-0000-000000000002'
     AND device.tenant_id = asset.tenant_id
    WHERE asset.id = '30000000-0000-0000-0000-000000000002'
) demo
WHERE NOT EXISTS (
    SELECT 1
    FROM asset_device_bindings binding
    WHERE binding.tenant_id = demo.tenant_id
      AND binding.asset_id = demo.asset_id
      AND binding.device_id = demo.device_id
      AND binding.binding_role = 'primary_tracker'
);
