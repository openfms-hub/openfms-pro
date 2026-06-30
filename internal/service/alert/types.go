package alert

import (
	"context"
	"time"
)

type Alert struct {
	DeviceID  string    `json:"device_id"`
	Type      string    `json:"type"`
	Severity  string    `json:"severity"`
	Detail    string    `json:"detail"`
	TenantID  string    `json:"tenant_id"`
	Timestamp time.Time `json:"timestamp"`
}

const (
	AlertOverspeed     = "overspeed"
	AlertGeofenceEnter = "geofence_enter"
	AlertGeofenceExit  = "geofence_exit"
	AlertOffline       = "offline"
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
