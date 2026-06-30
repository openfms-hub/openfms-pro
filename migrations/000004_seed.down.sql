DELETE FROM user_roles WHERE user_id IN (SELECT id FROM users WHERE username = 'admin');
DELETE FROM role_permissions WHERE role_id IN (SELECT id FROM roles WHERE tenant_id = 'default');
DELETE FROM permissions;
DELETE FROM roles WHERE tenant_id = 'default';
DELETE FROM users WHERE username = 'admin';
