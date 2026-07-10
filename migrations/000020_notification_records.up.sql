CREATE TABLE IF NOT EXISTS notification_records (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    account_id   UUID REFERENCES accounts(id) ON DELETE CASCADE,
    alert_id     UUID REFERENCES alerts(id) ON DELETE CASCADE,
    rule_id      UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
    channel      VARCHAR(32) NOT NULL
        CHECK (channel IN ('web', 'email', 'sms')),
    status       VARCHAR(32) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'delivered', 'read', 'skipped', 'failed')),
    title        VARCHAR(255) NOT NULL,
    body         TEXT,
    payload      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at TIMESTAMPTZ,
    read_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_notification_records_tenant_account_status_created
    ON notification_records (tenant_id, account_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notification_records_tenant_alert_created
    ON notification_records (tenant_id, alert_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notification_records_tenant_channel_status_created
    ON notification_records (tenant_id, channel, status, created_at DESC);
