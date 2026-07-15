ALTER TABLE driver_asset_assignments
    DROP CONSTRAINT IF EXISTS driver_assignments_no_driver_overlap;

ALTER TABLE driver_asset_assignments
    DROP CONSTRAINT IF EXISTS driver_assignments_no_asset_overlap;

DROP INDEX IF EXISTS idx_driver_assignments_tenant_effective_from;
DROP INDEX IF EXISTS idx_driver_assignments_tenant_effective_to;
