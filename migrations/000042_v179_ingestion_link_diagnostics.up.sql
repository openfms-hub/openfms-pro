CREATE TABLE IF NOT EXISTS ingestion_link_snapshots (
    tenant_id                 UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    protocol                  VARCHAR(32) NOT NULL,
    observed_device_id        VARCHAR(128) NOT NULL,
    identity_type             VARCHAR(32) NOT NULL DEFAULT 'protocol_device_id',
    connection_status         VARCHAR(16) NOT NULL DEFAULT 'unknown'
        CHECK (connection_status IN ('online', 'offline', 'unknown')),
    remote_addr               VARCHAR(255),
    last_connection_id        VARCHAR(64),
    connection_event_at       TIMESTAMPTZ,
    last_connected_at         TIMESTAMPTZ,
    last_disconnected_at      TIMESTAMPTZ,
    last_protocol_message_at  TIMESTAMPTZ,
    last_gateway_publish_at   TIMESTAMPTZ,
    last_telemetry_written_at TIMESTAMPTZ,
    last_message_id           VARCHAR(32),
    last_error_at             TIMESTAMPTZ,
    last_error_stage          VARCHAR(64),
    last_error_summary        VARCHAR(512),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, protocol, observed_device_id)
);

CREATE INDEX IF NOT EXISTS idx_ingestion_link_snapshots_updated
    ON ingestion_link_snapshots (tenant_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_ingestion_link_snapshots_status
    ON ingestion_link_snapshots (tenant_id, connection_status, updated_at DESC);
