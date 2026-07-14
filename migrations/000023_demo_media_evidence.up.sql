UPDATE media_objects
SET metadata = metadata || jsonb_build_object(
    'preview_uri', 'demo://adas-forward-collision-preview.jpg',
    'preview_kind', 'image'
)
WHERE id = '68000000-0000-0000-0000-000000000001'::uuid;

INSERT INTO media_objects (
    id,
    tenant_id,
    asset_id,
    device_id,
    driver_id,
    event_id,
    alert_id,
    channel_id,
    media_type,
    storage_uri,
    started_at,
    ended_at,
    duration_seconds,
    metadata,
    created_at
)
SELECT
    '68000000-0000-0000-0000-000000000002'::uuid,
    channel.tenant_id,
    '30000000-0000-0000-0000-000000000002'::uuid,
    channel.device_id,
    '61000000-0000-0000-0000-000000000002'::uuid,
    '67000000-0000-0000-0000-000000000001'::uuid,
    '67000000-0000-0000-0000-000000000002'::uuid,
    channel.id,
    'snapshot',
    'demo://unavailable/adas-cabin-snapshot.jpg',
    '2026-07-05 10:20:00+08'::timestamptz,
    NULL,
    NULL,
    jsonb_build_object(
        'source', 'demo_media_evidence',
        'resolution', '720p',
        'quality', 'device_pending'
    ),
    '2026-07-05 10:20:01+08'::timestamptz
FROM media_channels channel
WHERE channel.id = '64500000-0000-0000-0000-000000000002'::uuid
ON CONFLICT (id) DO UPDATE
SET
    tenant_id = EXCLUDED.tenant_id,
    asset_id = EXCLUDED.asset_id,
    device_id = EXCLUDED.device_id,
    driver_id = EXCLUDED.driver_id,
    event_id = EXCLUDED.event_id,
    alert_id = EXCLUDED.alert_id,
    channel_id = EXCLUDED.channel_id,
    media_type = EXCLUDED.media_type,
    storage_uri = EXCLUDED.storage_uri,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    duration_seconds = EXCLUDED.duration_seconds,
    metadata = EXCLUDED.metadata;
