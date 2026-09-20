package session

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

type statusEvent struct {
	deviceID string
	online   bool
}

type mockStatusPublisher struct {
	events []statusEvent
	err    error
}

func (m *mockStatusPublisher) PublishDeviceStatus(_ context.Context, deviceID string, online bool) error {
	if m.err != nil {
		return m.err
	}
	m.events = append(m.events, statusEvent{deviceID: deviceID, online: online})
	return nil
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
	assertStatusEvents(t, pub.events, []statusEvent{{deviceID: "device-001", online: true}})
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
	assertStatusEvents(t, pub.events, []statusEvent{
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
	assertStatusEvents(t, pub.events, []statusEvent{
		{deviceID: "device-001", online: true},
		{deviceID: "device-001", online: true},
	})
}

func TestUnregisterByDeviceIDPublishesOfflineOnlyWhenSessionExists(t *testing.T) {
	pub := &mockStatusPublisher{}
	mgr := NewManager().WithRedis(pub)
	sess := newSession("device-001", &closableConn{})

	mgr.Unregister("test", "device-001")
	if len(pub.events) != 0 {
		t.Fatalf("expected no status events for unknown device, got %+v", pub.events)
	}

	if err := mgr.Register(sess); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mgr.Unregister("test", "device-001")

	assertStatusEvents(t, pub.events, []statusEvent{
		{deviceID: "device-001", online: true},
		{deviceID: "device-001", online: false},
	})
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
