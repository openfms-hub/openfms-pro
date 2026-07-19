ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_type_check;

ALTER TABLE asset_commands
    ADD CONSTRAINT asset_commands_type_check
    CHECK (command_type IN ('request_location_once', 'set_position_report_interval', 'start_live_video'));

ALTER TABLE media_streams
    DROP CONSTRAINT IF EXISTS media_streams_status_check;

ALTER TABLE media_streams
    ADD CONSTRAINT media_streams_status_check
    CHECK (status IN ('requested', 'starting', 'active', 'stopping', 'stopped', 'failed', 'expired'));

ALTER TABLE media_streams
    ADD COLUMN IF NOT EXISTS asset_id UUID REFERENCES assets(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS command_id UUID REFERENCES asset_commands(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS requested_by UUID REFERENCES accounts(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS failure_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_media_streams_asset_status
    ON media_streams (tenant_id, asset_id, status)
    WHERE asset_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_media_streams_command
    ON media_streams (tenant_id, command_id)
    WHERE command_id IS NOT NULL;

INSERT INTO device_identities (
    tenant_id,
    device_id,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    status,
    first_seen_at,
    last_seen_at,
    verified_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    device.tenant_id,
    device.id,
    'jtt1078',
    'terminal_id',
    '860000000002',
    '860000000002',
    'verified',
    NOW(),
    NOW(),
    NOW(),
    jsonb_build_object('source', 'v159_live_stream_demo', 'purpose', 'jtt1078_live_video_command'),
    NOW(),
    NOW()
FROM devices device
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE
SET
    device_id = EXCLUDED.device_id,
    status = 'verified',
    raw_value = EXCLUDED.raw_value,
    last_seen_at = EXCLUDED.last_seen_at,
    verified_at = COALESCE(device_identities.verified_at, EXCLUDED.verified_at),
    metadata = EXCLUDED.metadata,
    updated_at = NOW();
