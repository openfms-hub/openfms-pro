package alert

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	goredis "github.com/redis/go-redis/v9"
)

type failingPubSubClient struct {
	err error
}

func (f failingPubSubClient) PSubscribeVerified(context.Context, ...string) (*goredis.PubSub, error) {
	return nil, f.err
}

func (f failingPubSubClient) Publish(context.Context, string, any) error {
	return nil
}

func TestEngineRunReturnsSubscribeError(t *testing.T) {
	want := errors.New("redis unavailable")
	engine := NewEngine(nil, failingPubSubClient{err: want}, nil)

	err := engine.Run(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("expected subscribe error %v, got %v", want, err)
	}
}

type mockTargetAlertRepository struct {
	created []*repository.Alert
}

func (m *mockTargetAlertRepository) Create(_ context.Context, alert *repository.Alert) error {
	copied := *alert
	m.created = append(m.created, &copied)
	return nil
}

func (m *mockTargetAlertRepository) GetByID(context.Context, uuid.UUID) (*repository.Alert, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) GetByIDScoped(context.Context, uuid.UUID, *repository.AccountScope) (*repository.Alert, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) List(context.Context, string, *string, *bool) ([]*repository.Alert, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) ListScoped(context.Context, string, *string, *bool, *repository.AccountScope) ([]*repository.Alert, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) ListWorkspace(context.Context, string, repository.AlertListFilter, *repository.AccountScope) (*repository.PagedResult[*repository.AlertListItem], error) {
	return &repository.PagedResult[*repository.AlertListItem]{
		Items:      []*repository.AlertListItem{},
		Pagination: repository.NewPagination(repository.PageRequest{}.Normalize(), 0),
	}, nil
}

func (m *mockTargetAlertRepository) GetDetailScoped(context.Context, uuid.UUID, *repository.AccountScope) (*repository.AlertDetail, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) ListEventsScoped(context.Context, uuid.UUID, *repository.AccountScope) ([]*repository.AlertTimelineEvent, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) Acknowledge(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *mockTargetAlertRepository) Comment(context.Context, uuid.UUID, uuid.UUID, string) (*repository.AlertTimelineEvent, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) Close(context.Context, uuid.UUID, uuid.UUID, string) (*repository.Alert, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) ListRules(context.Context, string) ([]*repository.AlertRule, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) ListRulesWorkspace(context.Context, string, repository.AlertRuleListFilter) (*repository.PagedResult[*repository.AlertRule], error) {
	return &repository.PagedResult[*repository.AlertRule]{
		Items:      []*repository.AlertRule{},
		Pagination: repository.NewPagination(repository.PageRequest{}.Normalize(), 0),
	}, nil
}

func (m *mockTargetAlertRepository) CreateRule(context.Context, string, repository.AlertRuleInput) (*repository.AlertRule, error) {
	return nil, nil
}

func (m *mockTargetAlertRepository) UpdateRule(context.Context, string, string, repository.AlertRuleInput) (*repository.AlertRule, error) {
	return nil, nil
}

type mockTargetEventRepository struct {
	created []*repository.Event
}

func (m *mockTargetEventRepository) Create(_ context.Context, event *repository.Event) error {
	copied := *event
	m.created = append(m.created, &copied)
	return nil
}

func (m *mockTargetEventRepository) List(context.Context, uuid.UUID, repository.EventFilter) ([]*repository.Event, error) {
	return nil, nil
}

func TestEnginePersistsTargetEventAndAlert(t *testing.T) {
	alerts := &mockTargetAlertRepository{}
	events := &mockTargetEventRepository{}
	engine := NewEngineWithEvents(alerts, events, nil, nil)
	engine.AddRule(NewOverspeedRule(120))

	ts := time.Date(2026, 7, 6, 10, 0, 0, 0, time.UTC)
	deviceID := uuid.New()
	payload := []byte(`{
		"device_id":"` + deviceID.String() + `",
		"timestamp":"` + ts.Format(time.RFC3339) + `",
		"speed":130,
		"latitude":31.23,
		"longitude":121.47
	}`)

	engine.handleTelemetry(context.Background(), "telemetry:"+deviceID.String(), payload)

	if len(events.created) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events.created))
	}
	if events.created[0].EventType != repository.EventTypeOverspeed || events.created[0].Severity != repository.SeverityWarning {
		t.Fatalf("unexpected event: %#v", events.created[0])
	}
	if events.created[0].DeviceID == nil || *events.created[0].DeviceID != deviceID {
		t.Fatalf("expected event device id %s, got %#v", deviceID, events.created[0].DeviceID)
	}

	if len(alerts.created) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(alerts.created))
	}
	if alerts.created[0].Type != repository.EventTypeOverspeed || alerts.created[0].Status != "active" {
		t.Fatalf("unexpected alert: %#v", alerts.created[0])
	}
	if alerts.created[0].EventID == nil || *alerts.created[0].EventID != events.created[0].ID {
		t.Fatalf("expected alert event id %s, got %#v", events.created[0].ID, alerts.created[0].EventID)
	}
}

