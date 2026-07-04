package main

import (
	"context"
	"errors"
	"testing"

	"github.com/openfms-hub/open-fms/internal/infra/config"
)

func TestGatewayPortUsesConfiguredPorts(t *testing.T) {
	cfg := &config.Config{
		GatewayJTT808Port:    17611,
		GatewayJTT1078Port:   11078,
		GatewayTeltonikaPort: 18201,
	}

	tests := []struct {
		name  string
		codec string
		want  int
	}{
		{name: "jtt808", codec: "jtt808", want: 17611},
		{name: "jtt1078", codec: "jtt1078", want: 11078},
		{name: "teltonika", codec: "teltonika-fmb", want: 18201},
		{name: "unknown", codec: "unknown", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gatewayPort(cfg, tt.codec); got != tt.want {
				t.Fatalf("gatewayPort(%q) = %d, want %d", tt.codec, got, tt.want)
			}
		})
	}
}

func TestWaitForShutdownReturnsFatalError(t *testing.T) {
	fatalErrCh := make(chan error, 1)
	want := errors.New("listener failed")
	fatalErrCh <- want

	if got := waitForShutdown(context.Background(), fatalErrCh); !errors.Is(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestWaitForShutdownReturnsNilOnSignal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if got := waitForShutdown(ctx, make(chan error)); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestWaitForShutdownPrefersQueuedFatalAfterSignal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fatalErrCh := make(chan error, 1)
	want := errors.New("listener failed")
	fatalErrCh <- want

	if got := waitForShutdown(ctx, fatalErrCh); !errors.Is(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
