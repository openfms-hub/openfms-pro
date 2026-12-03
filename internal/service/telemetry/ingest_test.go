package telemetry

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	goredis "github.com/redis/go-redis/v9"
)

type mockTelemetryRepo struct {
	inserted []*protocol.NormalizedTelemetry
	err      error
}

func (m *mockTelemetryRepo) Insert(_ context.Context, tel *protocol.NormalizedTelemetry) error {
	if m.err != nil {
		return m.err
	}
	copied := *tel
	m.inserted = append(m.inserted, &copied)
	return nil
}

type mockDiagnosticRecorder struct {
	events []ingestiondiag.Event
}

func (m *mockDiagnosticRecorder) RecordEvent(_ context.Context, event ingestiondiag.Event) error {
	m.events = append(m.events, event)
	return nil
}

func (m *mockTelemetryRepo) InsertWithTenant(context.Context, *protocol.NormalizedTelemetry, string) error {
	return nil
}

func (m *mockTelemetryRepo) InsertObservation(context.Context, *repository.TelemetryObservation) error {
	return nil
}

func (m *mockTelemetryRepo) GetLatest(context.Context, string) (*repository.TelemetryRecord, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) GetLatestWithTenant(context.Context, string, string) (*repository.TelemetryRecord, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) GetLatestByDeviceID(context.Context, uuid.UUID, uuid.UUID) (*repository.TelemetryRecord, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) GetTrack(context.Context, string, time.Time, time.Time) ([]repository.TelemetryRecord, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) GetTrackWithTenant(context.Context, string, string, time.Time, time.Time) ([]repository.TelemetryRecord, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) ListAssetTrack(context.Context, uuid.UUID, uuid.UUID, time.Time, time.Time) ([]repository.TelemetryRecord, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) GetStats(context.Context, string, time.Time, time.Time) (*repository.TelemetryStats, error) {
	return nil, nil
}

func (m *mockTelemetryRepo) GetStatsWithTenant(context.Context, string, string, time.Time, time.Time) (*repository.TelemetryStats, error) {
	return nil, nil
}

type mockDeviceResolver struct {
	dev *repository.Device
	err error
}

func (m mockDeviceResolver) GetByDeviceID(context.Context, string) (*repository.Device, error) {
	return m.dev, m.err
}

type failingPubSubClient struct {
	err error
}

func (f failingPubSubClient) PSubscribeVerified(context.Context, ...string) (*goredis.PubSub, error) {
	return nil, f.err
}

func TestIngestServiceRunReturnsSubscribeError(t *testing.T) {
	want := errors.New("redis unavailable")
	svc := NewIngestService(&mockTelemetryRepo{}, failingPubSubClient{err: want}, nil)

	err := svc.Run(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("expected subscribe error %v, got %v", want, err)
	}
}

func TestIngestServiceNormalizesProtocolDeviceID(t *testing.T) {
	repo := &mockTelemetryRepo{}
	resolver := mockDeviceResolver{dev: &repository.Device{IMEI: "DEMO-SH-001", Phone: "13800001001"}}
	svc := NewIngestServiceWithDevices(repo, resolver, nil, nil)

	svc.handleMessage(context.Background(), "telemetry:013800001001", []byte(`{"device_id":"013800001001","latitude":31.23,"longitude":121.47}`))

	if len(repo.inserted) != 1 {
		t.Fatalf("expected 1 telemetry insert, got %d", len(repo.inserted))
	}
	if repo.inserted[0].DeviceID != "DEMO-SH-001" {
		t.Fatalf("expected normalized device ID DEMO-SH-001, got %s", repo.inserted[0].DeviceID)
	}
}

