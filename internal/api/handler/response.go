package handler

import (
	"encoding/json"
	"time"

	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type deviceResponse struct {
	ID        string    `json:"id"`
	IMEI      string    `json:"imei"`
	DeviceID  string    `json:"device_id"`
	Phone     string    `json:"phone"`
	Protocol  string    `json:"protocol"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	VehicleID *string   `json:"vehicle_id"`
	TenantID  string    `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newDeviceResponse(d *repository.Device) deviceResponse {
	return deviceResponse{
		ID:        d.ID.String(),
		IMEI:      d.IMEI,
		DeviceID:  d.IMEI,
		Phone:     d.Phone,
		Protocol:  d.Protocol,
		Name:      d.Name,
		Status:    d.Status,
		VehicleID: nil,
		TenantID:  d.TenantID,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func newDeviceResponses(devices []*repository.Device) []deviceResponse {
	out := make([]deviceResponse, 0, len(devices))
	for _, d := range devices {
		out = append(out, newDeviceResponse(d))
	}
	return out
}

type fleetResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TenantID    string    `json:"tenant_id"`
	Code        string    `json:"code,omitempty"`
	Path        string    `json:"path,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func newFleetResponse(f *repository.Fleet) fleetResponse {
	return fleetResponse{
		ID:          f.ID.String(),
		Name:        f.Name,
		Description: f.Description,
		TenantID:    f.TenantID,
		Code:        f.Code,
		Path:        f.Path,
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
}

func newFleetResponses(fleets []*repository.Fleet) []fleetResponse {
	out := make([]fleetResponse, 0, len(fleets))
	for _, f := range fleets {
		out = append(out, newFleetResponse(f))
	}
	return out
}

type vehicleResponse struct {
	ID        string    `json:"id"`
	DeviceID  *string   `json:"device_id"`
	Plate     string    `json:"plate"`
	Model     string    `json:"model"`
	Brand     string    `json:"brand"`
	Color     string    `json:"color"`
	Year      int       `json:"year"`
	FleetID   *string   `json:"fleet_id"`
	TenantID  string    `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newVehicleResponse(v *repository.Vehicle) vehicleResponse {
	var deviceID *string
	if v.DeviceID != nil {
		s := v.DeviceID.String()
		deviceID = &s
	}
	var fleetID *string
	if v.FleetID != nil {
		s := v.FleetID.String()
		fleetID = &s
	}
	return vehicleResponse{
		ID:        v.ID.String(),
		DeviceID:  deviceID,
		Plate:     v.Plate,
		Model:     v.Model,
		Brand:     "",
		Color:     "",
		Year:      0,
		FleetID:   fleetID,
		TenantID:  v.TenantID,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
}

func newVehicleResponses(vehicles []*repository.Vehicle) []vehicleResponse {
	out := make([]vehicleResponse, 0, len(vehicles))
	for _, v := range vehicles {
		out = append(out, newVehicleResponse(v))
	}
	return out
}

type alertResponse struct {
	ID             string     `json:"id"`
	DeviceID       string     `json:"device_id"`
	Type           string     `json:"type"`
	Severity       string     `json:"severity"`
	Detail         string     `json:"detail"`
	Ts             time.Time  `json:"ts"`
	Acknowledged   bool       `json:"acknowledged"`
	AcknowledgedBy *string    `json:"acknowledged_by"`
	AcknowledgedAt *time.Time `json:"acknowledged_at"`
	TenantID       string     `json:"tenant_id"`
	CreatedAt      time.Time  `json:"created_at"`
}

func newAlertResponse(a *repository.Alert) alertResponse {
	var acknowledgedBy *string
	if a.AcknowledgedBy != nil {
		s := a.AcknowledgedBy.String()
		acknowledgedBy = &s
	}
	return alertResponse{
		ID:             a.ID.String(),
		DeviceID:       a.DeviceID,
		Type:           a.Type,
		Severity:       a.Severity,
		Detail:         a.Detail,
		Ts:             a.Ts,
		Acknowledged:   a.Acknowledged,
		AcknowledgedBy: acknowledgedBy,
		AcknowledgedAt: a.AcknowledgedAt,
		TenantID:       a.TenantID,
		CreatedAt:      a.CreatedAt,
	}
}

func newAlertResponses(alerts []*repository.Alert) []alertResponse {
	out := make([]alertResponse, 0, len(alerts))
	for _, a := range alerts {
		out = append(out, newAlertResponse(a))
	}
	return out
}

type geofenceResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Geometry    string    `json:"geometry"`
	TenantID    string    `json:"tenant_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func newGeofenceResponse(g *repository.Geofence) geofenceResponse {
	return geofenceResponse{
		ID:          g.ID.String(),
		Name:        g.Name,
		Description: "",
		Geometry:    g.Geometry,
		TenantID:    g.TenantID,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
}

func newGeofenceResponses(geofences []*repository.Geofence) []geofenceResponse {
	out := make([]geofenceResponse, 0, len(geofences))
	for _, g := range geofences {
		out = append(out, newGeofenceResponse(g))
	}
	return out
}

type telemetryResponse struct {
	DeviceID    string          `json:"device_id"`
	Ts          time.Time       `json:"ts"`
	Latitude    float64         `json:"latitude"`
	Longitude   float64         `json:"longitude"`
	Altitude    float64         `json:"altitude"`
	Speed       float64         `json:"speed"`
	Heading     float64         `json:"heading"`
	Ignition    bool            `json:"ignition"`
	Odometer    float64         `json:"odometer"`
	FuelLevel   *float64        `json:"fuel_level"`
	Temperature *float64        `json:"temperature"`
	Satellites  int             `json:"satellites"`
	Alarms      json.RawMessage `json:"alarms,omitempty"`
	RawProtocol string          `json:"raw_protocol"`
	TenantID    string          `json:"tenant_id"`
}

func newTelemetryResponse(t *repository.TelemetryRecord) telemetryResponse {
	return telemetryResponse{
		DeviceID:    t.DeviceID,
		Ts:          t.Ts,
		Latitude:    t.Lat,
		Longitude:   t.Lng,
		Altitude:    t.Altitude,
		Speed:       t.Speed,
		Heading:     t.Heading,
		Ignition:    t.Ignition,
		Odometer:    t.Odometer,
		FuelLevel:   t.FuelLevel,
		Temperature: t.Temperature,
		Satellites:  t.Satellites,
		Alarms:      t.Alarms,
		RawProtocol: t.RawProtocol,
		TenantID:    t.TenantID,
	}
}

func newTelemetryResponses(records []repository.TelemetryRecord) []telemetryResponse {
	out := make([]telemetryResponse, 0, len(records))
	for i := range records {
		out = append(out, newTelemetryResponse(&records[i]))
	}
	return out
}

type telemetryStatsResponse struct {
	DeviceID      string    `json:"device_id"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	Mileage       float64   `json:"mileage"`
	OnlineSeconds int64     `json:"online_seconds"`
	AlertCount    int       `json:"alert_count"`
}

func newTelemetryStatsResponse(s *repository.TelemetryStats) telemetryStatsResponse {
	return telemetryStatsResponse{
		DeviceID:      s.DeviceID,
		StartTime:     s.StartTime,
		EndTime:       s.EndTime,
		Mileage:       s.Mileage,
		OnlineSeconds: int64(s.OnlineTime.Seconds()),
		AlertCount:    s.AlertCount,
	}
}
