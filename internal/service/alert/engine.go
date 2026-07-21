package alert

import (
	"context"
	"encoding/json"
	"errors"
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

type MultiRule interface {
	EvaluateMany(ctx context.Context, telemetry *protocol.NormalizedTelemetry) []*Alert
}

type Engine struct {
	rules     []Rule
	alertRepo repository.AlertRepository
	eventRepo repository.EventRepository
	tenants   repository.TenantRepository
	devices   repository.DeviceRepository
	rdb       pubSubClient
	logger    *slog.Logger
}

func NewEngine(alertRepo repository.AlertRepository, rdb pubSubClient, logger *slog.Logger) *Engine {
	return NewEngineWithEvents(alertRepo, nil, rdb, logger)
}

func NewEngineWithEvents(alertRepo repository.AlertRepository, eventRepo repository.EventRepository, rdb pubSubClient, logger *slog.Logger) *Engine {
	return NewEngineWithContext(alertRepo, eventRepo, nil, nil, rdb, logger)
}

func NewEngineWithContext(alertRepo repository.AlertRepository, eventRepo repository.EventRepository, tenantRepo repository.TenantRepository, deviceRepo repository.DeviceRepository, rdb pubSubClient, logger *slog.Logger) *Engine {
	if logger == nil {
		logger = slog.Default()
	}
	return &Engine{
		alertRepo: alertRepo,
		eventRepo: eventRepo,
		tenants:   tenantRepo,
		devices:   deviceRepo,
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
		if multi, ok := rule.(MultiRule); ok {
			for _, alert := range multi.EvaluateMany(ctx, &tel) {
				if alert == nil {
					continue
				}
				e.prepareAlertContext(ctx, alert, &tel)
				e.persistAndPublish(ctx, alert)
			}
			continue
		}
		alert, ok := rule.Evaluate(ctx, &tel)
		if !ok {
			continue
		}
		e.prepareAlertContext(ctx, alert, &tel)
		e.persistAndPublish(ctx, alert)
	}
}

func (e *Engine) prepareAlertContext(ctx context.Context, alert *Alert, tel *protocol.NormalizedTelemetry) {
	if alert.DeviceID == "" {
		alert.DeviceID = firstNonEmptyString(tel.ObservedDeviceID, tel.DeviceID)
	}
	if alert.Timestamp.IsZero() {
		alert.Timestamp = tel.Timestamp
	}
	if alert.Timestamp.IsZero() {
		alert.Timestamp = time.Now().UTC()
	}
	if alert.TenantID == "" {
		alert.TenantID = "default"
	}
	alert.Protocol = firstNonEmptyString(alert.Protocol, tel.Protocol, tel.RawProtocol)
	alert.ObservedDeviceID = firstNonEmptyString(alert.ObservedDeviceID, tel.ObservedDeviceID, tel.DeviceID)
	alert.Speed = tel.Speed
	alert.Lat = &tel.Latitude
	alert.Lng = &tel.Longitude
	e.resolveBusinessContext(ctx, alert, tel)
}

func (e *Engine) resolveBusinessContext(ctx context.Context, alert *Alert, tel *protocol.NormalizedTelemetry) {
	if e.tenants == nil || e.devices == nil {
		return
	}
	tenant, err := e.tenants.GetBySlug(ctx, firstNonEmptyString(alert.TenantID, "default"))
	if err != nil {
		e.logger.Warn("failed to resolve alert tenant", "tenant", alert.TenantID, "err", err)
		return
	}
	alert.TenantID = tenant.ID.String()
	protocolName := firstNonEmptyString(tel.Protocol, tel.RawProtocol, "jtt808")
	for _, rawValue := range []string{tel.ObservedDeviceID, tel.DeviceID, alert.DeviceID} {
		if rawValue == "" {
			continue
		}
		for _, identityType := range []string{"terminal_id", "phone", "imei"} {
			resolved, err := e.devices.ResolveIdentity(ctx, tenant.ID, protocolName, identityType, rawValue)
			if err != nil {
				if !errors.Is(err, repository.ErrNotFound) {
					e.logger.Warn("failed to resolve alert device identity", "identity", rawValue, "identity_type", identityType, "err", err)
				}
				continue
			}
			alert.DeviceID = resolved.Device.ID.String()
			bound, err := e.devices.GetBoundAsset(ctx, tenant.ID, resolved.Device.ID, alert.Timestamp)
			if err == nil && bound != nil {
				alert.AssetID = bound.ID.String()
			} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
				e.logger.Warn("failed to resolve alert asset binding", "device", resolved.Device.ID, "err", err)
			}
			return
		}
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
	var assetID *uuid.UUID
	if parsed, err := uuid.Parse(alert.AssetID); err == nil {
		assetID = &parsed
	}
	metadata := alertMetadata(alert)
	event := &repository.Event{
		ID:          uuid.New(),
		TenantID:    tenantID,
		AssetID:     assetID,
		DeviceID:    deviceID,
		EventType:   eventType,
		Severity:    severity,
		Ts:          ts,
		Source:      firstNonEmptyString(alert.Source, "rule"),
		Lat:         alert.Lat,
		Lng:         alert.Lng,
		CoordSystem: "wgs84",
		Payload: map[string]any{
			"detail":             alert.Detail,
			"observed_device_id": firstNonEmptyString(alert.ObservedDeviceID, alert.DeviceID),
			"protocol":           alert.Protocol,
			"speed":              alert.Speed,
			"raw":                alert.Raw,
		},
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		metadataJSON = []byte(`{}`)
	}
	targetAlert := &repository.Alert{
		ID:          uuid.New(),
		TenantUUID:  tenantID,
		TenantID:    alert.TenantID,
		AssetID:     assetID,
		DeviceUUID:  deviceID,
		DeviceID:    alert.DeviceID,
		Type:        eventType,
		Severity:    severity,
		Status:      "active",
		Title:       alertTitle(eventType),
		Detail:      alert.Detail,
		Ts:          ts,
		Fingerprint: fmt.Sprintf("%s:%s:%s", firstNonEmptyString(alert.TenantID, tenantID.String()), firstNonEmptyString(alert.AssetID, alert.DeviceID), eventType),
		Metadata:    metadataJSON,
	}
	return event, targetAlert
}

func alertMetadata(alert *Alert) map[string]any {
	values := map[string]any{
		"source":             firstNonEmptyString(alert.Source, "rule"),
		"protocol":           alert.Protocol,
		"observed_device_id": firstNonEmptyString(alert.ObservedDeviceID, alert.DeviceID),
		"speed":              alert.Speed,
		"raw_alarm":          alert.Raw,
	}
	if alert.Lat != nil && alert.Lng != nil {
		values["position"] = map[string]any{
			"lat": *alert.Lat,
			"lng": *alert.Lng,
		}
	}
	return values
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
	case AlertSOS:
		return repository.EventTypeSOS
	case AlertPowerOff:
		return repository.EventTypePowerOff
	case AlertVibration:
		return repository.EventTypeVibration
	case AlertFatigueDriving:
		return repository.EventTypeFatigueDriving
	case AlertPositioningFault:
		return repository.EventTypePositioningFault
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
	case repository.EventTypeSOS:
		return "SOS"
	case repository.EventTypePowerOff:
		return "Power Off"
	case repository.EventTypeVibration:
		return "Vibration"
	case repository.EventTypeFatigueDriving:
		return "Fatigue Driving"
	case repository.EventTypePositioningFault:
		return "Positioning Fault"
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
