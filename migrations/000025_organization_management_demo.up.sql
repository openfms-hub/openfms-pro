-- Extend the default demo tenant with a three-level organization hierarchy.
-- Existing fleet identities and asset assignments remain unchanged.
WITH parent AS (
    SELECT organization.id, organization.tenant_id, organization.path, organization.depth
    FROM organizations organization
    JOIN tenants tenant ON tenant.id = organization.tenant_id
    WHERE tenant.slug = 'default'
      AND organization.id = '10000000-0000-0000-0000-000000000001'::uuid
)
INSERT INTO organizations (
    id,
    tenant_id,
    parent_id,
    name,
    code,
    type,
    status,
    path,
    depth,
    sort_order,
    metadata,
    created_at,
    updated_at
)
SELECT
    '71000000-0000-0000-0000-000000000001'::uuid,
    parent.tenant_id,
    parent.id,
    '浦东运营部',
    'PD-OPS',
    'department',
    'active',
    parent.path || '/PD-OPS',
    parent.depth + 1,
    10,
    '{"source":"organization_management_demo","migration":25}'::jsonb,
    '2026-07-14 00:00:00+08'::timestamptz,
    '2026-07-14 00:00:00+08'::timestamptz
FROM parent
ON CONFLICT DO NOTHING;

WITH parent AS (
    SELECT organization.id, organization.tenant_id, organization.path, organization.depth
    FROM organizations organization
    JOIN tenants tenant ON tenant.id = organization.tenant_id
    WHERE tenant.slug = 'default'
      AND organization.id = '10000000-0000-0000-0000-000000000002'::uuid
)
INSERT INTO organizations (
    id,
    tenant_id,
    parent_id,
    name,
    code,
    type,
    status,
    path,
    depth,
    sort_order,
    metadata,
    created_at,
    updated_at
)
SELECT
    '71000000-0000-0000-0000-000000000002'::uuid,
    parent.tenant_id,
    parent.id,
    '顺义运营部',
    'SY-OPS',
    'department',
    'active',
    parent.path || '/SY-OPS',
    parent.depth + 1,
    10,
    '{"source":"organization_management_demo","migration":25}'::jsonb,
    '2026-07-14 00:00:00+08'::timestamptz,
    '2026-07-14 00:00:00+08'::timestamptz
FROM parent
ON CONFLICT DO NOTHING;

WITH parent AS (
    SELECT organization.id, organization.tenant_id, organization.path, organization.depth
    FROM organizations organization
    JOIN tenants tenant ON tenant.id = organization.tenant_id
    WHERE tenant.slug = 'default'
      AND organization.code = 'root'
)
INSERT INTO organizations (
    id,
    tenant_id,
    parent_id,
    name,
    code,
    type,
    status,
    path,
    depth,
    sort_order,
    metadata,
    created_at,
    updated_at
)
SELECT
    '71000000-0000-0000-0000-000000000003'::uuid,
    parent.tenant_id,
    parent.id,
    '生命周期验收组织',
    'LIFECYCLE-TEST',
    'project',
    'active',
    parent.path || '/LIFECYCLE-TEST',
    parent.depth + 1,
    90,
    '{"source":"organization_management_demo","migration":25}'::jsonb,
    '2026-07-14 00:00:00+08'::timestamptz,
    '2026-07-14 00:00:00+08'::timestamptz
FROM parent
ON CONFLICT DO NOTHING;
