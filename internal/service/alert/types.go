package alert

import (
	"context"
	"time"
)

type Alert struct {
	DeviceID         string    `json:"device_id"`
	AssetID          string    `json:"asset_id,omitempty"`
	Type             string    `json:"type"`
	Severity         string    `json:"severity"`
	Detail           string    `json:"detail"`
	TenantID         string    `json:"tenant_id"`
	Timestamp        time.Time `json:"timestamp"`
	Lat              *float64  `json:"lat,omitempty"`
	Lng              *float64  `json:"lng,omitempty"`
	Protocol         string    `json:"protocol,omitempty"`
	ObservedDeviceID string    `json:"observed_device_id,omitempty"`
	Speed            float64   `json:"speed,omitempty"`
	Source           string    `json:"source,omitempty"`
	Raw              any       `json:"raw,omitempty"`
}

const (
	AlertOverspeed        = "overspeed"
	AlertGeofenceEnter    = "geofence_enter"
	AlertGeofenceExit     = "geofence_exit"
	AlertOffline          = "offline"
	AlertSOS              = "sos"
	AlertPowerOff         = "power_off"
	AlertVibration        = "vibration"
	AlertFatigueDriving   = "fatigue_driving"
	AlertPositioningFault = "positioning_fault"
)

const (
	SeverityInfo     = "info"
	SeverityWarning  = "warning"
	SeverityCritical = "critical"
)

type AlertRepository interface {
	Create(ctx context.Context, alert *Alert) error
}

type Geofence struct {
	ID       string
	Name     string
	TenantID string
}

type GeofenceRepository interface {
	CheckPoint(ctx context.Context, tenantID string, lat, lng float64) ([]Geofence, error)
}
