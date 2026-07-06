package handler

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestUnknownDeviceResponseIncludesGovernanceFields(t *testing.T) {
	tenantID := uuid.New()
	unknownID := uuid.New()
	observationID := uuid.New()
	seenAt := time.Now().UTC()

	resp := newUnknownDeviceResponse(&repository.UnknownDevice{
		ID:                  unknownID,
		TenantHint:          &tenantID,
		TenantHintSlug:      "demo",
		Protocol:            "jtt808",
		IdentityType:        "terminal_id",
		RawValue:            " 013812345678 ",
		NormalizedValue:     "013812345678",
		FirstSeenAt:         seenAt.Add(-time.Minute),
		LastSeenAt:          seenAt,
		SeenCount:           2,
		Status:              "new",
		LatestObservationID: &observationID,
		LatestObservationAt: &seenAt,
		LatestGatewayID:     "gw-shanghai-01",
		LatestRemoteAddr:    "127.0.0.1",
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal unknown device response: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal unknown device response: %v", err)
	}
	if payload["id"] != unknownID.String() {
		t.Fatalf("expected id %s, got %#v", unknownID, payload["id"])
	}
	if payload["tenant_hint"] != tenantID.String() {
		t.Fatalf("expected tenant_hint %s, got %#v", tenantID, payload["tenant_hint"])
	}
	if payload["protocol"] != "jtt808" || payload["identity_type"] != "terminal_id" {
		t.Fatalf("unexpected identity fields: %#v", payload)
	}
	if payload["seen_count"] != float64(2) || payload["status"] != "new" {
		t.Fatalf("unexpected governance fields: %#v", payload)
	}
	if _, ok := payload["latest_observation_id"]; !ok {
		t.Fatal("expected latest_observation_id field")
	}
}
