DELETE FROM role_permissions role_permission
USING permissions permission
WHERE role_permission.permission_id = permission.id
  AND permission.code = 'audit:read';

DELETE FROM permissions
WHERE code = 'audit:read';
