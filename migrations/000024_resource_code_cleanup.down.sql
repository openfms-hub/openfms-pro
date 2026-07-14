UPDATE assets
SET code = 'vehicle-' || REPLACE(id::text, '-', ''),
    updated_at = NOW()
WHERE tenant_id = (SELECT id FROM tenants WHERE slug = 'default')
  AND (id, code) IN (
      ('30000000-0000-0000-0000-000000000001'::uuid, 'A1001'),
      ('30000000-0000-0000-0000-000000000002'::uuid, 'A1002'),
      ('30000000-0000-0000-0000-000000000003'::uuid, 'B2001')
  );

WITH fleet_code_changes AS (
    SELECT
        organization.id,
        organization.tenant_id,
        organization.path AS old_path,
        root.path || '/fleet-' || REPLACE(organization.id::text, '-', '') AS new_path,
        'fleet-' || REPLACE(organization.id::text, '-', '') AS new_code
    FROM organizations organization
    JOIN organizations root
      ON root.tenant_id = organization.tenant_id
     AND root.code = 'root'
    JOIN tenants tenant ON tenant.id = organization.tenant_id AND tenant.slug = 'default'
    WHERE (organization.id, organization.code) IN (
        ('10000000-0000-0000-0000-000000000001'::uuid, 'FLEET-SH'),
        ('10000000-0000-0000-0000-000000000002'::uuid, 'FLEET-BJ')
    )
)
UPDATE organizations descendant
SET code = CASE WHEN descendant.id = changes.id THEN changes.new_code ELSE descendant.code END,
    path = changes.new_path || SUBSTRING(descendant.path FROM LENGTH(changes.old_path) + 1),
    updated_at = NOW()
FROM fleet_code_changes changes
WHERE descendant.tenant_id = changes.tenant_id
  AND (descendant.path = changes.old_path OR descendant.path LIKE changes.old_path || '/%');
