-- OpenFMS P0 cleanup.
--
-- The project is still an MVP/demo and old MVP data is not preserved as a
-- formal migration asset. The runtime baseline after this migration is:
-- empty database + target schema + demo seed v2.

DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS vehicles;
DROP TABLE IF EXISTS legacy_alerts;
DROP TABLE IF EXISTS fleets;
DROP TABLE IF EXISTS telemetry;
DROP TABLE IF EXISTS users;

DROP TABLE IF EXISTS legacy_geofences;
DROP TABLE IF EXISTS legacy_devices;

DROP INDEX IF EXISTS idx_roles_tenant_uuid_code;
DROP INDEX IF EXISTS idx_roles_tenant_uuid;

ALTER TABLE roles
    DROP COLUMN IF EXISTS tenant_id;

CREATE UNIQUE INDEX IF NOT EXISTS uq_roles_tenant_uuid_code
    ON roles (tenant_uuid, code)
    WHERE tenant_uuid IS NOT NULL AND code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_roles_tenant_uuid
    ON roles (tenant_uuid);
