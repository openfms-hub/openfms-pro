INSERT INTO permissions (name, description, code, module)
VALUES ('audit:read', 'Read audit logs', 'audit:read', 'audit')
ON CONFLICT (name) DO UPDATE
SET
    code = EXCLUDED.code,
    module = EXCLUDED.module,
    description = EXCLUDED.description;

INSERT INTO role_permissions (role_id, permission_id)
SELECT role.id, permission.id
FROM roles role
JOIN permissions permission
  ON permission.code = 'audit:read'
WHERE role.code = 'admin'
ON CONFLICT DO NOTHING;
