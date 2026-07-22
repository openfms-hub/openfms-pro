package repository

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
)

func TestIngestionDiagnosticRecordEventLifecycle(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewIngestionDiagnosticRepository(db)
	deviceID := "v179-test-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM ingestion_link_snapshots WHERE observed_device_id = $1`, deviceID)
	})

	base := time.Now().UTC().Truncate(time.Microsecond)
	events := []ingestiondiag.Event{
		{Event: ingestiondiag.EventConnected, Protocol: "jtt808", ProtocolDeviceID: deviceID, ConnectionID: "connection-1", RemoteAddr: "10.0.0.8:7611", OccurredAt: base},
		{Event: ingestiondiag.EventProtocolMessage, Protocol: "jtt808", ProtocolDeviceID: deviceID, MessageID: "0x0200", OccurredAt: base.Add(time.Second)},
		{Event: ingestiondiag.EventGatewayPublished, Protocol: "jtt808", ProtocolDeviceID: deviceID, OccurredAt: base.Add(2 * time.Second)},
		{Event: ingestiondiag.EventTelemetryWritten, Protocol: "jtt808", ProtocolDeviceID: deviceID, OccurredAt: base.Add(3 * time.Second)},
		{Event: ingestiondiag.EventError, Protocol: "jtt808", ProtocolDeviceID: deviceID, ErrorStage: "frame_decode", ErrorSummary: "invalid checksum", OccurredAt: base.Add(4 * time.Second)},
		{Event: ingestiondiag.EventDisconnected, Protocol: "jtt808", ProtocolDeviceID: deviceID, ConnectionID: "connection-1", OccurredAt: base.Add(5 * time.Second)},
	}
	for _, event := range events {
		if err := repo.RecordEvent(ctx, event); err != nil {
			t.Fatalf("RecordEvent(%s): %v", event.Event, err)
		}
	}

	var status, remoteAddr, messageID, errorStage, errorSummary string
	var connectedAt, disconnectedAt, protocolAt, gatewayAt, telemetryAt time.Time
	err := db.QueryRowContext(ctx, `
		SELECT connection_status, COALESCE(remote_addr, ''), COALESCE(last_message_id, ''),
		       COALESCE(last_error_stage, ''), COALESCE(last_error_summary, ''),
		       last_connected_at, last_disconnected_at, last_protocol_message_at,
		       last_gateway_publish_at, last_telemetry_written_at
		FROM ingestion_link_snapshots
		WHERE protocol = 'jtt808' AND observed_device_id = $1`, deviceID).Scan(
		&status, &remoteAddr, &messageID, &errorStage, &errorSummary,
		&connectedAt, &disconnectedAt, &protocolAt, &gatewayAt, &telemetryAt,
	)
	if err != nil {
		t.Fatal(err)
	}
	if status != "offline" || remoteAddr != "10.0.0.8:7611" || messageID != "0x0200" {
		t.Fatalf("unexpected snapshot: status=%s remote=%s message=%s", status, remoteAddr, messageID)
	}
	if errorStage != "frame_decode" || errorSummary != "invalid checksum" {
		t.Fatalf("unexpected error snapshot: %s %s", errorStage, errorSummary)
	}
	if !connectedAt.Equal(base) || !disconnectedAt.Equal(base.Add(5*time.Second)) || !protocolAt.Equal(base.Add(time.Second)) || !gatewayAt.Equal(base.Add(2*time.Second)) || !telemetryAt.Equal(base.Add(3*time.Second)) {
		t.Fatal("snapshot stage timestamps do not match recorded events")
	}
}

func TestIngestionDiagnosticListQueryExecutes(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	var tenantID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT id FROM tenants WHERE slug = 'default'`).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	repo := NewIngestionDiagnosticRepository(db)
	if _, err := repo.List(ctx, tenantID, IngestionDiagnosticFilter{Page: PageRequest{Page: 1, PageSize: 5}}, nil); err != nil {
		t.Fatalf("List: %v", err)
	}
}

func TestTruncateRunesPreservesRuneBoundary(t *testing.T) {
	got := truncateRunes(strings.Repeat("测", 4), 3)
	if got != "测测测" {
		t.Fatalf("truncateRunes = %q", got)
	}
}
