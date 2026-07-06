package handler

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestNewTelemetryResponseIncludesAssetID(t *testing.T) {
	assetID := uuid.New()
	resp := newTelemetryResponse(&repository.TelemetryRecord{
		DeviceID: "013800001001",
		AssetID:  &assetID,
		Ts:       time.Now(),
		Lat:      31.23,
		Lng:      121.47,
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal telemetry response: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal telemetry response: %v", err)
	}
	if payload["asset_id"] != assetID.String() {
		t.Fatalf("expected asset_id %s, got %#v", assetID, payload["asset_id"])
	}
}