func TestIngestServiceKeepsProtocolDeviceIDWhenResolverMisses(t *testing.T) {
	repo := &mockTelemetryRepo{}
	resolver := mockDeviceResolver{err: repository.ErrNotFound}
	svc := NewIngestServiceWithDevices(repo, resolver, nil, nil)

	svc.handleMessage(context.Background(), "telemetry:013800001001", []byte(`{"latitude":31.23,"longitude":121.47}`))

	if len(repo.inserted) != 1 {
		t.Fatalf("expected 1 telemetry insert, got %d", len(repo.inserted))
	}
	if repo.inserted[0].DeviceID != "013800001001" {
		t.Fatalf("expected protocol device ID to be preserved, got %s", repo.inserted[0].DeviceID)
	}
}

func TestIngestServiceSetsProtocolAndObservedDeviceID(t *testing.T) {
	repo := &mockTelemetryRepo{}
	svc := NewIngestServiceWithDevices(repo, nil, nil, nil)

	svc.handleMessage(context.Background(), "telemetry:013800001001", []byte(`{"latitude":31.23,"longitude":121.47}`))

	if len(repo.inserted) != 1 {
		t.Fatalf("expected 1 telemetry insert, got %d", len(repo.inserted))
	}
	if repo.inserted[0].ObservedDeviceID != "013800001001" {
		t.Fatalf("expected observed device ID from channel, got %s", repo.inserted[0].ObservedDeviceID)
	}
	if repo.inserted[0].Protocol != "jtt808" {
		t.Fatalf("expected default protocol jtt808, got %s", repo.inserted[0].Protocol)
	}
}

func TestIngestServiceRecordsTelemetryWrittenAfterInsert(t *testing.T) {
	repo := &mockTelemetryRepo{}
	diagnostics := &mockDiagnosticRecorder{}
	svc := NewIngestServiceWithDiagnostics(repo, nil, diagnostics, nil, nil)

	svc.handleMessage(context.Background(), "telemetry:013800001002", []byte(`{"protocol":"jtt808","latitude":31.23,"longitude":121.47}`))

	if len(diagnostics.events) != 1 {
		t.Fatalf("diagnostic event count = %d, want 1", len(diagnostics.events))
	}
	event := diagnostics.events[0]
	if event.Event != ingestiondiag.EventTelemetryWritten || event.ProtocolDeviceID != "013800001002" {
		t.Fatalf("unexpected diagnostic event: %+v", event)
	}
}

func TestIngestServiceRecordsPersistenceFailure(t *testing.T) {
	repo := &mockTelemetryRepo{err: errors.New("database unavailable")}
	diagnostics := &mockDiagnosticRecorder{}
	svc := NewIngestServiceWithDiagnostics(repo, nil, diagnostics, nil, nil)

	svc.handleMessage(context.Background(), "telemetry:013800001002", []byte(`{"protocol":"jtt808","latitude":31.23,"longitude":121.47}`))

	if len(diagnostics.events) != 1 {
		t.Fatalf("diagnostic event count = %d, want 1", len(diagnostics.events))
	}
	event := diagnostics.events[0]
	if event.Event != ingestiondiag.EventError || event.ErrorStage != "telemetry_persist" {
		t.Fatalf("unexpected diagnostic event: %+v", event)
	}
}

func TestDiagnosticIngestHandlesGatewayEvent(t *testing.T) {
	diagnostics := &mockDiagnosticRecorder{}
	svc := NewDiagnosticIngestService(diagnostics, nil, nil)

	svc.handleDiagnosticMessage(context.Background(), []byte(`{"version":1,"event":"connected","protocol":"jtt808","protocol_device_id":"013800001002"}`))

	if len(diagnostics.events) != 1 || diagnostics.events[0].Event != ingestiondiag.EventConnected {
		t.Fatalf("unexpected diagnostic events: %+v", diagnostics.events)
	}
}

func TestDiagnosticIngestIgnoresMalformedEvent(t *testing.T) {
	diagnostics := &mockDiagnosticRecorder{}
	svc := NewDiagnosticIngestService(diagnostics, nil, nil)

	svc.handleDiagnosticMessage(context.Background(), []byte(`not-json`))

	if len(diagnostics.events) != 0 {
		t.Fatalf("unexpected diagnostic events: %+v", diagnostics.events)
	}
}
