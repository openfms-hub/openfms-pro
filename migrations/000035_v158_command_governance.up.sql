ALTER TABLE asset_commands
    DROP CONSTRAINT IF EXISTS asset_commands_status_check;

ALTER TABLE asset_commands
    ADD CONSTRAINT asset_commands_status_check
    CHECK (status IN ('queued', 'dispatching', 'retrying', 'sent', 'acknowledged', 'succeeded', 'failed', 'timeout', 'cancelled'));
