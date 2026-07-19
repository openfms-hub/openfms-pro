CREATE TABLE IF NOT EXISTS asset_commands (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE RESTRICT,
    command_type VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'queued',
    params JSONB NOT NULL DEFAULT '{}'::jsonb,
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    failure_reason TEXT,
    protocol VARCHAR(64),
    protocol_command VARCHAR(128),
    correlation_id VARCHAR(128),
    client_request_id VARCHAR(128),
    created_by UUID REFERENCES accounts(id) ON DELETE SET NULL,
    queued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ,
    acknowledged_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT asset_commands_status_check CHECK (status IN ('queued', 'dispatching', 'sent', 'acknowledged', 'succeeded', 'failed', 'timeout', 'cancelled')),
    CONSTRAINT asset_commands_type_check CHECK (command_type IN ('request_location_once')),
    CONSTRAINT asset_commands_params_object_check CHECK (jsonb_typeof(params) = 'object'),
    CONSTRAINT asset_commands_result_object_check CHECK (jsonb_typeof(result) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_commands_client_request
    ON asset_commands (tenant_id, client_request_id)
    WHERE client_request_id IS NOT NULL AND client_request_id <> '';

CREATE INDEX IF NOT EXISTS idx_asset_commands_tenant_asset_created
    ON asset_commands (tenant_id, asset_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_asset_commands_tenant_device_created
    ON asset_commands (tenant_id, device_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_asset_commands_tenant_status_created
    ON asset_commands (tenant_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS asset_command_attempts (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    command_id UUID NOT NULL REFERENCES asset_commands(id) ON DELETE CASCADE,
    attempt_no INTEGER NOT NULL,
    gateway_id VARCHAR(128),
    protocol VARCHAR(64),
    protocol_command VARCHAR(128),
    correlation_id VARCHAR(128),
    status VARCHAR(32) NOT NULL DEFAULT 'sent',
    request_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message TEXT,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT asset_command_attempts_status_check CHECK (status IN ('queued', 'dispatching', 'sent', 'failed', 'timeout')),
    CONSTRAINT asset_command_attempts_payload_object_check CHECK (jsonb_typeof(request_payload) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_command_attempt_no
    ON asset_command_attempts (tenant_id, command_id, attempt_no);
CREATE INDEX IF NOT EXISTS idx_asset_command_attempts_command
    ON asset_command_attempts (tenant_id, command_id, sent_at DESC);

CREATE TABLE IF NOT EXISTS asset_command_responses (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    command_id UUID NOT NULL REFERENCES asset_commands(id) ON DELETE CASCADE,
    attempt_id UUID REFERENCES asset_command_attempts(id) ON DELETE SET NULL,
    response_type VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,
    success BOOLEAN NOT NULL DEFAULT FALSE,
    response_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    failure_reason TEXT,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT asset_command_responses_status_check CHECK (status IN ('acknowledged', 'succeeded', 'failed', 'timeout')),
    CONSTRAINT asset_command_responses_payload_object_check CHECK (jsonb_typeof(response_payload) = 'object')
);

CREATE INDEX IF NOT EXISTS idx_asset_command_responses_command
    ON asset_command_responses (tenant_id, command_id, received_at DESC);
