-- Do not use this rollback after archived roles or auth-version invalidation
-- have become production history. It is intended for migration verification.
UPDATE roles role
SET is_system = FALSE,
    updated_at = NOW()
FROM tenants tenant
WHERE role.tenant_uuid = tenant.id
  AND tenant.slug = 'default'
  AND role.code IN ('admin', 'operator', 'viewer');

DROP INDEX IF EXISTS idx_roles_tenant_uuid_status;
DROP INDEX IF EXISTS uq_roles_tenant_uuid_code;
CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid_code
    ON roles (tenant_uuid, code);

ALTER TABLE roles DROP CONSTRAINT IF EXISTS roles_status_check;
ALTER TABLE roles DROP COLUMN IF EXISTS status;

ALTER TABLE accounts DROP CONSTRAINT IF EXISTS accounts_auth_version_check;
ALTER TABLE accounts DROP COLUMN IF EXISTS auth_version;
