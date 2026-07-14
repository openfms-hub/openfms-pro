DELETE FROM role_permissions role_permission
USING roles role, tenants tenant, permissions permission
WHERE role_permission.role_id = role.id
  AND role_permission.permission_id = permission.id
  AND role.tenant_uuid = tenant.id
  AND tenant.slug = 'default'
  AND role.code = 'operator'
  AND permission.code = 'organization:read';
