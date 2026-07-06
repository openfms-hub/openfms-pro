package alert

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/service/repository"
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
	alertRepo repository.AlertRepository
	eventRepo repository.EventRepository
	rdb       pubSubClient
	logger    *slog.Logger
}

func NewEngine(alertRepo repository.AlertRepository, rdb pubSubClient, logger *slog.Logger) *Engine {
	return NewEngineWithEvents(alertRepo, nil, rdb, logger)
}

func NewEngineWithEvents(alertRepo repository.AlertRepository, eventRepo repository.EventRepository, rdb pubSubClient, logger *slog.Logger) *Engine {
	if logger == nil {
		logger = slog.Default()
	}
	return &Engine{
		alertRepo: alertRepo,
		eventRepo: eventRepo,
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
	targetEvent, targetAlert := targetAlertFromRuleAlert(alert)
	if e.eventRepo != nil {
		if err := e.eventRepo.Create(ctx, targetEvent); err != nil {
			e.logger.Error("failed to persist event", "type", alert.Type, "device", alert.DeviceID, "err", err)
		} else {
			targetAlert.EventID = &targetEvent.ID
		}
	}
	if e.alertRepo != nil {
		if err := e.alertRepo.Create(ctx, targetAlert); err != nil {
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

func targetAlertFromRuleAlert(alert *Alert) (*repository.Event, *repository.Alert) {
	ts := alert.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	eventType := eventTypeFromAlert(alert.Type)
	severity := severityFromAlert(alert.Severity)
	var tenantID uuid.UUID
	if parsed, err := uuid.Parse(alert.TenantID); err == nil {
		tenantID = parsed
	}
	var deviceID *uuid.UUID
	if parsed, err := uuid.Parse(alert.DeviceID); err == nil {
		deviceID = &parsed
	}
	event := &repository.Event{
		ID:        uuid.New(),
		TenantID:  tenantID,
		DeviceID:  deviceID,
		EventType: eventType,
		Severity:  severity,
		Ts:        ts,
		Source:    "rule",
		Payload: map[string]any{
			"detail":             alert.Detail,
			"observed_device_id": alert.DeviceID,
		},
	}
	targetAlert := &repository.Alert{
		ID:          uuid.New(),
		TenantUUID:  tenantID,
		TenantID:    alert.TenantID,
		DeviceUUID:  deviceID,
		DeviceID:    alert.DeviceID,
		Type:        eventType,
		Severity:    severity,
		Status:      "active",
		Title:       alertTitle(eventType),
		Detail:      alert.Detail,
		Ts:          ts,
		Fingerprint: fmt.Sprintf("%s:%s:%s", firstNonEmptyString(alert.TenantID, tenantID.String()), alert.DeviceID, eventType),
	}
	return event, targetAlert
}

func eventTypeFromAlert(alertType string) string {
	switch alertType {
	case AlertOverspeed:
		return repository.EventTypeOverspeed
	case AlertGeofenceEnter:
		return repository.EventTypeGeofenceEnter
	case AlertGeofenceExit:
		return repository.EventTypeGeofenceExit
	case AlertOffline:
		return repository.EventTypeOffline
	default:
		return repository.EventTypeDeviceFault
	}
}

func severityFromAlert(severity string) string {
	switch severity {
	case SeverityInfo:
		return repository.SeverityInfo
	case SeverityCritical:
		return repository.SeverityCritical
	default:
		return repository.SeverityWarning
	}
}

func alertTitle(alertType string) string {
	switch alertType {
	case repository.EventTypeOverspeed:
		return "Overspeed"
	case repository.EventTypeOffline:
		return "Device Offline"
	case repository.EventTypeGeofenceEnter:
		return "Geofence Enter"
	case repository.EventTypeGeofenceExit:
		return "Geofence Exit"
	default:
		return alertType
	}
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
