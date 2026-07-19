ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_type_check;

ALTER TABLE asset_commands
    ADD CONSTRAINT asset_commands_type_check
    CHECK (command_type IN ('request_location_once', 'set_position_report_interval'));
