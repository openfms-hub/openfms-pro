package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEventRepositoryCreateAndList(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	eventID := uuid.New()
	slug := "event-test-" + tenantID.String()
	ts := time.Date(2026, 7, 6, 9, 30, 0, 0, time.UTC)

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Event Device", "demo-jtt808-tracker", "jtt808")

	repo := NewEventRepository(db)
	err := repo.Create(ctx, &Event{
		ID:        eventID,
		TenantID:  tenantID,
		DeviceID:  &deviceID,
		EventType: "overspeed",
		Severity:  "warning",
		Ts:        ts,
		Source:    "telemetry",
		Lat:       floatPtr(31.23),
		Lng:       floatPtr(121.47),
		Payload: map[string]any{
			"speed": float64(130),
		},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	events, err := repo.List(ctx, tenantID, EventFilter{DeviceID: &deviceID, EventType: "overspeed"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].ID != eventID || events[0].EventType != "overspeed" || events[0].Severity != "warning" {
		t.Fatalf("unexpected event: %#v", events[0])
	}
	if events[0].Lat == nil || *events[0].Lat != 31.23 || events[0].Lng == nil || *events[0].Lng != 121.47 {
		t.Fatalf("unexpected event position: %#v", events[0])
	}
}
