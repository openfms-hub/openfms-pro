package repository

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
)

func (r *pgIngestionDiagnosticRepository) RecordEvent(ctx context.Context, event ingestiondiag.Event) error {
	event.ApplyDefaults()
	event.Protocol = strings.TrimSpace(event.Protocol)
	event.ProtocolDeviceID = strings.TrimSpace(event.ProtocolDeviceID)
	if event.Protocol == "" || event.ProtocolDeviceID == "" {
		return nil
	}
	if !validIngestionEvent(event.Event) {
		return fmt.Errorf("record ingestion diagnostic: %w", ErrInvalidArgument)
	}

	tenantID, err := r.resolveTenantHint(ctx, event.TenantHint)
	if err != nil {
		return err
	}

	connectionStatus := "unknown"
	var connectionEventAt, connectedAt, disconnectedAt, protocolAt, gatewayAt, telemetryAt, errorAt *time.Time
	switch event.Event {
	case ingestiondiag.EventConnected:
		connectionStatus = "online"
		connectionEventAt = &event.OccurredAt
		connectedAt = &event.OccurredAt
	case ingestiondiag.EventDisconnected:
		connectionStatus = "offline"
		connectionEventAt = &event.OccurredAt
		disconnectedAt = &event.OccurredAt
	case ingestiondiag.EventProtocolMessage:
		protocolAt = &event.OccurredAt
	case ingestiondiag.EventGatewayPublished:
		gatewayAt = &event.OccurredAt
	case ingestiondiag.EventTelemetryWritten:
		telemetryAt = &event.OccurredAt
	case ingestiondiag.EventError:
		errorAt = &event.OccurredAt
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO ingestion_link_snapshots (
			tenant_id, protocol, observed_device_id, identity_type,
			connection_status, remote_addr, last_connection_id, connection_event_at,
			last_connected_at, last_disconnected_at, last_protocol_message_at,
			last_gateway_publish_at, last_telemetry_written_at, last_message_id,
			last_error_at, last_error_stage, last_error_summary, updated_at
		)
		VALUES (
			$1, $2, $3, $4,
			$5, NULLIF($6, ''), NULLIF($7, ''), $8,
			$9, $10, $11,
			$12, $13, NULLIF($14, ''),
			$15, NULLIF($16, ''), NULLIF($17, ''), $18
		)
		ON CONFLICT (tenant_id, protocol, observed_device_id) DO UPDATE SET
			identity_type = COALESCE(NULLIF(EXCLUDED.identity_type, ''), ingestion_link_snapshots.identity_type),
			connection_status = CASE
				WHEN EXCLUDED.connection_event_at IS NOT NULL
				 AND (ingestion_link_snapshots.connection_event_at IS NULL OR EXCLUDED.connection_event_at >= ingestion_link_snapshots.connection_event_at)
				THEN EXCLUDED.connection_status
				ELSE ingestion_link_snapshots.connection_status
			END,
			remote_addr = COALESCE(EXCLUDED.remote_addr, ingestion_link_snapshots.remote_addr),
			last_connection_id = COALESCE(EXCLUDED.last_connection_id, ingestion_link_snapshots.last_connection_id),
			connection_event_at = GREATEST(ingestion_link_snapshots.connection_event_at, EXCLUDED.connection_event_at),
			last_connected_at = GREATEST(ingestion_link_snapshots.last_connected_at, EXCLUDED.last_connected_at),
			last_disconnected_at = GREATEST(ingestion_link_snapshots.last_disconnected_at, EXCLUDED.last_disconnected_at),
			last_protocol_message_at = GREATEST(ingestion_link_snapshots.last_protocol_message_at, EXCLUDED.last_protocol_message_at),
			last_gateway_publish_at = GREATEST(ingestion_link_snapshots.last_gateway_publish_at, EXCLUDED.last_gateway_publish_at),
			last_telemetry_written_at = GREATEST(ingestion_link_snapshots.last_telemetry_written_at, EXCLUDED.last_telemetry_written_at),
			last_message_id = COALESCE(EXCLUDED.last_message_id, ingestion_link_snapshots.last_message_id),
			last_error_stage = CASE WHEN EXCLUDED.last_error_at >= ingestion_link_snapshots.last_error_at OR ingestion_link_snapshots.last_error_at IS NULL THEN EXCLUDED.last_error_stage ELSE ingestion_link_snapshots.last_error_stage END,
			last_error_summary = CASE WHEN EXCLUDED.last_error_at >= ingestion_link_snapshots.last_error_at OR ingestion_link_snapshots.last_error_at IS NULL THEN EXCLUDED.last_error_summary ELSE ingestion_link_snapshots.last_error_summary END,
			last_error_at = GREATEST(ingestion_link_snapshots.last_error_at, EXCLUDED.last_error_at),
			updated_at = GREATEST(ingestion_link_snapshots.updated_at, EXCLUDED.updated_at)`,
		tenantID,
		event.Protocol,
		event.ProtocolDeviceID,
		event.IdentityType,
		connectionStatus,
		truncateRunes(event.RemoteAddr, 255),
		truncateRunes(event.ConnectionID, 64),
		connectionEventAt,
		connectedAt,
		disconnectedAt,
		protocolAt,
		gatewayAt,
		telemetryAt,
		truncateRunes(event.MessageID, 32),
		errorAt,
		truncateRunes(event.ErrorStage, 64),
		truncateRunes(event.ErrorSummary, 512),
		event.OccurredAt,
	)
	if err != nil {
		return fmt.Errorf("record ingestion diagnostic: %w", err)
	}
	return nil
}

func (r *pgIngestionDiagnosticRepository) resolveTenantHint(ctx context.Context, hint string) (uuid.UUID, error) {
	if parsed, err := uuid.Parse(hint); err == nil {
		return parsed, nil
	}
	if hint == "" {
		hint = "default"
	}
	var tenantID uuid.UUID
	if err := r.db.QueryRowContext(ctx, `SELECT id FROM tenants WHERE slug = $1`, hint).Scan(&tenantID); err != nil {
		return uuid.Nil, fmt.Errorf("resolve ingestion diagnostic tenant: %w", err)
	}
	return tenantID, nil
}

func validIngestionEvent(value string) bool {
	switch value {
	case ingestiondiag.EventConnected,
		ingestiondiag.EventDisconnected,
		ingestiondiag.EventProtocolMessage,
		ingestiondiag.EventGatewayPublished,
		ingestiondiag.EventTelemetryWritten,
		ingestiondiag.EventError:
		return true
	default:
		return false
	}
}

func truncateRunes(value string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit])
}
