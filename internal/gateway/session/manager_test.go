package session

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

type statusEvent struct {
	deviceID string
	online   bool
}

type mockStatusPublisher struct {
	mu     sync.Mutex
	events []statusEvent
	err    error
}

func (m *mockStatusPublisher) PublishDeviceStatus(_ context.Context, deviceID string, online bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.events = append(m.events, statusEvent{deviceID: deviceID, online: online})
	return nil
}

func (m *mockStatusPublisher) Events() []statusEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]statusEvent(nil), m.events...)
}

type closableConn struct {
	net.Conn
	closed bool
}

func (c *closableConn) Close() error {
	c.closed = true
	return nil
}

func newSession(deviceID string, conn net.Conn) *protocol.DeviceSession {
	return &protocol.DeviceSession{
		DeviceID:      deviceID,
		Protocol:      "test",
		Conn:          conn,
		Authenticated: true,
	}
}

func TestRegisterPublishesOnlineAndStoresSession(t *testing.T) {
	pub := &mockStatusPublisher{}
	mgr := NewManager().WithRedis(pub)
	sess := newSession("device-001", &closableConn{})

	if err := mgr.Register(sess); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if got := mgr.OnlineCount(); got != 1 {
		t.Fatalf("OnlineCount = %d, want 1", got)
	}
	if got, ok := mgr.Get("test", "device-001"); !ok || got != sess {
		t.Fatalf("Get returned %v, %v; want current session", got, ok)
	}
	if sess.ConnectedAt.IsZero() || sess.LastSeen.IsZero() {
		t.Fatal("expected session timestamps to be set")
	}
	assertStatusEvents(t, pub.Events(), []statusEvent{{deviceID: "device-001", online: true}})
}

func TestUnregisterSessionPublishesOfflineForCurrentSession(t *testing.T) {
	pub := &mockStatusPublisher{}
	mgr := NewManager().WithRedis(pub)
	sess := newSession("device-001", &closableConn{})

	if err := mgr.Register(sess); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mgr.UnregisterSession(sess)

	if got := mgr.OnlineCount(); got != 0 {
		t.Fatalf("OnlineCount = %d, want 0", got)
	}
	if _, ok := mgr.Get("test", "device-001"); ok {
		t.Fatal("expected session to be removed")
	}
	assertStatusEvents(t, pub.Events(), []statusEvent{
		{deviceID: "device-001", online: true},
		{deviceID: "device-001", online: false},
	})
}

func TestUnregisterSessionIgnoresStaleSessionAfterReplacement(t *testing.T) {
	pub := &mockStatusPublisher{}
	mgr := NewManager().WithRedis(pub)
	oldConn := &closableConn{}
	oldSession := newSession("device-001", oldConn)
	newSession := newSession("device-001", &closableConn{})

	if err := mgr.Register(oldSession); err != nil {
		t.Fatalf("Register old: %v", err)
	}
	time.Sleep(time.Nanosecond)
	if err := mgr.Register(newSession); err != nil {
		t.Fatalf("Register new: %v", err)
	}
	mgr.UnregisterSession(oldSession)

	if !oldConn.closed {
		t.Fatal("expected old connection to be closed when replaced")
	}
	if got := mgr.OnlineCount(); got != 1 {
		t.Fatalf("OnlineCount = %d, want 1", got)
	}
	if got, ok := mgr.Get("test", "device-001"); !ok || got != newSession {
		t.Fatalf("Get returned %v, %v; want replacement session", got, ok)
	}
	assertStatusEvents(t, pub.Events(), []statusEvent{{deviceID: "device-001", online: true}})
}

func TestUnregisterByDeviceIDPublishesOfflineOnlyWhenSessionExists(t *testing.T) {
	pub := &mockStatusPublisher{}
	mgr := NewManager().WithRedis(pub)
	sess := newSession("device-001", &closableConn{})

	mgr.Unregister("test", "device-001")
	if events := pub.Events(); len(events) != 0 {
		t.Fatalf("expected no status events for unknown device, got %+v", events)
	}

	if err := mgr.Register(sess); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mgr.Unregister("test", "device-001")

	assertStatusEvents(t, pub.Events(), []statusEvent{
		{deviceID: "device-001", online: true},
		{deviceID: "device-001", online: false},
	})
}

type blockingStatusPublisher struct {
	mu             sync.Mutex
	events         []statusEvent
	offlineStarted chan struct{}
	releaseOffline chan struct{}
	once           sync.Once
}

func (p *blockingStatusPublisher) PublishDeviceStatus(_ context.Context, deviceID string, online bool) error {
	if !online {
		p.once.Do(func() { close(p.offlineStarted) })
		<-p.releaseOffline
	}
	p.mu.Lock()
	p.events = append(p.events, statusEvent{deviceID: deviceID, online: online})
	p.mu.Unlock()
	return nil
}

func (p *blockingStatusPublisher) Events() []statusEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]statusEvent(nil), p.events...)
}

func TestStatusPublicationKeepsReconnectOnlineAfterBlockedOffline(t *testing.T) {
	pub := &blockingStatusPublisher{offlineStarted: make(chan struct{}), releaseOffline: make(chan struct{})}
	mgr := NewManager().WithRedis(pub)
	first := newSession("device-001", &closableConn{})
	if err := mgr.Register(first); err != nil {
		t.Fatal(err)
	}

	offlineDone := make(chan struct{})
	go func() {
		mgr.UnregisterSession(first)
		close(offlineDone)
	}()
	<-pub.offlineStarted

	onlineDone := make(chan struct{})
	go func() {
		_ = mgr.Register(newSession("device-001", &closableConn{}))
		close(onlineDone)
	}()
	close(pub.releaseOffline)
	<-offlineDone
	<-onlineDone

	events := pub.Events()
	if len(events) < 3 || !events[len(events)-1].online {
		t.Fatalf("final status is not online: %+v", events)
	}
}

func TestStatusStateIsReclaimedAfterIdentityChurn(t *testing.T) {
	mgr := NewManager()
	for i := 0; i < 1000; i++ {
		deviceID := fmt.Sprintf("device-%04d", i)
		sess := newSession(deviceID, &closableConn{})
		if err := mgr.Register(sess); err != nil {
			t.Fatal(err)
		}
		mgr.UnregisterSession(sess)
	}
	mgr.mu.RLock()
	defer mgr.mu.RUnlock()
	if len(mgr.statuses) != 0 {
		t.Fatalf("retained %d status states after churn", len(mgr.statuses))
	}
}

func assertStatusEvents(t *testing.T, got, want []statusEvent) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("status event count = %d, want %d; got %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("status event[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}
