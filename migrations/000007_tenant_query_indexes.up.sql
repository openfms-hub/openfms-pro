CREATE INDEX IF NOT EXISTS idx_telemetry_tenant_device_ts ON telemetry (tenant_id, device_id, ts DESC);
CREATE INDEX IF NOT EXISTS idx_alerts_tenant_device_ts ON alerts (tenant_id, device_id, ts DESC);
