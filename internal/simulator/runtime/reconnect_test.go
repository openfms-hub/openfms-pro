package runtime

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

func TestReconnectRespectsStopReportingAndKeepsSessionContext(t *testing.T) {
	entered := make(chan context.Context, 1)
	release := make(chan struct{})
	first, second := newFakeSession(time.Hour), newFakeSession(time.Millisecond)
	var calls atomic.Int32
	m := NewManager(WithReconnectBackoffs([]time.Duration{0}), WithDialer(func(ctx context.Context, _ jtt808client.Options) (wireSession, error) {
		if calls.Add(1) == 1 {
			return first, nil
		}
		entered <- ctx
		select {
		case <-release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return second, nil
	}))
	defer m.Shutdown()
	events, unsubscribe := m.Subscribe()
	defer unsubscribe()
	devices, _ := m.Generate(validGenerateRequest())
	id := devices[0].ID
	_, _ = m.Connect(id)
	_, _ = m.StartReporting(id)
	_ = first.Close()
	var sessionCtx context.Context
	select {
	case sessionCtx = <-entered:
	case <-time.After(time.Second):
		t.Fatal("reconnect did not start")
	}
	_, _ = m.StopReporting(id)
	close(release)
	timeout := time.NewTimer(time.Second)
	defer timeout.Stop()
	for {
		select {
		case event := <-events:
			if event.DeviceID != id || event.Summary != "gateway reconnect succeeded" {
				continue
			}
			view, _ := m.Device(id)
			if view.ConnectionStatus != "online" || view.ReportingStatus != "stopped" || second.pointCount() != 0 {
				t.Fatalf("reconnect undid the explicit stop-reporting request: connection=%q reporting=%q points=%d", view.ConnectionStatus, view.ReportingStatus, second.pointCount())
			}
			if sessionCtx.Err() != nil {
				t.Fatal("successful reconnect canceled the session context")
			}
			return
		case <-timeout.C:
			t.Fatal("reconnect did not finish")
		}
	}
}

func TestLateReconnectCannotReplaceNewManualConnection(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	first, obsolete, manual := newFakeSession(time.Hour), newFakeSession(time.Hour), newFakeSession(time.Hour)
	var calls atomic.Int32
	m := NewManager(WithReconnectBackoffs([]time.Duration{0}), WithDialer(func(ctx context.Context, _ jtt808client.Options) (wireSession, error) {
		switch calls.Add(1) {
		case 1:
			return first, nil
		case 2:
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			return obsolete, nil
		default:
			return manual, nil
		}
	}))
	defer m.Shutdown()
	devices, _ := m.Generate(validGenerateRequest())
	id := devices[0].ID
	_, _ = m.Connect(id)
	_ = first.Close()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("reconnect did not start")
	}
	_, _ = m.Disconnect(id)
	if _, err := m.Connect(id); err != nil {
		t.Fatal(err)
	}
	close(release)
	select {
	case <-obsolete.Done():
	case <-time.After(time.Second):
		t.Fatal("late reconnect session was not closed")
	}
	device, _ := m.lookup(id)
	device.mu.Lock()
	defer device.mu.Unlock()
	if device.session != manual || device.view.ConnectionStatus != "online" {
		t.Fatal("obsolete retry replaced the new manual connection")
	}
}
