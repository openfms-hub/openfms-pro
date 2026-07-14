-- Demo records use readable business codes. The UUID remains the internal identity.
UPDATE assets asset
SET code = codes.new_code,
    updated_at = NOW()
FROM (
    VALUES
        ('30000000-0000-0000-0000-000000000001'::uuid, 'A1001'),
        ('30000000-0000-0000-0000-000000000002'::uuid, 'A1002'),
        ('30000000-0000-0000-0000-000000000003'::uuid, 'B2001')
) AS codes(id, new_code)
WHERE asset.id = codes.id
  AND asset.tenant_id = (SELECT id FROM tenants WHERE slug = 'default')
  AND asset.code = 'vehicle-' || REPLACE(asset.id::text, '-', '')
  AND NOT EXISTS (
      SELECT 1
      FROM assets conflict
      WHERE conflict.tenant_id = asset.tenant_id
        AND conflict.code = codes.new_code
        AND conflict.id <> asset.id
  );

WITH fleet_code_changes AS (
    SELECT
        organization.id,
        organization.tenant_id,
        organization.path AS old_path,
        root.path || '/' || codes.new_code AS new_path,
        codes.new_code
    FROM organizations organization
    JOIN organizations root
      ON root.tenant_id = organization.tenant_id
     AND root.code = 'root'
    JOIN (
        VALUES
            ('10000000-0000-0000-0000-000000000001'::uuid, 'FLEET-SH'),
            ('10000000-0000-0000-0000-000000000002'::uuid, 'FLEET-BJ')
    ) AS codes(id, new_code) ON codes.id = organization.id
    JOIN tenants tenant ON tenant.id = organization.tenant_id AND tenant.slug = 'default'
    WHERE organization.code = 'fleet-' || REPLACE(organization.id::text, '-', '')
      AND NOT EXISTS (
          SELECT 1
          FROM organizations conflict
          WHERE conflict.tenant_id = organization.tenant_id
            AND conflict.code = codes.new_code
            AND conflict.id <> organization.id
      )
)
UPDATE organizations descendant
SET code = CASE WHEN descendant.id = changes.id THEN changes.new_code ELSE descendant.code END,
    path = changes.new_path || SUBSTRING(descendant.path FROM LENGTH(changes.old_path) + 1),
    updated_at = NOW()
FROM fleet_code_changes changes
WHERE descendant.tenant_id = changes.tenant_id
  AND (descendant.path = changes.old_path OR descendant.path LIKE changes.old_path || '/%');
