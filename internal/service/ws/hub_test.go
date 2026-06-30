package ws

import (
	"encoding/json"
	"testing"
)

func TestEnvelopeTelemetryType(t *testing.T) {
	msg := envelope{
		Type:     "location",
		DeviceID: "device-001",
		Data:     json.RawMessage(`{"latitude":39.91,"longitude":116.40}`),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded["type"] != "location" {
		t.Fatalf("expected type 'location', got %v", decoded["type"])
	}
	if decoded["device_id"] != "device-001" {
		t.Fatalf("expected device_id 'device-001', got %v", decoded["device_id"])
	}
}

func TestEnvelopeAlertType(t *testing.T) {
	msg := envelope{
		Type: "alert",
		Data: json.RawMessage(`{"type":"overspeed","severity":"warning"}`),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded["type"] != "alert" {
		t.Fatalf("expected type 'alert', got %v", decoded["type"])
	}
}

func TestEnvelopeDeviceStatusType(t *testing.T) {
	msg := envelope{
		Type:     "status",
		DeviceID: "device-002",
		Data:     json.RawMessage(`{"online":true}`),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded["type"] != "status" {
		t.Fatalf("expected type 'status', got %v", decoded["type"])
	}
	if decoded["device_id"] != "device-002" {
		t.Fatalf("expected device_id 'device-002', got %v", decoded["device_id"])
	}
}

func TestEnvelopeString(t *testing.T) {
	msg := envelope{Type: "location", DeviceID: "dev1"}
	s := msg.String()
	if s == "" {
		t.Fatal("String() returned empty")
	}
}
