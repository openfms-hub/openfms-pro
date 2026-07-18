UPDATE asset_device_bindings
SET
    status = 'ended',
    effective_to = COALESCE(effective_to, NOW()),
    removed_at = COALESCE(removed_at, NOW()),
    updated_at = NOW()
WHERE id = '63000000-0000-0000-0000-000000000002'
  AND metadata ->> 'source' = 'v1_44_demo_repair';
