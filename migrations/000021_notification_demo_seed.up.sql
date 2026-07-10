INSERT INTO notification_records (
    tenant_id,
    alert_id,
    rule_id,
    channel,
    status,
    title,
    body,
    payload,
    created_at
)
SELECT
    alert.tenant_id,
    alert.id,
    alert.rule_id,
    'web',
    'pending',
    alert.title,
    COALESCE(alert.description, ''),
    jsonb_build_object(
        'alert_type', alert.type,
        'severity', alert.severity,
        'web_sound', true,
        'source', 'demo_seed_v2'
    ),
    NOW()
FROM alerts alert
WHERE alert.id = '67000000-0000-0000-0000-000000000002'
  AND NOT EXISTS (
      SELECT 1
      FROM notification_records notification
      WHERE notification.tenant_id = alert.tenant_id
        AND notification.alert_id = alert.id
        AND notification.channel = 'web'
        AND notification.payload->>'source' = 'demo_seed_v2'
  );
