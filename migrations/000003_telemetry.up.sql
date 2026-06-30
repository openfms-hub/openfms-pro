CREATE TABLE IF NOT EXISTS telemetry (
    device_id   VARCHAR(64) NOT NULL,
    ts          TIMESTAMPTZ NOT NULL,
    lat         DOUBLE PRECISION NOT NULL,
    lng         DOUBLE PRECISION NOT NULL,
    speed       DOUBLE PRECISION DEFAULT 0,
    heading     DOUBLE PRECISION DEFAULT 0,
    altitude    DOUBLE PRECISION DEFAULT 0,
    ignition    BOOLEAN DEFAULT FALSE,
    odometer    DOUBLE PRECISION DEFAULT 0,
    fuel_level  DOUBLE PRECISION,
    temperature DOUBLE PRECISION,
    satellites  INTEGER DEFAULT 0,
    alarms      JSONB,
    raw_protocol VARCHAR(32),
    tenant_id   VARCHAR(64) NOT NULL DEFAULT 'default'
);
SELECT create_hypertable('telemetry', 'ts', if_not_exists => TRUE);
CREATE INDEX IF NOT EXISTS idx_telemetry_device_ts ON telemetry (device_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_telemetry_tenant_ts ON telemetry (tenant_id, ts DESC);
