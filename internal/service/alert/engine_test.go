package alert

import (
	"context"
	"errors"
	"testing"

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
