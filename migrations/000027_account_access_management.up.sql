ALTER TABLE accounts
    ADD COLUMN IF NOT EXISTS auth_version INTEGER NOT NULL DEFAULT 1;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'accounts_auth_version_check'
    ) THEN
        ALTER TABLE accounts
            ADD CONSTRAINT accounts_auth_version_check CHECK (auth_version > 0);
    END IF;
END $$;

ALTER TABLE roles
    ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'active';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'roles_status_check'
    ) THEN
        ALTER TABLE roles
            ADD CONSTRAINT roles_status_check CHECK (status IN ('active', 'archived'));
    END IF;
END $$;

DROP INDEX IF EXISTS idx_roles_tenant_uuid_code;
CREATE UNIQUE INDEX IF NOT EXISTS uq_roles_tenant_uuid_code
    ON roles (tenant_uuid, code)
    WHERE tenant_uuid IS NOT NULL AND code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid_status
    ON roles (tenant_uuid, status);

UPDATE roles role
SET is_system = TRUE,
    description = COALESCE(
        NULLIF(role.description, ''),
        CASE role.code
            WHEN 'admin' THEN 'Full tenant administration'
            WHEN 'operator' THEN 'Fleet operations within assigned scope'
            WHEN 'viewer' THEN 'Read-only fleet visibility within assigned scope'
        END
    ),
    updated_at = NOW()
FROM tenants tenant
WHERE role.tenant_uuid = tenant.id
  AND tenant.slug = 'default'
  AND role.code IN ('admin', 'operator', 'viewer')
  AND (NOT role.is_system OR NULLIF(role.description, '') IS NULL);
