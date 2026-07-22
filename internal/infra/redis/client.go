package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/commandbus"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	goredis "github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *goredis.Client
}

func New(addr string) (*Client, error) {
	rdb := goredis.NewClient(&goredis.Options{
		Addr: addr,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("redis ping %s: %w", addr, err)
	}
	return &Client{rdb: rdb}, nil
}

func (c *Client) PublishTelemetry(ctx context.Context, deviceID string, telemetry *protocol.NormalizedTelemetry) error {
	data, err := json.Marshal(telemetry)
	if err != nil {
		return fmt.Errorf("marshal telemetry: %w", err)
	}
	channel := fmt.Sprintf("telemetry:%s", deviceID)
	return c.rdb.Publish(ctx, channel, data).Err()
}

func (c *Client) PublishAlarm(ctx context.Context, tenantID string, alarm *protocol.AlarmEvent) error {
	data, err := json.Marshal(alarm)
	if err != nil {
		return fmt.Errorf("marshal alarm: %w", err)
	}
	channel := fmt.Sprintf("alerts:%s", tenantID)
	return c.rdb.Publish(ctx, channel, data).Err()
}

type deviceStatus struct {
	DeviceID string    `json:"device_id"`
	Online   bool      `json:"online"`
	Ts       time.Time `json:"ts"`
}

func (c *Client) PublishDeviceStatus(ctx context.Context, deviceID string, online bool) error {
	data, err := json.Marshal(deviceStatus{
		DeviceID: deviceID,
		Online:   online,
		Ts:       time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("marshal device status: %w", err)
	}
	return c.rdb.Publish(ctx, "device:status", data).Err()
}

func (c *Client) PublishIngestionDiagnostic(ctx context.Context, event ingestiondiag.Event) error {
	event.ApplyDefaults()
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal ingestion diagnostic: %w", err)
	}
	return c.rdb.Publish(ctx, ingestiondiag.Channel, data).Err()
}

func (c *Client) PublishCommandDispatch(ctx context.Context, msg commandbus.DispatchMessage) error {
	data, err := msg.Marshal()
	if err != nil {
		return fmt.Errorf("marshal command dispatch: %w", err)
	}
	return c.rdb.Publish(ctx, commandbus.DispatchChannel, data).Err()
}

func (c *Client) PublishCommandResponse(ctx context.Context, msg commandbus.ResponseMessage) error {
	data, err := msg.Marshal()
	if err != nil {
		return fmt.Errorf("marshal command response: %w", err)
	}
	return c.rdb.Publish(ctx, commandbus.ResponseChannel, data).Err()
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

// PSubscribe subscribes to the given Redis channel patterns and returns the pub/sub handle.
func (c *Client) PSubscribe(ctx context.Context, patterns ...string) *goredis.PubSub {
	return c.rdb.PSubscribe(ctx, patterns...)
}

// PSubscribeVerified subscribes and waits for Redis to acknowledge the subscription.
func (c *Client) PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error) {
	pubsub := c.rdb.PSubscribe(ctx, patterns...)
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("redis psubscribe %v: %w", patterns, err)
	}
	return pubsub, nil
}

// Publish publishes data to a channel, bypassing the typed helpers.
func (c *Client) Publish(ctx context.Context, channel string, value any) error {
	return c.rdb.Publish(ctx, channel, value).Err()
}
