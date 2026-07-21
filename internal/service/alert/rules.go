package alert

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

type OverspeedRule struct {
	threshold float64
	logger    *slog.Logger
}

func NewOverspeedRule(threshold float64) *OverspeedRule {
	return &OverspeedRule{
		threshold: threshold,
		logger:    slog.Default(),
	}
}

func (r *OverspeedRule) Evaluate(_ context.Context, tel *protocol.NormalizedTelemetry) (*Alert, bool) {
	if tel.Speed <= r.threshold {
		return nil, false
	}
	return &Alert{
		Type:     AlertOverspeed,
		Severity: SeverityWarning,
		Detail:   fmt.Sprintf("Speed %.1f exceeds threshold %.1f", tel.Speed, r.threshold),
	}, true
}

type GeofenceRule struct {
	repo   GeofenceRepository
	logger *slog.Logger

	mu      sync.Mutex
	current map[string]map[string]bool
}

func NewGeofenceRule(repo GeofenceRepository) *GeofenceRule {
	return &GeofenceRule{
		repo:    repo,
		logger:  slog.Default(),
		current: make(map[string]map[string]bool),
	}
}

func (r *GeofenceRule) Evaluate(ctx context.Context, tel *protocol.NormalizedTelemetry) (*Alert, bool) {
	if r.repo == nil {
		return nil, false
	}

	fences, err := r.repo.CheckPoint(ctx, tel.DeviceID, tel.Latitude, tel.Longitude)
	if err != nil {
		r.logger.Error("geofence check failed", "device", tel.DeviceID, "err", err)
		return nil, false
	}

	nowInside := make(map[string]bool, len(fences))
	for _, f := range fences {
		nowInside[f.ID] = true
	}

	r.mu.Lock()
	prevInside, exists := r.current[tel.DeviceID]
	if !exists {
		prevInside = make(map[string]bool)
	}
	r.current[tel.DeviceID] = nowInside
	r.mu.Unlock()

	if !exists {
		return nil, false
	}

	for fenceID := range nowInside {
		if !prevInside[fenceID] {
			fenceName := fenceName(fences, fenceID)
			return &Alert{
				Type:     AlertGeofenceEnter,
				Severity: SeverityInfo,
				Detail:   fmt.Sprintf("Device entered geofence: %s", fenceName),
			}, true
		}
	}

	for fenceID := range prevInside {
		if !nowInside[fenceID] {
			return &Alert{
				Type:     AlertGeofenceExit,
				Severity: SeverityInfo,
				Detail:   fmt.Sprintf("Device exited geofence: %s", fenceID),
			}, true
		}
	}

	return nil, false
}

func fenceName(fences []Geofence, id string) string {
	for _, f := range fences {
		if f.ID == id {
			if f.Name != "" {
				return f.Name
			}
			return f.ID
		}
	}
	return id
}

type TerminalAlarmRule struct{}

func NewTerminalAlarmRule() *TerminalAlarmRule {
	return &TerminalAlarmRule{}
}

func (r *TerminalAlarmRule) Evaluate(ctx context.Context, tel *protocol.NormalizedTelemetry) (*Alert, bool) {
	alerts := r.EvaluateMany(ctx, tel)
	if len(alerts) == 0 {
		return nil, false
	}
	return alerts[0], true
}

func (r *TerminalAlarmRule) EvaluateMany(_ context.Context, tel *protocol.NormalizedTelemetry) []*Alert {
	if tel == nil || len(tel.Alarms) == 0 {
		return nil
	}
	alerts := make([]*Alert, 0, len(tel.Alarms))
	for _, alarm := range tel.Alarms {
		alertType, ok := terminalAlarmType(alarm.Type)
		if !ok {
			continue
		}
		severity := terminalAlarmSeverity(alarm.Severity)
		detail := alarm.Detail
		if detail == "" {
			detail = fmt.Sprintf("Terminal alarm %s reported by device %s", alertType, firstNonEmptyString(tel.ObservedDeviceID, tel.DeviceID))
		}
		alerts = append(alerts, &Alert{
			Type:             alertType,
			Severity:         severity,
			Detail:           detail,
			Timestamp:        tel.Timestamp,
			DeviceID:         firstNonEmptyString(tel.ObservedDeviceID, tel.DeviceID),
			Protocol:         firstNonEmptyString(tel.Protocol, tel.RawProtocol),
			ObservedDeviceID: firstNonEmptyString(tel.ObservedDeviceID, tel.DeviceID),
			Speed:            tel.Speed,
			Lat:              &tel.Latitude,
			Lng:              &tel.Longitude,
			Source:           "telemetry",
			Raw:              alarm,
		})
	}
	return alerts
}

func terminalAlarmType(alarmType protocol.AlarmType) (string, bool) {
	switch alarmType {
	case protocol.AlarmSOS:
		return AlertSOS, true
	case protocol.AlarmOverspeed:
		return AlertOverspeed, true
	case protocol.AlarmPowerOff:
		return AlertPowerOff, true
	case protocol.AlarmVibration:
		return AlertVibration, true
	case protocol.AlarmFatigueDriving:
		return AlertFatigueDriving, true
	case protocol.AlarmPositioningFault:
		return AlertPositioningFault, true
	default:
		return "", false
	}
}

func terminalAlarmSeverity(severity protocol.AlarmSeverity) string {
	switch severity {
	case protocol.SeverityInfo:
		return SeverityInfo
	case protocol.SeverityCritical:
		return SeverityCritical
	default:
		return SeverityWarning
	}
}

type OfflineRule struct {
	logger *slog.Logger
}

func NewOfflineRule() *OfflineRule {
	return &OfflineRule{
		logger: slog.Default(),
	}
}

func (r *OfflineRule) EvaluateOffline(_ context.Context, deviceID string, online bool) (*Alert, bool) {
	if online {
		return nil, false
	}
	return &Alert{
		DeviceID:  deviceID,
		Type:      AlertOffline,
		Severity:  SeverityCritical,
		Detail:    fmt.Sprintf("Device %s went offline", deviceID),
		Timestamp: time.Now().UTC(),
	}, true
}

func (r *OfflineRule) Evaluate(_ context.Context, _ *protocol.NormalizedTelemetry) (*Alert, bool) {
	return nil, false
}
