package server

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
)

type testCodec struct {
	name string
	port int
}

type lifecycleCodec struct {
	decoded        bool
	receivedAt     time.Time
	decodeErr      error
	frameDeviceID  string
	session        *protocol.DeviceSession
	ackCount       int
	normalizeCount int
}

func (c *lifecycleCodec) Name() string { return "jtt808" }
func (c *lifecycleCodec) Port() int    { return 7611 }
func (c *lifecycleCodec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
	c.session = &protocol.DeviceSession{DeviceID: "013800001002", Protocol: "jtt808", Conn: conn, Authenticated: true}
	return c.session, nil
}
func (c *lifecycleCodec) Decode(io.Reader) (*protocol.Frame, error) {
	if c.decoded {
		return nil, io.EOF
	}
	c.decoded = true
	if c.decodeErr != nil {
		return nil, c.decodeErr
	}
	deviceID := c.frameDeviceID
	if deviceID == "" {
		deviceID = "013800001002"
	}
	return &protocol.Frame{MessageID: 0x0200, DeviceID: deviceID, ReceivedAt: c.receivedAt}, nil
}
func (c *lifecycleCodec) Encode(protocol.Command) ([]byte, error) { return nil, nil }
func (c *lifecycleCodec) Normalize(*protocol.Frame) (any, error) {
	c.normalizeCount++
	return &protocol.NormalizedTelemetry{DeviceID: "013800001002", Protocol: "jtt808"}, nil
}
func (c *lifecycleCodec) EncodeAck(*protocol.Frame) ([]byte, error) {
	c.ackCount++
	return nil, nil
}
func (c *lifecycleCodec) HeartbeatInterval() time.Duration { return time.Second }

type recordingDiagnosticPublisher struct {
	mu     sync.Mutex
	events []ingestiondiag.Event
}

func (p *recordingDiagnosticPublisher) PublishIngestionDiagnostic(_ context.Context, event ingestiondiag.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
	return nil
}

func (p *recordingDiagnosticPublisher) Events() []ingestiondiag.Event {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]ingestiondiag.Event(nil), p.events...)
}

func (c testCodec) Name() string { return c.name }
func (c testCodec) Port() int    { return c.port }
func (c testCodec) Handshake(net.Conn) (*protocol.DeviceSession, error) {
	return nil, errors.New("not implemented")
}
func (c testCodec) Decode(io.Reader) (*protocol.Frame, error) {
	return nil, errors.New("not implemented")
}
func (c testCodec) Encode(protocol.Command) ([]byte, error) {
	return nil, errors.New("not implemented")
}
func (c testCodec) Normalize(*protocol.Frame) (any, error)    { return nil, nil }
func (c testCodec) EncodeAck(*protocol.Frame) ([]byte, error) { return nil, nil }
func (c testCodec) HeartbeatInterval() time.Duration          { return time.Second }

func TestListenPortUsesConfiguredPort(t *testing.T) {
	srv := &Server{
		Codec: testCodec{name: "test", port: 7611},
		Port:  17611,
	}

	if got := srv.listenPort(); got != 17611 {
		t.Fatalf("listenPort = %d, want 17611", got)
	}
}

func TestListenPortFallsBackToCodecPort(t *testing.T) {
	srv := &Server{
		Codec: testCodec{name: "test", port: 7611},
	}

	if got := srv.listenPort(); got != 7611 {
		t.Fatalf("listenPort = %d, want 7611", got)
	}
}

func TestListenRequiresCodec(t *testing.T) {
	srv := &Server{Manager: session.NewManager()}

	err := srv.Listen()
	if err == nil || !strings.Contains(err.Error(), "codec is required") {
		t.Fatalf("expected codec required error, got %v", err)
	}
}

func TestListenRequiresManager(t *testing.T) {
	srv := &Server{Codec: testCodec{name: "test", port: 7611}}

	err := srv.Listen()
	if err == nil || !strings.Contains(err.Error(), "manager is required") {
		t.Fatalf("expected manager required error, got %v", err)
	}
}

func TestListenRejectsInvalidPort(t *testing.T) {
	srv := &Server{
		Codec:   testCodec{name: "test", port: 7611},
		Manager: session.NewManager(),
		Port:    70000,
	}

	err := srv.Listen()
	if err == nil || !strings.Contains(err.Error(), "invalid test gateway port") {
		t.Fatalf("expected invalid port error, got %v", err)
	}
}

func TestShutdownIsIdempotent(t *testing.T) {
	srv := &Server{
		Codec: testCodec{name: "test", port: 7611},
		done:  make(chan struct{}),
	}

	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatalf("first shutdown: %v", err)
	}
	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatalf("second shutdown: %v", err)
	}
}

