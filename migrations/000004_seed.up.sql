INSERT INTO users (username, password_hash, email, display_name, tenant_id)
VALUES ('admin', '$2a$10$R2yWYk2lc9nI1Pl931qKTe0IR3nClLdF66x7Z6c9Ng/LTzJpmhfyG', 'admin@openfms.local', 'Administrator', 'default')
ON CONFLICT (username) DO NOTHING;

INSERT INTO roles (name, tenant_id) VALUES
    ('admin', 'default'),
    ('operator', 'default'),
    ('viewer', 'default')
ON CONFLICT DO NOTHING;

INSERT INTO permissions (name, description) VALUES
    ('device:read',    'Read devices'),
    ('device:write',   'Write devices'),
    ('vehicle:read',   'Read vehicles'),
    ('vehicle:write',  'Write vehicles'),
    ('fleet:read',     'Read fleets'),
    ('fleet:write',    'Write fleets'),
    ('telemetry:read', 'Read telemetry'),
    ('alert:read',     'Read alerts'),
    ('alert:write',    'Write alerts'),
    ('geofence:read',  'Read geofences'),
    ('geofence:write', 'Write geofences'),
    ('user:read',      'Read users'),
    ('user:write',     'Write users'),
    ('role:read',      'Read roles'),
    ('role:write',     'Write roles')
ON CONFLICT (name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin' AND r.tenant_id = 'default'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.name IN (
    'device:read', 'vehicle:read', 'fleet:read', 'telemetry:read',
    'alert:read', 'geofence:read', 'alert:write'
)
WHERE r.name = 'operator' AND r.tenant_id = 'default'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.name IN (
    'device:read', 'vehicle:read', 'fleet:read', 'telemetry:read',
    'alert:read', 'geofence:read', 'user:read', 'role:read'
)
WHERE r.name = 'viewer' AND r.tenant_id = 'default'
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.name = 'admin' AND r.tenant_id = 'default'
WHERE u.username = 'admin' AND u.tenant_id = 'default'
ON CONFLICT DO NOTHING;
