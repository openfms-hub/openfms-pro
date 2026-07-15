-- Organization-scoped demo operators can inspect drivers in their authorized subtree.
-- Driver mutations still require person:write, which remains admin-only by default.
INSERT INTO role_permissions (role_id, permission_id)
SELECT role.id, permission.id
FROM roles role
JOIN tenants tenant
  ON tenant.id = role.tenant_uuid
 AND tenant.slug = 'default'
JOIN permissions permission
  ON permission.code = 'person:read'
WHERE role.code = 'operator'
ON CONFLICT DO NOTHING;
