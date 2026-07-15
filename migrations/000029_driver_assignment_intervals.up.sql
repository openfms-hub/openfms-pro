CREATE EXTENSION IF NOT EXISTS btree_gist;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM driver_asset_assignments left_assignment
        JOIN driver_asset_assignments right_assignment
          ON right_assignment.tenant_id = left_assignment.tenant_id
         AND right_assignment.driver_id = left_assignment.driver_id
         AND right_assignment.id > left_assignment.id
         AND tstzrange(
               left_assignment.effective_from,
               COALESCE(left_assignment.effective_to, 'infinity'::timestamptz),
               '[)'
             ) && tstzrange(
               right_assignment.effective_from,
               COALESCE(right_assignment.effective_to, 'infinity'::timestamptz),
               '[)'
             )
    ) THEN
        RAISE EXCEPTION 'existing driver assignment intervals overlap';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM driver_asset_assignments left_assignment
        JOIN driver_asset_assignments right_assignment
          ON right_assignment.tenant_id = left_assignment.tenant_id
         AND right_assignment.asset_id = left_assignment.asset_id
         AND right_assignment.id > left_assignment.id
         AND tstzrange(
               left_assignment.effective_from,
               COALESCE(left_assignment.effective_to, 'infinity'::timestamptz),
               '[)'
             ) && tstzrange(
               right_assignment.effective_from,
               COALESCE(right_assignment.effective_to, 'infinity'::timestamptz),
               '[)'
             )
    ) THEN
        RAISE EXCEPTION 'existing asset assignment intervals overlap';
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'driver_assignments_no_driver_overlap'
          AND conrelid = 'driver_asset_assignments'::regclass
    ) THEN
        ALTER TABLE driver_asset_assignments
            ADD CONSTRAINT driver_assignments_no_driver_overlap
            EXCLUDE USING gist (
                tenant_id WITH =,
                driver_id WITH =,
                (tstzrange(
                    effective_from,
                    COALESCE(effective_to, 'infinity'::timestamptz),
                    '[)'
                )) WITH &&
            );
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'driver_assignments_no_asset_overlap'
          AND conrelid = 'driver_asset_assignments'::regclass
    ) THEN
        ALTER TABLE driver_asset_assignments
            ADD CONSTRAINT driver_assignments_no_asset_overlap
            EXCLUDE USING gist (
                tenant_id WITH =,
                asset_id WITH =,
                (tstzrange(
                    effective_from,
                    COALESCE(effective_to, 'infinity'::timestamptz),
                    '[)'
                )) WITH &&
            );
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_driver_assignments_tenant_effective_from
    ON driver_asset_assignments (tenant_id, effective_from DESC);

CREATE INDEX IF NOT EXISTS idx_driver_assignments_tenant_effective_to
    ON driver_asset_assignments (tenant_id, effective_to DESC)
    WHERE effective_to IS NOT NULL;
