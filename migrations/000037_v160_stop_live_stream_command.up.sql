ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_type_check;

ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_command_type_check;

ALTER TABLE asset_commands
    ADD CONSTRAINT asset_commands_type_check
    CHECK (command_type IN ('request_location_once', 'set_position_report_interval', 'start_live_video', 'stop_live_video'));

ALTER TABLE media_streams
    ADD COLUMN IF NOT EXISTS stop_command_id UUID REFERENCES asset_commands(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_media_streams_stop_command
    ON media_streams (tenant_id, stop_command_id)
    WHERE stop_command_id IS NOT NULL;
