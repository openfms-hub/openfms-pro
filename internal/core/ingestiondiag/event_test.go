package ingestiondiag

import (
	"strings"
	"testing"
)

func TestApplyDefaults(t *testing.T) {
	event := Event{ProtocolDeviceID: "013800001002", ErrorSummary: strings.Repeat("测", 600)}
	event.ApplyDefaults()

	if event.Version != 1 || event.TenantHint != "default" {
		t.Fatalf("unexpected defaults: %+v", event)
	}
	if event.IdentityType != "protocol_device_id" {
		t.Fatalf("identity type = %q", event.IdentityType)
	}
	if event.OccurredAt.IsZero() {
		t.Fatal("occurred_at was not set")
	}
	if len([]rune(event.ErrorSummary)) != 512 {
		t.Fatalf("error summary rune count = %d", len([]rune(event.ErrorSummary)))
	}
}
