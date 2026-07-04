package main

import (
	"context"
	"errors"
	"testing"
)

func TestWaitForShutdownReturnsFatalError(t *testing.T) {
	fatalErrCh := make(chan error, 1)
	want := errors.New("worker failed")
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
	want := errors.New("server failed")
	fatalErrCh <- want

	if got := waitForShutdown(ctx, fatalErrCh); !errors.Is(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