func TestHandleConnectionPublishesDiagnosticLifecycle(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() { _ = clientConn.Close() })
	receivedAt := time.Now().UTC().Add(time.Second)
	codec := &lifecycleCodec{receivedAt: receivedAt}
	diagnostics := &recordingDiagnosticPublisher{}
	mgr := session.NewManager()
	srv := &Server{Codec: codec, Manager: mgr, Diagnostics: diagnostics, TenantID: "default"}

	srv.handleConnection(serverConn)

	events := diagnostics.Events()
	if len(events) != 3 {
		t.Fatalf("diagnostic event count = %d, want 3: %+v", len(events), events)
	}
	want := []string{ingestiondiag.EventConnected, ingestiondiag.EventProtocolMessage, ingestiondiag.EventDisconnected}
	for i := range want {
		if events[i].Event != want[i] {
			t.Fatalf("event[%d] = %q, want %q", i, events[i].Event, want[i])
		}
		if events[i].ConnectionID == "" || events[i].ProtocolDeviceID != "013800001002" {
			t.Fatalf("event[%d] lacks connection context: %+v", i, events[i])
		}
	}
	if events[1].MessageID != "0x0200" || !events[1].OccurredAt.Equal(receivedAt) {
		t.Fatalf("unexpected protocol event: %+v", events[1])
	}
}

func TestPublishDiagnosticCanonicalizesProtocol(t *testing.T) {
	diagnostics := &recordingDiagnosticPublisher{}
	srv := &Server{Codec: testCodec{name: "teltonika-fmb"}, Diagnostics: diagnostics, TenantID: "default"}

	srv.publishDiagnostic(ingestiondiag.Event{Event: ingestiondiag.EventConnected, Protocol: "teltonika-fmb", ProtocolDeviceID: "123456789012345"})

	events := diagnostics.Events()
	if len(events) != 1 || events[0].Protocol != "teltonika_fmb" {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestHandleConnectionPublishesDecodeFailure(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() { _ = clientConn.Close() })
	diagnostics := &recordingDiagnosticPublisher{}
	srv := &Server{
		Codec:       &lifecycleCodec{decodeErr: errors.New("invalid checksum")},
		Manager:     session.NewManager(),
		Diagnostics: diagnostics,
		TenantID:    "default",
	}

	srv.handleConnection(serverConn)

	events := diagnostics.Events()
	if len(events) != 3 {
		t.Fatalf("diagnostic event count = %d, want 3: %+v", len(events), events)
	}
	if events[1].Event != ingestiondiag.EventError || events[1].ErrorStage != "frame_decode" || events[1].ErrorSummary != "invalid checksum" {
		t.Fatalf("unexpected decode diagnostic: %+v", events[1])
	}
}

func TestHandleConnectionRejectsPostAuthIdentityMismatchBeforeSideEffects(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() { _ = clientConn.Close() })
	codec := &lifecycleCodec{frameDeviceID: "013999990001", receivedAt: time.Now().UTC().Add(time.Hour)}
	diagnostics := &recordingDiagnosticPublisher{}
	onEventCount := 0
	srv := &Server{
		Codec: codec, Manager: session.NewManager(), Diagnostics: diagnostics, TenantID: "default",
		OnEvent: func(string, any) { onEventCount++ },
	}

	srv.handleConnection(serverConn)

	if codec.ackCount != 0 || codec.normalizeCount != 0 || onEventCount != 0 {
		t.Fatalf("identity mismatch caused side effects: ack=%d normalize=%d onEvent=%d", codec.ackCount, codec.normalizeCount, onEventCount)
	}
	if codec.session == nil || codec.session.LastSeen.Equal(codec.receivedAt) {
		t.Fatalf("identity mismatch touched session: %+v", codec.session)
	}
	events := diagnostics.Events()
	if len(events) != 2 || events[0].Event != ingestiondiag.EventConnected || events[1].Event != ingestiondiag.EventDisconnected {
		t.Fatalf("identity mismatch diagnostics = %+v", events)
	}
}

type readBlockingHandshakeCodec struct{ testCodec }

func (c readBlockingHandshakeCodec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
	var one [1]byte
	_, err := conn.Read(one[:])
	return nil, err
}

func TestHandleConnectionEnforcesHandshakeTimeout(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() { _ = clientConn.Close() })
	srv := &Server{
		Codec:   readBlockingHandshakeCodec{testCodec{name: "test", port: 7611}},
		Manager: session.NewManager(), HandshakeTimeout: 20 * time.Millisecond,
	}
	started := time.Now()
	srv.handleConnection(serverConn)
	elapsed := time.Since(started)
	if elapsed < 15*time.Millisecond || elapsed > time.Second {
		t.Fatalf("handshake timeout elapsed = %v", elapsed)
	}
}
