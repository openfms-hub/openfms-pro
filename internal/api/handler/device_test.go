package handler

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestNewDeviceResponseIncludesTargetDeviceRelations(t *testing.T) {
	tenantID := uuid.New()
	deviceID := uuid.New()

	resp := newDeviceResponse(&repository.Device{
		ID:              deviceID,
		TenantUUID:      tenantID,
		TenantID:        tenantID.String(),
		ModelCode:       "demo-mdvr",
		DeviceType:      "mdvr",
		ProtocolHint:    "jtt808",
		Name:            "MDVR Device",
		Status:          "active",
		LifecycleStatus: "installed",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal device response: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal device response: %v", err)
	}
	if _, ok := payload["identities"]; !ok {
		t.Fatal("expected identities field")
	}
	if _, ok := payload["components"]; !ok {
		t.Fatal("expected components field")
	}
	if _, ok := payload["bound_asset"]; !ok {
		t.Fatal("expected bound_asset field")
	}
}
