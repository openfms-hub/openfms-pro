ALTER TABLE device_vendors
    ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive'));

CREATE INDEX IF NOT EXISTS idx_device_vendors_status
    ON device_vendors (status);
