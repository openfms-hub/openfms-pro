package runtime

import (
	"context"
	"sync"
	"testing"
	"time"

	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

type fakeSession struct {
	mu        sync.Mutex
	done      chan struct{}
	closeOnce sync.Once
	points    []simulatorconfig.Point
	interval  time.Duration
}

func newFakeSession(interval time.Duration) *fakeSession {
	return &fakeSession{done: make(chan struct{}), interval: interval}
}
func (s *fakeSession) Done() <-chan struct{}         { return s.done }
func (s *fakeSession) Close() error                  { s.closeOnce.Do(func() { close(s.done) }); return nil }
func (s *fakeSession) ReportInterval() time.Duration { return s.interval }
func (s *fakeSession) SendLocation(_ context.Context, point simulatorconfig.Point) error {
	s.mu.Lock()
	s.points = append(s.points, point)
	s.mu.Unlock()
	return nil
}
func (s *fakeSession) pointCount() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.points) }
func (s *fakeSession) lastPoint() simulatorconfig.Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.points[len(s.points)-1]
}

func validGenerateRequest() GenerateRequest {
	return GenerateRequest{GatewayHost: "gateway", GatewayPort: 7611, Protocol: "jtt808", Count: 2, IdentityStart: "13800001002", ReportIntervalSeconds: 1, Scenario: "shanghai-loop"}
}

func TestManagerDeviceLifecycleAndReporting(t *testing.T) {
	var sessions []*fakeSession
	manager := NewManager(WithDialer(func(_ context.Context, opts jtt808client.Options) (wireSession, error) {
		session := newFakeSession(10 * time.Millisecond)
		sessions = append(sessions, session)
		return session, nil
	}))
	defer manager.Shutdown()
	devices, err := manager.Generate(validGenerateRequest())
	if err != nil || len(devices) != 2 || devices[1].Identity != "13800001003" {
		t.Fatalf("unexpected generated devices: %+v, err=%v", devices, err)
	}
	device, err := manager.Connect(devices[0].ID)
	if err != nil || device.ConnectionStatus != "online" {
		t.Fatalf("connect: %+v, err=%v", device, err)
	}
	if _, err := manager.StartReporting(device.ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for sessions[0].pointCount() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if sessions[0].pointCount() < 2 {
		t.Fatal("periodic reports were not sent")
	}
	stopped, err := manager.StopReporting(device.ID)
	if err != nil || stopped.ReportingStatus != "stopped" {
		t.Fatalf("stop: %+v, err=%v", stopped, err)
	}
	disconnected, err := manager.Disconnect(device.ID)
	if err != nil || disconnected.ConnectionStatus != "disconnected" {
		t.Fatalf("disconnect: %+v, err=%v", disconnected, err)
	}
}

func TestManagerTriggerAlertUsesWireLocation(t *testing.T) {
	session := newFakeSession(time.Second)
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) { return session, nil }))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.TriggerAlert(devices[0].ID, "sos"); err != nil {
		t.Fatal(err)
	}
	point := session.lastPoint()
	if len(point.Alarms) != 1 || point.Alarms[0] != "sos" {
		t.Fatalf("unexpected alert point: %+v", point)
	}
	if _, err := manager.TriggerAlert(devices[0].ID, "unsupported"); err == nil {
		t.Fatal("expected unsupported alert error")
	}
}

func TestManagerRejectsRegenerationWhileConnected(t *testing.T) {
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) {
		return newFakeSession(time.Second), nil
	}))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.Generate(validGenerateRequest()); err == nil {
		t.Fatal("expected regeneration conflict")
	}
}
