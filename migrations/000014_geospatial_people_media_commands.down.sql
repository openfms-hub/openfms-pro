ALTER TABLE alerts DROP CONSTRAINT IF EXISTS fk_alerts_driver;
ALTER TABLE events DROP CONSTRAINT IF EXISTS fk_events_driver;

DROP TABLE IF EXISTS command_responses;
DROP TABLE IF EXISTS command_attempts;
DROP TABLE IF EXISTS commands;
DROP TABLE IF EXISTS media_streams;
DROP TABLE IF EXISTS media_objects;
DROP TABLE IF EXISTS media_channels;
DROP TABLE IF EXISTS driver_asset_assignments;
DROP TABLE IF EXISTS drivers;
DROP TABLE IF EXISTS persons;
DROP TABLE IF EXISTS places;
DROP TABLE IF EXISTS geofence_scopes;
DROP TABLE IF EXISTS geofences;

DO $$
BEGIN
    IF to_regclass('public.geofences') IS NULL
       AND to_regclass('public.legacy_geofences') IS NOT NULL
    THEN
        ALTER TABLE legacy_geofences RENAME TO geofences;
    END IF;
END $$;
