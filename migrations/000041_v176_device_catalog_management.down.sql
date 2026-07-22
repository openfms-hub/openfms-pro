DROP INDEX IF EXISTS idx_device_vendors_status;

ALTER TABLE device_vendors
    DROP COLUMN IF EXISTS status;
