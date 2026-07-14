-- Organization-scoped demo operators can inspect their authorized subtree.
-- Structure changes still require organization:write and tenant scope.
INSERT INTO role_permissions (role_id, permission_id)
SELECT role.id, permission.id
FROM roles role
JOIN tenants tenant
  ON tenant.id = role.tenant_uuid
 AND tenant.slug = 'default'
JOIN permissions permission
  ON permission.code = 'organization:read'
WHERE role.code = 'operator'
ON CONFLICT DO NOTHING;
