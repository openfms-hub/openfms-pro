DELETE FROM device_identities
WHERE protocol = 'jtt1078'
  AND identity_type = 'terminal_id'
  AND normalized_value = '860000000002'
  AND device_id = '20000000-0000-0000-0000-000000000004';

UPDATE media_streams
SET status = 'failed',
    updated_at = NOW()
WHERE status IN ('requested', 'stopping', 'expired');

ALTER TABLE media_streams
    DROP COLUMN IF EXISTS failure_reason,
    DROP COLUMN IF EXISTS expires_at,
    DROP COLUMN IF EXISTS requested_by,
    DROP COLUMN IF EXISTS command_id,
    DROP COLUMN IF EXISTS asset_id;

ALTER TABLE media_streams
    DROP CONSTRAINT IF EXISTS media_streams_status_check;

ALTER TABLE media_streams
    ADD CONSTRAINT media_streams_status_check
    CHECK (status IN ('starting', 'active', 'stopped', 'failed'));

ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_type_check;

ALTER TABLE asset_commands
    ADD CONSTRAINT asset_commands_type_check
    CHECK (command_type IN ('request_location_once', 'set_position_report_interval'));
