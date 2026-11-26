package redis

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/commandbus"
	"github.com/openfms-hub/open-fms/internal/core/credential"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	goredis "github.com/redis/go-redis/v9"
)

var createCredentialScript = goredis.NewScript(`
local now = redis.call('TIME')
local now_seconds = tonumber(now[1])
redis.call('ZREMRANGEBYSCORE', KEYS[2], '-inf', now_seconds)
if redis.call('EXISTS', KEYS[1]) == 1 then return 1 end
redis.call('ZREM', KEYS[2], ARGV[4])
if redis.call('ZCARD', KEYS[2]) >= tonumber(ARGV[3]) then return 2 end
local created = redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2], 'NX')
if not created then return 1 end
redis.call('ZADD', KEYS[2], now_seconds + tonumber(ARGV[2]), ARGV[4])
return 0
`)

var deleteCredentialScript = goredis.NewScript(`
local deleted = redis.call('DEL', KEYS[1])
redis.call('ZREM', KEYS[2], ARGV[1])
return deleted
`)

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
	_, err := c.PublishTelemetryWithSubscribers(ctx, deviceID, telemetry)
	return err
}

// PublishTelemetryWithSubscribers publishes telemetry and returns the number of
// Redis subscribers that accepted the publish command. The count is only a
// broker-level observation; it does not prove that a consumer persisted the
// message.
func (c *Client) PublishTelemetryWithSubscribers(ctx context.Context, deviceID string, telemetry *protocol.NormalizedTelemetry) (int, error) {
	data, err := json.Marshal(telemetry)
	if err != nil {
		return 0, fmt.Errorf("marshal telemetry: %w", err)
	}
	channel := fmt.Sprintf("telemetry:%s", deviceID)
	subscribers, err := c.rdb.Publish(ctx, channel, data).Result()
	if err != nil {
		return 0, err
	}
	return int(subscribers), nil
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

func (c *Client) Create(ctx context.Context, scope credential.Scope, digest []byte, ttl time.Duration, capacity int) error {
	recordKey, indexKey, member, err := credentialKeys(scope)
	if err != nil {
		return err
	}
	if len(digest) == 0 || ttl < time.Second || capacity <= 0 {
		return errors.New("invalid credential create parameters")
	}
	seconds := int64(ttl / time.Second)
	result, err := createCredentialScript.Run(ctx, c.rdb, []string{recordKey, indexKey}, hex.EncodeToString(digest), strconv.FormatInt(seconds, 10), strconv.Itoa(capacity), member).Int()
	if err != nil {
		return fmt.Errorf("create credential: %w", err)
	}
	switch result {
	case 0:
		return nil
	case 1:
		return credential.ErrExists
	case 2:
		return credential.ErrCapacity
	default:
		return fmt.Errorf("create credential returned unexpected result %d", result)
	}
}

func (c *Client) Lookup(ctx context.Context, scope credential.Scope) ([]byte, error) {
	recordKey, _, _, err := credentialKeys(scope)
	if err != nil {
		return nil, err
	}
	value, err := c.rdb.Get(ctx, recordKey).Result()
	if errors.Is(err, goredis.Nil) {
		return nil, credential.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup credential: %w", err)
	}
	digest, err := hex.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("decode credential digest: %w", err)
	}
	return digest, nil
}

func (c *Client) Delete(ctx context.Context, scope credential.Scope) error {
	recordKey, indexKey, member, err := credentialKeys(scope)
	if err != nil {
		return err
	}
	deleted, err := deleteCredentialScript.Run(ctx, c.rdb, []string{recordKey, indexKey}, member).Int()
	if err != nil {
		return fmt.Errorf("delete credential: %w", err)
	}
	if deleted == 0 {
		return credential.ErrNotFound
	}
	return nil
}

func credentialKeys(scope credential.Scope) (string, string, string, error) {
	if strings.TrimSpace(scope.TenantID) == "" || strings.TrimSpace(scope.Protocol) == "" || strings.TrimSpace(scope.Identity) == "" {
		return "", "", "", errors.New("credential scope fields are required")
	}
	encode := func(value string) string { return base64.RawURLEncoding.EncodeToString([]byte(value)) }
	tag := encode(scope.TenantID) + ":" + encode(scope.Protocol)
	member := encode(scope.Identity)
	return "openfms:gateway-credential:v1:{" + tag + "}:" + member, "openfms:gateway-credential-expiry:v1:{" + tag + "}", member, nil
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
