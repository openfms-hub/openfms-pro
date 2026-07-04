package server

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
)

type testCodec struct {
	name string
	port int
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
