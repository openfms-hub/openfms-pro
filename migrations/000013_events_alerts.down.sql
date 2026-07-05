DROP TABLE IF EXISTS alert_events;
DROP TABLE IF EXISTS alerts;
DROP TABLE IF EXISTS alert_rule_scopes;
DROP TABLE IF EXISTS alert_rules;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS event_types;

DO $$
BEGIN
    IF to_regclass('public.alerts') IS NULL
       AND to_regclass('public.legacy_alerts') IS NOT NULL
    THEN
        ALTER TABLE legacy_alerts RENAME TO alerts;
    END IF;
END $$;
