DROP TABLE IF EXISTS device_sim_bindings;
DROP TABLE IF EXISTS sims;
DROP TABLE IF EXISTS device_sessions;
DROP TABLE IF EXISTS device_components;
DROP TABLE IF EXISTS device_capabilities;
DROP TABLE IF EXISTS device_identities;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS device_models;
DROP TABLE IF EXISTS device_vendors;

DO $$
BEGIN
    IF to_regclass('public.devices') IS NULL
       AND to_regclass('public.legacy_devices') IS NOT NULL
    THEN
        ALTER TABLE legacy_devices RENAME TO devices;
    END IF;
END $$;
