package ws

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type failingPubSubClient struct {
	err error
}

func (f failingPubSubClient) PSubscribeVerified(context.Context, ...string) (*goredis.PubSub, error) {
	return nil, f.err
}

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

func TestHubUnregisterDoesNotBlockAfterStop(t *testing.T) {
	hub := NewHub(nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		if err := hub.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			t.Errorf("Run returned unexpected error: %v", err)
		}
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("hub did not stop after context cancellation")
	}

	unregistered := make(chan struct{})
	go func() {
		hub.Unregister(&Client{})
		close(unregistered)
	}()

	select {
	case <-unregistered:
	case <-time.After(time.Second):
		t.Fatal("Unregister blocked after hub stopped")
	}
}

func TestHubRunReturnsSubscribeError(t *testing.T) {
	want := errors.New("redis unavailable")
	hub := NewHub(failingPubSubClient{err: want})

	err := hub.Run(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("expected subscribe error %v, got %v", want, err)
	}
}
