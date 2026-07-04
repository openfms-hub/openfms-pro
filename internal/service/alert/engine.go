package alert

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	goredis "github.com/redis/go-redis/v9"
)

type pubSubClient interface {
	PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error)
	Publish(ctx context.Context, channel string, value any) error
}

type Rule interface {
	Evaluate(ctx context.Context, telemetry *protocol.NormalizedTelemetry) (*Alert, bool)
}

type Engine struct {
	rules     []Rule
	alertRepo AlertRepository
	rdb       pubSubClient
	logger    *slog.Logger
}

func NewEngine(alertRepo AlertRepository, rdb pubSubClient, logger *slog.Logger) *Engine {
	if logger == nil {
		logger = slog.Default()
	}
	return &Engine{
		alertRepo: alertRepo,
		rdb:       rdb,
		logger:    logger,
	}
}

func (e *Engine) AddRule(rule Rule) {
	e.rules = append(e.rules, rule)
}

func (e *Engine) Run(ctx context.Context) error {
	pubsub, err := e.rdb.PSubscribeVerified(ctx, "telemetry:*")
	if err != nil {
		return err
	}
	defer pubsub.Close()

	msgCh := pubsub.Channel(goredis.WithChannelSize(100))

	e.logger.Info("alert engine started, subscribed to telemetry:*")

	for {
		select {
		case <-ctx.Done():
			e.logger.Info("alert engine stopped")
			return ctx.Err()
		case msg, ok := <-msgCh:
			if !ok {
				e.logger.Info("redis pubsub channel closed")
				return nil
			}
			e.handleTelemetry(ctx, msg.Channel, []byte(msg.Payload))
		}
	}
}

func (e *Engine) handleTelemetry(ctx context.Context, channel string, payload []byte) {
	deviceID := strings.TrimPrefix(channel, "telemetry:")
	if deviceID == channel {
		return
	}

	var tel protocol.NormalizedTelemetry
	if err := json.Unmarshal(payload, &tel); err != nil {
		e.logger.Error("failed to unmarshal telemetry", "channel", channel, "err", err)
		return
	}

	if tel.DeviceID == "" {
		tel.DeviceID = deviceID
	}

	for _, rule := range e.rules {
		alert, ok := rule.Evaluate(ctx, &tel)
		if !ok {
			continue
		}
		alert.DeviceID = tel.DeviceID
		if alert.Timestamp.IsZero() {
			alert.Timestamp = time.Now().UTC()
		}
		e.persistAndPublish(ctx, alert)
	}
}

func (e *Engine) persistAndPublish(ctx context.Context, alert *Alert) {
	if e.alertRepo != nil {
		if err := e.alertRepo.Create(ctx, alert); err != nil {
			e.logger.Error("failed to persist alert", "type", alert.Type, "device", alert.DeviceID, "err", err)
		}
	}

	if e.rdb != nil && alert.TenantID != "" {
		channel := fmt.Sprintf("alerts:%s", alert.TenantID)
		data, err := json.Marshal(alert)
		if err != nil {
			e.logger.Error("failed to marshal alert for publish", "err", err)
			return
		}
		if err := e.rdb.Publish(ctx, channel, data); err != nil {
			e.logger.Error("failed to publish alert", "channel", channel, "err", err)
		}
	}
}