func TestEnginePersistsAlertWithoutInventingRuleID(t *testing.T) {
	alerts := &mockTargetAlertRepository{}
	engine := NewEngineWithEvents(alerts, nil, nil, nil)
	engine.AddRule(NewOverspeedRule(120))

	deviceID := uuid.New()
	payload := []byte(`{"device_id":"` + deviceID.String() + `","speed":130}`)
	engine.handleTelemetry(context.Background(), "telemetry:"+deviceID.String(), payload)

	if len(alerts.created) != 1 {
		t.Fatalf("expected alert created, got %d", len(alerts.created))
	}
	if alerts.created[0].RuleID != nil {
		t.Fatalf("static engine rules should not invent rule id, got %s", *alerts.created[0].RuleID)
	}
}

func TestEnginePersistsTerminalAlarmHints(t *testing.T) {
	alerts := &mockTargetAlertRepository{}
	events := &mockTargetEventRepository{}
	engine := NewEngineWithEvents(alerts, events, nil, nil)
	engine.AddRule(NewTerminalAlarmRule())

	ts := time.Date(2026, 7, 18, 10, 0, 0, 0, time.UTC)
	payload, err := json.Marshal(protocol.NormalizedTelemetry{
		DeviceID:         "013800001002",
		ObservedDeviceID: "13800001002",
		Protocol:         "jtt808",
		Timestamp:        ts,
		Latitude:         31.22,
		Longitude:        121.45,
		Speed:            64,
		Alarms: []protocol.AlarmEvent{
			{Type: protocol.AlarmSOS, Severity: protocol.SeverityCritical},
			{Type: protocol.AlarmOverspeed, Severity: protocol.SeverityWarning},
			{Type: protocol.AlarmPowerOff, Severity: protocol.SeverityCritical},
			{Type: protocol.AlarmVibration, Severity: protocol.SeverityWarning},
			{Type: protocol.AlarmFatigueDriving, Severity: protocol.SeverityWarning},
			{Type: protocol.AlarmPositioningFault, Severity: protocol.SeverityWarning},
		},
	})
	if err != nil {
		t.Fatalf("marshal telemetry: %v", err)
	}

	engine.handleTelemetry(context.Background(), "telemetry:013800001002", payload)

	if len(events.created) != 6 {
		t.Fatalf("expected 6 events, got %d", len(events.created))
	}
	if len(alerts.created) != 6 {
		t.Fatalf("expected 6 alerts, got %d", len(alerts.created))
	}
	wantTypes := map[string]string{
		repository.EventTypeSOS:              repository.SeverityCritical,
		repository.EventTypeOverspeed:        repository.SeverityWarning,
		repository.EventTypePowerOff:         repository.SeverityCritical,
		repository.EventTypeVibration:        repository.SeverityWarning,
		repository.EventTypeFatigueDriving:   repository.SeverityWarning,
		repository.EventTypePositioningFault: repository.SeverityWarning,
	}
	for _, event := range events.created {
		wantSeverity, ok := wantTypes[event.EventType]
		if !ok {
			t.Fatalf("unexpected event type %s", event.EventType)
		}
		if event.Severity != wantSeverity || event.Source != "telemetry" {
			t.Fatalf("unexpected event severity/source: %#v", event)
		}
		if event.Lat == nil || event.Lng == nil || *event.Lat != 31.22 || *event.Lng != 121.45 {
			t.Fatalf("expected event position, got %#v", event)
		}
		delete(wantTypes, event.EventType)
	}
	if len(wantTypes) != 0 {
		t.Fatalf("missing event types: %#v", wantTypes)
	}
	for _, alert := range alerts.created {
		var metadata map[string]any
		if err := json.Unmarshal(alert.Metadata, &metadata); err != nil {
			t.Fatalf("expected alert metadata json, got %s: %v", string(alert.Metadata), err)
		}
		if metadata["source"] != "telemetry" || metadata["protocol"] != "jtt808" || metadata["observed_device_id"] != "13800001002" {
			t.Fatalf("unexpected alert metadata: %#v", metadata)
		}
	}
}
