CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";
-- TimescaleDB extension must be installed on the TimescaleDB instance
-- For single-DB setups, enable here. For split setups, telemetry migration handles it
DO $$ BEGIN
    CREATE EXTENSION IF NOT EXISTS "timescaledb";
EXCEPTION WHEN OTHERS THEN
    -- TimescaleDB not available (e.g., plain PG), hypertable creation will be skipped
END $$;
