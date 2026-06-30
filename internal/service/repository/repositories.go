package repository

import "database/sql"

type Repositories struct {
	Devices   DeviceRepository
	Vehicles  VehicleRepository
	Fleets    FleetRepository
	Telemetry TelemetryRepository
	Alerts    AlertRepository
	Geofences GeofenceRepository
	Users     UserRepository
	Roles     RoleRepository
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		Devices:   NewDeviceRepository(db),
		Vehicles:  NewVehicleRepository(db),
		Fleets:    NewFleetRepository(db),
		Telemetry: NewTelemetryRepository(db),
		Alerts:    NewAlertRepository(db),
		Geofences: NewGeofenceRepository(db),
		Users:     NewUserRepository(db),
		Roles:     NewRoleRepository(db),
	}
}
