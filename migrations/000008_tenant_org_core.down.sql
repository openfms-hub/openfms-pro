DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS account_roles;
DROP TABLE IF EXISTS accounts;

DROP INDEX IF EXISTS idx_roles_tenant_uuid_code;
DROP INDEX IF EXISTS idx_roles_tenant_uuid;
DROP INDEX IF EXISTS uq_permissions_code;
DROP INDEX IF EXISTS idx_permissions_module;

ALTER TABLE users DROP COLUMN IF EXISTS tenant_uuid;
ALTER TABLE roles DROP COLUMN IF EXISTS tenant_uuid;
ALTER TABLE roles DROP COLUMN IF EXISTS updated_at;
ALTER TABLE roles DROP COLUMN IF EXISTS is_system;
ALTER TABLE roles DROP COLUMN IF EXISTS description;
ALTER TABLE roles DROP COLUMN IF EXISTS code;
ALTER TABLE permissions DROP COLUMN IF EXISTS module;
ALTER TABLE permissions DROP COLUMN IF EXISTS code;

DROP TABLE IF EXISTS organizations;
DROP TABLE IF EXISTS tenants;
