INSERT INTO event_types (code, name, category, default_severity, is_system, metadata)
VALUES
    ('positioning_fault', 'Positioning Fault', 'device', 'warning', TRUE, '{"source":"v1_69_jtt808_alarm"}'::jsonb)
ON CONFLICT (code) DO UPDATE
SET name = EXCLUDED.name,
    category = EXCLUDED.category,
    default_severity = EXCLUDED.default_severity,
    metadata = event_types.metadata || EXCLUDED.metadata,
    updated_at = NOW();
