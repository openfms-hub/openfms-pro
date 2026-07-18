INSERT INTO event_types (code, name, category, default_severity, is_system, metadata)
VALUES
    ('sos', 'SOS', 'device', 'critical', TRUE, '{"source":"v1_45_jtt808_alarm"}'::jsonb),
    ('power_off', 'Power Off', 'device', 'critical', TRUE, '{"source":"v1_45_jtt808_alarm"}'::jsonb),
    ('vibration', 'Vibration', 'device', 'warning', TRUE, '{"source":"v1_45_jtt808_alarm"}'::jsonb)
ON CONFLICT (code) DO UPDATE
SET
    name = EXCLUDED.name,
    category = EXCLUDED.category,
    default_severity = EXCLUDED.default_severity,
    metadata = event_types.metadata || EXCLUDED.metadata,
    updated_at = NOW();
