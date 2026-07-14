-- Remove only untouched, unreferenced records created by migration 25.
DELETE FROM organizations organization
WHERE organization.id IN (
        '71000000-0000-0000-0000-000000000001'::uuid,
        '71000000-0000-0000-0000-000000000002'::uuid
    )
  AND organization.metadata = '{"source":"organization_management_demo","migration":25}'::jsonb
  AND organization.updated_at = '2026-07-14 00:00:00+08'::timestamptz
  AND (
      (organization.id = '71000000-0000-0000-0000-000000000001'::uuid
       AND organization.parent_id = '10000000-0000-0000-0000-000000000001'::uuid
       AND organization.name = '浦东运营部'
       AND organization.code = 'PD-OPS')
      OR
      (organization.id = '71000000-0000-0000-0000-000000000002'::uuid
       AND organization.parent_id = '10000000-0000-0000-0000-000000000002'::uuid
       AND organization.name = '顺义运营部'
       AND organization.code = 'SY-OPS')
  )
  AND organization.type = 'department'
  AND organization.status = 'active'
  AND NOT EXISTS (SELECT 1 FROM organizations child WHERE child.parent_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM assets resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM asset_groups resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM devices resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM telemetry_observations resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM geofences resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM places resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM persons resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (
      SELECT 1 FROM account_roles resource
      WHERE resource.scope_type = 'organization' AND resource.scope_id = organization.id
  )
  AND NOT EXISTS (
      SELECT 1 FROM alert_rule_scopes resource
      WHERE resource.scope_type = 'organization' AND resource.scope_id = organization.id
  )
  AND NOT EXISTS (
      SELECT 1 FROM geofence_scopes resource
      WHERE resource.scope_type = 'organization' AND resource.scope_id = organization.id
  );

DELETE FROM organizations organization
WHERE organization.id = '71000000-0000-0000-0000-000000000003'::uuid
  AND organization.metadata = '{"source":"organization_management_demo","migration":25}'::jsonb
  AND organization.updated_at = '2026-07-14 00:00:00+08'::timestamptz
  AND organization.parent_id = (
      SELECT root.id
      FROM organizations root
      JOIN tenants tenant ON tenant.id = root.tenant_id
      WHERE tenant.slug = 'default' AND root.code = 'root'
  )
  AND organization.name = '生命周期验收组织'
  AND organization.code = 'LIFECYCLE-TEST'
  AND organization.type = 'project'
  AND organization.status = 'active'
  AND NOT EXISTS (SELECT 1 FROM organizations child WHERE child.parent_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM assets resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM asset_groups resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM devices resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM telemetry_observations resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM geofences resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM places resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (SELECT 1 FROM persons resource WHERE resource.org_id = organization.id)
  AND NOT EXISTS (
      SELECT 1 FROM account_roles resource
      WHERE resource.scope_type = 'organization' AND resource.scope_id = organization.id
  )
  AND NOT EXISTS (
      SELECT 1 FROM alert_rule_scopes resource
      WHERE resource.scope_type = 'organization' AND resource.scope_id = organization.id
  )
  AND NOT EXISTS (
      SELECT 1 FROM geofence_scopes resource
      WHERE resource.scope_type = 'organization' AND resource.scope_id = organization.id
  );
