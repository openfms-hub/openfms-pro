ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_type_check;

ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_command_type_check;

ALTER TABLE asset_commands
    ADD CONSTRAINT asset_commands_type_check
    CHECK (command_type IN ('request_location_once', 'set_position_report_interval', 'start_live_video'));

DROP INDEX IF EXISTS idx_media_streams_stop_command;

ALTER TABLE media_streams
    DROP COLUMN IF EXISTS stop_command_id;
